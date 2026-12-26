-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

-- `http_proxy` o `npm_config_registry` solo se leen en minúsculas, y el panel las admitía
-- para recibir un 400 sin motivo. La misma regla que domain.ValidEnvKey, que ahora también
-- pone tope a la longitud. Lo que ya hay cumple la nueva, que es más ancha: el tope solo
-- se le pide a lo que entre desde aquí.
ALTER TABLE env_vars DROP CONSTRAINT IF EXISTS env_key_chk;
ALTER TABLE env_vars ADD CONSTRAINT env_key_chk
    CHECK (key ~ '^[A-Za-z_][A-Za-z0-9_]{0,127}$') NOT VALID;
