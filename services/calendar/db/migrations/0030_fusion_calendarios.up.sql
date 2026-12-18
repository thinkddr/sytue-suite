-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUÉ HACE CALENDAR CUANDO DOS ORGANIZACIONES SE FUSIONAN (decisión D2, segunda
-- revisión, 2026-12-07).
--
-- Calendar crea solo el calendario por defecto de cada persona (EnsureDefault-
-- Calendar: nombre «personal», `is_default`). Quien está en las dos organizaciones
-- tiene uno en cada una, y el UPDATE de `tenant` chocaba con
-- `calendars_unique_name` (tenant, owner_sub, lower(name)) y con
-- `calendars_one_default`. Lo mismo con cualquier calendario que la persona haya
-- llamado igual en las dos.
--
-- No se borra ni se junta nada: cada calendario del origen que choca se renombra
-- añadiendo el origen («personal-acme», con «-2», «-3»… si hace falta) y su nombre
-- visible lo dice entre paréntesis. El del destino sigue siendo el de por defecto;
-- el del origen deja de serlo. Cambia el nombre de la colección CalDAV, y con él
-- su ruta: un cliente sincronizado con la del origen tiene que volver a
-- sincronizar, como con todo lo demás de una organización que desaparece.
--
-- El renombrado es el mismo que el de Contacts (su 0014) y vive una sola vez en la
-- plataforma (sytue_fusion_apartar_colecciones, platform/pkg/pg/fusion_ayudas_v1.sql).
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
    hecho := sytue_fusion_apartar_colecciones('calendars', source, target);
    IF hecho[1] + hecho[2] = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('calendar: %s calendarios del origen renombrados con el origen y %s dejan de ser el de por defecto',
                  hecho[1], hecho[2]);
END;
$$;
