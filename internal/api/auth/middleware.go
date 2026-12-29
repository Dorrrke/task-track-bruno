package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(tm *TokenManager) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		raw, ok := strings.CutPrefix(ctx.GetHeader("Authorization"), "Bearer ")
		if !ok || raw == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing or malformed Authorization header",
			})
			return
		}

		claims, err := tm.Parse(raw, tokenKindAcess)
		if err != nil {
			code := "invalid token"
			if errors.Is(err, jwt.ErrTokenExpired) {
				code = "token_expired"
			}
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  code,
			})
			return
		}

		ctx.Set("userID", claims.UserID.String())
		ctx.Next()
	}
}
