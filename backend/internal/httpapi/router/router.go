// Package router собирает HTTP-роутер приложения.
package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"officecom/backend/internal/auth"
	"officecom/backend/internal/config"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/httpapi/handlers"
	"officecom/backend/internal/httpapi/middleware"
	"officecom/backend/internal/httpapi/response"
)

// Dependencies — сервисы, доступные HTTP-слою.
type Dependencies struct {
	Auth           *auth.Manager
	AuthService    handlers.AuthService
	UserManagement handlers.UserManagementService
	Catalog        handlers.CatalogService
	Orders         handlers.OrderManagementService
	OrderClaim     handlers.OrderClaimService
}

// New собирает HTTP-роутер на Gin.
//
// Бизнес-эндпоинты пока зарегистрированы заглушками (501): контракт API
// зафиксирован, реализация добавляется следующим этапом. Маршруты уже закрыты
// Auth- и ролевыми middleware.
func New(
	cfg *config.Config,
	db *gorm.DB,
	log *slog.Logger,
	deps Dependencies,
) http.Handler {
	setGinMode(cfg.Env)

	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Warn("failed to disable trusted proxies", "error", err)
	}

	r.Use(
		middleware.RequestID(),
		middleware.CORS(cfg.CORSOrigins),
		middleware.RequestLogger(log),
		middleware.Timeout(30*time.Second),
		middleware.Recoverer(log),
	)

	r.GET("/healthz", handlers.Healthz)
	r.GET("/readyz", handlers.Readyz(db))

	tokens := deps.Auth
	if tokens == nil {
		tokens = auth.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	}
	authRequired := middleware.Auth(tokens)

	claimHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.OrderClaim != nil {
		claimHandler = handlers.NewOrderHandler(deps.OrderClaim).ClaimOrder
	}

	listOrdersHandler := gin.HandlerFunc(handlers.NotImplemented)
	createOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	getOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	takeOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	assignOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	completeOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	completeItemHandler := gin.HandlerFunc(handlers.NotImplemented)
	cancelOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	confirmPaymentHandler := gin.HandlerFunc(handlers.NotImplemented)
	publicOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Orders != nil {
		orderHandler := handlers.NewOrderManagementHandler(deps.Orders)
		listOrdersHandler = orderHandler.List
		createOrderHandler = orderHandler.Create
		getOrderHandler = orderHandler.Get
		updateOrderHandler = orderHandler.Update
		takeOrderHandler = orderHandler.Take
		assignOrderHandler = orderHandler.Assign
		completeOrderHandler = orderHandler.Complete
		completeItemHandler = orderHandler.CompleteItem
		cancelOrderHandler = orderHandler.Cancel
		confirmPaymentHandler = orderHandler.ConfirmPayment
		publicOrderHandler = orderHandler.Public
	}

	var authHandler *handlers.AuthHandler
	if deps.AuthService != nil {
		authHandler = handlers.NewAuthHandler(deps.AuthService, !cfg.IsProduction())
	}

	listServicesHandler := gin.HandlerFunc(handlers.NotImplemented)
	getServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	createServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Catalog != nil {
		catalogHandler := handlers.NewCatalogHandler(deps.Catalog)
		listServicesHandler = catalogHandler.List
		getServiceHandler = catalogHandler.Get
		createServiceHandler = catalogHandler.Create
		updateServiceHandler = catalogHandler.Update
	}

	createUserHandler := gin.HandlerFunc(handlers.NotImplemented)
	listUsersHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateUserHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateCompetenciesHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.UserManagement != nil {
		userHandler := handlers.NewUserManagementHandler(deps.UserManagement)
		createUserHandler = userHandler.CreateUser
		listUsersHandler = userHandler.ListUsers
		updateUserHandler = userHandler.UpdateUser
		updateCompetenciesHandler = userHandler.UpdateCompetencies
	}

	registerHandler := gin.HandlerFunc(handlers.NotImplemented)
	loginHandler := gin.HandlerFunc(handlers.NotImplemented)
	refreshHandler := gin.HandlerFunc(handlers.NotImplemented)
	logoutHandler := gin.HandlerFunc(handlers.NotImplemented)
	meHandler := gin.HandlerFunc(handlers.NotImplemented)
	changePasswordHandler := gin.HandlerFunc(handlers.NotImplemented)
	resetRequestHandler := gin.HandlerFunc(handlers.NotImplemented)
	resetConfirmHandler := gin.HandlerFunc(handlers.NotImplemented)
	if authHandler != nil {
		registerHandler = authHandler.Register
		loginHandler = authHandler.Login
		refreshHandler = authHandler.Refresh
		logoutHandler = authHandler.Logout
		meHandler = authHandler.Me
		changePasswordHandler = authHandler.ChangePassword
		resetRequestHandler = authHandler.RequestPasswordReset
		resetConfirmHandler = authHandler.ResetPassword
	}

	api := r.Group("/api/v1")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", registerHandler)
			authGroup.POST("/login", loginHandler)
			authGroup.POST("/refresh", refreshHandler)
			authGroup.POST("/logout", authRequired, logoutHandler)
			authGroup.GET("/me", authRequired, meHandler)
			authGroup.POST("/change-password", authRequired, changePasswordHandler)
			authGroup.POST("/password-reset/request", resetRequestHandler)
			authGroup.POST("/reset-password", resetConfirmHandler)
			// Совместимый алиас; канонический путь — /auth/reset-password.
			authGroup.POST("/password-reset/confirm", resetConfirmHandler)
		}

		protected := api.Group("")
		protected.Use(authRequired)
		{
			protected.GET("/services", listServicesHandler)
			protected.POST("/services", middleware.RequireManager(), createServiceHandler)
			protected.GET("/services/:serviceID", getServiceHandler)
			protected.PATCH("/services/:serviceID", middleware.RequireManager(), updateServiceHandler)

			protected.GET("/users", middleware.RequireManager(), listUsersHandler)
			protected.POST("/users", middleware.RequireManager(), createUserHandler)
			protected.PATCH("/users/:userID", middleware.RequireAdmin(), updateUserHandler)
			protected.PUT("/users/:userID/competencies", middleware.RequireManager(), updateCompetenciesHandler)

			protected.GET("/notifications", handlers.ListNotifications)
			protected.GET("/notifications/unread-count", handlers.UnreadNotificationsCount)
			protected.PATCH("/notifications/:notificationID/read", handlers.MarkNotificationRead)
			protected.POST("/notifications/read-all", handlers.MarkAllNotificationsRead)

			protected.GET("/orders", listOrdersHandler)
			protected.POST(
				"/orders",
				middleware.RequireRole(domain.RoleClient, domain.RoleManager, domain.RoleAdmin),
				createOrderHandler,
			)
			protected.GET("/orders/:orderID", getOrderHandler)
			protected.POST(
				"/orders/:orderID/claim",
				middleware.RequireManager(),
				claimHandler,
			)
			protected.PATCH(
				"/orders/:orderID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/take",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleAdmin),
				takeOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/assign",
				middleware.RequireManager(),
				assignOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/complete",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				completeOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/items/:itemID/complete",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				completeItemHandler,
			)
			protected.POST(
				"/orders/:orderID/cancel",
				middleware.RequireRole(domain.RoleClient, domain.RoleManager, domain.RoleAdmin),
				cancelOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/confirm-payment",
				middleware.RequireManager(),
				confirmPaymentHandler,
			)
			protected.POST(
				"/orders/:orderID/payment",
				middleware.RequireClient(),
				handlers.PayOrder,
			)
		}

		api.GET("/public/orders/:token", publicOrderHandler)
	}

	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "not_found", "Ресурс не найден")
	})
	r.NoMethod(func(c *gin.Context) {
		response.Error(c, http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
	})

	return r
}

func setGinMode(env string) {
	switch env {
	case "production":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
}
