package main

import (
	"database/sql"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	"backend-hexagonal-cqrs/config"
	"backend-hexagonal-cqrs/contexts/users/application"
	"backend-hexagonal-cqrs/contexts/users/domain"
	"backend-hexagonal-cqrs/contexts/users/infrastructure"
)

func main() {
	// 1. Cargar configuración
	cfg := config.New()

	// 2. Conectar PostgreSQL
	db, err := sql.Open("postgres", cfg.GetDBConnectionString())
	if err != nil {
		log.Fatal("Error conectando a PostgreSQL:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("PostgreSQL no responde:", err)
	}
	log.Println("✅ PostgreSQL conectado")

	// 3. Crear adaptadores
	userRepo := infrastructure.NewPostgresUserRepository(db)
	eventBus := &FakeEventBus{}
	featureFlags := &FakeFeatureFlags{}

	// Crear caso de uso
	createUserUseCase := application.NewCreateUserUseCase(userRepo, eventBus, featureFlags)

	// Peticion del caso 
	getUserQuery := application.NewGetUserQueryHandler(userRepo)

	// Crear handler HTTP
	userHandler := infrastructure.NewUserHTTPHandler(createUserUseCase,getUserQuery )

	// Configurar API
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	{
		api.POST("/users", userHandler.CreateUser)
		api.GET("/users/:id", userHandler.GetUser) 
	}

	// 7. Iniciar servidor
	log.Printf("🚀 Servidor corriendo en puerto %s\n", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Error iniciando servidor:", err)
	}
}

// FakeEventBus simple que solo loguea
type FakeEventBus struct{}

func (b *FakeEventBus) Publish(event domain.DomainEvent) error {
	log.Println("📨 Evento publicado (fake):", event.EventName())
	return nil
}

// FakeFeatureFlags simple
type FakeFeatureFlags struct{}

func (f *FakeFeatureFlags) IsEnabled(tenantID, featureName string) bool {
	if tenantID == "tenant-1" && featureName == "display_name" {
		return true
	}
	return false
}
