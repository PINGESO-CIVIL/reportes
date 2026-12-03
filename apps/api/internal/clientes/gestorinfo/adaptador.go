// Package gestorinfo adapta el cliente generado de Gestor de Información (G2)
// a la interfaz que consume el servicio de reportes.
package gestorinfo

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
)

// AdaptadorDatos consulta los registros limpios de G2 y los convierte en las
// filas del reporte.
type AdaptadorDatos struct {
	cliente *ClientWithResponses
}

// NuevoAdaptadorDatos crea el adaptador con la URL base y el timeout del
// cliente HTTP.
func NuevoAdaptadorDatos(baseURL string, timeout time.Duration) (*AdaptadorDatos, error) {
	cliente, err := NewClientWithResponses(baseURL, WithHTTPClient(&http.Client{Timeout: timeout}))
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el cliente de Gestor de Información: %w", err)
	}
	return &AdaptadorDatos{cliente: cliente}, nil
}

// ListarRegistros obtiene los registros del lote indicado y los devuelve como
// filas listas para el motor. Reenvía el JWT y el X-Request-Id.
func (a *AdaptadorDatos) ListarRegistros(ctx context.Context, loteID uuid.UUID, cred service.Credenciales) ([]map[string]any, error) {
	if a == nil || a.cliente == nil {
		return nil, fmt.Errorf("cliente de Gestor de Información no inicializado")
	}

	tamano := 200
	resp, err := a.cliente.ListRegistrosWithResponse(ctx, &ListRegistrosParams{
		LoteId:       &loteID,
		TamanoPagina: &tamano,
	}, a.editor(cred))
	if err != nil {
		return nil, fmt.Errorf("no se pudo consultar a Gestor de Información: %w", err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return nil, fmt.Errorf("Gestor de Información respondió HTTP %d", resp.StatusCode())
	}

	filas := make([]map[string]any, 0, len(resp.JSON200.Elementos))
	for _, registro := range resp.JSON200.Elementos {
		filas = append(filas, map[string]any{
			"id":        registro.Id.String(),
			"folio":     registro.Folio,
			"nombre":    registro.Nombre,
			"correo":    registro.Correo,
			"lote_id":   registro.LoteId.String(),
			"posicion":  registro.Posicion,
			"creado_en": registro.CreadoEn.UTC().Format(time.RFC3339),
		})
	}
	return filas, nil
}

// editor inyecta las cabeceras de identidad y correlación en cada llamada.
func (a *AdaptadorDatos) editor(cred service.Credenciales) RequestEditorFn {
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
