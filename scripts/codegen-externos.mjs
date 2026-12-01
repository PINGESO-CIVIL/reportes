import { execFileSync } from "node:child_process"
import { mkdirSync } from "node:fs"
import { resolve } from "node:path"

const raiz = resolve(import.meta.dirname, "..")
const api = resolve(raiz, "apps/api")
const generador = "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.2"

for (const [contrato, paquete] of [
  ["gestor-de-info", "gestorinfo"],
  ["plantillas", "plantillas"],
]) {
  const directorio = resolve(api, "internal/clientes", paquete)
  mkdirSync(directorio, { recursive: true })
  const especificacion = resolve(raiz, "contracts/externos", `${contrato}.yaml`)
  execFileSync(
    "go",
    [
      "run",
      generador,
      "-generate",
      "types,client",
      "-package",
      paquete,
      "-o",
      resolve(directorio, "cliente.gen.go"),
      especificacion,
    ],
    { cwd: api, stdio: "inherit" },
  )
  execFileSync(
    "pnpm",
    [
      "--filter",
      "@pingeso-civil/ms-reportes-ui",
      "exec",
      "openapi-typescript",
      especificacion,
      "-o",
      `src/api/${contrato}.d.ts`,
    ],
    { cwd: raiz, stdio: "inherit", shell: process.platform === "win32" },
  )
}
