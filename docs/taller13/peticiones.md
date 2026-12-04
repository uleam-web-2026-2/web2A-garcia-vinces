# Peticiones de Latent · Taller 13

Registra el código observado en cada ronda. La columna «Esperado» recoge el contrato del Hito 2. En cada ronda se preparó previamente un evento activo para registrar al invitado; la petición 5 se ejecutó sobre un evento nuevo en estado `creado` y la 6 sobre uno en estado `finalizado`.

| N.º | Petición | Esperado | Antes (taller 12) | Con el WebSocket | Con el reto |
| --- | --- | ---: | --- | --- | --- |
| 1 | GET fotos sin token | 401 | 401 | 401 | 401 |
| 2 | POST login de anfitrión | 200 | 200 | 200 | 200 |
| 3 | GET fotos con token de invitado | 200 | 200 | 200 | 200 |
| 4 | PATCH evento como invitado | 403 | 403 | 403 | 403 |
| 5 | PATCH evento propio de creado a activo | 200 | 200 | 200 | 200 |
| 6 | PATCH evento finalizado a activo | 422 | 422 | 422 | 422 |
