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

// 主机管理
func HostsList(c *gin.Context) {
	// 获取用户角色
	session := sessions.Default(c)
	role, _ := session.Get("role").(string)

	hosts, err := models.GetAllHosts()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get hosts"})
		return
	}
	c.HTML(http.StatusOK, "hosts.html", gin.H{"Hosts": hosts, "UserRole": role})
}

func AddHostForm(c *gin.Context) {
	session := sessions.Default(c)
	username, exists := session.Get("username").(string)
	if !exists {
		c.Redirect(http.StatusFound, "/login")
		return
	}
	c.HTML(http.StatusOK, "add_host.html", gin.H{"Username": username})
}

func AddHost(c *gin.Context) {
	hostname := c.PostForm("hostname")
	ip := c.PostForm("ip")
	os := c.PostForm("os")
	cpu := c.PostForm("cpu")
	memory := c.PostForm("memory")
	disk := c.PostForm("disk")
	location := c.PostForm("location")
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
	newHost := &models.Host{
		Hostname:  hostname,
		IP:        ip,
		OS:        os,
		CPU:       cpu,
		Memory:    memory,
		Disk:      disk,
		Location:  location,
		Status:    status,
		Creator:   creator,
		Manager:   manager,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := models.CreateHost(newHost); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to add host"})
		return
	}

	CreateAuditLog(c, "create", "host", newHost.ID, "创建了主机: "+hostname)
	c.Redirect(http.StatusFound, "/hosts")
}

func EditHostForm(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	host, err := models.GetHostByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get host"})
		return
	}

	c.HTML(http.StatusOK, "edit_host.html", host)
}

func EditHost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	host, err := models.GetHostByID(id)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to get host"})
		return
	}

	// 保存原始值
	originalHostname := host.Hostname
	originalIP := host.IP
	originalOS := host.OS
	originalCPU := host.CPU
	originalMemory := host.Memory
	originalDisk := host.Disk
	originalLocation := host.Location
	originalStatus := host.Status
	originalManager := host.Manager

	// 更新值
	host.Hostname = c.PostForm("hostname")
	host.IP = c.PostForm("ip")
	host.OS = c.PostForm("os")
	host.CPU = c.PostForm("cpu")
	host.Memory = c.PostForm("memory")
	host.Disk = c.PostForm("disk")
	host.Location = c.PostForm("location")
	host.Status = c.PostForm("status")
	host.Creator = c.PostForm("creator")
	host.Manager = c.PostForm("manager")
	host.UpdatedAt = time.Now()

	// 保存到数据库
	if err := models.UpdateHost(host); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to update host"})
		return
	}

	// 生成变更描述
	changes := []string{}
	if originalHostname != host.Hostname {
		changes = append(changes, fmt.Sprintf("主机名: %s -> %s", originalHostname, host.Hostname))
	}
	if originalIP != host.IP {
		changes = append(changes, fmt.Sprintf("IP: %s -> %s", originalIP, host.IP))
	}
	if originalOS != host.OS {
		changes = append(changes, fmt.Sprintf("操作系统: %s -> %s", originalOS, host.OS))
	}
	if originalCPU != host.CPU {
		changes = append(changes, fmt.Sprintf("CPU: %s -> %s", originalCPU, host.CPU))
	}
	if originalMemory != host.Memory {
		changes = append(changes, fmt.Sprintf("内存: %s -> %s", originalMemory, host.Memory))
	}
	if originalDisk != host.Disk {
		changes = append(changes, fmt.Sprintf("磁盘: %s -> %s", originalDisk, host.Disk))
	}
	if originalLocation != host.Location {
		changes = append(changes, fmt.Sprintf("位置: %s -> %s", originalLocation, host.Location))
	}
	if originalStatus != host.Status {
		changes = append(changes, fmt.Sprintf("状态: %s -> %s", originalStatus, host.Status))
	}
	if originalManager != host.Manager {
		changes = append(changes, fmt.Sprintf("管理者: %s -> %s", originalManager, host.Manager))
	}

	description := "更新了主机: " + host.Hostname
	if len(changes) > 0 {
		description += "，变更: " + strings.Join(changes, " | ")
	}

	CreateAuditLog(c, "update", "host", id, description)
	c.Redirect(http.StatusFound, "/hosts")
}

func DeleteHost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := models.DeleteHost(id); err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{"Error": "Failed to delete host"})
		return
	}

	CreateAuditLog(c, "delete", "host", id, "删除了主机: ID="+strconv.Itoa(id))
	c.Redirect(http.StatusFound, "/hosts")
}
