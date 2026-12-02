package clientes_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/clientes/gestorinfo"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/clientes/plantillas"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
)

func TestGenerarReporteConPrism(t *testing.T) {
	gestorURL := os.Getenv("PRISM_GESTOR_URL")
	plantillasURL := os.Getenv("PRISM_PLANTILLAS_URL")
	if gestorURL == "" || plantillasURL == "" {
		t.Skip("configurar PRISM_GESTOR_URL y PRISM_PLANTILLAS_URL")
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	httpCliente := &http.Client{Timeout: 5 * time.Second}

	gestor, err := gestorinfo.NewClientWithResponses(
		gestorURL, gestorinfo.WithHTTPClient(httpCliente),
	)
	if err != nil {
		t.Fatal(err)
	}
	registros, err := gestor.ListRegistrosWithResponse(ctx, &gestorinfo.ListRegistrosParams{})
	if err != nil {
		t.Fatal(err)
	}
	if registros.StatusCode() != http.StatusOK ||
		registros.JSON200 == nil || len(registros.JSON200.Elementos) == 0 {
		t.Fatalf("G2: se esperaba al menos un registro, HTTP %d", registros.StatusCode())
	}

	clientePlantillas, err := plantillas.NewClientWithResponses(
		plantillasURL, plantillas.WithHTTPClient(httpCliente),
	)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	respuesta, err := clientePlantillas.ObtenerPlantillaWithResponse(
		ctx, id, func(_ context.Context, req *http.Request) error {
			req.Header.Set("Authorization", "Bearer token-de-prueba")
			return nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta.StatusCode() != http.StatusOK ||
		respuesta.JSON200 == nil || len(respuesta.JSON200.Contenido) == 0 {
		t.Fatalf("G3: se esperaba una plantilla con contenido, HTTP %d", respuesta.StatusCode())
	}

	contenido, err := json.Marshal(respuesta.JSON200.Contenido)
	if err != nil {
		t.Fatal(err)
	}
	var plantilla service.Plantilla
	if err := json.Unmarshal(contenido, &plantilla); err != nil {
		t.Fatalf("G3: contenido incompatible con la plantilla de la prueba: %v", err)
	}
	plantilla.ID = respuesta.JSON200.Id.String()

	if len(plantilla.Columnas) == 0 {
		t.Log("G3: el ejemplo viene sin columnas; se usa el mapeo provisional del Hito 1")
		plantilla.Columnas = []service.Columna{
			{Campo: "folio", Encabezado: "Código"},
			{Campo: "nombre", Encabezado: "Nombre"},
		}
	}

	registro := registros.JSON200.Elementos[0]
	if registro.Folio == "" || registro.Nombre == "" {
		t.Fatal("G2: el registro del mock debe incluir folio y nombre")
	}
	fila := map[string]any{
		"folio":  registro.Folio,
		"nombre": registro.Nombre,
	}
	reporte, err := service.NuevoGeneradorReportes().Generar(
		ctx, plantilla, []map[string]any{fila}, "xlsx",
	)
	if err != nil {
		t.Fatalf("generar XLSX con datos de G2 y plantilla de G3: %v", err)
	}

	libro, err := excelize.OpenReader(bytes.NewReader(reporte))
	if err != nil {
		t.Fatalf("abrir XLSX generado: %v", err)
	}
	defer func() {
		if err := libro.Close(); err != nil {
			t.Error(err)
		}
	}()

	filas, err := libro.GetRows("Reporte")
	if err != nil {
		t.Fatal(err)
	}
	if len(filas) != 3 || len(filas[0]) == 0 ||
		len(filas[1]) != len(plantilla.Columnas) || len(filas[2]) != len(plantilla.Columnas) {
		t.Fatalf("se esperaba un título, los encabezados y una fila de datos: %v", filas)
	}
	if filas[0][0] != plantilla.Titulo {
		t.Errorf("título: se obtuvo %q, se esperaba %q", filas[0][0], plantilla.Titulo)
	}
	for i, columna := range plantilla.Columnas {
		valor, ok := fila[columna.Campo].(string)
		if !ok {
			t.Fatalf("la columna %q no corresponde a un campo de la prueba de G2", columna.Campo)
		}
		if filas[1][i] != columna.Encabezado || filas[2][i] != valor {
			t.Errorf("columna %d: se obtuvo %q / %q, se esperaba %q / %q",
				i+1, filas[1][i], filas[2][i], columna.Encabezado, valor)
		}
	}
}
