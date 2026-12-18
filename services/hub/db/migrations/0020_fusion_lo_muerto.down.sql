-- SPDX-License-Identifier: Apache-2.0
-- Vuelve al guardián v1 de la captura y quita las reglas de «lo muerto no
-- bloquea». Lo que la fusión ya borró no vuelve: eran copias que nadie podía leer.
SELECT sytue_merge_dead_uninstall('public.private_ingress_tasks'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_scopes'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_key_plans'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_handoffs'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_handoff_rejections'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_devices'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_claim_history'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_bodies'::regclass);
SELECT sytue_merge_dead_uninstall('public.private_ingress_actions'::regclass);
SELECT sytue_merge_dead_uninstall('public.hub_private_storage_snapshot'::regclass);
-- sytue:private-storage-merge-purge-down-v1
