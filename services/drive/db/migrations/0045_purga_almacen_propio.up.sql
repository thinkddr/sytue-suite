-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- EL ALMACÉN PROPIO DE UNA ORGANIZACIÓN PURGADA (ADR 0054, enmienda del
-- 2026-12-04). Lo que Drive guardaba en el almacén que la organización conectó
-- (su bucket S3, su WebDAV, su Google Drive o su OneDrive, su NAS) se queda
-- allí: es suyo y ya lo tiene, que es la devolución del art. 28.3.g del RGPD.
-- Borrarlo destruiría la única copia que conserva, con credenciales que la
-- purga además se lleva.
--
-- Lo que no es suyo es el túnel de su NAS: el sitio y el recurso que Drive creó
-- en el proxy de la plataforma, que seguían publicando `nas-<slug>.<dominio>`
-- hacia su red. Una organización nueva con el mismo slug no podría conectar el
-- suyo, y la dirección seguiría llevando al NAS de la que ya no existe. El
-- gancho anota el túnel en la orden (`tunel-nas:<slug>:<sitio>:<recurso>`) y el
-- trabajador de purga de Drive lo desmonta (service.AlmacenDePurga). Solo el
-- túnel del almacén ACTIVO: los anteriores se desmontaron al cambiar de almacén
-- (ConnectNAS, TeardownNAS), y sus ids ya podrían ser de otra organización.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    candidatos integer := 0;
    almacen    record;
    frases     text[]  := '{}';
BEGIN
    -- Solo dentro de una purga (ver el gancho de la fusión de Mail, mig. 0013).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;

    -- Los ficheros deduplicados anteriores al 2026-10-16 (mig. 0043).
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
    IF candidatos > 0 THEN
        frases := frases || format('%s fichero(s) compartido(s) entre organizaciones, candidatos al barrido de huérfanos', candidatos);
    END IF;

    SELECT kind, tunnel_site_id, tunnel_resource_id INTO almacen FROM external_storage WHERE tenant = t;
    IF FOUND THEN
        IF almacen.kind = 'nas' AND (almacen.tunnel_site_id > 0 OR almacen.tunnel_resource_id > 0) THEN
            INSERT INTO platform_tenant_purges (slug) VALUES (t) ON CONFLICT (slug) DO NOTHING;
            INSERT INTO platform_tenant_purge_keys (slug, key)
                VALUES (t, format('tunel-nas:%s:%s:%s', t, almacen.tunnel_site_id, almacen.tunnel_resource_id))
            ON CONFLICT DO NOTHING;
            frases := frases || 'el túnel de su NAS se desmonta'::text;
        END IF;
        frases := frases || format('lo que guardaba en su propio almacén (%s) se queda allí, porque es suyo', almacen.kind);
    END IF;

    IF cardinality(frases) = 0 THEN
        RETURN NULL;
    END IF;
    RETURN 'Drive: ' || array_to_string(frases, '; ');
END $$;

COMMENT ON FUNCTION platform_tenant_purge_prepare(text) IS
    'Gancho de la purga de tenant: anota los blobs compartidos que el tenant usaba y el túnel de su NAS, y avisa de que su almacén propio se queda. Lo llama pg.PurgarTenant.';
