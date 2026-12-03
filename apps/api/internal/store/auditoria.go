// Package store encapsula el acceso a PostgreSQL sin lógica de negocio.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/repository"
	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
)

// AlmacenAuditoria persiste los registros de generación de reportes.
type AlmacenAuditoria struct {
	consultas *repository.Queries
}

// NuevoAlmacenAuditoria construye el repositorio de auditoría sobre el pool.
func NuevoAlmacenAuditoria(pool *pgxpool.Pool) *AlmacenAuditoria {
	return &AlmacenAuditoria{consultas: repository.New(pool)}
}

// RegistrarGeneracion guarda el registro de auditoría en PostgreSQL.
func (a *AlmacenAuditoria) RegistrarGeneracion(ctx context.Context, registro service.RegistroAuditoria) error {
	if a == nil || a.consultas == nil {
		return errors.New("repositorio de auditoría no inicializado")
	}
	_, err := a.consultas.RegistrarGeneracion(ctx, repository.RegistrarGeneracionParams{
		ID:               registro.ID,
		UsuarioID:        registro.UsuarioID,
		PlantillaID:      registro.PlantillaID,
		PlantillaVersion: int32(registro.PlantillaVersion),
		Formato:          registro.Formato,
		TamanoBytes:      registro.TamanoBytes,
		CreadoEn:         registro.CreadoEn,
	})
	return err
}

// ContarGeneraciones devuelve el total de registros de auditoría. Útil para
// pruebas y verificaciones.
func (a *AlmacenAuditoria) ContarGeneraciones(ctx context.Context) (int64, error) {
	if a == nil || a.consultas == nil {
		return 0, errors.New("repositorio de auditoría no inicializado")
	}
	return a.consultas.ContarGeneraciones(ctx)
}
