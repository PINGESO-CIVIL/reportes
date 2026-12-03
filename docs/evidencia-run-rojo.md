# Evidencia de fallo intencional (run en rojo)

Para demostrar que la suite **E2E** detecta fallas reales de seguridad e integridad en PostgreSQL, se quitó temporalmente la autorización por permiso del middleware de `POST /api/reportes` en `apps/api/internal/api/auth.go` (el bloque que responde `403` cuando la identidad no tiene `reportes:generar`) y se ejecutó la suite E2E completa contra el binario compilado y PostgreSQL real. La protección se restauró de inmediato tras capturar la evidencia.

## Comando ejecutado

```bash
pnpm test:e2e:api
```

## Resultado en rojo

Al omitir el control de permiso, el subtest `TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito/permiso_insuficiente` dejó de recibir `403` y generó un PDF con `200`, provocando además que se insertara una fila indebida en `auditoria_reportes` (`2 → 3`):

```text
=== RUN   TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito/permiso_insuficiente
    reporte_e2e_test.go:427: estado 200, se esperaba 403: %PDF-1.3
        ...
=== RUN   TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito/proveedor_caído
=== NAME  TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito
    reporte_e2e_test.go:433: los rechazos registraron éxito: 2 → 3
--- FAIL: TestFlujoCompletoReporte (3.24s)
    --- PASS: TestFlujoCompletoReporte/descarga_XLSX_encadenada_con_golden (0.03s)
    --- PASS: TestFlujoCompletoReporte/descarga_PDF_encadenada (0.01s)
    --- FAIL: TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito (0.02s)
        --- PASS: TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito/campo_obligatorio_ausente (0.00s)
        --- FAIL: TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito/permiso_insuficiente (0.00s)
        --- PASS: TestFlujoCompletoReporte/rechazos_sin_registro_de_éxito/proveedor_caído (0.00s)
    --- PASS: TestFlujoCompletoReporte/concurrencia (0.04s)
FAIL
FAIL	github.com/PINGESO-CIVIL/ms-reportes/apps/api/e2e	8.061s
```

## Restauración

Tras capturar la evidencia, se restauró el bloque de autorización en `apps/api/internal/api/auth.go` y se volvió a ejecutar `pnpm test:e2e:api`, pasando la suite E2E completa en verde (`TestBinarioSaludYDocs`, `TestFlujoCompletoReporte` y `TestZonaHorariaGeneracion` → `PASS`).
