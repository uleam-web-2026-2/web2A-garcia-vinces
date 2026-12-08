# Hoja del Hito 3 · Latent

## 1. Direcciones y acceso

Producción en Render: [cliente](https://latent-hito3-cliente.onrender.com/), [API y salud](https://latent-hito3-api.onrender.com/salud), [pagos y salud](https://latent-hito3-pagos.onrender.com/salud), [MCP](https://latent-hito3-api.onrender.com/mcp) y [contrato](https://latent-hito3-cliente.onrender.com/api.html). El cliente, el contrato y el aviso de privacidad respondieron HTTP 200. API y pagos devolvieron HTTP 200 con `{"ok":true}`. En local la API usa el puerto 8081, pagos el 8091 y el cliente el 5173. Cliente: registro en `/#registro` y privacidad en `/privacidad.html`. El contrato se publica en `/api.html` del sitio. MCP se monta en la API en `/mcp`; su comprobación de salud usa `/salud` de esa dirección.

Para verificación local con modo demo: Luis y Eva son anfitriones distintos. Un invitado obtiene sesión con `POST /eventos/unirse` usando el código de un evento. En producción, configura cuentas de revisión ficticias, separadas de cuentas reales. El cambio de estado se hace con `PATCH /eventos/{id}` y `{"estado":"activo"}` sobre un evento creado de su anfitrión. El invitado no puede ejecutar ese PATCH.

## 2. El cliente

Web estática. La construcción y el arranque local se explican en [cliente/LEEME.md](../cliente/LEEME.md).

| Vista | Rutas que usa | Carga | Vacío | Error |
| --- | --- | --- | --- | --- |
| Cuenta de anfitrión | POST /registro, POST /login, GET /eventos | Iniciando sesión… | Todavía no tienes eventos. | Revisa tus datos o vuelve a iniciar sesión. |
| Eventos propios | GET y POST /eventos; PUT, PATCH y DELETE /eventos/{id}; /ws | Cargando tus eventos… | Todavía no tienes eventos. | No pudimos completar la operación. |
| Pago de un evento | GET y POST /eventos/{id}/pago | Consultando pago… | No encontramos lo que solicitaste. | No pudimos completar la operación. |
| Invitación y álbum | POST /eventos/unirse, POST /fotos, GET /eventos/{id}/resumen y /fotos | Cargando el álbum… | Todavía no hay fotos disponibles. | No pudimos completar la operación. |
| Reportes | POST /graphql | Cargando reporte… | Un anfitrión sin eventos obtiene conteos de cero. | No pudimos consultar ese reporte. |
| Sugerencia | POST /ia/descripcion | Preparando una sugerencia… | Usa un tema de 1 a 100 caracteres. | No pudimos completar la operación. |

## 3. Matriz rol × ruta

- Público: `/salud`, `/healthz`, `POST /login`, `POST /registro`, `POST /embudo/llegada`, `POST /eventos/unirse`.
- Anfitrión: `GET/POST /eventos`, `GET/PUT/PATCH/DELETE /eventos/{id}`, `PATCH /eventos/{id}/estado`, `GET/POST /eventos/{id}/pago`, `POST /graphql`, `POST /ia/descripcion`.
- Invitado: `POST /fotos` para su propia sesión de invitado.
- Ambos roles: `GET /eventos/{id}/resumen` y `GET /eventos/{id}/fotos`, con acceso limitado al evento correspondiente. `/ws` requiere token. `/mcp` requiere token y las tres herramientas requieren anfitrión.

## 4. Los mensajes de pagos

| Mensaje | Campos | Publica | Consume |
| --- | --- | --- | --- |
| `cola.cobros_solicitados` | `id`, `intento`, `cupon`, `monto_centavos` | API | Pagos |
| `cola.cobros_resueltos` | `id`, `estado`, `total_centavos` | Pagos | API |

La clave de idempotencia es `id` del mensaje, almacenada como `solicitud_id` en `pagos.cobros`. Prueba `TestCobroDuplicadoSeRegistraUnaVez`. El cupón LATENT10 reduce USD 15,00 a USD 13,50 en la simulación.

## 5. Los avisos del WebSocket

`/ws?token=…` sobre el origen HTTPS autorizado. `estado_cambiado` y `pago_resuelto` llegan al dueño del evento, con `tipo`, `id` y `estado`. Los cambios por MCP usan el mismo servicio de eventos.

## 6. Los reportes de GraphQL

Anfitrión autenticado. `query { eventosPorEstado { estado cantidad } }` y `query Participacion($id: Int!) { participacionEvento(id: $id) { invitados fotos } }`. La segunda necesita el ID de un evento propio. Límites de 8 niveles y 40 selecciones; el esquema de los reportes es plano y no permite una consulta válida de profundidad 9.

## 7. La IA

`POST /ia/descripcion`, cuerpo `{"tema":"Encuentro familiar"}`. `IA_PROVEEDOR` elige `gemini` o `groq`; límite de 10 solicitudes por usuario por hora. La clave y el modelo se configuran en el servidor.

MCP: `listar_mis_eventos` con `{}`, `ver_resumen_evento` con `{"id":1}` y `cambiar_estado_evento` con `{"id":1,"estado":"activo"}`. La última modifica datos. El invitado no puede usarla.

## 8. El embudo

Fuente interna: `public.embudo`. [Publicación de TikTok](https://vt.tiktok.com/ZSs3ku7v2/) del 6 de diciembre de 2026 y [captura con el corte inicial de Neon](hito3/red_social/README.md). Pendiente contrastar el alcance y los clics de TikTok con Cloudflare y PostgreSQL para el mismo intervalo.

## 9. El cambio anunciado

El [PR #19](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/19) contiene el cambio original y figura fusionado. La corrección está en el [PR #20](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/20). La tabla compara la predicción del commit 85a5426 con los archivos modificados desde la base de las 08:00 (2abde6d) hasta el marcador de los criterios 8 y 9 (1ddfc86).

| Archivo | Predicho | Tocado de verdad |
| --- | --- | --- |
| `.env.compose.example` | Sí | No |
| `cliente/public/app.js` | Sí | Sí |
| `cliente/public/estilos.css` | Sí | Sí |
| `cliente/public/index.html` | No | Sí |
| `cliente/public/privacidad.html` | No | Sí |
| `docs/api.html` | Sí | Sí |
| `docs/hito3/despliegue.md` | Sí | Sí |
| `docs/hito3/esquema.sql` | Sí | Sí |
| `docs/hito3/listos-8-9.md` | Sí | Sí |
| `docs/hito3/prediccion.md` | No | Sí |
| `docs/openapi.yaml` | Sí | Sí |
| `render.yaml` | Sí | Sí |
| `servidor-pareja/.env.example` | Sí | Sí |
| `servidor-pareja/internal/cobros/servicio_criterios_test.go` | Sí | Sí |
| `servidor-pareja/internal/cobros/servicio.go` | Sí | Sí |
| `servidor-pareja/internal/latent/aviso.go` | No | Sí |
| `servidor-pareja/internal/latent/eventos_servicio.go` | Sí | Sí |
| `servidor-pareja/internal/sesion/usuarios_test.go` | No | Sí |
| `servidor-pareja/internal/sesion/usuarios.go` | Sí | Sí |
| `servidor-pareja/internal/transporte/eventos_http.go` | Sí | No |
| `servidor-pareja/internal/transporte/hito3_test.go` | No | Sí |
| `servidor-pareja/internal/transporte/planes_criterios_test.go` | Sí | Sí |
| `servidor-pareja/internal/transporte/planes.go` | Sí | Sí |
| `servidor-pareja/internal/transporte/reportes_pago_test.go` | No | Sí |
| `servidor-pareja/internal/transporte/reportes.go` | No | Sí |
| `servidor-pareja/main.go` | Sí | Sí |

## 10. Recuadro de cumplimiento

Consulta el [índice de evidencias y guion de la demo](hito3/demo.md). La integración inicial quedó en el [PR #2](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/2). La actualización del cliente y la corrección de la vista de invitado quedaron en los [PR #3](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/3) y [PR #4](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/4). El [PR #5](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/5) registra las pruebas de IA y recuperación de pagos.

- [x] HTTPS y documentación pública
- [x] Contrato público validado contra el archivo del repositorio
- [x] Capturas en Render de las pantallas iniciales de anfitrión e invitado; ver [capturas](hito3/capturas/README.md)
- [ ] Cinco pruebas reales y correcciones con evidencias
- [ ] Embudo contrastado con fuentes externas
- [x] Pago con cupón, caída, recuperación e idempotencia comprobados en local
- [x] Gemini y Groq respondieron desde el cliente en Render
- [x] En Render, `/eventos`, `/ws` y `/mcp` rechazan solicitudes sin sesión
- [x] Evidencia en Render del contador actualizado por WebSocket sin refrescar; ver captura 08
- [x] Evidencia del reporte GraphQL; ver captura 09
- [x] En Render, el aviso WebSocket llegó al propietario mientras la segunda cuenta permaneció conectada sin recibirlo durante 3 segundos
- [x] Acción MCP autorizada en Render y rechazo al invitado; ver capturas 16–17
- [x] En Render, `cambiar_estado_evento` por MCP generó el aviso `estado_cambiado` para el propietario del evento de revisión
- [x] Integración continua verde en el [PR de integración](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/actions/runs/47372675910)
- [ ] Predicción y PR del cambio anunciado
