-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- Deshace 0049. No se niega con datos en accounts.locale porque bajarla no pierde
-- nada: es una copia de la preferencia que la persona guarda en Sytue ID
-- (users.locale), y se vuelve a apuntar con el siguiente envío desde la web o las
-- apps. Mientras tanto, los avisos de la cola salen en español, como antes de 0049.
ALTER TABLE accounts
    DROP COLUMN IF EXISTS locale;
