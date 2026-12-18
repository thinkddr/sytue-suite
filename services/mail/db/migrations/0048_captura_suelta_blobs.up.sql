-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LO QUE LA CAPTURA RETENÍA DE blob_refs (tanda 9, M4).
--
-- Un .eml compartido (`shared/mensajes/…`, mig. 0017) se borra cuando su contador
-- de referencias llega a cero. Al purgar un mensaje, soltarBlobs resta una
-- referencia, salvo si la captura del almacenamiento privado de alguien
-- (mail_private_storage_source, 0022) retiene esa clave: entonces no restaba nada,
-- para que el objeto siguiera ahí mientras la captura lo necesitara. Pero cuando la
-- captura se borraba (mail_private_purge, 0047: la supresión de esa persona o la
-- purga del tenant), nadie restaba lo que se había dejado de restar: el contador se
-- quedaba alto para siempre, y el objeto —el correo— en el almacén.
--
-- Ahora:
--
--   1. soltarBlobs, cuando la captura retiene la clave, anota la baja pendiente en
--      `blob_refs_retenidas` en vez de olvidarla (una por mensaje purgado).
--   2. Al borrar filas de la captura, un disparador mira cada clave compartida que
--      soltaron: si ya no la retiene ninguna captura, resta sus bajas pendientes de
--      una vez y las borra (se restan una sola vez: lo pendiente desaparece en la
--      misma sentencia). Nunca baja de cero. El contador puede ir corto —una copia
--      IMAP de antes del 2026-12-14 no sumaba referencia (Store.CopyMessage)—, así
--      que restar lo pendiente puede dejarlo en cero con mensajes que aún lo usan:
--      por eso un cero no se borra sin más (punto 3).
--   3. Si el contador llega a cero, la clave va a la cola del almacén
--      (`mail_private_purge_objects`, la de las supresiones) en la misma
--      transacción. El trabajador de Mail la borra solo si, con la fila de
--      `blob_refs` bloqueada, el contador sigue en cero Y ningún mensaje de ninguna
--      organización la usa (mail_blob_compartido_usos). Si alguno la usa, corrige el
--      contador y no borra nada. En la duda no se borra.
--
-- Los dos lados toman el cerrojo de la fila de `blob_refs` antes de mirar la captura,
-- en el mismo orden de clave: si la purga de un mensaje mira la retención mientras
-- la captura se está borrando, o la ve retenida y su baja pendiente la recoge el
-- disparador, o la ve libre y resta en el momento. Nunca queda una baja pendiente
-- sin captura que la retenga.
--
-- Lo mismo para los otros dos sitios donde un .eml compartido se queda sin
-- referencias, que antes lo daban por borrable sin mirar los mensajes:
--
--   4. La purga de mensajes (soltarBlobs) ya no devuelve la clave a quien purga
--      para que la borre: la deja en cero y la manda a la misma cola
--      (mail_blob_compartido_sin_referencias). Restaba una referencia por mensaje
--      purgado, y con una copia IMAP sin contar eso podía llevar a cero un .eml que
--      otra persona —de la misma organización o, con los de antes del 2026-10-16,
--      de otra— seguía usando.
--   5. La purga del tenant (platform_tenant_purge_prepare de la 0041) mandaba las
--      que llegaban a cero a platform_tenant_purge_keys, que se borran sin mirar
--      nada. Ahora van también a esta cola. Es la misma causa: al purgar la
--      organización T con un .eml de antes del 2026-10-16 compartido con U y una
--      copia IMAP en T, se borraba el correo de U.
--
--   El trabajador, además, no borra lo que retiene una captura: con el contador
--   corto, un cero puede tener aún la captura de alguien que lo necesita. Lo deja
--   en la cola y lo vuelve a mirar más tarde.
--
-- Las claves PROPIAS (anteriores a la deduplicación) no tienen contador y no entran
-- aquí: si la captura retenía una cuando se purgó su mensaje, su objeto sigue sin
-- borrarse después de borrar la captura (docs/roadmap.md).

-- Sin RLS, como blob_refs (0017): una clave y un número, sin organización.
CREATE TABLE blob_refs_retenidas (
    key   text        PRIMARY KEY REFERENCES blob_refs(key) ON DELETE CASCADE,
    bajas integer     NOT NULL CHECK (bajas > 0),
    desde timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE blob_refs_retenidas IS
 'Referencias de blob_refs que la purga de mensajes no restó porque una captura del almacenamiento privado retenía la clave; las resta el disparador al borrar la captura (0048).';

-- La cola del almacén admite también los .eml compartidos sin referencias. El
-- trabajador los trata aparte (store.BorradoDeObjetosPrivados): nunca los borra sin
-- mirar antes blob_refs y los mensajes. Mismo nombre que la restricción de 0047,
-- que PostgreSQL le dio a la de la columna.
ALTER TABLE mail_private_purge_objects DROP CONSTRAINT mail_private_purge_objects_key_check;
ALTER TABLE mail_private_purge_objects ADD CONSTRAINT mail_private_purge_objects_key_check CHECK (
    key ~ '^private-ingress/mail/[A-Za-z0-9_-]{1,128}\.age$'
    OR key ~ '^shared/mensajes/([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?/)?[0-9a-f]{64}\.eml$'
);

-- Cuántos mensajes, de cualquier organización y borrados o no, apuntan a una clave.
-- La política de `messages` solo deja ver todo el tenant a la fusión: la función se
-- pone la fusión para leer y la quita al volver (SET de la función). Solo en
-- mantenimiento, que es donde corre el trabajador: desde una sesión normal diría si
-- otra organización tiene un mensaje concreto.
CREATE FUNCTION mail_blob_compartido_usos(k text) RETURNS bigint LANGUAGE plpgsql STABLE
SET search_path=pg_catalog,public SET app.merge='on' AS $$
DECLARE n bigint;
BEGIN
 IF coalesce(current_setting('app.maintenance',true),'')<>'on' THEN
  RAISE EXCEPTION USING ERRCODE='42501',MESSAGE='mail_blob_compartido_usos_solo_en_mantenimiento';
 END IF;
 SELECT count(*) INTO n FROM public.messages m WHERE m.blob_key=k;
 RETURN n;
END;
$$;

-- El disparador de la captura. Va por sentencia, con las filas borradas: la purga
-- borra la captura de una persona (o de un tenant) en un solo DELETE. Mira la
-- captura en mantenimiento (su política de lectura), así que ve también las de
-- otras personas y organizaciones que retienen la misma clave.
CREATE FUNCTION mail_private_source_suelta_blobs() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE ceros text[];
BEGIN
 -- El cerrojo de cada clave compartida soltada, en orden, ANTES de leer lo
 -- pendiente: una purga de mensajes que la está mirando termina primero, y su baja
 -- pendiente se ve en la sentencia siguiente.
 PERFORM 1 FROM public.blob_refs b
  WHERE b.key IN (SELECT o.storage_key FROM borradas o WHERE o.storage_key LIKE 'shared/%')
  ORDER BY b.key FOR UPDATE;

 WITH libres AS (
  SELECT p.key, p.bajas FROM public.blob_refs_retenidas p
   WHERE p.key IN (SELECT o.storage_key FROM borradas o)
     AND NOT EXISTS (SELECT 1 FROM public.mail_private_storage_source s WHERE s.storage_key=p.key)
 ), saldadas AS (
  -- Una CTE que modifica se ejecuta entera aunque nadie la lea: lo pendiente se va
  -- en la misma sentencia que lo resta, y no se puede restar dos veces.
  DELETE FROM public.blob_refs_retenidas p USING libres l WHERE p.key=l.key
 ), restadas AS (
  UPDATE public.blob_refs b SET refs=greatest(b.refs-l.bajas,0)
    FROM libres l WHERE b.key=l.key
  RETURNING b.key, b.refs
 )
 SELECT coalesce(array_agg(r.key ORDER BY r.key) FILTER (WHERE r.refs=0),'{}') INTO ceros
   FROM restadas r;

 -- Sin referencias: a la cola del almacén, con la organización cuya captura la
 -- soltó (las claves compartidas no llevan el prefijo de la organización, así que da
 -- igual cuál). La fila de blob_refs se queda, en cero: el trabajador la borra con el
 -- objeto, con la fila bloqueada, para que un mensaje nuevo con el mismo contenido
 -- no apunte a un objeto que se está borrando.
 IF cardinality(ceros)>0 THEN
  INSERT INTO public.mail_private_purge_objects(slug,key)
   SELECT (SELECT min(o.tenant) FROM borradas o WHERE o.storage_key=c), c FROM unnest(ceros) c
  ON CONFLICT (slug,key) DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;
CREATE TRIGGER mail_private_source_suelta_blobs AFTER DELETE ON mail_private_storage_source
 REFERENCING OLD TABLE AS borradas FOR EACH STATEMENT EXECUTE FUNCTION mail_private_source_suelta_blobs();

-- 4. Un .eml compartido que la purga de mensajes deja en cero va a la cola del
-- trabajador con la organización de quien purga, y su fila de blob_refs se queda
-- en cero (como en el disparador de arriba). La cola solo la escribe el
-- mantenimiento o la fusión: la función se pone el mantenimiento y lo quita al
-- volver. Solo encola lo que de verdad está en cero, así que desde una sesión
-- normal no se puede mandar a borrar lo que alguien usa; y aunque se pudiera, el
-- trabajador vuelve a contar antes de borrar.
CREATE FUNCTION mail_blob_compartido_sin_referencias(k text) RETURNS void LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
BEGIN
 IF NOT EXISTS (SELECT 1 FROM public.blob_refs b WHERE b.key=k AND b.refs=0) THEN
  RETURN;
 END IF;
 INSERT INTO public.mail_private_purge_objects(slug,key)
  VALUES (current_setting('app.tenant',true),k) ON CONFLICT (slug,key) DO NOTHING;
END;
$$;

-- 5. El gancho de la purga del tenant de la 0041, igual salvo adónde van los .eml
-- compartidos entre organizaciones que se quedan sin referencias: a la cola del
-- trabajador, con su fila de blob_refs en cero, y no a platform_tenant_purge_keys.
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
