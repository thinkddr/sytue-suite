-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LAS SALAS DE ÁMBITO LIGADO, TAMBIÉN (arregla la mig 0086).
-- pg.PurgarTenant llama al gancho con `app.merge` encendido, y las tablas de
-- ámbito ligado (mig 0069: los borradores y las salas del almacenamiento privado)
-- tienen una política RESTRICTIVA que lo esconde todo mientras la fusión está
-- encendida. El gancho de la 0086 no veía ninguna de esas filas: anotaba las salas
-- de los canales y dejaba en Synapse las de los borradores y las de los datos
-- privados de cada persona. Lo destapó TestPurgaPorServicio/rooms: la orden solo
-- llevaba la sala del canal.
--
-- Esas tres tablas se leen con la fusión apagada, por la política del tenant
-- (`app.tenant` ya es el purgado: pg.PurgarTenant lo fija antes del gancho), igual
-- que pg.PurgarTenant las borra; y se vuelve a encender antes de escribir la orden.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    politicas integer := 0;
    salas     integer := 0;
    frases    text[]  := '{}';
    ligadas   text[]  := '{}';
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
            UNION ALL SELECT room_id FROM matrix_call_epochs WHERE tenant = t
            UNION ALL SELECT room_id FROM matrix_resource_routes WHERE tenant = t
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
