-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Sin la columna no se puede tener a alguien suspendido en una sola organización.
-- Quitarla sin más le devolvería el acceso, así que se vuelve a lo de antes de la 0137:
-- la cuenta entera suspendida. Se reactiva desde Sytue Admin.
UPDATE users SET status = 'suspended'
 WHERE status = 'active' AND id IN (SELECT user_id FROM memberships WHERE suspended_at IS NOT NULL);
ALTER TABLE memberships DROP COLUMN suspended_at;
