# Evidencia de la publicación y del embudo

Publica el enlace del cliente con `?ref=` y el nombre de la red. Guarda el enlace, la fecha de publicación y las capturas reales de alcance y clics de la red y de las visitas de Cloudflare Web Analytics. Usa el mismo período para las tres fuentes.

## Publicación en TikTok

- [Publicación de Latent](https://vt.tiktok.com/ZSs3ku7v2/) y [captura entregada por el equipo](01-publicacion-tiktok.jpg).
- Fecha estimada: 6 de diciembre de 2026, alrededor de las 23:41 (UTC−5). La captura, tomada a las 23:44, indica que llevaba tres minutos publicada.
- La captura muestra la publicación. Alcance, vistas y clics del enlace quedan sin dato porque no aparecen en la pantalla.
- Entre las 23:41 y las 23:45:32 (UTC−5), Neon registró 0 llegadas con origen `tiktok`, 0 registros y 0 operaciones con cupón.
- Cloudflare registra visitas al sitio. La medición de 24 horas de abajo incluye tráfico anterior al post y no sirve para atribuir visitas a esta publicación. Falta contrastar el mismo intervalo con las estadísticas de TikTok.

## Comprobación del 6 de diciembre de 2026

En las últimas 24 horas, consultadas alrededor de las 23:29 (UTC−5), Cloudflare mostró 19 visitas y 19 vistas de página, todas las visitas clasificadas como directas. PostgreSQL (Neon) registró 4 llegadas con `ref=tiktok`, 1 registro y 0 operaciones con cupón.

La etiqueta de origen indica que se abrió un enlace con ese parámetro. El panel de Cloudflare no atribuyó esas visitas a una publicación. Falta registrar el enlace y la fecha de la publicación, su alcance y sus clics, y alinear las tres fuentes con ese intervalo.

Para contrastar la base sin exponer datos de participantes, ejecuta esta consulta con las fechas reales de publicación y cierre:

```sql
SELECT origen,
       count(*) AS llegadas,
       count(*) FILTER (WHERE registro_en BETWEEN :'inicio' AND :'cierre') AS registros,
       count(*) FILTER (WHERE operacion_en BETWEEN :'inicio' AND :'cierre') AS pagos_con_cupon
FROM public.embudo
WHERE llegada_en BETWEEN :'inicio' AND :'cierre'
GROUP BY origen
ORDER BY origen;
```

Pasa `inicio` y `cierre` como variables de psql en formato ISO con zona horaria. Guarda una captura del agregado y completa la hoja con los valores observados.
