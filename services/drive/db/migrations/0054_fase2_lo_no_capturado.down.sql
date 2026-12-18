-- SPDX-License-Identifier: Apache-2.0
-- Vuelve a la 0053: la guarda de la 0047 y sin el apunte de las capturas sin lo
-- compartido.
--
-- NO SE NIEGA, porque deshacerla no pierde datos: solo vuelve a cerrar. Lo que una
-- captura sin lo compartido dejó fuera sigue en el servidor, igual que estaba, y la
-- valla de la 0047 lo deja de solo lectura salvo mientras esté compartido (lo que
-- arregla la subida); lo ya renombrado, tirado o purgado se queda como está. Si se
-- vuelve a subir, esas épocas cuentan como de la fase 1 (sin su apunte), que es lo
-- más cerrado: en la duda se valla.
CREATE OR REPLACE FUNCTION drive_private_storage_item_guard(t text, o text, r uuid, padre uuid) RETURNS void
LANGUAGE plpgsql SET search_path = pg_catalog, public SET app.maintenance = 'on' AS $$
DECLARE v_mode text;
BEGIN
    IF o IS NULL OR o = '' THEN RETURN; END IF;
    -- Primero el cerrojo: espera a un comienzo en curso y luego lee su resultado.
    SELECT s.mode INTO v_mode FROM public.drive_private_storage_states s
     WHERE s.tenant = t AND s.owner_sub = o FOR SHARE;
    IF v_mode IN ('frozen', 'private') THEN
        IF public.drive_private_compartido(t, coalesce(r, padre)) THEN
            RETURN;
        END IF;
    END IF;
    PERFORM public.drive_private_storage_legacy_guard(t, o);
END;
$$;
DROP TABLE IF EXISTS drive_capturas_sin_compartido;
