-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LA RETIRADA DE LA COPIA ANTIGUA DEL CORREO (ADR 0097, decisión del dueño 2026-12-22).
--
-- Al pasar a la bóveda, el correo de antes se congela (0022) y se importa cifrado. La
-- copia sin cifrar se quedaba en el servidor para siempre: borrar un correo en la
-- bóveda no lo borraba de aquí. Ahora, con la importación confirmada, Mail retira la
-- fuente entera: la instantánea, las filas vivas y sus .eml.
--
-- Quién decide es store.PasoDeRetirada, que comprueba las cuatro condiciones en cada
-- lote. Aquí va lo que tiene que valer aunque ese código falle:
--
--   * Dos fases. Primero se marca la cuenta y no se borra nada; solo una ronda de al
--     menos quince minutos después puede empezar. Lo exige un CHECK, no solo Go: es el
--     hueco en el que se ve a quien vacía la bóveda y vuelve a importar.
--   * Los guardianes de lo congelado siguen como estaban salvo con la llave
--     `app.mail_source_retirement` puesta para ESA cuenta, en su organización, sin
--     fusión, y con su retirada empezada y sin terminar (mail_source_retirement_open).
--     Y solo para borrar: congelado, sigue sin poder escribirse nada.
--   * De `mail_private_storage_states` no se toca nada: source_rows y source_blobs son
--     el recuento que la bóveda que importó compara al abrir.

-- Una fila por cuenta congelada: cuelga de su fila de estado y se va con ella (la baja,
-- la supresión RGPD y la purga del tenant). Una cuenta congelada no se mueve en una
-- fusión, así que su organización no cambia.
CREATE TABLE mail_source_retirements (
    tenant         text        NOT NULL,
    account_id     uuid        NOT NULL,
    checked_at     timestamptz,
    -- La bóveda que importó la fuente entera, y desde cuándo lo ve este servidor.
    vault_id       text        CHECK (vault_id <> ''),
    confirmed_at   timestamptz,
    marked_at      timestamptz,
    started_at     timestamptz,
    -- El primer lote borrado: desde aquí ya no se puede volver atrás.
    deleting_at    timestamptz,
    finished_at    timestamptz,
    -- Lo que verá una bóveda estrenada después (kept_*, las filas sin los cuerpos, como
    -- source_rows) y cuántos envíos tenía la instantánea entera, que es lo que compara la
    -- que la importó.
    kept_rows      bigint      CHECK (kept_rows >= 1),
    kept_blobs     bigint      CHECK (kept_blobs >= 0),
    outbound_total bigint      CHECK (outbound_total >= 0),
    -- Hasta dónde se ha retirado la entrada sellada ya confirmada.
    ingress_at     timestamptz,
    ingress_id     text,
    PRIMARY KEY (tenant, account_id),
    FOREIGN KEY (tenant, account_id) REFERENCES mail_private_storage_states (tenant, account_id) ON DELETE CASCADE,
    CONSTRAINT mail_source_retirements_confirmada CHECK ((vault_id IS NULL) = (confirmed_at IS NULL)),
    CONSTRAINT mail_source_retirements_marcada CHECK (marked_at IS NULL OR (confirmed_at IS NOT NULL AND confirmed_at <= marked_at)),
    CONSTRAINT mail_source_retirements_dos_fases CHECK (started_at IS NULL OR (marked_at IS NOT NULL AND marked_at <= started_at - interval '15 minutes')),
    CONSTRAINT mail_source_retirements_empezada CHECK ((started_at IS NULL) = (kept_rows IS NULL) AND (started_at IS NULL) = (kept_blobs IS NULL) AND (started_at IS NULL) = (outbound_total IS NULL)),
    CONSTRAINT mail_source_retirements_borrada CHECK (deleting_at IS NULL OR started_at IS NOT NULL),
    CONSTRAINT mail_source_retirements_terminada CHECK (finished_at IS NULL OR started_at IS NOT NULL),
    CONSTRAINT mail_source_retirements_entrada CHECK ((ingress_at IS NULL) = (ingress_id IS NULL))
);
COMMENT ON TABLE mail_source_retirements IS
 'Por dónde va la retirada de la copia antigua del correo de cada cuenta congelada (store.PasoDeRetirada, 0054).';
CREATE INDEX mail_source_retirements_turno_idx ON mail_source_retirements (checked_at NULLS FIRST);

ALTER TABLE mail_source_retirements ENABLE ROW LEVEL SECURITY;
ALTER TABLE mail_source_retirements FORCE  ROW LEVEL SECURITY;
CREATE POLICY mail_source_retirements_tenant_isolation ON mail_source_retirements
    USING (tenant = current_setting('app.tenant', true))
    WITH CHECK (tenant = current_setting('app.tenant', true));
-- El reparto entre réplicas mira las cuentas de todas las organizaciones.
CREATE POLICY mail_source_retirements_maintenance ON mail_source_retirements
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');
CREATE POLICY mail_source_retirements_platform_merge ON mail_source_retirements
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');

-- ¿Se puede borrar la fuente de la cuenta (t, a)? No mira app.maintenance: el guardián
-- de las filas vivas se lo pone a sí mismo antes de preguntar.
CREATE FUNCTION mail_source_retirement_open(t text, a uuid) RETURNS boolean
LANGUAGE plpgsql STABLE SET search_path=pg_catalog,public AS $$
BEGIN
 IF t IS NULL OR a IS NULL
    OR coalesce(current_setting('app.mail_source_retirement',true),'')<>t||'/'||a::text
    OR coalesce(current_setting('app.tenant',true),'')<>t
    OR coalesce(current_setting('app.merge',true),'')='on' THEN
  RETURN false;
 END IF;
 RETURN EXISTS(SELECT 1 FROM public.mail_source_retirements r
  WHERE r.tenant=t AND r.account_id=a AND r.started_at IS NOT NULL AND r.finished_at IS NULL);
END;
$$;

-- La instantánea. Solo DELETE: sin política de UPDATE, el disparador que se salta aquí
-- (que también mira UPDATE) no protege nada que una política deje escribir.
CREATE POLICY mail_source_retirement_delete ON mail_private_storage_source FOR DELETE
    USING (coalesce(current_setting('app.mail_source_retirement', true), '') <> ''
       AND public.mail_source_retirement_open(tenant, account_id));
DROP TRIGGER mail_private_source_immutable ON mail_private_storage_source;
CREATE TRIGGER mail_private_source_immutable BEFORE UPDATE OR DELETE ON mail_private_storage_source
 FOR EACH ROW WHEN ((coalesce(current_setting('app.mail_private_purge',true),'')=''
   OR NOT public.mail_private_purge_open(OLD.tenant,OLD.owner_sub))
  AND (coalesce(current_setting('app.mail_source_retirement',true),'')=''
   OR NOT public.mail_source_retirement_open(OLD.tenant,OLD.account_id)))
 EXECUTE FUNCTION sytue_private_storage_snapshot_immutable();

-- Las filas vivas. El guardián de la 0022, con una salida al principio: borrar
-- mensajes, hilos, envíos y el registro de vacaciones de la cuenta que se retira. El
-- único UPDATE que pasa es el que hace la propia base al borrar un mensaje: su envío
-- sin terminar se queda, sin message_id (ON DELETE SET NULL).
CREATE OR REPLACE FUNCTION mail_private_storage_row_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public SET app.maintenance='on' AS $$
DECLARE row_value jsonb; which_row integer; first_row integer;
BEGIN
    -- En dos IF: con la tabla `accounts`, OLD.account_id no existe y nombrarlo es un error.
    IF coalesce(current_setting('app.mail_source_retirement',true),'')<>''
       AND TG_TABLE_NAME IN ('messages','threads','outbound','mail_vacation_log') AND TG_OP<>'INSERT' THEN
        IF public.mail_source_retirement_open(OLD.tenant,OLD.account_id) THEN
            IF TG_OP='DELETE' THEN RETURN OLD; END IF;
            IF TG_TABLE_NAME='outbound' AND (to_jsonb(NEW)->'message_id')='null'::jsonb
               AND to_jsonb(NEW)-'message_id'=to_jsonb(OLD)-'message_id' THEN
                RETURN NEW;
            END IF;
        END IF;
    END IF;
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
