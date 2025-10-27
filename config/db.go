package config

import "fmt"

// Config tiene toda la configuración
type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	
	RabbitMQURL   string
	RabbitMQQueue string
	
	ServerPort string
}

// New crea la configuración con valores por defecto
func New() *Config {
	return &Config{
		DBHost:     "localhost",
		DBPort:     5436,
		DBUser:     "postgres",
		DBPassword: "2060",
		DBName:     "postgres",
		DBSSLMode:  "disable",
		
		RabbitMQURL:   "amqp://guest:guest@localhost:5672/",
		RabbitMQQueue: "user_commands",
		
		ServerPort: "8090",
	}
}

// GetDBConnectionString genera el string de conexión
func (c *Config) GetDBConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}