-- SPDX-License-Identifier: Apache-2.0
-- Bajada de private_ingress_purge_v1.sql: cada guardián vuelve a rechazar todo
-- DELETE desde su disparador original, y se quitan el disparador de la admisión, las
-- dos políticas y las dos funciones de la purga. No borra ni reescribe ninguna fila:
-- lo único que desaparece es la puerta, y con ella la purga vuelve a no ver la
-- entrada privada.
--
-- Y por eso se niega si queda alguna fila en la entrada (tanda 9, 2026-12-14). Sin
-- la puerta, la purga del tenant vuelve a no verla —la cuenta como cero, da la base
-- por vacía y la marca terminada, y nada vuelve a pasar por esa organización— y la
-- supresión de una persona ya no puede borrarla: lo que quedara se quedaría para
-- siempre sin que nada lo dijera. Con las tablas vacías no se pierde nada. Vale para
-- todas las bases que la expanden (Hub 0021, Mail 0047, Calendar 0034).
--
-- Las filas se cuentan con la RLS forzada levantada un momento en cada tabla: con
-- ella, el dueño que migra no tiene ninguna política que le deje verlas y la
-- comprobación no vería nada. Se vuelve a forzar en la misma transacción, y si la
-- bajada se niega, el ROLLBACK lo deja todo como estaba.
--
-- Al negarse, golang-migrate ya ha apuntado la versión ANTERIOR como sucia (la
-- apunta antes de ejecutar la bajada), aunque el esquema sigue con la puerta: lo
-- que se fuerza es la versión de esta migración, nunca la anterior. Con la
-- anterior, el siguiente arranque volvería a aplicar la subida sobre la puerta que
-- sigue puesta, fallaría (42710) y el servicio no arrancaría.
DO $$
DECLARE
 tablas text[]:=ARRAY['private_ingress_actions','private_ingress_bodies','private_ingress_claim_history',
  'private_ingress_devices','private_ingress_handoff_rejections','private_ingress_handoffs',
  'private_ingress_key_plans','private_ingress_scopes','private_ingress_tasks'];
 tabla text;
 forzada boolean;
 n bigint;
 total bigint:=0;
 detalle text:='';
 separado record;
 original record;
 eventos text[];
 nombre text;
BEGIN
 FOREACH tabla IN ARRAY tablas LOOP
  CONTINUE WHEN to_regclass('public.'||tabla) IS NULL;
  SELECT c.relforcerowsecurity INTO forzada FROM pg_class c WHERE c.oid=('public.'||tabla)::regclass;
  IF forzada THEN
   EXECUTE format('ALTER TABLE public.%I NO FORCE ROW LEVEL SECURITY',tabla);
  END IF;
  EXECUTE format('SELECT count(*) FROM public.%I',tabla) INTO n;
  IF forzada THEN
   EXECUTE format('ALTER TABLE public.%I FORCE ROW LEVEL SECURITY',tabla);
  END IF;
  IF n>0 THEN
   total:=total+n;
   detalle:=detalle||CASE WHEN detalle='' THEN '' ELSE ', ' END||format('%s: %s',tabla,n);
  END IF;
 END LOOP;
 IF total>0 THEN
  RAISE EXCEPTION USING ERRCODE='55000',MESSAGE='private_ingress_purge_rows_present',
   DETAIL=format('%s fila(s) en la entrada privada de la base %s (%s): sin la puerta de su purga, ni la purga del tenant ni la supresión podrían borrarlas', total, current_database(), detalle),
   HINT='No se baja con entrada dentro, y no se purga nada para poder bajarla: si hay que volver atrás, despliega una versión del servicio que conserve esta migración (Hub 0021, Mail 0047, Calendar 0034). golang-migrate ha dejado la versión anterior como sucia aunque el esquema no ha cambiado: fuerza la de esta migración (migrate force 34 en Calendar, 21 en el Hub, 47 en Mail), nunca la anterior, o el siguiente arranque volverá a aplicar la subida y el servicio no arrancará.';
 END IF;

 FOREACH tabla IN ARRAY tablas LOOP
  CONTINUE WHEN to_regclass('public.'||tabla) IS NULL;
  FOR separado IN SELECT g.tgname,g.tgfoid::regprocedure::text AS funcion FROM pg_trigger g
   WHERE g.tgrelid=('public.'||tabla)::regclass AND NOT g.tgisinternal AND right(g.tgname,8)='_borrado'
     AND pg_get_triggerdef(g.oid) LIKE '%sytue_private_ingress_purging%' ORDER BY g.tgname
  LOOP
   nombre:=left(separado.tgname,length(separado.tgname)-8);
   eventos:=ARRAY['DELETE'];
   SELECT g.tgtype::int AS tipo INTO original FROM pg_trigger g
    WHERE g.tgrelid=('public.'||tabla)::regclass AND NOT g.tgisinternal AND g.tgname=nombre;
   IF FOUND THEN
    eventos:=array_remove(ARRAY[CASE WHEN original.tipo & 4<>0 THEN 'INSERT' END,CASE WHEN original.tipo & 16<>0 THEN 'UPDATE' END],NULL)||eventos;
    EXECUTE format('DROP TRIGGER %I ON public.%I',nombre,tabla);
   END IF;
   EXECUTE format('DROP TRIGGER %I ON public.%I',separado.tgname,tabla);
   EXECUTE format('CREATE TRIGGER %I BEFORE %s ON public.%I FOR EACH ROW EXECUTE FUNCTION %s',
    nombre,array_to_string(eventos,' OR '),tabla,separado.funcion);
  END LOOP;
  EXECUTE format('DROP TRIGGER IF EXISTS private_ingress_purge_admission ON public.%I',tabla);
  EXECUTE format('DROP POLICY IF EXISTS private_ingress_purge_delete ON public.%I',tabla);
  EXECUTE format('DROP POLICY IF EXISTS private_ingress_purge_read ON public.%I',tabla);
 END LOOP;
END $$;
DROP FUNCTION IF EXISTS sytue_private_ingress_purge_admission();
DROP FUNCTION IF EXISTS sytue_private_ingress_purging(text,text,text);
