-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LA FUSIÓN VE LO QUE ESCONDEN LAS POLÍTICAS RESTRICTIVE DE ROOMS (decisión D2,
-- cabos de la tanda 9).
--
-- Una RESTRICTIVE se suma con AND a todas las demás, también a la permisiva de
-- fusión. Tres de Rooms escondían filas a la fusión:
--
--   - matrix_native_consents_consumer_contract (0068) y
--     matrix_native_consents_resource_contract (0074): con `app.merge`, los
--     consentimientos con consumidor nativo o con propósito no se veían. El gancho
--     (0088) borra los del origen con un DELETE que no los alcanzaba, el UPDATE de
--     `tenant` tampoco, el recuento de restos no los contaba, y se quedaban en la
--     organización retirada sin que nada lo dijera.
--   - matrix_storage_publications_contract (0072): la tabla está ligada al ámbito y
--     el ensayo la lee para bloquear si hay filas, pero esta política no le dejaba
--     ver ninguna. Una organización con publicaciones pasaba el ensayo, y las
--     publicaciones se quedaban atrás.
--
-- Desde ahora el inventario de la fusión juzga también las RESTRICTIVE
-- (platform/pkg/pg/fusion_restrictivas.go), y estas tres, tal como estaban, dejaban
-- a Rooms sin contrato: ninguna fusión pasaría el ensayo. Se les añade el término de
-- su contexto como OR de primer nivel, que es la forma que el inventario sabe juzgar:
--
--   - a las de los consentimientos, `app.merge='on'` en USING y WITH CHECK: la
--     fusión ya puede todo en esa tabla por su permisiva (0053), y el gancho los
--     descarta todos como hasta ahora hacía con los demás;
--   - a la de las publicaciones, la lectura del ensayo en el USING. El WITH CHECK se
--     queda como está: la fusión no escribe nunca en una tabla ligada al ámbito, y
--     el guardián de la tabla sigue negando el DELETE.
--
-- Lo que cambia para quien opera: una organización con publicaciones de
-- almacenamiento en Rooms, en el origen o en el destino, ve un bloqueo «matrix» en
-- el informe en lugar de una fusión que las dejaba atrás.

ALTER POLICY matrix_native_consents_consumer_contract ON matrix_native_consents
    USING (native_consumer = '' OR current_setting('app.matrix_native_consumer_contract', true) = '1'
           OR current_setting('app.merge', true) = 'on')
    WITH CHECK (native_consumer = '' OR current_setting('app.matrix_native_consumer_contract', true) = '1'
           OR current_setting('app.merge', true) = 'on');

ALTER POLICY matrix_native_consents_resource_contract ON matrix_native_consents
    USING (purpose = '' OR current_setting('app.matrix_resource_session_contract', true) = '1'
           OR current_setting('app.merge', true) = 'on')
    WITH CHECK (purpose = '' OR current_setting('app.matrix_resource_session_contract', true) = '1'
           OR current_setting('app.merge', true) = 'on');

ALTER POLICY matrix_storage_publications_contract ON matrix_storage_publications
    USING (current_setting('app.matrix_publication_contract', true) = '1'
           OR sytue_scope_merge_preflight(tenant));
