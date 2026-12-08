-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LO COMPARTIDO NO SE VALLA (ADR 0091, decisión del dueño D7, fase 1).
--
-- Hasta aquí la guarda de la fuente retenida (0036) vallaba por PERSONA: con el
-- Drive de alguien fuera de legacy, cualquier escritura en sus ficheros, carpetas,
-- versiones, comparticiones, peticiones o procedencia daba PST01. Eso paraba a
-- quien colabora: la subida de Bob a la carpeta que Alicia le compartió va con el
-- contexto de Alicia (SharedUpload → createFileTx, `fileOwner = OwnerFrom(ctx)`), y
-- con Alicia en la bóveda fallaba. Lo compartido se quedaba de solo lectura para
-- todos sin que nadie lo hubiera pedido, y Alicia no podía ni dejar de compartirlo.
--
-- Ahora se valla por ELEMENTO. La regla es la de Bases (su 0036) —lo que no está
-- capturado en la época vigente no se valla— más la del padre: un elemento no
-- capturado pasa solo si su carpeta pasa, y uno capturado solo si está compartido,
-- él o alguna carpeta por encima, con un share vivo (sin revocar ni caducar; de
-- persona, de grupo o de enlace, y de lectura también: pedir edición escribe sobre
-- el recurso). La carpeta raíz no cuenta nunca como compartida: un share sobre ella
-- abriría la valla entera.
--
-- Esa regla se reduce a una sola pregunta, y así se implementa: ¿está compartido?
-- Por inducción desde arriba: la raíz no pasa nunca (o está capturada y no cuenta
-- como compartida, o no lo está y su padre es NULL, que cuenta como vallado); y si
-- el padre p pasa exactamente cuando está compartido, un hijo capturado pasa si
-- está compartido, y uno sin capturar si p pasa o él está compartido, que es lo
-- mismo porque estar compartido se hereda hacia abajo. Así que la instantánea no
-- decide nada aquí y no se mira: un elemento pasa exactamente cuando él o alguna
-- carpeta por encima tiene un share vivo. Lo que Bob subió mientras la carpeta
-- estaba compartida vuelve a vallarse con ella cuando Alicia la deja de compartir:
-- su carpeta ya no pasa. Un padre que no existe (NULL o ya borrado en una cascada)
-- cuenta como vallado: falla cerrado.
--
-- Lo que no cambia:
--   · El orden y los cerrojos. Lo primero es el FOR SHARE de la fila de estado, que
--     serializa con el FOR UPDATE del comienzo, como en Bases. Sin estado, en legacy
--     o en building se delega en drive_private_storage_legacy_guard (0038 →
--     sytue_private_storage_guard), que crea la fila que falta para que una
--     transacción REPEATABLE READ con una instantánea vieja aborte (40001), y lanza
--     PST01 si no es legacy.
--   · Con app.merge='on' (fusión de organizaciones, baja de la cuenta, purga) los
--     cuerpos son exactamente los de 0036, incluida la guarda por `sujeto`: una
--     fusión no puede mover de organización un fichero capturado y compartido
--     mientras su estado se queda en la vieja.
--   · La cascada no se exime (pg_trigger_depth): un hijo capturado cuyo padre ya no
--     se ve sigue fallando cerrado.
--   · favorites sigue con su disparador de 0046; su rama aquí se conserva porque
--     0046.down la vuelve a enganchar.
--
-- Dos cambios que solo QUITAN acceso pasan siempre, porque nunca añaden datos:
-- revocar un share (UPDATE que solo pone revoked_at) y borrar una petición de
-- edición (rechazarla, o la que quedó colgando tras revocar). Así se puede dejar
-- de compartir también lo que ya no pasaría: un share sobre la raíz, uno caducado.
--
-- No cambia ningún dato ni ninguna instantánea.

-- La guarda tiene que leer shares en cualquier contexto (el GC de mantenimiento no
-- fija app.tenant), como ya lee files y folders (0009). Solo lectura.
CREATE POLICY shares_private_storage_maintenance ON shares FOR SELECT
    USING (current_setting('app.maintenance', true) = 'on');

-- ¿Está compartido `r` (fichero o carpeta), él o alguna carpeta por encima? Sube
-- por las claves primarias (files.folder_id, folders.parent_id) sin contar la
-- raíz, con un tope de 256 niveles: lo que quede por encima del tope no se mira, y
-- si el share estaba ahí cuenta como no compartido (falla cerrado). El predicado
-- del share es el de recipientPred (store.go): ni revocado ni caducado.
-- SECURITY INVOKER: no concede nada; el contexto de mantenimiento es local a la
-- función y solo devuelve un booleano.
CREATE FUNCTION drive_private_compartido(t text, r uuid) RETURNS boolean
LANGUAGE sql SET search_path = pg_catalog, public SET app.maintenance = 'on' AS $$
    WITH RECURSIVE cadena(id, padre, nivel) AS (
        SELECT f.id, f.folder_id, 1 FROM public.files f WHERE f.tenant = t AND f.id = r
        UNION ALL
        SELECT d.id, d.parent_id, 1 FROM public.folders d WHERE d.tenant = t AND d.id = r AND NOT d.is_root
        UNION ALL
        SELECT d.id, d.parent_id, c.nivel + 1
          FROM cadena c JOIN public.folders d ON d.tenant = t AND d.id = c.padre
         WHERE NOT d.is_root AND c.nivel < 256
    )
    SELECT EXISTS (
        SELECT 1 FROM cadena c
         WHERE EXISTS (SELECT 1 FROM public.shares s
                        WHERE s.tenant = t AND s.file_id = c.id AND s.revoked_at IS NULL
                          AND (s.expires_at IS NULL OR s.expires_at > now()))
            OR EXISTS (SELECT 1 FROM public.shares s
                        WHERE s.tenant = t AND s.folder_id = c.id AND s.revoked_at IS NULL
                          AND (s.expires_at IS NULL OR s.expires_at > now())))
$$;

-- Lo mismo, por conjuntos y hacia abajo: los ficheros y carpetas personales de `o`
-- que están compartidos (él o una carpeta por encima), bajando desde sus shares
-- vivos, sin la raíz y con el mismo tope. Es la definición que usa «Lo que sigue en
-- el servidor» y la que usará la fase 2 para no capturar lo compartido; una prueba
-- de integración la compara fila a fila con drive_private_compartido.
-- Corre con la RLS de quien llama (sin app.maintenance): la persona solo ve lo suyo.
CREATE FUNCTION drive_private_compartidos(t text, o text) RETURNS TABLE(kind text, id uuid)
LANGUAGE sql STABLE SET search_path = pg_catalog, public AS $$
    WITH RECURSIVE baja(id, nivel) AS (
        SELECT d.id, 1
          FROM public.folders d
         WHERE d.tenant = t AND d.owner_sub = o AND d.team_drive_id IS NULL AND d.channel_id IS NULL
           AND NOT d.is_root
           AND EXISTS (SELECT 1 FROM public.shares s
                        WHERE s.tenant = t AND s.folder_id = d.id AND s.revoked_at IS NULL
                          AND (s.expires_at IS NULL OR s.expires_at > now()))
        UNION ALL
        SELECT d.id, b.nivel + 1
          FROM baja b JOIN public.folders d ON d.tenant = t AND d.parent_id = b.id
         WHERE NOT d.is_root AND b.nivel < 256
    )
    SELECT 'folder'::text, b.id FROM baja b
     GROUP BY b.id
    UNION
    SELECT 'file'::text, f.id
      FROM public.files f
     WHERE f.tenant = t AND f.owner_sub = o AND f.team_drive_id IS NULL AND f.channel_id IS NULL
       AND (EXISTS (SELECT 1 FROM baja b WHERE b.id = f.folder_id AND b.nivel < 256)
         OR EXISTS (SELECT 1 FROM public.shares s
                     WHERE s.tenant = t AND s.file_id = f.id AND s.revoked_at IS NULL
                       AND (s.expires_at IS NULL OR s.expires_at > now())))
$$;

-- La guarda de UN elemento personal de `o`. `r` es el elemento tal como está en la
-- tabla (UPDATE/DELETE, o el recurso de una versión, un share, una petición o una
-- procedencia); para un alta, o para el destino de un movimiento, `r` es NULL y se
-- mira `padre`. Pasa sin más solo con el estado en frozen o private y el elemento
-- compartido; en cualquier otro caso decide la guarda común.
CREATE FUNCTION drive_private_storage_item_guard(t text, o text, r uuid, padre uuid) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog, public SET app.maintenance = 'on' AS $$
DECLARE v_mode text;
BEGIN
    IF o IS NULL OR o = '' THEN RETURN; END IF;
    -- Primero el cerrojo: espera a un comienzo en curso y luego lee su resultado.
    SELECT s.mode INTO v_mode FROM public.drive_private_storage_states s
     WHERE s.tenant = t AND s.owner_sub = o FOR SHARE;
    IF v_mode IN ('frozen', 'private') THEN
        IF public.drive_private_compartido(t, coalesce(r, padre)) THEN
            RETURN;
        END IF;
    END IF;
    PERFORM public.drive_private_storage_legacy_guard(t, o);
END;
$$;

-- El dueño personal del recurso decide; con app.merge, el cuerpo de 0036.
CREATE OR REPLACE FUNCTION drive_private_storage_resource_guard(t text,resource uuid) RETURNS void LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE target record;
BEGIN
    SELECT tenant,owner_sub,team_drive_id,channel_id INTO target FROM public.files WHERE tenant=t AND id=resource;
    IF NOT FOUND THEN
        SELECT tenant,owner_sub,team_drive_id,channel_id INTO target FROM public.folders WHERE tenant=t AND id=resource;
    END IF;
    IF FOUND AND target.team_drive_id IS NULL AND target.channel_id IS NULL THEN
        IF coalesce(current_setting('app.merge',true),'')='on' THEN
            PERFORM public.drive_private_storage_legacy_guard(target.tenant,target.owner_sub);
        ELSE
            PERFORM public.drive_private_storage_item_guard(target.tenant,target.owner_sub,resource,NULL);
        END IF;
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION drive_private_storage_row_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE row_value jsonb; which_row integer; first_row integer;
        viejo jsonb; nuevo jsonb; columna_padre text; personal_viejo boolean; personal_nuevo boolean;
BEGIN
    IF coalesce(current_setting('app.merge',true),'')='on' THEN
        -- El cuerpo de 0036, sin cambios.
        first_row := CASE WHEN TG_OP='UPDATE' THEN 0 ELSE 1 END;
        FOR which_row IN first_row..1 LOOP
            row_value := CASE WHEN which_row=0 OR TG_OP='DELETE' THEN to_jsonb(OLD) ELSE to_jsonb(NEW) END;
            CASE TG_TABLE_NAME
            WHEN 'files','folders' THEN
                IF row_value->>'team_drive_id' IS NULL AND row_value->>'channel_id' IS NULL THEN
                    PERFORM public.drive_private_storage_legacy_guard(row_value->>'tenant',row_value->>'owner_sub');
                END IF;
            WHEN 'favorites' THEN
                IF NOT (TG_OP='DELETE' AND pg_trigger_depth()>1) THEN
                    PERFORM public.drive_private_storage_legacy_guard(row_value->>'tenant',row_value->>'subject');
                END IF;
            WHEN 'drive_peticiones_edicion' THEN
                IF TG_OP<>'DELETE' THEN
                    PERFORM public.drive_private_storage_legacy_guard(row_value->>'tenant',row_value->>'sujeto');
                END IF;
                PERFORM public.drive_private_storage_resource_guard(row_value->>'tenant',(row_value->>'recurso')::uuid);
            ELSE
                IF row_value->>'file_id' IS NOT NULL THEN
                    PERFORM public.drive_private_storage_resource_guard(row_value->>'tenant',(row_value->>'file_id')::uuid);
                END IF;
                IF row_value->>'folder_id' IS NOT NULL THEN
                    PERFORM public.drive_private_storage_resource_guard(row_value->>'tenant',(row_value->>'folder_id')::uuid);
                END IF;
            END CASE;
        END LOOP;
        IF TG_OP='DELETE' THEN RETURN OLD; END IF;
        RETURN NEW;
    END IF;

    IF TG_OP<>'INSERT' THEN viejo := to_jsonb(OLD); END IF;
    IF TG_OP<>'DELETE' THEN nuevo := to_jsonb(NEW); END IF;

    -- Quitar acceso nunca añade datos: revocar un share y rechazar (borrar) una
    -- petición de edición pasan siempre.
    IF TG_TABLE_NAME='shares' AND TG_OP='UPDATE' AND viejo->>'revoked_at' IS NULL AND nuevo->>'revoked_at' IS NOT NULL
       AND nuevo-'revoked_at' = viejo-'revoked_at' THEN
        RETURN NEW;
    END IF;
    IF TG_TABLE_NAME='drive_peticiones_edicion' AND TG_OP='DELETE' THEN
        RETURN OLD;
    END IF;

    CASE TG_TABLE_NAME
    WHEN 'files','folders' THEN
        columna_padre := CASE TG_TABLE_NAME WHEN 'files' THEN 'folder_id' ELSE 'parent_id' END;
        personal_viejo := viejo IS NOT NULL AND viejo->>'team_drive_id' IS NULL AND viejo->>'channel_id' IS NULL;
        personal_nuevo := nuevo IS NOT NULL AND nuevo->>'team_drive_id' IS NULL AND nuevo->>'channel_id' IS NULL;
        -- La fila tal como está, con su dueño de antes. El WITH RECURSIVE de la
        -- guarda la ve aún en OLD: de un UPDATE solo tiene sentido mirar aparte el
        -- padre nuevo.
        IF personal_viejo THEN
            PERFORM public.drive_private_storage_item_guard(viejo->>'tenant',viejo->>'owner_sub',(viejo->>'id')::uuid,NULL);
        END IF;
        -- Dónde cae la fila nueva: el padre de un alta, o el nuevo si cambia el
        -- padre, el dueño, la organización o el ámbito. Un padre NULL es vallado.
        IF personal_nuevo AND (NOT personal_viejo
            OR nuevo->columna_padre IS DISTINCT FROM viejo->columna_padre
            OR nuevo->'owner_sub' IS DISTINCT FROM viejo->'owner_sub'
            OR nuevo->'tenant' IS DISTINCT FROM viejo->'tenant') THEN
            PERFORM public.drive_private_storage_item_guard(nuevo->>'tenant',nuevo->>'owner_sub',NULL,(nuevo->>columna_padre)::uuid);
        END IF;
    WHEN 'favorites' THEN
        -- Muerta desde 0046 (favorites tiene su propio disparador), pero 0046.down
        -- vuelve a enganchar esta función: se conserva igual que en 0036.
        FOR row_value IN SELECT v FROM (VALUES (viejo), (nuevo)) x(v) WHERE v IS NOT NULL LOOP
            IF NOT (TG_OP='DELETE' AND pg_trigger_depth()>1) THEN
                PERFORM public.drive_private_storage_legacy_guard(row_value->>'tenant',row_value->>'subject');
            END IF;
        END LOOP;
    WHEN 'drive_peticiones_edicion' THEN
        -- Sin la guarda por `sujeto`: quien está en la bóveda puede pedir editar lo
        -- que le comparten. Decide el recurso.
        FOR row_value IN SELECT v FROM (VALUES (viejo), (nuevo)) x(v) WHERE v IS NOT NULL LOOP
            PERFORM public.drive_private_storage_resource_guard(row_value->>'tenant',(row_value->>'recurso')::uuid);
        END LOOP;
    ELSE
        -- Versiones, shares y procedencia: decide su fichero o su carpeta.
        FOR row_value IN SELECT v FROM (VALUES (viejo), (nuevo)) x(v) WHERE v IS NOT NULL LOOP
            IF row_value->>'file_id' IS NOT NULL THEN
                PERFORM public.drive_private_storage_resource_guard(row_value->>'tenant',(row_value->>'file_id')::uuid);
            END IF;
            IF row_value->>'folder_id' IS NOT NULL THEN
                PERFORM public.drive_private_storage_resource_guard(row_value->>'tenant',(row_value->>'folder_id')::uuid);
            END IF;
        END LOOP;
    END CASE;
    IF TG_OP='DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$;
