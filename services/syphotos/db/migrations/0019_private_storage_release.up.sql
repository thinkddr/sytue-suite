-- SPDX-License-Identifier: Apache-2.0
-- «Soltar la fuente» (ADR 0086) en Photos: la única vuelta de una fuente
-- frozen/private a legacy, por sytue_private_storage_release, con su auditoría en
-- `releases`. Cambia el disparador v1 de la fila de estado por el v2 (mismo nombre).
-- Hasta ahora una cuenta de Photos congelada no podía escribir por la API ni volver
-- atrás; las apps dejan Matrix salvo Rooms (2026-12-06), y quien soltó vuelve a los
-- datos del servidor de antes de congelar. Lo escrito en Matrix se pierde.
-- sytue:private-storage-release-v1
SELECT sytue_private_storage_release_install('public.photos_private_storage_states'::regclass);

-- Lo que se lleva la suelta además del estado: lo que solo servía al planificador de
-- la importación a Matrix, y solo de la época que se suelta.
--
--   photos_private_storage_preflights (0015): una fila por época con el billete
--   (CAS) del preflight, el hash y los recuentos del inventario y, una vez aceptado,
--   la sala y el evento de Matrix donde está el plan cifrado (plan_room_id,
--   plan_event_id). Es lo que contesta GET /private-storage/plan y lo que Begin
--   exige para congelar. Si sobreviviera, la fuente quedaría en legacy con un plan
--   aceptado que apunta a una sala abandonada: una app nativa vieja lo toma por una
--   importación a medias (PlannedSource.SnapshotEpoch) e intenta congelar otra vez
--   con esa época justo después de soltar, y AcceptPlan rechaza cualquier plan nuevo
--   mientras exista.
--
--   photos_private_storage_preflight_inventory (0016): el compromiso fila a fila de
--   ese plan —tipo, id, tamaño, sha256, la clave de cada variante en S3 y el JSON de
--   cada media, hasta 8 KiB— que el planificador pagina para montar la importación.
--   Sin el plan no prueba nada y es un dato personal sin propósito.
--
-- No se toca photos_private_storage_snapshot: es la fuente retenida común
-- (private_storage_v1) que conservan al soltar los otros nueve servicios, y sin época
-- en la fila de estado ya no se sirve. Tampoco los preflights de otras épocas,
-- abandonados antes de aceptarse: no enrutan nada (el plan aceptado es uno por
-- persona, el de la época que congeló) y la llave de la suelta solo autoriza esta.
--
-- Las dos tablas son inmutables (0015-0017) y lo siguen siendo para mantenimiento,
-- fusión y purga. La única excepción va atada a la llave de la propia suelta:
-- app.private_storage_release solo vale sytue_private_storage_release_key(...)
-- mientras sytue_private_storage_release actualiza la fila de estado, y además la
-- fila tiene que estar ya en legacy con esa época al final de `releases`.
CREATE FUNCTION photos_private_preflight_released(t text,o text,e uuid) RETURNS boolean
 LANGUAGE sql STABLE SET search_path=pg_catalog,public AS $$
 SELECT coalesce(current_setting('app.private_storage_release',true),'')=
   public.sytue_private_storage_release_key('photos_private_storage_states',t,o,e)
  AND EXISTS(SELECT 1 FROM public.photos_private_storage_states s
   WHERE s.tenant=t AND s.owner_sub=o AND s.mode='legacy' AND s.releases->-1->>'epoch'=e::text)
$$;

CREATE FUNCTION photos_private_preflight_inventory_retained() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
BEGIN
 IF TG_OP='DELETE' AND public.photos_private_preflight_released(OLD.tenant,OLD.owner_sub,OLD.epoch) THEN
  RETURN OLD;
 END IF;
 RAISE EXCEPTION USING ERRCODE='PST01',MESSAGE='private_storage_source_immutable';
END;
$$;
CREATE OR REPLACE TRIGGER photos_private_preflight_inventory_immutable BEFORE UPDATE OR DELETE ON photos_private_storage_preflight_inventory
 FOR EACH ROW EXECUTE FUNCTION photos_private_preflight_inventory_retained();

-- La de 0017, con la excepción delante. El resto, sin cambios.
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

-- En la misma sentencia que la suelta: un AFTER de fila corre al final del UPDATE de
-- sytue_private_storage_release, con su llave aún puesta y el estado ya en legacy. Va
-- en SQL y no en el servicio para que ningún camino suelte sin llevárselo. Corre con
-- el contexto de dueño de la suelta (app.tenant, app.owner_sub): la RLS de las dos
-- tablas es por dueño. ALWAYS, como los guardianes de la fila de estado.
CREATE FUNCTION photos_private_release_preflight() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
BEGIN
 DELETE FROM public.photos_private_storage_preflight_inventory WHERE tenant=OLD.tenant AND owner_sub=OLD.owner_sub AND epoch=OLD.epoch;
 DELETE FROM public.photos_private_storage_preflights WHERE tenant=OLD.tenant AND owner_sub=OLD.owner_sub AND epoch=OLD.epoch;
 RETURN NULL;
END;
$$;
CREATE TRIGGER photos_private_release_preflight AFTER UPDATE ON photos_private_storage_states
 FOR EACH ROW WHEN (OLD.mode IN ('frozen','private') AND NEW.mode='legacy')
 EXECUTE FUNCTION photos_private_release_preflight();
ALTER TABLE photos_private_storage_states ENABLE ALWAYS TRIGGER photos_private_release_preflight;
