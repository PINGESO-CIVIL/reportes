-- +goose Up
-- Registro de auditoría de generaciones de reporte (quién, qué y cuándo).
CREATE TABLE auditoria_reportes (
    id UUID PRIMARY KEY,
    usuario_id UUID NOT NULL,
    plantilla_id UUID NOT NULL,
    plantilla_version INTEGER NOT NULL,
    formato TEXT NOT NULL CHECK (formato IN ('pdf', 'xlsx')),
    tamano_bytes BIGINT NOT NULL CHECK (tamano_bytes >= 0),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX auditoria_reportes_creado_en_idx ON auditoria_reportes (creado_en DESC);

-- +goose Down
DROP TABLE auditoria_reportes;
