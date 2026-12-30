-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve el nombre de visualización del cliente OIDC a «Sytue Bases».
BEGIN;

UPDATE oauth_clients
SET name = 'Sytue Bases'
WHERE id = 'sytue-bases';

COMMIT;
