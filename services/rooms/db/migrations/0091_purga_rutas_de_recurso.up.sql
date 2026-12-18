-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LAS SALAS DE LAS SESIONES DE RECURSO, TAMBIÉN (arregla la mig 0087).
-- La 0087 leyó las tablas ligadas con la fusión apagada, pero dejó la lectura de
-- `matrix_resource_routes` dentro del INSERT, con `app.merge` encendido. Esa tabla
-- es de ámbito ligado (0074) y a la vez lleva la permisiva `resource_route_product`
-- (tenant Y producto de la sesión): con la fusión encendida la RESTRICTIVE
-- `scope_bound_merge_write` lo esconde todo, y con la fusión apagada la única
-- permisiva que no pide un producto concreto es la lectura del ensayo
-- (`scope_bound_merge_read`, `sytue_scope_merge_preflight`). Resultado: la orden
-- de purga nunca llevaba las salas de las sesiones de recurso.
--
-- HOY ES LATENTE, y conviene no leerlo como una fuga cerrada. Una organización con
-- filas en `matrix_resource_routes` no se llega a purgar en Rooms: la purga no
-- puede borrarlas (para DELETE la única permisiva es `resource_route_product`, que
-- pide el producto de una sesión y ningún contrato de purga lo fija, y aunque lo
-- fijara `resource_public_guard` rechaza todo DELETE: «public resource trust must
-- retain revocation evidence»). El recuento del ensayo sí las ve, la tabla sale
-- retenida y la orden de objetos no se cierra, así que tampoco se borra ninguna
-- sala en Synapse: no se pierde nada, y la organización queda retenida en Rooms
-- hasta que alguien decida qué hacer con esa prueba de revocación. Esta migración
-- deja la orden completa para ese día: sin ella, al soltar la tabla las salas de
-- recurso se quedarían en Synapse con su historial.
--
-- Se leen como las lee el ensayo (pg.comoElEnsayo): fusión apagada, ensayo
-- encendido, origen = el tenant que se purga, sin destino. Así solo se ven las
-- filas de ESE tenant, sin pedir producto, y la lectura no da permiso de escritura
-- (la permisiva del ensayo es FOR SELECT). Los valores anteriores se guardan y se
-- devuelven antes de escribir la orden: el resto de la purga corre con ellos.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    politicas  integer := 0;
    salas      integer := 0;
    frases     text[]  := '{}';
    ligadas    text[]  := '{}';
    rutas      text[]  := '{}';
    ensayo     text    := coalesce(current_setting('app.merge_preflight', true), '');
    origen     text    := coalesce(current_setting('app.merge_source', true), '');
    destino    text    := coalesce(current_setting('app.merge_target', true), '');
BEGIN
    -- Solo dentro de una purga (como el gancho de la fusión, mig 0083).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;
    IF current_setting('app.tenant', true) IS DISTINCT FROM t THEN
        -- Sin el tenant fijado, la política del tenant no enseñaría las salas
        -- ligadas y la orden saldría corta sin que nadie lo notara.
        RAISE EXCEPTION 'platform_tenant_purge_prepare: app.tenant no es el tenant que se purga';
    END IF;

    UPDATE politica_contacto_externo
        SET confianza = array_remove(confianza, t)
        WHERE tenant <> t AND t = ANY (confianza);
    GET DIAGNOSTICS politicas = ROW_COUNT;
    IF politicas > 0 THEN
        frases := frases || format('retirada de la lista de confianza de %s organización(es)', politicas);
    END IF;

    PERFORM set_config('app.merge', 'off', true);
    SELECT coalesce(array_agg(room_id), '{}') INTO ligadas FROM (
        SELECT room_id FROM matrix_draft_rooms WHERE tenant = t
        UNION ALL SELECT room_id FROM matrix_storage_rooms WHERE tenant = t
        UNION ALL SELECT room_id FROM matrix_storage_isolated_rooms WHERE tenant = t
    ) s;
    -- Las rutas de recurso, con la lectura del ensayo: su permisiva propia pide el
    -- producto de una sesión y aquí no hay ninguna.
    PERFORM set_config('app.merge_preflight', 'on', true);
    PERFORM set_config('app.merge_source', t, true);
    PERFORM set_config('app.merge_target', '', true);
    SELECT coalesce(array_agg(room_id), '{}') INTO rutas
        FROM matrix_resource_routes WHERE tenant = t;
    PERFORM set_config('app.merge_preflight', ensayo, true);
    PERFORM set_config('app.merge_source', origen, true);
    PERFORM set_config('app.merge_target', destino, true);
    PERFORM set_config('app.merge', 'on', true);

    -- La orden se abre aunque no haya salas: pg.PurgarTenant la abre igual en
    -- toda base con cola, y las claves la necesitan antes (clave foránea). Los
    -- mensajes nativos llevan la sala de su canal; se miran también por si un
    -- canal cambió de sala y su fila ya no nombra la vieja.
    INSERT INTO platform_tenant_purges (slug) VALUES (t) ON CONFLICT (slug) DO NOTHING;
    INSERT INTO platform_tenant_purge_keys (slug, key)
        SELECT DISTINCT t, 'matrix-room:' || room_id FROM (
            SELECT room_id FROM matrix_channel_rooms WHERE tenant = t
            UNION ALL SELECT unnest(ligadas)
            UNION ALL SELECT unnest(rutas)
            UNION ALL SELECT room_id FROM matrix_call_epochs WHERE tenant = t
            UNION ALL SELECT matrix_room_id FROM messages WHERE tenant = t AND matrix_event_id <> ''
        ) s (room_id)
        WHERE room_id LIKE '!%'
    ON CONFLICT DO NOTHING;
    GET DIAGNOSTICS salas = ROW_COUNT;
    IF salas > 0 THEN
        frases := frases || format('%s sala(s) de Matrix se borran en Synapse', salas);
    END IF;

    IF cardinality(frases) = 0 THEN
        RETURN NULL;
    END IF;
    RETURN 'Rooms: ' || array_to_string(frases, '; ');
END $$;
