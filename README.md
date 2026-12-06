# Go Store — API Backend de Tienda (Go + PostgreSQL)

Backend REST de una tienda de productos, construido con **Go**, **Gin** y **PostgreSQL**, con arquitectura en capas, seguridad y tests automatizados.

## ✨ Características

- **Arquitectura en capas** (handlers → services → repository → models).
- **Autenticación JWT** con contraseñas cifradas con **bcrypt**.
- **Roles** (cliente / admin) con control de acceso por endpoint.
- **Checkout transaccional**: carrito → pedido, descuento de stock atómico.
- **Reseñas de productos** con validación de existencia del producto.
- **CRUD de categorías** para organizar productos.
- **SQL parametrizado** vía GORM (sin inyección SQL).
- **Middlewares de seguridad** (rate limit, headers, CORS, body limit).
- **Validación de entrada** en todos los endpoints.
- **Paginación y filtros** en el listado de productos.
- **Tests unitarios** con SQLite en memoria.

## 🏗️ Estructura del proyecto

```
go-store/
├── cmd/api/main.go          # Punto de entrada
├── config/config.go         # Carga de variables de entorno (secretos)
├── schema.sql               # Esquema completo de PostgreSQL
├── internal/
│   ├── handlers/            # Endpoints HTTP (router, auth, categories, products, cart, orders, reviews)
│   ├── services/            # Lógica de negocio (auth, JWT, bcrypt, checkout)
│   ├── repository/          # Acceso a datos (user, category, product, cart, order, review)
│   ├── models/              # Entidades (User, Category, Product, Cart, Order, Review)
│   ├── middleware/          # JWT auth, roles, rate limit, body limit, seguridad
│   └── db/                  # Conexión y migraciones
├── .env.example             # Variables de entorno (sin secretos reales)
└── .gitignore
```

## 🛠️ Tecnologías

| Componente | Tecnología |
|---|---|---|
| Lenguaje | Go 1.26 |
| Framework HTTP | Gin |
| ORM | GORM |
| Base de datos | PostgreSQL (producción), SQLite (tests) |
| Auth | JWT (golang-jwt) + bcrypt (x/crypto) |
| Rate limit | golang.org/x/time/rate |

## 🚀 Puesta en marcha

### 1. Configurar variables de entorno

```powershell
# Crea un archivo .env en la raíz del proyecto
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=tu_clave
DB_NAME=go_store
JWT_SECRET=una-clave-larga-y-aleatoria
PORT=8080
```

> ⚠️ NUNCA subas el `.env` a Git (ya está en `.gitignore`).

### 2. Crear la base de datos

```powershell
# Con psql (ajusta usuario y contraseña)
createdb -U postgres go_store
psql -U postgres -d go_store -f schema.sql
```

### 3. Ejecutar

```powershell
go run ./cmd/api
```

La API arranca en `http://localhost:8080`. Verifica con `GET /health`.

## 📚 Endpoints

### Salud

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/health` | público | Estado del servicio |

### Autenticación

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| POST | `/api/v1/auth/register` | público | Registro de usuario |
| POST | `/api/v1/auth/login` | público | Login → access + refresh tokens |
| POST | `/api/v1/auth/refresh` | público | Renovar access token |
| POST | `/api/v1/auth/logout` | público | Revocar refresh token |

### Categorías

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/api/v1/categories` | público | Listar categorías |
| POST | `/api/v1/categories` | admin | Crear categoría |
| PUT | `/api/v1/categories/:id` | admin | Actualizar categoría |
| DELETE | `/api/v1/categories/:id` | admin | Eliminar categoría |

### Productos

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/api/v1/products` | público | Listar activos (paginado, filtros) |
| GET | `/api/v1/products/:id` | público | Detalle |
| POST | `/api/v1/products` | admin | Crear |
| PUT | `/api/v1/products/:id` | admin | Actualizar |
| DELETE | `/api/v1/products/:id` | admin | Soft delete |
| GET | `/api/v1/products/:id/reviews` | público | Reseñas del producto (paginado) |
| POST | `/api/v1/products/:id/reviews` | cliente | Crear reseña (máx. 1 por usuario) |

### Carrito (requiere JWT)

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/api/v1/cart` | cliente | Ver carrito |
| POST | `/api/v1/cart/items` | cliente | Agregar item |
| PUT | `/api/v1/cart/items/:id` | cliente | Actualizar cantidad |
| DELETE | `/api/v1/cart/items/:id` | cliente | Eliminar item |

### Pedidos (requiere JWT)

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| POST | `/api/v1/orders/checkout` | cliente | Convertir carrito en pedido |
| GET | `/api/v1/orders` | cliente | Listar mis pedidos |
| GET | `/api/v1/orders/:id` | cliente | Detalle de pedido |
| PATCH | `/api/v1/orders/:id/status` | admin | Cambiar estado |

### Ejemplo de uso

```powershell
# Registro
Invoke-RestMethod -Uri http://localhost:8080/api/v1/auth/register `
  -Method POST -ContentType "application/json" `
  -Body '{"name":"Juan","email":"juan@mail.com","password":"clave1234"}'

# Login
$login = Invoke-RestMethod -Uri http://localhost:8080/api/v1/auth/login `
  -Method POST -ContentType "application/json" `
  -Body '{"email":"juan@mail.com","password":"clave1234"}'

# Listar productos
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/products?limit=10&offset=0&search=zapato" `
  -Method GET
```

## 📘 Documentación interactiva (Swagger)

La API incluye **Swagger UI** para explorar y probar todos los endpoints:

- UI: http://localhost:8080/swagger
- Spec OpenAPI: http://localhost:8080/openapi.yaml

Flujo recomendado:
1. `POST /api/v1/auth/login` para obtener el `access_token`.
2. Botón **Authorize** → pega el token.
3. **Try it out** en cualquier endpoint.

La spec cubre 24 operaciones con esquemas, ejemplos y seguridad Bearer JWT.

## 🛡️ Seguridad y protección contra ataques

| Medida | Qué protege |
|---|---|
| **bcrypt** para contraseñas | Almacenamiento seguro |
| **Access token JWT** (15 min) + **refresh token** (7 días, revocable) | Autenticación segura |
| **Rate limiting por IP** (50 req/seg) | DoS, abuso masivo |
| **Rate limit estricto en login** (3 req/seg) | Fuerza bruta de credenciales |
| **Body limit** (1 MB) | DoS con cuerpos gigantes |
| **Cabeceras de seguridad** (CSP, X-Frame-Options, nosniff) | XSS, clickjacking |
| **Roles y autorización** | Acceso no autorizado (403) |
| **SQL parametrizado** (GORM) | Inyección SQL |
| **Validación de entrada** | Datos malformados |
| **Manejo de errores de BD** (FK, unique) | Datos inconsistentes |
| **Secretos en `.env`** | Exposición de credenciales |
| **Firma HMAC del JWT** | Manipulación de tokens |
| **Soft delete en productos** | Pérdida de datos históricos |

## 🔐 Buenas prácticas aplicadas

- **Secretos por variables de entorno** (nunca en el código).
- **bcrypt** para contraseñas (no texto plano, no hash débil).
- **JWT con expiración** (24h) y validación de firma HMAC.
- **SQL parametrizado** (`Where("email = ?", email)`).
- **Validación** de entrada con `binding` de Gin.
- **Control de roles** (`RequireRole("admin")`).
- **Headers de seguridad** (X-Content-Type-Options, X-Frame-Options, CSP).
- **Separación en capas** para facilitar pruebas y mantenimiento.
- **Transacciones** para operaciones críticas (checkout).

## 🧪 Tests automatizados

El proyecto incluye tests unitarios de las partes críticas:

```powershell
# Ejecutar todos los tests
go test ./...

# Ejecutar con detalle
go test ./internal/services/ -v
```

### Qué cubren los tests

#### Services

| Test | Qué verifica |
|---|---|
| `TestHashAndCheckPassword` | bcrypt cifra y valida contraseñas |
| `TestHashPasswordEsAleatorio` | salt aleatorio (dos hash distintos) |
| `TestGenerateToken` | generación de JWT |
| `TestCheckoutCalculaTotal` | total correcto (precio × cantidad) |
| `TestCheckoutDescuentaStock` | stock se descuenta tras la compra |
| `TestCheckoutSinStockFalla` | rechaza pedido sin stock |
| `TestCheckoutCarritoVacioFalla` | rechaza carrito vacío |

#### Repository

| Test | Qué verifica |
|---|---|
| `TestCategoryRepositoryCreateAndFind` | CRUD de categorías |
| `TestCategoryRepositoryList` | listado ordenado |
| `TestCategoryRepositoryUpdate` | actualización |
| `TestCategoryRepositoryDelete` | eliminación |

#### Handlers (integración HTTP)

| Test | Qué verifica |
|---|---|
| `TestHealth` | endpoint de salud |
| `TestRegisterAndLogin` | registro + login |
| `TestCreateCategoryRequiresAdmin` | control de roles |
| `TestCreateProductWithInvalidCategory` | validación de FK |
| `TestSoftDeleteProduct` | eliminación lógica |
| `TestDuplicateReviewRejected` | reseña única por usuario/producto |
| `TestReviewNonExistentProduct` | validación de existencia |
| `TestRefreshTokenFlow` | refresh tokens |
| `TestAccessTokenExpiration` | expiración del access token |

Los tests usan SQLite en memoria (archivo temporal), sin tocar la BD de producción.

## 🔜 Siguientes pasos (backlog)

- [x] Autenticación JWT + bcrypt
- [x] Access + refresh tokens (revocables)
- [x] CRUD de productos
- [x] CRUD de categorías
- [x] Carrito de compras
- [x] Checkout transaccional
- [x] Reseñas de productos
- [x] Soft delete en productos
- [x] Paginación en productos, pedidos y reseñas
- [x] Manejo de errores específicos (FK, unique)
- [x] Rate limiting y seguridad
- [x] Tests unitarios + integración
- [ ] Rate limiting con Redis (escala en producción)
- [ ] Subida de imágenes de productos
- [ ] Frontend de la tienda

## 🔗 Repositorios relacionados

- **Frontend:** https://github.com/Sebas580/go-store-web
