-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LA MODERACIÓN CRUZA LA VALLA, Y DENUNCIAR O BLOQUEAR YA NO SE RECHAZA (D8, ADR 0091).
--
-- La guarda de la fuente retenida (0013) vallaba a una PERSONA, no a una fila: en
-- cuanto alguien empezaba la bóveda de Cast en una organización, cualquier
-- denuncia suya y cualquier bloqueo en el que apareciera —en todas las
-- organizaciones— daba PST01 (409 private_storage_frozen). Así una persona
-- congelada no podía denunciar ni protegerse bloqueando, y nadie podía bloquearla.
-- Y la moderación tampoco podía retirar ni borrar lo suyo.
--
-- Dos cambios:
--
-- 1. Lo que no se llevó la bóveda no se valla (la regla de Bases). Las
--    contribuciones globales —el bloqueo y la denuncia de quien denuncia— pasan
--    por cast_private_contribucion_guard, que solo lanza PST01 si la fila está en
--    la instantánea de la época vigente de esa persona, o si su captura está a
--    medias. Lo retenido sigue vallado hasta soltar. La autora de un comentario y
--    la persona de un vídeo siguen con la guarda de 0013: comentar o entrar en un
--    vídeo ajeno estando congelada no es lo que decidió D8.
--
-- 2. La moderación cruza la valla con su propia variable, `app.cast_moderacion`, y
--    no con `app.merge`, que abre las políticas de fusión de todas las
--    organizaciones. Solo vale para un UPDATE que sea EXACTAMENTE de moderación:
--    bajar la visibilidad de un vídeo, marcar `deleted_at` en un comentario o un
--    mensaje, o resolver una denuncia abierta. Cuando lo que se tocó era de
--    alguien con la fuente retenida, la guarda deja `app.cast_moderacion_valla`
--    puesta para que la auditoría lo diga (`fuente_retenida`). Lo vivo manda al
--    soltar; la instantánea guarda la copia de antes, que solo ve su dueña. Borrar
--    un vídeo sigue cerrado: purgaría medios que la instantánea referencia.
--    video_conversions también usa esta guarda (0016) y no tiene exención.

-- La guarda lee la instantánea de cualquier persona y organización, como ya lee
-- sus estados (cast_private_state_maintenance). Solo lectura.
CREATE POLICY cast_private_snapshot_maintenance ON cast_private_storage_snapshot FOR SELECT
 USING(current_setting('app.maintenance',true)='on');

-- El identificador de un bloqueo en la instantánea: compositeID de
-- apps/nucleo/cast/model (longitud en bytes, dos puntos, valor; las dos personas).
CREATE FUNCTION cast_private_block_id(b text,d text) RETURNS text LANGUAGE sql STABLE STRICT
 SET search_path=pg_catalog,public AS $$
 SELECT encode(digest(convert_to(
  octet_length(convert_to(b,'UTF8'))::text||':'||b||octet_length(convert_to(d,'UTF8'))::text||':'||d,'UTF8'),'sha256'),'hex')
$$;

-- En qué organización tiene `o` retenida la fila (kind, id), o NULL si no la
-- tiene. Una captura a medias cuenta como retenida: falla cerrado. Como
-- cast_private_subject_guard, exige una instantánea fresca (40001 en REPEATABLE
-- READ) y toma el cerrojo de la persona antes de leer sus estados, para esperar
-- a un comienzo en curso.
CREATE FUNCTION cast_private_contribucion_retenida(o text,kinds text[],r text) RETURNS text LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE c record;
BEGIN
 IF coalesce(o,'')='' THEN RETURN NULL; END IF;
 IF current_setting('transaction_isolation')<>'read committed' THEN
  RAISE EXCEPTION 'Cast global contribution requires fresh snapshot' USING ERRCODE='40001';
 END IF;
 PERFORM public.cast_private_subject_lock(o);
 FOR c IN SELECT s.tenant,s.mode,s.epoch FROM public.cast_private_storage_states s
  WHERE s.owner_sub=o AND s.mode<>'legacy' ORDER BY s.tenant FOR SHARE LOOP
  IF c.mode='building' OR EXISTS(SELECT 1 FROM public.cast_private_storage_snapshot sn
   WHERE sn.tenant=c.tenant AND sn.owner_sub=o AND sn.epoch=c.epoch AND sn.kind=ANY(kinds) AND sn.id=r) THEN
   RETURN c.tenant;
  END IF;
 END LOOP;
 RETURN NULL;
END $$;

-- La guarda de una contribución global: PST01 solo si está retenida.
CREATE FUNCTION cast_private_contribucion_guard(o text,kinds text[],r text) RETURNS void LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE t text;
BEGIN
 t:=public.cast_private_contribucion_retenida(o,kinds,r);
 IF t IS NOT NULL THEN
  PERFORM public.sytue_private_storage_guard('public.cast_private_storage_states'::regclass,t,o);
 END IF;
END $$;

-- ¿Es este UPDATE exactamente un cambio de moderación? Fuera de estas cuatro
-- tablas, nunca.
CREATE FUNCTION cast_private_moderacion_exacta(tabla text,antes jsonb,despues jsonb) RETURNS boolean LANGUAGE sql IMMUTABLE
 SET search_path=pg_catalog,public AS $$
 SELECT CASE
  WHEN tabla='videos' THEN
   despues-'visibility'-'updated_at'=antes-'visibility'-'updated_at'
   AND (antes->>'visibility',despues->>'visibility') IN (('public','unlisted'),('public','org'),('unlisted','org'))
  WHEN tabla IN('comments','chat_messages') THEN
   jsonb_typeof(antes->'deleted_at')='null' AND jsonb_typeof(despues->'deleted_at')='string'
   AND despues-'deleted_at'=antes-'deleted_at'
  WHEN tabla='reports' THEN
   antes->>'status'='open' AND despues->>'status' IN('dismissed','actioned')
   AND despues-'status'-'resolution'-'resolved_by'-'resolved_at'-'resolved_from'
     =antes-'status'-'resolution'-'resolved_by'-'resolved_at'-'resolved_from'
  ELSE false
 END
$$;

-- ¿Habría vallado la guarda esta fila? Es la misma pregunta que se hace más abajo,
-- sin lanzar: la dueña del vídeo con su fuente fuera de legacy en esa
-- organización, la autora con la suya en cualquiera, o la denuncia retenida de
-- quien denunció. Toma los mismos cerrojos, así que espera a un comienzo en curso.
CREATE FUNCTION cast_private_moderacion_retenida(tabla text,fila jsonb) RETURNS boolean LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE t text:=fila->>'tenant'; o text; autora text:=fila->>'author_sub';
BEGIN
 IF current_setting('transaction_isolation')<>'read committed' THEN
  RAISE EXCEPTION 'Cast moderation requires fresh snapshot' USING ERRCODE='40001';
 END IF;
 IF tabla='videos' THEN o:=fila->>'owner_sub';
 ELSE SELECT v.owner_sub INTO o FROM public.videos v WHERE v.tenant=t AND v.id=(fila->>'video_id')::uuid;
 END IF;
 IF coalesce(o,'')<>'' THEN
  PERFORM public.cast_private_subject_lock(o);
  PERFORM 1 FROM public.cast_private_storage_states s WHERE s.tenant=t AND s.owner_sub=o AND s.mode<>'legacy' FOR SHARE;
  IF FOUND THEN RETURN true; END IF;
 END IF;
 IF coalesce(autora,'')<>'' THEN
  PERFORM public.cast_private_subject_lock(autora);
  PERFORM 1 FROM public.cast_private_storage_states s WHERE s.owner_sub=autora AND s.mode<>'legacy' FOR SHARE;
  IF FOUND THEN RETURN true; END IF;
 END IF;
 RETURN tabla='reports'
  AND public.cast_private_contribucion_retenida(fila->>'reporter_sub',ARRAY['report','external_report'],fila->>'id') IS NOT NULL;
END $$;

-- Los bloqueos: la baja sigue pasando (0017); fuera de ella, cada persona del
-- bloqueo solo lo valla si lo tiene retenido.
CREATE OR REPLACE FUNCTION cast_private_blocks_guard() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE value jsonb; actor text;
BEGIN
 IF TG_OP='DELETE' AND current_setting('app.merge',true)='on' THEN RETURN OLD; END IF;
 FOR value IN SELECT v FROM(VALUES(CASE WHEN TG_OP<>'INSERT' THEN to_jsonb(OLD) END),(CASE WHEN TG_OP<>'DELETE' THEN to_jsonb(NEW) END))x(v) WHERE v IS NOT NULL LOOP
  FOR actor IN SELECT DISTINCT v FROM(VALUES(value->>'blocker_sub'),(value->>'blocked_sub'))actors(v) ORDER BY v LOOP
   PERFORM public.cast_private_contribucion_guard(actor,ARRAY['person_block'],
    public.cast_private_block_id(value->>'blocker_sub',value->>'blocked_sub'));
  END LOOP;
 END LOOP;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;

-- El resto: la exención exacta de moderación delante, y quien denuncia por
-- contribución. Lo demás es el cuerpo de 0013. La rama de person_blocks ya no la
-- usa ningún disparador (0017 los pasó a cast_private_blocks_guard), pero se deja
-- con la misma regla para que no haya dos.
CREATE OR REPLACE FUNCTION cast_private_row_guard() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE value jsonb; t text; o text; actor text;
BEGIN
 IF TG_OP='UPDATE' AND current_setting('app.cast_moderacion',true)='on'
    AND public.cast_private_moderacion_exacta(TG_TABLE_NAME,to_jsonb(OLD),to_jsonb(NEW)) THEN
  -- Local a la transacción. La SET de esta función solo restaura
  -- app.maintenance al salir: esta marca sigue viva para quien audita.
  IF public.cast_private_moderacion_retenida(TG_TABLE_NAME,to_jsonb(OLD)) THEN
   PERFORM set_config('app.cast_moderacion_valla','on',true);
  END IF;
  RETURN NEW;
 END IF;
 FOR value IN SELECT v FROM(VALUES(CASE WHEN TG_OP<>'INSERT' THEN to_jsonb(OLD) END),(CASE WHEN TG_OP<>'DELETE' THEN to_jsonb(NEW) END))x(v) WHERE v IS NOT NULL LOOP
  t:=value->>'tenant';o:=NULL;
  IF TG_TABLE_NAME='person_blocks' THEN
   FOR actor IN SELECT DISTINCT v FROM(VALUES(value->>'blocker_sub'),(value->>'blocked_sub'))actors(v) ORDER BY v LOOP
    PERFORM public.cast_private_contribucion_guard(actor,ARRAY['person_block'],
     public.cast_private_block_id(value->>'blocker_sub',value->>'blocked_sub'));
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
   FOR actor IN SELECT DISTINCT v FROM(VALUES(value->>'author_sub'),(value->>'user_id'))actors(v) WHERE coalesce(v,'')<>'' ORDER BY v LOOP
    PERFORM public.cast_private_subject_guard(actor);
   END LOOP;
   -- La denuncia es de quien la hace, como un bloqueo: retenida, como 'report' si
   -- era sobre un vídeo suyo y como 'external_report' si no (castPrivateInventorySQL).
   IF TG_TABLE_NAME='reports' THEN
    PERFORM public.cast_private_contribucion_guard(value->>'reporter_sub',ARRAY['report','external_report'],value->>'id');
   END IF;
  END IF;
 END LOOP;
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;RETURN NEW;
END $$;
