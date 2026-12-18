-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Deshace 0052. SE NIEGA si mail_prefijo_real guarda alguna fila: es lo único que
-- dice bajo qué organización está el objeto de una clave propia que pasó por una
-- fusión. Sin ella, la purga de su mensaje la mandaría borrar bajo el nombre del
-- destino, donde no está, y el objeto se quedaría para siempre sin que nadie
-- supiera dónde. Se mira en mantenimiento: con la RLS forzada, sin una política que
-- la deje ver, la comprobación no vería nada y la bajada seguiría.
--
-- Las filas no se quedan para siempre: el trabajador de Mail borra la de cada objeto
-- que borra bajo su organización anotada, y la purga de la organización que usa la
-- clave borra las suyas. Lo que impide bajar es lo que aún no se ha borrado, y el
-- HINT lo dice así.
DO $$
DECLARE anotadas bigint;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT count(*) INTO anotadas FROM mail_prefijo_real;
 PERFORM set_config('app.maintenance','',true);
 IF anotadas>0 THEN
  RAISE EXCEPTION 'mail_prefijo_real guarda % clave(s) propia(s) con su prefijo real: deshacer la 0052 perdería dónde está su objeto', anotadas
   USING ERRCODE='55000',
         HINT='Una fila se va sola cuando el trabajador de Mail borra su objeto bajo la organización anotada o cuando se purga la organización que usa la clave; las que quedan son de objetos que siguen en el almacén (su mensaje vive, una captura o una retención lo guarda, o no se sabe dónde está). Para deshacer antes, decide a mano qué hacer con el objeto de cada clave, borra su fila en mantenimiento (app.maintenance=on) y repite.';
 END IF;
END $$;

-- La función de la 0050, como estaba.
CREATE OR REPLACE FUNCTION mail_clave_propia_retenida(k text) RETURNS boolean LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE t text := coalesce(current_setting('app.tenant', true), '');
BEGIN
 IF NOT public.mail_private_storage_retains_blob(k) THEN
  RETURN false;
 END IF;
 IF t ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'
    AND k ~ '^messages/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[A-Za-z0-9_-]{1,128}\.eml$' THEN
  INSERT INTO public.mail_claves_propias_retenidas (slug, key) VALUES (t, k) ON CONFLICT (slug, key) DO NOTHING;
 END IF;
 RETURN true;
END;
$$;

-- El gancho de la fusión de la 0013, como estaba.
CREATE OR REPLACE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    buzones integer;
BEGIN
    -- SOLO dentro de una fusión, y esto NO es decorativo: la RLS por sí sola no
    -- protege esta función. Una conexión normal de la aplicación lleva su
    -- `app.tenant` fijado y por tanto VE sus propias filas, así que sin esta
    -- guarda bastaba con llamar a platform_merge_prepare('mi-org','mi-org')
    -- para que una organización se borrase su propia autoridad y todos sus
    -- certificados. Un GRANT no lo evita: la fusión usa las MISMAS credenciales
    -- que el servicio (por diseño, ver el encabezado de internal/merge), así que
    -- lo único que distingue de verdad a una fusión es `app.merge`, que solo fija
    -- pg.InMergeTx.
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    -- Fusionar una organización consigo misma no es una fusión: es borrarle el
    -- S/MIME. El motor no lo hace, pero el coste de rechazarlo es una línea.
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;

    -- Sin autoridad en el destino no hay conflicto: mover es lo correcto.
    IF NOT EXISTS (SELECT 1 FROM smime_authorities WHERE tenant = target) THEN
        RETURN NULL;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM smime_authorities WHERE tenant = source) THEN
        RETURN NULL;
    END IF;

    DELETE FROM smime_identities WHERE tenant = source;
    GET DIAGNOSTICS buzones = ROW_COUNT;
    DELETE FROM smime_authorities WHERE tenant = source;

    RETURN format(
        'S/MIME: descartada la autoridad de %s (el destino ya tiene la suya); '
        '%s buzón(es) re-emitirán su certificado bajo la autoridad de %s al enviar su próximo correo',
        source, buzones, target);
END $$;
COMMENT ON FUNCTION platform_merge_prepare(text, text) IS
    'Gancho de fusión de organizaciones: retira el material S/MIME que se queda sin anclaje. Lo llama services/id/internal/merge.';

-- El gancho de la purga del tenant de la 0048, como estaba.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    mensajes integer := 0;
    cerradas integer := 0;
    propias  integer := 0;
    sin_referencias text[];
BEGIN
    -- Solo dentro de una purga: con su `app.tenant`, una transacción normal de la
    -- aplicación vería sus mensajes y podría borrárselos llamando a esto.
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;
    BEGIN
        -- Todo en una sentencia: las CTE leen la misma foto, así que las
        -- referencias se cuentan sobre los mensajes de antes de borrarlos.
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

        -- Las que se quedan en cero no se borran aquí: el contador puede ir corto
        -- (una copia IMAP sin contar), y otra organización, o la captura de
        -- alguien, puede seguir usándolas. El trabajador de Mail las cuenta todas
        -- con la fila bloqueada antes de borrar (store.BorradoDeObjetosPrivados).
        IF cardinality(sin_referencias) > 0 THEN
            INSERT INTO mail_private_purge_objects (slug, key)
                SELECT t, k FROM unnest(sin_referencias) k ON CONFLICT DO NOTHING;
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
        'a la cola del trabajador de Mail, que los borra si nadie los usa; y %s de la organización, a borrar del almacén',
        mensajes, cerradas, propias);
END $$;

DROP TABLE mail_prefijo_real;
