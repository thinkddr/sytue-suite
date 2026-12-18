-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Retira el gancho: dos perfiles de organización vuelven a chocar al fusionar sin
-- más explicación que la clave. El motor solo lo llama si existe.

DROP FUNCTION IF EXISTS platform_merge_prepare(text, text);
