// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, it, vi } from "vitest"
import { EstadoServicio } from "./estado-servicio"

const { consultarSaludServicio } = vi.hoisted(() => ({ consultarSaludServicio: vi.fn() }))

vi.mock("./estado-servicio.api", () => ({
  consultarSaludServicio,
}))

describe("EstadoServicio", () => {
  afterEach(cleanup)

  it("muestra el estado cuando el servicio responde", async () => {
    consultarSaludServicio.mockResolvedValue({
      estado: "ok",
      servicio: "ms-reportes",
      version: "dev",
    })

    render(<EstadoServicio baseUrl="http://localhost:5111" />)

    expect(await screen.findByText(/Servicio/)).toBeTruthy()
    expect(screen.getByText(/ms-reportes/)).toBeTruthy()
  })

  it("muestra el error cuando la consulta falla", async () => {
    consultarSaludServicio.mockRejectedValue(new Error("Error al consultar salud: 503"))

    render(<EstadoServicio baseUrl="http://localhost:5111" />)

    expect(await screen.findByText(/Error al consultar salud: 503/)).toBeTruthy()
  })
})
