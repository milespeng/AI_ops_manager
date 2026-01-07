package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"ops_manager/models"
)

// 用户管理
func UsersList(c *gin.Context) {
	var userList []models.User
	for _, user := range models.Users {
		userList = append(userList, *user)
	}
	c.HTML(http.StatusOK, "users.html", gin.H{"Users": userList})
}

func AddUserForm(c *gin.Context) {
	session := sessions.Default(c)
	username, exists := session.Get("username").(string)
	if !exists {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	c.HTML(http.StatusOK, "add_user.html", gin.H{"Username": username})
}

func AddUser(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	role := c.PostForm("role")
	status := c.PostForm("status")
	creator := c.PostForm("creator")
	manager := c.PostForm("manager")

	// 如果创建者为空，使用当前登录用户
	if creator == "" {
		session := sessions.Default(c)
		if username, exists := session.Get("username").(string); exists {
			creator = username
		} else {
			creator = "admin"
		}
	}

	now := time.Now()
	newUser := &models.User{
		ID:        models.UserIDSeq,
		Username:  username,
		Password:  password,
		Role:      role,
		Status:    status,
		Creator:   creator,
		Manager:   manager,
		CreatedAt: now,
		UpdatedAt: now,
	}
	models.Users[models.UserIDSeq] = newUser
	models.UserIDSeq++

	CreateAuditLog(c, "create", "user", newUser.ID, "创建了用户: "+username)
	c.Redirect(http.StatusFound, "/users")
}

func EditUserForm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	user, exists := models.Users[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.HTML(http.StatusOK, "edit_user.html", user)
}

func EditUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	user, exists := models.Users[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 保存原始值
	originalUsername := user.Username
	originalRole := user.Role
	originalStatus := user.Status
	originalManager := user.Manager

	// 更新值
	user.Username = c.PostForm("username")
	if password := c.PostForm("password"); password != "" {
		user.Password = password
	}
	user.Role = c.PostForm("role")
	user.Status = c.PostForm("status")
	user.Creator = c.PostForm("creator")
	user.Manager = c.PostForm("manager")
	user.UpdatedAt = time.Now()

	// 生成变更描述
	changes := []string{}
	if originalUsername != user.Username {
		changes = append(changes, fmt.Sprintf("用户名: %s -> %s", originalUsername, user.Username))
	}
	if originalRole != user.Role {
		changes = append(changes, fmt.Sprintf("角色: %s -> %s", originalRole, user.Role))
	}
	if originalStatus != user.Status {
		changes = append(changes, fmt.Sprintf("状态: %s -> %s", originalStatus, user.Status))
	}
	if originalManager != user.Manager {
		changes = append(changes, fmt.Sprintf("管理者: %s -> %s", originalManager, user.Manager))
	}

	description := "更新了用户: " + user.Username
	if len(changes) > 0 {
		description += "，变更: " + strings.Join(changes, " | ")
	}

	CreateAuditLog(c, "update", "user", id, description)
	c.Redirect(http.StatusFound, "/users")
}

func DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	// 不允许删除管理员用户
	if id == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete admin user"})
		return
	}

	delete(models.Users, id)
	CreateAuditLog(c, "delete", "user", id, "删除了用户: ID="+strconv.Itoa(id))
	c.Redirect(http.StatusFound, "/users")
}