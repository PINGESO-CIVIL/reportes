import createClient from "openapi-fetch"
import type { components, paths } from "../../api/schema"

export type SolicitudReporte = components["schemas"]["SolicitudReporteBody"]

/** Ejemplo de reporte con plantilla siempre presente (para montar el componente). */
export type EjemploReporte = Omit<SolicitudReporte, "formato" | "plantilla"> & {
  plantilla: NonNullable<SolicitudReporte["plantilla"]>
}

export async function descargarReporte(baseUrl: string, solicitud: SolicitudReporte) {
  const cliente = createClient<paths>({ baseUrl, credentials: "include" })
  const { data, response } = await cliente.POST("/api/reportes", {
    body: solicitud,
    parseAs: "blob",
  })
  if (!response.ok || !data) {
    throw new Error(`No se pudo generar el reporte (HTTP ${response.status}).`)
  }
  return data
}
