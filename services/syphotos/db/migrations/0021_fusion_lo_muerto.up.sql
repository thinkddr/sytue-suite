-- SPDX-License-Identifier: Apache-2.0
-- «Lo muerto no bloquea» (decisión D2 del dueño, tanda 2; enmienda de la ADR 0091).
-- Las capturas de una época que ya no es la vigente —las que deja soltar la fuente—
-- dejan de bloquear la fusión y el renombrado de la organización, y la fusión las
-- borra del origen en la misma transacción en la que mueve el servicio, con la
-- admisión del origen cerrada (platform/pkg/pg/private_storage_merge_purge_v1.sql).
--
-- En Photos son tres tablas, todas ligadas al ámbito (0017):
--   photos_private_storage_snapshot: la captura común. Muerta si su época no es la
--   vigente en building/frozen/private, como en los demás productos.
--   photos_private_storage_preflights y su inventario (0015, 0016): el billete del
--   preflight y el compromiso fila a fila del plan de importación. Soltar ya borra
--   los de la época soltada (0019). Lo que queda son preflights de otras épocas,
--   abandonados ANTES de aceptarse: no enrutan nada.
--
-- EL PLAN ACEPTADO CUENTA COMO VIVO aunque la fuente siga en legacy. Es lo que
-- contesta GET /private-storage/plan, lo que Begin exige para congelar y lo que
-- impide aceptar otro: una app lo toma por una importación a medias. Y, en la
-- duda, todo preflight cuyo dueño no esté en legacy también cuenta como vivo: su
-- guardián de escritura (photos_private_preflight_guard) no deja tocarlo, y la
-- fuente fuera de legacy ya bloquea la fusión por sí misma.
--
-- El inventario cuelga del preflight por FK: se borra primero (rango 1), después
-- el preflight (rango 2) y la captura (rango 3).
CREATE FUNCTION photos_private_preflight_alive(t text,o text,e uuid) RETURNS boolean
 LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
DECLARE modo text; aceptado boolean;
BEGIN
 SELECT s.mode INTO modo FROM public.photos_private_storage_states s WHERE s.tenant=t AND s.owner_sub=o;
 IF modo IS DISTINCT FROM 'legacy' THEN RETURN true; END IF;
 SELECT p.plan_event_id IS NOT NULL INTO aceptado FROM public.photos_private_storage_preflights p
  WHERE p.tenant=t AND p.owner_sub=o AND p.epoch=e;
 RETURN coalesce(aceptado,true);
END;
$$;
-- sytue:private-storage-merge-purge-v1
SELECT sytue_merge_dead_install('public.photos_private_storage_preflight_inventory'::regclass,'public.photos_private_storage_states'::regclass,'captura',NULL,1,'photos_private_preflight_alive');
SELECT sytue_merge_dead_install('public.photos_private_storage_preflights'::regclass,'public.photos_private_storage_states'::regclass,'captura',NULL,2,'photos_private_preflight_alive');
SELECT sytue_merge_dead_install('public.photos_private_storage_snapshot'::regclass,'public.photos_private_storage_states'::regclass,'captura',NULL,3);

-- Los guardianes propios del preflight y del inventario (0019), con la excepción de
-- la purga delante: la misma que el guardián v2 de las capturas (la de una fusión o
-- la de quien no vuelve, sytue_dead_purge_open), comprobada en la fila
-- (sytue_merge_row_dead) y no solo en la política. El resto, sin cambios.
CREATE OR REPLACE FUNCTION photos_private_preflight_inventory_retained() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
BEGIN
 IF TG_OP='DELETE' AND public.sytue_dead_purge_open(TG_RELID::regclass,OLD.tenant,OLD.owner_sub) THEN
  IF public.sytue_merge_row_dead(TG_RELID::regclass,OLD.tenant,OLD.owner_sub,OLD.epoch,NULL) THEN
   RETURN OLD;
  END IF;
 END IF;
 IF TG_OP='DELETE' AND public.photos_private_preflight_released(OLD.tenant,OLD.owner_sub,OLD.epoch) THEN
  RETURN OLD;
 END IF;
 RAISE EXCEPTION USING ERRCODE='PST01',MESSAGE='private_storage_source_immutable';
END;
$$;
CREATE OR REPLACE FUNCTION photos_private_preflight_scope_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' AND public.sytue_dead_purge_open(TG_RELID::regclass,OLD.tenant,OLD.owner_sub) THEN
  IF public.sytue_merge_row_dead(TG_RELID::regclass,OLD.tenant,OLD.owner_sub,OLD.epoch,NULL) THEN
   RETURN OLD;
  END IF;
 END IF;
 IF TG_OP='DELETE' AND public.photos_private_preflight_released(OLD.tenant,OLD.owner_sub,OLD.epoch) THEN
  RETURN OLD;
 END IF;
 IF TG_OP='DELETE' OR (to_jsonb(NEW)-'plan_room_id'-'plan_event_id') IS DISTINCT FROM (to_jsonb(OLD)-'plan_room_id'-'plan_event_id')
 OR (OLD.plan_event_id IS NOT NULL AND (NEW.plan_room_id,NEW.plan_event_id) IS DISTINCT FROM (OLD.plan_room_id,OLD.plan_event_id)) THEN
  RAISE EXCEPTION 'Photos preflight scope and accepted routing are retained' USING ERRCODE='PST01';
 END IF;
 RETURN NEW;
END $$;
