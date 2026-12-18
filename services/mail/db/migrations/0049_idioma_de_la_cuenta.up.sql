-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- EL IDIOMA EN QUE LA COLA AVISA A QUIEN ESCRIBIÓ (ADR 0087, D22, H6).
--
-- Los avisos de retraso y de no entrega se escribían siempre en español: el
-- worker de la cola no sabía en qué idioma lee la cuenta que envía. Ese idioma lo
-- elige la persona en su perfil de Sytue ID (users.locale) y viaja en el claim
-- `locale` de su token, que el worker no ve: entrega horas o días después, sin
-- petición delante.
--
-- accounts.locale es la copia de esa preferencia que hace falta aquí. Se apunta al
-- enviar desde la web o las apps (delivery.Outbound.prepare, solo si cambia) y la
-- lee el worker con la misma consulta con la que ya resuelve la cuenta que
-- escribió (Store.LookupAddress): ni una llamada más por aviso. Vacío: no se sabe
-- (cuentas que aún no han enviado con un token que lo diga, o que solo envían por
-- SMTP con una contraseña de aplicación), y el aviso sale en español, como antes.
--
-- El guardián de la bóveda (mail_private_storage_row_guard) deja cambiar esta
-- columna en una cuenta congelada: no es contenido privado, como la dirección o la
-- cuota.
--
-- Con un DEFAULT constante, ADD COLUMN no reescribe la tabla (PostgreSQL ≥ 11), y
-- los INSERT de la versión anterior, que no la mandan, siguen valiendo durante el
-- despliegue.
ALTER TABLE accounts
    ADD COLUMN locale text NOT NULL DEFAULT '';
