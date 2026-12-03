package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/PINGESO-CIVIL/ms-reportes/apps/api/internal/service"
)

type plantillasFake struct {
	resuelta service.PlantillaResuelta
	err      error
}

func (f plantillasFake) ObtenerPlantilla(_ context.Context, _ uuid.UUID, _ service.Credenciales) (service.PlantillaResuelta, error) {
	return f.resuelta, f.err
}

type datosFake struct {
	filas []map[string]any
	err   error
}

func (f datosFake) ListarRegistros(_ context.Context, _ uuid.UUID, _ service.Credenciales) ([]map[string]any, error) {
	return f.filas, f.err
}

type auditoriaFake struct {
	registros []service.RegistroAuditoria
	err       error
}

func (f *auditoriaFake) RegistrarGeneracion(_ context.Context, registro service.RegistroAuditoria) error {
	if f.err != nil {
		return f.err
	}
	f.registros = append(f.registros, registro)
	return nil
}

func plantillaBasica() service.Plantilla {
	return service.Plantilla{
		ID:     "550e8400-e29b-41d4-a716-446655440000",
		Titulo: "Resumen de documentos",
		Columnas: []service.Columna{
			{Campo: "codigo", Encabezado: "Código"},
			{Campo: "estado", Encabezado: "Estado"},
		},
	}
}

func datosBasicos() []map[string]any {
	return []map[string]any{
		{"codigo": "DOC-001", "estado": "Aprobado"},
		{"codigo": "DOC-002", "estado": "Pendiente"},
	}
}

// TestServicioReporte_Inline genera con plantilla y datos inline y persiste
// la auditoría.
func TestServicioReporte_Inline(t *testing.T) {
	auditoria := &auditoriaFake{}
	servicio := service.NuevoServicioReporte(
		service.NuevoGeneradorReportes(), nil, nil, auditoria,
		service.ConReloj(func() time.Time { return time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC) }),
	)

	plantilla := plantillaBasica()
	resultado, err := servicio.Generar(context.Background(), service.SolicitudReporte{
		Formato:   service.FormatoPDF,
		Plantilla: &plantilla,
		Datos:     datosBasicos(),
		UsuarioID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
	})
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if len(resultado.Archivo) == 0 {
		t.Fatal("el archivo generado está vacío")
	}
	if len(auditoria.registros) != 1 {
		t.Fatalf("se esperaba 1 registro de auditoría, se obtuvieron %d", len(auditoria.registros))
	}
	if auditoria.registros[0].Formato != service.FormatoPDF {
		t.Errorf("formato de auditoría %q, se esperaba %q", auditoria.registros[0].Formato, service.FormatoPDF)
	}
}

// TestServicioReporte_DesdeProveedores resuelve plantilla y datos desde G3/G2.
func TestServicioReporte_DesdeProveedores(t *testing.T) {
	auditoria := &auditoriaFake{}
	plantillaID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	plantillas := plantillasFake{resuelta: service.PlantillaResuelta{
		Plantilla: plantillaBasica(),
		Version:   3,
	}}
	datos := datosFake{filas: datosBasicos()}

	servicio := service.NuevoServicioReporte(
		service.NuevoGeneradorReportes(), plantillas, datos, auditoria,
	)

	resultado, err := servicio.Generar(context.Background(), service.SolicitudReporte{
		Formato:           service.FormatoXLSX,
		OrigenPlantillaID: plantillaID,
		OrigenLoteID:      uuid.MustParse("660e8400-e29b-41d4-a716-446655440000"),
		UsuarioID:         uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
	})
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if len(resultado.Archivo) == 0 {
		t.Fatal("el archivo generado está vacío")
	}
	if len(auditoria.registros) != 1 {
		t.Fatalf("se esperaba 1 registro de auditoría, se obtuvieron %d", len(auditoria.registros))
	}
	if auditoria.registros[0].PlantillaVersion != 3 {
		t.Errorf("versión de plantilla %d, se esperaba 3", auditoria.registros[0].PlantillaVersion)
	}
}

// TestServicioReporte_Rechazos cubre los errores esperados sin registrar éxito.
func TestServicioReporte_Rechazos(t *testing.T) {
	auditoria := &auditoriaFake{}
	plantilla := plantillaBasica()

	casos := []struct {
		nombre    string
		solicitud service.SolicitudReporte
		esperado  error
	}{
		{
			nombre:    "sin plantilla ni origen",
			solicitud: service.SolicitudReporte{Formato: service.FormatoPDF, Datos: datosBasicos()},
			esperado:  service.ErrPlantillaNoDefinida,
		},
		{
			nombre:    "sin datos ni origen",
			solicitud: service.SolicitudReporte{Formato: service.FormatoPDF, Plantilla: &plantilla},
			esperado:  service.ErrDatosNoDefinidos,
		},
		{
			nombre: "proveedor caído",
			solicitud: service.SolicitudReporte{
				Formato:           service.FormatoPDF,
				OrigenPlantillaID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				OrigenLoteID:      uuid.MustParse("660e8400-e29b-41d4-a716-446655440000"),
			},
			esperado: service.ErrProveedorNoDisponible,
		},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			// El proveedor caído corresponde al proveedor de datos sin configurar.
			servicio := service.NuevoServicioReporte(service.NuevoGeneradorReportes(), nil, nil, auditoria)
			_, err := servicio.Generar(context.Background(), caso.solicitud)
			if !errors.Is(err, caso.esperado) {
				t.Fatalf("se esperaba %v, se obtuvo %v", caso.esperado, err)
			}
		})
	}
	if len(auditoria.registros) != 0 {
		t.Fatalf("no se debe registrar éxito en rechazos, se registraron %d", len(auditoria.registros))
	}
}

// TestServicioReporte_ProveedorDatosCaido cubre el error del proveedor de datos.
func TestServicioReporte_ProveedorDatosCaido(t *testing.T) {
	auditoria := &auditoriaFake{}
	datos := datosFake{err: errors.New("conexión rechazada")}
	servicio := service.NuevoServicioReporte(service.NuevoGeneradorReportes(), nil, datos, auditoria)

	_, err := servicio.Generar(context.Background(), service.SolicitudReporte{
		Formato:           service.FormatoPDF,
		OrigenPlantillaID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
		OrigenLoteID:      uuid.MustParse("660e8400-e29b-41d4-a716-446655440000"),
	})
	if !errors.Is(err, service.ErrProveedorNoDisponible) {
		t.Fatalf("se esperaba ErrProveedorNoDisponible, se obtuvo %v", err)
	}
}

// TestServicioReporte_AuditoriaFallida devuelve ErrAuditoria si no persiste.
func TestServicioReporte_AuditoriaFallida(t *testing.T) {
	auditoria := &auditoriaFake{err: errors.New("sin conexión")}
	plantilla := plantillaBasica()
	servicio := service.NuevoServicioReporte(service.NuevoGeneradorReportes(), nil, nil, auditoria)

	_, err := servicio.Generar(context.Background(), service.SolicitudReporte{
		Formato:   service.FormatoPDF,
		Plantilla: &plantilla,
		Datos:     datosBasicos(),
	})
	if !errors.Is(err, service.ErrAuditoria) {
		t.Fatalf("se esperaba ErrAuditoria, se obtuvo %v", err)
	}
}
