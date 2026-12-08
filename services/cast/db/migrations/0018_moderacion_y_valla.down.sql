-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve a las guardas de 0013 y 0017: la persona congelada vuelve a estar vallada
-- en todas sus denuncias y bloqueos, y la moderación vuelve a dar PST01 sobre lo
-- de alguien con la fuente retenida. Los cuerpos son los de esas migraciones, tal
-- cual.
CREATE OR REPLACE FUNCTION cast_private_row_guard() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE value jsonb; t text; o text; actor text;
BEGIN
 FOR value IN SELECT v FROM(VALUES(CASE WHEN TG_OP<>'INSERT' THEN to_jsonb(OLD) END),(CASE WHEN TG_OP<>'DELETE' THEN to_jsonb(NEW) END))x(v) WHERE v IS NOT NULL LOOP
  t:=value->>'tenant';o:=NULL;
  IF TG_TABLE_NAME='person_blocks' THEN
   FOR actor IN SELECT DISTINCT v FROM(VALUES(value->>'blocker_sub'),(value->>'blocked_sub'))actors(v) ORDER BY v LOOP
    PERFORM public.cast_private_subject_guard(actor);
   END LOOP;
  ELSE
   IF TG_TABLE_NAME IN('videos','stream_keys') THEN o:=value->>'owner_sub';
   ELSE
    SELECT owner_sub INTO o FROM public.videos WHERE tenant=t AND id=(value->>'video_id')::uuid;
   END IF;
   IF coalesce(o,'')<>'' THEN
    PERFORM public.cast_private_subject_lock(o);
    PERFORM public.sytue_private_storage_guard('public.cast_private_storage_states'::regclass,t,o);
   END IF;
   FOR actor IN SELECT DISTINCT v FROM(VALUES(value->>'author_sub'),(value->>'reporter_sub'),(value->>'user_id'))actors(v) WHERE coalesce(v,'')<>'' ORDER BY v LOOP
    PERFORM public.cast_private_subject_guard(actor);
   END LOOP;
  END IF;
 END LOOP;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;RETURN NEW;
END $$;
CREATE OR REPLACE FUNCTION cast_private_blocks_guard() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE value jsonb; actor text;
BEGIN
 IF TG_OP='DELETE' AND current_setting('app.merge',true)='on' THEN RETURN OLD; END IF;
 FOR value IN SELECT v FROM(VALUES(CASE WHEN TG_OP<>'INSERT' THEN to_jsonb(OLD) END),(CASE WHEN TG_OP<>'DELETE' THEN to_jsonb(NEW) END))x(v) WHERE v IS NOT NULL LOOP
  FOR actor IN SELECT DISTINCT v FROM(VALUES(value->>'blocker_sub'),(value->>'blocked_sub'))actors(v) ORDER BY v LOOP
   PERFORM public.cast_private_subject_guard(actor);
  END LOOP;
 END LOOP;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;
DROP FUNCTION IF EXISTS cast_private_moderacion_retenida(text,jsonb);
DROP FUNCTION IF EXISTS cast_private_moderacion_exacta(text,jsonb,jsonb);
DROP FUNCTION IF EXISTS cast_private_contribucion_guard(text,text[],text);
DROP FUNCTION IF EXISTS cast_private_contribucion_retenida(text,text[],text);
DROP FUNCTION IF EXISTS cast_private_block_id(text,text);
DROP POLICY IF EXISTS cast_private_snapshot_maintenance ON cast_private_storage_snapshot;
