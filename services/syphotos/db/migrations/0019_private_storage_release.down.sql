-- SPDX-License-Identifier: Apache-2.0
-- Vuelta al disparador v1 y a la inmutabilidad completa del plan y su inventario. Una
-- fuente soltada es legacy y vale para v1; lo que se llevó la suelta no vuelve.
DROP TRIGGER IF EXISTS photos_private_release_preflight ON photos_private_storage_states;
DROP FUNCTION IF EXISTS photos_private_release_preflight();
CREATE OR REPLACE FUNCTION photos_private_preflight_scope_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' OR (to_jsonb(NEW)-'plan_room_id'-'plan_event_id') IS DISTINCT FROM (to_jsonb(OLD)-'plan_room_id'-'plan_event_id')
 OR (OLD.plan_event_id IS NOT NULL AND (NEW.plan_room_id,NEW.plan_event_id) IS DISTINCT FROM (OLD.plan_room_id,OLD.plan_event_id)) THEN
  RAISE EXCEPTION 'Photos preflight scope and accepted routing are retained' USING ERRCODE='PST01';
 END IF;
 RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER photos_private_preflight_inventory_immutable BEFORE UPDATE OR DELETE ON photos_private_storage_preflight_inventory
 FOR EACH ROW EXECUTE FUNCTION sytue_private_storage_snapshot_immutable();
DROP FUNCTION IF EXISTS photos_private_preflight_inventory_retained();
DROP FUNCTION IF EXISTS photos_private_preflight_released(text,text,uuid);
SELECT sytue_private_storage_release_uninstall('public.photos_private_storage_states'::regclass);
DROP FUNCTION IF EXISTS sytue_private_storage_release_uninstall(regclass);
DROP FUNCTION IF EXISTS sytue_private_storage_release_install(regclass);
DROP FUNCTION IF EXISTS sytue_private_storage_release(regclass,text,text,uuid,timestamptz,text[]);
DROP FUNCTION IF EXISTS sytue_private_storage_state_scope_guard_v2();
DROP FUNCTION IF EXISTS sytue_private_storage_release_key(text,text,text,uuid);
