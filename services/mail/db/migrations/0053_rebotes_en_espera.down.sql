-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- Quitar el índice no pierde nada: las filas en espera siguen en `outbound` y el
-- ClaimDue las sigue encontrando, solo que recorriendo más. Lo que sí se negaría a
-- bajar es la 0051 mientras quede alguna (bounce_pending es suyo).
DROP INDEX CONCURRENTLY IF EXISTS outbound_rebote_en_espera_idx;
