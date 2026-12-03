package service

import (
	"testing"
	"time"
)

// TestTextoGeneradoZonaHoraria verifica que la marca de generación respete la
// zona horaria de la hora recibida. Los desfases de diciembre son: UTC +00:00,
// Santiago -03:00 y Auckland +13:00.
func TestTextoGeneradoZonaHoraria(t *testing.T) {
	fijo := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

	casos := []struct {
		zona     string
		esperado string
	}{
		{"UTC", "2026-12-02 12:00:00 +00:00"},
		{"America/Santiago", "2026-12-02 09:00:00 -03:00"},
		{"Pacific/Auckland", "2026-12-03 01:00:00 +13:00"},
	}

	desfases := make(map[string]string, len(casos))
	for _, caso := range casos {
		t.Run(caso.zona, func(t *testing.T) {
			loc, err := time.LoadLocation(caso.zona)
			if err != nil {
				t.Fatalf("no se pudo cargar la zona %q: %v", caso.zona, err)
			}
			obtenido := textoGenerado(fijo.In(loc))
			if obtenido != caso.esperado {
				t.Fatalf("se esperaba %q, se obtuvo %q", caso.esperado, obtenido)
			}
			desfases[caso.zona] = obtenido[len(obtenido)-6:]
		})
	}

	// Los desfases deben diferir entre zonas: la zona horaria sí importa.
	if desfases["UTC"] == desfases["America/Santiago"] ||
		desfases["America/Santiago"] == desfases["Pacific/Auckland"] {
		t.Fatalf("se esperaban desfases distintos entre zonas: %v", desfases)
	}
}
