package middleware

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/fahmialfareza/malanghub/backend/models"
	"github.com/fahmialfareza/malanghub/backend/pkg/cache"
	"github.com/fahmialfareza/malanghub/backend/pkg/db"
	"github.com/fahmialfareza/malanghub/backend/pkg/logger"
	newrelicpkg "github.com/fahmialfareza/malanghub/backend/pkg/newrelic"
)

// Bounds on public listing input. A search term is matched with ILIKE
// against every article's content, so its length is capped; filter lists
// become SQL IN lists and are capped too.
const (
	maxSearchRunes   = 100
	maxFilterValues  = 20
	maxSelectFields  = 20
	listQueryTimeout = 10 * time.Second
)

// advancedResultsCacheKey produces a stable Redis key from the table, the
// normalized query (only values that change the result, in canonical form)
// and, for user-scoped routes like /myNews, the caller's user ID. Normalizing
// keeps junk or out-of-range values (unknown sort tokens, limit=999, unused
// params) from minting new cache entries for the same response.
func advancedResultsCacheKey(table string, c *gin.Context) string {
	page, limit, _ := Pagination(c)
	parts := []string{fmt.Sprintf("page=%d", page), fmt.Sprintf("limit=%d", limit)}
	if sorts := normalizedSort(c.Query("sort")); len(sorts) > 0 {
		parts = append(parts, "sort="+strings.Join(sorts, ","))
	}
	if sel := normalizedList(c.Query("select"), maxSelectFields); len(sel) > 0 {
		parts = append(parts, "select="+strings.Join(sel, ","))
	}
	if c.Query("excerpt") == "1" {
		parts = append(parts, "excerpt=1")
	}
	for _, k := range []string{"category", "user", "status", "tags"} {
		if vals := normalizedList(c.Query(k), maxFilterValues); len(vals) > 0 {
			parts = append(parts, k+"="+strings.Join(vals, ","))
		}
	}
	if q := searchTerm(c); q != "" {
		parts = append(parts, "q="+url.QueryEscape(q))
	}

	// For user-scoped routes, include the user ID so different users never share the same cache entry.
	if strings.Contains(c.Request.URL.Path, "/myNews") || strings.Contains(c.Request.URL.Path, "/myDrafts") {
		if v, ok := c.Get("userID"); ok {
			if uid, ok := v.(string); ok && uid != "" {
				parts = append(parts, "_uid="+uid)
			}
		}
	}

	h := md5.Sum([]byte(strings.Join(parts, "&")))
	return table + ":list:adv:" + fmt.Sprintf("%x", h)
}

// normalizedSort keeps only allowlisted sort tokens, in request order.
func normalizedSort(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if _, ok := sortColumns[strings.TrimPrefix(p, "-")]; ok {
			out = append(out, p)
		}
	}
	return out
}

// normalizedList splits a comma list, drops blanks, dedupes and sorts it, and
// keeps at most max values.
func normalizedList(s string, max int) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range strings.Split(s, ",") {
		v = strings.TrimSpace(v)
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// searchTerm returns the trimmed ?q= (or ?search=) value.
func searchTerm(c *gin.Context) string {
	q := c.Query("q")
	if q == "" {
		q = c.Query("search")
	}
	return strings.TrimSpace(q)
}

// validateListQuery rejects listing input beyond the bounds above.
func validateListQuery(c *gin.Context) string {
	if utf8.RuneCountInString(searchTerm(c)) > maxSearchRunes {
		return fmt.Sprintf("search term must be at most %d characters", maxSearchRunes)
	}
	for _, k := range []string{"category", "user", "status", "tags"} {
		if v := c.Query(k); v != "" && len(splitValues(v)) > maxFilterValues {
			return fmt.Sprintf("%s accepts at most %d values", k, maxFilterValues)
		}
	}
	return ""
}

// sortColumns maps the public sort keys to news columns. Anything else is
// ignored so user input never reaches raw SQL.
var sortColumns = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"views":      "views",
	"title":      "title",
	"slug":       "slug",
	"time_read":  "time_read",
	"status":     "status",
}

// filterColumns maps the supported filter query params to news columns.
var filterColumns = map[string]string{
	"category": "category_id",
	"user":     "user_id",
	"status":   "status",
}

func splitValues(v string) []string {
	vals := strings.Split(v, ",")
	for i := range vals {
		vals[i] = strings.TrimSpace(vals[i])
	}
	return vals
}

// AdvancedResults returns a middleware that performs filtering, sorting and pagination
// for the given table and stores the results in the context under "advancedResults".
func AdvancedResults(table string) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer newrelicpkg.EndSegment(c, "middleware.AdvancedResults."+table)()

		gdb := db.DB()
		if gdb == nil {
			c.Next()
			return
		}

		if msg := validateListQuery(c); msg != "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": msg})
			return
		}

		page, limit, offset := Pagination(c)

		// Return cached result when available (key covers table + query params + user ID).
		cKey := advancedResultsCacheKey(table, c)
		if cached, err := cache.Get(c, cKey); err == nil {
			var result interface{}
			if jsonErr := json.Unmarshal(cached, &result); jsonErr == nil {
				c.Set("advancedResults", result)
				c.Next()
				return
			}
		}

		// Bound the listing queries (COUNT + page) so a slow scan cannot hold
		// a pooled connection indefinitely.
		ctx, cancel := context.WithTimeout(c, listQueryTimeout)
		defer cancel()

		// base filter: approved and not soft-deleted
		query := gdb.WithContext(ctx).Model(&models.News{}).Scopes(db.Published)

		// Track if this is myNews to prevent query param override
		isMyNews := strings.Contains(c.Request.RequestURI, "/myNews") || strings.Contains(c.Request.URL.Path, "/myNews")

		// If on /myNews route, automatically filter by current user (still approved)
		if isMyNews {
			if userIDVal, ok := c.Get("userID"); ok {
				if userIDStr, ok := userIDVal.(string); ok {
					query = query.Where("user_id = ?", userIDStr)
				}
			}
		}

		// allow basic filters via query params (category, user, status); comma-separated means IN
		// Skip user param if this is /myNews (already set above)
		for _, key := range []string{"category", "user", "status"} {
			if key == "user" && isMyNews {
				continue
			}
			if v := c.Query(key); v != "" {
				query = query.Where(filterColumns[key]+" IN ?", splitValues(v))
			}
		}
		if v := c.Query("tags"); v != "" {
			query = query.Where("EXISTS (SELECT 1 FROM news_tag_links l WHERE l.news_id = news.id AND l.tag_id IN ?)", splitValues(v))
		}

		// search param -> alias support: use `q` or `search` for case-insensitive match on title and content
		searchQuery := searchTerm(c)
		if searchQuery != "" {
			pattern := "%" + escapeLike(searchQuery) + "%"
			query = query.Where("(title ILIKE ? OR content ILIKE ?)", pattern, pattern)
		}

		var total int64
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			logger.Error("advancedResults:", err)
			newrelicpkg.NoticeError(c, err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		// sort
		sorted := false
		if s := c.Query("sort"); s != "" {
			for _, p := range strings.Split(s, ",") {
				p = strings.TrimSpace(p)
				desc := strings.HasPrefix(p, "-")
				col, ok := sortColumns[strings.TrimPrefix(p, "-")]
				if !ok {
					continue
				}
				query = query.Order(clause.OrderByColumn{Column: clause.Column{Name: col}, Desc: desc})
				sorted = true
			}
		}
		if !sorted {
			query = query.Order("created_at DESC")
		}
		// tie-breaker keeps pagination stable
		query = query.Order("id")

		results := []models.News{}
		if err := query.Scopes(db.WithNewsRelations).Offset(offset).Limit(limit).Find(&results).Error; err != nil {
			logger.Error("advancedResults:", err)
			newrelicpkg.NoticeError(c, err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
			return
		}

		// ?excerpt=1: list cards only show a short text excerpt, so send that
		// instead of the full HTML (most of each item's size).
		if c.Query("excerpt") == "1" {
			for i := range results {
				results[i].Content = contentExcerpt(results[i].Content)
			}
		}

		var data interface{} = results
		if sel := normalizedList(c.Query("select"), maxSelectFields); len(sel) > 0 {
			data = selectFields(results, sel)
		}

		meta := gin.H{"page": page, "limit": limit, "total": total}
		response := gin.H{"meta": meta, "data": data}
		_ = cache.Set(c, cKey, response, 5*time.Minute)
		c.Set("advancedResults", response)
		c.Next()
	}
}

// selectFields keeps only the requested JSON fields (plus the ID) of each
// item, like the MongoDB $project stage did.
func selectFields(items []models.News, fields []string) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(items))
	for _, item := range items {
		raw, err := json.Marshal(item)
		if err != nil {
			continue
		}
		var full map[string]interface{}
		if err := json.Unmarshal(raw, &full); err != nil {
			continue
		}
		picked := map[string]interface{}{"_id": full["_id"], "id": full["id"]}
		for _, f := range fields {
			f = strings.TrimSpace(f)
			if v, ok := full[f]; ok {
				picked[f] = v
			}
		}
		out = append(out, picked)
	}
	return out
}

// excerptRunes is longer than any client excerpt (120–300 characters).
const excerptRunes = 320

var htmlTag = regexp.MustCompile(`(?s)<.*?>`)

// contentExcerpt strips tags the same way the clients do (entities are kept
// as-is) and cuts the text at a word boundary.
func contentExcerpt(content string) string {
	text := strings.Join(strings.Fields(htmlTag.ReplaceAllString(content, "")), " ")
	runes := []rune(text)
	if len(runes) <= excerptRunes {
		return text
	}
	cut := string(runes[:excerptRunes])
	if i := strings.LastIndexByte(cut, ' '); i > 0 {
		cut = cut[:i]
	}
	// never end inside an entity such as "&amp;"
	if i := strings.LastIndexByte(cut, '&'); i >= 0 && !strings.Contains(cut[i:], ";") {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut) + "…"
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}
