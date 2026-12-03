package auth

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/testutil"
)

func TestAutenticarYAutorizar(t *testing.T) {
	clave := testutil.NuevaClavePrueba(t)
	url := testutil.ServidorJWKS(t, clave.JWKS)

	autenticador, err := NuevoAutenticador(context.Background(), url)
	if err != nil {
		t.Fatalf("no se pudo crear el autenticador: %v", err)
	}

	token := testutil.FirmarJWT(t, clave.Privada, clave.KID,
		"550e8400-e29b-41d4-a716-446655440000",
		[]string{"reportes:generar", "reportes:leer"}, time.Hour)

	identidad, err := autenticador.Autenticar(context.Background(), token)
	if err != nil {
		t.Fatalf("no se esperaba error autenticando: %v", err)
	}
	if identidad.UsuarioID.String() != "550e8400-e29b-41d4-a716-446655440000" {
		t.Errorf("usuario inesperado: %s", identidad.UsuarioID)
	}
	if !autenticador.Autorizado(identidad, "reportes:generar") {
		t.Error("se esperaba el permiso reportes:generar")
	}
	if autenticador.Autorizado(identidad, "otro:permiso") {
		t.Error("no se esperaba el permiso otro:permiso")
	}
}

func TestAutenticarRechazaTokensInvalidos(t *testing.T) {
	clave := testutil.NuevaClavePrueba(t)
	url := testutil.ServidorJWKS(t, clave.JWKS)

	autenticador, err := NuevoAutenticador(context.Background(), url)
	if err != nil {
		t.Fatalf("no se pudo crear el autenticador: %v", err)
	}

	if _, err := autenticador.Autenticar(context.Background(), ""); err != ErrTokenFaltante {
		t.Errorf("se esperaba ErrTokenFaltante, se obtuvo %v", err)
	}
	if _, err := autenticador.Autenticar(context.Background(), "token-no-valido"); err != ErrTokenInvalido {
		t.Errorf("se esperaba ErrTokenInvalido, se obtuvo %v", err)
	}

	tokenHS256, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      "550e8400-e29b-41d4-a716-446655440000",
		"permisos": []string{"reportes:generar"},
		"exp":      time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("clave-simetrica-no-permitida"))
	if err != nil {
		t.Fatalf("no se pudo firmar token HS256 de prueba: %v", err)
	}
	if _, err := autenticador.Autenticar(context.Background(), tokenHS256); err != ErrTokenInvalido {
		t.Errorf("se esperaba ErrTokenInvalido para algoritmo HS256, se obtuvo %v", err)
	}
}
