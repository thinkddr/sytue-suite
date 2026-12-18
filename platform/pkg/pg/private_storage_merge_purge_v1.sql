-- SPDX-License-Identifier: Apache-2.0
-- Inmutable v1 de «lo muerto no bloquea» (D2, tanda 2; enmienda de la ADR 0091).
-- Cada servicio con capturas retenidas lo instala en una migración propia y llama
-- a sytue_merge_dead_install una vez por tabla de captura o de entrada.
--
-- QUÉ ES MUERTO. Una captura de una época que ya no es la vigente: soltar pone
-- `epoch=NULL` y deja las capturas, y todos los lectores exigen la época vigente
-- en building/frozen/private. Y la entrada privada de una época que ya está en
-- `releases`, que soltar devolvió. Se decide por datos, y en la duda es vivo: sin
-- regla, sin fila de estado visible o con producto distinto, la fila no está muerta.
--
-- POR QUÉ HAY QUE BORRAR LAS CAPTURAS MUERTAS DEL ORIGEN. Llevan una FK sin
-- cascada hacia su fila de estado y un disparador que rechaza todo UPDATE: si se
-- quedan, la fila de estado no se puede mover y la fusión se para para siempre.
-- La entrada muerta del Hub NO se borra: no cuelga de nada que se mueva y su
-- guarda declara que la historia se conserva. Se queda con el nombre retirado.
--
-- CUÁNDO SE PUEDE BORRAR. Solo con las tres condiciones a la vez:
--   1. `app.merge_purge='on'` y la fusión apagada (`app.merge` distinto de 'on');
--   2. la fila es del origen (`app.merge_source`) y la admisión del origen está
--      cerrada por una fusión, como origen y con el destino (`app.merge_target`)
--      como par: congelar y soltar pasan por esa admisión, así que el estado no
--      cambia mientras se borra;
--   3. la fila está muerta, comprobado dos veces: en la política y en el disparador.
-- Los GUC no son frontera de autorización (como en private_storage_release_v1):
-- atan el borrado a la purga de una fusión, de modo que nada más borra por
-- accidente. Lo peor que puede hacer un rol de aplicación comprometido es borrar
-- copias que nadie puede leer de una organización a la que él mismo ha cerrado la
-- admisión, y queda en el registro de la fusión.
--
-- LOS NOMBRES NO LLEVAN EL PREFIJO DEL CONTRATO LIGADO AL ÁMBITO (el de las
-- funciones de scope_merge_v1.sql). El inventario de la fusión
-- (fusion.go) da por declarada a medias, y por tanto ausente, cualquier tabla con
-- una política que nombre una función con ese prefijo y sin el contrato ligado al
-- ámbito: las políticas de lectura que se ponen aquí en las tablas de estado y de
-- captura habrían sacado esas tablas de la fusión.
--
-- A mano y no con cláusulas `SET app.x` en la definición, salvo
-- `app.scope_admission_internal`, que ya está concedido
-- (deploy/compose/postgres/conceder-parametros.sql).
--
-- LA OTRA PURGA: LO MUERTO DE QUIEN NO VUELVE (segunda parte de la tanda 2). La
-- purga de un tenant y la de una cuenta borrada se quedaban retenidas por las
-- mismas capturas: la fila de estado ya soltada no se podía borrar (23503) porque
-- sus capturas, inmutables, seguían colgando de ella. Las borra
-- sytue_private_storage_purge_departed, de UNA persona en UN tenant, con las tres
-- condiciones a la vez:
--   1. la llave de esa persona (`app.departed_purge`) armada en el contexto que ya
--      exige la suelta de quien se va: `app.private_storage_departed='on'`, sin
--      fusión ni mantenimiento, y `app.tenant`/`app.owner_sub` de esa persona;
--   2. su fila de estado en `legacy`, comprobado en la base y con la fila bloqueada
--      (FOR UPDATE) mientras se borra: lo vigente se suelta antes, por su vía y con
--      su registro; esto no suelta nada;
--   3. la fila muerta, como en la fusión, en la política y en el guardián.
-- Y nada con una retención legal activa sobre esa persona o sobre toda la
-- organización (`legal_holds`, en las bases que la tienen): PST03
-- «private_storage_purge_held» y nada borrado, porque esas tablas se evalúan
-- «contra los holds ACTIVOS en el punto de borrado».
-- El motivo es una lista cerrada: account_deleted, account_purged, erasure y
-- tenant_purge. Con los tres últimos —la baja propia ya anonimizada, la supresión
-- RGPD confirmada y la organización que desaparece— nadie va a volver, y lo que
-- `alive_if` daría por vivo (el plan aceptado de Photos) también se borra. Con
-- account_deleted (la baja propia que el equipo de privacidad aún podría
-- deshacer), en la duda, sigue vivo. Quién está de verdad en purga lo decide Sytue
-- ID antes de llamar, con la cuenta bloqueada; la base no lo puede saber, y la
-- llave solo ata el borrado a quien lo pide a propósito.
CREATE TABLE IF NOT EXISTS sytue_merge_dead_rules(
 scope_table text PRIMARY KEY CHECK(scope_table ~ '^[a-z][a-z0-9_]*$'),
 state_table text NOT NULL CHECK(state_table ~ '^[a-z][a-z0-9_]*_private_storage_states$'),
 kind text NOT NULL CHECK(kind IN('captura','entrada')),
 product text CHECK(product IS NULL OR product ~ '^[a-z][a-z0-9_-]*$'),
 purge_rank int NOT NULL DEFAULT 0 CHECK(purge_rank BETWEEN 0 AND 100),
 -- Función (text,text,uuid)->boolean del propio servicio que dice si una fila
 -- sigue viva aunque su época no sea la vigente (el plan aceptado de Photos).
 alive_if text CHECK(alive_if IS NULL OR alive_if ~ '^[a-z][a-z0-9_]*$'),
 CHECK((kind='captura' AND product IS NULL) OR (kind='entrada' AND product IS NOT NULL AND alive_if IS NULL))
);

-- ¿Está esta transacción purgando el origen `t` de una fusión con la admisión
-- cerrada? Lee el control de admisión con su GUC interno, como la propia admisión.
CREATE OR REPLACE FUNCTION sytue_merge_purging(t text)
RETURNS boolean LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public SET app.scope_admission_internal='on' AS $$
DECLARE destino text:=coalesce(current_setting('app.merge_target',true),'');
BEGIN
 IF coalesce(current_setting('app.merge_purge',true),'')<>'on'
    OR coalesce(current_setting('app.merge',true),'')='on'
    OR t IS NULL OR t='' OR t<>coalesce(current_setting('app.merge_source',true),'')
    OR destino='' OR destino=t THEN
  RETURN false;
 END IF;
 RETURN EXISTS(SELECT 1 FROM public.private_scope_admission_control c
  WHERE c.scope_key=t AND c.state='closed' AND c.merge_role='source' AND c.peer=destino);
END;
$$;

-- Quién ve la fila de estado para decidir si una captura está muerta: la
-- comprobación previa, solo en el origen y el destino (como la lectura de las
-- tablas ligadas al ámbito), y la purga, solo en el origen. Va aquí y no en
-- scope_merge_v1 porque notes y contacts no instalan ese contrato.
CREATE OR REPLACE FUNCTION sytue_merge_dead_visible(t text)
RETURNS boolean LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
BEGIN
 IF coalesce(current_setting('app.merge_preflight',true),'')='on' AND t IS NOT NULL
    AND t IN (current_setting('app.merge_source',true),current_setting('app.merge_target',true)) THEN
  RETURN true;
 END IF;
 RETURN public.sytue_merge_purging(t);
END;
$$;

-- La llave de la purga de lo muerto de quien no vuelve, si está armada para (t, o)
-- y la transacción está en el contexto que la exige; NULL si no. La llave es un
-- array JSON: versión, tabla de estado, tenant, persona y motivo. Solo la pone
-- sytue_private_storage_purge_departed; una llave mal formada hace fallar la
-- sentencia, que es fallar cerrado.
CREATE OR REPLACE FUNCTION sytue_departed_purge_key(t text,o text)
RETURNS jsonb LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
DECLARE llave text:=coalesce(current_setting('app.departed_purge',true),''); k jsonb;
BEGIN
 IF llave !~ '^\["sytue-departed-purge-v1",' OR t IS NULL OR o IS NULL
    OR coalesce(current_setting('app.private_storage_departed',true),'')<>'on'
    OR coalesce(current_setting('app.merge',true),'')='on'
    OR coalesce(current_setting('app.maintenance',true),'')='on'
    OR coalesce(current_setting('app.tenant',true),'')<>t
    OR coalesce(current_setting('app.owner_sub',true),'')<>o THEN
  RETURN NULL;
 END IF;
 k:=llave::jsonb;
 IF jsonb_typeof(k)<>'array' OR jsonb_array_length(k)<>5
    OR k->>2 IS DISTINCT FROM t OR k->>3 IS DISTINCT FROM o
    OR coalesce(k->>4,'') NOT IN ('account_deleted','account_purged','erasure','tenant_purge') THEN
  RETURN NULL;
 END IF;
 RETURN k;
END;
$$;

-- ¿Purga esta transacción lo muerto de quien no vuelve en `tabla` (una tabla con
-- regla de captura) para (t, o)? Devuelve el motivo, o NULL. Además de la llave, que
-- sea la de la tabla de estado de esa regla y que la fila de estado de la persona
-- esté en `legacy`.
CREATE OR REPLACE FUNCTION sytue_departed_purging(tabla regclass,t text,o text)
RETURNS text LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
DECLARE k jsonb; relacion text; estado text; modo text;
BEGIN
 k:=public.sytue_departed_purge_key(t,o);
 IF k IS NULL OR tabla IS NULL THEN RETURN NULL; END IF;
 SELECT c.relname INTO relacion FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
  WHERE c.oid=tabla AND n.nspname='public';
 SELECT r.state_table INTO estado FROM public.sytue_merge_dead_rules r
  WHERE r.scope_table=relacion AND r.kind='captura';
 IF estado IS NULL OR estado IS DISTINCT FROM k->>1 OR to_regclass(format('public.%I',estado)) IS NULL THEN
  RETURN NULL;
 END IF;
 EXECUTE format('SELECT s.mode FROM public.%I s WHERE s.tenant=$1 AND s.owner_sub=$2',estado) INTO modo USING t,o;
 IF modo IS DISTINCT FROM 'legacy' THEN RETURN NULL; END IF;
 RETURN k->>4;
END;
$$;

-- ¿Hay una purga de lo muerto abierta para esta fila: la de una fusión o la de quien
-- no vuelve? La usan el guardián v2 y los guardianes propios de Photos.
CREATE OR REPLACE FUNCTION sytue_dead_purge_open(tabla regclass,t text,o text)
RETURNS boolean LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
BEGIN
 RETURN coalesce(public.sytue_merge_purging(t),false) OR public.sytue_departed_purging(tabla,t,o) IS NOT NULL;
END;
$$;

-- ¿Está muerta la fila (t, o, e[, p]) de `tabla`? En la duda, no.
--   captura: muerta si su época no es la vigente en building/frozen/private;
--   entrada: muerta si su época está en `releases` y no es la vigente.
-- La fila de estado de una entrada del origen puede haber viajado ya al destino
-- (una reanudación, o una ronda del barrido después de mover el Hub): entonces se
-- mira la de la misma persona en el destino, que es la que lleva su historia.
CREATE OR REPLACE FUNCTION sytue_merge_row_dead(tabla regclass,t text,o text,e uuid,p text DEFAULT NULL)
RETURNS boolean LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
DECLARE relacion text; regla public.sytue_merge_dead_rules%ROWTYPE; estado_modo text; estado_epoca uuid;
 historia jsonb; vivo boolean; destino text:=coalesce(current_setting('app.merge_target',true),'');
BEGIN
 IF tabla IS NULL OR t IS NULL OR o IS NULL OR e IS NULL THEN RETURN false; END IF;
 SELECT c.relname INTO relacion FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
  WHERE c.oid=tabla AND n.nspname='public';
 IF relacion IS NULL THEN RETURN false; END IF;
 SELECT * INTO regla FROM public.sytue_merge_dead_rules r WHERE r.scope_table=relacion;
 IF NOT FOUND THEN RETURN false; END IF;
 IF regla.product IS NOT NULL AND p IS DISTINCT FROM regla.product THEN RETURN false; END IF;
 IF to_regclass(format('public.%I',regla.state_table)) IS NULL THEN RETURN false; END IF;
 EXECUTE format('SELECT s.mode,s.epoch,coalesce(to_jsonb(s)->''releases'',''[]''::jsonb) FROM public.%I s WHERE s.tenant=$1 AND s.owner_sub=$2',regla.state_table)
  INTO estado_modo,estado_epoca,historia USING t,o;
 IF estado_modo IS NULL AND regla.kind='entrada' AND destino<>'' AND destino<>t
    AND t=coalesce(current_setting('app.merge_source',true),'') THEN
  EXECUTE format('SELECT s.mode,s.epoch,coalesce(to_jsonb(s)->''releases'',''[]''::jsonb) FROM public.%I s WHERE s.tenant=$1 AND s.owner_sub=$2',regla.state_table)
   INTO estado_modo,estado_epoca,historia USING destino,o;
 END IF;
 IF estado_modo IS NULL THEN RETURN false; END IF;
 -- Con la baja propia ya anonimizada, la supresión RGPD confirmada o la
 -- organización desapareciendo, nadie vuelve a lo que `alive_if` daría por vivo:
 -- no se pregunta.
 IF regla.alive_if IS NOT NULL
    AND coalesce(public.sytue_departed_purging(tabla,t,o),'') NOT IN ('account_purged','erasure','tenant_purge') THEN
  IF to_regprocedure(format('public.%I(text,text,uuid)',regla.alive_if)) IS NULL THEN RETURN false; END IF;
  EXECUTE format('SELECT public.%I($1,$2,$3)',regla.alive_if) INTO vivo USING t,o,e;
  IF vivo IS DISTINCT FROM false THEN RETURN false; END IF;
 END IF;
 IF regla.kind='captura' THEN
  RETURN NOT coalesce(estado_modo IN ('building','frozen','private') AND estado_epoca=e,false);
 END IF;
 RETURN coalesce(jsonb_typeof(historia)='array' AND historia @> jsonb_build_array(jsonb_build_object('epoch',e::text)),false)
  AND NOT coalesce(estado_modo<>'legacy' AND estado_epoca=e,false);
END;
$$;

-- El guardián inmutable de las capturas, con una sola salida: el DELETE de una
-- fila muerta durante una purga de lo muerto (la de una fusión o la de quien no
-- vuelve). Todo lo demás, PST01 como en v1.
CREATE OR REPLACE FUNCTION sytue_private_storage_snapshot_immutable_v2()
RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
BEGIN
 IF TG_OP='DELETE' AND public.sytue_dead_purge_open(TG_RELID::regclass,OLD.tenant,OLD.owner_sub) THEN
  IF public.sytue_merge_row_dead(TG_RELID::regclass,OLD.tenant,OLD.owner_sub,OLD.epoch,NULL) THEN
   RETURN OLD;
  END IF;
 END IF;
 RAISE EXCEPTION USING ERRCODE='PST01',MESSAGE='private_storage_source_immutable';
END;
$$;

-- Cambia cada disparador de `tabla` que use `antes` por `despues`, con la misma
-- definición (momento, eventos, condición) y el mismo estado (ALWAYS, REPLICA,
-- desactivado). Devuelve cuántos cambió.
CREATE OR REPLACE FUNCTION sytue_merge_dead_swap(tabla regclass,antes regprocedure,despues regprocedure)
RETURNS int LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE guard record; definicion text; cambiados int:=0;
BEGIN
 FOR guard IN SELECT g.oid,g.tgname,g.tgenabled FROM pg_trigger g
   WHERE g.tgrelid=tabla AND NOT g.tgisinternal AND g.tgfoid=antes ORDER BY g.tgname
 LOOP
  definicion:=pg_get_triggerdef(guard.oid);
  IF definicion !~ 'EXECUTE FUNCTION [a-z0-9_.]+\(\)$' THEN
   RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_merge_purge_trigger_invalid';
  END IF;
  definicion:=regexp_replace(definicion,'EXECUTE FUNCTION [a-z0-9_.]+\(\)$','EXECUTE FUNCTION '||despues::text);
  EXECUTE format('DROP TRIGGER %I ON %s',guard.tgname,tabla);
  EXECUTE definicion;
  IF guard.tgenabled='A' THEN EXECUTE format('ALTER TABLE %s ENABLE ALWAYS TRIGGER %I',tabla,guard.tgname);
  ELSIF guard.tgenabled='R' THEN EXECUTE format('ALTER TABLE %s ENABLE REPLICA TRIGGER %I',tabla,guard.tgname);
  ELSIF guard.tgenabled='D' THEN EXECUTE format('ALTER TABLE %s DISABLE TRIGGER %I',tabla,guard.tgname);
  END IF;
  cambiados:=cambiados+1;
 END LOOP;
 RETURN cambiados;
END;
$$;

-- Declara una tabla de captura o de entrada. Lo vivo no se declara: la bóveda,
-- Matrix, los documentos E2E y todo Mail se rechazan por nombre.
CREATE OR REPLACE FUNCTION sytue_merge_dead_install(scope_table regclass,state_table regclass,kind text,
 product text DEFAULT NULL,purge_rank int DEFAULT 0,alive_if text DEFAULT NULL)
RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE qualified text; scope_name text; state_qualified text; state_name text; columnas int;
BEGIN
 state_qualified:=public.sytue_private_storage_table(state_table);
 SELECT c.relname INTO state_name FROM pg_class c WHERE c.oid=state_table;
 SELECT format('%I.%I',n.nspname,c.relname),c.relname INTO qualified,scope_name
  FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
  WHERE c.oid=scope_table AND n.nspname='public' AND c.relkind='r';
 SELECT count(*) INTO columnas FROM pg_attribute a
  WHERE a.attrelid=scope_table AND a.attnum>0 AND NOT a.attisdropped
    AND ((a.attname='tenant' AND a.atttypid='text'::regtype) OR (a.attname='owner_sub' AND a.atttypid='text'::regtype)
      OR (a.attname='epoch' AND a.atttypid='uuid'::regtype));
 IF qualified IS NULL OR scope_table=state_table OR columnas<>3
    OR kind IS NULL OR kind NOT IN ('captura','entrada')
    OR scope_name ~ '^(pq_vault|matrix_|resource_e2e_|mail_)' OR state_name='mail_private_storage_states'
    OR (kind='captura' AND product IS NOT NULL)
    OR (kind='entrada' AND (product IS NULL OR alive_if IS NOT NULL OR scope_name !~ '^private_ingress_'
        OR NOT EXISTS(SELECT 1 FROM pg_attribute a WHERE a.attrelid=scope_table AND a.attname='product' AND a.attnum>0 AND NOT a.attisdropped)
        OR NOT EXISTS(SELECT 1 FROM pg_attribute a WHERE a.attrelid=state_table AND a.attname='releases' AND a.attnum>0 AND NOT a.attisdropped)))
    OR purge_rank IS NULL OR purge_rank<0 OR purge_rank>100
    OR (alive_if IS NOT NULL AND to_regprocedure(format('public.%I(text,text,uuid)',alive_if)) IS NULL) THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_merge_purge_invalid';
 END IF;
 INSERT INTO public.sytue_merge_dead_rules(scope_table,state_table,kind,product,purge_rank,alive_if)
  VALUES(scope_name,state_name,kind,product,purge_rank,alive_if);
 IF NOT EXISTS(SELECT 1 FROM pg_policies p WHERE p.schemaname='public' AND p.tablename=state_name AND p.policyname='merge_dead_read') THEN
  EXECUTE format('CREATE POLICY merge_dead_read ON %s FOR SELECT USING ((current_setting(''app.merge_preflight'',true)=''on'' OR current_setting(''app.merge_purge'',true)=''on'') AND public.sytue_merge_dead_visible(tenant))',state_qualified);
 END IF;
 IF kind='captura' THEN
  EXECUTE format('CREATE POLICY merge_dead_purge_read ON %s FOR SELECT USING (current_setting(''app.merge_purge'',true)=''on'' AND public.sytue_merge_purging(tenant))',qualified);
  EXECUTE format('CREATE POLICY merge_dead_purge ON %s FOR DELETE USING (current_setting(''app.merge_purge'',true)=''on'' AND public.sytue_merge_purging(tenant) AND public.sytue_merge_row_dead(%L::regclass,tenant,owner_sub,epoch,NULL))',qualified,qualified);
  -- La de quien no vuelve. La lectura no hace falta: corre con la persona en
  -- app.tenant/app.owner_sub, que es la política de dueño de cada captura.
  EXECUTE format('CREATE POLICY departed_dead_purge ON %s FOR DELETE USING (coalesce(current_setting(''app.departed_purge'',true),'''')<>'''' AND public.sytue_departed_purging(%L::regclass,tenant,owner_sub) IS NOT NULL AND public.sytue_merge_row_dead(%L::regclass,tenant,owner_sub,epoch,NULL))',qualified,qualified,qualified);
  PERFORM public.sytue_merge_dead_swap(scope_table,'public.sytue_private_storage_snapshot_immutable()'::regprocedure,
   'public.sytue_private_storage_snapshot_immutable_v2()'::regprocedure);
 END IF;
END;
$$;

-- Bajada de una tabla: vuelve al guardián v1, quita sus políticas y su regla, y la
-- lectura de la tabla de estado cuando ya no la necesita ninguna otra.
CREATE OR REPLACE FUNCTION sytue_merge_dead_uninstall(scope_table regclass)
RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE qualified text; scope_name text; state_name text;
BEGIN
 SELECT format('%I.%I',n.nspname,c.relname),c.relname INTO qualified,scope_name
  FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE c.oid=scope_table AND n.nspname='public';
 DELETE FROM public.sytue_merge_dead_rules r WHERE r.scope_table=scope_name RETURNING r.state_table INTO state_name;
 IF state_name IS NULL THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_merge_purge_missing';
 END IF;
 PERFORM public.sytue_merge_dead_swap(scope_table,'public.sytue_private_storage_snapshot_immutable_v2()'::regprocedure,
  'public.sytue_private_storage_snapshot_immutable()'::regprocedure);
 EXECUTE format('DROP POLICY IF EXISTS departed_dead_purge ON %s',qualified);
 EXECUTE format('DROP POLICY IF EXISTS merge_dead_purge ON %s',qualified);
 EXECUTE format('DROP POLICY IF EXISTS merge_dead_purge_read ON %s',qualified);
 IF NOT EXISTS(SELECT 1 FROM public.sytue_merge_dead_rules r WHERE r.state_table=state_name) THEN
  EXECUTE format('DROP POLICY IF EXISTS merge_dead_read ON public.%I',state_name);
 END IF;
END;
$$;

-- Borra las capturas muertas del origen, las hijas primero (purge_rank), y dice
-- cuántas filas y de cuántas personas por tabla. Sin la purga autorizada, PST03 y
-- nada borrado. Una regla sobre una tabla que ya no existe es un error, no un
-- salto: el inventario de la fusión ya la da por ausente antes de llegar aquí.
CREATE OR REPLACE FUNCTION sytue_merge_purge_dead(source text)
RETURNS TABLE(tabla text,personas bigint,filas bigint) LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE regla record;
BEGIN
 IF NOT coalesce(public.sytue_merge_purging(source),false) THEN
  RAISE EXCEPTION USING ERRCODE='PST03',MESSAGE='private_storage_merge_purge_closed';
 END IF;
 FOR regla IN SELECT r.scope_table FROM public.sytue_merge_dead_rules r WHERE r.kind='captura'
   ORDER BY r.purge_rank,r.scope_table
 LOOP
  IF to_regclass(format('public.%I',regla.scope_table)) IS NULL THEN
   RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_merge_purge_missing';
  END IF;
  EXECUTE format('WITH borradas AS (DELETE FROM public.%1$I x WHERE x.tenant=$1
    AND public.sytue_merge_row_dead(%2$L::regclass,x.tenant,x.owner_sub,x.epoch,NULL) RETURNING x.owner_sub)
   SELECT count(DISTINCT b.owner_sub),count(*) FROM borradas b',regla.scope_table,format('public.%I',regla.scope_table))
   INTO personas,filas USING source;
  tabla:=regla.scope_table;
  IF filas>0 THEN RETURN NEXT; END IF;
 END LOOP;
END;
$$;

-- Borra las capturas muertas de UNA persona en UN tenant, de las tablas cuya regla
-- cuelga de `state_table`, las hijas primero (purge_rank), y dice cuántas filas por
-- tabla. Ver «la otra purga» al principio del fichero.
--
-- Como sytue_private_storage_release_departed: entra con la fusión apagada y los
-- GUC de la persona, y deja `app.merge`, `app.tenant`, `app.owner_sub` y la llave
-- como estaban en las salidas que vuelven; en las de error, el ROLLBACK de la
-- transacción o del SAVEPOINT. Por eso vale igual dentro de la purga del tenant, que
-- corre con la fusión encendida.
--
-- Sin fila de estado no hay nada que borrar (las capturas cuelgan de ella por FK).
-- Con la fila fuera de `legacy`, PST03 «private_storage_purge_retained» y nada
-- borrado: lo vigente no se toca por esta vía. Con una retención legal activa
-- sobre la persona o sobre todo el tenant, PST03 «private_storage_purge_held» y
-- nada borrado; se lee con el tenant de la persona en `app.tenant`, que es la
-- política de aislamiento de `legal_holds`. Mail no tiene reglas y además se
-- rechaza por nombre: su salida es «Vaciar» (ADR 0087).
CREATE OR REPLACE FUNCTION sytue_private_storage_purge_departed(state_table regclass,t text,o text,reason text)
RETURNS TABLE(tabla text,filas bigint) LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE qualified text; relation text; modo text; regla record; n bigint; retenida boolean;
 prev_merge text:=coalesce(current_setting('app.merge',true),'');
 prev_tenant text:=coalesce(current_setting('app.tenant',true),'');
 prev_owner text:=coalesce(current_setting('app.owner_sub',true),'');
 prev_key text:=coalesce(current_setting('app.departed_purge',true),'');
BEGIN
 qualified:=public.sytue_private_storage_table(state_table);
 SELECT c.relname INTO relation FROM pg_class c WHERE c.oid=state_table;
 IF relation='mail_private_storage_states'
    OR t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'
    OR o IS NULL OR o='' OR octet_length(o)>1024
    OR reason IS NULL OR reason NOT IN ('account_deleted','account_purged','erasure','tenant_purge')
    OR coalesce(current_setting('app.private_storage_departed',true),'')<>'on'
    OR coalesce(current_setting('app.maintenance',true),'')='on' THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_scope_invalid';
 END IF;
 PERFORM set_config('app.merge','off',true),set_config('app.tenant',t,true),set_config('app.owner_sub',o,true);
 EXECUTE format('SELECT s.mode FROM %s s WHERE s.tenant=$1 AND s.owner_sub=$2 FOR UPDATE',qualified)
  INTO modo USING t,o;
 IF modo IS NOT NULL AND modo<>'legacy' THEN
  RAISE EXCEPTION USING ERRCODE='PST03',MESSAGE='private_storage_purge_retained';
 END IF;
 IF modo IS NOT NULL AND to_regclass('public.legal_holds') IS NOT NULL THEN
  EXECUTE 'SELECT EXISTS(SELECT 1 FROM public.legal_holds h WHERE h.tenant=$1 AND h.released_at IS NULL AND (h.subject IS NULL OR h.subject=$2))'
   INTO retenida USING t,o;
  IF retenida THEN
   RAISE EXCEPTION USING ERRCODE='PST03',MESSAGE='private_storage_purge_held';
  END IF;
 END IF;
 IF modo IS NOT NULL THEN
  PERFORM set_config('app.departed_purge',jsonb_build_array('sytue-departed-purge-v1',relation,t,o,reason)::text,true);
  FOR regla IN SELECT r.scope_table FROM public.sytue_merge_dead_rules r
    WHERE r.kind='captura' AND r.state_table=relation ORDER BY r.purge_rank,r.scope_table
  LOOP
   IF to_regclass(format('public.%I',regla.scope_table)) IS NULL THEN
    RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_merge_purge_missing';
   END IF;
   EXECUTE format('WITH borradas AS (DELETE FROM public.%1$I x WHERE x.tenant=$1 AND x.owner_sub=$2
     AND public.sytue_merge_row_dead(%2$L::regclass,x.tenant,x.owner_sub,x.epoch,NULL) RETURNING 1)
    SELECT count(*) FROM borradas',regla.scope_table,format('public.%I',regla.scope_table))
    INTO n USING t,o;
   IF n>0 THEN
    tabla:=regla.scope_table; filas:=n;
    RETURN NEXT;
   END IF;
  END LOOP;
 END IF;
 PERFORM set_config('app.merge',prev_merge,true),set_config('app.tenant',prev_tenant,true),
  set_config('app.owner_sub',prev_owner,true),set_config('app.departed_purge',prev_key,true);
END;
$$;
