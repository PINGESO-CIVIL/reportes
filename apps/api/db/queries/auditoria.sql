-- name: RegistrarGeneracion :one
INSERT INTO auditoria_reportes (
    id, usuario_id, plantilla_id, plantilla_version, formato, tamano_bytes, creado_en
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id;

-- name: ContarGeneraciones :one
SELECT count(*)::bigint AS total FROM auditoria_reportes;
