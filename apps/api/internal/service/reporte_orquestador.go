package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Errores controlados del orquestador. El handler de la API los distingue con
// errors.Is para responder el código HTTP y el formato RFC 9457 adecuados.
var (
	// ErrPlantillaNoDefinida se devuelve cuando la solicitud no trae plantilla
	// inline ni un identificador para consultarla a G3.
	ErrPlantillaNoDefinida = errors.New("la solicitud no define plantilla ni origen de plantilla")

	// ErrDatosNoDefinidos se devuelve cuando la solicitud no trae filas inline
	// ni un identificador para consultarlas a G2.
	ErrDatosNoDefinidos = errors.New("la solicitud no define datos ni origen de datos")

	// ErrProveedorNoDisponible se devuelve cuando G2 o G3 no responden dentro
	// del timeout o devuelven un error.
	ErrProveedorNoDisponible = errors.New("proveedor externo no disponible")

	// ErrAuditoria se devuelve cuando no se puede persistir el registro de
	// generación en PostgreSQL.
	ErrAuditoria = errors.New("no se pudo registrar la auditoría")
)

// SolicitudReporte reúne todo lo necesario para generar un reporte. La
// plantilla y los datos pueden venir inline o resolverse desde G3 y G2 a
// través de los identificadores OrigenPlantillaID y OrigenLoteID.
type SolicitudReporte struct {
	Formato           string
	Plantilla         *Plantilla
	Datos             []map[string]any
	OrigenPlantillaID uuid.UUID
	OrigenLoteID      uuid.UUID
	UsuarioID         uuid.UUID
	Credenciales      Credenciales
}

// ResultadoReporte describe el archivo generado y sus metadatos.
type ResultadoReporte struct {
	Archivo          []byte
	Formato          string
	TamanoBytes      int64
	PlantillaID      uuid.UUID
	PlantillaVersion int
}

// ServicioReporte orquesta la generación de un reporte: resuelve la plantilla
// y los datos (inline o desde G2/G3), invoca al motor y persiste la auditoría.
type ServicioReporte struct {
	motor      GeneradorReportes
	plantillas ProveedorPlantillas
	datos      ProveedorDatos
	auditoria  RegistradorAuditoria
	ahora      func() time.Time
}

// OpcionServicioReporte permite configurar el orquestador (por ejemplo, un
// reloj fijo en pruebas).
type OpcionServicioReporte func(*ServicioReporte)

// ConReloj reemplaza la fuente de tiempo del orquestador.
func ConReloj(ahora func() time.Time) OpcionServicioReporte {
	return func(s *ServicioReporte) { s.ahora = ahora }
}

// NuevoServicioReporte construye el orquestador con sus dependencias.
func NuevoServicioReporte(
	motor GeneradorReportes,
	plantillas ProveedorPlantillas,
	datos ProveedorDatos,
	auditoria RegistradorAuditoria,
	opciones ...OpcionServicioReporte,
) *ServicioReporte {
	s := &ServicioReporte{
		motor:      motor,
		plantillas: plantillas,
		datos:      datos,
		auditoria:  auditoria,
		ahora:      time.Now,
	}
	for _, opcion := range opciones {
		opcion(s)
	}
	return s
}

// Generar ejecuta el flujo completo: plantilla y datos → motor → auditoría.
func (s *ServicioReporte) Generar(ctx context.Context, solicitud SolicitudReporte) (ResultadoReporte, error) {
	if err := ctx.Err(); err != nil {
		return ResultadoReporte{}, err
	}

	plantilla, version, err := s.resolverPlantilla(ctx, solicitud)
	if err != nil {
		return ResultadoReporte{}, err
	}

	filas, err := s.resolverDatos(ctx, solicitud)
	if err != nil {
		return ResultadoReporte{}, err
	}

	plantilla.GeneradoEn = s.ahora()

	archivo, err := s.motor.Generar(ctx, plantilla, filas, solicitud.Formato)
	if err != nil {
		return ResultadoReporte{}, err
	}

	plantillaID, err := uuid.Parse(plantilla.ID)
	if err != nil {
		return ResultadoReporte{}, fmt.Errorf("%w: el identificador de plantilla no es un UUID", ErrPlantillaInvalida)
	}

	registro := RegistroAuditoria{
		ID:               uuid.New(),
		UsuarioID:        solicitud.UsuarioID,
		PlantillaID:      plantillaID,
		PlantillaVersion: version,
		Formato:          solicitud.Formato,
		TamanoBytes:      int64(len(archivo)),
		CreadoEn:         s.ahora(),
	}
	if s.auditoria != nil {
		if err := s.auditoria.RegistrarGeneracion(ctx, registro); err != nil {
			return ResultadoReporte{}, fmt.Errorf("%w: %v", ErrAuditoria, err)
		}
	}

	return ResultadoReporte{
		Archivo:          archivo,
		Formato:          solicitud.Formato,
		TamanoBytes:      int64(len(archivo)),
		PlantillaID:      plantillaID,
		PlantillaVersion: version,
	}, nil
}

// resolverPlantilla obtiene la plantilla inline o desde G3.
func (s *ServicioReporte) resolverPlantilla(ctx context.Context, solicitud SolicitudReporte) (Plantilla, int, error) {
	if solicitud.Plantilla != nil {
		if err := validarPlantilla(*solicitud.Plantilla); err != nil {
			return Plantilla{}, 0, err
		}
		return *solicitud.Plantilla, 0, nil
	}

	if solicitud.OrigenPlantillaID != uuid.Nil {
		if s.plantillas == nil {
			return Plantilla{}, 0, fmt.Errorf("%w: proveedor de plantillas no configurado", ErrProveedorNoDisponible)
		}
		resuelta, err := s.plantillas.ObtenerPlantilla(ctx, solicitud.OrigenPlantillaID, solicitud.Credenciales)
		if err != nil {
			return Plantilla{}, 0, fmt.Errorf("%w: %v", ErrProveedorNoDisponible, err)
		}
		if err := validarPlantilla(resuelta.Plantilla); err != nil {
			return Plantilla{}, 0, err
		}
		return resuelta.Plantilla, resuelta.Version, nil
	}

	return Plantilla{}, 0, ErrPlantillaNoDefinida
}

// resolverDatos obtiene las filas inline o desde G2.
func (s *ServicioReporte) resolverDatos(ctx context.Context, solicitud SolicitudReporte) ([]map[string]any, error) {
	if solicitud.Datos != nil {
		return solicitud.Datos, nil
	}

	if solicitud.OrigenLoteID != uuid.Nil {
		if s.datos == nil {
			return nil, fmt.Errorf("%w: proveedor de datos no configurado", ErrProveedorNoDisponible)
		}
		filas, err := s.datos.ListarRegistros(ctx, solicitud.OrigenLoteID, solicitud.Credenciales)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrProveedorNoDisponible, err)
		}
		return filas, nil
	}

	return nil, ErrDatosNoDefinidos
}
