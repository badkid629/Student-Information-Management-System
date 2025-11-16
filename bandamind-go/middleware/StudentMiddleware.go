package middleware

import (
	"bandamind/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
)

func StudentAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := c.Get("user")
		fmt.Println(user)

		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "用户未认证"})
			c.Abort()
			return
		}

		// 类型断言
		currentUser, ok := user.(model.User)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "用户信息解析错误"})
			c.Abort()
			return
		}

		// 检查用户权限
		if currentUser.Root != true {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "没有权限修改学生功能"})
			c.Abort()
			return
		}

		c.Next()
	}
}
