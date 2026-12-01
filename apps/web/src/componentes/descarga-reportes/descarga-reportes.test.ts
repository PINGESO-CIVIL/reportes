import { http, HttpResponse } from "msw"
import { setupServer } from "msw/node"
import { afterAll, afterEach, beforeAll, expect, it } from "vitest"
import ejemplo from "../../reporte-basico.json"
import { descargarReporte } from "./descarga-reportes.api"

const baseUrl = "http://localhost:5111"
const ruta = `${baseUrl}/api/reportes`
const servidor = setupServer(
  http.post(ruta, async ({ request }) => {
    expect(await request.json()).toEqual({ ...ejemplo, formato: "pdf" })
    return new HttpResponse("%PDF", { headers: { "Content-Type": "application/pdf" } })
  }),
)

beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }))
afterEach(() => servidor.resetHandlers())
afterAll(() => servidor.close())

it("recibe el archivo como Blob", async () => {
  const archivo = await descargarReporte(baseUrl, { ...ejemplo, formato: "pdf" })
  expect(archivo.type).toBe("application/pdf")
  expect(await archivo.text()).toBe("%PDF")
})

it("informa el rechazo de la API", async () => {
  servidor.use(
    http.post(ruta, () => HttpResponse.json({ detail: "inválido" }, { status: 422 })),
  )
  await expect(
    descargarReporte(baseUrl, { ...ejemplo, formato: "xlsx" }),
  ).rejects.toThrow("422")
})
