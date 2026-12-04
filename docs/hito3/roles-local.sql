SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEROLE NOCREATEDB PASSWORD %L',
              'latent_api', :'api_clave')
 WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'latent_api')
\gexec
SELECT format('CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEROLE NOCREATEDB PASSWORD %L',
              'latent_pagos', :'pagos_clave')
 WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'latent_pagos')
\gexec
