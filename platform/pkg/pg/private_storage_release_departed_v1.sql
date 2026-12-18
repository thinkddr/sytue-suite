-- SPDX-License-Identifier: Apache-2.0
-- Immutable v1 de «soltar la fuente de quien se va» (D6, enmienda de la ADR 0091).
-- Lo instala cada servicio con «soltar» (private_storage_release_v1.sql) en una
-- migración propia, después de la de soltar.
--
-- La fuente frozen/private solo la podía soltar su dueña (sytue_private_storage_release,
-- con su ámbito y una identificación reciente). Quien sale de una organización o
-- borra su cuenta ya no tiene token para ese tenant: su fuente se quedaba de solo
-- lectura para siempre y retenía la purga del tenant. Esta es la otra vía, la de
-- Sytue ID, con las mismas reglas de la guarda v2: la misma llave por época, la
-- fila vuelve a legacy limpia y `releases` gana exactamente una entrada.
--
-- POR QUÉ UN GUC PROPIO Y NO `app.merge`. Bajo `app.merge='on'` la transacción lee
-- y escribe por las políticas de fusión de todos los tenants, y la política
-- RESTRICTIVA de las tablas de ámbito ligado (scope_merge_v1.sql) oculta sus filas:
-- el disparador de Photos que borra el preflight y el inventario de la época
-- (syphotos 0019) borraría cero filas sin error. Aquí basta la política de dueño:
-- antes del FOR UPDATE la función apaga `app.merge` y pone los GUC del dueño, y
-- devuelve `app.merge`, `app.tenant`, `app.owner_sub` y la llave a sus valores en
-- TODAS las salidas: a mano en las que vuelven (también la que devuelve NULL) y por
-- el ROLLBACK de la transacción o del SAVEPOINT en las de error. Por eso vale igual
-- dentro de la purga del tenant, que corre con la fusión encendida.
--
-- A mano y no con cláusulas `SET app.x` en la definición: dejar escrito un
-- parámetro propio en una función exige `GRANT SET ON PARAMETER` a los roles que
-- migran sin SUPERUSER (deploy/compose/postgres/conceder-parametros.sql, la
-- incidencia del 2026-11-16), y en una base externa eso lo tiene que conceder
-- alguien a mano antes de desplegar. set_config en el cuerpo no lo necesita.
--
-- `app.private_storage_departed='on'` no es una frontera de autorización (el rol
-- de la aplicación podría fijarlo, como `app.maintenance`): ata la transición a
-- quien la pide a propósito, de modo que ni un UPDATE genérico ni un mantenimiento
-- reabren una fuente por accidente. Quién se puede soltar lo decide Sytue ID antes
-- de llamar, con la cuenta y la membresía bloqueadas.
--
-- Mail no se suelta por ninguna vía (su salida es «Vaciar», ADR 0087): su base no
-- instala esta función y, aunque la instalara, su tabla se rechaza por nombre.
--
-- Devuelve la época soltada, o NULL si la fila no está en frozen ni en private y no
-- se pidió una época concreta. Con `expected`, PST03 «private_storage_release_stale»
-- si la fila no está retenida justo en esa época: una pantalla vieja no suelta una
-- época más nueva.
CREATE OR REPLACE FUNCTION sytue_private_storage_release_departed(state_table regclass,t text,o text,expected uuid,
 reason text,actor text,auth_time timestamptz,amr text[])
RETURNS uuid LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE qualified text; relation text; old_mode text; old_epoch uuid; old_started timestamptz;
 old_rows bigint; old_blobs bigint; entry jsonb; admin boolean;
 prev_merge text:=coalesce(current_setting('app.merge',true),'');
 prev_tenant text:=coalesce(current_setting('app.tenant',true),'');
 prev_owner text:=coalesce(current_setting('app.owner_sub',true),'');
 prev_key text:=coalesce(current_setting('app.private_storage_release',true),'');
BEGIN
 qualified:=public.sytue_private_storage_table(state_table);
 SELECT c.relname INTO relation FROM pg_class c WHERE c.oid=state_table;
 admin:=coalesce(reason,'')='admin';
 IF relation='mail_private_storage_states'
    OR t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'
    OR o IS NULL OR o='' OR octet_length(o)>1024
    OR reason IS NULL OR reason NOT IN ('account_deleted','erasure','account_closed','membership_removed','tenant_purge','admin')
    OR admin<>(coalesce(actor,'')<>'') OR octet_length(coalesce(actor,''))>1024
    OR (admin AND auth_time IS NULL)
    OR (NOT admin AND (auth_time IS NOT NULL OR coalesce(cardinality(amr),0)>0))
    OR coalesce(cardinality(amr),0)>16 THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_scope_invalid';
 END IF;
 IF coalesce(current_setting('app.private_storage_departed',true),'')<>'on'
    OR coalesce(current_setting('app.maintenance',true),'')='on' THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_scope_invalid';
 END IF;
 -- Antes del FOR UPDATE: la fila se ve por la política de dueño, y el disparador
 -- AFTER de Photos borra con este mismo contexto.
 PERFORM set_config('app.merge','off',true),set_config('app.tenant',t,true),set_config('app.owner_sub',o,true);
 EXECUTE format('SELECT s.mode,s.epoch,s.started_at,s.source_rows,s.source_blobs FROM %s s WHERE s.tenant=$1 AND s.owner_sub=$2 FOR UPDATE',qualified)
  INTO old_mode,old_epoch,old_started,old_rows,old_blobs USING t,o;
 IF old_mode IS NULL OR old_mode NOT IN ('frozen','private') OR old_epoch IS DISTINCT FROM coalesce(expected,old_epoch) THEN
  IF expected IS NOT NULL THEN
   RAISE EXCEPTION USING ERRCODE='PST03',MESSAGE='private_storage_release_stale';
  END IF;
  PERFORM set_config('app.merge',prev_merge,true),set_config('app.tenant',prev_tenant,true),
   set_config('app.owner_sub',prev_owner,true);
  RETURN NULL;
 END IF;
 entry:=jsonb_build_object('epoch',old_epoch::text,'mode',old_mode,'started_at',old_started,
  'source_rows',old_rows,'source_blobs',old_blobs,'released_at',clock_timestamp(),
  'reason',reason,'by','sytue-id');
 IF admin THEN
  entry:=entry||jsonb_build_object('actor',actor,'auth_time',auth_time,'amr',to_jsonb(coalesce(amr,ARRAY[]::text[])));
 END IF;
 PERFORM set_config('app.private_storage_release',public.sytue_private_storage_release_key(relation,t,o,old_epoch),true);
 EXECUTE format('UPDATE %s SET mode=''legacy'',epoch=NULL,started_at=NULL,source_rows=0,source_blobs=0,
   releases=releases||jsonb_build_array($3::jsonb) WHERE tenant=$1 AND owner_sub=$2',qualified) USING t,o,entry;
 PERFORM set_config('app.merge',prev_merge,true),set_config('app.tenant',prev_tenant,true),
  set_config('app.owner_sub',prev_owner,true),set_config('app.private_storage_release',prev_key,true);
 RETURN old_epoch;
END;
$$;
