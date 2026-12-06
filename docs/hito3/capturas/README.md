# Capturas de respaldo de la demostración

Capturas reales de la demostración. Se omiten contraseñas, claves de proveedores y tokens.

## Capturas guardadas

- `01-producto-desplegado.png`: vista pública de invitado en Render.
- `02-anfitrion-inicio.png`: vista pública de anfitrión en Render, sin iniciar sesión.
- `03-api-salud.png`: `/salud` de la API, respuesta `{"ok":true}`.
- `04-pagos-salud.png`: `/salud` de pagos, respuesta `{"ok":true}`.
- `05-pago-pendiente.png`: resultado visible del pago simulado pendiente.
- `06-pago-aprobado.png`: resultado visible del pago simulado aprobado.
- `07-evento-dos-fotos.png`: anfitrión ve dos fotos tras actualizar manualmente los eventos; no acredita todavía la actualización en tiempo real por WebSocket.

Las dos primeras capturas documentan las pantallas iniciales; no muestran una sesión autenticada ni un flujo funcional completado.

## Evidencias funcionales pendientes

- Producto abierto desde la red y cifras del embudo en las tres fuentes para el mismo período.
- Pago con descuento y estado del evento; recuperación del pago después de detener y reanudar el servicio.
- Aviso del evento en la cuenta autorizada y ausencia del aviso en otra cuenta conectada.
- Pantalla de reportes y consulta GraphQL autenticada.
- Sugerencia generada, mensaje cuando falla el proveedor y acción autorizada por MCP con su aviso.
- Cambio anunciado, cuando el docente lo publique y el equipo lo implemente.
- Aviso WebSocket al anfitrión al cargar una foto y actualización del contador sin pulsar «Actualizar eventos».
