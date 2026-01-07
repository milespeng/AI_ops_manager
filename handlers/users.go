package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ops_manager/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// 用户管理
func UsersList(c *gin.Context) {
	// 获取用户角色
	session := sessions.Default(c)
	role, _ := session.Get("role").(string)

	users, err := models.GetAllUsers()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get users"})
		return
	}
	c.HTML(http.StatusOK, "users.html", gin.H{"Users": users, "UserRole": role})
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
		Username:  username,
		Password:  password,
		Role:      role,
		Status:    status,
		Creator:   creator,
		Manager:   manager,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := models.CreateUser(newUser); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to add user"})
		return
	}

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

	user, err := models.GetUserByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get user"})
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

	user, err := models.GetUserByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get user"})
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

	// 保存到数据库
	if err := models.UpdateUser(user); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to update user"})
		return
	}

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

	if err := models.DeleteUser(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to delete user"})
		return
	}

	CreateAuditLog(c, "delete", "user", id, "删除了用户: ID="+strconv.Itoa(id))
	c.Redirect(http.StatusFound, "/users")
}
