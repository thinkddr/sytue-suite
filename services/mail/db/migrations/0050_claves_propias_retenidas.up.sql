-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LAS CLAVES PROPIAS QUE LA CAPTURA RETENÍA (tanda 10, cabo de la 0048).
--
-- Las claves PROPIAS de un mensaje (`messages/<cuenta>/<id>.eml`, bajo el prefijo
-- de su organización: las anteriores a la deduplicación y las de lo que se envía)
-- no tienen contador en blob_refs. Al purgar un mensaje, soltarBlobs devuelve su
-- clave para borrarla si ninguna otra fila de la organización la usa, salvo si la
-- captura del almacenamiento privado de alguien la retiene: entonces no la
-- devolvía, para que el objeto siguiera ahí mientras la captura lo necesitara. Pero
-- al borrar la captura (una supresión, la purga del tenant, lo muerto de una
-- fusión) nadie se acordaba de ella, y el objeto —el correo— se quedaba en el
-- almacén para siempre. La 0048 lo arregló para los .eml compartidos con
-- blob_refs_retenidas; las propias no tienen fila en blob_refs que bloquear.
--
-- Ahora:
--
--   1. soltarBlobs, cuando la captura retiene una clave propia que ya no usa
--      ningún mensaje de la organización, la anota en
--      `mail_claves_propias_retenidas` en vez de olvidarla
--      (mail_clave_propia_retenida). Una clave que no tenga la forma de arriba se
--      sigue quedando en el almacén, como antes: la cola solo admite formas
--      conocidas.
--   2. El trabajador de Mail, en cada pasada, mira lo anotado que ya no retiene
--      ninguna captura y lo pasa a su cola (`mail_private_purge_objects`), en la
--      misma sentencia que lo quita de aquí. No lo hace un disparador al borrar la
--      captura: sin una fila que bloquear, una purga que anota mientras otra
--      transacción borra la captura podía dejar la anotación sin nadie que la
--      viera, y un cerrojo por clave en una supresión de miles de mensajes agota
--      la tabla de cerrojos del servidor. La pasada siguiente lo ve siempre.
--   3. El trabajador borra el objeto solo si ningún mensaje de ninguna
--      organización ni ningún envío de la cola de salida lo usa, ninguna captura lo
--      retiene y ninguna retención legal activa alcanza a la cuenta de la clave (o,
--      si la cuenta ya no está, a nadie de su organización). Con un uso, lo deja y
--      sale de la cola; con una captura o una retención, espera en la cola. En la
--      duda no se borra.
--
-- La columna es `slug` y no `tenant`, como en mail_private_purge_objects: así no
-- entra en el inventario de la fusión ni en la purga del tenant. Dice bajo qué
-- organización estaba el mensaje al purgarlo, que es bajo la que está su objeto
-- (salvo si vino por una fusión: entonces el objeto sigue bajo el origen, borrar
-- bajo el destino no encuentra nada y se queda, como en el resto de Mail).

CREATE TABLE mail_claves_propias_retenidas (
    slug  text        NOT NULL CHECK (slug ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    key   text        NOT NULL CHECK (key ~ '^messages/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[A-Za-z0-9_-]{1,128}\.eml$'),
    desde timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (slug, key)
);
COMMENT ON TABLE mail_claves_propias_retenidas IS
 'Claves propias de mensajes purgados que una captura del almacenamiento privado retenía; el trabajador de Mail las pasa a su cola cuando ninguna captura las retiene (0050).';
CREATE INDEX mail_claves_propias_retenidas_desde_idx ON mail_claves_propias_retenidas (desde);
-- Sin acceso de negocio: la escribe mail_clave_propia_retenida y la lee y vacía el
-- trabajador, los dos en mantenimiento.
ALTER TABLE mail_claves_propias_retenidas ENABLE ROW LEVEL SECURITY;
ALTER TABLE mail_claves_propias_retenidas FORCE ROW LEVEL SECURITY;
CREATE POLICY mail_claves_propias_retenidas_maintenance ON mail_claves_propias_retenidas
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

-- La cola admite también las claves propias, con la misma forma.
ALTER TABLE mail_private_purge_objects DROP CONSTRAINT mail_private_purge_objects_key_check;
ALTER TABLE mail_private_purge_objects ADD CONSTRAINT mail_private_purge_objects_key_check CHECK (
    key ~ '^private-ingress/mail/[A-Za-z0-9_-]{1,128}\.age$'
    OR key ~ '^shared/mensajes/([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?/)?[0-9a-f]{64}\.eml$'
    OR key ~ '^messages/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/[A-Za-z0-9_-]{1,128}\.eml$'
);

-- 1. ¿Retiene una captura la clave propia `k`? Si la retiene y tiene la forma de
-- la cola, la anota con la organización de quien purga. Devuelve si la retiene, la
-- anote o no: quien purga no la manda a borrar en ningún caso. Solo anota lo que una
-- captura retiene, así que desde una sesión normal no se puede llenar la tabla de
-- claves que nadie retiene; y aunque se pudiera, el trabajador vuelve a mirar todo
-- antes de borrar.
CREATE FUNCTION mail_clave_propia_retenida(k text) RETURNS boolean LANGUAGE plpgsql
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
