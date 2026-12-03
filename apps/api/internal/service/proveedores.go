package service

import (
	"context"

	"github.com/google/uuid"
)

// Credenciales reúne la identidad del usuario y la correlación de la petición
// para reenviarlas en las llamadas salientes a los proveedores externos.
type Credenciales struct {
	TokenJWT  string
	RequestID string
}

// PlantillaResuelta es el resultado de resolver una plantilla desde el
// MS Plantillas (G3): la estructura para el motor y la versión vigente.
type PlantillaResuelta struct {
	Plantilla Plantilla
	Version   int
}

// ProveedorPlantillas obtiene la plantilla desde el MS Plantillas (G3).
type ProveedorPlantillas interface {
	ObtenerPlantilla(ctx context.Context, id uuid.UUID, cred Credenciales) (PlantillaResuelta, error)
}

// ProveedorDatos obtiene las filas del reporte desde el MS Gestor de
// Información (G2).
type ProveedorDatos interface {
	ListarRegistros(ctx context.Context, loteID uuid.UUID, cred Credenciales) ([]map[string]any, error)
}
