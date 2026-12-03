import { useState } from "react"
import {
  descargarReporte,
  type EjemploReporte,
  type SolicitudReporte,
} from "./descarga-reportes.api"

export function useDescargaReportes(baseUrl: string, ejemplo: EjemploReporte) {
  const [ocupado, setOcupado] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function descargar(formato: SolicitudReporte["formato"]) {
    setOcupado(true)
    setError(null)
    try {
      const archivo = await descargarReporte(baseUrl, { ...ejemplo, formato })
      const url = URL.createObjectURL(archivo)
      const enlace = document.createElement("a")
      enlace.href = url
      enlace.download = `reporte.${formato}`
      enlace.click()
      window.setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch (causa) {
      setError(
        causa instanceof Error ? causa.message : "No se pudo descargar el reporte.",
      )
    } finally {
      setOcupado(false)
    }
  }

  return { ocupado, error, descargar }
}
