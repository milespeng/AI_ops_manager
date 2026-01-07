package handlers

import (
	"net/http"

	"ops_manager/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// 审计记录管理
func AuditLogsList(c *gin.Context) {
	// 检查用户角色，只有管理员可以访问审计记录
	session := sessions.Default(c)
	role, exists := session.Get("role").(string)
	if !exists || role != "admin" {
		c.HTML(http.StatusForbidden, "error.html", gin.H{"Error": "Permission denied. Only admin can access audit logs."})
		return
	}

	auditLogs, err := models.GetAllAuditLogs()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get audit logs"})
		return
	}
	c.HTML(http.StatusOK, "audit.html", gin.H{"AuditLogs": auditLogs, "UserRole": role})
}

// API路由
func ApiHosts(c *gin.Context) {
	hosts, err := models.GetAllHosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get hosts"})
		return
	}
	c.JSON(http.StatusOK, hosts)
}

func ApiDatabases(c *gin.Context) {
	databases, err := models.GetAllDatabases()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get databases"})
		return
	}
	c.JSON(http.StatusOK, databases)
}

func ApiCDNs(c *gin.Context) {
	cdns, err := models.GetAllCDNs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get CDNs"})
		return
	}
	c.JSON(http.StatusOK, cdns)
}

func ApiUsers(c *gin.Context) {
	users, err := models.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get users"})
		return
	}
	c.JSON(http.StatusOK, users)
}

func ApiAuditLogs(c *gin.Context) {
	// 检查用户角色，只有管理员可以访问审计记录
	session := sessions.Default(c)
	role, exists := session.Get("role").(string)
	if !exists || role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied. Only admin can access audit logs."})
		return
	}

	auditLogs, err := models.GetAllAuditLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get audit logs"})
		return
	}
	c.JSON(http.StatusOK, auditLogs)
}
