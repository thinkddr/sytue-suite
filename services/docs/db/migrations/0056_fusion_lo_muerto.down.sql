-- SPDX-License-Identifier: Apache-2.0
-- Vuelve al guardián v1 de las capturas y quita las reglas de «lo muerto no
-- bloquea». Lo que la fusión ya borró no vuelve: eran copias que nadie podía leer.
SELECT sytue_merge_dead_uninstall('public.slides_private_storage_snapshot'::regclass);
SELECT sytue_merge_dead_uninstall('public.sheets_private_storage_snapshot'::regclass);
SELECT sytue_merge_dead_uninstall('public.docs_private_storage_snapshot'::regclass);
-- sytue:private-storage-merge-purge-down-v1
