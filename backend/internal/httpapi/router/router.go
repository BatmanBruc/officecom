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
	Auth            *auth.Manager
	AuthService     handlers.AuthService
	UserManagement  handlers.UserManagementService
	Catalog         handlers.CatalogService
	Orders          handlers.OrderManagementService
	OrderClaim      handlers.OrderClaimService
	Products        handlers.ProductService
	Actions         handlers.ActionService
	Equipment       handlers.EquipmentService
	ClientEquipment handlers.ClientEquipmentService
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

	r.GET("/health", handlers.Health(db))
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
	setOrderStatusHandler := gin.HandlerFunc(handlers.NotImplemented)
	takeOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	assignOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	completeOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	completeItemHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateItemPriceHandler := gin.HandlerFunc(handlers.NotImplemented)
	cancelOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	confirmPaymentHandler := gin.HandlerFunc(handlers.NotImplemented)
	publicOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Orders != nil {
		orderHandler := handlers.NewOrderManagementHandler(deps.Orders)
		listOrdersHandler = orderHandler.List
		createOrderHandler = orderHandler.Create
		getOrderHandler = orderHandler.Get
		updateOrderHandler = orderHandler.Update
		setOrderStatusHandler = orderHandler.SetStatus
		takeOrderHandler = orderHandler.Take
		assignOrderHandler = orderHandler.Assign
		completeOrderHandler = orderHandler.Complete
		completeItemHandler = orderHandler.CompleteItem
		updateItemPriceHandler = orderHandler.UpdateItemPrice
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

	listProductsHandler := gin.HandlerFunc(handlers.NotImplemented)
	getProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Products != nil {
		productHandler := handlers.NewProductHandler(deps.Products)
		listProductsHandler = productHandler.List
		getProductHandler = productHandler.Get
	}

	listActionsHandler := gin.HandlerFunc(handlers.NotImplemented)
	getActionHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Actions != nil {
		actionHandler := handlers.NewActionHandler(deps.Actions)
		listActionsHandler = actionHandler.List
		getActionHandler = actionHandler.Get
	}

	createEquipmentTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentTypesHandler := gin.HandlerFunc(handlers.NotImplemented)
	getEquipmentTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentFieldHandler := gin.HandlerFunc(handlers.NotImplemented)
	setEquipmentFieldActiveHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentOptionHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentOptionsHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	getEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	createClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	getClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Equipment != nil {
		itemHandler := handlers.NewEquipmentHandler(deps.Equipment)
		createEquipmentTypeHandler = itemHandler.CreateType
		listEquipmentTypesHandler = itemHandler.ListTypes
		getEquipmentTypeHandler = itemHandler.GetType
		createEquipmentFieldHandler = itemHandler.CreateField
		setEquipmentFieldActiveHandler = itemHandler.SetFieldActive
		createEquipmentOptionHandler = itemHandler.CreateOption
		listEquipmentOptionsHandler = itemHandler.ListOptions
		createEquipmentHandler = itemHandler.Create
		listEquipmentHandler = itemHandler.List
		getEquipmentHandler = itemHandler.Get
		updateEquipmentHandler = itemHandler.Update
	}
	if deps.ClientEquipment != nil {
		clientEquipmentHandler := handlers.NewClientEquipmentHandler(deps.ClientEquipment)
		createClientEquipmentHandler = clientEquipmentHandler.Create
		listClientEquipmentHandler = clientEquipmentHandler.List
		getClientEquipmentHandler = clientEquipmentHandler.Get
		deleteClientEquipmentHandler = clientEquipmentHandler.Delete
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

			protected.GET(
				"/products",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				listProductsHandler,
			)
			protected.GET(
				"/products/:productID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getProductHandler,
			)
			protected.GET(
				"/actions",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				listActionsHandler,
			)
			protected.GET(
				"/actions/:actionID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getActionHandler,
			)

			protected.GET("/equipment-types", listEquipmentTypesHandler)
			protected.POST("/equipment-types", middleware.RequireManager(), createEquipmentTypeHandler)
			protected.GET("/equipment-types/:typeID", getEquipmentTypeHandler)
			protected.POST(
				"/equipment-types/:typeID/fields",
				middleware.RequireManager(),
				createEquipmentFieldHandler,
			)
			protected.PATCH(
				"/equipment-types/:typeID/fields/:fieldID",
				middleware.RequireManager(),
				setEquipmentFieldActiveHandler,
			)
			protected.POST(
				"/equipment-types/:typeID/fields/:fieldID/options",
				middleware.RequireManager(),
				createEquipmentOptionHandler,
			)
			protected.GET(
				"/equipment-types/:typeID/fields/:fieldID/options",
				listEquipmentOptionsHandler,
			)
			protected.GET("/equipment", listEquipmentHandler)
			protected.POST(
				"/equipment",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				createEquipmentHandler,
			)
			protected.GET("/equipment/:equipmentID", getEquipmentHandler)
			protected.PATCH(
				"/equipment/:equipmentID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateEquipmentHandler,
			)

			protected.GET(
				"/client-equipment",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				listClientEquipmentHandler,
			)
			protected.POST(
				"/client-equipment",
				middleware.RequireManager(),
				createClientEquipmentHandler,
			)
			protected.GET(
				"/client-equipment/:clientEquipmentID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getClientEquipmentHandler,
			)
			protected.DELETE(
				"/client-equipment/:clientEquipmentID",
				middleware.RequireManager(),
				deleteClientEquipmentHandler,
			)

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
				"/orders/:orderID/status",
				middleware.RequireManager(),
				setOrderStatusHandler,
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
			protected.PATCH(
				"/orders/:orderID/items/:itemID/price",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateItemPriceHandler,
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
