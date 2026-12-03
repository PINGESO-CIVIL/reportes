// Package plantillas adapta el cliente generado de Plantillas (G3) a la
// interfaz que consume el servicio de reportes.
package plantillas

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
)

// AdaptadorPlantillas obtiene la plantilla desde G3 y traduce su contenido a la
// estructura que espera el motor de reportes.
type AdaptadorPlantillas struct {
	cliente *ClientWithResponses
}

// NuevoAdaptadorPlantillas crea el adaptador con la URL base y el timeout del
// cliente HTTP.
func NuevoAdaptadorPlantillas(baseURL string, timeout time.Duration) (*AdaptadorPlantillas, error) {
	cliente, err := NewClientWithResponses(baseURL, WithHTTPClient(&http.Client{Timeout: timeout}))
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el cliente de Plantillas: %w", err)
	}
	return &AdaptadorPlantillas{cliente: cliente}, nil
}

// ObtenerPlantilla consulta la plantilla por su identificador y devuelve la
// estructura resuelta junto con su versión. Reenvía el JWT y el X-Request-Id.
func (a *AdaptadorPlantillas) ObtenerPlantilla(ctx context.Context, id uuid.UUID, cred service.Credenciales) (service.PlantillaResuelta, error) {
	if a == nil || a.cliente == nil {
		return service.PlantillaResuelta{}, fmt.Errorf("cliente de Plantillas no inicializado")
	}

	resp, err := a.cliente.ObtenerPlantillaWithResponse(ctx, id, a.editor(cred))
	if err != nil {
		return service.PlantillaResuelta{}, fmt.Errorf("no se pudo consultar a Plantillas: %w", err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return service.PlantillaResuelta{}, fmt.Errorf("Plantillas respondió HTTP %d", resp.StatusCode())
	}

	resuelta := mapearPlantilla(resp.JSON200)
	return resuelta, nil
}

// mapearPlantilla extrae el título y las columnas desde el contenido libre de
// la plantilla de G3. El contrato define "contenido" como un objeto con
// "titulo" y "columnas" (arreglo de {campo, encabezado}).
func mapearPlantilla(p *Plantilla) service.PlantillaResuelta {
	plantilla := service.Plantilla{ID: p.Id.String()}

	if titulo, ok := p.Contenido["titulo"].(string); ok {
		plantilla.Titulo = titulo
	}
	if columnas, ok := p.Contenido["columnas"].([]any); ok {
		for _, elemento := range columnas {
			columna, ok := elemento.(map[string]any)
			if !ok {
				continue
			}
			campo, _ := columna["campo"].(string)
			encabezado, _ := columna["encabezado"].(string)
			plantilla.Columnas = append(plantilla.Columnas, service.Columna{Campo: campo, Encabezado: encabezado})
		}
	}

	return service.PlantillaResuelta{Plantilla: plantilla, Version: p.Numero}
}

// editor inyecta las cabeceras de identidad y correlación en cada llamada.
func (a *AdaptadorPlantillas) editor(cred service.Credenciales) RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		if cred.TokenJWT != "" {
			req.Header.Set("Authorization", "Bearer "+cred.TokenJWT)
		}
		if cred.RequestID != "" {
			req.Header.Set("X-Request-Id", cred.RequestID)
		}
		return nil
	}
}
