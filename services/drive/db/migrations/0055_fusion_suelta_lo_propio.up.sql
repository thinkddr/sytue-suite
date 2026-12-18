-- SPDX-License-Identifier: Apache-2.0
-- LO PROPIO QUE SUELTA LA PURGA DE LO MUERTO DE UNA FUSIÓN, TAMBIÉN (tanda 11, O6).
--
-- La fusión borra del origen las capturas de épocas ya soltadas (0050, «lo muerto
-- no bloquea»). Cada fila de drive_private_storage_source_blobs retenía el objeto
-- de un fichero que ya no existe, y al borrarla el disparador solo encolaba en el
-- barrido de huérfanos las claves COMPARTIDAS: la 0050 lo hizo así porque entonces
-- el barrido borraba sin organización y no sabía llegar a una clave propia, y la
-- 0051 abrió las propias solo a la baja de una persona. Desde la 0052 el barrido
-- sabe dónde está cada clave propia (blobs_candidatos.organizacion y
-- blobs_prefijo_real), pero la purga de la fusión seguía sin encolarlas: el objeto
-- se quedaba bajo tenants/<origen>/ sin ninguna fila que lo nombrara. Cuando
-- después se purgaba el destino, la orden de objetos se llevaba el prefijo entero
-- del origen (pg.encolarPurgaDeObjetos); mientras tanto, y si el destino no se
-- purga nunca, ocupaba sitio para siempre. Fuga, no pérdida.
--
-- Ahora la purga de lo muerto de una fusión encola también las claves propias, con
-- la organización de la fila (el origen) y la persona que las tenía, como la baja:
--
--  * El objeto está bajo el nombre del origen, o bajo el que anotó una fusión
--    anterior (blobs_prefijo_real), que es justo lo que el barrido resuelve con
--    organizacion = origen. La purga corre ANTES de que el gancho de esta fusión
--    anote nada (services/id/internal/merge: recorrerPasos), así que esta fusión no
--    cambia lo que el barrido encuentra.
--  * NUNCA SE BORRA LO QUE OTRO USA. Antes de borrar, el barrido mira que ninguna
--    fila de ninguna organización use la clave (ficheros, versiones, cifrados y
--    capturas), y también con los nombres que hoy tiene el origen (el destino): un
--    fichero vivo que la fusión mueve al destino con la misma clave la saca de la
--    cola sin tocar el objeto.
--  * LA RETENCIÓN LEGAL MANDA. La purga ya se niega con una retención activa (PST03
--    held); la persona va en blobs_candidatos_personas para que el barrido mire
--    también la que llegue después, sobre la persona o sobre toda la organización,
--    con el nombre que tenga entonces (pg.SucesoresDelAmbito). Con la fusión aún en
--    curso, el barrido espera.
--  * Las claves del almacén externo (ext/) siguen fuera: el barrido no sabe llegar
--    a ellas.
--
-- La escritura en la cola pasa por dos políticas nuevas, solo para el INSERT y solo
-- mientras la purga de la fusión está abierta para ESA organización
-- (sytue_merge_purging: purga de fusión encendida, la organización es el origen y
-- su admisión está cerrada hacia el destino). Nadie más puede anotar una clave
-- propia de otra organización.
CREATE POLICY blobs_candidatos_fusion ON blobs_candidatos FOR INSERT
    WITH CHECK (organizacion IS NOT NULL AND public.sytue_merge_purging(organizacion));
CREATE POLICY blobs_candidatos_personas_fusion ON blobs_candidatos_personas FOR INSERT
    WITH CHECK (public.sytue_merge_purging(organizacion));

-- El disparador de la 0052, con la fusión junto a la baja. La compartida que suelta
-- la fusión lleva ahora también su persona: el barrido le mira la retención antes
-- de borrarla, como a la de una baja.
CREATE OR REPLACE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
DECLARE
 baja boolean:=OLD.storage_key NOT LIKE 'ext/%'
  AND coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
      OLD.tenant, OLD.owner_sub), '') IN ('account_deleted', 'account_purged', 'erasure');
 fusion boolean:=OLD.storage_key NOT LIKE 'ext/%'
  AND coalesce(public.sytue_merge_purging(OLD.tenant), false);
BEGIN
 IF NOT (baja OR fusion) AND OLD.storage_key NOT LIKE 'shared/%' THEN
  RETURN NULL;
 END IF;
 PERFORM public.drive_blobs_candidatos_al_soltar();
 -- De quién era, en la misma transacción que la clave: el barrido no ve la una sin
 -- la otra.
 IF baja OR fusion THEN
  INSERT INTO public.blobs_candidatos_personas(storage_key, organizacion, persona)
   VALUES(OLD.storage_key, OLD.tenant, OLD.owner_sub) ON CONFLICT DO NOTHING;
 END IF;
 IF OLD.storage_key LIKE 'shared/%' THEN
  INSERT INTO public.blobs_candidatos(storage_key) VALUES(OLD.storage_key) ON CONFLICT DO NOTHING;
 ELSE
  INSERT INTO public.blobs_candidatos(storage_key, organizacion)
   VALUES(OLD.storage_key, OLD.tenant) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;
