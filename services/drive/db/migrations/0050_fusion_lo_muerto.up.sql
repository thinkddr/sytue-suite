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
-- En Drive son dos tablas y una cuelga de la otra: source_blobs tiene una FK hacia
-- la captura de su fila, así que se borra primero (rango 1) y la captura después
-- (rango 2). Las dos llevan la misma época, así que mueren a la vez.
-- sytue:private-storage-merge-purge-v1
SELECT sytue_merge_dead_install('public.drive_private_storage_source_blobs'::regclass,'public.drive_private_storage_states'::regclass,'captura',NULL,1);
SELECT sytue_merge_dead_install('public.drive_private_storage_snapshot'::regclass,'public.drive_private_storage_states'::regclass,'captura',NULL,2);

-- Una fila de source_blobs es lo que retiene en el almacén el objeto de un fichero
-- ya borrado (blobReferenced, PurgarBlobsCandidatos). Al purgarla, una clave
-- COMPARTIDA (shared/…, la de los ficheros deduplicados) pasa a candidata del
-- barrido de huérfanos, que vuelve a mirar la referencia global (ficheros,
-- versiones y otras capturas de cualquier organización) antes de borrar nada: si un
-- fichero movido al destino la sigue usando, se queda.
--
-- SOLO LAS COMPARTIDAS. Ese barrido es el de las claves compartidas: borra sin
-- organización (tenancy.Tenant{}) y solo sabe dónde está una clave que empieza por
-- shared/. Una clave propia, relativa a la organización, la buscaría en
-- «tenants//<clave>» y daría el candidato por hecho con el objeto todavía en su
-- sitio; una del almacén externo de la organización fallaría cada vez y, con
-- bastantes, taparía al resto de la cola (que va por orden de llegada). Esas dos se
-- quedan donde están, como el resto de los objetos propios del origen: se pierde
-- espacio, no datos.
CREATE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
BEGIN
 IF OLD.storage_key LIKE 'shared/%' THEN
  INSERT INTO public.blobs_candidatos(storage_key) VALUES(OLD.storage_key) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;
CREATE TRIGGER drive_private_source_blob_purged AFTER DELETE ON drive_private_storage_source_blobs
 FOR EACH ROW EXECUTE FUNCTION drive_private_source_blob_purged();
