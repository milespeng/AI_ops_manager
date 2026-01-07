package handlers

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"ops_manager/models"
)

// 登录页面
func LoginForm(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// 登录处理
func Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	// 验证用户
	var validUser *models.User
	for _, user := range models.Users {
		if user.Username == username && user.Password == password && user.Status == "active" {
			validUser = user
			break
		}
	}

	if validUser == nil {
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "用户名或密码错误"})
		return
	}

	// 设置用户会话
	session := sessions.Default(c)
	session.Set("userID", validUser.ID)
	session.Set("username", validUser.Username)
	session.Set("role", validUser.Role)
	session.Save()

	c.Redirect(http.StatusFound, "/")
}

// 登出处理
func Logout(c *gin.Context) {
	// 清除会话
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusFound, "/login")
}

// 首页
func Index(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}
