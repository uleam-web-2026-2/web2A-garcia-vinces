# Publicar la API y el cliente de Latent

La API de Go y pagos se publican como Web Services de Render. El cliente se publica como Static Site. El archivo `render.yaml` describe los tres servicios. La API usa Neon PostgreSQL y conserva `PUERTO` y `/healthz` para el entorno local. En Render toma `PORT` y el chequeo de salud usa `/salud`. MCP funciona en la dirección de la API, con transporte Streamable HTTP en `/mcp`.

## 1. Preparar Neon

1. Crea un proyecto PostgreSQL en Neon, con una región cercana a Virginia si está disponible. Usa la conexión directa del dueño para las migraciones.
2. Desde `servidor-pareja/`, configura `MIGRATION_DATABASE_URL` con la conexión directa y ejecuta `go run . -migrate`. No uses `-reset` en una base que debas conservar.
3. Con la cuenta dueña, crea por SQL `latent_api` y `latent_pagos` con `LOGIN NOSUPERUSER NOCREATEROLE NOCREATEDB` y contraseñas distintas. El script `roles-local.sql` toma ambas como variables de psql. Ejecuta `db/taller12/grants.sql` con `-v api_user=latent_api` y luego `../docs/hito3/esquema.sql` sobre la base migrada. El esquema de pagos hace cambios aditivos y se puede volver a ejecutar; no uses `-reset` ni borres pagos existentes.
4. Pon las conexiones TLS de ambos roles en `DATABASE_URL` del servicio que corresponda. Conserva la conexión del dueño en tu entorno de migración. La base usa esquemas separados para pagos y cola.

## 2. Configurar Render

Conecta a Render la rama del Hito 3. Usa el Blueprint de `render.yaml` o reproduce sus ajustes manualmente si todavía necesitas conocer los dominios que Render asignará.

| Servicio | Variable | Valor |
| --- | --- | --- |
| API | `DATABASE_URL` | Conexión TLS de Neon con el rol restringido |
| API | `ORIGEN_CLIENTE` | Origen HTTPS del sitio estático, sin barra final |
| API | `CLAVE_FIRMA` | Valor secreto generado por Render |
| API | `ANFITRION_USUARIO`, `ANFITRION_CLAVE` | Cuenta de anfitrión para la primera verificación. Usa una clave propia de al menos 12 caracteres |
| API | `NEGOCIO_USUARIO`, `NEGOCIO_CLAVE` | Cuenta separada para confirmar cobros manuales; clave propia de al menos 12 caracteres |
| Cliente | `API_PUBLICA` | Origen HTTPS público de la API, accesible desde el navegador |
| Cliente | `SITIO_PUBLICO` | Origen HTTPS público del cliente, para el enlace de la imagen al compartir |
| API | `IA_PROVEEDOR` | `gemini` o `groq` |
| API | `GEMINI_API_KEY`, `GEMINI_MODELO`, `GROQ_API_KEY`, `GROQ_MODELO` | Credenciales y modelos de los dos proveedores |
| Pagos | `DATABASE_URL` | Conexión TLS de Neon del rol `latent_pagos` |
| Cliente | `CLOUDFLARE_ANALYTICS_TOKEN` | Token público del sitio en Cloudflare Web Analytics |

Si Render asigna un sufijo a cualquiera de los dominios, usa el dominio real en el otro servicio y vuelve a desplegar. Deja `MODO_DEMO` desactivado en la publicación.

## 3. Verificar las URLs reales

1. Abre `/salud` en la dirección HTTPS de la API y comprueba el estado 200.
2. Abre el sitio HTTPS de Latent, inicia sesión y crea un evento. Actualiza la lista para comprobar que el evento quedó guardado.
3. Desde el origen autorizado, verifica también el WebSocket público con una cuenta de revisión. Comprueba la entrega al propietario y el rechazo sin token.

El cliente también sirve `/api.html`, la referencia del contrato. Antes de la presentación, abre `/salud` de API y pagos y confirma que ambos ya despertaron. Comprueba la caída de pagos con Compose, donde puedes parar y volver a iniciar solo ese contenedor.

## Verificación local

Desde la raíz, copia `.env.compose.example` a `.env` y usa claves locales propias. Usa contraseñas alfanuméricas en el Compose, porque se interpolan directamente en la URL.

```powershell
docker compose up --build -d
docker compose ps
Invoke-RestMethod http://localhost:8081/salud
Invoke-RestMethod http://localhost:8091/salud
```

Con `MODO_DEMO=true`, el servidor local crea la cuenta ficticia de negocio `negocio` / `negocio-2026` para probar la confirmación. Esa cuenta solo sirve en demo; en Render usa `MODO_DEMO=false` y configura credenciales propias en `NEGOCIO_USUARIO` y `NEGOCIO_CLAVE`.

Levanta el cliente según [su LEEME](../../cliente/LEEME.md). Para ensayar, ejecuta `docker compose stop pagos`, solicita un cobro y comprueba que sigue pendiente. Ejecuta `docker compose start pagos` y vuelve a consultar el pago. La API y las tablas siguen disponibles durante esa prueba.
