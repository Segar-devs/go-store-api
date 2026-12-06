package repository

import (
	"path/filepath"
	"testing"

	"github.com/segar/go-store/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupCategoryTest crea un repositorio contra SQLite temporal.
func setupCategoryTest(t *testing.T) (*CategoryRepository, *gorm.DB) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatalf("no se pudo abrir SQLite: %v", err)
	}

	if err := db.AutoMigrate(&models.Category{}); err != nil {
		t.Fatalf("no se pudo migrar: %v", err)
	}

	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return NewCategoryRepository(db), db
}

func TestCategoryRepositoryCreateAndFind(t *testing.T) {
	repo, _ := setupCategoryTest(t)

	cat := &models.Category{Name: "Electrónica", Description: "Dispositivos"}
	if err := repo.Create(cat); err != nil {
		t.Fatalf("crear categoría: %v", err)
	}
	if cat.ID == 0 {
		t.Error("la categoría debería tener un ID asignado")
	}

	found, err := repo.FindByID(cat.ID)
	if err != nil {
		t.Fatalf("buscar categoría: %v", err)
	}
	if found.Name != cat.Name {
		t.Errorf("nombre esperado %q, obtenido %q", cat.Name, found.Name)
	}
}

func TestCategoryRepositoryList(t *testing.T) {
	repo, _ := setupCategoryTest(t)

	repo.Create(&models.Category{Name: "Hogar"})
	repo.Create(&models.Category{Name: "Electrónica"})

	cats, err := repo.List()
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(cats) != 2 {
		t.Errorf("esperaba 2 categorías, obtuvo %d", len(cats))
	}

	// Debe venir ordenado por nombre ascendente.
	if cats[0].Name != "Electrónica" || cats[1].Name != "Hogar" {
		t.Error("el orden de las categorías no es ascendente por nombre")
	}
}

func TestCategoryRepositoryUpdate(t *testing.T) {
	repo, _ := setupCategoryTest(t)

	cat := &models.Category{Name: "Viejo"}
	repo.Create(cat)

	cat.Name = "Nuevo"
	if err := repo.Update(cat); err != nil {
		t.Fatalf("actualizar: %v", err)
	}

	found, _ := repo.FindByID(cat.ID)
	if found.Name != "Nuevo" {
		t.Errorf("esperaba nombre 'Nuevo', obtuvo %q", found.Name)
	}
}

func TestCategoryRepositoryDelete(t *testing.T) {
	repo, _ := setupCategoryTest(t)

	cat := &models.Category{Name: "Temporal"}
	repo.Create(cat)
	id := cat.ID

	if err := repo.Delete(id); err != nil {
		t.Fatalf("eliminar: %v", err)
	}

	if _, err := repo.FindByID(id); err == nil {
		t.Error("la categoría eliminada no debería existir")
	}
}
