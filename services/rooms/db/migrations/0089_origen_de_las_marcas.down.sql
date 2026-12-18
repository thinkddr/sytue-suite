-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Quita el origen y la fila de antes de las marcas del ciclo de vida de Matrix.
--
-- Se niega mientras quede alguna marca síncrona sin resolver (sin aplicar y aún
-- deshacible): bajar se llevaría la fila a la que vuelve, y la orden que la puso,
-- si después falla, ya no podría deshacerla con lo que sabe. Hay que esperar a
-- que Synapse la aplique o a que Sytue ID la compense, y repetir. Lo demás que
-- guardan estas columnas es historia, no una orden: no se pierde nada que haga
-- falta.
--
-- matrix_identity_access solo se ve en mantenimiento y matrix_tenant_access, con
-- una organización o dentro de una fusión: se mira con las dos y se dejan como
-- estaban.
DO $$
DECLARE
    mantenimiento text := coalesce(current_setting('app.maintenance', true), '');
    fusion        text := coalesce(current_setting('app.merge', true), '');
    pendientes    bigint;
BEGIN
    PERFORM set_config('app.maintenance', 'on', true);
    PERFORM set_config('app.merge', 'on', true);
    SELECT (SELECT count(*) FROM matrix_identity_access
             WHERE marca_origen = 'sincrona' AND marca_huella = xmin::text AND NOT applied AND status <> 'active')
         + (SELECT count(*) FROM matrix_tenant_access
             WHERE marca_origen = 'sincrona' AND marca_huella = xmin::text AND NOT applied AND status <> 'active')
      INTO pendientes;
    PERFORM set_config('app.maintenance', mantenimiento, true);
    PERFORM set_config('app.merge', fusion, true);
    IF pendientes > 0 THEN
        RAISE EXCEPTION 'Rooms 0089: quedan % marcas de retiradas síncronas sin resolver; bajar perdería la fila a la que vuelven. Espera a que Synapse las aplique o a que Sytue ID las compense y repite.', pendientes
            USING ERRCODE = '55000';
    END IF;
END $$;

ALTER TABLE matrix_tenant_access
    DROP CONSTRAINT matrix_tenant_access_antes_entera,
    DROP CONSTRAINT matrix_tenant_access_antes_origen,
    DROP CONSTRAINT matrix_tenant_access_antes_version,
    DROP CONSTRAINT matrix_tenant_access_antes_status,
    DROP CONSTRAINT matrix_tenant_access_marca_origen,
    DROP COLUMN antes_origen,
    DROP COLUMN antes_applied,
    DROP COLUMN antes_version,
    DROP COLUMN antes_status,
    DROP COLUMN marca_huella,
    DROP COLUMN marca_origen;

ALTER TABLE matrix_identity_access
    DROP CONSTRAINT matrix_identity_access_antes_entera,
    DROP CONSTRAINT matrix_identity_access_antes_origen,
    DROP CONSTRAINT matrix_identity_access_antes_version,
    DROP CONSTRAINT matrix_identity_access_antes_status,
    DROP CONSTRAINT matrix_identity_access_marca_origen,
    DROP COLUMN antes_origen,
    DROP COLUMN antes_applied,
    DROP COLUMN antes_version,
    DROP COLUMN antes_status,
    DROP COLUMN marca_huella,
    DROP COLUMN marca_origen;
