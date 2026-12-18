-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUÉ HACE CONTACTS CUANDO DOS ORGANIZACIONES SE FUSIONAN (decisión D2, segunda
-- revisión, 2026-12-13).
--
-- Contacts crea sola la libreta por defecto de cada persona
-- (EnsureDefaultAddressBook: nombre «contacts», `is_default`), en cuanto un
-- cliente CardDAV pregunta, que en un teléfono es cada pocos minutos. Es lo mismo
-- que el calendario por defecto de Calendar (su 0030), y chocaba igual con el
-- UPDATE de `tenant` del motor en `abook_unique_name` (tenant, owner_sub,
-- lower(name)) y en `abook_one_default`:
--
--   - en una fusión, para quien está en las dos organizaciones;
--   - y en un renombrado, con el destino vacío, cuando el teléfono de alguien
--     vuelve a crear la libreta en el origen después de que Contacts se haya
--     movido (el origen sigue en uso hasta que se mueve la identidad). Al volver a
--     mover Contacts, en el barrido o al reanudar, la libreta renacida chocaba con
--     la ya movida: la fusión se paraba y el ensayo de la reanudación lo veía como
--     choque, así que no se podía reanudar nunca. Datos en el destino e identidad
--     en el origen, sin salida.
--
-- Igual que en Calendar, no se borra ni se junta nada: cada libreta del origen que
-- choca se renombra añadiendo el origen («contacts-acme», con «-2», «-3»… si hace
-- falta) y su nombre visible lo dice entre paréntesis. La del destino sigue siendo
-- la de por defecto; la del origen deja de serlo. Cambia el segmento de la ruta
-- CardDAV de esa libreta, como con todo lo de una organización que desaparece.
--
-- El renombrado es el mismo que el de Calendar y vive una sola vez en la plataforma
-- (sytue_fusion_apartar_colecciones, platform/pkg/pg/fusion_ayudas_v1.sql).
--
-- Si una fila nace entre este gancho y el UPDATE, MoveService repite el servicio.

-- sytue:fusion-ayudas-v1

CREATE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    hecho integer[];
BEGIN
    -- SOLO dentro de una fusión (ver el gancho de Mail, 0013 de mail).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;
    hecho := sytue_fusion_apartar_colecciones('address_books', source, target);
    IF hecho[1] + hecho[2] = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('contacts: %s libretas del origen renombradas con el origen y %s dejan de ser la de por defecto',
                  hecho[1], hecho[2]);
END;
$$;
