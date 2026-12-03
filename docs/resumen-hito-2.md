# Hito 2 — MS Reportes: resumen técnico y guía de pruebas

> Documento de apoyo para el equipo. Explica qué se implementó en el Hito 2 y
> cómo probarlo localmente. El alcance completo está en el plan definitivo
> (`Plan_Definitivo_MS_Reportes (2).pdf`).

---

## 1. Resumen

En el Hito 2 se eliminó el mock propio de `POST /api/reportes` y se agregó:

- **Persistencia real en PostgreSQL** (migración Goose + repositorio sqlc + tabla de auditoría).
- **Autenticación y autorización JWT** (EdDSA/RS256) contra `AUTH_JWKS_URL`, con el permiso `reportes:generar`.
- **Integración real con G2** (Gestor de Información) y **G3** (Plantillas).
- **Errores en formato RFC 9457** (`application/problem+json`) sin trazas ni datos internos.
- **Pruebas E2E** contra PostgreSQL real, con **golden**, **zonas horarias** y evidencia de **run en rojo**.
- **Cobertura** de Go y del frontend para el Quality Gate de SonarQube.

El contrato se mantuvo **compatible** con el Hito 1 (oasdiff no reporta cambios breaking).

---

## 2. Qué se implementó (por sección del plan)

### A. Persistencia, seguridad y observabilidad

| Elemento             | Archivo(s)                                   | Descripción                                                                                                                                                                           |
| :------------------- | :------------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Migración Goose      | `apps/api/db/migrations/00002_auditoria.sql` | Crea `auditoria_reportes` (`id`, `usuario_id`, `plantilla_id`, `plantilla_version`, `formato`, `tamano_bytes`, `creado_en`). Tipos: `UUID`, `bigint` (pesos enteros) y `timestamptz`. |
| Consultas sqlc       | `apps/api/db/queries/auditoria.sql`          | `RegistrarGeneracion` y `ContarGeneraciones`.                                                                                                                                         |
| Repositorio generado | `apps/api/internal/repository/`              | Regenerado con `make generate` (no se edita a mano).                                                                                                                                  |
| Store                | `apps/api/internal/store/auditoria.go`       | `AlmacenAuditoria` implementa `RegistradorAuditoria`.                                                                                                                                 |
| Autenticación        | `apps/api/internal/auth/auth.go`             | Valida JWT contra JWKS (`keyfunc` + `golang-jwt`) y expone `Identidad` (`usuario_id`, `permisos`).                                                                                    |
| Middleware de auth   | `apps/api/internal/api/auth.go`              | Exige token y permiso `reportes:generar`; responde 401/403 en RFC 9457.                                                                                                               |
| Configuración        | `apps/api/internal/api/config.go`            | `AUTH_JWKS_URL`, `GESTOR_INFORMACION_URL` y `PLANTILLAS_URL` ahora son **obligatorias**.                                                                                              |
| Observabilidad       | `apps/api/internal/api/api.go`               | Logs JSON `slog` (servicio, version, request_id, metodo, ruta, estado, duracion_ms); reenvía `X-Request-Id`.                                                                          |

### B. Integración real de proveedores (G2/G3)

| Elemento     | Archivo(s)                                           | Descripción                                                                              |
| :----------- | :--------------------------------------------------- | :--------------------------------------------------------------------------------------- |
| Adaptador G2 | `apps/api/internal/clientes/gestorinfo/adaptador.go` | `ListarRegistros(loteID)` → filas. Reenvía JWT + `X-Request-Id`, timeout 5 s.            |
| Adaptador G3 | `apps/api/internal/clientes/plantillas/adaptador.go` | `ObtenerPlantilla(id)` → plantilla + versión. Traduce `contenido` a `titulo`/`columnas`. |
| Orquestador  | `apps/api/internal/service/reporte_orquestador.go`   | Resuelve plantilla/datos (inline o G2/G3) → motor → auditoría. Sin HTTP/SQL en el motor. |

### C. E2E, golden, zonas horarias y modos de falla

| Elemento       | Archivo(s)                                           | Descripción                                                                                        |
| :------------- | :--------------------------------------------------- | :------------------------------------------------------------------------------------------------- |
| E2E encadenado | `apps/api/e2e/reporte_e2e_test.go`                   | Flujo G2/G3 → PDF/XLSX → auditoría contra PostgreSQL real (Testcontainers).                        |
| Golden         | `apps/api/e2e/testdata/reporte-encadenado.golden.md` | Contenido lógico determinista del reporte.                                                         |
| Rechazos       | `apps/api/e2e/reporte_e2e_test.go`                   | Campo ausente (422), permiso insuficiente (403), proveedor caído (502), **sin registro de éxito**. |
| Zonas horarias | `apps/api/e2e/reporte_e2e_test.go`                   | `TestZonaHorariaGeneracion` (UTC, Pacific/Auckland, America/Santiago).                             |
| Concurrencia   | `apps/api/e2e/reporte_e2e_test.go`                   | 8 generaciones concurrentes + auditoría correcta.                                                  |
| Modos de falla | `docs/modos-de-falla.md`                             | Documento completo actualizado.                                                                    |
| Run en rojo    | `docs/evidencia-run-rojo.md`                         | Evidencia del fallo intencional (protección quitada).                                              |

### D. Calidad y publicación (preparada)

- **Cobertura Go**: `pnpm test:e2e:api` genera `coverage.out` (binario compilado con `-cover` + `GOCOVERDIR`).
- **Cobertura frontend**: `pnpm test` genera `apps/web/coverage/lcov.info`.
- **SBOM CycloneDX**: `make sbom`.
- **oasdiff**: sin cambios breaking contra `main`.
- **SonarQube**: `sonar-project.properties` listo (excluye código generado).

---

## 3. Cambios al contrato OpenAPI

`POST /api/reportes` sigue igual en lo esencial, pero ahora:

```jsonc
{
  "formato": "pdf",                 // obligatorio ("pdf" | "xlsx")
  "plantilla": { ... },             // OPCIONAL (antes obligatorio)
  "datos": [ ... ],                 // OPCIONAL (antes obligatorio)
  "origen": {                       // NUEVO (opcional)
    "plantilla_id": "uuid",         // consultar G3
    "lote_id": "uuid"               // consultar G2
  }
}
```

- Si vienen `plantilla`/`datos` inline, se usan como en el Hito 1.
- Si vienen `origen.plantilla_id` y `origen.lote_id`, el servicio consulta G3 y G2.
- Se puede combinar (p. ej. plantilla inline + datos desde G2).
- Nuevas respuestas documentadas: `401`, `403` y `502`.

**Validación**: si no hay ni `plantilla` ni `origen.plantilla_id` → `422`; si no hay ni `datos` ni `origen.lote_id` → `422`.

---

## 4. Arquitectura

```
HTTP (Huma)
   │
   ▼
api (handler + middleware JWT/permiso)
   │
   ▼
service.ServicioReporte (orquestador) ──► GeneradorReportes (motor puro: sin HTTP/SQL)
   │        │            │
   │        │            └──► ProveedorDatos (G2) / ProveedorPlantillas (G3)   [adaptadores]
   │        │
   │        └──► RegistradorAuditoria (interfaz) ──► store.AlmacenAuditoria ──► PostgreSQL (sqlc)
   │
   └──► (devuelve bytes del archivo + registra auditoría)
```

- **Handler → Service → Store**, sin saltos de capa.
- El **motor** sigue recibiendo `(plantilla, filas, formato)` y devolviendo bytes.
- Los **adaptadores** son la única parte que hace HTTP a G2/G3.
- El **store** es la única parte que hace SQL.

---

## 5. Requisitos

- **Go 1.26.11** (o superior con `toolchain go1.26.11`).
- **Node 22.22.0** y **pnpm 10.13.1**.
- **Docker** (solo para las pruebas E2E con Testcontainers y `make sbom`).

> En este entorno se instalaron `go`, `node` y `pnpm` manualmente. En CI ya están
> fijados por `.nvmrc`, `apps/api/go.mod` y `pnpm-workspace.yaml`.

---

## 6. Instalación

```bash
cp .env.example .env          # y completa los valores (sobre todo AUTH_JWKS_URL, GESTOR_INFORMACION_URL, PLANTILLAS_URL)
pnpm install --frozen-lockfile
cd apps/api && go mod download && cd ../..
```

---

## 7. Cómo probar

### 7.1 Verificación completa (lo que corre el CI en `calidad`)

```bash
pnpm verify
```

Ejecuta, en orden: `prettier --check`, `oxlint --deny-warnings`, `typecheck`,
`vitest` (con cobertura), build de `apps/web`, `gofmt` + `go vet`, y `go test ./...`.

### 7.2 Pruebas unitarias Go (sin Docker)

```bash
cd apps/api
go test ./internal/...      # motor, orquestador, auth, api, store, clientes
```

Casos destacados:

| Test                                           | Qué valida                                                                                           |
| :--------------------------------------------- | :--------------------------------------------------------------------------------------------------- |
| `internal/service/reporte_orquestador_test.go` | Orquestador: inline, desde proveedores, rechazos, auditoría fallida.                                 |
| `internal/service/formato_interno_test.go`     | Formato de fecha `Generado:` bajo UTC/Santiago/Auckland.                                             |
| `internal/api/acceso_test.go`                  | **Matriz de acceso**: sin token (401), inválido/vencido (401), sin permiso (403), con permiso (200). |
| `internal/api/reportes_test.go`                | Descarga PDF/XLSX y rechazo de formato inválido.                                                     |
| `internal/auth/auth_test.go`                   | Autenticación y autorización.                                                                        |

### 7.3 Pruebas E2E (con Docker/Testcontainers)

```bash
pnpm test:e2e:api
```

Esto:

1. Compila el binario de la API con `-cover`.
2. Levanta PostgreSQL real (Testcontainers) y aplica las migraciones.
3. Levanta mocks HTTP locales de G2/G3 y un JWKS de prueba.
4. Ejecuta el flujo encadenado (G2/G3 → PDF/XLSX → auditoría), rechazos,
   concurrencia y zonas horarias.
5. Compara contra el golden y convierte la cobertura a `coverage.out`.

> Alternativa sin Docker: define `TEST_DATABASE_URL` apuntando a un PostgreSQL
> local; las pruebas usan esa URL en lugar de Testcontainers.

Si solo quieres el test de salud (no usa Docker):

```bash
cd apps/api && go test ./e2e/ -run TestBinarioSaludYDocs -v
```

### 7.4 Pruebas del frontend (vitest)

```bash
pnpm test
```

Genera `apps/web/coverage/lcov.info`. Cubre las API (`descarga-reportes.api.ts`,
`estado-servicio.api.ts`) y los componentes/hooks React (`DescargaReportes`,
`EstadoServicio`) con `@testing-library/react` + `jsdom`. Cobertura actual ≈ 96 %.

### 7.5 Codegen y contrato

```bash
pnpm codegen          # regenera contracts/openapi.yaml y apps/web/src/api/schema.d.ts
pnpm codegen && git diff --exit-code   # en CI verifica que no haya drift
```

Verificar compatibilidad del contrato (oasdiff):

```bash
cd apps/api
go run github.com/oasdiff/oasdiff@v1.35.0 breaking /tmp/base.yaml ../../contracts/openapi.yaml --fail-on ERR
```

### 7.6 Cobertura

- **Go**: `coverage.out` (desde `pnpm test:e2e:api`). Ver resumen:

  ```bash
  cd apps/api && go tool cover -func=../../coverage.out | tail -1
  ```

- **Frontend**: `apps/web/coverage/lcov.info` (desde `pnpm test`).

`sonar-project.properties` excluye el código generado (`internal/repository/**` y
`internal/clientes/**/cliente.gen.go`), por lo que la cobertura real de código
propio es ~75 % (Go) y ~96 % (frontend).

### 7.7 SBOM CycloneDX (entrega)

```bash
make sbom
```

Genera `sbom/api.cdx.json` y `sbom/web.cdx.json` con Trivy.

---

## 8. Prueba manual de la API (con JWT real)

`POST /api/reportes` ahora exige un JWT válido. Para probarlo a mano necesitas:

1. Un **JWKS** servido en `AUTH_JWKS_URL`.
2. Un **JWT** firmado con la clave privada correspondiente y el claim
   `permisos: ["reportes:generar"]`.

### 8.1 Generar un JWKS + JWT de prueba (opcional)

Guarda esto como `apps/api/cmd/genjwt/main.go` (herramienta temporal, no se
commitea) y ejecuta `go run ./cmd/genjwt` desde `apps/api`:

```go
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func main() {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	kid := "dev"

	// 1) sirve el JWKS en :8081
	go func() {
		http.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
				"kty": "OKP", "use": "sig", "alg": "EdDSA", "kid": kid,
				"crv": "Ed25519", "x": base64.RawURLEncoding.EncodeToString(pub),
			}}})
		})
		_ = http.ListenAndServe(":8081", nil)
	}()

	// 2) imprime un JWT con el permiso
	claims := jwt.MapClaims{
		"sub":      "550e8400-e29b-41d4-a716-446655440000",
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(time.Hour).Unix(),
		"permisos": []string{"reportes:generar"},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = kid
	firmado, _ := token.SignedString(priv)
	fmt.Println(firmado)
	time.Sleep(10 * time.Minute)
}
```

Luego arranca la API con `AUTH_JWKS_URL=http://127.0.0.1:8081/.well-known/jwks.json`.

### 8.2 Llamadas de ejemplo

```bash
TOKEN="<pega aquí el JWT impreso>"

# Reporte con plantilla y datos inline (como Hito 1)
curl -i -X POST http://localhost:5111/api/reportes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "formato": "pdf",
    "plantilla": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "titulo": "Resumen de documentos",
      "columnas": [
        {"campo": "codigo", "encabezado": "Código"},
        {"campo": "estado", "encabezado": "Estado"}
      ]
    },
    "datos": [
      {"codigo": "DOC-001", "estado": "Aprobado"}
    ]
  }' --output reporte.pdf

# Reporte desde G2/G3 (origen)
curl -i -X POST http://localhost:5111/api/reportes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "formato": "xlsx",
    "origen": {
      "plantilla_id": "550e8400-e29b-41d4-a716-446655440000",
      "lote_id": "660e8400-e29b-41d4-a716-446655440000"
    }
  }' --output reporte.xlsx

# Sin token → 401
curl -i -X POST http://localhost:5111/api/reportes \
  -H "Content-Type: application/json" -d '{"formato":"pdf"}'

# Sin datos ni origen → 422
curl -i -X POST http://localhost:5111/api/reportes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"formato":"pdf"}'
```

---

## 9. Integración con G2/G3 usando Prism (mocks)

Mientras G2/G3 reales estén en desarrollo, puedes levantarlos con Prism:

```sh
pnpm --filter @pingeso-civil/ms-reportes-ui exec prism mock -p 4010 ../../contracts/externos/gestor-de-info.yaml
pnpm --filter @pingeso-civil/ms-reportes-ui exec prism mock -p 4011 ../../contracts/externos/plantillas.yaml
```

Y probar los clientes Go contra esos mocks:

```powershell
$env:PRISM_GESTOR_URL = 'http://127.0.0.1:4010'
$env:PRISM_PLANTILLAS_URL = 'http://127.0.0.1:4011'
go test -v ./internal/clientes
```

---

## 10. Notas y pendientes

- **Variables obligatorias nuevas**: `AUTH_JWKS_URL`, `GESTOR_INFORMACION_URL`,
  `PLANTILLAS_URL`. El proceso termina si falta alguna.
- **PDF del plan**: `Plan_Definitivo_MS_Reportes (2).pdf` no se commitea (queda sin trackear).
- **SonarQube**: Quality Gate verificado en verde en instancia local (`Passed`, `0` bugs, `0` vulnerabilidades, `0` hotspots, `0.0%` duplicación, `80.7%` cobertura con `coverage.out` + `apps/web/coverage/lcov.info`).
- **Trivy image**: si aparecen CVEs HIGH/CRITICAL sin fix, se justifican en `.trivyignore.yaml`.
- **Publicación**: tag `hito-2`, GitHub Release (con `openapi.yaml` + SBOM) e Issue de entrega — pasos manuales en GitHub (no se hacen desde este entorno).

---

## 11. Mapeo rápido a la checklist de entrega

| Evidencia                                          | Estado                                   |
| :------------------------------------------------- | :--------------------------------------- |
| Commit evaluado (tag `hito-2`)                     | Pendiente de tag (manual)                |
| Pipeline `calidad`, `seguridad`, `imagen` en verde | Preparado (verificar en PR)              |
| `openapi.yaml` + oasdiff contra `hito-1`           | ✅ Sin breaking                          |
| SBOM CycloneDX                                     | `make sbom`                              |
| SonarQube Quality Gate verde                       | ✅ Verificado en instancia local (80.7%) |
| `docs/modos-de-falla.md` actualizado               | ✅                                       |
| Golden en `apps/api/e2e/testdata/`                 | ✅                                       |
| Evidencia run en rojo                              | ✅ `docs/evidencia-run-rojo.md`          |
| Issue "Entrega Hito 2"                             | Pendiente (manual)                       |
