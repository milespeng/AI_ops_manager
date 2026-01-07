package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"ops_manager/models"
)

// 审计记录管理
func AuditLogsList(c *gin.Context) {
	var auditList []models.AuditLog
	for _, audit := range models.AuditLogs {
		auditList = append(auditList, *audit)
	}
	c.HTML(http.StatusOK, "audit.html", gin.H{"AuditLogs": auditList})
}

// API路由
func ApiHosts(c *gin.Context) {
	var hostList []models.Host
	for _, host := range models.Hosts {
		hostList = append(hostList, *host)
	}
	c.JSON(http.StatusOK, hostList)
}

func ApiDatabases(c *gin.Context) {
	var dbList []models.Database
	for _, db := range models.Databases {
		dbList = append(dbList, *db)
	}
	c.JSON(http.StatusOK, dbList)
}

func ApiCDNs(c *gin.Context) {
	var cdnList []models.CDN
	for _, cdn := range models.Cdns {
		cdnList = append(cdnList, *cdn)
	}
	c.JSON(http.StatusOK, cdnList)
}

func ApiUsers(c *gin.Context) {
	var userList []models.User
	for _, user := range models.Users {
		userList = append(userList, *user)
	}
	c.JSON(http.StatusOK, userList)
}

func ApiAuditLogs(c *gin.Context) {
	var auditList []models.AuditLog
	for _, audit := range models.AuditLogs {
		auditList = append(auditList, *audit)
	}
	c.JSON(http.StatusOK, auditList)
}