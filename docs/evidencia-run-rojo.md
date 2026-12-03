# Evidencia de fallo intencional (run en rojo)

Para demostrar que las pruebas detectan fallas, se quitó temporalmente la
autorización por permiso del middleware de `POST /api/reportes` (el bloque que
responde `403` cuando la identidad no tiene `reportes:generar`) y se ejecutó la
matriz de acceso. La protección se restauró de inmediato tras capturar la
evidencia.

## Comando ejecutado

```bash
cd apps/api && go test ./internal/api/ -run TestMatrizAcceso -v
```

## Resultado en rojo

El caso `sin_permiso` (token válido sin el permiso `reportes:generar`) pasó a
responder `200` en lugar de `403`, y la prueba falló como se esperaba:

```
=== RUN   TestMatrizAcceso/sin_permiso
    acceso_test.go:111: estado 200, se esperaba 403: %PDF-1.3
--- FAIL: TestMatrizAcceso (0.03s)
    --- PASS: TestMatrizAcceso/sin_token (0.00s)
    --- PASS: TestMatrizAcceso/token_inválido (0.00s)
    --- PASS: TestMatrizAcceso/token_vencido (0.00s)
    --- FAIL: TestMatrizAcceso/sin_permiso (0.01s)
    --- PASS: TestMatrizAcceso/con_permiso (0.00s)
FAIL
FAIL	github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/api	0.041s
```

## Restauración

Tras capturar la evidencia, se restauró el bloque de autorización y la matriz
volvió a pasar en verde (`go test ./internal/api/...` → `ok`).
