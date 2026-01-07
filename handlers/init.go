package handlers

import (
	"fmt"
	"time"

	"ops_manager/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// 初始化示例数据
func InitSampleData() {
	// 检查是否已有用户数据
	users, err := models.GetAllUsers()
	if err != nil {
		fmt.Printf("Failed to get users: %v\n", err)
		return
	}

	// 如果没有用户数据，添加示例数据
	if len(users) == 0 {
		// 添加管理员用户
		adminUser := &models.User{
			Username:  "admin",
			Password:  "123",
			Role:      "admin",
			Status:    "active",
			Creator:   "system",
			Manager:   "system",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateUser(adminUser); err != nil {
			fmt.Printf("Failed to create admin user: %v\n", err)
			return
		}

		// 添加主机示例数据
		host1 := &models.Host{
			Hostname:  "web-server-01",
			IP:        "192.168.1.100",
			OS:        "CentOS 7.9",
			CPU:       "8核",
			Memory:    "16GB",
			Disk:      "500GB",
			Location:  "机房A",
			Status:    "正常",
			Creator:   "admin",
			Manager:   "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateHost(host1); err != nil {
			fmt.Printf("Failed to create host 1: %v\n", err)
			return
		}

		host2 := &models.Host{
			Hostname:  "db-server-01",
			IP:        "192.168.1.101",
			OS:        "Ubuntu 20.04",
			CPU:       "16核",
			Memory:    "64GB",
			Disk:      "2TB",
			Location:  "机房A",
			Status:    "正常",
			Creator:   "admin",
			Manager:   "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateHost(host2); err != nil {
			fmt.Printf("Failed to create host 2: %v\n", err)
			return
		}

		host3 := &models.Host{
			Hostname:  "test-server-01",
			IP:        "192.168.1.102",
			OS:        "Windows Server 2019",
			CPU:       "4核",
			Memory:    "8GB",
			Disk:      "200GB",
			Location:  "机房B",
			Status:    "正常",
			Creator:   "admin",
			Manager:   "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateHost(host3); err != nil {
			fmt.Printf("Failed to create host 3: %v\n", err)
			return
		}

		// 添加数据库示例数据
		db1 := &models.Database{
			Name:      "web_db",
			Type:      "MySQL",
			Version:   "8.0.28",
			HostID:    host1.ID,
			Port:      3306,
			Status:    "正常",
			Creator:   "admin",
			Manager:   "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateDatabase(db1); err != nil {
			fmt.Printf("Failed to create database 1: %v\n", err)
			return
		}

		db2 := &models.Database{
			Name:      "user_db",
			Type:      "PostgreSQL",
			Version:   "14.3",
			HostID:    host2.ID,
			Port:      5432,
			Status:    "正常",
			Creator:   "admin",
			Manager:   "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateDatabase(db2); err != nil {
			fmt.Printf("Failed to create database 2: %v\n", err)
			return
		}

		db3 := &models.Database{
			Name:      "log_db",
			Type:      "MongoDB",
			Version:   "5.0.8",
			HostID:    host1.ID,
			Port:      27017,
			Status:    "正常",
			Creator:   "admin",
			Manager:   "admin",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateDatabase(db3); err != nil {
			fmt.Printf("Failed to create database 3: %v\n", err)
			return
		}

		// 添加CDN示例数据
		cdn1 := &models.CDN{
			Name:      "主站CDN",
			Provider:  "阿里云",
			Domain:    "example.com",
			CDNDomain: "example.cdn.aliyun.com",
			Creator:   "admin",
			Manager:   "admin",
			Status:    "正常",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateCDN(cdn1); err != nil {
			fmt.Printf("Failed to create CDN 1: %v\n", err)
			return
		}

		cdn2 := &models.CDN{
			Name:      "图片CDN",
			Provider:  "腾讯云",
			Domain:    "img.example.com",
			CDNDomain: "img.example.cdn.qcloud.com",
			Creator:   "admin",
			Manager:   "admin",
			Status:    "正常",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateCDN(cdn2); err != nil {
			fmt.Printf("Failed to create CDN 2: %v\n", err)
			return
		}

		cdn3 := &models.CDN{
			Name:      "视频CDN",
			Provider:  "百度云",
			Domain:    "video.example.com",
			CDNDomain: "video.example.cdn.baidubce.com",
			Creator:   "admin",
			Manager:   "admin",
			Status:    "正常",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := models.CreateCDN(cdn3); err != nil {
			fmt.Printf("Failed to create CDN 3: %v\n", err)
			return
		}

		fmt.Println("Sample data initialized successfully")
	}
}

// 审计记录创建函数
func CreateAuditLog(c *gin.Context, actionType, resourceType string, resourceID int, description string) {
	session := sessions.Default(c)
	username, _ := session.Get("username").(string)
	if username == "" {
		username = "system"
	}

	ipAddress := c.ClientIP()

	now := time.Now()
	auditLog := &models.AuditLog{
		ActionType:   actionType,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Description:  description,
		Username:     username,
		IPAddress:    ipAddress,
		CreatedAt:    now,
	}

	if err := models.CreateAuditLog(auditLog); err != nil {
		fmt.Printf("Failed to create audit log: %v\n", err)
	}
}
