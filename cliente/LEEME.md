# Cliente web de Latent

El anfitrión se registra, gestiona sus eventos, consulta reportes y solicita pagos simulados. Un invitado abre su evento con código y PIN para agregar fotos. La sugerencia de texto para el álbum usa el proveedor configurado en la API.

## Desarrollo local

Con el entorno de Docker Compose y la API en `http://localhost:8081`, ejecuta desde esta carpeta:

```powershell
node build.mjs
python -m http.server 5173 --bind 127.0.0.1 --directory dist
```

Abre `http://localhost:5173`. Si la API usa otro puerto, define `API_PUBLICA` antes de construir. Para Render, `API_PUBLICA` es el origen HTTPS de la API. El procedimiento está en [Despliegue del Hito 3](../docs/hito3/despliegue.md).
