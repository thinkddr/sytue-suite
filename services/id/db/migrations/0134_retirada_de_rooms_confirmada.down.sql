-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- sytue:destructive-ok vuelta atrás de la 0134: sin la marca, eliminar una organización suspendida vuelve a esperar a Rooms
--
-- No se niega: la columna no guarda nada de nadie, solo que una revocación ya se
-- confirmó. Sin ella todo vuelve a esperar a Rooms, que es lo que se hacía antes.
ALTER TABLE organizations DROP COLUMN IF EXISTS matrix_revoked_at;
