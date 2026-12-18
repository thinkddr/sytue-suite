-- SPDX-License-Identifier: Apache-2.0
-- LA PURGA VE Y BORRA LA ENTRADA PRIVADA (tanda 8).
--
-- Las nueve tablas private_ingress_* solo tenían la política de su dueño (tenant,
-- persona, producto y época en los GUC) y un guardián que rechaza todo DELETE con
-- 55000. PurgarTenant (platform/pkg/pg/purga_tenant.go) borra las tablas ligadas al
-- ámbito con la fusión apagada y app.tenant fijado, y con eso aquí no veía nada: el
-- recuento daba cero, la base salía «completa» y las filas —planes de clave,
-- aparatos, recibos, el rastro de cada traspaso— sobrevivían a la organización. Y
-- la supresión de una persona tampoco tenía forma de borrar su entrada privada.
--
-- Esto abre UNA puerta con UNA llave, `app.private_ingress_purge`, y es la única
-- pieza que parte los guardianes de la entrada (lo vigila
-- TestLaEntradaPrivadaSeParteSoloAqui): dos piezas para el mismo corte exigirían
-- cada una la forma original de los guardianes que la otra ya cambió, y no podrían
-- convivir en una base.
--  * La llave es ["sytue-private-ingress-purge-v1", producto|null, tenant,
--    persona|null]. La arma solo quien borra, y solo para su transacción:
--      - PurgarTenant, con [.., null, <slug>, null]: todo el tenant;
--      - la purga de un producto (la supresión en Mail), con
--        [.., <producto>, <slug>, <persona>]: lo de esa persona en ese producto.
--    Abre además solo con app.tenant igual al de la llave, la fusión y el
--    mantenimiento apagados, ninguna fusión a medias en la transacción y ninguna
--    sesión de dueño de la entrada: el contexto con el que esas purgas alcanzan las
--    demás tablas ligadas. Una llave mal formada hace fallar la sentencia.
--  * Las políticas nuevas son de lectura y de borrado. Ni INSERT ni UPDATE: la
--    purga no escribe y nadie gana nada que no tuviera.
--  * Los guardianes siguen intactos para INSERT y UPDATE. Para DELETE se separan en
--    `<nombre>_borrado`, que salta SIEMPRE salvo con la llave abierta para esa fila.
--    Con la llave abierta decide otro disparador, private_ingress_purge_admission:
--    con el tenant cerrado en la admisión de ámbito (una fusión en curso) o
--    retirado (el origen de una fusión ya hecha: lo que quede con ese nombre lo
--    decide el dueño), el DELETE da 55000 «private_ingress_purge_scope_not_open»
--    con el tenant y el estado, y la purga deja la tabla retenida con ese motivo y
--    no con el genérico del guardián.
--
-- Los nombres no llevan el prefijo de las funciones del contrato ligado al ámbito
-- (scope_merge_v1.sql): el inventario de la fusión daría por declarada a medias, y
-- por tanto ausente, la tabla cuya política lo nombrase.

CREATE OR REPLACE FUNCTION sytue_private_ingress_purging(p text,t text,o text)
RETURNS boolean LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
DECLARE llave text:=coalesce(current_setting('app.private_ingress_purge',true),''); k jsonb;
BEGIN
 IF llave='' OR p IS NULL OR t IS NULL OR t='' OR o IS NULL
    OR coalesce(current_setting('app.tenant',true),'')<>t
    OR coalesce(current_setting('app.merge',true),'') NOT IN ('','false','off','0')
    OR coalesce(current_setting('app.maintenance',true),'') NOT IN ('','false','off','0')
    OR coalesce(current_setting('app.merge_source',true),'')<>''
    OR coalesce(current_setting('app.merge_target',true),'')<>''
    OR coalesce(current_setting('app.private_ingress_owner',true),'')<>'' THEN
  RETURN false;
 END IF;
 k:=llave::jsonb;
 IF jsonb_typeof(k) IS DISTINCT FROM 'array' OR jsonb_array_length(k)<>4
    OR k->>0 IS DISTINCT FROM 'sytue-private-ingress-purge-v1'
    OR jsonb_typeof(k->1) NOT IN ('string','null') OR jsonb_typeof(k->2)<>'string'
    OR jsonb_typeof(k->3) NOT IN ('string','null') THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_ingress_purge_key_invalid';
 END IF;
 RETURN (jsonb_typeof(k->1)='null' OR k->>1=p) AND k->>2=t
  AND (jsonb_typeof(k->3)='null' OR k->>3=o);
END;
$$;

-- Con la llave abierta, ¿puede la purga borrar de verdad la fila? Solo con su
-- tenant abierto en la admisión. Lee el control con su GUC interno, como la propia
-- admisión; sin la tabla de control (una base sin admisión) no hay nada que mirar.
CREATE OR REPLACE FUNCTION sytue_private_ingress_purge_admission() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public SET app.scope_admission_internal='on' AS $$
DECLARE estado text;
BEGIN
 IF to_regclass('public.private_scope_admission_control') IS NOT NULL THEN
  SELECT c.state INTO estado FROM public.private_scope_admission_control c WHERE c.scope_key=OLD.tenant;
  IF FOUND AND estado<>'open' THEN
   RAISE EXCEPTION USING ERRCODE='55000',MESSAGE='private_ingress_purge_scope_not_open',
    DETAIL=format('%s: %s',OLD.tenant,estado);
  END IF;
 END IF;
 RETURN OLD;
END;
$$;

DO $$
DECLARE
 tabla text;
 guardian record;
 eventos text[];
 invalidos text;
 guardianes oid[]:=array_remove(ARRAY[
  to_regprocedure('public.sytue_private_ingress_scope_guard()')::oid,
  to_regprocedure('public.sytue_private_ingress_body_guard()')::oid,
  to_regprocedure('public.sytue_private_ingress_claim_history_guard()')::oid,
  to_regprocedure('public.sytue_private_ingress_handoff_guard()')::oid,
  to_regprocedure('public.sytue_private_ingress_rejection_guard()')::oid],NULL);
BEGIN
 FOREACH tabla IN ARRAY ARRAY['private_ingress_actions','private_ingress_bodies','private_ingress_claim_history',
  'private_ingress_devices','private_ingress_handoff_rejections','private_ingress_handoffs',
  'private_ingress_key_plans','private_ingress_scopes','private_ingress_tasks'] LOOP
  IF to_regclass('public.'||tabla) IS NULL THEN
   RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_ingress_purge_table_missing',DETAIL=tabla;
  END IF;
  -- La comprobación barata delante: estas políticas se suman a la del dueño en
  -- cada lectura, y sin la llave puesta no se llega a llamar a la función.
  EXECUTE format('CREATE POLICY private_ingress_purge_read ON public.%I FOR SELECT USING ('
   'coalesce(current_setting(''app.private_ingress_purge'',true),'''')<>'''' '
   'AND public.sytue_private_ingress_purging(product,tenant,owner_sub))',tabla);
  EXECUTE format('CREATE POLICY private_ingress_purge_delete ON public.%I FOR DELETE USING ('
   'coalesce(current_setting(''app.private_ingress_purge'',true),'''')<>'''' '
   'AND public.sytue_private_ingress_purging(product,tenant,owner_sub))',tabla);
  -- Solo se sabe rehacer el guardián tal como lo crea la DDL compartida: BEFORE,
  -- por fila, sin columnas, sin condición ni argumentos, activo y sin partir. Otra
  -- forma —un guardián que otra pieza ya partió en `<nombre>_borrado`, por
  -- ejemplo— es un cambio que nadie ha revisado aquí: se para la migración, antes
  -- de tocar nada en la tabla, en vez de adivinar.
  SELECT string_agg(g.tgname,', ' ORDER BY g.tgname) INTO invalidos
   FROM pg_trigger g WHERE g.tgrelid=('public.'||tabla)::regclass AND NOT g.tgisinternal
    AND g.tgfoid=ANY(guardianes) AND g.tgtype::int & 8<>0
    AND (g.tgtype::int & 1=0 OR g.tgtype::int & 2=0 OR g.tgtype::int & 96<>0 OR g.tgqual IS NOT NULL
      OR g.tgnargs<>0 OR g.tgattr::text<>'' OR g.tgenabled<>'O' OR right(g.tgname,8)='_borrado');
  IF invalidos IS NOT NULL THEN
   RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_ingress_purge_trigger_invalid',DETAIL=tabla||': '||invalidos;
  END IF;
  FOR guardian IN SELECT g.tgname,g.tgtype::int AS tipo,g.tgfoid::regprocedure::text AS funcion
   FROM pg_trigger g WHERE g.tgrelid=('public.'||tabla)::regclass AND NOT g.tgisinternal
    AND g.tgfoid=ANY(guardianes) AND g.tgtype::int & 8<>0 AND right(g.tgname,8)<>'_borrado' ORDER BY g.tgname
  LOOP
   eventos:=array_remove(ARRAY[CASE WHEN guardian.tipo & 4<>0 THEN 'INSERT' END,CASE WHEN guardian.tipo & 16<>0 THEN 'UPDATE' END],NULL);
   EXECUTE format('DROP TRIGGER %I ON public.%I',guardian.tgname,tabla);
   IF cardinality(eventos)>0 THEN
    EXECUTE format('CREATE TRIGGER %I BEFORE %s ON public.%I FOR EACH ROW EXECUTE FUNCTION %s',
     guardian.tgname,array_to_string(eventos,' OR '),tabla,guardian.funcion);
   END IF;
   EXECUTE format('CREATE TRIGGER %I BEFORE DELETE ON public.%I FOR EACH ROW '
    'WHEN (NOT public.sytue_private_ingress_purging(OLD.product,OLD.tenant,OLD.owner_sub)) EXECUTE FUNCTION %s',
    guardian.tgname||'_borrado',tabla,guardian.funcion);
  END LOOP;
  -- Sin guardián de borrado la tabla quedaría abierta a cualquier DELETE que pasara
  -- la política del dueño: la historia se conserva, y eso se comprueba aquí.
  IF NOT EXISTS(SELECT 1 FROM pg_trigger g WHERE g.tgrelid=('public.'||tabla)::regclass AND NOT g.tgisinternal
     AND g.tgfoid=ANY(guardianes) AND g.tgtype::int & 8<>0 AND right(g.tgname,8)='_borrado') THEN
   RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_ingress_purge_guard_missing',DETAIL=tabla;
  END IF;
  EXECUTE format('CREATE TRIGGER private_ingress_purge_admission BEFORE DELETE ON public.%I FOR EACH ROW '
   'WHEN (public.sytue_private_ingress_purging(OLD.product,OLD.tenant,OLD.owner_sub)) '
   'EXECUTE FUNCTION public.sytue_private_ingress_purge_admission()',tabla);
 END LOOP;
END $$;
