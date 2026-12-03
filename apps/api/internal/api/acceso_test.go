package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/auth"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/testutil"
)

// nuevoEntornoAutenticado construye un router con autenticación real y el
// orquestador, y devuelve la clave de prueba para firmar tokens.
func nuevoEntornoAutenticado(t *testing.T) (http.Handler, testutil.ClavePrueba) {
	t.Helper()
	clave := testutil.NuevaClavePrueba(t)
	urlJWKS := testutil.ServidorJWKS(t, clave.JWKS)

	autenticador, err := auth.NuevoAutenticador(context.Background(), urlJWKS)
	if err != nil {
		t.Fatalf("no se pudo crear el autenticador de prueba: %v", err)
	}
	servicio := service.NuevoServicioReporte(service.NuevoGeneradorReportes(), nil, nil, nil)
	router, _ := NuevoRouter(Dependencias{Autenticador: autenticador, Reportes: servicio})
	return router, clave
}

// cuerpoSolicitudReporte carga el caso básico y fija el formato pedido.
func cuerpoSolicitudReporte(t *testing.T, formato string) []byte {
	t.Helper()
	fixture, err := os.ReadFile("../service/testdata/reporte-basico.json")
	if err != nil {
		t.Fatal(err)
	}
	var cuerpo map[string]json.RawMessage
	if err := json.Unmarshal(fixture, &cuerpo); err != nil {
		t.Fatal(err)
	}
	cuerpo["formato"], _ = json.Marshal(formato)
	serializado, err := json.Marshal(cuerpo)
	if err != nil {
		t.Fatal(err)
	}
	return serializado
}

// TestMatrizAcceso verifica la autorización por permiso del endpoint
// POST /api/reportes según el token presentado.
func TestMatrizAcceso(t *testing.T) {
	router, clave := nuevoEntornoAutenticado(t)
	usuarioID := "550e8400-e29b-41d4-a716-446655440000"

	casos := []struct {
		nombre string
		token  func(t *testing.T) string
		estado int
	}{
		{
			nombre: "sin token",
			token:  func(*testing.T) string { return "" },
			estado: http.StatusUnauthorized,
		},
		{
			nombre: "token inválido",
			token:  func(*testing.T) string { return "token-no-valido" },
			estado: http.StatusUnauthorized,
		},
		{
			nombre: "token vencido",
			token: func(t *testing.T) string {
				return testutil.FirmarJWT(t, clave.Privada, clave.KID, usuarioID,
					[]string{permisoGenerarReporte}, -time.Minute)
			},
			estado: http.StatusUnauthorized,
		},
		{
			nombre: "sin permiso",
			token: func(t *testing.T) string {
				return testutil.FirmarJWT(t, clave.Privada, clave.KID, usuarioID,
					[]string{"reportes:leer"}, time.Hour)
			},
			estado: http.StatusForbidden,
		},
		{
			nombre: "con permiso",
			token: func(t *testing.T) string {
				return testutil.FirmarJWT(t, clave.Privada, clave.KID, usuarioID,
					[]string{permisoGenerarReporte}, time.Hour)
			},
			estado: http.StatusOK,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/reportes",
				bytes.NewReader(cuerpoSolicitudReporte(t, "pdf")))
			req.Header.Set("Content-Type", "application/json")
			if token := caso.token(t); token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)
			if resp.Code != caso.estado {
				t.Fatalf("estado %d, se esperaba %d: %s", resp.Code, caso.estado, resp.Body)
			}
		})
	}
}
