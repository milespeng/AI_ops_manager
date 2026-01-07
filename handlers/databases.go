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

// 数据库管理
func DatabasesList(c *gin.Context) {
	// 获取用户角色
	session := sessions.Default(c)
	role, _ := session.Get("role").(string)

	databases, err := models.GetAllDatabases()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get databases"})
		return
	}

	hosts, err := models.GetAllHosts()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get hosts"})
		return
	}

	hostDict := make(map[int]string)
	for _, host := range hosts {
		hostDict[host.ID] = host.Hostname
	}

	c.HTML(http.StatusOK, "databases.html", gin.H{"Databases": databases, "HostDict": hostDict, "UserRole": role})
}

func AddDatabaseForm(c *gin.Context) {
	session := sessions.Default(c)
	username, exists := session.Get("username").(string)
	if !exists {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	hosts, err := models.GetAllHosts()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get hosts"})
		return
	}
	c.HTML(http.StatusOK, "add_database.html", gin.H{"Hosts": hosts, "Username": username})
}

func AddDatabase(c *gin.Context) {
	name := c.PostForm("name")
	type_ := c.PostForm("type")
	version := c.PostForm("version")
	hostIDStr := c.PostForm("host_id")
	hostID, _ := strconv.Atoi(hostIDStr)
	portStr := c.PostForm("port")
	port, _ := strconv.Atoi(portStr)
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
	newDB := &models.Database{
		Name:      name,
		Type:      type_,
		Version:   version,
		HostID:    hostID,
		Port:      port,
		Status:    status,
		Creator:   creator,
		Manager:   manager,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := models.CreateDatabase(newDB); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to add database"})
		return
	}

	CreateAuditLog(c, "create", "database", newDB.ID, "创建了数据库: "+name)
	c.Redirect(http.StatusFound, "/databases")
}

func EditDatabaseForm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	dbItem, err := models.GetDatabaseByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get database"})
		return
	}

	hosts, err := models.GetAllHosts()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get hosts"})
		return
	}

	data := struct {
		ID      int
		Name    string
		Type    string
		Version string
		HostID  int
		Port    int
		Status  string
		Creator string
		Manager string
		Hosts   []*models.Host
	}{
		ID:      dbItem.ID,
		Name:    dbItem.Name,
		Type:    dbItem.Type,
		Version: dbItem.Version,
		HostID:  dbItem.HostID,
		Port:    dbItem.Port,
		Status:  dbItem.Status,
		Creator: dbItem.Creator,
		Manager: dbItem.Manager,
		Hosts:   hosts,
	}

	c.HTML(http.StatusOK, "edit_database.html", data)
}

func EditDatabase(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	dbItem, err := models.GetDatabaseByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get database"})
		return
	}

	// 保存原始值
	originalName := dbItem.Name
	originalType := dbItem.Type
	originalVersion := dbItem.Version
	originalHostID := dbItem.HostID
	originalPort := dbItem.Port
	originalStatus := dbItem.Status
	originalManager := dbItem.Manager

	// 更新值
	dbItem.Name = c.PostForm("name")
	dbItem.Type = c.PostForm("type")
	dbItem.Version = c.PostForm("version")
	hostIDStr := c.PostForm("host_id")
	dbItem.HostID, _ = strconv.Atoi(hostIDStr)
	portStr := c.PostForm("port")
	dbItem.Port, _ = strconv.Atoi(portStr)
	dbItem.Status = c.PostForm("status")
	dbItem.Creator = c.PostForm("creator")
	dbItem.Manager = c.PostForm("manager")
	dbItem.UpdatedAt = time.Now()

	// 保存到数据库
	if err := models.UpdateDatabase(dbItem); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to update database"})
		return
	}

	// 生成变更描述
	changes := []string{}
	if originalName != dbItem.Name {
		changes = append(changes, fmt.Sprintf("数据库名称: %s -> %s", originalName, dbItem.Name))
	}
	if originalType != dbItem.Type {
		changes = append(changes, fmt.Sprintf("类型: %s -> %s", originalType, dbItem.Type))
	}
	if originalVersion != dbItem.Version {
		changes = append(changes, fmt.Sprintf("版本: %s -> %s", originalVersion, dbItem.Version))
	}
	if originalHostID != dbItem.HostID {
		changes = append(changes, fmt.Sprintf("所属主机ID: %d -> %d", originalHostID, dbItem.HostID))
	}
	if originalPort != dbItem.Port {
		changes = append(changes, fmt.Sprintf("端口: %d -> %d", originalPort, dbItem.Port))
	}
	if originalStatus != dbItem.Status {
		changes = append(changes, fmt.Sprintf("状态: %s -> %s", originalStatus, dbItem.Status))
	}
	if originalManager != dbItem.Manager {
		changes = append(changes, fmt.Sprintf("管理者: %s -> %s", originalManager, dbItem.Manager))
	}

	description := "更新了数据库: " + dbItem.Name
	if len(changes) > 0 {
		description += "，变更: " + strings.Join(changes, " | ")
	}

	CreateAuditLog(c, "update", "database", id, description)
	c.Redirect(http.StatusFound, "/databases")
}

func DeleteDatabase(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := models.DeleteDatabase(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to delete database"})
		return
	}

	CreateAuditLog(c, "delete", "database", id, "删除了数据库: ID="+strconv.Itoa(id))
	c.Redirect(http.StatusFound, "/databases")
}
