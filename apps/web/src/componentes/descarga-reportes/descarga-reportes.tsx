import type { SolicitudReporte } from "./descarga-reportes.api"
import { useDescargaReportes } from "./use-descarga-reportes"

interface Props {
  baseUrl: string
  contexto: { permisos: readonly string[] }
  ejemplo: Omit<SolicitudReporte, "formato">
}

export function DescargaReportes({ baseUrl, contexto, ejemplo }: Props) {
  const { ocupado, error, descargar } = useDescargaReportes(baseUrl, ejemplo)
  const habilitado = contexto.permisos.includes("reportes:generar") && !ocupado

  return (
    <section aria-label="Descarga de reportes" className="mt-6">
      <h2 className="text-lg font-semibold">{ejemplo.plantilla.titulo}</h2>
      <div className="mt-2 flex gap-2">
        <button
          type="button"
          className="rounded border px-3 py-2 disabled:opacity-50"
          disabled={!habilitado}
          onClick={() => void descargar("pdf")}
        >
          Descargar PDF
        </button>
        <button
          type="button"
          className="rounded border px-3 py-2 disabled:opacity-50"
          disabled={!habilitado}
          onClick={() => void descargar("xlsx")}
        >
          Descargar XLSX
        </button>
      </div>
      {ocupado && <p role="status">Generando reporte…</p>}
      {error && <p role="alert">{error}</p>}
    </section>
  )
}
