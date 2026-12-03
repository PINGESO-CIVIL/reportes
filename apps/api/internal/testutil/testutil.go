// Package testutil ofrece utilidades para las pruebas: claves EdDSA de prueba,
// un JWKS servido por HTTP y la emisión de tokens JWT firmados.
package testutil

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ClavePrueba reúne el par de claves EdDSA y el JWKS público correspondiente.
type ClavePrueba struct {
	Publica ed25519.PublicKey
	Privada ed25519.PrivateKey
	JWKS    []byte
	KID     string
}

// NuevaClavePrueba genera un par de claves Ed25519 y su JWKS público.
func NuevaClavePrueba(t *testing.T) ClavePrueba {
	t.Helper()
	publica, privada, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("no se pudo generar la clave de prueba: %v", err)
	}
	kid := "clave-prueba"
	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]any{{
			"kty": "OKP",
			"use": "sig",
			"alg": "EdDSA",
			"kid": kid,
			"crv": "Ed25519",
			"x":   base64.RawURLEncoding.EncodeToString(publica),
		}},
	})
	if err != nil {
		t.Fatalf("no se pudo serializar el JWKS: %v", err)
	}
	return ClavePrueba{Publica: publica, Privada: privada, JWKS: jwks, KID: kid}
}

// ServidorJWKS levanta un servidor HTTP que publica el JWKS y devuelve su URL.
func ServidorJWKS(t *testing.T, jwks []byte) string {
	t.Helper()
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwks)
	}))
	t.Cleanup(servidor.Close)
	return servidor.URL
}

// FirmarJWT emite un token JWT EdDSA con el subject, los permisos y la validez
// indicados.
func FirmarJWT(t *testing.T, privada ed25519.PrivateKey, kid, sub string, permisos []string, validez time.Duration) string {
	t.Helper()
	ahora := time.Now()
	claims := jwt.MapClaims{
		"sub": sub,
		"iat": ahora.Unix(),
		"exp": ahora.Add(validez).Unix(),
	}
	if permisos != nil {
		claims["permisos"] = permisos
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = kid
	firmado, err := token.SignedString(privada)
	if err != nil {
		t.Fatalf("no se pudo firmar el JWT de prueba: %v", err)
	}
	return firmado
}
