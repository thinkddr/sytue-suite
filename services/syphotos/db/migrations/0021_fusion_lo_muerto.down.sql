-- SPDX-License-Identifier: Apache-2.0
-- Vuelve a los guardianes de la 0019, al guardián v1 de la captura y quita las
-- reglas de «lo muerto no bloquea». Lo que la fusión ya borró no vuelve: eran
-- copias que nadie podía leer.
CREATE OR REPLACE FUNCTION photos_private_preflight_inventory_retained() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
BEGIN
 IF TG_OP='DELETE' AND public.photos_private_preflight_released(OLD.tenant,OLD.owner_sub,OLD.epoch) THEN
  RETURN OLD;
 END IF;
 RAISE EXCEPTION USING ERRCODE='PST01',MESSAGE='private_storage_source_immutable';
END;
$$;
CREATE OR REPLACE FUNCTION photos_private_preflight_scope_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' AND public.photos_private_preflight_released(OLD.tenant,OLD.owner_sub,OLD.epoch) THEN
  RETURN OLD;
 END IF;
 IF TG_OP='DELETE' OR (to_jsonb(NEW)-'plan_room_id'-'plan_event_id') IS DISTINCT FROM (to_jsonb(OLD)-'plan_room_id'-'plan_event_id')
 OR (OLD.plan_event_id IS NOT NULL AND (NEW.plan_room_id,NEW.plan_event_id) IS DISTINCT FROM (OLD.plan_room_id,OLD.plan_event_id)) THEN
  RAISE EXCEPTION 'Photos preflight scope and accepted routing are retained' USING ERRCODE='PST01';
 END IF;
 RETURN NEW;
END $$;
SELECT sytue_merge_dead_uninstall('public.photos_private_storage_snapshot'::regclass);
SELECT sytue_merge_dead_uninstall('public.photos_private_storage_preflights'::regclass);
SELECT sytue_merge_dead_uninstall('public.photos_private_storage_preflight_inventory'::regclass);
DROP FUNCTION IF EXISTS photos_private_preflight_alive(text,text,uuid);
-- sytue:private-storage-merge-purge-down-v1
