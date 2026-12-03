package e2e_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/xuri/excelize/v2"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/testutil"
)

// Identificadores fijos del escenario determinista de E2E.
const (
	plantillaIDG3 = "550e8400-e29b-41d4-a716-446655440000"
	loteIDG2      = "660e8400-e29b-41d4-a716-446655440000"
	loteCaido     = "deadbeef-0000-4000-8000-000000000000"
	usuarioID     = "770e8400-e29b-41d4-a716-446655440000"
)

// entornoE2E reúne la base de datos, los mocks de G2/G3 y el JWKS de prueba.
type entornoE2E struct {
	dsn     string
	g2URL   string
	g3URL   string
	jwksURL string
	clave   testutil.ClavePrueba
}

func nuevoEntornoE2E(t *testing.T, ctx context.Context) entornoE2E {
	t.Helper()
	dsn := prepararBaseDatos(t, ctx)

	g2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/registros" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Query().Get("lote_id") == loteCaido {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, `{"title":"Error interno","status":500,"detail":"caída simulada"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, registrosJSON())
	}))
	t.Cleanup(g2.Close)

	g3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || !strings.HasPrefix(r.URL.Path, "/api/v1/plantillas/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, plantillaJSON())
	}))
	t.Cleanup(g3.Close)

	clave := testutil.NuevaClavePrueba(t)
	jwksURL := testutil.ServidorJWKS(t, clave.JWKS)

	return entornoE2E{dsn: dsn, g2URL: g2.URL, g3URL: g3.URL, jwksURL: jwksURL, clave: clave}
}

// prepararBaseDatos levanta PostgreSQL (Testcontainers o TEST_DATABASE_URL) y
// aplica las migraciones goose.
func prepararBaseDatos(t *testing.T, ctx context.Context) string {
	t.Helper()
	if dsn := os.Getenv("TEST_DATABASE_URL"); dsn != "" {
		migrar(t, dsn)
		return dsn
	}

	contenedor, err := postgres.Run(ctx, "postgres:17.11@sha256:ff87138949ad9a46f32ff23bd6852b52ce024a13dffe9b4087be98292cdd3b4f",
		postgres.WithDatabase("reportes"),
		postgres.WithUsername("reportes"),
		postgres.WithPassword("clave-e2e"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Skipf("Docker/Testcontainers no disponible; define TEST_DATABASE_URL para omitirlo: %v", err)
	}
	t.Cleanup(func() {
		_ = contenedor.Terminate(context.Background())
	})

	dsn, err := contenedor.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("no se pudo obtener la cadena de conexión: %v", err)
	}
	migrar(t, dsn)
	return dsn
}

func migrar(t *testing.T, dsn string) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("abrir base de datos para migrar: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Ping(); err != nil {
		t.Fatalf("ping a la base de datos: %v", err)
	}
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("configurar dialecto de goose: %v", err)
	}
	if err := goose.Up(db, "../db/migrations"); err != nil {
		t.Fatalf("aplicar migraciones: %v", err)
	}
}

// apiProceso es un binario de la API en ejecución.
type apiProceso struct {
	baseURL string
	cmd     *exec.Cmd
}

func iniciarAPI(t *testing.T, env entornoE2E, tz string) apiProceso {
	t.Helper()
	binario := obtenerBinario(t)
	puerto := puertoLibre(t)

	cmd := exec.Command(binario)
	cmd.Env = append(os.Environ(),
		"API_PORT="+puerto,
		"API_ENV=test",
		"DATABASE_URL="+env.dsn,
		"FRONTEND_URL=http://localhost:5110",
		"TZ="+tz,
		"AUTH_JWKS_URL="+env.jwksURL,
		"GESTOR_INFORMACION_URL="+env.g2URL,
		"PLANTILLAS_URL="+env.g3URL,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("no se pudo iniciar el binario de la API: %v", err)
	}
	t.Cleanup(func() { detener(t, cmd) })

	baseURL := "http://127.0.0.1:" + puerto
	esperarSalud(t, baseURL)
	return apiProceso{baseURL: baseURL, cmd: cmd}
}

func detener(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = cmd.Process.Kill()
	} else {
		_ = cmd.Process.Signal(syscall.SIGTERM)
	}
	_ = cmd.Wait()
}

func esperarSalud(t *testing.T, baseURL string) {
	t.Helper()
	cliente := &http.Client{Timeout: 2 * time.Second}
	for range 50 {
		resp, err := cliente.Get(baseURL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("el binario no respondió 200 en %s/healthz", baseURL)
}

func registrosJSON() string {
	return `{
		"elementos": [
			{"id":"880e8400-e29b-41d4-a716-446655440000","lote_id":"` + loteIDG2 + `","posicion":1,"folio":"DOC-001","nombre":"Camila Soto","correo":"camila@example.com","creado_en":"2026-11-20T12:00:00Z"},
			{"id":"890e8400-e29b-41d4-a716-446655440000","lote_id":"` + loteIDG2 + `","posicion":2,"folio":"DOC-002","nombre":"Pedro Pérez","correo":"pedro@example.com","creado_en":"2026-11-20T12:00:00Z"}
		],
		"total":2,"pagina":1,"tamano_pagina":50
	}`
}

func plantillaJSON() string {
	return `{
		"id":"` + plantillaIDG3 + `",
		"nombre":"Resumen de registros",
		"descripcion":"Registros aceptados",
		"contenido":{
			"titulo":"Resumen de registros",
			"columnas":[
				{"campo":"folio","encabezado":"Código"},
				{"campo":"nombre","encabezado":"Nombre"}
			]
		},
		"activo":true,
		"autor_id":"` + usuarioID + `",
		"created_at":"2026-11-20T12:00:00Z",
		"propietario_id":"` + usuarioID + `",
		"version_actual":1,
		"updated_at":"2026-11-20T12:00:00Z",
		"numero":1
	}`
}

func solicitudConOrigen(formato string) []byte {
	cuerpo := map[string]any{
		"formato": formato,
		"origen": map[string]any{
			"plantilla_id": plantillaIDG3,
			"lote_id":      loteIDG2,
		},
	}
	serializado, _ := json.Marshal(cuerpo)
	return serializado
}

func generarReporte(t *testing.T, baseURL, token string, cuerpo []byte) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, baseURL+"/api/reportes", bytes.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("no se pudo llamar a la API: %v", err)
	}
	datos, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, datos
}

func tokenConPermiso(t *testing.T, clave testutil.ClavePrueba, permisos ...string) string {
	t.Helper()
	return testutil.FirmarJWT(t, clave.Privada, clave.KID, usuarioID, permisos, time.Hour)
}

func contarAuditoria(t *testing.T, dsn string) int64 {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var total int64
	if err := db.QueryRow("SELECT count(*) FROM auditoria_reportes").Scan(&total); err != nil {
		t.Fatalf("contar auditoría: %v", err)
	}
	return total
}

func ultimaAuditoria(t *testing.T, dsn string) (formato string, version int, tamano int64) {
	t.Helper()
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	err = db.QueryRow(
		"SELECT formato, plantilla_version, tamano_bytes FROM auditoria_reportes ORDER BY creado_en DESC LIMIT 1",
	).Scan(&formato, &version, &tamano)
	if err != nil {
		t.Fatalf("consultar última auditoría: %v", err)
	}
	return formato, version, tamano
}

// markdownDesdeXLSX extrae el contenido lógico (título, encabezados y filas) y
// lo representa en Markdown, ignorando la línea de generación con fecha.
func markdownDesdeXLSX(t *testing.T, contenido []byte) string {
	t.Helper()
	libro, err := excelize.OpenReader(bytes.NewReader(contenido))
	if err != nil {
		t.Fatalf("abrir XLSX generado: %v", err)
	}
	defer func() { _ = libro.Close() }()

	filas, err := libro.GetRows("Reporte")
	if err != nil {
		t.Fatalf("leer filas del XLSX: %v", err)
	}
	if len(filas) < 2 {
		t.Fatalf("se esperaban al menos título y encabezados: %v", filas)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", filas[0][0])

	indice := 1
	for indice < len(filas) && strings.HasPrefix(filas[indice][0], "Generado:") {
		indice++
	}
	if indice >= len(filas) {
		t.Fatal("no se encontró la fila de encabezados")
	}
	encabezados := filas[indice]
	fmt.Fprintf(&b, "| %s |\n", strings.Join(encabezados, " | "))

	separador := make([]string, len(encabezados))
	for i := range separador {
		separador[i] = "---"
	}
	fmt.Fprintf(&b, "| %s |\n", strings.Join(separador, " | "))

	for _, fila := range filas[indice+1:] {
		fmt.Fprintf(&b, "| %s |\n", strings.Join(fila, " | "))
	}
	return strings.TrimRight(b.String(), "\n")
}

func extraerGenerado(t *testing.T, contenido []byte) string {
	t.Helper()
	libro, err := excelize.OpenReader(bytes.NewReader(contenido))
	if err != nil {
		t.Fatalf("abrir XLSX: %v", err)
	}
	defer func() { _ = libro.Close() }()
	valor, err := libro.GetCellValue("Reporte", "A2")
	if err != nil {
		t.Fatalf("leer celda de generación: %v", err)
	}
	return valor
}

// TestFlujoCompletoReporte cubre el escenario encadenado (G2/G3 → generación →
// auditoría), los rechazos esperados y la concurrencia.
func TestFlujoCompletoReporte(t *testing.T) {
	ctx := context.Background()
	env := nuevoEntornoE2E(t, ctx)
	api := iniciarAPI(t, env, "America/Santiago")

	token := tokenConPermiso(t, env.clave, "reportes:generar")
	tokenSinPermiso := tokenConPermiso(t, env.clave, "otro:permiso")

	t.Run("descarga XLSX encadenada con golden", func(t *testing.T) {
		resp, datos := generarReporte(t, api.baseURL, token, solicitudConOrigen("xlsx"))
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("estado %d, se esperaba 200: %s", resp.StatusCode, datos)
		}
		if !bytes.HasPrefix(datos, []byte("PK")) {
			t.Fatal("el XLSX no comienza con la firma PK")
		}

		obtenido := markdownDesdeXLSX(t, datos)
		golden, err := os.ReadFile("testdata/reporte-encadenado.golden.md")
		if err != nil {
			t.Fatalf("leer golden: %v", err)
		}
		esperado := strings.TrimRight(string(golden), "\n")
		if obtenido != esperado {
			t.Fatalf("golden distinto.\n--- esperado ---\n%s\n--- obtenido ---\n%s", esperado, obtenido)
		}

		formato, version, tamano := ultimaAuditoria(t, env.dsn)
		if formato != "xlsx" || version != 1 || tamano == 0 {
			t.Fatalf("auditoría inesperada: formato=%q version=%d tamano=%d", formato, version, tamano)
		}
	})

	t.Run("descarga PDF encadenada", func(t *testing.T) {
		resp, datos := generarReporte(t, api.baseURL, token, solicitudConOrigen("pdf"))
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("estado %d, se esperaba 200: %s", resp.StatusCode, datos)
		}
		if !bytes.HasPrefix(datos, []byte("%PDF")) {
			t.Fatal("el PDF no comienza con la firma %PDF")
		}
		if got := contarAuditoria(t, env.dsn); got != 2 {
			t.Fatalf("auditorías: %d, se esperaban 2", got)
		}
	})

	t.Run("rechazos sin registro de éxito", func(t *testing.T) {
		antes := contarAuditoria(t, env.dsn)

		casos := []struct {
			nombre string
			token  string
			cuerpo []byte
			estado int
		}{
			{
				nombre: "campo obligatorio ausente",
				token:  token,
				cuerpo: []byte(`{"formato":"pdf"}`),
				estado: http.StatusUnprocessableEntity,
			},
			{
				nombre: "permiso insuficiente",
				token:  tokenSinPermiso,
				cuerpo: solicitudConOrigen("pdf"),
				estado: http.StatusForbidden,
			},
			{
				nombre: "proveedor caído",
				token:  token,
				cuerpo: []byte(`{"formato":"pdf","origen":{"plantilla_id":"` + plantillaIDG3 + `","lote_id":"` + loteCaido + `"}}`),
				estado: http.StatusBadGateway,
			},
		}

		for _, caso := range casos {
			t.Run(caso.nombre, func(t *testing.T) {
				resp, datos := generarReporte(t, api.baseURL, caso.token, caso.cuerpo)
				if resp.StatusCode != caso.estado {
					t.Fatalf("estado %d, se esperaba %d: %s", resp.StatusCode, caso.estado, datos)
				}
			})
		}

		if despues := contarAuditoria(t, env.dsn); despues != antes {
			t.Fatalf("los rechazos registraron éxito: %d → %d", antes, despues)
		}
	})

	t.Run("concurrencia", func(t *testing.T) {
		antes := contarAuditoria(t, env.dsn)
		const total = 8

		var wg sync.WaitGroup
		errores := make(chan string, total)
		for range total {
			wg.Add(1)
			go func() {
				defer wg.Done()
				resp, datos := generarReporte(t, api.baseURL, token, solicitudConOrigen("xlsx"))
				if resp.StatusCode != http.StatusOK {
					errores <- fmt.Sprintf("estado %d: %s", resp.StatusCode, datos)
				}
			}()
		}
		wg.Wait()
		close(errores)

		for err := range errores {
			t.Error(err)
		}
		if despues := contarAuditoria(t, env.dsn); despues != antes+total {
			t.Fatalf("auditorías tras concurrencia: %d, se esperaban %d", despues, antes+total)
		}
	})
}

// TestZonaHorariaGeneracion verifica que la marca de generación refleje la
// zona horaria del proceso (TZ) en UTC, Auckland y Santiago.
func TestZonaHorariaGeneracion(t *testing.T) {
	ctx := context.Background()
	env := nuevoEntornoE2E(t, ctx)
	token := tokenConPermiso(t, env.clave, "reportes:generar")

	for _, zona := range []string{"UTC", "Pacific/Auckland", "America/Santiago"} {
		t.Run(zona, func(t *testing.T) {
			api := iniciarAPI(t, env, zona)
			resp, datos := generarReporte(t, api.baseURL, token, solicitudConOrigen("xlsx"))
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("estado %d, se esperaba 200: %s", resp.StatusCode, datos)
			}

			generado := extraerGenerado(t, datos)
			loc, err := time.LoadLocation(zona)
			if err != nil {
				t.Fatalf("cargar zona %q: %v", zona, err)
			}
			desfase := time.Now().In(loc).Format("-07:00")
			if !strings.Contains(generado, desfase) {
				t.Fatalf("desfase %q no está en %q", desfase, generado)
			}
		})
	}
}
