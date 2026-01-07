package handlers

import (
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"ops_manager/models"
)

// 初始化示例数据
func InitSampleData() {
	// 添加管理员用户
	models.Users[1] = &models.User{
		ID:        1,
		Username:  "admin",
		Password:  "123",
		Role:      "admin",
		Status:    "active",
		Creator:   "system",
		Manager:   "system",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	models.UserIDSeq = 2

	// 添加主机示例数据
	models.Hosts[1] = &models.Host{
		ID:        1,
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
	models.Hosts[2] = &models.Host{
		ID:        2,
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
	models.Hosts[3] = &models.Host{
		ID:        3,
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
	models.HostIDSeq = 4

	// 添加数据库示例数据
	models.Databases[1] = &models.Database{
		ID:        1,
		Name:      "web_db",
		Type:      "MySQL",
		Version:   "8.0.28",
		HostID:    1,
		Port:      3306,
		Status:    "正常",
		Creator:   "admin",
		Manager:   "admin",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	models.Databases[2] = &models.Database{
		ID:        2,
		Name:      "user_db",
		Type:      "PostgreSQL",
		Version:   "14.3",
		HostID:    2,
		Port:      5432,
		Status:    "正常",
		Creator:   "admin",
		Manager:   "admin",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	models.Databases[3] = &models.Database{
		ID:        3,
		Name:      "log_db",
		Type:      "MongoDB",
		Version:   "5.0.8",
		HostID:    1,
		Port:      27017,
		Status:    "正常",
		Creator:   "admin",
		Manager:   "admin",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	models.DbIDSeq = 4

	// 添加CDN示例数据
	models.Cdns[1] = &models.CDN{
		ID:        1,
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
	models.Cdns[2] = &models.CDN{
		ID:        2,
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
	models.Cdns[3] = &models.CDN{
		ID:        3,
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
	models.CdnIDSeq = 4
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
		ID:          models.AuditIDSeq,
		ActionType:  actionType,
		ResourceType: resourceType,
		ResourceID:  resourceID,
		Description: description,
		Username:    username,
		IPAddress:   ipAddress,
		CreatedAt:   now,
	}
	
	models.AuditLogs[models.AuditIDSeq] = auditLog
	models.AuditIDSeq++
}
