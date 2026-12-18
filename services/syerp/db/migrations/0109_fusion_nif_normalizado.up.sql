-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- EL NIF SE COMPARA NORMALIZADO AL FUSIONAR (decisión D2, cabos de la tanda 9).
--
-- El gancho de 0106 decidía «misma empresa» con upper(nif) = upper(nif): un mismo
-- NIF escrito «B12345678» en una organización y «b-12.345.678» o «ESB12345678» en
-- la otra salía distinto, y la fusión se negaba diciendo que eran dos empresas.
-- Ahora compara `erp_nif_comparable`, que es la transcripción en SQL de
-- `dominio.NIFComparable` (apps/nucleo/erp/dominio/nif.go): solo letras y cifras,
-- en mayúsculas, y siempre con el país delante —el prefijo de la Unión es
-- opcional al escribirlo y, si falta, se pone el del país de la organización—.
--
-- El código ISO del PROPIO país delante también es opcional, aunque no sea el
-- prefijo del IVA: «GR123456789» de una organización griega es «EL123456789», y
-- «GB123456789» de una británica es «123456789». Solo si lo que sigue es una cifra:
-- en Suiza «CHE» es parte del número.
--
-- No quita un prefijo de OTRO país: «FRB12345678» y «B12345678» de una
-- organización española son dos empresas. Un falso «distinto» solo frena la
-- fusión; un falso «igual» borraría el perfil fiscal del origen, que es lo único
-- que este gancho borra.
--
-- La función de Go es la que manda. Si cambia, esta se cambia en otra migración, y
-- TestNIFComparableEnSQLEsElDeGo (store, integración) falla mientras no coincidan.
--
-- La lista de prefijos es la de `miembrosUE` con EL en lugar de GR.

CREATE FUNCTION erp_nif_comparable(nif text, pais text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE
AS $$
    SELECT CASE
             WHEN n = '' THEN ''
             WHEN length(n) > 2 AND left(n, 2) = ANY (prefijos) THEN n
             WHEN p = ANY (miembros) THEN (CASE WHEN p = 'GR' THEN 'EL' ELSE p END) || sin_propio
             ELSE p || ':' || sin_propio
           END
      FROM (SELECT n, p, miembros, prefijos,
                   CASE WHEN length(n) > 2 AND left(n, 2) = p AND substr(n, 3, 1) ~ '^[0-9]$'
                        THEN substr(n, 3) ELSE n END AS sin_propio
              FROM (SELECT upper(regexp_replace(coalesce(nif, ''), '[^A-Za-z0-9]', '', 'g')) AS n,
                           upper(btrim(coalesce(pais, ''))) AS p,
                           ARRAY['AT','BE','BG','CY','CZ','DE','DK','EE','ES','FI','FR','GR','HR','HU','IE','IT',
                                 'LT','LU','LV','MT','NL','PL','PT','RO','SE','SI','SK'] AS miembros,
                           ARRAY['AT','BE','BG','CY','CZ','DE','DK','EE','ES','FI','FR','EL','HR','HU','IE','IT',
                                 'LT','LU','LV','MT','NL','PL','PT','RO','SE','SI','SK'] AS prefijos) entrada) propio
$$;

CREATE OR REPLACE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    nif_origen text;
    nif_destino text;
    pais_origen text;
    pais_destino text;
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

    SELECT nif, pais INTO nif_destino, pais_destino FROM organizacion WHERE tenant = target;
    IF FOUND THEN
        SELECT nif, pais INTO nif_origen, pais_origen FROM organizacion WHERE tenant = source;
        IF FOUND THEN
            IF erp_nif_comparable(nif_origen, pais_origen) <> ''
               AND erp_nif_comparable(nif_origen, pais_origen) = erp_nif_comparable(nif_destino, pais_destino) THEN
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
