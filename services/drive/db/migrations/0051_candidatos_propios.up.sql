-- SPDX-License-Identifier: Apache-2.0
-- LO QUE DEJA LA BAJA DE UNA PERSONA SE BORRA, Y NUNCA LO RETENIDO (tanda 8).
--
-- La 0050 solo encola en blobs_candidatos las claves COMPARTIDAS de una fila de
-- drive_private_storage_source_blobs que se purga: el barrido borraba sin
-- organización, y una clave propia —relativa a tenants/<slug>/— no la habría
-- encontrado. En la purga de una fusión o de la organización entera no hace falta
-- más: lo propio del origen se queda, como hasta ahora, o se va con el prefijo de la
-- organización. Pero en la purga de lo muerto de UNA persona —su baja, su
-- supresión— la organización sigue, y el objeto al que solo apuntaba esa fila se
-- quedaba huérfano en su almacén para siempre.
--
-- Ahora:
--  * blobs_candidatos.organizacion dice dónde está una clave PROPIA (la compartida
--    no la lleva: su clave ya es absoluta). El barrido la borra con esa
--    organización, que también decide el almacén. No se llama `tenant` a propósito:
--    con ese nombre la tabla entraría en el inventario de la fusión, que la
--    reescribiría al destino —y el barrido buscaría el objeto donde no está, porque
--    los objetos de Drive no cambian de prefijo al fusionar— y en la purga del
--    tenant.
--  * blobs_candidatos_personas dice de QUIÉN era cada clave, propia o compartida,
--    que soltó la baja de una persona: una fila por (clave, organización, persona),
--    así que dos personas con la misma clave quedan las dos. El barrido no borra la
--    clave mientras alguna de ellas, o su organización entera, tenga una retención
--    legal activa, que puede llegar después de la baja (la purga ya se niega con una
--    activa: PST03 held). Va aparte para no tocar la cola de las compartidas:
--    OlvidarBlobCandidato la vacía desde la transacción de cualquier organización,
--    y ahí no debe verse de quién era nada.
--  * La retención se busca con el nombre que la organización tiene AHORA: el
--    barrido sigue la admisión de ámbito (pg.SucesoresDelAmbito), porque una fusión
--    o un renombrado mueven legal_holds al nombre nuevo y el objeto se queda bajo el
--    viejo. Con una fusión en curso, espera.
--
-- Solo se anota en la purga de lo muerto de quien no vuelve con baja propia
-- (account_deleted, account_purged) o supresión (erasure). Con tenant_purge la
-- organización desaparece y su prefijo se borra entero. Las claves del almacén
-- externo de la organización (ext/) tampoco: el barrido no sabe llegar a ellas.
--
-- Y nunca se borra una clave que otra fila siga usando: el barrido vuelve a mirar,
-- antes de borrar, ficheros, versiones, cifrados y capturas (ver
-- store.PurgarBlobsCandidatos).
ALTER TABLE blobs_candidatos
    ADD COLUMN organizacion text,
    ADD CONSTRAINT blobs_candidatos_propia CHECK (
        organizacion IS NULL
        OR (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'
            AND storage_key NOT LIKE 'shared/%' AND storage_key NOT LIKE 'ext/%'));

-- La clave propia ya dice de qué organización es: la cola pasa a tener RLS. La
-- compartida (sin organización) se sigue anotando y olvidando desde cualquier
-- transacción, como desde la 0022; la propia solo la escribe la purga de lo muerto
-- de esa persona (app.owner_sub es esa persona: lo exige su llave), y solo el
-- barrido (el mantenimiento) la ve y la toca.
ALTER TABLE blobs_candidatos ENABLE ROW LEVEL SECURITY;
ALTER TABLE blobs_candidatos FORCE ROW LEVEL SECURITY;
CREATE POLICY blobs_candidatos_compartidas ON blobs_candidatos
    USING (organizacion IS NULL)
    WITH CHECK (organizacion IS NULL);
CREATE POLICY blobs_candidatos_maintenance ON blobs_candidatos
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');
CREATE POLICY blobs_candidatos_baja ON blobs_candidatos FOR INSERT
    WITH CHECK (organizacion IS NOT NULL
        AND coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
            organizacion, current_setting('app.owner_sub', true)), '') IN ('account_deleted', 'account_purged', 'erasure'));

CREATE TABLE blobs_candidatos_personas (
    storage_key  text NOT NULL CHECK (storage_key NOT LIKE 'ext/%'),
    organizacion text NOT NULL CHECK (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    persona      text NOT NULL CHECK (persona <> '' AND octet_length(persona) <= 1024),
    PRIMARY KEY (storage_key, organizacion, persona)
);
ALTER TABLE blobs_candidatos_personas ENABLE ROW LEVEL SECURITY;
ALTER TABLE blobs_candidatos_personas FORCE ROW LEVEL SECURITY;
CREATE POLICY blobs_candidatos_personas_maintenance ON blobs_candidatos_personas
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');
CREATE POLICY blobs_candidatos_personas_baja ON blobs_candidatos_personas FOR INSERT
    WITH CHECK (coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
        organizacion, persona), '') IN ('account_deleted', 'account_purged', 'erasure'));

CREATE OR REPLACE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
DECLARE
 baja boolean:=OLD.storage_key NOT LIKE 'ext/%'
  AND coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
      OLD.tenant, OLD.owner_sub), '') IN ('account_deleted', 'account_purged', 'erasure');
BEGIN
 -- De quién era, en la misma transacción que la clave: el barrido no ve la una sin
 -- la otra.
 IF baja THEN
  INSERT INTO public.blobs_candidatos_personas(storage_key, organizacion, persona)
   VALUES(OLD.storage_key, OLD.tenant, OLD.owner_sub) ON CONFLICT DO NOTHING;
 END IF;
 IF OLD.storage_key LIKE 'shared/%' THEN
  INSERT INTO public.blobs_candidatos(storage_key) VALUES(OLD.storage_key) ON CONFLICT DO NOTHING;
 ELSIF baja THEN
  INSERT INTO public.blobs_candidatos(storage_key, organizacion)
   VALUES(OLD.storage_key, OLD.tenant) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;
