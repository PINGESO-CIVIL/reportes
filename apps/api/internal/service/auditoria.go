package service

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// RegistroAuditoria describe una generación de reporte para persistir en la
// tabla de auditoría propia: quién (usuario), qué (formato y versión de
// plantilla) y cuándo (creado_en).
type RegistroAuditoria struct {
	ID               uuid.UUID
	UsuarioID        uuid.UUID
	PlantillaID      uuid.UUID
	PlantillaVersion int
	Formato          string
	TamanoBytes      int64
	CreadoEn         time.Time
}

// RegistradorAuditoria persiste el registro de generación en PostgreSQL.
type RegistradorAuditoria interface {
	RegistrarGeneracion(ctx context.Context, registro RegistroAuditoria) error
}
