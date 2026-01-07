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

// CDN管理
func CdnsList(c *gin.Context) {
	// 获取用户角色
	session := sessions.Default(c)
	role, _ := session.Get("role").(string)

	cdns, err := models.GetAllCDNs()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get CDNs"})
		return
	}
	c.HTML(http.StatusOK, "cdns.html", gin.H{"Cdns": cdns, "UserRole": role})
}

func AddCDNForm(c *gin.Context) {
	session := sessions.Default(c)
	username, exists := session.Get("username").(string)
	if !exists {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	c.HTML(http.StatusOK, "add_cdn.html", gin.H{"Username": username})
}

func AddCDN(c *gin.Context) {
	name := c.PostForm("name")
	provider := c.PostForm("provider")
	domain := c.PostForm("domain")
	cdnDomain := c.PostForm("cdn_domain")
	creator := c.PostForm("creator")
	manager := c.PostForm("manager")
	status := c.PostForm("status")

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
	newCDN := &models.CDN{
		Name:      name,
		Provider:  provider,
		Domain:    domain,
		CDNDomain: cdnDomain,
		Creator:   creator,
		Manager:   manager,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := models.CreateCDN(newCDN); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to add CDN"})
		return
	}

	CreateAuditLog(c, "create", "cdn", newCDN.ID, "创建了CDN: "+name)
	c.Redirect(http.StatusFound, "/cdns")
}

func EditCDNForm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	cdn, err := models.GetCDNByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get CDN"})
		return
	}

	c.HTML(http.StatusOK, "edit_cdn.html", cdn)
}

func EditCDN(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	cdn, err := models.GetCDNByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get CDN"})
		return
	}

	// 保存原始值
	originalName := cdn.Name
	originalProvider := cdn.Provider
	originalDomain := cdn.Domain
	originalCDNDomain := cdn.CDNDomain
	originalManager := cdn.Manager
	originalStatus := cdn.Status

	// 更新值
	cdn.Name = c.PostForm("name")
	cdn.Provider = c.PostForm("provider")
	cdn.Domain = c.PostForm("domain")
	cdn.CDNDomain = c.PostForm("cdn_domain")
	cdn.Manager = c.PostForm("manager")
	cdn.Status = c.PostForm("status")
	cdn.UpdatedAt = time.Now()

	// 保存到数据库
	if err := models.UpdateCDN(cdn); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to update CDN"})
		return
	}

	// 生成变更描述
	changes := []string{}
	if originalName != cdn.Name {
		changes = append(changes, fmt.Sprintf("名称: %s -> %s", originalName, cdn.Name))
	}
	if originalProvider != cdn.Provider {
		changes = append(changes, fmt.Sprintf("提供商: %s -> %s", originalProvider, cdn.Provider))
	}
	if originalDomain != cdn.Domain {
		changes = append(changes, fmt.Sprintf("域名: %s -> %s", originalDomain, cdn.Domain))
	}
	if originalCDNDomain != cdn.CDNDomain {
		changes = append(changes, fmt.Sprintf("CDN域名: %s -> %s", originalCDNDomain, cdn.CDNDomain))
	}
	if originalManager != cdn.Manager {
		changes = append(changes, fmt.Sprintf("管理者: %s -> %s", originalManager, cdn.Manager))
	}
	if originalStatus != cdn.Status {
		changes = append(changes, fmt.Sprintf("状态: %s -> %s", originalStatus, cdn.Status))
	}

	description := "更新了CDN: " + cdn.Name
	if len(changes) > 0 {
		description += "，变更: " + strings.Join(changes, " | ")
	}

	CreateAuditLog(c, "update", "cdn", id, description)
	c.Redirect(http.StatusFound, "/cdns")
}

func DeleteCDN(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := models.DeleteCDN(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to delete CDN"})
		return
	}

	CreateAuditLog(c, "delete", "cdn", id, "删除了CDN: ID="+strconv.Itoa(id))
	c.Redirect(http.StatusFound, "/cdns")
}
