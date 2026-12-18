-- SPDX-License-Identifier: Apache-2.0
-- Vuelve al guardián v1 de las capturas y quita las reglas de «lo muerto no
-- bloquea». Lo que la fusión ya borró no vuelve: eran copias que nadie podía leer.
DROP TRIGGER IF EXISTS drive_private_source_blob_purged ON drive_private_storage_source_blobs;
DROP FUNCTION IF EXISTS drive_private_source_blob_purged();
SELECT sytue_merge_dead_uninstall('public.drive_private_storage_snapshot'::regclass);
SELECT sytue_merge_dead_uninstall('public.drive_private_storage_source_blobs'::regclass);
-- sytue:private-storage-merge-purge-down-v1
