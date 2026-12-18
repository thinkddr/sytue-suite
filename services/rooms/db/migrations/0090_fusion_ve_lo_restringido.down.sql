-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve a las tres políticas como las dejaron 0068, 0072 y 0074. No borra datos,
-- pero con el inventario que juzga las RESTRICTIVE Rooms se queda sin contrato de
-- fusión y ninguna fusión pasa el ensayo: es lo que pasaría con un binario de Sytue
-- ID nuevo contra este esquema.

ALTER POLICY matrix_native_consents_consumer_contract ON matrix_native_consents
    USING (native_consumer = '' OR current_setting('app.matrix_native_consumer_contract', true) = '1')
    WITH CHECK (native_consumer = '' OR current_setting('app.matrix_native_consumer_contract', true) = '1');

ALTER POLICY matrix_native_consents_resource_contract ON matrix_native_consents
    USING (purpose = '' OR current_setting('app.matrix_resource_session_contract', true) = '1')
    WITH CHECK (purpose = '' OR current_setting('app.matrix_resource_session_contract', true) = '1');

ALTER POLICY matrix_storage_publications_contract ON matrix_storage_publications
    USING (current_setting('app.matrix_publication_contract', true) = '1');
