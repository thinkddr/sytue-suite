-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUÉ HACE DRIVE CUANDO DOS ORGANIZACIONES SE FUSIONAN (decisión D2, segunda
-- revisión, 2026-12-07).
--
-- Drive crea solo tres cosas que son una por organización o una por persona, y
-- las tres chocaban con el `UPDATE tenant` del motor de fusión en cuanto las dos
-- organizaciones habían usado Drive alguna vez, que es casi siempre:
--
--   - `quotas` (PRIMARY KEY tenant): la crea ensureQuotaTx en la primera petición.
--   - `quota_external_usage` (PRIMARY KEY tenant, app): lo que declara cada app.
--   - la raíz personal (`folders_one_root_per_owner`, tenant + owner_sub): la de
--     cada persona que está en las dos organizaciones.
--
-- Antes eso hacía «no soportada» casi cualquier fusión real, sin nada que el
-- operador pudiese hacer: las filas las crea el servicio, no las personas. Este
-- gancho las junta antes del UPDATE, en la misma transacción:
--
--   - La cuota del destino se queda con SU límite (el de la organización que
--     sigue: su plan o lo que fijó su administración) y suma lo usado por el
--     origen, que es lo que se va a mover. Puede quedar por encima del límite:
--     entonces no se puede subir más hasta liberar o ampliar, pero no se pierde
--     nada ni se bloquea ninguna cuenta.
--   - El uso declarado por cada app NO se suma: se queda el mayor de los dos
--     (tercera revisión de D2, 2026-12-13). Cada app declara su TOTAL absoluto en
--     la organización (Cast en declararCuota y en su barrido), no un incremento.
--     Sumar contaba dos veces lo que renace en el origen: con Drive ya movido y Cast
--     todavía no, Cast vuelve a declarar en el origen el total que ya se había
--     sumado al destino, y la organización podía pasar el límite y quedarse sin
--     poder subir nada en Drive. El mayor nunca cuenta dos veces; en una fusión
--     entre dos organizaciones que usan la app se queda corto hasta que la app,
--     ya movida, vuelva a declarar su total en el destino, que lo hace tras cada
--     cambio. En un renombrado es exacto: las dos filas son el total de la misma
--     organización.
--   - La raíz personal del origen de quien está en las dos deja de ser raíz y se
--     cuelga de la del destino como la carpeta «Mi unidad de <origen>» (con
--     «(2)», «(3)»… si el nombre ya existe). No se mueve ni se renombra nada de
--     dentro: lo de cada organización queda junto y reconocible.
--
-- Si una fila nace entre este gancho y el UPDATE (alguien del destino abre su
-- unidad en ese momento), el UPDATE choca con 23505 y MoveService repite el
-- servicio entero, que vuelve a pasar por aquí.
--
-- En un renombrado (`id rename-org`) el destino empieza vacío y la primera pasada
-- no encuentra nada que juntar. Pero el origen sigue en uso hasta que se mueve la
-- identidad, y la siguiente petición de WebDAV de quien tiene su unidad abierta
-- vuelve a crear en el origen la cuota y su raíz (EnsureBase), ya con lo movido en
-- el destino. Eso lo ve la verificación final, y lo junta este gancho cuando se
-- vuelve a mover Drive (el barrido de la fusión o la reanudación): la cuota se suma
-- a lo movido (lo usado es un contador que empieza en cero al renacer), el uso de
-- cada app se queda con el mayor y la raíz nueva, con lo que se haya subido a ella,
-- se cuelga de la de siempre. Sin el gancho, esas filas eran un choque que dejaba la fusión
-- sin poder reanudarse.

CREATE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    cuotas integer;
    usos integer;
    raices integer := 0;
    r record;
    nombre text;
    n integer;
BEGIN
    -- SOLO dentro de una fusión: con su `app.tenant` una conexión normal ve sus
    -- propias filas, y sin esta guarda podría sumarse cuota ajena o descolgar
    -- raíces llamando a la función a mano (ver el gancho de Mail, 0013).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;

    UPDATE quotas d SET used_bytes = d.used_bytes + o.used_bytes, updated_at = now()
      FROM quotas o
     WHERE d.tenant = target AND o.tenant = source;
    GET DIAGNOSTICS cuotas = ROW_COUNT;
    DELETE FROM quotas o
     WHERE o.tenant = source AND EXISTS (SELECT 1 FROM quotas d WHERE d.tenant = target);

    UPDATE quota_external_usage d SET bytes = greatest(d.bytes, o.bytes), updated_at = now()
      FROM quota_external_usage o
     WHERE d.tenant = target AND o.tenant = source AND o.app = d.app;
    GET DIAGNOSTICS usos = ROW_COUNT;
    DELETE FROM quota_external_usage o
     WHERE o.tenant = source
       AND EXISTS (SELECT 1 FROM quota_external_usage d WHERE d.tenant = target AND d.app = o.app);

    FOR r IN
        SELECT o.id AS origen, d.id AS destino
          FROM folders o
          JOIN folders d ON d.owner_sub = o.owner_sub AND d.tenant = target AND d.is_root
         WHERE o.tenant = source AND o.is_root
         ORDER BY o.owner_sub
    LOOP
        nombre := 'Mi unidad de ' || source;
        n := 1;
        WHILE EXISTS (
            SELECT 1 FROM folders h
             WHERE h.tenant = target AND h.parent_id = r.destino AND h.deleted_at IS NULL
               AND NOT h.is_root AND lower(h.name) = lower(nombre)
        ) LOOP
            n := n + 1;
            nombre := 'Mi unidad de ' || source || ' (' || n || ')';
        END LOOP;
        UPDATE folders SET is_root = false, parent_id = r.destino, name = nombre, updated_at = now()
         WHERE id = r.origen;
        raices := raices + 1;
    END LOOP;

    IF cuotas + usos + raices = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('drive: cuota juntada en el destino (%s), uso de otras apps juntado con el mayor de los dos (%s), raíces personales colgadas de la del destino (%s)',
                  cuotas, usos, raices);
END;
$$;
