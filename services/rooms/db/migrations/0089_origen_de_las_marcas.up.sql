-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- DE DÓNDE VIENE CADA MARCA DEL CICLO DE VIDA DE MATRIX Y A QUÉ FILA VUELVE
-- (ADR 0087, quinta enmienda del 2026-12-14).
--
-- Una retirada se marca en el espejo (matrix_identity_access para la cuenta,
-- matrix_tenant_access para su paso por una organización) antes de llamar a
-- Synapse. Si Sytue ID la espera para decidir (una orden síncrona) y Synapse no
-- la aplica, Rooms deshace la marca. Hasta aquí la fila de antes solo la sabía
-- la petición que marcó, en memoria, y eso dejaba dos huecos:
--
--   - Dos suspensiones síncronas seguidas que fallan: la segunda guardaba como
--     «la de antes» la marca de la primera, y al deshacerse volvía a ella, que
--     negaba hasta que llegaran las compensaciones de Sytue ID.
--   - Una marca que otra deshizo para volver a ella ya no se podía deshacer: su
--     huella (el xmin) era otra.
--
-- Ahora cada marca guarda en su fila:
--
--   - marca_origen: 'sincrona' si la puso una orden que Sytue ID espera y
--     compensa; 'decidida' si la puso una que ya está decidida (el outbox, o un
--     Sytue ID anterior a la cabecera), o si una retirada decidida se dio por
--     entregada sobre ella. NULL si la fila no es una marca.
--   - marca_huella: el xmin de la escritura que la dejó deshacible. Solo se
--     deshace mientras siga siendo el xmin de la fila: cualquier otra escritura,
--     también la de una réplica que aún no conoce estas columnas, la cambia.
--   - antes_status, antes_version, antes_applied y antes_origen: la fila a la que
--     vuelve si se deshace. Si la de antes era una síncrona que después se
--     retiró sin que Synapse la aplicara, esa orden la reescribe con la suya, y
--     así deshacer la segunda vuelve a lo que había antes de la primera.
--
-- Son columnas nuevas y sin valor por omisión: añadirlas no reescribe la tabla.
-- Las filas que ya existen quedan sin origen, como marcas que no se deshacen,
-- que es lo que eran.
ALTER TABLE matrix_identity_access
    ADD COLUMN marca_origen  text,
    ADD COLUMN marca_huella  text,
    ADD COLUMN antes_status  text,
    ADD COLUMN antes_version bigint,
    ADD COLUMN antes_applied boolean,
    ADD COLUMN antes_origen  text,
    ADD CONSTRAINT matrix_identity_access_marca_origen CHECK (marca_origen IN ('sincrona','decidida')),
    ADD CONSTRAINT matrix_identity_access_antes_status CHECK (antes_status IN ('active','suspended','deleted')),
    ADD CONSTRAINT matrix_identity_access_antes_version CHECK (antes_version >= 0),
    ADD CONSTRAINT matrix_identity_access_antes_origen CHECK (antes_origen IN ('sincrona','decidida')),
    ADD CONSTRAINT matrix_identity_access_antes_entera CHECK (
        (antes_status IS NULL) = (antes_version IS NULL)
        AND (antes_status IS NULL) = (antes_applied IS NULL)
        AND (antes_origen IS NULL OR antes_status IS NOT NULL));

ALTER TABLE matrix_tenant_access
    ADD COLUMN marca_origen  text,
    ADD COLUMN marca_huella  text,
    ADD COLUMN antes_status  text,
    ADD COLUMN antes_version bigint,
    ADD COLUMN antes_applied boolean,
    ADD COLUMN antes_origen  text,
    ADD CONSTRAINT matrix_tenant_access_marca_origen CHECK (marca_origen IN ('sincrona','decidida')),
    ADD CONSTRAINT matrix_tenant_access_antes_status CHECK (antes_status IN ('active','removed')),
    ADD CONSTRAINT matrix_tenant_access_antes_version CHECK (antes_version >= 0),
    ADD CONSTRAINT matrix_tenant_access_antes_origen CHECK (antes_origen IN ('sincrona','decidida')),
    ADD CONSTRAINT matrix_tenant_access_antes_entera CHECK (
        (antes_status IS NULL) = (antes_version IS NULL)
        AND (antes_status IS NULL) = (antes_applied IS NULL)
        AND (antes_origen IS NULL OR antes_status IS NOT NULL));

-- El gancho de la fusión (platform_merge_prepare, 0088) copia status, version y
-- applied de una organización a otra y no estas columnas. No hace falta: esa
-- escritura cambia el xmin de la fila, y una marca cuya huella ya no es su xmin
-- no se deshace. Lo que queda en ellas es historia, no una orden.
