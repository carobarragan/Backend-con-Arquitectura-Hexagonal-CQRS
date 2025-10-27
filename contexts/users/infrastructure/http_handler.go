package infrastructure

import (
	"backend-hexagonal-cqrs/contexts/users/application"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserHTTPHandler maneja peticiones HTTP de usuarios.
// Adaptador entre Gin y la capa de aplicación.
type UserHTTPHandler struct {
	createUserUseCase *application.CreateUserUseCase
	getUserQuery      *application.GetUserQueryHandler 
}

// NewUserHTTPHandler crea un handler con inyección de dependencias
func NewUserHTTPHandler(
	createUseCase *application.CreateUserUseCase,
	getUserQuery *application.GetUserQueryHandler,
) *UserHTTPHandler {
	return &UserHTTPHandler{
		createUserUseCase: createUseCase,
		getUserQuery: getUserQuery,
	}

}

// CreateUserRequest es el DTO del body del POST
// Define que espera recibir la API y cómo validarlo
type CreateUserRequest struct {
	Name        string `json:"name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"display_name"`
}

// CreateUserResponse es el DTO de la respuesta exitosa
// Define que retorna la API al cliente
type CreateUserResponse struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
}


func (h *UserHTTPHandler) CreateUser(c *gin.Context) {
	// Extraer headers
	tenantID := c.GetHeader("X-Tenant-Id")
	if tenantID == "" {
		// JSON retorna respuesta con status code
		c.JSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-Id header is required"})
		return
	}
	// Correlation ID para trazabilidad
	correlationID := c.GetHeader("X-Correlation-Id")
	if correlationID == "" {
		correlationID = generateCorrelationID()
	}
	
	// Idempotency Key para evitar duplicados
	idempotencyKey := c.GetHeader("X-Idempotency-Key")
	if idempotencyKey == "" {
		idempotencyKey = generateCorrelationID() // Generar si no viene
	}
	
	// Parsear y validar  body
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// Crear comando
	command := application.CreateUserCommand{
		TenantID:       tenantID,
		Name:           req.Name,
		Email:          req.Email,
		Password:       req.Password,
		DisplayName:    req.DisplayName,
		CorrelationID:  correlationID,
		IdempotencyKey: idempotencyKey,
	}
	
	// Ejecutar caso de uso
	result, err := h.createUserUseCase.Execute(command)
	if err != nil {
		// Si falla, retorna error de validación
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// Retornar respuesta
	response := CreateUserResponse{
		UserID: result.UserID,
		Email:  result.Email,
	}
	// Determinar status code
	status := http.StatusCreated
	if !result.WasCreated {
		status = http.StatusOK
	}
	
	c.JSON(status, response)
}

func generateCorrelationID() string {
	return "corr-" + randomString(16)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}

func (h *UserHTTPHandler) GetUser(c *gin.Context) {
	// Extraer tenant
	tenantID := c.GetHeader("X-Tenant-Id")
	if tenantID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-Id header is required"})
		return
	}

	// Extraer ID de la URL
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	// Convertir a int
	var id int
	if _, err := fmt.Sscanf(userID, "%d", &id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	// Crear query
	query := application.GetUserQuery{
		TenantID: tenantID,
		UserID:   id,
	}

	// Ejecutar query
	result, err := h.getUserQuery.Handle(query)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}