package middleware

import (
	"strings"

	"game-lobby-server/internal/pkg"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func JWTAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			pkg.FailWithErr(c, pkg.ErrUnauth)
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		claims, err := pkg.ParseToken(tokenStr)
		if err != nil {
			pkg.FailWithErr(c, pkg.ErrUnauth)
			c.Abort()
			return
		}

		// 检查黑名单
		var count int64
		db.Table("token_blacklists").Where("token = ?", tokenStr).Count(&count)
		if count > 0 {
			pkg.FailWithErr(c, pkg.ErrUnauth)
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("token", tokenStr)
		c.Next()
	}
}

func OptionalAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth != "" && strings.HasPrefix(auth, "Bearer ") {
			tokenStr := strings.TrimPrefix(auth, "Bearer ")
			claims, err := pkg.ParseToken(tokenStr)
			if err == nil {
				var count int64
				db.Table("token_blacklists").Where("token = ?", tokenStr).Count(&count)
				if count == 0 {
					c.Set("user_id", claims.UserID)
					c.Set("token", tokenStr)
				}
			}
		}
		c.Next()
	}
}

func GetUserID(c *gin.Context) uint {
	if v, exists := c.Get("user_id"); exists {
		return v.(uint)
	}
	return 0
}
