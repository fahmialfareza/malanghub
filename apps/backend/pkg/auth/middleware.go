package auth

import (
	"net/http"
	"time"

	"github.com/fahmialfareza/malanghub/backend/models"
	"github.com/fahmialfareza/malanghub/backend/pkg/db"

	newrelicpkg "github.com/fahmialfareza/malanghub/backend/pkg/newrelic"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer newrelicpkg.EndSegment(c, "auth.JWTMiddleware")()

		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "missing authorization header"})
			return
		}

		// expect "Bearer <token>"
		var tokenStr string
		if len(header) > 7 && header[:7] == "Bearer " {
			tokenStr = header[7:]
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid authorization header"})
			return
		}

		tok, err := ValidateTokenStringWithContext(c, tokenStr)
		if err != nil || !tok.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid token"})
			return
		}

		claims, ok := tok.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid claims"})
			return
		}

		userClaim, ok := claims["user"].(map[string]interface{})
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid user claim"})
			return
		}

		idStr, _ := userClaim["id"].(string)
		if idStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid user id"})
			return
		}

		// validate id
		if !models.IsValidID(idStr) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid user id"})
			return
		}

		// reject tokens of deleted (or removed) accounts
		gdb := db.DB()
		if gdb == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "db not initialized"})
			return
		}
		var u models.User
		if err := gdb.WithContext(c).Scopes(db.NotDeleted).Select("id", "tokens_valid_after").Take(&u, "id = ?", idStr).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "user not found"})
			return
		}
		if revokedBefore(claims, u.TokensValidAfter) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "session expired, please sign in again"})
			return
		}

		c.Set("userID", idStr)
		c.Next()
	}
}

// revokedBefore reports whether the token was issued before validAfter.
// Tokens without iat (issued before the claim existed) count as revoked only
// once validAfter is set for the account.
func revokedBefore(claims jwt.MapClaims, validAfter *time.Time) bool {
	if validAfter == nil {
		return false
	}
	iat, err := claims.GetIssuedAt()
	if err != nil || iat == nil {
		return true
	}
	return iat.Unix() < validAfter.Unix()
}

// RevokeSessionsUpdate returns the column updates that invalidate every token
// issued for a user before now; tokens issued from this second on stay valid.
func RevokeSessionsUpdate() map[string]interface{} {
	now := time.Now().UTC().Truncate(time.Second)
	return map[string]interface{}{"tokens_valid_after": now, "updated_at": now}
}
