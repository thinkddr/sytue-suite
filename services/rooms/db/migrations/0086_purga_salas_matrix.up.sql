-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LAS SALAS DE MATRIX DE UN TENANT PURGADO (ADR 0054, enmienda del 2026-12-04).
-- La purga de Sytue ID borra las filas de Rooms, y con ellas lo único que decía
-- qué salas de Synapse eran de la organización: las de sus canales, los
-- borradores, las llamadas, el almacenamiento privado de cada persona y producto
-- y las sesiones de recurso. Las salas se quedaban en Synapse para siempre, con
-- su historia cifrada y sus alias deterministas (`#drafts_<tenant>_<sujeto>`),
-- que una organización nueva con el mismo slug volvería a abrir.
--
-- El gancho anota cada sala en la orden como `matrix-room:<id>`, ANTES de que se
-- borren las filas que las nombran, y el trabajador de purga de Rooms las borra
-- en Synapse (matrix.AlmacenDePurga). Lo de la mig 0084, la confianza que otras
-- organizaciones daban a la purgada, sigue igual.
--
-- Las cuentas de Matrix no se tocan: son de la persona, no de la organización.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    politicas integer := 0;
    salas     integer := 0;
    frases    text[]  := '{}';
BEGIN
    -- Solo dentro de una purga (como el gancho de la fusión, mig 0083).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;

    UPDATE politica_contacto_externo
        SET confianza = array_remove(confianza, t)
        WHERE tenant <> t AND t = ANY (confianza);
    GET DIAGNOSTICS politicas = ROW_COUNT;
    IF politicas > 0 THEN
        frases := frases || format('retirada de la lista de confianza de %s organización(es)', politicas);
    END IF;

    -- La orden se abre aunque no haya salas: pg.PurgarTenant la abre igual en
    -- toda base con cola, y las claves la necesitan antes (clave foránea). Los
    -- mensajes nativos llevan la sala de su canal; se miran también por si un
    -- canal cambió de sala y su fila ya no nombra la vieja.
    INSERT INTO platform_tenant_purges (slug) VALUES (t) ON CONFLICT (slug) DO NOTHING;
    INSERT INTO platform_tenant_purge_keys (slug, key)
        SELECT DISTINCT t, 'matrix-room:' || room_id FROM (
            SELECT room_id FROM matrix_channel_rooms WHERE tenant = t
            UNION ALL SELECT room_id FROM matrix_draft_rooms WHERE tenant = t
            UNION ALL SELECT room_id FROM matrix_storage_rooms WHERE tenant = t
            UNION ALL SELECT room_id FROM matrix_storage_isolated_rooms WHERE tenant = t
            UNION ALL SELECT room_id FROM matrix_call_epochs WHERE tenant = t
            UNION ALL SELECT room_id FROM matrix_resource_routes WHERE tenant = t
            UNION ALL SELECT matrix_room_id FROM messages WHERE tenant = t AND matrix_event_id <> ''
        ) s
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

COMMENT ON FUNCTION platform_tenant_purge_prepare(text) IS
    'Gancho de la purga de tenant: quita el slug purgado de la confianza de las demás organizaciones y anota sus salas de Matrix para borrarlas en Synapse. Lo llama pg.PurgarTenant.';
