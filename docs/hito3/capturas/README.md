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
- `08-websocket-tiempo-real.png`: el contador del anfitrión cambia al guardar una foto como invitado, sin refrescar la pantalla.
- `09-reporte-graphql.png`: evidencia del reporte GraphQL.
- `10-ia-sugerencia-sin-markdown.png`: sugerencia de álbum renderizada sin marcas Markdown.
- `11-graphql-consulta-sin-token.png`, `12-graphql-consulta-sin-token.png` y `13-graphql-respuesta-sin-token.png`: consulta, carga y respuesta de GraphQL.
- `14-mcp-listar-herramientas-sin-token.png`: solicitud MCP de listado de herramientas respondida `200 OK`.
- `15-mcp-listar-mis-eventos-sin-token.png`: respuesta de `listar_mis_eventos`.
- `16-mcp-cambiar-estado-evento-sin-token.png`: cambio de estado autorizado por MCP.
- `17-mcp-invitado-rechazado-sin-token.png`: herramienta administrativa rechazada para un invitado.
- `11-graphql-consulta.png` a `17-mcp-invitado-rechazado.png`: capturas adicionales de las mismas pruebas GraphQL y MCP.

### Demostración de pagos

- `Demo/criterio-1-deuna-pendiente.png`: solicitud DeUna pendiente.
- `Demo/criterio-2-pago.png`: pago de prueba y método de pago.
- `Demo/criterio-3-pago-aprobado.png`: pago aprobado.
- `Demo/criterio-4-aviso-websocket.png`: aviso de pago aprobado en tiempo real.
- `Demo/criterio-6-deuna-vencido-reintento.png` y `Demo/criterio-6-reintento-aprobado.png`: vencimiento de DeUna y reintento con tarjeta.

Las dos primeras capturas documentan las pantallas iniciales; no muestran una sesión autenticada ni un flujo funcional completado. Las capturas 11–17 son copias con los valores JWT cubiertos; los originales no se incluyen. Las solicitudes MCP guardadas en Bruno usan las variables `tokenAnfitrion` y `tokenInvitado`, generadas al ejecutar las solicitudes de inicio de sesión y preparación; no contienen tokens pegados.

## Evidencias funcionales pendientes

- Producto abierto desde la red y cifras del embudo en las tres fuentes para el mismo período.
- Los estados de pago pendiente y aprobado están documentados en 05–06 y el cupón/recuperación constan como pruebas locales; si la rúbrica exige capturas de esos pasos, adjuntarlas junto a la evidencia de ejecución.
- Aviso del evento solo en la cuenta autorizada y ausencia del aviso en otra cuenta conectada.
- Resultado GraphQL autenticado de participación y revisión de acceso con otra cuenta.
- Mensaje cuando falla el proveedor de IA y aviso WebSocket causado por la acción MCP autorizada.
- Cambio anunciado, cuando el docente lo publique y el equipo lo implemente.
- Cinco sesiones reales de usabilidad, formularios SUS y registro de problemas/cambios; no completar esta sección con datos inventados.
- Métricas reales del embudo de Cloudflare, red social y PostgreSQL para el mismo período, con enlace/fecha de publicación.
