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
	Auth               *auth.Manager
	AuthService        handlers.AuthService
	UserManagement     handlers.UserManagementService
	Catalog            handlers.CatalogService
	Orders             handlers.OrderManagementService
	OrderClaim         handlers.OrderClaimService
	Products           handlers.ProductService
	Actions            handlers.ActionService
	Equipment          handlers.EquipmentService
	Dictionaries       handlers.DictionaryService
	CashRegisterModels handlers.CashRegisterModelService
	ClientEquipment    handlers.ClientEquipmentService
	Tasks              handlers.TaskManagementService
	TaskTypes          handlers.TaskTypeManagementService
	Barcodes           handlers.BarcodeService
	NomenclatureImport handlers.NomenclatureImportService
	Attachments        handlers.AttachmentManagementService
}

// New собирает HTTP-роутер на Gin.
//
// Бизнес-эндпоинты закрыты Auth- и ролевыми middleware. Если зависимость не
// передана, обработчик отвечает 501 (not implemented).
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
	exportOrdersHandler := gin.HandlerFunc(handlers.NotImplemented)
	createOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	getOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	setOrderStatusHandler := gin.HandlerFunc(handlers.NotImplemented)
	assignOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	completeItemHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateItemPriceHandler := gin.HandlerFunc(handlers.NotImplemented)
	addOrderProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	removeOrderProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	confirmPaymentHandler := gin.HandlerFunc(handlers.NotImplemented)
	issueEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	recordPaymentHandler := gin.HandlerFunc(handlers.NotImplemented)
	recordRefundHandler := gin.HandlerFunc(handlers.NotImplemented)
	addOrderExtraChargeHandler := gin.HandlerFunc(handlers.NotImplemented)
	removeOrderExtraChargeHandler := gin.HandlerFunc(handlers.NotImplemented)
	createReturnHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateReturnHandler := gin.HandlerFunc(handlers.NotImplemented)
	publicOrderHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Orders != nil {
		orderHandler := handlers.NewOrderManagementHandler(deps.Orders)
		listOrdersHandler = orderHandler.List
		exportOrdersHandler = orderHandler.ExportOrders
		createOrderHandler = orderHandler.Create
		getOrderHandler = orderHandler.Get
		updateOrderHandler = orderHandler.Update
		deleteOrderHandler = orderHandler.Delete
		setOrderStatusHandler = orderHandler.SetStatus
		assignOrderHandler = orderHandler.Assign
		completeItemHandler = orderHandler.CompleteItem
		updateItemPriceHandler = orderHandler.UpdateItemPrice
		addOrderProductHandler = orderHandler.AddProduct
		removeOrderProductHandler = orderHandler.RemoveProduct
		confirmPaymentHandler = orderHandler.ConfirmPayment
		issueEquipmentHandler = orderHandler.IssueEquipment
		recordPaymentHandler = orderHandler.RecordPayment
		recordRefundHandler = orderHandler.RecordRefund
		addOrderExtraChargeHandler = orderHandler.AddExtraCharge
		removeOrderExtraChargeHandler = orderHandler.RemoveExtraCharge
		createReturnHandler = orderHandler.CreateReturn
		updateReturnHandler = orderHandler.UpdateReturn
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
	createProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	assignProductTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	importProductsFrom1CHandler := gin.HandlerFunc(handlers.NotImplemented)
	generateBarcodeHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Products != nil {
		productHandler := handlers.NewProductHandler(deps.Products)
		listProductsHandler = productHandler.List
		getProductHandler = productHandler.Get
		createProductHandler = productHandler.Create
		updateProductHandler = productHandler.Update
		assignProductTypeHandler = productHandler.AssignType
	}
	if deps.NomenclatureImport != nil {
		importProductsFrom1CHandler = handlers.NewNomenclatureImportHandler(
			deps.NomenclatureImport,
		).Import
	}
	if deps.Barcodes != nil {
		generateBarcodeHandler = handlers.NewBarcodeHandler(deps.Barcodes).Generate
	}

	listActionsHandler := gin.HandlerFunc(handlers.NotImplemented)
	getActionHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Actions != nil {
		actionHandler := handlers.NewActionHandler(deps.Actions)
		listActionsHandler = actionHandler.List
		getActionHandler = actionHandler.Get
	}

	createEquipmentTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateEquipmentTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentTypesHandler := gin.HandlerFunc(handlers.NotImplemented)
	getEquipmentTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentFieldHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateEquipmentFieldHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteEquipmentFieldHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentOptionHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentOptionsHandler := gin.HandlerFunc(handlers.NotImplemented)
	listCashRegisterModelsHandler := gin.HandlerFunc(handlers.NotImplemented)
	listDictionariesHandler := gin.HandlerFunc(handlers.NotImplemented)
	getDictionaryHandler := gin.HandlerFunc(handlers.NotImplemented)
	createDictionaryHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateDictionaryHandler := gin.HandlerFunc(handlers.NotImplemented)
	listDictionaryItemsHandler := gin.HandlerFunc(handlers.NotImplemented)
	createDictionaryItemHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateDictionaryItemHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	getEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listEquipmentExemplarsHandler := gin.HandlerFunc(handlers.NotImplemented)
	createEquipmentExemplarHandler := gin.HandlerFunc(handlers.NotImplemented)
	getEquipmentExemplarHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateEquipmentExemplarHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteEquipmentExemplarHandler := gin.HandlerFunc(handlers.NotImplemented)
	createClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	getClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteClientEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Equipment != nil {
		itemHandler := handlers.NewEquipmentHandler(deps.Equipment)
		createEquipmentTypeHandler = itemHandler.CreateType
		updateEquipmentTypeHandler = itemHandler.UpdateType
		listEquipmentTypesHandler = itemHandler.ListTypes
		getEquipmentTypeHandler = itemHandler.GetType
		createEquipmentFieldHandler = itemHandler.CreateField
		updateEquipmentFieldHandler = itemHandler.UpdateField
		deleteEquipmentFieldHandler = itemHandler.DeleteField
		createEquipmentOptionHandler = itemHandler.CreateOption
		listEquipmentOptionsHandler = itemHandler.ListOptions
		createEquipmentHandler = itemHandler.Create
		listEquipmentHandler = itemHandler.List
		getEquipmentHandler = itemHandler.Get
		updateEquipmentHandler = itemHandler.Update
		listEquipmentExemplarsHandler = itemHandler.ListExemplars
		createEquipmentExemplarHandler = itemHandler.CreateExemplar
		getEquipmentExemplarHandler = itemHandler.GetExemplar
		updateEquipmentExemplarHandler = itemHandler.UpdateExemplar
		deleteEquipmentExemplarHandler = itemHandler.DeleteExemplar
	}
	if deps.CashRegisterModels != nil {
		cashRegisterModelHandler := handlers.NewCashRegisterModelHandler(deps.CashRegisterModels)
		listCashRegisterModelsHandler = cashRegisterModelHandler.List
	}
	if deps.Dictionaries != nil {
		dictionaryHandler := handlers.NewDictionaryHandler(deps.Dictionaries)
		listDictionariesHandler = dictionaryHandler.ListKinds
		getDictionaryHandler = dictionaryHandler.GetKind
		createDictionaryHandler = dictionaryHandler.CreateKind
		updateDictionaryHandler = dictionaryHandler.UpdateKind
		listDictionaryItemsHandler = dictionaryHandler.ListItems
		createDictionaryItemHandler = dictionaryHandler.CreateItem
		updateDictionaryItemHandler = dictionaryHandler.UpdateItem
	}
	if deps.ClientEquipment != nil {
		clientEquipmentHandler := handlers.NewClientEquipmentHandler(deps.ClientEquipment)
		createClientEquipmentHandler = clientEquipmentHandler.Create
		updateClientEquipmentHandler = clientEquipmentHandler.Update
		listClientEquipmentHandler = clientEquipmentHandler.List
		getClientEquipmentHandler = clientEquipmentHandler.Get
		deleteClientEquipmentHandler = clientEquipmentHandler.Delete
	}

	createTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	createStandaloneTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	listTasksHandler := gin.HandlerFunc(handlers.NotImplemented)
	getTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	claimTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	scanTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	addTaskProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	removeTaskServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateTaskProductQuantityHandler := gin.HandlerFunc(handlers.NotImplemented)
	removeTaskProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateTaskCompositionHandler := gin.HandlerFunc(handlers.NotImplemented)
	changeTaskServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateTaskServiceQuantityHandler := gin.HandlerFunc(handlers.NotImplemented)
	taskHistoryHandler := gin.HandlerFunc(handlers.NotImplemented)
	taskStatusHistoryHandler := gin.HandlerFunc(handlers.NotImplemented)
	taskEventsHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteTaskHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.Tasks != nil {
		taskHandler := handlers.NewTaskHandler(deps.Tasks)
		createTaskHandler = taskHandler.Create
		createStandaloneTaskHandler = taskHandler.CreateStandalone
		listTasksHandler = taskHandler.List
		getTaskHandler = taskHandler.Get
		claimTaskHandler = taskHandler.Claim
		scanTaskHandler = taskHandler.Scan
		addTaskProductHandler = taskHandler.AddProduct
		removeTaskServiceHandler = taskHandler.RemoveService
		updateTaskProductQuantityHandler = taskHandler.UpdateProductQuantity
		removeTaskProductHandler = taskHandler.RemoveProduct
		updateTaskHandler = taskHandler.Update
		updateTaskCompositionHandler = taskHandler.UpdateComposition
		changeTaskServiceHandler = taskHandler.ChangeService
		updateTaskServiceQuantityHandler = taskHandler.UpdateTaskServiceQuantity
		taskHistoryHandler = taskHandler.History
		taskStatusHistoryHandler = taskHandler.StatusHistory
		taskEventsHandler = taskHandler.Events
		deleteTaskHandler = taskHandler.Delete
	}

	listTaskTypesHandler := gin.HandlerFunc(handlers.NotImplemented)
	getTaskTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	createTaskTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateTaskTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	updateTaskTypeMetaHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteTaskTypeHandler := gin.HandlerFunc(handlers.NotImplemented)
	createTaskTypeFieldHandler := gin.HandlerFunc(handlers.NotImplemented)
	setTaskTypeFieldActiveHandler := gin.HandlerFunc(handlers.NotImplemented)
	createTaskTypeFieldOptionHandler := gin.HandlerFunc(handlers.NotImplemented)
	attachTaskTypeServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	detachTaskTypeServiceHandler := gin.HandlerFunc(handlers.NotImplemented)
	attachTaskTypeProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	detachTaskTypeProductHandler := gin.HandlerFunc(handlers.NotImplemented)
	attachTaskTypeEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	detachTaskTypeEquipmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listOrderAttachmentsHandler := gin.HandlerFunc(handlers.NotImplemented)
	uploadOrderAttachmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	listTaskAttachmentsHandler := gin.HandlerFunc(handlers.NotImplemented)
	uploadTaskAttachmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	downloadAttachmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	deleteAttachmentHandler := gin.HandlerFunc(handlers.NotImplemented)
	if deps.TaskTypes != nil {
		taskTypeHandler := handlers.NewTaskTypeHandler(deps.TaskTypes)
		listTaskTypesHandler = taskTypeHandler.List
		getTaskTypeHandler = taskTypeHandler.Get
		createTaskTypeHandler = taskTypeHandler.Create
		updateTaskTypeHandler = taskTypeHandler.Update
		updateTaskTypeMetaHandler = taskTypeHandler.UpdateMeta
		deleteTaskTypeHandler = taskTypeHandler.Delete
		createTaskTypeFieldHandler = taskTypeHandler.CreateField
		setTaskTypeFieldActiveHandler = taskTypeHandler.SetFieldActive
		createTaskTypeFieldOptionHandler = taskTypeHandler.CreateFieldOption
		attachTaskTypeServiceHandler = taskTypeHandler.AttachService
		detachTaskTypeServiceHandler = taskTypeHandler.DetachService
		attachTaskTypeProductHandler = taskTypeHandler.AttachProduct
		detachTaskTypeProductHandler = taskTypeHandler.DetachProduct
		attachTaskTypeEquipmentHandler = taskTypeHandler.AttachEquipment
		detachTaskTypeEquipmentHandler = taskTypeHandler.DetachEquipment
	}
	if deps.Attachments != nil {
		attachmentHandler := handlers.NewAttachmentHandler(deps.Attachments)
		listOrderAttachmentsHandler = attachmentHandler.ListOrder
		uploadOrderAttachmentHandler = attachmentHandler.UploadOrder
		listTaskAttachmentsHandler = attachmentHandler.ListTask
		uploadTaskAttachmentHandler = attachmentHandler.UploadTask
		downloadAttachmentHandler = attachmentHandler.Download
		deleteAttachmentHandler = attachmentHandler.Delete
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
			protected.POST(
				"/products",
				middleware.RequireManager(),
				createProductHandler,
			)
			protected.POST(
				"/products/assign-type",
				middleware.RequireManager(),
				assignProductTypeHandler,
			)
			protected.POST(
				"/products/import-from-1c",
				middleware.RequireManager(),
				importProductsFrom1CHandler,
			)
			protected.POST(
				"/barcodes/generate",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				generateBarcodeHandler,
			)
			protected.GET(
				"/products/:productID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getProductHandler,
			)
			protected.PATCH(
				"/products/:productID",
				middleware.RequireManager(),
				updateProductHandler,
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
			protected.PATCH(
				"/equipment-types/:typeID",
				middleware.RequireManager(),
				updateEquipmentTypeHandler,
			)
			protected.GET(
				"/cash-register-models",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				listCashRegisterModelsHandler,
			)
			protected.GET("/dictionaries", listDictionariesHandler)
			protected.GET("/dictionaries/:dictionaryID", getDictionaryHandler)
			protected.POST("/dictionaries", middleware.RequireManager(), createDictionaryHandler)
			protected.PATCH(
				"/dictionaries/:dictionaryID",
				middleware.RequireManager(),
				updateDictionaryHandler,
			)
			protected.GET("/dictionaries/:dictionaryID/items", listDictionaryItemsHandler)
			protected.POST(
				"/dictionaries/:dictionaryID/items",
				middleware.RequireManager(),
				createDictionaryItemHandler,
			)
			protected.PATCH(
				"/dictionaries/:dictionaryID/items/:itemID",
				middleware.RequireManager(),
				updateDictionaryItemHandler,
			)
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
				updateEquipmentFieldHandler,
			)
			protected.DELETE(
				"/equipment-types/:typeID/fields/:fieldID",
				middleware.RequireManager(),
				deleteEquipmentFieldHandler,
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
			protected.GET(
				"/equipment-exemplars",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				listEquipmentExemplarsHandler,
			)
			protected.POST(
				"/equipment-exemplars",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				createEquipmentExemplarHandler,
			)
			protected.GET(
				"/equipment-exemplars/:exemplarID",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				getEquipmentExemplarHandler,
			)
			protected.PATCH(
				"/equipment-exemplars/:exemplarID",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				updateEquipmentExemplarHandler,
			)
			protected.DELETE(
				"/equipment-exemplars/:exemplarID",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				deleteEquipmentExemplarHandler,
			)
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
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				createClientEquipmentHandler,
			)
			protected.GET(
				"/client-equipment/:clientEquipmentID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getClientEquipmentHandler,
			)
			protected.PATCH(
				"/client-equipment/:clientEquipmentID",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				updateClientEquipmentHandler,
			)
			protected.DELETE(
				"/client-equipment/:clientEquipmentID",
				middleware.RequireRole(
					domain.RoleEngineer,
					domain.RoleManager,
					domain.RoleAdmin,
				),
				deleteClientEquipmentHandler,
			)

			protected.GET(
				"/tasks",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				listTasksHandler,
			)
			protected.POST(
				"/tasks",
				middleware.RequireManager(),
				createStandaloneTaskHandler,
			)
			protected.GET(
				"/tasks/:taskID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getTaskHandler,
			)
			protected.POST("/tasks/:taskID/claim", middleware.RequireRole(domain.RoleEngineer), claimTaskHandler)
			protected.POST(
				"/tasks/:taskID/scan",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				scanTaskHandler,
			)
			protected.POST(
				"/tasks/:taskID/products",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				addTaskProductHandler,
			)
			protected.PATCH(
				"/tasks/:taskID/products/:productItemID/quantity",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateTaskProductQuantityHandler,
			)
			protected.DELETE(
				"/tasks/:taskID/products/:productItemID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				removeTaskProductHandler,
			)
			protected.PATCH(
				"/tasks/:taskID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateTaskHandler,
			)
			protected.PATCH(
				"/tasks/:taskID/composition",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateTaskCompositionHandler,
			)
			protected.PATCH(
				"/tasks/:taskID/service",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				changeTaskServiceHandler,
			)
			protected.PATCH(
				"/tasks/:taskID/services/:serviceID/quantity",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				updateTaskServiceQuantityHandler,
			)
			protected.DELETE(
				"/tasks/:taskID/services/:serviceID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				removeTaskServiceHandler,
			)
			protected.GET(
				"/tasks/:taskID/history",
				middleware.RequireManager(),
				taskHistoryHandler,
			)
			protected.GET(
				"/tasks/:taskID/status-history",
				middleware.RequireManager(),
				taskStatusHistoryHandler,
			)
			protected.GET(
				"/tasks/:taskID/events",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				taskEventsHandler,
			)
			protected.DELETE(
				"/tasks/:taskID",
				middleware.RequireManager(),
				deleteTaskHandler,
			)

			protected.GET(
				"/task-types",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				listTaskTypesHandler,
			)
			protected.GET(
				"/task-types/:taskTypeID",
				middleware.RequireRole(domain.RoleEngineer, domain.RoleManager, domain.RoleAdmin),
				getTaskTypeHandler,
			)
			protected.POST(
				"/task-types",
				middleware.RequireManager(),
				createTaskTypeHandler,
			)
			protected.PATCH(
				"/task-types/:taskTypeID",
				middleware.RequireManager(),
				updateTaskTypeHandler,
			)
			protected.PATCH(
				"/task-types/:taskTypeID/meta",
				middleware.RequireManager(),
				updateTaskTypeMetaHandler,
			)
			protected.DELETE(
				"/task-types/:taskTypeID",
				middleware.RequireManager(),
				deleteTaskTypeHandler,
			)
			protected.POST(
				"/task-types/:taskTypeID/fields",
				middleware.RequireManager(),
				createTaskTypeFieldHandler,
			)
			protected.PATCH(
				"/task-types/:taskTypeID/fields/:fieldID",
				middleware.RequireManager(),
				setTaskTypeFieldActiveHandler,
			)
			protected.POST(
				"/task-types/:taskTypeID/fields/:fieldID/options",
				middleware.RequireManager(),
				createTaskTypeFieldOptionHandler,
			)
			protected.POST(
				"/task-types/:taskTypeID/services",
				middleware.RequireManager(),
				attachTaskTypeServiceHandler,
			)
			protected.DELETE(
				"/task-types/:taskTypeID/services/:taskTypeServiceID",
				middleware.RequireManager(),
				detachTaskTypeServiceHandler,
			)
			protected.POST(
				"/task-types/:taskTypeID/products",
				middleware.RequireManager(),
				attachTaskTypeProductHandler,
			)
			protected.DELETE(
				"/task-types/:taskTypeID/products/:taskTypeProductID",
				middleware.RequireManager(),
				detachTaskTypeProductHandler,
			)
			protected.POST(
				"/task-types/:taskTypeID/equipment",
				middleware.RequireManager(),
				attachTaskTypeEquipmentHandler,
			)
			protected.DELETE(
				"/task-types/:taskTypeID/equipment/:equipmentID",
				middleware.RequireManager(),
				detachTaskTypeEquipmentHandler,
			)
			protected.GET(
				"/orders/:orderID/attachments",
				listOrderAttachmentsHandler,
			)
			protected.POST(
				"/orders/:orderID/attachments",
				uploadOrderAttachmentHandler,
			)
			protected.GET(
				"/tasks/:taskID/attachments",
				listTaskAttachmentsHandler,
			)
			protected.POST(
				"/tasks/:taskID/attachments",
				uploadTaskAttachmentHandler,
			)
			protected.GET(
				"/attachments/:attachmentID",
				downloadAttachmentHandler,
			)
			protected.DELETE(
				"/attachments/:attachmentID",
				deleteAttachmentHandler,
			)
			protected.GET("/notifications", handlers.ListNotifications)
			protected.GET("/notifications/unread-count", handlers.UnreadNotificationsCount)
			protected.PATCH("/notifications/:notificationID/read", handlers.MarkNotificationRead)
			protected.POST("/notifications/read-all", handlers.MarkAllNotificationsRead)

			protected.GET("/orders", listOrdersHandler)
			protected.GET("/orders/export", middleware.RequireManager(), exportOrdersHandler)
			protected.POST(
				"/orders",
				middleware.RequireRole(domain.RoleClient, domain.RoleManager, domain.RoleAdmin),
				createOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/tasks",
				middleware.RequireManager(),
				createTaskHandler,
			)
			protected.GET("/orders/:orderID", getOrderHandler)
			protected.DELETE(
				"/orders/:orderID",
				middleware.RequireAdmin(),
				deleteOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/claim",
				middleware.RequireManager(),
				claimHandler,
			)
			// Инженер заказ только просматривает: задачи он берёт из /tasks.
			protected.PATCH("/orders/:orderID", middleware.RequireManager(), updateOrderHandler)
			protected.POST(
				"/orders/:orderID/status",
				middleware.RequireManager(),
				setOrderStatusHandler,
			)
			protected.POST(
				"/orders/:orderID/assign",
				middleware.RequireManager(),
				assignOrderHandler,
			)
			protected.POST(
				"/orders/:orderID/items/:itemID/complete",
				middleware.RequireManager(),
				completeItemHandler,
			)
			protected.PATCH(
				"/orders/:orderID/items/:itemID/price",
				middleware.RequireManager(),
				updateItemPriceHandler,
			)
			protected.POST(
				"/orders/:orderID/products",
				middleware.RequireManager(),
				addOrderProductHandler,
			)
			protected.DELETE(
				"/orders/:orderID/products/:productID",
				middleware.RequireManager(),
				removeOrderProductHandler,
			)
			protected.POST(
				"/orders/:orderID/confirm-payment",
				middleware.RequireManager(),
				confirmPaymentHandler,
			)
			protected.POST(
				"/orders/:orderID/equipment/issue",
				middleware.RequireManager(),
				issueEquipmentHandler,
			)
			protected.POST(
				"/orders/:orderID/payments",
				middleware.RequireManager(),
				recordPaymentHandler,
			)
			protected.POST(
				"/orders/:orderID/refunds",
				middleware.RequireManager(),
				recordRefundHandler,
			)
			protected.POST(
				"/orders/:orderID/extra-charges",
				middleware.RequireManager(),
				addOrderExtraChargeHandler,
			)
			protected.DELETE(
				"/orders/:orderID/extra-charges/:extraID",
				middleware.RequireManager(),
				removeOrderExtraChargeHandler,
			)
			protected.POST(
				"/orders/:orderID/returns",
				middleware.RequireManager(),
				createReturnHandler,
			)
			protected.PATCH(
				"/orders/:orderID/returns/:returnID",
				middleware.RequireManager(),
				updateReturnHandler,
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
