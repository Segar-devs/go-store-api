# Go Store API — Backend de tienda (Go + PostgreSQL)

[English](README.md) · **Español**

API REST de una tienda de objetos hechos a mano. Es el **backend** de un sistema
full-stack; el frontend vive en [go-store-web](https://github.com/Segar-devs/go-store-web).

Construida con **Go**, **Gin**, **GORM** y **PostgreSQL**, con arquitectura en capas,
autenticación JWT, checkout transaccional, seguridad y tests automatizados.

---

## 🧭 Cómo funciona el sistema

```
┌─────────────────────┐        HTTP/JSON        ┌──────────────────────┐
│  go-store-web       │  ───────────────────►   │  go-store-api        │
│  HTML + CSS + JS    │  ◄───────────────────   │  Go + Gin + GORM     │
│  (SPA, :8765)       │        JSON             │  (:8080)             │
└─────────────────────┘                         └──────────┬───────────┘
                                                           │ SQL
                                                           ▼
                                                ┌──────────────────────┐
                                                │  PostgreSQL          │
                                                │  usuarios, productos │
                                                │  carritos, pedidos   │
                                                │  reseñas             │
                                                └──────────────────────┘
```

- **Frontend**: muestra el catálogo, gestiona el carrito y envía las acciones.
- **Backend (este repo)**: aplica las reglas de negocio, autentica, valida,
  persiste y protege los datos. **No renderiza HTML**: expone JSON en `/api/v1/*`.
- **PostgreSQL**: fuente de verdad de usuarios, categorías, productos, carritos,
  pedidos y reseñas.

La documentación interactiva de la API está en **`/swagger`**.

---

## 🔁 Ciclo de vida de una petición

```
HTTP request
  → Middlewares globales   (CORS, cabeceras, body limit, rate limit)
  → Router                 (JWT y roles por ruta)
  → Handler                (valida entrada, arma la respuesta JSON)
  → Service                (reglas de negocio, transacciones)
  → Repository             (consultas GORM)
  → PostgreSQL
```

Ejemplo real: `POST /api/v1/orders/checkout`

1. El middleware valida el JWT y guarda el `user_id`.
2. El handler lee los datos de envío opcionales y llama al servicio.
3. El servicio abre **una transacción**: lee el carrito, valida stock, calcula el
   total, crea el pedido y sus items, descuenta stock y vacía el carrito.
4. El repositorio ejecuta las consultas.
5. Se responde `201` con el pedido creado.

Si algo falla a la mitad, la transacción se revierte: no queda stock descontado
sin pedido, ni pedido sin items.

---

## 🛒 Flujo de compra (end-to-end)

| Paso | Acción | Endpoint |
|---|---|---|
| 1 | Registrarse | `POST /api/v1/auth/register` |
| 2 | Iniciar sesión | `POST /api/v1/auth/login` → `access_token` + `refresh_token` |
| 3 | Ver catálogo | `GET /api/v1/products` / `GET /api/v1/products/:id` |
| 4 | Agregar al carrito | `POST /api/v1/cart/items` (JWT) |
| 5 | Confirmar pedido | `POST /api/v1/orders/checkout` (JWT) |
| 6 | Ver historial | `GET /api/v1/orders` (JWT) |

El frontend guarda el carrito en `localStorage` mientras el usuario navega y lo
sincroniza con el backend justo antes del checkout.

---

## 🏗️ Arquitectura en capas

| Capa | Responsabilidad | Ejemplos |
|---|---|---|
| **Middleware** | Seguridad transversal | `JWTAuth`, `RequireRole`, `RateLimiter`, `BodyLimit`, CORS, cabeceras |
| **Handlers** | HTTP: validar entrada y responder JSON | `auth.go`, `product.go`, `cart.go`, `order.go`, `review.go` |
| **Services** | Reglas de negocio y transacciones | `AuthService` (bcrypt + JWT), `OrderService` (checkout) |
| **Repository** | Acceso a datos con GORM | `user`, `category`, `product`, `cart`, `order`, `review` |
| **Models** | Entidades y relaciones | `User`, `Product`, `Order`, `Review`… |
| **DB** | Conexión, migraciones y seed | `db.Connect`, `AutoMigrate`, `SeedCategories` |

Esta separación permite testear la lógica sin HTTP, cambiar de base de datos y
mantener los handlers delgados.

---

## 📁 Estructura del proyecto

```
go-store-api/
├── cmd/api/main.go              # Punto de entrada
├── config/config.go             # Variables de entorno y DSN
├── internal/
│   ├── handlers/                # HTTP: auth, categorías, productos, carrito, pedidos, reseñas
│   │   ├── router.go            # Rutas y middlewares
│   │   ├── swagger.go           # Swagger UI + OpenAPI embebidos
│   │   └── docs/                # openapi.yaml, Swagger UI y assets
│   ├── services/                # Lógica de negocio (auth, checkout)
│   ├── repository/              # Acceso a datos (GORM)
│   ├── models/                  # Entidades y relaciones
│   ├── middleware/              # JWT, roles, rate limit, body limit, seguridad
│   └── db/                      # Conexión, migraciones y seed
├── schema.sql                   # Esquema de referencia
├── seed.sql                     # 5 categorías + 10 productos
├── .env.example                 # Variables de entorno (sin secretos)
└── README.md
```

---

## 🛠️ Tecnologías

| Componente | Tecnología |
|---|---|
| Lenguaje | Go |
| Framework HTTP | Gin |
| ORM | GORM |
| Base de datos | PostgreSQL (producción), SQLite (tests) |
| Autenticación | JWT (golang-jwt) + bcrypt (x/crypto) |
| Rate limit | golang.org/x/time/rate |
| Documentación | OpenAPI 3 + Swagger UI (autoalojado) |

---

## 🚀 Puesta en marcha

### 1. Requisitos

- Go 1.22+
- PostgreSQL 14+

### 2. Crear la base de datos

```powershell
createdb -U postgres go_store
```

### 3. Configurar `.env`

Copia `.env.example` a `.env` y completa los valores:

```env
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=tu_clave
DB_NAME=go_store
JWT_SECRET=una-clave-larga-y-aleatoria
CORS_ALLOWED_ORIGINS=*
```

> ⚠️ Nunca subas `.env` a Git (ya está en `.gitignore`).

### 4. Migrar y sembrar datos

Al arrancar, GORM crea/actualiza las tablas (`AutoMigrate`). Para cargar el
catálogo de ejemplo:

```powershell
psql -U postgres -d go_store -f seed.sql
```

Crea 5 categorías y 10 productos. También puedes partir de `schema.sql`.

### 5. Ejecutar

```powershell
go run ./cmd/api
```

API en `http://localhost:8080`. Verifica con `GET /health`.

### 6. Swagger

- UI: <http://localhost:8080/swagger>
- Spec: <http://localhost:8080/openapi.yaml>

### 7. Frontend

```powershell
# En otra carpeta
git clone https://github.com/Segar-devs/go-store-web
cd go-store-web
python serve.py
```

Abre `http://127.0.0.1:8765`.

---

## 📚 Endpoints

### Salud

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/health` | público | Estado del servicio |

### Autenticación

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| POST | `/api/v1/auth/register` | público | Registro |
| POST | `/api/v1/auth/login` | público | Login → access + refresh |
| POST | `/api/v1/auth/refresh` | público | Renovar access token |
| POST | `/api/v1/auth/logout` | público | Revocar refresh token |

### Categorías

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/api/v1/categories` | público | Listar |
| POST | `/api/v1/categories` | admin | Crear |
| PUT | `/api/v1/categories/:id` | admin | Actualizar |
| DELETE | `/api/v1/categories/:id` | admin | Eliminar |

### Productos

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| GET | `/api/v1/products` | público | Listar (limit, offset, search, category_id) |
| GET | `/api/v1/products/:id` | público | Detalle |
| POST | `/api/v1/products` | admin | Crear |
| PUT | `/api/v1/products/:id` | admin | Actualizar |
| DELETE | `/api/v1/products/:id` | admin | Soft delete |
| GET | `/api/v1/products/:id/reviews` | público | Reseñas (paginadas) |
| POST | `/api/v1/products/:id/reviews` | cliente | Crear reseña (1 por usuario) |

### Carrito (JWT)

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/v1/cart` | Ver carrito |
| POST | `/api/v1/cart/items` | Agregar item |
| PUT | `/api/v1/cart/items/:id` | Cambiar cantidad |
| DELETE | `/api/v1/cart/items/:id` | Quitar item |

### Pedidos (JWT)

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| POST | `/api/v1/orders/checkout` | cliente | Carrito → pedido |
| GET | `/api/v1/orders` | cliente | Mis pedidos |
| GET | `/api/v1/orders/:id` | cliente | Detalle |
| PATCH | `/api/v1/orders/:id/status` | admin | Cambiar estado |

### Ejemplo rápido

```powershell
# Login
$login = Invoke-RestMethod -Uri http://localhost:8080/api/v1/auth/login `
  -Method POST -ContentType "application/json" `
  -Body '{"email":"cliente@demo.com","password":"ClaveSegura123!"}'

# Productos
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/products?search=lámpara"
```

---

## 📘 Swagger

La API incluye **Swagger UI** con las 24 operaciones, esquemas, ejemplos y
seguridad Bearer JWT:

- **UI:** <http://localhost:8080/swagger>
- **Spec:** <http://localhost:8080/openapi.yaml>

Flujo para probar endpoints protegidos:

1. `POST /api/v1/auth/login` y copia el `access_token`.
2. Pulsa **Authorize** y pega el token.
3. Usa **Try it out** en cualquier endpoint.

Los assets de Swagger están **autoalojados** (no dependen de un CDN) y la CSP se
ajusta solo para esa página.

---

## 🛡️ Seguridad

| Medida | Qué protege |
|---|---|
| **bcrypt** | Contraseñas nunca en texto plano |
| **Access token JWT (15 min)** + **refresh (7 días, revocable)** | Sesiones cortas y revocables |
| **Refresh token hasheado en BD** | Robo de la tabla no expone tokens |
| **Roles (cliente/admin)** | Endpoints de administración |
| **Rate limit por IP** (50 req/s; login 3 req/s) | Fuerza bruta y abuso |
| **Body limit 1 MB** | DoS con cuerpos gigantes |
| **Cabeceras** (CSP, X-Frame-Options, nosniff, Referrer-Policy) | XSS, clickjacking |
| **CORS configurable** | Orígenes no autorizados |
| **SQL parametrizado (GORM)** | Inyección SQL |
| **Validación de entrada** (`binding`) | Datos malformados |
| **Errores de BD traducidos** (FK, unique) | Respuestas claras sin filtrar internos |
| **Soft delete** | Pérdida de historial |
| **Login con mensaje genérico** | Enumeración de usuarios |
| **Secretos en `.env`** | Credenciales fuera del repo |

### Nota honesta sobre producción

Es una base sólida para demo y para negocios pequeños. Para producción de alto
riesgo faltaría: rate limit distribuido (Redis), HTTPS/HSTS, rotación de refresh,
verificación de email, recuperación de contraseña, auditoría, idempotencia en
checkout y dinero en céntimos/decimal.

---

## 🧪 Tests

```powershell
go test ./...
go test ./internal/services/ -v
```

| Grupo | Cobertura |
|---|---|
| **Services** | bcrypt, JWT, total del checkout, descuento de stock, stock insuficiente, carrito vacío |
| **Repository** | CRUD y listado de categorías |
| **Handlers** | health, registro/login, roles, FK inválida, soft delete, reseña duplicada, producto inexistente, refresh, expiración |

Los tests usan **SQLite temporal**, sin tocar PostgreSQL.

---

## 🧠 Decisiones de diseño

- **Capas**: handlers delgados; la lógica vive en services.
- **Transacciones**: el checkout es atómico.
- **DTOs**: cada endpoint valida su propio request.
- **Soft delete**: los pedidos históricos conservan productos eliminados.
- **Refresh tokens**: access corto + refresh revocable en BD.
- **Paginación**: límites controlados (1–100).
- **Swagger embebido**: documentación siempre disponible, sin CDN.

---

## 📈 Backlog / mejoras para producción

- [ ] Rate limiting con Redis
- [ ] HTTPS/HSTS y CORS restringido
- [ ] Rotación de refresh tokens
- [ ] Verificación de email y recuperación de contraseña
- [ ] Logs de auditoría y request IDs
- [ ] Idempotencia en checkout
- [ ] Dinero en céntimos o `decimal`
- [ ] Subida de imágenes (S3/local)

---

## 🔗 Repositorios relacionados

- **Frontend:** <https://github.com/Segar-devs/go-store-web>

---


## Licencia

Propietaria. Copyright © 2026 Segar Devs. Todos los derechos reservados.
Se permite leer y evaluar el código; no se autoriza su uso, copia, modificación ni distribución sin permiso escrito.
Ver [LICENSE](LICENSE).
