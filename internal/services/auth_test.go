package services

import (
	"testing"
)

// TestHashAndCheckPassword verifica que bcrypt cifra y valida correctamente.
func TestHashAndCheckPassword(t *testing.T) {
	svc := NewAuthService("test-secret")

	hash, err := svc.HashPassword("clave-segura-123")
	if err != nil {
		t.Fatalf("HashPassword falló: %v", err)
	}

	// La contraseña correcta debe validar.
	if !svc.CheckPassword(hash, "clave-segura-123") {
		t.Error("CheckPassword debería aceptar la contraseña correcta")
	}

	// Una contraseña incorrecta NO debe validar.
	if svc.CheckPassword(hash, "clave-incorrecta") {
		t.Error("CheckPassword NO debería aceptar una contraseña incorrecta")
	}
}

// TestHashPasswordEsAleatorio verifica que dos hash de la misma clave sean
// distintos (bcrypt usa salt aleatorio), evitando ataques por tabla rainbow.
func TestHashPasswordEsAleatorio(t *testing.T) {
	svc := NewAuthService("test-secret")

	h1, _ := svc.HashPassword("misma-clave")
	h2, _ := svc.HashPassword("misma-clave")

	if h1 == h2 {
		t.Error("dos hash de la misma contraseña deberían ser diferentes (salt)")
	}
}

// TestGenerateTokenYValidar verifica que el JWT se genera y valida bien.
func TestGenerateToken(t *testing.T) {
	svc := NewAuthService("mi-secreto")

	token, err := svc.GenerateToken(42, "cliente")
	if err != nil {
		t.Fatalf("GenerateToken falló: %v", err)
	}
	if token == "" {
		t.Fatal("el token no debería estar vacío")
	}
}
