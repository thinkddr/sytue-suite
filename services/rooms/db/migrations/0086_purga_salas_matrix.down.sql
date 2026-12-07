-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve al gancho de la mig 0084: la confianza sí, las salas no. Las salas ya
-- anotadas en órdenes abiertas se quedan en la cola; sin esta versión el
-- trabajador las sigue borrando igual.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    politicas integer := 0;
BEGIN
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;
    UPDATE politica_contacto_externo
        SET confianza = array_remove(confianza, t)
        WHERE tenant <> t AND t = ANY (confianza);
    GET DIAGNOSTICS politicas = ROW_COUNT;
    IF politicas = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('Rooms: retirada de la lista de confianza de %s organización(es)', politicas);
END $$;

COMMENT ON FUNCTION platform_tenant_purge_prepare(text) IS
    'Gancho de la purga de tenant: quita el slug purgado de la confianza de las demás organizaciones. Lo llama pg.PurgarTenant.';
