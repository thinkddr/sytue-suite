-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- sytue:destructive-ok vuelta atrás de la 0131: solo recordaban el precio de antes de una rebaja
ALTER TABLE org_subscriptions
    DROP COLUMN IF EXISTS price_changed_at,
    DROP COLUMN IF EXISTS previous_unit_price_cents;
