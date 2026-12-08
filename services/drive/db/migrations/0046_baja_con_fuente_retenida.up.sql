-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LA BAJA DE UNA CUENTA CON DRIVE FUERA DE LEGACY (ADR 0054 y 0091). Al darse de
-- baja, o con una supresión RGPD, Sytue ID borra sus favoritos
-- (services/id merge.BorrarPersona, un DELETE dentro de InMergeTx). La guarda de
-- la fuente retenida (0036) solo dejaba pasar el borrado en cascada de un
-- fichero o una carpeta, así que con Drive congelado o en `private` —lo congeló
-- una app que migraba a Matrix, o la bóveda— el DELETE lanzaba PST01. El barrido
-- de bajas lo reintentaba cada diez minutos para siempre sin purgar la ficha, y
-- la persona ya no podía entrar a soltar la fuente: el derecho de supresión se
-- quedaba sin salida.
--
-- Un DELETE con `app.merge='on'` pasa, la misma excepción que el Hub (su 0015).
-- Lo usan la baja de la cuenta y la purga de una organización que desaparece
-- (pg.PurgarTenant), que ahora también borra los favoritos de quien tenga la
-- fuente congelada, como ya hacía el Hub. Borrar un favorito no toca la copia
-- retenida: esa vive en sus propias tablas, inmutables, y la purga las sigue
-- reteniendo. Fuera de esos dos la guarda sigue igual, incluido el UPDATE de la
-- fusión de organizaciones. Solo cambia la guarda de `favorites`; las demás
-- tablas siguen con drive_private_storage_row_guard.
CREATE FUNCTION drive_private_favorites_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
BEGIN
    -- La cascada de un padre ajeno (0036) y la baja de la cuenta.
    IF TG_OP='DELETE' AND (pg_trigger_depth()>1 OR current_setting('app.merge',true)='on') THEN
        RETURN OLD;
    END IF;
    IF TG_OP<>'INSERT' THEN
        PERFORM public.drive_private_storage_legacy_guard(OLD.tenant,OLD.subject);
    END IF;
    IF TG_OP='DELETE' THEN
        RETURN OLD;
    END IF;
    PERFORM public.drive_private_storage_legacy_guard(NEW.tenant,NEW.subject);
    RETURN NEW;
END;
$$;
CREATE OR REPLACE TRIGGER drive_private_favorites_guard BEFORE INSERT OR UPDATE OR DELETE ON favorites
    FOR EACH ROW EXECUTE FUNCTION drive_private_favorites_guard();
