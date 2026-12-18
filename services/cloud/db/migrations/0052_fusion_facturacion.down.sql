-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Retira el gancho: dos fichas de organización, dos cuentas de facturación o dos
-- avisos de gasto vuelven a chocar al fusionar. El motor solo lo llama si existe.

DROP FUNCTION IF EXISTS platform_merge_prepare(text, text);
-- sytue:fusion-ayudas-down-v1
