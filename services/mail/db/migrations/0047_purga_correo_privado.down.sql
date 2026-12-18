-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Deshace 0047: quita la purga del correo privado y deja los guardianes como los
-- dejaron 0022 y el SQL común de la entrada privada (la entrada la cierra la bajada
-- de la pieza común, que se expande abajo). De lo privado no borra ni
-- reescribe ninguna fila: solo retira una vía de borrado y devuelve las protecciones
-- que la subida relajó para ella. Lo que la purga ya borró no lo recupera ninguna
-- bajada, y lo que queda vuelve a estar tan protegido como antes de 0047 (la purga
-- del tenant vuelve a quedarse retenida con PTP01).
--
-- Los guardianes de la entrada no los rehace a ciegas: la bajada común solo junta
-- los `<nombre>_borrado` que llevan la condición de su puerta con el disparador del
-- que salieron, así que ninguna tabla se queda sin su guardián de DELETE.
--
-- Y se niega con datos en lo que la subida añadió, porque bajarla los perdería:
--   * una clave en `mail_private_purge_objects` es un objeto cifrado de una persona
--     suprimida que aún no se ha borrado del almacén; sin la cola, ya nadie sabría
--     encontrarlo;
--   * una cuenta con `erased_at` es una cuenta suprimida que la entrada rechaza;
--     sin la marca, volvería a recibir en claro y a contestar sus vacaciones.
-- Las dos se miran en mantenimiento: con la RLS forzada, sin una política que
-- las deje ver, la comprobación no vería nada y la bajada seguiría.
DO $$
DECLARE pendientes bigint; suprimidas bigint;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT count(*) INTO pendientes FROM mail_private_purge_objects;
 SELECT count(*) INTO suprimidas FROM accounts WHERE erased_at IS NOT NULL;
 PERFORM set_config('app.maintenance','',true);
 IF pendientes>0 THEN
  RAISE EXCEPTION USING ERRCODE='55000',MESSAGE='mail_private_purge_objects_pending',
   DETAIL=format('%s objeto(s) cifrado(s) de personas suprimidas aún por borrar del almacén', pendientes),
   HINT='Espera a que el trabajador de Mail vacíe mail_private_purge_objects antes de bajar 0047.';
 END IF;
 IF suprimidas>0 THEN
  RAISE EXCEPTION USING ERRCODE='55000',MESSAGE='mail_private_purge_erased_accounts',
   DETAIL=format('%s cuenta(s) suprimida(s): sin accounts.erased_at volverían a recibir correo en claro', suprimidas),
   HINT='0047 no se puede bajar después de una supresión.';
 END IF;
END $$;

-- La entrada privada: cada guardián vuelve a rechazar todo DELETE desde su
-- disparador original, y se quitan el disparador de la admisión, las dos políticas y
-- las dos funciones de la puerta común. Lo hace su bajada, que se expande aquí.
-- sytue:private-ingress-purge-down-v1

DROP TRIGGER mail_private_state_scope_guard ON mail_private_storage_states;
CREATE TRIGGER mail_private_state_scope_guard BEFORE UPDATE OR DELETE ON mail_private_storage_states
 FOR EACH ROW EXECUTE FUNCTION sytue_private_storage_state_scope_guard();
DROP TRIGGER mail_private_source_immutable ON mail_private_storage_source;
CREATE TRIGGER mail_private_source_immutable BEFORE UPDATE OR DELETE ON mail_private_storage_source
 FOR EACH ROW EXECUTE FUNCTION sytue_private_storage_snapshot_immutable();

DO $$
DECLARE tab text;
BEGIN
 FOREACH tab IN ARRAY ARRAY['mail_private_storage_states','mail_private_storage_source',
   'mail_private_submissions','mail_private_submission_recipients'] LOOP
  EXECUTE format('DROP POLICY mail_private_purge_read ON public.%I',tab);
  EXECUTE format('DROP POLICY mail_private_purge_delete ON public.%I',tab);
 END LOOP;
END $$;

DROP FUNCTION mail_private_purge(text,text,text);
DROP FUNCTION mail_private_purge_open(text,text);

DROP TABLE mail_private_purge_objects;
ALTER TABLE accounts DROP COLUMN erased_at;
