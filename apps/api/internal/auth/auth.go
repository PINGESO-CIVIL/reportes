// Package auth valida tokens JWT contra un JWKS (G6/Identidad) y expone la
// identidad del usuario (identificador y permisos) para la autorización.
package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Errores controlados de autenticación y autorización.
var (
	// ErrTokenFaltante se devuelve cuando la petición no trae token.
	ErrTokenFaltante = errors.New("token de autenticación faltante")

	// ErrTokenInvalido se devuelve cuando el token no es válido o no se puede
	// verificar contra el JWKS.
	ErrTokenInvalido = errors.New("token de autenticación inválido")

	// ErrPermisoInsuficiente se devuelve cuando la identidad no tiene el
	// permiso requerido por el endpoint.
	ErrPermisoInsuficiente = errors.New("permisos insuficientes")
)

// Identidad representa al usuario autenticado y sus permisos.
type Identidad struct {
	UsuarioID uuid.UUID
	Permisos  []string
}

// Autenticador valida tokens JWT (EdDSA o RS256) contra un JWKS remoto.
type Autenticador struct {
	jwks keyfunc.Keyfunc
}

// NuevoAutenticador crea un autenticador que descarga el JWKS desde jwksURL.
//
// Se tolera que el JWKS no esté disponible al arrancar: el autenticador se crea
// igualmente y reintenta en segundo plano. Así el proceso no muere por una
// caída transitoria de G6; la validación de un token falla con 401 hasta que el
// JWKS vuelva a estar accesible.
func NuevoAutenticador(ctx context.Context, jwksURL string) (*Autenticador, error) {
	tolerarPrimerFallo := true
	k, err := keyfunc.NewDefaultOverrideCtx(ctx, []string{jwksURL}, keyfunc.Override{
		NoErrorReturnFirstHTTPReq: &tolerarPrimerFallo,
		RefreshInterval:           5 * time.Minute,
	})
	if err != nil {
		return nil, fmt.Errorf("no se pudo cargar el JWKS: %w", err)
	}
	return &Autenticador{jwks: k}, nil
}

// Autenticar verifica la firma del token y devuelve la identidad del usuario.
func (a *Autenticador) Autenticar(ctx context.Context, tokenString string) (Identidad, error) {
	if strings.TrimSpace(tokenString) == "" {
		return Identidad{}, ErrTokenFaltante
	}
	if a == nil || a.jwks == nil {
		return Identidad{}, errors.New("autenticador no inicializado")
	}

	token, err := jwt.Parse(tokenString, a.jwks.Keyfunc, jwt.WithValidMethods([]string{"EdDSA", "RS256"}))
	if err != nil || !token.Valid {
		return Identidad{}, ErrTokenInvalido
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return Identidad{}, ErrTokenInvalido
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return Identidad{}, ErrTokenInvalido
	}
	usuarioID, err := uuid.Parse(sub)
	if err != nil {
		return Identidad{}, ErrTokenInvalido
	}

	return Identidad{UsuarioID: usuarioID, Permisos: extraerPermisos(claims)}, nil
}

// Autorizado indica si la identidad posee el permiso solicitado.
func (a *Autenticador) Autorizado(identidad Identidad, permiso string) bool {
	for _, p := range identidad.Permisos {
		if p == permiso {
			return true
		}
	}
	return false
}

// extraerPermisos lee el claim de permisos del token. Se acepta un arreglo de
// cadenas bajo la clave "permisos".
func extraerPermisos(claims jwt.MapClaims) []string {
	sinProcesar, ok := claims["permisos"]
	if !ok {
		return nil
	}
	lista, ok := sinProcesar.([]any)
	if !ok {
		return nil
	}
	permisos := make([]string, 0, len(lista))
	for _, elemento := range lista {
		if texto, ok := elemento.(string); ok {
			permisos = append(permisos, texto)
		}
	}
	return permisos
}

// ClaveIdentidad identifica la identidad dentro del contexto de la petición.
type claveIdentidad struct{}

// ConIdentidad almacena la identidad en el contexto.
func ConIdentidad(ctx context.Context, identidad Identidad) context.Context {
	return context.WithValue(ctx, claveIdentidad{}, identidad)
}

// IdentidadDesdeContexto recupera la identidad almacenada en el contexto.
func IdentidadDesdeContexto(ctx context.Context) (Identidad, bool) {
	identidad, ok := ctx.Value(claveIdentidad{}).(Identidad)
	return identidad, ok
}
