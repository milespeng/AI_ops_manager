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
	ID           int       `json:"id"`
	ActionType   string    `json:"action_type"`   // create, update, delete
	ResourceType string    `json:"resource_type"` // user, host, database, cdn
	ResourceID   int       `json:"resource_id"`
	Description  string    `json:"description"`
	Username     string    `json:"username"`
	IPAddress    string    `json:"ip_address"`
	CreatedAt    time.Time `json:"created_at"`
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

// User相关数据库操作
func CreateUser(user *User) error {
	query := `INSERT INTO users (username, password, role, status, creator, manager, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := DB.Exec(query, user.Username, user.Password, user.Role, user.Status, user.Creator, user.Manager, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = int(id)
	return nil
}

func GetUserByID(id int) (*User, error) {
	query := `SELECT id, username, password, role, status, creator, manager, created_at, updated_at 
			  FROM users WHERE id = ?`
	row := DB.QueryRow(query, id)
	var user User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.Status, &user.Creator, &user.Manager, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByUsername(username string) (*User, error) {
	query := `SELECT id, username, password, role, status, creator, manager, created_at, updated_at 
			  FROM users WHERE username = ?`
	row := DB.QueryRow(query, username)
	var user User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.Status, &user.Creator, &user.Manager, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetAllUsers() ([]*User, error) {
	query := `SELECT id, username, password, role, status, creator, manager, created_at, updated_at 
			  FROM users`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.Status, &user.Creator, &user.Manager, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, &user)
	}
	return users, nil
}

func UpdateUser(user *User) error {
	query := `UPDATE users SET username = ?, password = ?, role = ?, status = ?, creator = ?, manager = ?, updated_at = ? 
			  WHERE id = ?`
	_, err := DB.Exec(query, user.Username, user.Password, user.Role, user.Status, user.Creator, user.Manager, user.UpdatedAt, user.ID)
	return err
}

func DeleteUser(id int) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// Host相关数据库操作
func CreateHost(host *Host) error {
	query := `INSERT INTO hosts (hostname, ip, os, cpu, memory, disk, location, status, creator, manager, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := DB.Exec(query, host.Hostname, host.IP, host.OS, host.CPU, host.Memory, host.Disk, host.Location, host.Status, host.Creator, host.Manager, host.CreatedAt, host.UpdatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	host.ID = int(id)
	return nil
}

func GetHostByID(id int) (*Host, error) {
	query := `SELECT id, hostname, ip, os, cpu, memory, disk, location, status, creator, manager, created_at, updated_at 
			  FROM hosts WHERE id = ?`
	row := DB.QueryRow(query, id)
	var host Host
	err := row.Scan(&host.ID, &host.Hostname, &host.IP, &host.OS, &host.CPU, &host.Memory, &host.Disk, &host.Location, &host.Status, &host.Creator, &host.Manager, &host.CreatedAt, &host.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &host, nil
}

func GetAllHosts() ([]*Host, error) {
	query := `SELECT id, hostname, ip, os, cpu, memory, disk, location, status, creator, manager, created_at, updated_at 
			  FROM hosts`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hosts []*Host
	for rows.Next() {
		var host Host
		err := rows.Scan(&host.ID, &host.Hostname, &host.IP, &host.OS, &host.CPU, &host.Memory, &host.Disk, &host.Location, &host.Status, &host.Creator, &host.Manager, &host.CreatedAt, &host.UpdatedAt)
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, &host)
	}
	return hosts, nil
}

func UpdateHost(host *Host) error {
	query := `UPDATE hosts SET hostname = ?, ip = ?, os = ?, cpu = ?, memory = ?, disk = ?, location = ?, status = ?, creator = ?, manager = ?, updated_at = ? 
			  WHERE id = ?`
	_, err := DB.Exec(query, host.Hostname, host.IP, host.OS, host.CPU, host.Memory, host.Disk, host.Location, host.Status, host.Creator, host.Manager, host.UpdatedAt, host.ID)
	return err
}

func DeleteHost(id int) error {
	query := `DELETE FROM hosts WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// Database相关数据库操作
func CreateDatabase(db *Database) error {
	query := `INSERT INTO db_instances (name, type, version, host_id, port, status, creator, manager, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := DB.Exec(query, db.Name, db.Type, db.Version, db.HostID, db.Port, db.Status, db.Creator, db.Manager, db.CreatedAt, db.UpdatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	db.ID = int(id)
	return nil
}

func GetDatabaseByID(id int) (*Database, error) {
	query := `SELECT id, name, type, version, host_id, port, status, creator, manager, created_at, updated_at 
			  FROM db_instances WHERE id = ?`
	row := DB.QueryRow(query, id)
	var database Database
	err := row.Scan(&database.ID, &database.Name, &database.Type, &database.Version, &database.HostID, &database.Port, &database.Status, &database.Creator, &database.Manager, &database.CreatedAt, &database.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &database, nil
}

func GetAllDatabases() ([]*Database, error) {
	query := `SELECT id, name, type, version, host_id, port, status, creator, manager, created_at, updated_at 
			  FROM db_instances`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var databases []*Database
	for rows.Next() {
		var database Database
		err := rows.Scan(&database.ID, &database.Name, &database.Type, &database.Version, &database.HostID, &database.Port, &database.Status, &database.Creator, &database.Manager, &database.CreatedAt, &database.UpdatedAt)
		if err != nil {
			return nil, err
		}
		databases = append(databases, &database)
	}
	return databases, nil
}

func UpdateDatabase(db *Database) error {
	query := `UPDATE db_instances SET name = ?, type = ?, version = ?, host_id = ?, port = ?, status = ?, creator = ?, manager = ?, updated_at = ? 
			  WHERE id = ?`
	_, err := DB.Exec(query, db.Name, db.Type, db.Version, db.HostID, db.Port, db.Status, db.Creator, db.Manager, db.UpdatedAt, db.ID)
	return err
}

func DeleteDatabase(id int) error {
	query := `DELETE FROM db_instances WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// CDN相关数据库操作
func CreateCDN(cdn *CDN) error {
	query := `INSERT INTO cdns (name, provider, domain, cdn_domain, status, creator, manager, created_at, updated_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := DB.Exec(query, cdn.Name, cdn.Provider, cdn.Domain, cdn.CDNDomain, cdn.Status, cdn.Creator, cdn.Manager, cdn.CreatedAt, cdn.UpdatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	cdn.ID = int(id)
	return nil
}

func GetCDNByID(id int) (*CDN, error) {
	query := `SELECT id, name, provider, domain, cdn_domain, status, creator, manager, created_at, updated_at 
			  FROM cdns WHERE id = ?`
	row := DB.QueryRow(query, id)
	var cdn CDN
	err := row.Scan(&cdn.ID, &cdn.Name, &cdn.Provider, &cdn.Domain, &cdn.CDNDomain, &cdn.Status, &cdn.Creator, &cdn.Manager, &cdn.CreatedAt, &cdn.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &cdn, nil
}

func GetAllCDNs() ([]*CDN, error) {
	query := `SELECT id, name, provider, domain, cdn_domain, status, creator, manager, created_at, updated_at 
			  FROM cdns`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cdns []*CDN
	for rows.Next() {
		var cdn CDN
		err := rows.Scan(&cdn.ID, &cdn.Name, &cdn.Provider, &cdn.Domain, &cdn.CDNDomain, &cdn.Status, &cdn.Creator, &cdn.Manager, &cdn.CreatedAt, &cdn.UpdatedAt)
		if err != nil {
			return nil, err
		}
		cdns = append(cdns, &cdn)
	}
	return cdns, nil
}

func UpdateCDN(cdn *CDN) error {
	query := `UPDATE cdns SET name = ?, provider = ?, domain = ?, cdn_domain = ?, status = ?, creator = ?, manager = ?, updated_at = ? 
			  WHERE id = ?`
	_, err := DB.Exec(query, cdn.Name, cdn.Provider, cdn.Domain, cdn.CDNDomain, cdn.Status, cdn.Creator, cdn.Manager, cdn.UpdatedAt, cdn.ID)
	return err
}

func DeleteCDN(id int) error {
	query := `DELETE FROM cdns WHERE id = ?`
	_, err := DB.Exec(query, id)
	return err
}

// AuditLog相关数据库操作
func CreateAuditLog(audit *AuditLog) error {
	query := `INSERT INTO audit_logs (action_type, resource_type, resource_id, description, username, ip_address, created_at) 
			  VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := DB.Exec(query, audit.ActionType, audit.ResourceType, audit.ResourceID, audit.Description, audit.Username, audit.IPAddress, audit.CreatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	audit.ID = int(id)
	return nil
}

func GetAllAuditLogs() ([]*AuditLog, error) {
	query := `SELECT id, action_type, resource_type, resource_id, description, username, ip_address, created_at 
			  FROM audit_logs ORDER BY created_at DESC`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var auditLogs []*AuditLog
	for rows.Next() {
		var audit AuditLog
		err := rows.Scan(&audit.ID, &audit.ActionType, &audit.ResourceType, &audit.ResourceID, &audit.Description, &audit.Username, &audit.IPAddress, &audit.CreatedAt)
		if err != nil {
			return nil, err
		}
		auditLogs = append(auditLogs, &audit)
	}
	return auditLogs, nil
}
