package routes

import (
	"html/template"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"ops_manager/handlers"
	"ops_manager/middleware"
)

// SetupRoutes 设置路由
func SetupRoutes(templates *template.Template) *gin.Engine {
	// 设置Gin模式
	gin.SetMode(gin.DebugMode)

	// 创建Gin引擎
	r := gin.Default()

	// 配置模板
	r.SetHTMLTemplate(templates)

	// 配置会话
	store := cookie.NewStore([]byte("secret_key"))
	r.Use(sessions.Sessions("mysession", store))

	// 静态文件服务
	r.Static("/static", "./static")

	// 认证路由
	r.GET("/login", handlers.LoginForm)
	r.POST("/login", handlers.Login)
	r.GET("/logout", handlers.Logout)

	// 受保护的路由
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// 首页
		protected.GET("/", handlers.Index)

		// 主机管理路由
		protected.GET("/hosts", handlers.HostsList)
		protected.GET("/hosts/add", handlers.AddHostForm)
		protected.POST("/hosts/add", handlers.AddHost)
		protected.GET("/hosts/edit/:id", handlers.EditHostForm)
		protected.POST("/hosts/edit/:id", handlers.EditHost)
		protected.GET("/hosts/delete/:id", handlers.DeleteHost)

		// 数据库管理路由
		protected.GET("/databases", handlers.DatabasesList)
		protected.GET("/databases/add", handlers.AddDatabaseForm)
		protected.POST("/databases/add", handlers.AddDatabase)
		protected.GET("/databases/edit/:id", handlers.EditDatabaseForm)
		protected.POST("/databases/edit/:id", handlers.EditDatabase)
		protected.GET("/databases/delete/:id", handlers.DeleteDatabase)

		// CDN管理路由
		protected.GET("/cdns", handlers.CdnsList)
		protected.GET("/cdns/add", handlers.AddCDNForm)
		protected.POST("/cdns/add", handlers.AddCDN)
		protected.GET("/cdns/edit/:id", handlers.EditCDNForm)
		protected.POST("/cdns/edit/:id", handlers.EditCDN)
		protected.GET("/cdns/delete/:id", handlers.DeleteCDN)

		// 用户管理路由
		protected.GET("/users", handlers.UsersList)
		protected.GET("/users/add", handlers.AddUserForm)
		protected.POST("/users/add", handlers.AddUser)
		protected.GET("/users/edit/:id", handlers.EditUserForm)
		protected.POST("/users/edit/:id", handlers.EditUser)
		protected.GET("/users/delete/:id", handlers.DeleteUser)

		// 审计记录路由
		protected.GET("/audit", handlers.AuditLogsList)

		// API路由
		protected.GET("/api/hosts", handlers.ApiHosts)
		protected.GET("/api/databases", handlers.ApiDatabases)
		protected.GET("/api/cdns", handlers.ApiCDNs)
		protected.GET("/api/users", handlers.ApiUsers)
		protected.GET("/api/audit", handlers.ApiAuditLogs)
	}

	return r
}
