# Modos de Falla — MS Reportes

> Documento vivo que describe las fallas posibles del servicio, qué las impide
> (mitigación) y cómo se verifican. Actualizado al Hito 2 con la lógica real de
> integración con G2/G3, autenticación/autorización y persistencia en PostgreSQL.

## Falla de arranque y configuración

| Modo de falla                          | Causa / Escenario                                                                                                                | Qué la impide (Mitigación)                                                                                                                                                        | Cómo se verifica                                                              |
| :------------------------------------- | :------------------------------------------------------------------------------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | :---------------------------------------------------------------------------- |
| **Configuración obligatoria faltante** | Falta `API_PORT`, `API_ENV`, `DATABASE_URL`, `FRONTEND_URL`, `TZ`, `AUTH_JWKS_URL`, `GESTOR_INFORMACION_URL` o `PLANTILLAS_URL`. | `CargarConfiguracion` valida todas las variables al arranque y termina el proceso con error explícito si falta alguna.                                                            | `TestCargarConfiguracion` en `internal/api`; arranque sin variable requerida. |
| **`API_ENV` inválido**                 | Valor distinto de `dev`, `test` o `prod`.                                                                                        | Validación estricta del enumerado al arranque.                                                                                                                                    | `TestCargarConfiguracion` con `API_ENV=staging`.                              |
| **JWKS de G6 no disponible**           | `AUTH_JWKS_URL` inalcanzable al arrancar.                                                                                        | El autenticador tolera el primer fallo (`NoErrorReturnFirstHTTPReq`) y reintenta en segundo plano; la API arranca igual y la validación de token devuelve `401` hasta que vuelva. | Prueba con JWKS caído y luego levantado.                                      |

## Falla de autenticación y autorización

| Modo de falla                | Causa / Escenario                                                                | Qué la impide (Mitigación)                                                      | Cómo se verifica                                      |
| :--------------------------- | :------------------------------------------------------------------------------- | :------------------------------------------------------------------------------ | :---------------------------------------------------- |
| **Token faltante**           | Petición a `POST /api/reportes` sin `Authorization: Bearer` ni cookie de sesión. | Middleware de operación exige token y responde `401` en RFC 9457.               | `TestMatrizAcceso/sin_token`.                         |
| **Token inválido o vencido** | Firma no verificable contra el JWKS o `exp` vencido.                             | Validación JWT (EdDSA/RS256) contra `AUTH_JWKS_URL` con `keyfunc`/`golang-jwt`. | `TestMatrizAcceso/token_inválido` y `/token_vencido`. |
| **Permisos insuficientes**   | El token no incluye `reportes:generar`.                                          | Autorización por permiso en el endpoint; `403` en RFC 9457.                     | `TestMatrizAcceso/sin_permiso`.                       |

## Falla de entrada (validación)

| Modo de falla               | Causa / Escenario                                 | Qué la impide (Mitigación)                                       | Cómo se verifica                                                                         |
| :-------------------------- | :------------------------------------------------ | :--------------------------------------------------------------- | :--------------------------------------------------------------------------------------- |
| **Formato inválido**        | `formato` distinto de `pdf`/`xlsx`.               | Enumerado y validación en el contrato Huma (`422`).              | `TestDescargaReporte/csv`; `TestGenerar_FormatoInvalido`.                                |
| **Plantilla inválida**      | Plantilla inline sin `id`, `titulo` o `columnas`. | `validarPlantilla` en el motor (`ErrPlantillaInvalida` → `422`). | `TestGenerar_PlantillaInvalida`.                                                         |
| **Plantilla no definida**   | Ni `plantilla` inline ni `origen.plantilla_id`.   | Orquestador devuelve `ErrPlantillaNoDefinida` → `422`.           | `TestServicioReporte_Rechazos/sin_plantilla_ni_origen`; E2E `campo_obligatorio_ausente`. |
| **Datos no definidos**      | Ni `datos` inline ni `origen.lote_id`.            | Orquestador devuelve `ErrDatosNoDefinidos` → `422`.              | `TestServicioReporte_Rechazos/sin_datos_ni_origen`.                                      |
| **Cuerpo demasiado grande** | `POST /api/reportes` supera 1 MiB.                | `MaxBodyBytes` de Huma (`413`).                                  | Enviar cuerpo > 1 MiB.                                                                   |

## Falla de proveedores externos (G2/G3)

El servicio solo consulta G2 y G3 con operaciones de **solo lectura** (`GET
/api/v1/plantillas/{id}` y `GET /api/v1/registros`). No muta datos de otros
servicios ni mueve cupos, inventario o dinero, por lo que la regla de
`Idempotency-Key` no aplica a estas llamadas.

| Modo de falla                          | Causa / Escenario                                                   | Qué la impide (Mitigación)                                                                                                                                       | Cómo se verifica                                                                                 |
| :------------------------------------- | :------------------------------------------------------------------ | :--------------------------------------------------------------------------------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------- |
| **Proveedor caído o lento (G2/G3)**    | Gestor de Información o Plantillas no responde o excede el timeout. | Clientes HTTP con timeout explícito de `5s`; reenvío de `X-Request-Id`; error controlado `ErrProveedorNoDisponible` → `502` en RFC 9457, sin colgar la petición. | `TestServicioReporte_ProveedorDatosCaido`; E2E `proveedor_caído` con mock que devuelve `500`.    |
| **Respuesta inesperada del proveedor** | G2/G3 responde un código distinto de `200`.                         | Los adaptadores validan el código de estado y propagan error → `502`.                                                                                            | Mock de G2 con `500` en E2E.                                                                     |
| **Plantilla de G3 sin columnas**       | El `contenido` de G3 no trae `titulo`/`columnas`.                   | `validarPlantilla` rechaza la plantilla resuelta → `422`.                                                                                                        | `TestServicioReporte_DesdeProveedores` con contenido válido; caso vacío cubierto por validación. |

## Falla de persistencia

| Modo de falla                     | Causa / Escenario                                               | Qué la impide (Mitigación)                                                                                                                      | Cómo se verifica                                              |
| :-------------------------------- | :-------------------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------------------------- | :------------------------------------------------------------ |
| **PostgreSQL no disponible**      | La base propia no responde o cayó.                              | `migrate` espera `service_healthy`; `backend` espera `service_completed_successfully`; `/readyz` ejecuta `Ping` real y devuelve `503` si falla. | `TestBinarioSaludYDocs`; `/readyz` con PostgreSQL caído.      |
| **No se registra la auditoría**   | Fallo al insertar en `auditoria_reportes`.                      | La generación se considera fallida y responde `500` (`ErrAuditoria`); no se entrega un reporte sin su registro.                                 | `TestServicioReporte_AuditoriaFallida`.                       |
| **Rechazo con registro de éxito** | Un rechazo (permiso, proveedor, validación) registra auditoría. | La auditoría solo se inserta tras la generación exitosa; los rechazos salen antes.                                                              | E2E `rechazos_sin_registro_de_éxito` (el contador no cambia). |

## Falla de zona horaria y determinismo

| Modo de falla                               | Causa / Escenario                                       | Qué la impide (Mitigación)                                                                                     | Cómo se verifica                                                                                            |
| :------------------------------------------ | :------------------------------------------------------ | :------------------------------------------------------------------------------------------------------------- | :---------------------------------------------------------------------------------------------------------- |
| **Fecha de generación con zona incorrecta** | El proceso se levanta con un `TZ` distinto al esperado. | La marca `Generado:` se imprime con la zona horaria del proceso (`time.Local`, controlada por `TZ`).           | `TestTextoGeneradoZonaHoraria` y E2E `TestZonaHorariaGeneracion` (UTC, Pacific/Auckland, America/Santiago). |
| **Reporte no determinista**                 | UUIDs aleatorios o fechas absolutas rompen el golden.   | El contenido lógico (título, encabezados y filas) se compara contra un golden commiteado, excluyendo la fecha. | E2E `descarga_XLSX_encadenada_con_golden`.                                                                  |

## Motor de generación PDF y XLSX

- **Formato inválido.** El motor rechaza formatos distintos de `pdf` y `xlsx`.
- **Plantilla inválida.** El motor valida la plantilla antes de generar el archivo.
- **Campo faltante en una fila.** `valorACelda` escribe una celda vacía sin provocar error.
- **Contexto cancelado.** El motor devuelve un error si el contexto ya está cancelado.
- **Marca de generación.** Si `Plantilla.GeneradoEn` es distinto de cero, se imprime en el PDF y en el XLSX.

## Evidencia de fallo intencional (run en rojo)

Para demostrar que las pruebas E2E detectan fallas, se quitó temporalmente la
autorización por permiso (el middleware de `POST /api/reportes`), se ejecutó el
`TestMatrizAcceso` y se observó el caso `sin_permiso` pasar a `200` (rojo).
La protección se restauró de inmediato. La evidencia completa está en
`docs/evidencia-run-rojo.md`.
