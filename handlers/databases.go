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

// 数据库管理
func DatabasesList(c *gin.Context) {
	var dbList []models.Database
	for _, db := range models.Databases {
		dbList = append(dbList, *db)
	}

	hostDict := make(map[int]string)
	for _, host := range models.Hosts {
		hostDict[host.ID] = host.Hostname
	}

	c.HTML(http.StatusOK, "databases.html", gin.H{"Databases": dbList, "HostDict": hostDict})
}

func AddDatabaseForm(c *gin.Context) {
	session := sessions.Default(c)
	username, exists := session.Get("username").(string)
	if !exists {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	
	var hostList []models.Host
	for _, host := range models.Hosts {
		hostList = append(hostList, *host)
	}
	c.HTML(http.StatusOK, "add_database.html", gin.H{"Hosts": hostList, "Username": username})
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
		ID:        models.DbIDSeq,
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
	models.Databases[models.DbIDSeq] = newDB
	models.DbIDSeq++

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

	dbItem, exists := models.Databases[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Database not found"})
		return
	}

	var hostList []models.Host
	for _, host := range models.Hosts {
		hostList = append(hostList, *host)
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
		Hosts   []models.Host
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
		Hosts:   hostList,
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

	dbItem, exists := models.Databases[id]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Database not found"})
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

	delete(models.Databases, id)
	CreateAuditLog(c, "delete", "database", id, "删除了数据库: ID="+strconv.Itoa(id))
	c.Redirect(http.StatusFound, "/databases")
}