package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/testutil"
)

// TestDescargaReporte verifica la descarga de PDF y XLSX y el rechazo de un
// formato no soportado usando un token con el permiso requerido.
func TestDescargaReporte(t *testing.T) {
	router, clave := nuevoEntornoAutenticado(t)
	token := testutil.FirmarJWT(t, clave.Privada, clave.KID,
		"550e8400-e29b-41d4-a716-446655440000", []string{permisoGenerarReporte}, time.Hour)

	for _, caso := range []struct {
		formato string
		tipo    string
		firma   string
		estado  int
	}{
		{"pdf", tipoPDF, "%PDF", http.StatusOK},
		{"xlsx", tipoXLSX, "PK", http.StatusOK},
		{"csv", "application/problem+json", "", http.StatusUnprocessableEntity},
	} {
		t.Run(caso.formato, func(t *testing.T) {
			body := cuerpoSolicitudReporte(t, caso.formato)
			req := httptest.NewRequest(http.MethodPost, "/api/reportes", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)
			if resp.Code != caso.estado || !strings.HasPrefix(resp.Header().Get("Content-Type"), caso.tipo) {
				t.Fatalf("respuesta inesperada: %d %s: %s", resp.Code, resp.Header().Get("Content-Type"), resp.Body)
			}
			if caso.estado == http.StatusOK {
				if !bytes.HasPrefix(resp.Body.Bytes(), []byte(caso.firma)) ||
					resp.Header().Get("Content-Disposition") != `attachment; filename="reporte.`+caso.formato+`"` {
					t.Fatal("archivo o encabezado de descarga inválido")
				}
			}
		})
	}
}
