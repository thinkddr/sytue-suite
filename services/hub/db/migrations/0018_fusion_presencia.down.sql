-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Retira el gancho: la presencia, los aparatos de iOS y las preferencias de aviso
-- de quien está en las dos organizaciones vuelven a chocar al fusionar. El motor
-- solo lo llama si existe.

DROP FUNCTION IF EXISTS platform_merge_prepare(text, text);
-- sytue:fusion-ayudas-down-v1
