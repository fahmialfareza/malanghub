package middleware

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func listCtx(query string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/api/news?"+query, nil)
	return c
}

func TestCacheKeyNormalizesEquivalentQueries(t *testing.T) {
	key := func(q string) string { return advancedResultsCacheKey("news", listCtx(q)) }
	base := key("limit=100&sort=-created_at")
	same := []string{
		"limit=101&sort=-created_at",         // limit is capped to 100
		"limit=999&sort=-created_at,junk1",   // unknown sort token ignored
		"limit=100&sort=-created_at&foo=bar", // unused param
		"page=1&limit=100&sort=-created_at",  // default page
	}
	for _, q := range same {
		if got := key(q); got != base {
			t.Errorf("%q should share the cache key of the base query", q)
		}
	}
	if key("category=b,a,a") != key("category=a,b") {
		t.Error("filter order and duplicates should not change the key")
	}
	if key("limit=100&sort=-views") == base {
		t.Error("a different valid sort must change the key")
	}
}

func TestValidateListQuery(t *testing.T) {
	if msg := validateListQuery(listCtx("q=" + url.QueryEscape("banjir malang"))); msg != "" {
		t.Errorf("normal search rejected: %s", msg)
	}
	long := strings.Repeat("a", maxSearchRunes+1)
	if msg := validateListQuery(listCtx("q=" + long)); msg == "" {
		t.Error("overlong search accepted")
	}
	if msg := validateListQuery(listCtx("search=" + long)); msg == "" {
		t.Error("overlong search alias accepted")
	}
	many := strings.TrimSuffix(strings.Repeat("x,", maxFilterValues+1), ",")
	if msg := validateListQuery(listCtx("tags=" + many)); msg == "" {
		t.Error("too many filter values accepted")
	}
}
