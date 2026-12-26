-- SPDX-License-Identifier: Apache-2.0
-- Vuelve a la 0055: la guarda de la 0054, sin el apunte de lo eliminado en la bóveda.
--
-- NO SE NIEGA, porque deshacerla no pierde datos ni resucita nada: las filas y los
-- objetos de lo eliminado ya no están. Sin los apuntes, la captura vuelve a retener lo
-- que el barrido aún no se hubiera llevado (más espacio, no menos datos), y leer de la
-- copia congelada un elemento eliminado da «no está» en el almacén en vez de en la
-- base. Los trozos marcados se quedan marcados hasta que vuelva a haber quien los barra.
CREATE OR REPLACE FUNCTION drive_private_storage_item_guard(t text, o text, r uuid, padre uuid) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog, public SET app.maintenance = 'on' AS $$
DECLARE v_mode text; v_epoch uuid;
BEGIN
    IF o IS NULL OR o = '' THEN RETURN; END IF;
    -- Primero el cerrojo: espera a un comienzo en curso y luego lee su resultado.
    SELECT s.mode, s.epoch INTO v_mode, v_epoch FROM public.drive_private_storage_states s
     WHERE s.tenant = t AND s.owner_sub = o FOR SHARE;
    IF v_mode IN ('frozen', 'private') THEN
        IF public.drive_private_compartido(t, coalesce(r, padre)) THEN
            RETURN;
        END IF;
        IF r IS NOT NULL
           AND EXISTS (SELECT 1 FROM public.drive_capturas_sin_compartido m
                        WHERE m.organizacion = t AND m.persona = o AND m.epoch = v_epoch)
           AND NOT EXISTS (SELECT 1 FROM public.drive_private_storage_snapshot sn
                            WHERE sn.tenant = t AND sn.owner_sub = o AND sn.epoch = v_epoch
                              AND sn.kind IN ('file', 'folder') AND sn.id = r::text) THEN
            RETURN;
        END IF;
    END IF;
    PERFORM public.drive_private_storage_legacy_guard(t, o);
END;
$$;
DROP INDEX IF EXISTS cipher_blobs_borrados;
DROP TABLE IF EXISTS drive_fuente_borrada;
