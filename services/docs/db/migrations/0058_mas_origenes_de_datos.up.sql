-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Dos orígenes de datos más en Calcus: `mysql` (MySQL y MariaDB) y `sqlserver` (SQL Server
-- y Azure SQL), ADR 0103. Solo se ENSANCHA la lista, como en la 0026.
ALTER TABLE data_connections DROP CONSTRAINT IF EXISTS data_connections_kind_chk;
ALTER TABLE data_connections ADD CONSTRAINT data_connections_kind_chk
    CHECK (kind IN ('rest', 'postgres', 'mysql', 'sqlserver', 'gateway', 'bases'));
