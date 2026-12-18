-- SPDX-License-Identifier: Apache-2.0
-- Vuelve al disparador de la 0052 y quita las dos políticas. No se pierde nada: lo
-- que la fusión ya encoló se queda en la cola, y el barrido de la 0052 lo trata como
-- cualquier clave propia con su persona (mira el uso y la retención antes de
-- borrar). Desde aquí la purga de una fusión vuelve a dejar las claves propias del
-- origen en el almacén (fuga, no pérdida).
DROP POLICY blobs_candidatos_personas_fusion ON blobs_candidatos_personas;
DROP POLICY blobs_candidatos_fusion ON blobs_candidatos;

CREATE OR REPLACE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
DECLARE
 baja boolean:=OLD.storage_key NOT LIKE 'ext/%'
  AND coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
      OLD.tenant, OLD.owner_sub), '') IN ('account_deleted', 'account_purged', 'erasure');
BEGIN
 IF NOT baja AND OLD.storage_key NOT LIKE 'shared/%' THEN
  RETURN NULL;
 END IF;
 PERFORM public.drive_blobs_candidatos_al_soltar();
 -- De quién era, en la misma transacción que la clave: el barrido no ve la una sin
 -- la otra.
 IF baja THEN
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
