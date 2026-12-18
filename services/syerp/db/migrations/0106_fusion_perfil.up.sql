-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUÉ HACE EL ERP CON EL PERFIL DE LA ORGANIZACIÓN AL FUSIONAR (decisión D2,
-- segunda revisión, 2026-12-07).
--
-- `organizacion` tiene PRIMARY KEY (tenant): el perfil fiscal (nombre, NIF,
-- país, forma) de cada organización. Si las dos lo tenían, el UPDATE de `tenant`
-- chocaba y el informe solo decía «clave repetida», sin qué hacer.
--
--   - Mismo NIF en las dos: es la misma empresa con dos organizaciones. Sigue el
--     perfil del destino y el del origen se descarta.
--   - Otro NIF (o alguno vacío): son dos empresas, y esta versión no sabe juntar
--     dos perfiles fiscales en uno; elegir uno borraría el otro. El gancho se
--     niega con el motivo, y el informe lo enseña como «rechazo» antes de pedir
--     la firma de nadie.
--
-- En un renombrado el destino empieza vacío y la primera pasada no hace nada. El
-- perfil no se crea solo: si alguien lo guarda en el origen después de que el ERP
-- se haya movido, al volver a moverlo (barrido o reanudación) se trata igual que
-- arriba, contra el perfil ya movido.
--
-- LA NUMERACIÓN (tercera revisión de D2, 2026-12-13). `sequences` (tenant, clave,
-- periodo) es el contador de cada serie y ejercicio —facturas, pedidos, asientos del
-- libro diario— y nace sola con el primer documento de la serie en el año. Si las
-- dos organizaciones han numerado la misma serie en el mismo ejercicio, las dos
-- tienen además la misma referencia («FV-2026-00001») en `records_ref_unica`, y el
-- motor lo veía como dos claves repetidas sin más. No tiene arreglo: renumerar lo
-- emitido falsea la numeración legal, y juntar las series deja huecos o repetidos.
-- El gancho se niega diciendo qué series y ejercicios son, para que el informe lo
-- enseñe como «rechazo» con su motivo antes de pedir la firma de nadie.
--
-- Lo que esto no resuelve: si la serie nace en el destino MIENTRAS se mueven los
-- servicios anteriores (alguien emite la primera factura del año en una organización
-- recién creada), el ensayo no lo vio y la fusión se para en el ERP con el mismo
-- rechazo, que reanudar no arregla. Evitarlo pide frenar la numeración en las dos
-- organizaciones mientras dura la fusión, y eso es una decisión del dueño.
--
-- Los motivos se juntan y se dicen todos a la vez.

CREATE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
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
