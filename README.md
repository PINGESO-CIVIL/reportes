# MS Reportes

Microservicio del Grupo 1 de PINGESO Civil (`PINGESO-CIVIL/reportes`). Su objetivo es generar reportes finales en PDF o Excel (`xlsx`). El motor recibe los datos del reporte y el identificador o definición de una plantilla, aplica la estructura de esa plantilla a los datos y devuelve el archivo generado.

## Enlaces del repositorio

- **Pipeline CI:** [GitHub Actions](https://github.com/PINGESO-CIVIL/reportes/actions)
- **SonarQube:** el análisis se ejecuta en una instancia local. La evidencia del Hito 0 está en el [PR #4](https://github.com/PINGESO-CIVIL/reportes/pull/4).

## Entrada y salida

- **Entrada:** identificador de la plantilla y datos que se incluirán en el reporte.
- **Salida:** archivo del reporte generado en PDF o Excel (`xlsx`).

## Dependencias directas

- **MS Plantillas de Reporte (Grupo 3):** crea, almacena y versiona las plantillas que definen la estructura de los reportes.
- **MS Gestor de Información (Grupo 2):** carga, valida y organiza la información que se utiliza para generar los reportes.

## Arranque local (Hito 0)

```bash
cp .env.example .env
pnpm install
pnpm exec lefthook install
docker compose up -d --build
```

Para desarrollo con perfil `dev` (`seed` y `mailpit` en `:8025`):

```bash
COMPOSE_PROFILES=dev docker compose up -d --build
```

## Descargar un reporte de prueba (Hito 1)

Abre `http://localhost:5110` y descarga el caso de ejemplo en PDF y XLSX.
La API recibe `POST /api/reportes` con `formato`, la plantilla y las filas en JSON.
Consulta el contrato interactivo en `http://localhost:5111/api/docs` con `API_ENV=dev`.
El caso de prueba usa los documentos ficticios DOC-001 y DOC-002. El permiso
`reportes:generar` se declara en OpenAPI. La autorización efectiva con JWT
corresponde al Hito 2.

### Contratos externos

- G2: [Gestor de Información, revisión importada](https://github.com/PINGESO-CIVIL/gestor-de-info/blob/7732884be229e01d23eca69ff16275455f6834f4/contracts/openapi.yaml).
- G3: [Plantillas, revisión de main](https://github.com/PINGESO-CIVIL/Microservicio-Plantilla-Reporte/blob/d4b71217b6169cc8621ec93bb696e7bab6c28560/contracts/openapi.yaml). Falta confirmar cómo G3 modela las columnas y campos dentro de `contenido`.

Regenera los clientes con `node scripts/codegen-externos.mjs` desde la raíz.
Puedes levantar ambos mocks con estos comandos en terminales separadas:

```sh
pnpm --filter @pingeso-civil/ms-reportes-ui exec prism mock -p 4010 ../../contracts/externos/gestor-de-info.yaml
pnpm --filter @pingeso-civil/ms-reportes-ui exec prism mock -p 4011 ../../contracts/externos/plantillas.yaml
```

El flujo de descarga usa una plantilla y filas entregadas en la solicitud.
Los contratos externos y sus clientes se incluyen para probar la integración de
los proveedores. El adaptador desde sus respuestas al motor se completa cuando
se acuerde el contenido de las plantillas.

Con ambos mocks levantados, prueba los clientes Go desde `apps/api`:

```powershell
$env:PRISM_GESTOR_URL = 'http://127.0.0.1:4010'
$env:PRISM_PLANTILLAS_URL = 'http://127.0.0.1:4011'
go test -v ./internal/clientes
```
