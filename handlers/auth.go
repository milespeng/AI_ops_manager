package handlers

import (
	"log"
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

	log.Printf("Login attempt: username=%s, password=%s", username, password)

	// 验证用户
	user, err := models.GetUserByUsername(username)
	log.Printf("GetUserByUsername result: user=%v, err=%v", user, err)

	if err != nil {
		log.Printf("Database error: %v", err)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "数据库查询错误"})
		return
	}

	if user == nil {
		log.Printf("User not found: %s", username)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "用户名或密码错误"})
		return
	}

	if user.Password != password {
		log.Printf("Password mismatch: expected=%s, got=%s", user.Password, password)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "用户名或密码错误"})
		return
	}

	if user.Status != "active" {
		log.Printf("User inactive: %s", username)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "用户账号已禁用"})
		return
	}

	// 设置用户会话
	session := sessions.Default(c)
	session.Set("userID", user.ID)
	session.Set("username", user.Username)
	session.Set("role", user.Role)
	if err := session.Save(); err != nil {
		log.Printf("Session save error: %v", err)
		c.HTML(http.StatusOK, "login.html", gin.H{"error": "会话保存失败"})
		return
	}

	log.Printf("Login successful: %s", username)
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
	// 获取用户角色
	session := sessions.Default(c)
	role, _ := session.Get("role").(string)
	
	c.HTML(http.StatusOK, "index.html", gin.H{"UserRole": role})
}
