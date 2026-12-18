-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUÉ HACE EL HUB CUANDO DOS ORGANIZACIONES SE FUSIONAN (decisión D2, segunda
-- revisión, 2026-12-07).
--
-- `presence` tiene PRIMARY KEY (tenant, subject) y la crea el propio Hub en cada
-- latido. Quien está en las dos organizaciones tiene fila en las dos, y el UPDATE
-- de `tenant` del motor chocaba con ella. Es efímera: se renueva con el siguiente
-- latido y la obsolescencia se deriva al leer. Así que, si la persona ya tiene
-- presencia en el destino, la del origen se descarta: no se pierde nada que el
-- siguiente latido no vuelva a escribir.
--
-- Lo mismo con dos filas más que nacen con la persona y no son de nadie más
-- (2026-12-13):
--
--   - `aparatos_apns` (tenant, bundle, token): el iPhone o el iPad vuelve a
--     registrar su token cada vez que se abre la app. El mismo aparato en las dos
--     organizaciones, o en el origen después de que el Hub se haya movido en un
--     renombrado, chocaba igual; sin él, la fusión se paraba en el barrido y el
--     ensayo de la reanudación lo veía como choque, así que no se podía reanudar.
--     Se queda el registro del destino: es el mismo aparato, y se vuelve a
--     registrar en cuanto se abre.
--   - `notification_prefs` (tenant, subject, source, kind): lo que la persona ha
--     silenciado. Si lo tiene también en el destino, vale lo del destino, que es lo
--     que ya usaba allí.
--
-- «Vale la del destino» es el mismo descarte que el de Rooms y Cloud, y vive una
-- sola vez en la plataforma (sytue_fusion_descartar_repetidas,
-- platform/pkg/pg/fusion_ayudas_v1.sql).
--
-- Si un latido del destino la recrea entre este gancho y el UPDATE, MoveService
-- repite el servicio y esto vuelve a pasar.

-- sytue:fusion-ayudas-v1

CREATE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    descartadas bigint;
    aparatos bigint;
    silencios bigint;
BEGIN
    -- SOLO dentro de una fusión (ver el gancho de Mail, 0013 de mail).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;
    descartadas := sytue_fusion_descartar_repetidas('presence', ARRAY['subject'], source, target);
    aparatos := sytue_fusion_descartar_repetidas('aparatos_apns', ARRAY['bundle', 'token'], source, target);
    silencios := sytue_fusion_descartar_repetidas('notification_prefs', ARRAY['subject', 'source', 'kind'], source, target);
    IF descartadas + aparatos + silencios = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('hub: del origen se descartan la presencia de %s personas, %s aparatos y %s preferencias de aviso que el destino ya tenía',
                  descartadas, aparatos, silencios);
END;
$$;
