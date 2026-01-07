package models

import "time"

// 数据模型
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	Creator   string    `json:"creator"`
	Manager   string    `json:"manager"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Host struct {
	ID        int       `json:"id"`
	Hostname  string    `json:"hostname"`
	IP        string    `json:"ip"`
	OS        string    `json:"os"`
	CPU       string    `json:"cpu"`
	Memory    string    `json:"memory"`
	Disk      string    `json:"disk"`
	Location  string    `json:"location"`
	Status    string    `json:"status"`
	Creator   string    `json:"creator"`
	Manager   string    `json:"manager"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Database struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Version   string    `json:"version"`
	HostID    int       `json:"host_id"`
	Port      int       `json:"port"`
	Status    string    `json:"status"`
	Creator   string    `json:"creator"`
	Manager   string    `json:"manager"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CDN struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Provider  string    `json:"provider"`
	Domain    string    `json:"domain"`
	CDNDomain string    `json:"cdn_domain"`
	Creator   string    `json:"creator"`
	Manager   string    `json:"manager"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID          int       `json:"id"`
	ActionType  string    `json:"action_type"` // create, update, delete
	ResourceType string    `json:"resource_type"` // user, host, database, cdn
	ResourceID  int       `json:"resource_id"`
	Description string    `json:"description"`
	Username    string    `json:"username"`
	IPAddress   string    `json:"ip_address"`
	CreatedAt   time.Time `json:"created_at"`
}

// 内存数据库
var (
	Users      = make(map[int]*User)
	Hosts      = make(map[int]*Host)
	Databases  = make(map[int]*Database)
	Cdns       = make(map[int]*CDN)
	AuditLogs  = make(map[int]*AuditLog)
	UserIDSeq  = 1
	HostIDSeq  = 1
	DbIDSeq    = 1
	CdnIDSeq   = 1
	AuditIDSeq = 1
)
