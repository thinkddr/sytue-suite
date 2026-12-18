-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve al gancho de la mig. 0043: los blobs compartidos sí, el túnel del NAS
-- no. Los túneles ya anotados en órdenes abiertas se quedan en la cola.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    candidatos integer := 0;
BEGIN
    -- Solo dentro de una purga (ver el gancho de la fusión de Mail, mig. 0013).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;
    INSERT INTO blobs_candidatos (storage_key)
        SELECT DISTINCT k.storage_key FROM (
            SELECT storage_key FROM files WHERE tenant = t
            UNION ALL
            SELECT storage_key FROM file_versions WHERE tenant = t
        ) k
        WHERE k.storage_key LIKE 'shared/drive/%'
          AND k.storage_key NOT LIKE 'shared/drive/' || t || '/%'
    ON CONFLICT (storage_key) DO NOTHING;
    GET DIAGNOSTICS candidatos = ROW_COUNT;
    IF candidatos = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('Drive: %s fichero(s) compartido(s) entre organizaciones, candidatos al barrido de huérfanos', candidatos);
END $$;

COMMENT ON FUNCTION platform_tenant_purge_prepare(text) IS
    'Gancho de la purga de tenant: anota los blobs compartidos que el tenant usaba. Lo llama pg.PurgarTenant.';
