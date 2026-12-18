-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Quita el contrato de la 0017. sytue_scope_merge_unregister se niega (PST01) si
-- queda alguna fila en las cuatro tablas: con datos dentro, bajar devolvería al
-- inventario unas tablas cuyo cifrado lleva el tenant, y eso no se deshace sin
-- perderlos. Todo va en la misma transacción, así que una negativa no deja los
-- disparadores de admisión a medias.
SELECT sytue_scope_merge_unregister(ARRAY['private_ingress_actions'::regclass,'private_ingress_devices'::regclass,'private_ingress_key_plans'::regclass,'private_ingress_tasks'::regclass]);
DROP TRIGGER IF EXISTS scope_bound_admission ON private_ingress_key_plans;
DROP TRIGGER IF EXISTS scope_bound_admission_commit ON private_ingress_key_plans;
DROP TRIGGER IF EXISTS scope_bound_admission ON private_ingress_devices;
DROP TRIGGER IF EXISTS scope_bound_admission_commit ON private_ingress_devices;
DROP TRIGGER IF EXISTS scope_bound_admission ON private_ingress_tasks;
DROP TRIGGER IF EXISTS scope_bound_admission_commit ON private_ingress_tasks;
DROP TRIGGER IF EXISTS scope_bound_admission ON private_ingress_actions;
DROP TRIGGER IF EXISTS scope_bound_admission_commit ON private_ingress_actions;
