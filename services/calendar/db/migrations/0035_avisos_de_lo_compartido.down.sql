-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Sin copia_de, la copia de una persona pasaría por un recordatorio más del calendario:
-- se borran antes. El dueño que lo tuviera pospuesto lo pierde.
SELECT set_config('app.maintenance', 'on', true);
DELETE FROM calendar_reminders WHERE copia_de IS NOT NULL;
SELECT set_config('app.maintenance', 'off', true);

DROP INDEX IF EXISTS calendar_reminders_calendario_idx;
DROP INDEX IF EXISTS calendar_reminders_share_idx;
DROP INDEX IF EXISTS calendar_reminders_copia_idx;
ALTER TABLE calendar_reminders
    DROP COLUMN IF EXISTS faltan,
    DROP COLUMN IF EXISTS share_id,
    DROP COLUMN IF EXISTS copia_de;
