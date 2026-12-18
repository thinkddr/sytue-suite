-- SPDX-License-Identifier: Apache-2.0
-- Los alias de la fuente retenida de Calendar, por época (revisión de D2, tanda 2).
--
-- La clave era (tenant, owner_sub, address), sin la época. Soltar la fuente deja
-- los alias de la época soltada: son capturas, inmutables, y desde 0032 muertas;
-- la fusión borra las del origen, pero nada más las borra. Al volver a congelar
-- con otra época, la captura de los alias chocaba con los de la anterior por la
-- misma dirección (un 23505 crudo) y la persona ya no podía congelar nunca más.
-- La captura (calendar_private_storage_snapshot) ya llevaba la época en la clave;
-- los alias, ahora también. Quien los lee filtra siempre por época
-- (services/calendar/internal/store/private_source.go), y el índice por dirección
-- (calendar_private_alias_address) sigue igual.
ALTER TABLE calendar_private_storage_aliases DROP CONSTRAINT calendar_private_storage_aliases_pkey;
ALTER TABLE calendar_private_storage_aliases ADD CONSTRAINT calendar_private_storage_aliases_pkey
 PRIMARY KEY(tenant,owner_sub,epoch,address);
