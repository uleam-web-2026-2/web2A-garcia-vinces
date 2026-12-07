# Evidencias y ensayo · Hito 3 de Latent

## Evidencia técnica

| Comprobación | Resultado y referencia |
| --- | --- |
| Integración | [PR #2 fusionado en main](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/pull/2) y [GitHub Actions](https://github.com/uleam-web-2026-2/web2A-garcia-vinces/actions/runs/47372675910). |
| Pagos | En la repetición local con Docker, la API devolvió `ok: true` con pagos detenido. La solicitud con `LATENT10` quedó pendiente y, tras reanudar el contenedor, pasó a aprobada por USD 13,50. Pagos volvió a responder en `/salud`. La prueba Go comprueba la idempotencia. |
| WebSocket, GraphQL y MCP | Las pruebas Go locales pasaron. En Docker, dos anfitriones se conectaron por WebSocket. El propietario ejecutó `cambiar_estado_evento` por MCP sobre un evento de demo, recibió `estado_cambiado` con estado `activo` y la segunda cuenta no recibió el aviso durante 1,5 segundos. En Render se repitió con dos cuentas ficticias y el evento 7. `cambiar_estado_evento` devolvió HTTP 200, el propietario recibió `estado_cambiado` con estado `activo` y la segunda cuenta permaneció conectada sin recibirlo durante 3 segundos. |
| IA | En Render, Gemini (`gemini-3.1-flash-lite`) generó una descripción para «Reencuentro familiar de prueba» y Groq (`openai/gpt-oss-20b`) devolvió «Primer contacto con el mar» para un álbum de playa. En local se verificó el mensaje controlado cuando falta un proveedor. |
| HTTPS | Cliente, contrato y aviso de privacidad respondieron HTTP 200 en Render. API y pagos devolvieron HTTP 200 con `{"ok":true}`. El preflight de GraphQL reconoció el origen del cliente. `/eventos`, `/mcp` y `/ws` devolvieron HTTP 401 sin sesión. |

Las capturas reales van en [capturas/](capturas/README.md), las métricas de publicación en [red_social/](red_social/README.md) y las sesiones P1–P5 en [pruebas/](pruebas/guion.md). Capturen los resultados sin mostrar credenciales ni datos de participantes.

## Guion de la demostración

Antes de empezar, dejen el cliente abierto con dos cuentas de revisión, un evento distinto para cada prueba de pago, Compose listo para apagar solo pagos, y el inspector MCP abierto. Tengan a mano las estadísticas del embudo y el PR del cambio anunciado cuando estén disponibles.

| Minuto | Qué mostrar |
| --- | --- |
| 0:00–0:30 | Mostrar la rama, el estado de Git y el commit de entrega. |
| 0:30–2:00 | Abrir Latent desde el enlace publicado, ver el cupón y recorrer anfitrión e invitado. Mostrar red social, analítica y consulta SQL del mismo período. |
| 2:00–3:30 | Pagar con LATENT10. En un segundo evento, apagar pagos, solicitar el cobro y mostrar pendiente. Reanudar pagos y mostrar que se procesa. |
| 3:30–4:15 | Cambiar el estado de un evento y mostrar el aviso en la cuenta del dueño sin recargar. |
| 4:15–5:00 | Abrir los reportes y mostrar una consulta GraphQL con su resultado. |
| 5:00–6:30 | Pedir una descripción con el proveedor configurado, mostrar el mensaje de falla y ejecutar una acción autorizada por MCP. |
| 6:30–8:00 | Mostrar el PR del cambio anunciado y ejecutar sus criterios de aceptación. |
| 8:00–9:00 | Ubicar en el código el cambio sorpresa que indique el docente. |
| 9:00–11:30 | Defensa individual. Cada integrante localiza el código que justifica su decisión. |
| 11:30–12:00 | Cierre. |

Ensayen el recorrido completo con cronómetro. La rúbrica pide practicar desde cero en menos de once minutos.
