// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest"
import ejemplo from "../../reporte-basico.json"
import { DescargaReportes } from "./descarga-reportes"

const { descargarReporte } = vi.hoisted(() => ({ descargarReporte: vi.fn() }))

vi.mock("./descarga-reportes.api", () => ({
  descargarReporte,
}))

describe("DescargaReportes", () => {
  afterEach(cleanup)

  beforeAll(() => {
    URL.createObjectURL = vi.fn(() => "blob:mock")
    URL.revokeObjectURL = vi.fn()
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {})
  })

  beforeEach(() => {
    descargarReporte.mockReset()
    descargarReporte.mockResolvedValue(new Blob(["%PDF"], { type: "application/pdf" }))
  })

  it("muestra el título y deshabilita los botones sin permiso", () => {
    render(
      <DescargaReportes
        baseUrl="http://localhost:5111"
        contexto={{ permisos: [] }}
        ejemplo={ejemplo}
      />,
    )

    expect(screen.getByText("Resumen de documentos")).toBeTruthy()
    expect(
      (screen.getByRole("button", { name: "Descargar PDF" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true)
    expect(
      (screen.getByRole("button", { name: "Descargar XLSX" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true)
  })

  it("descarga el reporte al hacer clic con permiso", async () => {
    render(
      <DescargaReportes
        baseUrl="http://localhost:5111"
        contexto={{ permisos: ["reportes:generar"] }}
        ejemplo={ejemplo}
      />,
    )

    fireEvent.click(screen.getByRole("button", { name: "Descargar PDF" }))

    await waitFor(() =>
      expect(descargarReporte).toHaveBeenCalledWith("http://localhost:5111", {
        ...ejemplo,
        formato: "pdf",
      }),
    )
  })

  it("muestra el error cuando la descarga falla", async () => {
    descargarReporte.mockRejectedValue(
      new Error("No se pudo generar el reporte (HTTP 500)"),
    )

    render(
      <DescargaReportes
        baseUrl="http://localhost:5111"
        contexto={{ permisos: ["reportes:generar"] }}
        ejemplo={ejemplo}
      />,
    )

    fireEvent.click(screen.getByRole("button", { name: "Descargar PDF" }))

    expect(await screen.findByRole("alert")).toBeTruthy()
    expect(screen.getByText("No se pudo generar el reporte (HTTP 500)")).toBeTruthy()
  })
})
