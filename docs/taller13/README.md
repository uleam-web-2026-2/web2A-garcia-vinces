# Taller 13 · Latent

La rama parte de `origin/taller12`. El dueño de un evento es su anfitrión. En la prueba del navegador, Luis es el dueño y Eva es otra anfitriona. Ambos usan cuentas de demostración del servidor con `MODO_DEMO=true`.

## 1. Ejecuta Bruno en las tres versiones

Trabaja desde la raíz de la copia `taller13`. Para obtener la línea base y la versión previa al reto sin cambiar tu rama, prepara dos carpetas hermanas:

```powershell
git worktree add --detach ../taller13-antes d24e743
git worktree add --detach ../taller13-websocket 6bda54e
```

Haz una ronda en cada carpeta y otra en `taller13` para el reto. Para arrancar el entorno local de cada ronda usa los pasos de [Semana 12](../taller12/README.md), con el mismo proyecto nuevo `latent-taller13` en lugar de `latent-taller12`. Detén el Compose de una carpeta antes de arrancar el de la siguiente y reconstruye la imagen en cada ronda. Configura en cada carpeta su `.env.taller12` local. Usa el mismo puerto que indiques en Bruno y en la página. Para verificar que arrancó consulta `/healthz`.

Abre la colección `docs/hito2_bruno` en Bruno y selecciona el entorno local. Usa la petición 2 para obtener el token de Luis y prepara dos eventos con `POST /eventos` usando ese token. Para cada POST envía, por ejemplo, `{"nombre":"Prueba taller 13","disparo_por_invitado":3,"max_invitado":10}`.

- Deja el primero en `creado` y pon su `datos.id` en `eventIdCreado`.
- Para el segundo, envía dos `PATCH /eventos/{id}` con `{"estado":"activo"}` y luego `{"estado":"finalizado"}`. Pon su ID en `eventIdFinalizado`.
- Para preparar al invitado, crea un tercer evento y cámbialo a `activo`. Pon su `datos.codigo_acceso` en `codigoAcceso` y ejecuta la petición 0 de Bruno.

Corre 1 a 6 y registra cada respuesta en la columna correspondiente de [peticiones.md](peticiones.md). La petición 5 cambia el estado del primer evento. Usa otro evento nuevo en cada ronda.

## 2. Guarda las pruebas Go

En PowerShell, desde la carpeta `servidor-pareja` de `taller13`:

```powershell
go build ./...
go test ./...
go test ./internal/latent -run Avisa -v | Out-File ../docs/taller13/prueba_servicio.txt -Encoding utf8
go test ./internal/transporte -run 'WebSocket|Aviso' -v | Out-File ../docs/taller13/prueba_websocket.txt -Encoding utf8
go test ./internal/transporte -run Reto -v | Out-File ../docs/taller13/prueba_reto.txt -Encoding utf8
```

Abre los archivos y comprueba que registran la ejecución. Si algo falla, conserva la salida y deja el diagnóstico en [pendientes.md](pendientes.md).

## 3. Guarda las tres respuestas de curl

Desde la raíz, con la API arrancada, obtén un JWT de anfitrión con el login de Bruno. Cambia el puerto del ejemplo si corresponde. La variable se escribe en una entrada enmascarada de PowerShell 7.

```powershell
$api = 'http://localhost:8081'
$token = Read-Host 'JWT de prueba de Bruno' -MaskInput
$wsKey = [Convert]::ToBase64String([System.Security.Cryptography.RandomNumberGenerator]::GetBytes(16))
$ws = @('-s','-i','-m','2','-H','Connection: Upgrade','-H','Upgrade: websocket','-H','Sec-WebSocket-Version: 13','-H',("Sec-WebSocket-Key: " + $wsKey))
curl.exe @ws -H 'Origin: http://localhost:5173' "$api/ws" | Out-File docs/taller13/ws_sin_token.txt -Encoding utf8
curl.exe @ws -H 'Origin: http://malo.example' "$api/ws?token=$token" | Out-File docs/taller13/ws_otro_origen.txt -Encoding utf8
curl.exe @ws -H 'Origin: http://localhost:5173' "$api/ws?token=$token" | Out-File docs/taller13/ws_permitido.txt -Encoding utf8
Remove-Variable token
```

Lee la primera línea de cada archivo. Se esperan 401, 403 y 101 respectivamente. En el tercer comando es normal que curl agote los dos segundos después del 101, porque el servidor deja abierto el socket.

## 4. Captura el navegador y su registro

Para aislar esta evidencia usa la versión `taller13-websocket` y dirige los archivos a la carpeta `docs/taller13` de la rama final. Desde `docs/taller13/pagina` de esa versión, ejecuta `go run servir.go`. Abre dos ventanas en [localhost:5173](http://localhost:5173), con Luis a la izquierda y Eva a la derecha. En el modo demo, las claves de estas cuentas son `luis-2026` y `eva-2026`.

Cuando ambas ventanas estén conectadas, crea un evento en Bruno con el token de Luis y anota el ID que devuelve el POST. Para crear usa `nombre`, `disparo_por_invitado` y `max_invitado`. Cambia de `creado` a `activo` con el mismo token. Guarda una captura directa de ambas ventanas como `aviso_navegador.png`. Debe leerse el nombre de cada cuenta y, solo en la ventana de Luis, el aviso con el ID.

Cierra ambas ventanas. Obtén el registro con `docker compose -p latent-taller13 -f compose.taller12.yaml --env-file .env.taller12 logs --no-color api` desde la carpeta que levantó el servidor. Guarda en `logs_avisos.txt` las líneas reales de esa vuelta con los login, el POST y PATCH del mismo evento, y los dos `GET /ws` con 101 al cierre. Comprueba que el registro muestra `token=BORRADO` y revisa D3 de `docs/decisiones.md` a partir de lo observado.

## 5. Cierra la entrega

Comprueba que la tabla tiene tres rondas completas y que están los siete archivos de evidencia de los puntos 1 a 3, además de `prueba_reto.txt`. Actualiza `pendientes.md` según el resultado. Incorpora las evidencias a los commits de sus puntos antes de publicar la rama y coordina el aporte real de tu compañero. La publicación se hace desde la copia de trabajo con `git push -u origin taller13` cuando las evidencias estén listas. Revisa en GitHub que `ws_permitido.txt` se lea como texto y que estén los archivos de la entrega.
