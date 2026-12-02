package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
	"github.com/danielgtaylor/huma/v2"
)

const tipoPDF = "application/pdf"
const tipoXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type columnaReporte struct {
	Campo      string `json:"campo" minLength:"1" maxLength:"128" pattern:"^[A-Za-z_][A-Za-z0-9_]*$" example:"codigo"`
	Encabezado string `json:"encabezado" minLength:"1" maxLength:"120" example:"Código"`
}

type solicitudReporte struct {
	Body struct {
		Formato   string `json:"formato" enum:"pdf,xlsx" example:"pdf"`
		Plantilla struct {
			ID       string           `json:"id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
			Titulo   string           `json:"titulo" minLength:"1" maxLength:"120" example:"Resumen de documentos"`
			Columnas []columnaReporte `json:"columnas" minItems:"1" maxItems:"30"`
		} `json:"plantilla"`
		Datos []map[string]any `json:"datos" maxItems:"1000"`
	}
}

type archivoReporte struct {
	Tipo        string `header:"Content-Type"`
	Disposicion string `header:"Content-Disposition"`
	Body        []byte
}

func registrarReportes(api huma.API, motor service.GeneradorReportes) {
	huma.Register(api, huma.Operation{
		OperationID:  "generar-reporte",
		Method:       http.MethodPost,
		Path:         "/api/reportes",
		Summary:      "Genera y descarga un reporte PDF o XLSX",
		Tags:         []string{"Reportes"},
		MaxBodyBytes: 1024 * 1024,
		Errors:       []int{http.StatusUnprocessableEntity, http.StatusRequestEntityTooLarge, http.StatusGatewayTimeout, http.StatusInternalServerError},
		Extensions:   map[string]any{"x-permiso": "reportes:generar"},
		Responses: map[string]*huma.Response{
			"200": {
				Description: "Archivo generado",
				Content: map[string]*huma.MediaType{
					tipoPDF:  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
					tipoXLSX: {Schema: &huma.Schema{Type: "string", Format: "binary"}},
				},
			},
		},
	}, func(ctx context.Context, entrada *solicitudReporte) (*archivoReporte, error) {
		ctx, cancelar := context.WithTimeout(ctx, 5*time.Second)
		defer cancelar()

		cuerpo := entrada.Body
		plantilla := service.Plantilla{ID: cuerpo.Plantilla.ID, Titulo: cuerpo.Plantilla.Titulo}
		for _, columna := range cuerpo.Plantilla.Columnas {
			plantilla.Columnas = append(plantilla.Columnas, service.Columna{Campo: columna.Campo, Encabezado: columna.Encabezado})
		}

		archivo, err := motor.Generar(ctx, plantilla, cuerpo.Datos, cuerpo.Formato)
		switch {
		case errors.Is(err, service.ErrPlantillaInvalida), errors.Is(err, service.ErrFormatoNoSoportado):
			return nil, huma.Error422UnprocessableEntity(err.Error())
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			return nil, huma.Error504GatewayTimeout("se agotó el tiempo de generación")
		case err != nil:
			return nil, huma.Error500InternalServerError("no se pudo generar el reporte")
		}

		tipo := tipoPDF
		if cuerpo.Formato == service.FormatoXLSX {
			tipo = tipoXLSX
		}
		return &archivoReporte{Tipo: tipo, Disposicion: `attachment; filename="reporte.` + cuerpo.Formato + `"`, Body: archivo}, nil
	})
}
