-- SPDX-License-Identifier: Apache-2.0
-- «Lo muerto no bloquea» (decisión D2 del dueño, tanda 2; enmienda de la ADR 0091).
-- Las capturas de una época que ya no es la vigente —las que deja soltar la fuente—
-- dejan de bloquear la fusión y el renombrado de la organización, y la fusión las
-- borra del origen en la misma transacción en la que mueve el servicio, con la
-- admisión del origen cerrada (platform/pkg/pg/private_storage_merge_purge_v1.sql).
-- Hasta ahora bloqueaban para siempre: llevan una FK sin cascada hacia la fila de
-- estado y un guardián que rechaza todo UPDATE y todo DELETE.
--
-- Cambia ese guardián por el v2, que solo deja pasar el DELETE de una fila muerta
-- durante la purga de una fusión. Una captura de la época vigente sigue intocable.
--
-- En Calendar son dos tablas: la captura y los alias verificados de la época
-- (calendar_private_storage_aliases), que solo sirven para enrutar la entrada de
-- esa época. Un alias de una época soltada no enruta nada: el servicio solo los lee
-- con la época vigente de la fila de estado (internal/store/private_source.go).
-- sytue:private-storage-merge-purge-v1
SELECT sytue_merge_dead_install('public.calendar_private_storage_aliases'::regclass,'public.calendar_private_storage_states'::regclass,'captura');
SELECT sytue_merge_dead_install('public.calendar_private_storage_snapshot'::regclass,'public.calendar_private_storage_states'::regclass,'captura');
