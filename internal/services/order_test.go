package services

import (
	"path/filepath"
	"testing"

	"github.com/segar/go-store/internal/models"
	"github.com/segar/go-store/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTest crea una BD SQLite en memoria con las tablas necesarias y devuelve
// los repositorios y el servicio de pedidos listos para testear.
func setupTest(t *testing.T) (*OrderService, *repository.UserRepository, *repository.ProductRepository, *repository.CartRepository) {
	t.Helper()

	// Usamos un archivo temporal en disco: soporta mejor las transacciones y
	// evita el "table is locked" que da SQLite en memoria.
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatalf("no se pudo abrir SQLite: %v", err)
	}

	// Cerrar la conexión al final para que t.TempDir() pueda limpiar el archivo.
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	// Migrar tablas necesarias.
	if err := db.AutoMigrate(&models.User{}, &models.Product{}, &models.Category{}, &models.Cart{}, &models.CartItem{}, &models.Order{}, &models.OrderItem{}); err != nil {
		t.Fatalf("no se pudo migrar: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	orderSvc := NewOrderService(db, orderRepo, cartRepo, productRepo)

	return orderSvc, userRepo, productRepo, cartRepo
}

// TestCheckoutCalculaTotal correctamente verifica el cálculo del total.
func TestCheckoutCalculaTotal(t *testing.T) {
	svc, userRepo, productRepo, cartRepo := setupTest(t)

	// Usuario.
	user := &models.User{Name: "Cliente", Email: "c@x.com", Password: "x", Role: "cliente"}
	if err := userRepo.Create(user); err != nil {
		t.Fatalf("crear usuario: %v", err)
	}

	// Producto de $49.99 con stock 10.
	product := &models.Product{Name: "Auriculares", Price: 49.99, Stock: 10}
	if err := productRepo.Create(product); err != nil {
		t.Fatalf("crear producto: %v", err)
	}

	// Carrito con 2 unidades.
	cart := &models.Cart{UserID: user.ID}
	if err := cartRepo.Create(cart); err != nil {
		t.Fatalf("crear carrito: %v", err)
	}
	if err := cartRepo.AddItem(cart.ID, product.ID, 2); err != nil {
		t.Fatalf("agregar item: %v", err)
	}

	// Checkout.
	order, err := svc.Checkout(user.ID)
	if err != nil {
		t.Fatalf("checkout falló: %v", err)
	}

	// Verificar total = 49.99 * 2 = 99.98.
	expected := 99.98
	if order.Total < expected-0.001 || order.Total > expected+0.001 {
		t.Errorf("total esperado %.2f, obtenido %.2f", expected, order.Total)
	}

	if len(order.Items) != 1 {
		t.Errorf("esperaba 1 item, obtuvo %d", len(order.Items))
	}
}

// TestCheckoutDescuentaStock verifica que el stock baja tras la compra.
func TestCheckoutDescuentaStock(t *testing.T) {
	svc, userRepo, productRepo, cartRepo := setupTest(t)

	user := &models.User{Name: "C", Email: "c2@x.com", Password: "x"}
	userRepo.Create(user)

	product := &models.Product{Name: "P", Price: 10, Stock: 5}
	productRepo.Create(product)

	cart := &models.Cart{UserID: user.ID}
	cartRepo.Create(cart)
	cartRepo.AddItem(cart.ID, product.ID, 3)

	if _, err := svc.Checkout(user.ID); err != nil {
		t.Fatalf("checkout falló: %v", err)
	}

	// Verificar stock restante = 5 - 3 = 2.
	updated, _ := productRepo.FindByID(product.ID)
	if updated.Stock != 2 {
		t.Errorf("stock esperado 2, obtenido %d", updated.Stock)
	}
}

// TestCheckoutSinStockFalla verifica que rechace cuando no hay stock.
func TestCheckoutSinStockFalla(t *testing.T) {
	svc, userRepo, productRepo, cartRepo := setupTest(t)

	user := &models.User{Name: "C", Email: "c3@x.com", Password: "x"}
	userRepo.Create(user)

	product := &models.Product{Name: "P", Price: 10, Stock: 1}
	productRepo.Create(product)

	cart := &models.Cart{UserID: user.ID}
	cartRepo.Create(cart)
	cartRepo.AddItem(cart.ID, product.ID, 5) // pide 5, hay 1

	_, err := svc.Checkout(user.ID)
	if err != ErrInsufficientStock {
		t.Errorf("esperaba ErrInsufficientStock, obtuvo: %v", err)
	}
}

// TestCheckoutCarritoVacioFalla verifica que rechace un carrito vacío.
func TestCheckoutCarritoVacioFalla(t *testing.T) {
	svc, userRepo, _, cartRepo := setupTest(t)

	user := &models.User{Name: "C", Email: "c4@x.com", Password: "x"}
	userRepo.Create(user)

	cart := &models.Cart{UserID: user.ID}
	cartRepo.Create(cart)

	_, err := svc.Checkout(user.ID)
	if err != ErrEmptyCart {
		t.Errorf("esperaba ErrEmptyCart, obtuvo: %v", err)
	}
}
