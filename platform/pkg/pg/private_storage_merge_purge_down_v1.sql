-- SPDX-License-Identifier: Apache-2.0
-- Bajada de «lo muerto no bloquea» (D2, tanda 2). La migración de bajada de cada
-- servicio llama antes a sytue_merge_dead_uninstall por cada tabla que declaró;
-- aquí solo se retira lo compartido, y únicamente si ya no queda ninguna regla:
-- quitar las funciones con una política que las nombra fallaría a medias.
DO $do$
BEGIN
 IF to_regclass('public.sytue_merge_dead_rules') IS NOT NULL
    AND EXISTS(SELECT 1 FROM public.sytue_merge_dead_rules) THEN
  RAISE EXCEPTION USING ERRCODE='22023',MESSAGE='private_storage_merge_purge_retained';
 END IF;
END
$do$;
DROP FUNCTION IF EXISTS sytue_private_storage_purge_departed(regclass,text,text,text);
DROP FUNCTION IF EXISTS sytue_merge_purge_dead(text);
DROP FUNCTION IF EXISTS sytue_merge_dead_uninstall(regclass);
DROP FUNCTION IF EXISTS sytue_merge_dead_install(regclass,regclass,text,text,int,text);
DROP FUNCTION IF EXISTS sytue_merge_dead_swap(regclass,regprocedure,regprocedure);
DROP FUNCTION IF EXISTS sytue_private_storage_snapshot_immutable_v2();
DROP FUNCTION IF EXISTS sytue_merge_row_dead(regclass,text,text,uuid,text);
DROP FUNCTION IF EXISTS sytue_dead_purge_open(regclass,text,text);
DROP FUNCTION IF EXISTS sytue_departed_purging(regclass,text,text);
DROP FUNCTION IF EXISTS sytue_departed_purge_key(text,text);
DROP FUNCTION IF EXISTS sytue_merge_dead_visible(text);
DROP FUNCTION IF EXISTS sytue_merge_purging(text);
DROP TABLE IF EXISTS sytue_merge_dead_rules;
