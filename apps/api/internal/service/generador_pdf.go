package service

import (
	"bytes"
	"context"
	"fmt"

	"github.com/go-pdf/fpdf"
)

// generarPDF construye un PDF con el título, las columnas y los datos del reporte.
func generarPDF(ctx context.Context, plantilla Plantilla, datos []map[string]any) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(plantilla.Columnas) == 0 {
		return nil, fmt.Errorf("la plantilla debe definir al menos una columna")
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	traducir := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetMargins(10, 10, 10)
	pdf.AddPage()

	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 10, traducir(plantilla.Titulo), "", 1, "C", false, 0, "")
	pdf.Ln(1)

	if !plantilla.GeneradoEn.IsZero() {
		pdf.SetFont("Helvetica", "", 9)
		pdf.CellFormat(0, 5, traducir("Generado: "+textoGenerado(plantilla.GeneradoEn)), "", 1, "C", false, 0, "")
		pdf.Ln(2)
	}

	anchoPagina, _ := pdf.GetPageSize()
	margenIzquierdo, _, margenDerecho, _ := pdf.GetMargins()
	anchoUtil := anchoPagina - margenIzquierdo - margenDerecho
	anchoColumna := anchoUtil / float64(len(plantilla.Columnas))

	pdf.SetFont("Helvetica", "B", 11)
	for _, columna := range plantilla.Columnas {
		pdf.CellFormat(
			anchoColumna, 8, traducir(columna.Encabezado),
			"1", 0, "C", false, 0, "",
		)
	}
	pdf.Ln(-1)

	pdf.SetFont("Helvetica", "", 10)
	for _, fila := range datos {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		for _, columna := range plantilla.Columnas {
			texto := valorACelda(fila[columna.Campo])
			pdf.CellFormat(
				anchoColumna, 8, traducir(texto),
				"1", 0, "L", false, 0, "",
			)
		}
		pdf.Ln(-1)
	}

	var buffer bytes.Buffer
	if err := pdf.Output(&buffer); err != nil {
		return nil, fmt.Errorf("no se pudo generar el PDF: %w", err)
	}
	return buffer.Bytes(), nil
}
