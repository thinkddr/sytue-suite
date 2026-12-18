-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- DÓNDE ESTÁ EL CORREO PROPIO QUE LLEGÓ POR UNA FUSIÓN (tanda 11, O6).
--
-- Los objetos de Mail no cambian de prefijo al fusionar ni al renombrar: el motor
-- mueve las filas y nada más. Un mensaje con clave PROPIA
-- (`messages/<cuenta>/<id>.eml`: los anteriores a la deduplicación y lo que se
-- envía) que pasa del origen al destino sigue apuntando a un objeto bajo
-- tenants/<origen>/. Al purgarlo, mail_clave_propia_retenida (0050) lo anotaba con
-- la organización de quien purga, y soltarBlobs lo devolvía para que quien llama
-- lo borrara bajo esa misma organización: el destino. Bajo el destino no hay nada,
-- el borrado «salía bien» y el objeto se quedaba para siempre. Fuga, no pérdida.
--
-- Hoy está latente: la única llamada a soltarBlobs es Store.PurgeDeleted, que no
-- tiene planificador (la papelera de Mail no se vacía sola). Se arregla ahora para
-- que no aparezca el día que se encienda.
--
-- Como en Drive (0052):
--
--  1. mail_prefijo_real dice, por clave propia, bajo qué organización está su
--     objeto. La escribe el gancho de la fusión ANTES de que el motor mueva las
--     filas: las claves de los mensajes y de la cola de salida del origen, con el
--     nombre del origen. Una clave ya anotada (llegó al origen por otra fusión) se
--     queda como estaba: su objeto sigue donde se subió. Una que también usa el
--     destino es ambigua y se anota sin organización (NULL: no se sabe), salvo si
--     ya estaba anotada con el origen, que es la segunda pasada de esta misma
--     fusión (lo que renació en el origen). Una clave que no está en la tabla está
--     bajo el nombre de la fila que la usa: solo una fusión mueve filas. No se llama
--     `tenant` a propósito: con ese nombre la fusión la reescribiría al destino, que
--     es justo lo que no cambia, y la purga del tenant la borraría.
--
--  2. mail_clave_propia_retenida usa lo anotado. Si la clave está bajo otra
--     organización y ninguna captura la retiene, va a la cola del trabajador con esa
--     organización, y quien purga no la borra: el trabajador mira antes el uso en
--     todas las organizaciones, las capturas y la retención legal de la cuenta
--     (también con los nombres que hoy tiene la organización anotada), y borra bajo
--     el prefijo correcto. Si una captura la retiene, se anota con esa organización
--     y no con la de quien purga. Si no se sabe dónde está, ni se borra ni se
--     encola: en la duda no se borra (fuga, no pérdida).
--
--  3. Las anotaciones se van con su objeto. El trabajador de Mail borra la fila
--     cuando borra el objeto bajo la organización anotada
--     (store.soltarClavePropia), y la purga de la organización que usa la clave
--     borra las de sus mensajes y su cola de salida (el gancho de abajo): su orden
--     barre el prefijo de la organización y el de cada nombre que absorbió, que es
--     donde están esos objetos. Sin esto la tabla solo crecería, guardaría para
--     siempre identificadores de organizaciones ya purgadas y su bajada se negaría
--     siempre.
--
-- LO FUSIONADO ANTES DE ESTA MIGRACIÓN no está anotado. Mientras no haya otra
-- fusión, su purga lo trata como antes: lo manda borrar bajo la organización de
-- quien purga, donde no está, y su objeto se queda bajo el origen. En la siguiente
-- fusión el gancho no sabe distinguirlo de lo nativo y lo anota con el nombre de
-- esa organización intermedia, que tampoco es el suyo: el trabajador lo borra bajo
-- ese nombre, no encuentra nada (para el almacén no es un error) y da la fila por
-- cerrada. En los dos casos es una fuga y no una pérdida: el objeto solo se va con
-- la purga del destino final, cuya orden lleva el prefijo de cada nombre que
-- absorbió (pg.encolarPurgaDeObjetos). No se marca como dudoso: Mail no tiene cómo
-- preguntar al almacén dónde está (Drive sí), y marcarlo dejaría también sin borrar
-- las claves nativas de quien absorbió a otra, que con el nombre intermedio sí se
-- borran donde están.

CREATE TABLE mail_prefijo_real (
    key          text        PRIMARY KEY
        CHECK (key ~ '^messages/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[A-Za-z0-9_-]{1,128}\.eml$'),
    -- NULL: no se sabe (la clave también la usaba el destino de la fusión).
    organizacion text        CHECK (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    desde        timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE mail_prefijo_real IS
 'Bajo qué organización está el objeto de cada clave propia que pasó por una fusión (0052). La escribe platform_merge_prepare, la lee mail_clave_propia_retenida y la vacían el trabajador de Mail y la purga del tenant.';
-- La escribe el gancho de la fusión; la leen y la vacían, en mantenimiento o dentro
-- de una purga, mail_clave_propia_retenida, el trabajador de Mail y el gancho de la
-- purga del tenant: nadie más.
ALTER TABLE mail_prefijo_real ENABLE ROW LEVEL SECURITY;
ALTER TABLE mail_prefijo_real FORCE ROW LEVEL SECURITY;
CREATE POLICY mail_prefijo_real_merge ON mail_prefijo_real
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
CREATE POLICY mail_prefijo_real_maintenance ON mail_prefijo_real
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

-- 1. El gancho de la fusión de la 0013 con una cosa más al PRINCIPIO: lo del S/MIME
-- sale antes cuando no hay nada que descartar, y la anotación tiene que ir siempre.
CREATE OR REPLACE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    buzones integer;
    claves  integer;
BEGIN
    -- SOLO dentro de una fusión (ver la 0013: sin esta guarda, una conexión normal
    -- se borraría su propia autoridad S/MIME llamando a la función a mano).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;

    -- Dónde está el objeto de cada clave propia del origen, antes de que el motor
    -- mueva sus filas. Ver el encabezado.
    INSERT INTO mail_prefijo_real AS m (key, organizacion)
    SELECT k.key,
           CASE WHEN EXISTS (SELECT 1 FROM messages d WHERE d.tenant = target AND d.blob_key = k.key)
                  OR EXISTS (SELECT 1 FROM outbound d WHERE d.tenant = target AND d.blob_key = k.key)
                THEN NULL ELSE source END
      FROM (SELECT blob_key AS key FROM messages WHERE tenant = source
            UNION SELECT blob_key FROM outbound WHERE tenant = source) k
     WHERE k.key ~ '^messages/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[A-Za-z0-9_-]{1,128}\.eml$'
    ON CONFLICT (key) DO UPDATE SET organizacion = NULL
     WHERE excluded.organizacion IS NULL AND m.organizacion IS NOT NULL AND m.organizacion <> source;
    GET DIAGNOSTICS claves = ROW_COUNT;
    -- No sale en el resumen: el motor registra cualquier resumen como material
    -- descartado (platform.merge.discarded), y anotar dónde está un objeto no
    -- descarta nada.
    RAISE LOG 'mail: fusión % → %: % clave(s) propia(s) del origen anotadas con su prefijo', source, target, claves;

    -- Lo del S/MIME, como en la 0013.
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
    'Gancho de fusión de organizaciones: anota dónde está el objeto de cada clave propia del origen (0052) y retira el material S/MIME que se queda sin anclaje (0013). Lo llama services/id/internal/merge.';

-- 2. mail_clave_propia_retenida de la 0050, con lo anotado. Devuelve si quien
-- purga NO debe borrar la clave: porque una captura la retiene, porque su objeto
-- está bajo otra organización y ya va a la cola del trabajador, o porque no se sabe
-- dónde está.
CREATE OR REPLACE FUNCTION mail_clave_propia_retenida(k text) RETURNS boolean LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE
 t       text    := coalesce(current_setting('app.tenant', true), '');
 propia  boolean := k ~ '^messages/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[A-Za-z0-9_-]{1,128}\.eml$';
 anotada boolean := false;
 donde    text;
BEGIN
 IF propia THEN
  SELECT true, p.organizacion INTO anotada, donde FROM public.mail_prefijo_real p WHERE p.key = k;
  anotada := coalesce(anotada, false);
 END IF;
 IF anotada AND donde IS NULL THEN
  RETURN true;
 END IF;
 IF NOT public.mail_private_storage_retains_blob(k) THEN
  IF NOT anotada OR donde = t THEN
   RETURN false;
  END IF;
  INSERT INTO public.mail_private_purge_objects (slug, key) VALUES (donde, k) ON CONFLICT (slug, key) DO NOTHING;
  RETURN true;
 END IF;
 IF propia AND (anotada OR t ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$') THEN
  INSERT INTO public.mail_claves_propias_retenidas (slug, key)
   VALUES (CASE WHEN anotada THEN donde ELSE t END, k) ON CONFLICT (slug, key) DO NOTHING;
 END IF;
 RETURN true;
END;
$$;

-- 3. El gancho de la purga del tenant de la 0048, con una cosa más: olvida dónde
-- estaban las claves propias de la organización que se purga. Va dentro del mismo
-- bloque que el borrado de los mensajes, así que si el almacenamiento privado lo
-- retiene (PST01) tampoco se olvida nada. Lo que se olvida no es un dato: el objeto
-- sigue en el almacén hasta que el trabajador cumpla la orden, que barre el prefijo
-- de la organización y el de cada nombre que absorbió, y es ahí donde está todo lo
-- anotado de sus claves (solo una fusión hacia ella pudo anotarlas). Una retención
-- legal para el tenant para la purga antes de llamar a esto (pg.PurgarTenant).
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    mensajes integer := 0;
    cerradas integer := 0;
    propias  integer := 0;
    anotadas integer := 0;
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
        -- Antes de borrar los mensajes, que son los que dicen qué claves son suyas.
        DELETE FROM mail_prefijo_real p
         WHERE p.key IN (SELECT blob_key FROM messages WHERE tenant = t
                         UNION SELECT blob_key FROM outbound WHERE tenant = t);
        GET DIAGNOSTICS anotadas = ROW_COUNT;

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
    -- No va en el resumen: olvidar dónde estaba un objeto no borra nada, y el
    -- resumen es lo que se borra.
    IF anotadas > 0 THEN
        RAISE LOG 'mail: purga de %: % clave(s) propia(s) olvidan su prefijo real', t, anotadas;
    END IF;
    IF mensajes = 0 AND cerradas = 0 AND propias = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('Mail: %s mensaje(s) borrados; %s .eml compartido(s) entre organizaciones sin más referencias, '
        'a la cola del trabajador de Mail, que los borra si nadie los usa; y %s de la organización, a borrar del almacén',
        mensajes, cerradas, propias);
END $$;
