-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve al gancho de 0106, que compara el NIF con upper() sin más: un mismo NIF
-- escrito de dos formas vuelve a frenar la fusión como «dos empresas». No borra
-- datos: solo cambia cómo se decide.

CREATE OR REPLACE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    nif_origen text;
    nif_destino text;
    series text;
    otras integer;
    motivos text[] := '{}';
    nota text;
BEGIN
    -- SOLO dentro de una fusión (ver el gancho de Mail, 0013 de mail).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;

    SELECT nif INTO nif_destino FROM organizacion WHERE tenant = target;
    IF FOUND THEN
        SELECT nif INTO nif_origen FROM organizacion WHERE tenant = source;
        IF FOUND THEN
            IF nif_origen <> '' AND upper(nif_origen) = upper(nif_destino) THEN
                DELETE FROM organizacion WHERE tenant = source;
                nota := 'erp: el perfil del origen tiene el mismo NIF que el del destino y se descarta; sigue el del destino';
            ELSE
                motivos := motivos || format('las dos organizaciones tienen perfil fiscal propio en el ERP (NIF «%s» y «%s»): son dos empresas y esta versión no sabe juntarlas en una',
                                             nif_origen, nif_destino);
            END IF;
        END IF;
    END IF;

    SELECT string_agg(clave || ' ' || periodo, ', ' ORDER BY periodo DESC, clave) FILTER (WHERE fila <= 5),
           count(*) FILTER (WHERE fila > 5)
      INTO series, otras
      FROM (SELECT o.clave, o.periodo, row_number() OVER (ORDER BY o.periodo DESC, o.clave) AS fila
              FROM sequences o
              JOIN sequences d ON d.tenant = target AND d.clave = o.clave AND d.periodo = o.periodo
             WHERE o.tenant = source) repetidas;
    IF series IS NOT NULL THEN
        motivos := motivos || format('las dos organizaciones han numerado la misma serie en el mismo ejercicio en el ERP (%s%s): la numeración de lo ya emitido no se puede rehacer, así que esta versión no junta dos ERP que han numerado la misma serie el mismo año',
                                     series, CASE WHEN otras > 0 THEN format(' y %s más', otras) ELSE '' END);
    END IF;

    IF cardinality(motivos) > 0 THEN
        RAISE EXCEPTION '%', array_to_string(motivos, '; ');
    END IF;
    RETURN nota;
END;
$$;

DROP FUNCTION IF EXISTS erp_nif_comparable(text, text);
