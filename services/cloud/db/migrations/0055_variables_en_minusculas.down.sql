-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

-- NOT VALID: las que se guardaron en minúsculas se quedan como están.
ALTER TABLE env_vars DROP CONSTRAINT IF EXISTS env_key_chk;
ALTER TABLE env_vars ADD CONSTRAINT env_key_chk CHECK (key ~ '^[A-Z_][A-Z0-9_]*$') NOT VALID;
