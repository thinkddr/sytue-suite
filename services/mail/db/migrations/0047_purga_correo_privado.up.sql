-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LA PURGA DEL CORREO PRIVADO (H1, 2026-12-13).
--
-- Mail retenía dos borrados que ya estaban decididos:
--
--   * La purga de un tenant (ADR 0054). La fila de estado congelada hacía que
--     platform_tenant_purge_prepare (0041) convirtiera el PST01 del guardián en
--     PTP01, y la base de Mail entera se quedaba retenida para siempre. Lo privado
--     (la fila de estado, la captura de 0022, los envíos privados de 0030 y la
--     entrada privada) no lo podía borrar nadie: la fila de estado y la captura
--     son inmutables, los envíos cuelgan de la fila por FK, y la entrada privada
--     solo tiene políticas de su dueña, así que la purga ni siquiera la veía.
--   * La supresión RGPD de una persona: el correo congelado y sus envíos privados
--     se quedaban en el servidor después de dar la supresión por terminada.
--
-- mail_private_purge borra lo privado de UNA persona (erasure) o de TODO el tenant
-- (tenant_purge). Es la análoga de sytue_private_storage_purge_departed
-- (platform/pkg/pg/private_storage_merge_purge_v1.sql), que rechaza Mail por nombre:
-- Mail no tiene reglas de lo muerto ni suelta, y lo que se borra aquí no es solo lo
-- muerto, es todo lo privado. Por eso solo dos motivos, los dos sin vuelta atrás: la
-- organización desaparece entera, o una organización ejecutó una supresión RGPD. La
-- baja propia (account_deleted, account_purged) NO está: esa sigue como hasta ahora.
--
-- Las tres condiciones, como en la purga de lo muerto:
--
--   1. Una llave que solo arma quien llama a propósito: `app.private_storage_departed`
--      lo pone Sytue ID antes de llamar, y la propia función arma
--      `app.mail_private_purge` con el tenant, la persona y el motivo. Las políticas
--      y los guardianes de las tablas propias de Mail solo se abren con esa llave y
--      para esas filas (mail_private_purge_open), con la fusión y el mantenimiento
--      apagados y sin el dueño de una sesión de la aplicación puesto.
--   2. La lista cerrada de motivos, que también comprueba Go
--      (services/id/internal/merge/correo_privado.go).
--   3. Las retenciones legales mandan: con una activa sobre la persona o sobre todo
--      el tenant, PST03 «mail_private_purge_held» y nada borrado.
--
-- LA ENTRADA PRIVADA SE ABRE CON LA PUERTA COMÚN (tanda 8, al juntar H1 con H3). Las
-- nueve tablas private_ingress_* son las mismas en el Hub, en Mail y en Calendar, y
-- sus guardianes de borrado solo se parten en una pieza compartida
-- (platform/pkg/pg/private_ingress_purge_v1.sql, que el envoltorio de la entrada
-- expande donde está su marcador, más abajo): dos piezas para el mismo corte
-- exigirían cada una la forma original que la otra ya cambió. Esta migración no
-- pone políticas propias en esas tablas ni toca sus guardianes: mail_private_purge
-- arma, además de la suya, la llave común `app.private_ingress_purge` con el
-- producto `mail`, el tenant y la persona (null en la purga del tenant), solo
-- mientras borra y con la fusión apagada, que es lo que esa puerta exige.
--
-- CON LA ADMISIÓN DEL TENANT CERRADA O RETIRADA NO SE BORRA NADA. La puerta común
-- no deja borrar la entrada de un tenant en una fusión (admisión cerrada) ni de un
-- nombre retirado (el origen de una fusión ya hecha: lo que quede con ese nombre lo
-- decide quien administra), y lo dice con 55000
-- «private_ingress_purge_scope_not_open». Borrar el resto de lo privado de Mail y
-- dejar la entrada sería una purga a medias —la cuenta cerrada a la entrada con su
-- inscripción aún viva—, así que mail_private_purge lo comprueba antes del primer
-- DELETE y, con algo que borrar, se niega entera con ese mismo error. La purga del
-- tenant lo anota y se queda retenida; la supresión no se da por terminada y se
-- reintenta en el siguiente barrido.
--
-- ENVÍOS SIN TERMINAR (D27). Mientras la cuenta está congelada, el QueueWorker se
-- salta sus filas de `outbound` (mail_private_storage_frozen_account). Al borrar la
-- fila de estado la cuenta deja de estar congelada, y lo que se quedó en la cola al
-- congelar —lo programado, lo de deshacer, los reintentos— saldría de golpe después
-- de la supresión. Por eso, en la misma transacción y antes de soltar el cerrojo,
-- esas filas pasan a 'cancelled' (y pierden el asunto, como al cerrarlas). Los envíos
-- privados (mail_private_submissions) no los manda el worker: los reclama un
-- dispositivo con la fila de estado bloqueada y la época congelada (submissionTx),
-- así que, borrados bajo ese mismo cerrojo, ya no puede reclamarlos nadie. De los dos
-- se devuelve solo el recuento, para el log y la auditoría de la organización.
--
-- LA CUENTA SUPRIMIDA NO VUELVE A RECIBIR (revisión de H1). Sin su fila de estado,
-- la cuenta que estaba congelada volvería a `legacy` en el siguiente correo que le
-- llegara (la admisión crea la fila con EnsurePrivateStorageState): el mensaje se
-- guardaría en claro, avisaría al Hub, pasaría a Calendar y, con la respuesta de
-- vacaciones activa, saldría una autorespuesta con la dirección y el texto de la
-- persona suprimida. Antes de esta purga nada de eso pasaba: la cuenta seguía
-- congelada y la entrega acababa en la entrada privada. Por eso, en una supresión,
-- la cuenta que estaba fuera de `legacy` queda marcada (`accounts.erased_at`) en la
-- misma transacción, y la entrada la rechaza como dirección desconocida (550 5.1.1
-- en RCPT, store.LookupRecipient; y la admisión, si llegó a resolverla antes): quien
-- escribe recibe su aviso de no entrega en vez de perder el mensaje sin saberlo. El
-- buzón `legacy` de la cuenta no se toca: si es de la organización o de la persona
-- lo decide el dueño. Una cuenta que nunca salió de `legacy` sigue como estaba.
--
-- LOS OBJETOS CIFRADOS DE LA ENTRADA PRIVADA. El cuerpo de cada correo que esperaba
-- en la entrada privada está en el almacén (`tenants/<slug>/private-ingress/mail/
-- <blob_id>.age`), y la única referencia que llevaba a él es la tarea que se borra.
-- En la purga del tenant los barre el trabajador de purga con el prefijo entero. En
-- una supresión, sus claves se dejan, en la misma transacción que borra las tareas,
-- en `mail_private_purge_objects`, y el trabajador de Mail que tiene la clave del
-- almacén las borra (store.BorradoDeObjetosPrivados). Sin ellas, una vez borradas
-- las tareas, ya no se podrían encontrar salvo barriendo la organización entera.

-- La marca de la supresión. NULL en toda cuenta viva; solo la pone
-- mail_private_purge con el motivo erasure.
ALTER TABLE accounts ADD COLUMN erased_at timestamptz;
COMMENT ON COLUMN accounts.erased_at IS
 'Supresión RGPD de lo privado de la cuenta (mail_private_purge, erasure): la entrada la trata como dirección desconocida.';

-- La cola de objetos por borrar tras una supresión. La columna es `slug` y no
-- `tenant` a propósito, como en platform_tenant_purges: así no entra en el
-- inventario de la fusión ni en la purga del tenant, que la borrarían con órdenes
-- pendientes. Si el tenant se purga, el trabajador de purga barre el prefijo y
-- borrar aquí lo que ya no existe no es un error. Solo claves de la entrada privada
-- de Mail: una fila mal escrita no puede apuntar a otra cosa del almacén.
CREATE TABLE mail_private_purge_objects (
    slug            text        NOT NULL CHECK (slug ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    key             text        NOT NULL CHECK (key ~ '^private-ingress/mail/[A-Za-z0-9_-]{1,128}\.age$'),
    queued_at       timestamptz NOT NULL DEFAULT now(),
    attempts        integer     NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_attempt_at timestamptz,
    last_error      text        NOT NULL DEFAULT '',
    PRIMARY KEY (slug, key)
);
CREATE INDEX mail_private_purge_objects_pendientes_idx ON mail_private_purge_objects (last_attempt_at NULLS FIRST);
-- RLS forzada y sin acceso de negocio: la escribe mail_private_purge (con la fusión
-- encendida, como la purga del tenant escribe la suya) y la drena el trabajador de
-- Mail en mantenimiento.
ALTER TABLE mail_private_purge_objects ENABLE ROW LEVEL SECURITY;
ALTER TABLE mail_private_purge_objects FORCE ROW LEVEL SECURITY;
CREATE POLICY mail_private_purge_objects_merge ON mail_private_purge_objects
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
CREATE POLICY mail_private_purge_objects_maintenance ON mail_private_purge_objects
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

-- ¿Está abierta la purga para las filas (t, o)? Solo con la llave armada por
-- mail_private_purge, en su contexto: fusión y mantenimiento apagados, el tenant de
-- la llave en `app.tenant` y ningún dueño de sesión de la aplicación. En la purga del
-- tenant la llave no lleva persona (null) y abre todas las del tenant; en una
-- supresión, solo las de esa persona. Una llave mal formada hace fallar la sentencia.
CREATE FUNCTION mail_private_purge_open(t text, o text) RETURNS boolean
LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
DECLARE llave text:=coalesce(current_setting('app.mail_private_purge',true),''); k jsonb;
BEGIN
 IF llave !~ '^\["sytue-mail-private-purge-v1",' OR t IS NULL OR o IS NULL
    OR coalesce(current_setting('app.private_storage_departed',true),'')<>'on'
    OR coalesce(current_setting('app.merge',true),'')='on'
    OR coalesce(current_setting('app.maintenance',true),'')='on'
    OR coalesce(current_setting('app.tenant',true),'')<>t
    OR coalesce(current_setting('app.private_mail_owner',true),'')<>''
    OR coalesce(current_setting('app.private_ingress_owner',true),'')<>'' THEN
  RETURN false;
 END IF;
 k:=llave::jsonb;
 RETURN jsonb_typeof(k)='array' AND jsonb_array_length(k)=4 AND k->>1=t
  AND ((k->>3='tenant_purge' AND jsonb_typeof(k->2)='null')
    OR (k->>3='erasure' AND k->>2=o));
END;
$$;

-- Leer y borrar con la llave, en las cuatro tablas propias de Mail. Sin UPDATE ni
-- INSERT: con la llave abierta no se puede escribir nada en estas tablas, y los
-- guardianes que se saltan abajo (que también miran UPDATE) no protegen nada que una
-- política deje escribir. La entrada privada no pasa por aquí: la abre la puerta
-- común, con su propia llave (más abajo).
DO $$
DECLARE tab text;
BEGIN
 FOREACH tab IN ARRAY ARRAY['mail_private_storage_states','mail_private_storage_source',
   'mail_private_submissions','mail_private_submission_recipients'] LOOP
  EXECUTE format('CREATE POLICY mail_private_purge_read ON public.%I FOR SELECT USING (coalesce(current_setting(''app.mail_private_purge'',true),'''')<>'''' AND public.mail_private_purge_open(tenant,owner_sub))',tab);
  EXECUTE format('CREATE POLICY mail_private_purge_delete ON public.%I FOR DELETE USING (coalesce(current_setting(''app.mail_private_purge'',true),'''')<>'''' AND public.mail_private_purge_open(tenant,owner_sub))',tab);
 END LOOP;
END $$;

-- Los guardianes de la fila de estado y de la captura se quedan como están, con una
-- condición: no saltan con la llave abierta para esa fila. El de la fila de estado NO
-- se puede partir: la admisión (pg.RequireScopeAdmissionCoverage) exige un único
-- disparador BEFORE ROW UPDATE OR DELETE (tgtype 27) con esa función, y la condición
-- no cambia tgtype. Antes de tocarlos se comprueba que son los de 0022: si alguien
-- los cambió, la migración falla en vez de quitar una protección que no conoce.
DO $$
BEGIN
 IF NOT EXISTS(SELECT 1 FROM pg_trigger t WHERE t.tgrelid='public.mail_private_storage_states'::regclass
     AND t.tgname='mail_private_state_scope_guard' AND NOT t.tgisinternal AND t.tgtype=27
     AND t.tgqual IS NULL AND t.tgnargs=0 AND t.tgenabled IN('O','A')
     AND t.tgfoid=to_regprocedure('public.sytue_private_storage_state_scope_guard()'))
  OR NOT EXISTS(SELECT 1 FROM pg_trigger t WHERE t.tgrelid='public.mail_private_storage_source'::regclass
     AND t.tgname='mail_private_source_immutable' AND NOT t.tgisinternal AND t.tgtype=27
     AND t.tgqual IS NULL AND t.tgnargs=0 AND t.tgenabled IN('O','A')
     AND t.tgfoid=to_regprocedure('public.sytue_private_storage_snapshot_immutable()')) THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='mail_private_purge_trigger_unexpected';
 END IF;
END $$;
DROP TRIGGER mail_private_state_scope_guard ON mail_private_storage_states;
CREATE TRIGGER mail_private_state_scope_guard BEFORE UPDATE OR DELETE ON mail_private_storage_states
 FOR EACH ROW WHEN (coalesce(current_setting('app.mail_private_purge',true),'')=''
   OR NOT public.mail_private_purge_open(OLD.tenant,OLD.owner_sub))
 EXECUTE FUNCTION sytue_private_storage_state_scope_guard();
DROP TRIGGER mail_private_source_immutable ON mail_private_storage_source;
CREATE TRIGGER mail_private_source_immutable BEFORE UPDATE OR DELETE ON mail_private_storage_source
 FOR EACH ROW WHEN (coalesce(current_setting('app.mail_private_purge',true),'')=''
   OR NOT public.mail_private_purge_open(OLD.tenant,OLD.owner_sub))
 EXECUTE FUNCTION sytue_private_storage_snapshot_immutable();

-- La entrada privada: sus políticas de lectura y borrado para quien purga, y sus
-- guardianes de borrado partidos, los pone la pieza común, que se expande aquí. Va
-- antes de mail_private_purge, que arma su llave; y la pieza comprueba, antes de
-- tocar nada en cada tabla, que sus guardianes siguen como los dejó la DDL compartida
-- de la entrada (si no, para la migración) y que ninguna se queda sin guardián de
-- borrado.
-- sytue:private-ingress-purge-v1

-- Borra lo privado de Mail de la persona `o` en el tenant `t` (motivo erasure) o de
-- todo el tenant (`o` NULL, motivo tenant_purge), y devuelve qué hizo, solo con
-- números: ('sin_terminar', 'mail_private_submissions', n) antes de borrar,
-- ('borrada', <tabla>, n) por tabla y ('cancelada', 'outbound', n); en una
-- supresión, además, ('cerrada', 'accounts', n) y ('encolada',
-- 'mail_private_purge_objects', n).
--
-- Como sytue_private_storage_purge_departed: exige `app.private_storage_departed`,
-- deja `app.merge`, `app.tenant` y las dos llaves (la suya y la común de la entrada)
-- como estaban en las salidas que vuelven, y en las de error lo deshace el ROLLBACK
-- de la transacción o del SAVEPOINT. Por eso vale igual dentro de la purga del
-- tenant, que corre con la fusión encendida. Si la puerta común de la entrada no
-- abre en el contexto en que se la llama (mantenimiento, una fusión a medias en la
-- transacción, una sesión de dueño…), se niega con 22023
-- «mail_private_purge_scope_invalid»: se lo pregunta a la puerta, no copia sus
-- condiciones, porque con ella cerrada la entrada no se ve, sin error, y la purga
-- borraría solo lo demás.
--
-- Orden: primero, con la fusión encendida (su política ve todo el tenant), bloquea
-- las filas de estado: un dispositivo que reclama un envío privado o la congelación
-- de una cuenta esperan a que esto termine, y luego ya no encuentran nada. Después,
-- con la fusión apagada y las dos llaves armadas, pregunta a la puerta común si abre
-- y mira si hay algo; sin nada, vuelve
-- sin tocar nada ni preguntar por retenciones. Con una retención legal activa, PST03
-- y nada borrado. Con la admisión del tenant cerrada o retirada, 55000
-- «private_ingress_purge_scope_not_open» y nada borrado. Si no, borra las hijas antes
-- que las madres (FK), todavía con la fusión apagada, que es como la puerta común
-- deja borrar la entrada; y, ya sin la fila de estado y con las llaves desarmadas,
-- cancela la cola de las cuentas que estaban congeladas, con la fusión encendida para
-- que el guardián de `outbound` no vuelva a crear su fila en `legacy`. En una
-- supresión, con la fusión aún encendida, marca esas cuentas (erased_at) y deja en la
-- cola del almacén las claves de los cuerpos cifrados, leídas antes de borrar sus
-- tareas y escritas en la misma llamada: si algo falla después, no queda ni la tarea
-- borrada ni la clave perdida.
CREATE FUNCTION mail_private_purge(t text,o text,motivo text)
RETURNS TABLE(accion text,tabla text,filas bigint) LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE congeladas uuid[]; objetos text[]:='{}'; hay boolean; retenida boolean; n bigint; tab text; estado text;
 prev_merge text:=coalesce(current_setting('app.merge',true),'');
 prev_tenant text:=coalesce(current_setting('app.tenant',true),'');
 prev_key text:=coalesce(current_setting('app.mail_private_purge',true),'');
 prev_entrada text:=coalesce(current_setting('app.private_ingress_purge',true),'');
 prev_admision text:=coalesce(current_setting('app.scope_admission_internal',true),'');
BEGIN
 IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'
    OR motivo IS NULL OR motivo NOT IN ('tenant_purge','erasure')
    OR (motivo='tenant_purge' AND o IS NOT NULL)
    OR (motivo='erasure' AND (o IS NULL OR o='' OR octet_length(o)>1024))
    OR coalesce(current_setting('app.private_storage_departed',true),'')<>'on'
    OR coalesce(current_setting('app.maintenance',true),'')='on'
    OR coalesce(current_setting('app.private_mail_owner',true),'')<>''
    OR coalesce(current_setting('app.private_ingress_owner',true),'')<>'' THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='mail_private_purge_scope_invalid';
 END IF;

 PERFORM set_config('app.merge','on',true),set_config('app.tenant',t,true);
 PERFORM 1 FROM public.mail_private_storage_states s
  WHERE s.tenant=t AND (o IS NULL OR s.owner_sub=o) ORDER BY s.account_id FOR UPDATE;
 SELECT coalesce(array_agg(s.account_id ORDER BY s.account_id),'{}') INTO congeladas
  FROM public.mail_private_storage_states s
  WHERE s.tenant=t AND (o IS NULL OR s.owner_sub=o) AND s.mode<>'legacy';

 -- Las dos llaves: la de Mail para sus cuatro tablas y la común para la entrada
 -- privada, acotada al producto `mail`, al tenant y a la persona (null en la purga
 -- del tenant: todas las suyas). Como pg.LlaveDePurgaDeEntradaPrivada.
 PERFORM set_config('app.merge','off',true),
  set_config('app.mail_private_purge',jsonb_build_array('sytue-mail-private-purge-v1',t,o,motivo)::text,true),
  set_config('app.private_ingress_purge',jsonb_build_array('sytue-private-ingress-purge-v1','mail',t,o)::text,true);
 -- ¿Abre la puerta común? Se le pregunta a ella, con las llaves ya armadas y antes
 -- de mirar si hay algo, en vez de copiar aquí sus condiciones (mantenimiento,
 -- fusión a medias, sesión de dueño…): con la puerta cerrada la entrada no se ve
 -- —sin error—, y la purga diría que no hay nada o borraría solo lo demás. `o` es
 -- la persona de cada fila; en la purga del tenant la llave no nombra a nadie y
 -- cualquiera vale, así que basta con una que no sea NULL.
 IF NOT public.sytue_private_ingress_purging('mail',t,coalesce(o,'')) THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='mail_private_purge_scope_invalid',
   DETAIL='la puerta común de la entrada privada no abre en este contexto';
 END IF;
 hay:=cardinality(congeladas)>0;
 IF NOT hay THEN
  FOREACH tab IN ARRAY ARRAY['mail_private_storage_source','mail_private_submissions',
    'private_ingress_scopes','private_ingress_key_plans','private_ingress_devices',
    'private_ingress_actions','private_ingress_tasks'] LOOP
   EXECUTE format('SELECT EXISTS(SELECT 1 FROM public.%I x WHERE x.tenant=$1 AND ($2::text IS NULL OR x.owner_sub=$2))',tab)
    INTO hay USING t,o;
   EXIT WHEN hay;
  END LOOP;
 END IF;
 IF NOT hay THEN
  PERFORM set_config('app.merge',prev_merge,true),set_config('app.tenant',prev_tenant,true),
   set_config('app.mail_private_purge',prev_key,true),set_config('app.private_ingress_purge',prev_entrada,true);
  RETURN;
 END IF;

 SELECT EXISTS(SELECT 1 FROM public.legal_holds h WHERE h.tenant=t AND h.released_at IS NULL
   AND (o IS NULL OR h.subject IS NULL OR h.subject=o)) INTO retenida;
 IF retenida THEN
  RAISE EXCEPTION USING ERRCODE='PST03',MESSAGE='mail_private_purge_held';
 END IF;

 -- Con la admisión del tenant cerrada (una fusión en curso) o retirada (el origen de
 -- una fusión ya hecha), la puerta común no deja borrar la entrada privada. Se para
 -- aquí, antes del primer DELETE, con el mismo error que daría ella, y no se borra
 -- nada: ni la entrada ni lo demás. Si la admisión se cerrara entre esta lectura y
 -- los DELETE, el disparador de la puerta daría ese mismo error y la llamada entera
 -- se desharía igual. El control se lee con su GUC interno, como la propia admisión.
 IF to_regclass('public.private_scope_admission_control') IS NOT NULL THEN
  PERFORM set_config('app.scope_admission_internal','on',true);
  SELECT c.state INTO estado FROM public.private_scope_admission_control c WHERE c.scope_key=t;
  PERFORM set_config('app.scope_admission_internal',prev_admision,true);
  IF estado IS NOT NULL AND estado<>'open' THEN
   RAISE EXCEPTION USING ERRCODE='55000',MESSAGE='private_ingress_purge_scope_not_open',
    DETAIL=format('%s: %s',t,estado);
  END IF;
 END IF;

 SELECT count(*) INTO n FROM public.mail_private_submissions s
  WHERE s.tenant=t AND (o IS NULL OR s.owner_sub=o) AND NOT s.canceled
    AND EXISTS(SELECT 1 FROM public.mail_private_submission_recipients r
      WHERE r.tenant=s.tenant AND r.owner_sub=s.owner_sub AND r.epoch=s.epoch AND r.operation=s.operation
        AND r.state IN ('ready','sending'));
 IF n>0 THEN
  accion:='sin_terminar'; tabla:='mail_private_submissions'; filas:=n;
  RETURN NEXT;
 END IF;

 -- Las claves de los cuerpos cifrados de la entrada privada, antes de borrar las
 -- tareas que son lo único que lleva a ellas. En la purga del tenant no hace falta:
 -- el trabajador de purga barre el prefijo de la organización entera.
 IF motivo='erasure' THEN
  SELECT coalesce(array_agg(DISTINCT x.blob_id ORDER BY x.blob_id),'{}') INTO objetos
   FROM public.private_ingress_tasks x
   WHERE x.tenant=t AND x.owner_sub=o AND x.product='mail' AND x.blob_id IS NOT NULL;
 END IF;

 -- Las hijas antes que las madres: handoffs → claim_history; handoffs, rechazos,
 -- claim_history y cuerpos → tareas; tareas → dispositivos y planes de clave; planes
 -- → ámbitos; destinatarios → envíos; captura y envíos → fila de estado.
 FOREACH tab IN ARRAY ARRAY['private_ingress_handoffs','private_ingress_handoff_rejections',
   'private_ingress_claim_history','private_ingress_bodies','private_ingress_tasks',
   'private_ingress_actions','private_ingress_devices','private_ingress_key_plans',
   'private_ingress_scopes','mail_private_submission_recipients','mail_private_submissions',
   'mail_private_storage_source','mail_private_storage_states'] LOOP
  EXECUTE format('WITH borradas AS (DELETE FROM public.%I x WHERE x.tenant=$1 AND ($2::text IS NULL OR x.owner_sub=$2) RETURNING 1)
   SELECT count(*) FROM borradas',tab) INTO n USING t,o;
  IF n>0 THEN
   accion:='borrada'; tabla:=tab; filas:=n;
   RETURN NEXT;
  END IF;
 END LOOP;

 PERFORM set_config('app.mail_private_purge','',true),set_config('app.private_ingress_purge','',true),
  set_config('app.merge','on',true);
 IF cardinality(congeladas)>0 THEN
  UPDATE public.outbound q SET state='cancelled',subject='',updated_at=now()
   WHERE q.tenant=t AND q.account_id=ANY(congeladas) AND q.state IN ('queued','deferred','sending');
  GET DIAGNOSTICS n=ROW_COUNT;
  IF n>0 THEN
   accion:='cancelada'; tabla:='outbound'; filas:=n;
   RETURN NEXT;
  END IF;
 END IF;
 IF motivo='erasure' AND cardinality(congeladas)>0 THEN
  -- Sin su fila de estado, la cuenta volvería a `legacy` con el siguiente correo
  -- que le llegara: en claro y con su respuesta de vacaciones. Queda marcada y la
  -- entrada la rechaza como dirección desconocida.
  UPDATE public.accounts a SET erased_at=now()
   WHERE a.tenant=t AND a.id=ANY(congeladas) AND a.erased_at IS NULL;
  GET DIAGNOSTICS n=ROW_COUNT;
  IF n>0 THEN
   accion:='cerrada'; tabla:='accounts'; filas:=n;
   RETURN NEXT;
  END IF;
 END IF;
 IF cardinality(objetos)>0 THEN
  INSERT INTO public.mail_private_purge_objects(slug,key)
   SELECT t,'private-ingress/mail/'||b||'.age' FROM unnest(objetos) b
   ON CONFLICT (slug,key) DO NOTHING;
  GET DIAGNOSTICS n=ROW_COUNT;
  IF n>0 THEN
   accion:='encolada'; tabla:='mail_private_purge_objects'; filas:=n;
   RETURN NEXT;
  END IF;
 END IF;

 PERFORM set_config('app.merge',prev_merge,true),set_config('app.tenant',prev_tenant,true),
  set_config('app.mail_private_purge',prev_key,true),set_config('app.private_ingress_purge',prev_entrada,true);
END;
$$;

COMMENT ON FUNCTION mail_private_purge(text,text,text) IS
 'Borra lo privado de Mail de una persona (erasure) o de un tenant (tenant_purge) y cancela su cola congelada; en una supresión marca la cuenta y encola los objetos cifrados. La llaman la purga del tenant y la supresión RGPD de Sytue ID.';
