# Evidencia de la publicación y del embudo

Publica el enlace del cliente con `?ref=` y el nombre de la red. Guarda el enlace, la fecha de publicación y las capturas reales de alcance y clics de la red y de las visitas de Cloudflare Web Analytics. Usa el mismo período para las tres fuentes.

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
