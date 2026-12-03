package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/auth"
)

// permisoGenerarReporte es el permiso requerido por POST /api/reportes.
const permisoGenerarReporte = "reportes:generar"

// credencialesPeticion reúne lo necesario para reenviar identidad y correlación
// a los proveedores externos.
type credencialesPeticion struct {
	TokenJWT  string
	RequestID string
}

type claveCredenciales struct{}

func conCredenciales(ctx context.Context, c credencialesPeticion) context.Context {
	return context.WithValue(ctx, claveCredenciales{}, c)
}

func credencialesDesdeContexto(ctx context.Context) (credencialesPeticion, bool) {
	c, ok := ctx.Value(claveCredenciales{}).(credencialesPeticion)
	return c, ok
}

// autenticacionMiddleware valida el JWT, exige el permiso y deja la identidad
// disponible para el handler. Es un middleware de operación Huma.
func autenticacionMiddleware(autenticador *auth.Autenticador) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		token := extraerToken(ctx.Header)
		if strings.TrimSpace(token) == "" {
			escribirProblema(ctx, http.StatusUnauthorized, "Autenticación requerida",
				"la petición no incluye un token de acceso")
			return
		}

		identidad, err := autenticador.Autenticar(ctx.Context(), token)
		if err != nil {
			escribirProblema(ctx, http.StatusUnauthorized, "Autenticación inválida",
				"el token de acceso no es válido o está vencido")
			return
		}

		if !autenticador.Autorizado(identidad, permisoGenerarReporte) {
			escribirProblema(ctx, http.StatusForbidden, "Permisos insuficientes",
				"la identidad no tiene el permiso requerido")
			return
		}

		ctx = huma.WithContext(ctx, auth.ConIdentidad(ctx.Context(), identidad))
		ctx = huma.WithContext(ctx, conCredenciales(ctx.Context(), credencialesPeticion{
			TokenJWT:  token,
			RequestID: ctx.Header("X-Request-Id"),
		}))
		next(ctx)
	}
}

// extraerToken obtiene el JWT desde el header Authorization o la cookie de
// sesión. El orden de preferencia es Authorization Bearer, cookie "sesion" y
// cookie "session".
func extraerToken(header func(string) string) string {
	if autorizacion := header("Authorization"); autorizacion != "" {
		if strings.HasPrefix(autorizacion, "Bearer ") {
			return strings.TrimSpace(strings.TrimPrefix(autorizacion, "Bearer "))
		}
	}
	return valorCookie(header("Cookie"), "sesion", "session")
}

// valorCookie devuelve el valor de la primera cookie cuyo nombre coincida.
func valorCookie(cabecera string, nombres ...string) string {
	for _, parte := range strings.Split(cabecera, ";") {
		claveValor := strings.SplitN(strings.TrimSpace(parte), "=", 2)
		if len(claveValor) != 2 {
			continue
		}
		for _, nombre := range nombres {
			if claveValor[0] == nombre {
				return claveValor[1]
			}
		}
	}
	return ""
}

// escribirProblema responde un error en formato RFC 9457 sin exponer trazas,
// consultas SQL ni rutas internas.
func escribirProblema(ctx huma.Context, estado int, titulo, detalle string) {
	ctx.SetStatus(estado)
	ctx.SetHeader("Content-Type", "application/problem+json")
	cuerpo, err := json.Marshal(map[string]any{
		"type":   "about:blank",
		"title":  titulo,
		"status": estado,
		"detail": detalle,
	})
	if err != nil {
		return
	}
	_, _ = ctx.BodyWriter().Write(cuerpo)
}
