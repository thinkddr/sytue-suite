-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Sytue Bases pasa a llamarse SYTUE DASHBOARDS (ADR 0103). Cambia el NOMBRE que enseñan
-- la pantalla de consentimiento y la consola; la clave (`sytue-bases`), los hosts y los
-- callbacks no: el client es clave ajena de sesiones, tokens y consentimientos (mismo
-- criterio que 0023 y 0104). Va en una migración nueva porque la 0106 ya está aplicada.
BEGIN;

UPDATE oauth_clients
SET name = 'Sytue Dashboards'
WHERE id = 'sytue-bases';

COMMIT;
