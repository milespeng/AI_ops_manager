package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// InitDB 初始化数据库连接
func InitDB() error {
	dsn := "root:123456@tcp(127.0.0.1:3306)/ops_manager?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}

	// 设置连接池参数
	DB.SetMaxIdleConns(10)
	DB.SetMaxOpenConns(100)
	DB.SetConnMaxLifetime(time.Hour)

	// 测试连接
	err = DB.Ping()
	if err != nil {
		return fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Database connection established successfully")
	return nil
}

// CloseDB 关闭数据库连接
func CloseDB() {
	if DB != nil {
		DB.Close()
		log.Println("Database connection closed")
	}
}

// CreateTables 创建数据库表结构
func CreateTables() error {
	tables := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INT PRIMARY KEY AUTO_INCREMENT,
			username VARCHAR(50) UNIQUE NOT NULL,
			password VARCHAR(50) NOT NULL,
			role VARCHAR(20) NOT NULL,
			status VARCHAR(20) NOT NULL,
			creator VARCHAR(50) NOT NULL,
			manager VARCHAR(50) NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS hosts (
			id INT PRIMARY KEY AUTO_INCREMENT,
			hostname VARCHAR(100) UNIQUE NOT NULL,
			ip VARCHAR(50) UNIQUE NOT NULL,
			os VARCHAR(50) NOT NULL,
			cpu VARCHAR(50) NOT NULL,
			memory VARCHAR(50) NOT NULL,
			disk VARCHAR(50) NOT NULL,
			location VARCHAR(100) NOT NULL,
			status VARCHAR(20) NOT NULL,
			creator VARCHAR(50) NOT NULL,
			manager VARCHAR(50) NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS db_instances (
			id INT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(100) NOT NULL,
			type VARCHAR(50) NOT NULL,
			version VARCHAR(50) NOT NULL,
			host_id INT NOT NULL,
			port INT NOT NULL,
			status VARCHAR(20) NOT NULL,
			creator VARCHAR(50) NOT NULL,
			manager VARCHAR(50) NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL,
			FOREIGN KEY (host_id) REFERENCES hosts(id) ON DELETE CASCADE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS cdns (
			id INT PRIMARY KEY AUTO_INCREMENT,
			name VARCHAR(100) NOT NULL,
			provider VARCHAR(100) NOT NULL,
			domain VARCHAR(200) UNIQUE NOT NULL,
			cdn_domain VARCHAR(200) UNIQUE NOT NULL,
			status VARCHAR(20) NOT NULL,
			creator VARCHAR(50) NOT NULL,
			manager VARCHAR(50) NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS audit_logs (
			id INT PRIMARY KEY AUTO_INCREMENT,
			action_type VARCHAR(20) NOT NULL,
			resource_type VARCHAR(20) NOT NULL,
			resource_id INT NOT NULL,
			description TEXT NOT NULL,
			username VARCHAR(50) NOT NULL,
			ip_address VARCHAR(50) NOT NULL,
			created_at DATETIME NOT NULL
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}

	for _, table := range tables {
		_, err := DB.Exec(table)
		if err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}

	log.Println("Database tables created successfully")
	return nil
}
