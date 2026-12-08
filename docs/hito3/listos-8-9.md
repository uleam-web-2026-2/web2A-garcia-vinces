# Criterios 8 y 9 completados

Fecha: 2026-12-07
Rama: `cambio-del-cliente`

## Evidencia técnica

- El efectivo queda pendiente de confirmación y vence a las dos horas.
- La cuenta de negocio puede confirmar efectivo sin comprobante; DeUna requiere una referencia de comprobante.
- Los vencimientos se calculan con reloj inyectable en pruebas, sin esperas reales.
- Una confirmación tardía o duplicada responde con conflicto y no aprueba el pago.
- Cancelar el evento anula sus pagos pendientes dentro de la misma transacción; resultados tardíos no revierten la cancelación.
- Se añadieron pruebas de servicio y de autorización HTTP sin modificar pruebas existentes.

## Validaciones

- `go test ./... -count=1` en `servidor-pareja/` pasó.
- `go test ./... -count=1` en `pagos/` pasó.
- `node --check public/app.js` y `node build.mjs` en `cliente/` pasaron.
- `govulncheck` no se pudo ejecutar localmente porque el entorno denegó la escritura en la caché de módulos de Go; el workflow de CI lo ejecuta para ambos módulos.

Los criterios restantes se completan en esta misma rama antes de abrir el pull request. No fusionar este cambio desde el marcador.
