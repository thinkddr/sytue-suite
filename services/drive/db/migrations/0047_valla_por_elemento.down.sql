-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve a la valla por persona de 0036: con el Drive fuera de legacy, lo
-- compartido vuelve a quedarse de solo lectura y revocar vuelve a dar PST01.
-- Primero los cuerpos exactos de 0036 (ya no llaman a nada de 0047) y después
-- fuera lo nuevo.
CREATE OR REPLACE FUNCTION drive_private_storage_resource_guard(t text,resource uuid) RETURNS void LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE target record;
BEGIN
    SELECT tenant,owner_sub,team_drive_id,channel_id INTO target FROM public.files WHERE tenant=t AND id=resource;
    IF NOT FOUND THEN
        SELECT tenant,owner_sub,team_drive_id,channel_id INTO target FROM public.folders WHERE tenant=t AND id=resource;
    END IF;
    IF FOUND AND target.team_drive_id IS NULL AND target.channel_id IS NULL THEN
        PERFORM public.drive_private_storage_legacy_guard(target.tenant,target.owner_sub);
    END IF;
END;
$$;
CREATE OR REPLACE FUNCTION drive_private_storage_row_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE row_value jsonb; which_row integer; first_row integer;
BEGIN
    first_row := CASE WHEN TG_OP='UPDATE' THEN 0 ELSE 1 END;
    FOR which_row IN first_row..1 LOOP
        row_value := CASE WHEN which_row=0 OR TG_OP='DELETE' THEN to_jsonb(OLD) ELSE to_jsonb(NEW) END;
        CASE TG_TABLE_NAME
        WHEN 'files','folders' THEN
            IF row_value->>'team_drive_id' IS NULL AND row_value->>'channel_id' IS NULL THEN
                PERFORM public.drive_private_storage_legacy_guard(row_value->>'tenant',row_value->>'owner_sub');
            END IF;
        WHEN 'favorites' THEN
            -- A foreign parent's legitimate cascade must not be held hostage by
            -- a personal favorite. Begin already preserved that relationship.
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
END;
$$;
DROP FUNCTION IF EXISTS drive_private_storage_item_guard(text,text,uuid,uuid);
DROP FUNCTION IF EXISTS drive_private_compartidos(text,text);
DROP FUNCTION IF EXISTS drive_private_compartido(text,uuid);
DROP POLICY IF EXISTS shares_private_storage_maintenance ON shares;
