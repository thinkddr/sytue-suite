-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LA BAJA DE UNA CUENTA QUE BLOQUEÓ A ALGUIEN EN CAST (ADR 0054, 0074 y 0091). Al
-- darse de baja, o con una supresión RGPD, Sytue ID borra sus bloqueos
-- (services/id merge.BorrarPersona, un DELETE dentro de InMergeTx). La guarda de
-- la fuente retenida (0013) mira a las DOS personas del bloqueo en todas sus
-- organizaciones, así que bastaba con que una de ellas tuviera Cast congelado —lo
-- congelaba una app que migraba a Matrix— para que el DELETE lanzara PST01. El
-- barrido de bajas lo reintentaba cada diez minutos para siempre sin purgar la
-- ficha. Si la congelada era la otra persona, ni siquiera soltar lo propio servía.
--
-- Un DELETE con `app.merge='on'` pasa, la misma excepción que el Hub (su 0015).
-- Borrar un bloqueo no toca la copia retenida: esa vive en sus propias tablas,
-- inmutables. `person_blocks` no tiene `tenant`, así que ni la fusión ni la purga
-- de organizaciones la tocan: solo la baja. Fuera de ella la guarda sigue igual,
-- y las demás tablas siguen con cast_private_row_guard.
CREATE FUNCTION cast_private_blocks_guard() RETURNS trigger LANGUAGE plpgsql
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
CREATE OR REPLACE TRIGGER cast_private_blocks BEFORE INSERT OR UPDATE OR DELETE ON person_blocks
 FOR EACH ROW EXECUTE FUNCTION cast_private_blocks_guard();
