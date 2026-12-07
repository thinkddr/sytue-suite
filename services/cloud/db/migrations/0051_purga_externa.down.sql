-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- sytue:destructive-ok — quitar la retención de los slugs de las organizaciones
-- purgadas los deja libres con sus imágenes todavía en el registry; solo para
-- deshacer la migración en un entorno sin purgas hechas.
DROP FUNCTION IF EXISTS platform_tenant_purge_prepare(text);
DROP TABLE IF EXISTS slugs_de_tenants_purgados;
