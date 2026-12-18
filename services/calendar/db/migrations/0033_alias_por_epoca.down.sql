-- SPDX-License-Identifier: Apache-2.0
-- Vuelve a la clave sin la época. Si alguien ya tiene la misma dirección en dos
-- épocas, que es justo lo que la subida permite, no se puede: los alias son
-- inmutables y quitar los de una época perdería un enrutado que todavía se lee.
-- Se niega con un error que lo dice, antes de que la clave falle con un 23505.
-- Mira bajo el mantenimiento (la lectura de los alias lo pide) y lo deja como
-- estaba.
DO $$
DECLARE antes text := coalesce(current_setting('app.maintenance',true),''); repetidos boolean;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT EXISTS(SELECT 1 FROM calendar_private_storage_aliases GROUP BY tenant,owner_sub,address HAVING count(*)>1) INTO repetidos;
 PERFORM set_config('app.maintenance',antes,true);
 IF repetidos THEN
  RAISE EXCEPTION 'calendar_private_storage_aliases_in_several_epochs' USING ERRCODE='55000';
 END IF;
END $$;
ALTER TABLE calendar_private_storage_aliases DROP CONSTRAINT calendar_private_storage_aliases_pkey;
ALTER TABLE calendar_private_storage_aliases ADD CONSTRAINT calendar_private_storage_aliases_pkey
 PRIMARY KEY(tenant,owner_sub,address);
