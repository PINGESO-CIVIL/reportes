package clientes_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/clientes/gestorinfo"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/clientes/plantillas"
)

func TestClientesContraPrism(t *testing.T) {
	httpCliente := &http.Client{Timeout: 5 * time.Second}
	t.Run("gestor", func(t *testing.T) {
		url := os.Getenv("PRISM_GESTOR_URL")
		if url == "" {
			t.Skip("configurar PRISM_GESTOR_URL para probar contra Prism")
		}
		cliente, err := gestorinfo.NewClientWithResponses(url, gestorinfo.WithHTTPClient(httpCliente))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := cliente.ListRegistrosWithResponse(context.Background(), &gestorinfo.ListRegistrosParams{})
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil || len(resp.JSON200.Elementos) == 0 {
			t.Fatalf("se esperaba una página con registros, HTTP %d", resp.StatusCode())
		}
	})
	t.Run("plantillas", func(t *testing.T) {
		url := os.Getenv("PRISM_PLANTILLAS_URL")
		if url == "" {
			t.Skip("configurar PRISM_PLANTILLAS_URL para probar contra Prism")
		}
		cliente, err := plantillas.NewClientWithResponses(url, plantillas.WithHTTPClient(httpCliente))
		if err != nil {
			t.Fatal(err)
		}
		id := uuid.MustParse("11111111-1111-4111-8111-111111111111")
		resp, err := cliente.ObtenerPlantillaWithResponse(context.Background(), id, func(_ context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer token-de-prueba")
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil || len(resp.JSON200.Contenido) == 0 {
			t.Fatalf("se esperaba una plantilla con contenido, HTTP %d", resp.StatusCode())
		}
	})
}
