-- Ejecutar después de go run . -migrate con la cuenta dueña.
-- Tablas de la API preexistentes: public.usuarios, cuentas, eventos, invitados y fotos.
-- Su DDL de negocio está en servidor-pareja/db/schema.sql y los modelos de sesión en
-- servidor-pareja/internal/sesion/usuarios.go. El código de migración está en main.go.
-- Crear roles con roles-local.sql (CREATE ROLE LOGIN NOSUPERUSER NOCREATEROLE NOCREATEDB)
-- y aplicar servidor-pareja/db/taller12/grants.sql antes de este archivo.
BEGIN;
CREATE SCHEMA IF NOT EXISTS cola;
CREATE SCHEMA IF NOT EXISTS pagos;

CREATE TABLE IF NOT EXISTS public.embudo (
 visita text PRIMARY KEY,
 origen text NOT NULL,
 llegada_en timestamptz NOT NULL DEFAULT now(),
 usuario_id bigint UNIQUE REFERENCES public.cuentas(id),
 registro_en timestamptz,
 operacion_en timestamptz
);
GRANT SELECT, INSERT, UPDATE ON public.embudo TO latent_api;

CREATE TABLE IF NOT EXISTS public.planes_evento (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 evento_id bigint NOT NULL REFERENCES public.eventos(id) ON DELETE RESTRICT,
 anfitrion_id bigint NOT NULL,
 estado text NOT NULL DEFAULT 'pendiente' CHECK (estado IN ('pendiente','aprobado','rechazado')),
 total_centavos integer CHECK (total_centavos >= 0),
 creado_en timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS plan_evento_vigente ON public.planes_evento (evento_id)
 WHERE estado IN ('pendiente','aprobado');

CREATE TABLE IF NOT EXISTS cola.cobros_solicitados (
 id bigint PRIMARY KEY,
 intento text NOT NULL CHECK (intento IN ('aprobar','rechazar')),
 cupon text NOT NULL,
 monto_centavos integer NOT NULL CHECK (monto_centavos > 0)
);
CREATE TABLE IF NOT EXISTS cola.cobros_resueltos (
 id bigint PRIMARY KEY,
 estado text NOT NULL CHECK (estado IN ('aprobado','rechazado')),
 total_centavos integer NOT NULL CHECK (total_centavos >= 0)
);
CREATE TABLE IF NOT EXISTS pagos.cobros (
 solicitud_id bigint PRIMARY KEY,
 estado text NOT NULL CHECK (estado IN ('aprobado','rechazado')),
 total_centavos integer NOT NULL CHECK (total_centavos >= 0)
);

GRANT USAGE ON SCHEMA cola TO latent_api, latent_pagos;
GRANT USAGE ON SCHEMA pagos TO latent_pagos;
GRANT SELECT, INSERT, UPDATE ON public.planes_evento TO latent_api;
GRANT USAGE ON SEQUENCE public.planes_evento_id_seq TO latent_api;
GRANT INSERT ON cola.cobros_solicitados TO latent_api;
GRANT SELECT, DELETE ON cola.cobros_resueltos TO latent_api;
GRANT UPDATE (id) ON cola.cobros_resueltos TO latent_api;
GRANT SELECT, DELETE ON cola.cobros_solicitados TO latent_pagos;
GRANT UPDATE (id) ON cola.cobros_solicitados TO latent_pagos;
GRANT INSERT ON cola.cobros_resueltos TO latent_pagos;
GRANT SELECT (id) ON cola.cobros_resueltos TO latent_pagos;
GRANT SELECT, INSERT ON pagos.cobros TO latent_pagos;
COMMIT;
