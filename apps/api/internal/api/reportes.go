package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/auth"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
)

const tipoPDF = "application/pdf"
const tipoXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

type columnaReporte struct {
	Campo      string `json:"campo" minLength:"1" maxLength:"128" pattern:"^[A-Za-z_][A-Za-z0-9_]*$" example:"codigo"`
	Encabezado string `json:"encabezado" minLength:"1" maxLength:"120" example:"Código"`
}

type plantillaReporte struct {
	ID       string           `json:"id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	Titulo   string           `json:"titulo" minLength:"1" maxLength:"120" example:"Resumen de documentos"`
	Columnas []columnaReporte `json:"columnas" minItems:"1" maxItems:"30"`
}

// origenReporte permite resolver la plantilla y los datos desde G3 y G2 en
// lugar de enviarlos inline. Ambos identificadores son opcionales e
// independientes.
type origenReporte struct {
	PlantillaID string `json:"plantilla_id,omitempty" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000" doc:"Identificador de la plantilla en MS Plantillas (G3)."`
	LoteID      string `json:"lote_id,omitempty" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000" doc:"Identificador del lote cuyos registros se consultan en MS Gestor de Información (G2)."`
}

type solicitudReporte struct {
	Body struct {
		Formato   string            `json:"formato" enum:"pdf,xlsx" example:"pdf"`
		Plantilla *plantillaReporte `json:"plantilla,omitempty"`
		Datos     []map[string]any  `json:"datos,omitempty" maxItems:"1000"`
		Origen    *origenReporte    `json:"origen,omitempty"`
	}
}

type archivoReporte struct {
	Tipo        string `header:"Content-Type"`
	Disposicion string `header:"Content-Disposition"`
	Body        []byte
}

func registrarReportes(api huma.API, servicio *service.ServicioReporte, autenticador *auth.Autenticador) {
	operacion := huma.Operation{
		OperationID:  "generar-reporte",
		Method:       http.MethodPost,
		Path:         "/api/reportes",
		Summary:      "Genera y descarga un reporte PDF o XLSX",
		Tags:         []string{"Reportes"},
		MaxBodyBytes: 1024 * 1024,
		Errors: []int{
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusRequestEntityTooLarge,
			http.StatusBadGateway,
			http.StatusGatewayTimeout,
			http.StatusInternalServerError,
		},
		Extensions: map[string]any{"x-permiso": permisoGenerarReporte},
		Responses: map[string]*huma.Response{
			"200": {
				Description: "Archivo generado",
				Content: map[string]*huma.MediaType{
					tipoPDF:  {Schema: &huma.Schema{Type: "string", Format: "binary"}},
					tipoXLSX: {Schema: &huma.Schema{Type: "string", Format: "binary"}},
				},
			},
		},
		Middlewares: huma.Middlewares{autenticacionMiddleware(autenticador)},
	}

	huma.Register(api, operacion, func(ctx context.Context, entrada *solicitudReporte) (*archivoReporte, error) {
		ctx, cancelar := context.WithTimeout(ctx, 10*time.Second)
		defer cancelar()

		identidad, ok := auth.IdentidadDesdeContexto(ctx)
		if !ok {
			return nil, huma.Error401Unauthorized("autenticación requerida")
		}
		credenciales, _ := credencialesDesdeContexto(ctx)

		cuerpo := entrada.Body
		solicitud := service.SolicitudReporte{
			Formato:      cuerpo.Formato,
			Datos:        cuerpo.Datos,
			UsuarioID:    identidad.UsuarioID,
			Credenciales: service.Credenciales{TokenJWT: credenciales.TokenJWT, RequestID: credenciales.RequestID},
		}

		if cuerpo.Plantilla != nil {
			plantilla := service.Plantilla{ID: cuerpo.Plantilla.ID, Titulo: cuerpo.Plantilla.Titulo}
			for _, columna := range cuerpo.Plantilla.Columnas {
				plantilla.Columnas = append(plantilla.Columnas, service.Columna{
					Campo: columna.Campo, Encabezado: columna.Encabezado,
				})
			}
			solicitud.Plantilla = &plantilla
		}
		if cuerpo.Origen != nil {
			solicitud.OrigenPlantillaID = parseUUID(cuerpo.Origen.PlantillaID)
			solicitud.OrigenLoteID = parseUUID(cuerpo.Origen.LoteID)
		}

		resultado, err := servicio.Generar(ctx, solicitud)
		switch {
		case errors.Is(err, service.ErrPlantillaNoDefinida),
			errors.Is(err, service.ErrDatosNoDefinidos),
			errors.Is(err, service.ErrPlantillaInvalida),
			errors.Is(err, service.ErrFormatoNoSoportado):
			return nil, huma.Error422UnprocessableEntity(err.Error())
		case errors.Is(err, service.ErrProveedorNoDisponible):
			return nil, huma.Error502BadGateway("proveedor externo no disponible")
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			return nil, huma.Error504GatewayTimeout("se agotó el tiempo de generación")
		case err != nil:
			return nil, huma.Error500InternalServerError("no se pudo generar el reporte")
		}

		tipo := tipoPDF
		if resultado.Formato == service.FormatoXLSX {
			tipo = tipoXLSX
		}
		return &archivoReporte{
			Tipo:        tipo,
			Disposicion: `attachment; filename="reporte.` + resultado.Formato + `"`,
			Body:        resultado.Archivo,
		}, nil
	})
}

func parseUUID(valor string) uuid.UUID {
	id, err := uuid.Parse(valor)
	if err != nil {
		return uuid.Nil
	}
	return id
}
