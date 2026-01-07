package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"ops_manager/models"
)

// 认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否是登录页面，如果是则跳过认证
		if c.Request.URL.Path == "/login" || c.Request.URL.Path == "/logout" {
			c.Next()
			return
		}
		
		// 从会话中获取用户信息
		session := sessions.Default(c)
		userID, exists := session.Get("userID").(int)
		if !exists {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		
		// 从数据库中验证用户是否存在且状态正常
		user, err := models.GetUserByID(userID)
		if err != nil || user == nil || user.Status != "active" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		
		c.Next()
	}
}
