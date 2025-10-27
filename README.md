# Backend Hexagonal + CQRS

API REST con Arquitectura Hexagonal y CQRS para gestión de usuarios.

## 🚀 Instalación

```bash
# 1. Instalar dependencias
go mod download

# 2. Crear tabla en PostgreSQL
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    tenant_id VARCHAR(100) NOT NULL,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    display_name VARCHAR(100),
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now(),
    UNIQUE(tenant_id, email)
);

# 3. Configurar config/config.go con tus credenciales

# 4. Ejecutar
go run main.go
```

---

## 📡 API Endpoints

**Base URL:** `http://localhost:8090`

### Health Check

```
GET /health
```

---

### Crear Usuario

```
POST /api/v1/users
Headers:
  Content-Type: application/json
  X-Tenant-Id: tenant-1

Body:
{
  "name": "Juan Pérez",
  "email": "juan@example.com",
  "password": "SecurePass123",
  "display_name": "Juanito"
}

Response 201:
{
  "user_id": 1,
  "email": "juan@example.com"
}
```

---

### Obtener Usuario

```
GET /api/v1/users/:id
Headers:
  X-Tenant-Id: tenant-1

Ejemplo: GET /api/v1/users/1

Response 200:
{
  "id": 1,
  "name": "Juan Pérez",
  "email": "juan@example.com",
  "display_name": "Juanito"
}
```

## ✅ Implementado

- Arquitectura Hexagonal
- CQRS (comandos y queries separados)
- Multi-tenant (header X-Tenant-Id)
- Validaciones (email, contraseña mínima 8 caracteres)
- Feature flags (display_name por tenant)
- PostgreSQL con bcrypt

---

## 🔧 Stack

Go 1.21 • Gin • PostgreSQL • bcrypt
# Backend-con-Arquitectura-Hexagonal-CQRS
