package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDescargaReporte(t *testing.T) {
	fixture, err := os.ReadFile("../service/testdata/reporte-basico.json")
	if err != nil {
		t.Fatal(err)
	}
	var cuerpo map[string]json.RawMessage
	if err := json.Unmarshal(fixture, &cuerpo); err != nil {
		t.Fatal(err)
	}
	router, _ := NuevoRouter(Dependencias{})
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
			cuerpo["formato"], _ = json.Marshal(caso.formato)
			body, err := json.Marshal(cuerpo)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/reportes", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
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
