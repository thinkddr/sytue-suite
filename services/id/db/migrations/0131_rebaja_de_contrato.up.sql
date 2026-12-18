-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Marcar como educativa a una organización con un contrato vivo le baja el
-- precio en su suscripción de Mollie (ADR 0038), y el contrato local cambia con
-- ella. Pero la mensualidad que Mollie ya había creado —un adeudo SEPA tarda
-- días en cobrarse— sale con el precio de antes, y el webhook compara cada cobro
-- con el contrato: sin recordar el precio anterior y cuándo cambió, la
-- rechazaba y le cerraba la puerta a quien acababa de rebajar.
--
-- Nulas: un contrato que nunca se rebajó no tiene precio anterior. Sin CHECK de
-- importes: los valida el dominio (commerce.Plan.PrecioDeContrato), que es quien
-- sabe qué precios tuvo cada plan.
ALTER TABLE org_subscriptions
    ADD COLUMN IF NOT EXISTS previous_unit_price_cents integer,
    ADD COLUMN IF NOT EXISTS price_changed_at timestamptz;
