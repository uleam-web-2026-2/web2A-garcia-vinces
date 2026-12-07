# Predicción de archivos para los criterios 8 y 9

Fecha: 2026-12-07
Rama: cambio-del-cliente
Base para medir: main como estaba a las 08:00 del 2026-12-07.
Alcance: solo criterios 8 y 9 de «Hito 3 · Servidor · El cambio del cliente».

## Archivos previstos

| Archivo | Motivo del cambio previsto |
|---|---|
| `servidor-pareja/internal/cobros/servicio.go` | Implementar las reglas transaccionales del pago en efectivo: creación por confirmar, confirmación por el rol de negocio, vencimiento, liberación para volver a pagar y rechazo de confirmaciones tardías o pagos duplicados. Coordinar la cancelación del pago pendiente con la cancelación del evento y proteger el estado ante resultados de la cola que lleguen tarde. |
| `servidor-pareja/internal/transporte/planes.go` | Exponer las operaciones del API principal para solicitar/consultar el pago y confirmar efectivo con autenticación y autorización por rol; responder 409 ante un pago ya cancelado o confirmado fuera de tiempo. |
| `servidor-pareja/internal/transporte/eventos_http.go` | Conectar la cancelación existente del evento con la anulación del pago pendiente, sin permitir que una confirmación posterior cambie el evento cancelado. |
| `servidor-pareja/internal/latent/eventos_servicio.go` | Mantener las reglas de transición de eventos y coordinar de forma segura la transición a cancelado con la regla de pagos pendientes. |
| `servidor-pareja/internal/sesion/usuarios.go` | Incorporar, si el contrato confirma que es un rol separado, la identidad de negocio usada para confirmar pagos en efectivo; no ampliar permisos de anfitrión o invitado. |
| `servidor-pareja/.env.example` y `.env.compose.example` | Documentar las variables opcionales de la cuenta de negocio sin poner credenciales reales en el repositorio. |
| `render.yaml` | Declarar las variables de configuración de la cuenta de negocio para que el servicio desplegado pueda habilitar la confirmación con ese rol cuando se configuren sus secretos. |
| `servidor-pareja/main.go` | Conectar el servicio de pagos y sus rutas con el flujo existente de eventos, manteniendo el API principal como dueño de estas reglas. |
| `servidor-pareja/internal/cobros/servicio_criterios_test.go` | Añadir pruebas de negocio con nombres `TestCriterio8...` y `TestCriterio9...` para confirmación, vencimiento sin esperar dos horas, reintento, duplicados, cancelación y resultado tardío. |
| `servidor-pareja/internal/transporte/planes_criterios_test.go` | Añadir pruebas HTTP del rol autorizado, rechazo del rol incorrecto, estados y código 409; conservar intactas las pruebas que ya existen. |
| `docs/hito3/esquema.sql` | Documentar los campos/estados persistidos que hagan falta para distinguir medio de pago, confirmación y vencimiento, con restricciones compatibles con los pagos existentes. |
| `docs/hito3/despliegue.md` | Explicar la aplicación segura de la migración aditiva antes de publicar el API; no ejecutar reinicios destructivos de la base. |
| `docs/openapi.yaml` | Documentar los contratos, roles, errores y respuestas de las operaciones nuevas o modificadas. |
| `docs/api.html` | Regenerar la referencia visible de la API para que coincida con OpenAPI, si forma parte del flujo de documentación del proyecto. |
| `cliente/public/app.js` | Reflejar la solicitud, confirmación, cancelación y vencimiento del pago en la interfaz, incluida la respuesta 409, sin enviar datos de tarjeta reales. |
| `cliente/public/estilos.css` | Dar estilo a los estados del pago en efectivo, confirmación, vencimiento y error de conflicto en móvil y escritorio. |
| `docs/hito3/listos-8-9.md` | Crear el marcador de cierre de los criterios 8 y 9 solo después de que la implementación y sus pruebas estén completas. |

## Cambios ya presentes desde el corte de las 08:00

El commit `c395a3c` entró a `main` a las 17:01 (-05:00) y modificó `servidor-pareja/internal/cobros/servicio.go`, `servidor-pareja/internal/transporte/planes.go` y `cliente/public/app.js`, además de archivos visuales. Los tres archivos que coinciden con el alcance de pagos quedan explícitamente contemplados en esta predicción por su relación con el contrato de pago y su interfaz.

## Límites y comprobación

- No modificar ningún archivo dentro de `pagos/`.
- No editar, borrar ni debilitar pruebas existentes; añadir pruebas nuevas para los criterios 8 y 9.
- La API principal valida propiedad/rol y efectúa las transiciones en una transacción; un resultado tardío no puede reabrir un evento cancelado.
- El vencimiento de dos horas debe poder comprobarse con un reloj controlable en pruebas, sin esperar dos horas reales.
- Aplicar cualquier cambio de base de datos mediante una migración aditiva y revisable; nunca usar `-reset` sobre datos existentes.
- Ejecutar `go test ./...` en ambos módulos y mantener verde la CI. Abrir el pull request hacia `main` antes del cierre indicado y dejarlo abierto, sin fusionar.
