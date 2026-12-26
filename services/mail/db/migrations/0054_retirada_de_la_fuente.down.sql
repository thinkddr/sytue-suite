-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Deshace 0054: los guardianes vuelven a no dejar borrar nada de lo congelado. Se niega
-- si alguna retirada ya empezó: sin su fila, el estado volvería a anunciar la fuente
-- entera y una bóveda recién vaciada pediría filas que ya no están. Se mira en
-- mantenimiento: con la RLS forzada, sin una política que las deje ver, la comprobación
-- no vería nada y la bajada seguiría.
DO $$
DECLARE empezadas bigint;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT count(*) INTO empezadas FROM mail_source_retirements WHERE started_at IS NOT NULL;
 PERFORM set_config('app.maintenance','',true);
 IF empezadas>0 THEN
  RAISE EXCEPTION USING ERRCODE='55000',MESSAGE='mail_source_retirements_started',
   DETAIL=format('%s cuenta(s) con la copia antigua del correo retirada o a medias', empezadas),
   HINT='0054 no se puede bajar después de retirar la fuente de una cuenta.';
 END IF;
END $$;

CREATE OR REPLACE FUNCTION mail_private_storage_row_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE row_value jsonb; which_row integer; first_row integer;
BEGIN
    IF TG_TABLE_NAME='accounts' AND TG_OP='UPDATE'
       AND (to_jsonb(NEW)->'signature') IS NOT DISTINCT FROM (to_jsonb(OLD)->'signature')
       AND (to_jsonb(NEW)->'tenant')=(to_jsonb(OLD)->'tenant')
       AND (to_jsonb(NEW)->'subject')=(to_jsonb(OLD)->'subject')
       AND (to_jsonb(NEW)->'kind')=(to_jsonb(OLD)->'kind') THEN
        RETURN NEW; -- public address/profile/quota updates do not rewrite private content
    END IF;
    first_row := CASE WHEN TG_OP='UPDATE' THEN 0 ELSE 1 END;
    FOR which_row IN first_row..1 LOOP
        row_value := CASE WHEN which_row=0 OR TG_OP='DELETE' THEN to_jsonb(OLD) ELSE to_jsonb(NEW) END;
        PERFORM public.mail_private_storage_guard(row_value->>'tenant',
            (CASE WHEN TG_TABLE_NAME='accounts' THEN row_value->>'id' ELSE row_value->>'account_id' END)::uuid);
    END LOOP;
    IF TG_OP='DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER mail_private_source_immutable ON mail_private_storage_source;
CREATE TRIGGER mail_private_source_immutable BEFORE UPDATE OR DELETE ON mail_private_storage_source
 FOR EACH ROW WHEN (coalesce(current_setting('app.mail_private_purge',true),'')=''
   OR NOT public.mail_private_purge_open(OLD.tenant,OLD.owner_sub))
 EXECUTE FUNCTION sytue_private_storage_snapshot_immutable();
DROP POLICY mail_source_retirement_delete ON mail_private_storage_source;
DROP FUNCTION mail_source_retirement_open(text,uuid);
DROP TABLE mail_source_retirements;
