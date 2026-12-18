-- SPDX-License-Identifier: Apache-2.0
-- «Lo muerto no bloquea» (decisión D2 del dueño, tanda 2; enmienda de la ADR 0091).
--
-- LA CAPTURA. Las de una época que ya no es la vigente —las que deja soltar la
-- fuente— dejan de bloquear la fusión y el renombrado de la organización, y la
-- fusión las borra del origen en la misma transacción en la que mueve el servicio,
-- con la admisión del origen cerrada (platform/pkg/pg/private_storage_merge_purge_v1.sql).
-- Su guardián inmutable pasa al v2, que solo deja pasar ese borrado.
--
-- LA ENTRADA PRIVADA DE AVISOS. En el Hub la época de la entrada es la de su fuente,
-- y soltar devuelve los avisos a legacy. Las nueve tablas private_ingress_* de una
-- época que ya está en `releases` y no es la vigente están muertas: no bloquean.
-- Pero NO se borran: no cuelgan de nada que se mueva, y su propia guarda declara
-- que la historia se conserva (todo DELETE da 55000). Se quedan con el nombre
-- retirado del origen. Una época dada de alta y no soltada sigue bloqueando.
-- sytue:private-storage-merge-purge-v1
SELECT sytue_merge_dead_install('public.hub_private_storage_snapshot'::regclass,'public.hub_private_storage_states'::regclass,'captura');
SELECT sytue_merge_dead_install('public.private_ingress_actions'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_bodies'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_claim_history'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_devices'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_handoff_rejections'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_handoffs'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_key_plans'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_scopes'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
SELECT sytue_merge_dead_install('public.private_ingress_tasks'::regclass,'public.hub_private_storage_states'::regclass,'entrada','hub',0);
