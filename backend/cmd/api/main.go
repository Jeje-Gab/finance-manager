package main

import (
	"database/sql"
	"fmt"
	"log"

	"finance-manager/config"
	"finance-manager/internal/handler"
	"finance-manager/internal/repository"
	"finance-manager/internal/usecase"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// Carregar configurações
	cfg := config.Load()

	// Conectar ao banco de dados
	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}
	defer db.Close()

	// Testar conexão
	if err := db.Ping(); err != nil {
		log.Fatalf("Erro ao pingar banco de dados: %v", err)
	}

	log.Println("✓ Conectado ao banco de dados PostgreSQL")

	// Inicializar repositories
	tagRepo := repository.NewTagRepository(db)
	if tagRepo != nil {

	}
	incomeRepo := repository.NewIncomeRepository(db)
	expenseRepo := repository.NewExpenseRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)

	// Inicializar use cases
	expenseUC := usecase.NewExpenseUseCase(expenseRepo)
	simulationUC := usecase.NewSimulationUseCase(dashboardRepo, expenseRepo, incomeRepo)

	// Inicializar handlers
	expenseHandler := handler.NewExpenseHandler(expenseUC)
	dashboardHandler := handler.NewDashboardHandler(dashboardRepo)

	// Configurar router Gin
	router := gin.Default()

	// Configurar CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Finance Manager API is running",
		})
	})

	// API Routes
	api := router.Group("/api")
	{
		// Tags
		tags := api.Group("/tags")
		{
			tags.GET("", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get all tags"}) })
			tags.POST("", func(c *gin.Context) { c.JSON(201, gin.H{"message": "Create tag"}) })
			tags.GET("/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get tag by ID"}) })
			tags.PUT("/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Update tag"}) })
			tags.DELETE("/:id", func(c *gin.Context) { c.JSON(204, gin.H{"message": "Delete tag"}) })
		}

		// Incomes
		incomes := api.Group("/incomes")
		{
			incomes.GET("", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get all incomes"}) })
			incomes.POST("", func(c *gin.Context) { c.JSON(201, gin.H{"message": "Create income"}) })
			incomes.GET("/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get income by ID"}) })
			incomes.PUT("/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Update income"}) })
			incomes.DELETE("/:id", func(c *gin.Context) { c.JSON(204, gin.H{"message": "Delete income"}) })
			incomes.GET("/period", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get incomes by period"}) })
		}

		// Expenses
		expenses := api.Group("/expenses")
		{
			expenses.GET("", expenseHandler.GetAll)
			expenses.POST("", expenseHandler.Create)
			expenses.GET("/:id", expenseHandler.GetByID)
			expenses.DELETE("/:id", expenseHandler.Delete)
			expenses.GET("/period", expenseHandler.GetByPeriod)
		}

		// Financial Goals
		goals := api.Group("/goals")
		{
			goals.GET("", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get all goals"}) })
			goals.POST("", func(c *gin.Context) { c.JSON(201, gin.H{"message": "Create goal"}) })
			goals.GET("/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Get goal by ID"}) })
			goals.PUT("/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "Update goal"}) })
			goals.DELETE("/:id", func(c *gin.Context) { c.JSON(204, gin.H{"message": "Delete goal"}) })
		}

		// Dashboard
		api.GET("/dashboard", dashboardHandler.GetDashboard)

		// Simulations
		api.POST("/simulations", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Simulate installment", "usecase": simulationUC})
		})

		// Export to Excel
		api.GET("/export/statement", func(c *gin.Context) {
			c.JSON(200, gin.H{"message": "Export statement to Excel"})
		})
	}

	// Iniciar servidor
	address := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("🚀 Servidor iniciado em http://%s\n", address)
	log.Printf("📊 API Endpoints disponíveis em http://%s/api\n", address)

	if err := router.Run(address); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
