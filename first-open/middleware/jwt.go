package middleware

import (
	"first-open/utils"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		// 从头部 Header 获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"msg": "缺少请求头Authorization",
			})
			c.Abort()
			return
		}
		//检查 Bearer 开头
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			fmt.Println(tokenParts[0] + "---" + tokenParts[1])
			c.JSON(http.StatusUnauthorized, gin.H{"msg": "token格式错误"})
			c.Abort()
			return
		}

		tokenString := tokenParts[1]
		claim, err := utils.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"msg": "token无效或已过期",
			})
			c.Abort()
			return
		}

		c.Set("user", claim)
		c.Next()
	}

}
