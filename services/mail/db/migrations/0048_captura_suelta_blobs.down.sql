-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Deshace 0048. Se niega si deshacerla perdería algo:
--   * una baja pendiente en `blob_refs_retenidas` es una referencia que nadie
--     restaría ya: el contador se quedaría alto y el objeto en el almacén;
--   * un .eml compartido en `mail_private_purge_objects` es un correo sin
--     referencias que aún no se ha borrado; la restricción de 0047 no lo admite y el
--     trabajador anterior no sabría borrarlo.
-- La cola se mira en mantenimiento: con la RLS forzada, sin una política que la deje
-- ver, la comprobación no vería nada y la bajada seguiría.
DO $$
DECLARE pendientes bigint; compartidas bigint;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT count(*) INTO pendientes FROM blob_refs_retenidas;
 SELECT count(*) INTO compartidas FROM mail_private_purge_objects WHERE key LIKE 'shared/%';
 PERFORM set_config('app.maintenance','',true);
 IF pendientes>0 OR compartidas>0 THEN
  RAISE EXCEPTION 'blob_refs_retenidas guarda % baja(s) pendiente(s) y mail_private_purge_objects % .eml compartido(s) por borrar: deshacer la 0048 los perdería', pendientes, compartidas
   USING ERRCODE='55000',
         HINT='Espera a que se borren las capturas que retienen esas claves y a que el trabajador de Mail vacíe la cola, o decide a mano qué hacer con ellas.';
 END IF;
END $$;

-- El gancho de la purga del tenant como lo dejó la 0041.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    mensajes integer := 0;
    cerradas integer := 0;
    propias  integer := 0;
    sin_referencias text[];
BEGIN
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;
    BEGIN
        WITH refs AS (
            SELECT blob_key AS key, count(*) AS n FROM messages
            WHERE tenant = t AND blob_key LIKE 'shared/%'
              AND blob_key NOT LIKE 'shared/mensajes/' || t || '/%'
            GROUP BY blob_key
        ), borrados AS (
            DELETE FROM messages WHERE tenant = t RETURNING 1
        ), bajadas AS (
            UPDATE blob_refs b SET refs = GREATEST(b.refs - r.n, 0)
              FROM refs r WHERE b.key = r.key
            RETURNING b.key, b.refs
        )
        SELECT (SELECT count(*) FROM borrados),
               coalesce((SELECT array_agg(key) FROM bajadas WHERE refs = 0), '{}')
          INTO mensajes, sin_referencias;

        IF cardinality(sin_referencias) > 0 THEN
            INSERT INTO platform_tenant_purges (slug) VALUES (t) ON CONFLICT (slug) DO NOTHING;
            INSERT INTO platform_tenant_purge_keys (slug, key)
                SELECT t, k FROM unnest(sin_referencias) k ON CONFLICT DO NOTHING;
            DELETE FROM blob_refs WHERE key = ANY (sin_referencias) AND refs = 0;
            GET DIAGNOSTICS cerradas = ROW_COUNT;
        END IF;

        DELETE FROM blob_refs WHERE key LIKE 'shared/mensajes/' || t || '/%';
        GET DIAGNOSTICS propias = ROW_COUNT;
    EXCEPTION WHEN SQLSTATE 'PST01' THEN
        RAISE EXCEPTION 'el correo del tenant está en el almacenamiento privado y su fuente sigue retenida: %', SQLERRM
            USING ERRCODE = 'PTP01';
    END;
    IF mensajes = 0 AND cerradas = 0 AND propias = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('Mail: %s mensaje(s) borrados; %s .eml compartido(s) entre organizaciones sin más referencias, '
        'y %s de la organización, a borrar del almacén', mensajes, cerradas, propias);
END $$;
DROP FUNCTION mail_blob_compartido_sin_referencias(text);

DROP TRIGGER mail_private_source_suelta_blobs ON mail_private_storage_source;
DROP FUNCTION mail_private_source_suelta_blobs();
DROP FUNCTION mail_blob_compartido_usos(text);
ALTER TABLE mail_private_purge_objects DROP CONSTRAINT mail_private_purge_objects_key_check;
ALTER TABLE mail_private_purge_objects ADD CONSTRAINT mail_private_purge_objects_key_check
    CHECK (key ~ '^private-ingress/mail/[A-Za-z0-9_-]{1,128}\.age$');
DROP TABLE blob_refs_retenidas;
