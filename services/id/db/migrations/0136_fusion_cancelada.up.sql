-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- CANCELAR UNA FUSIÓN DETENIDA ANTES DEL PUNTO DE NO RETORNO (decisión D2, cabos de
-- la tanda 9).
--
-- Una fusión detenida (`failed`) solo tenía una salida: reanudar. Si lo que la paró
-- no tiene arreglo —dos empresas que no se van a juntar, un bloqueo que nadie va a
-- soltar—, se quedaba ahí; y si un intento la dejó con la admisión cerrada
-- (ErrAdmisionIncierta tras un corte), las dos organizaciones sin poder congelar
-- fuentes ni estrenar la bóveda, Matrix o la entrada privada. `id cancel-merge` la
-- cancela si todavía no ha intentado mover ningún servicio, reabre la admisión y la
-- deja aquí, en `aborted` (el estado ya estaba en el CHECK de 0031 y nadie lo
-- escribía), con su motivo.
--
-- La detenida típica, la de ErrFusionDetenida tras mover servicios, NO se cancela:
-- ya marcó servicios. Esa se reanuda o se resuelve a mano en la base del servicio
-- (docs/operations.md#fusion-antes-de-firmar).
--
-- Lo que guarda esta migración: el motivo y cuándo. Y lo que la base se niega a
-- aceptar aunque alguien escriba a mano, porque es la segunda defensa del «en la
-- duda no se borra»:
--
--   - solo se cancela una fusión `failed` que no ha intentado mover nunca ningún
--     servicio. Cada servicio se marca `running` ANTES de su MoveService
--     (moverServicio); con una sola marca ya no se sabe qué llegó a confirmarse;
--   - ni si el origen ya está fusionado (la identidad se movió);
--   - y una fusión cancelada no cambia nunca más.
--
-- «NUNCA» SE GUARDA APARTE: `first_move_at` (revisión de D2, 2026-12-14). Mirar
-- solo que `services` esté vacío daba por hecho que nadie lo vacía nunca, y eso no
-- lo garantizaba nada: un ejecutor que lo limpiara al arrancar un intento —un
-- comentario de RequeueFailedOrgMerge llegó a decir que lo hacía— dejaría
-- cancelable, con la admisión reabierta, una fusión con el correo ya en el destino.
-- `first_move_at` lo pone la base con la primera marca en `services`, sea quien sea
-- el que la escriba, y no lo quita nadie: el disparador conserva el valor que
-- tenía. El CHECK impide además que haya marcas sin él.

ALTER TABLE org_merges
    ADD COLUMN cancel_reason text NOT NULL DEFAULT '',
    ADD COLUMN cancelled_at timestamptz,
    ADD COLUMN first_move_at timestamptz;

-- Las que ya intentaron mover algo: desde cuándo no se sabe con exactitud, pero
-- sí que fue al arrancar o después.
UPDATE org_merges
   SET first_move_at = coalesce(started_at, updated_at)
 WHERE services <> '{}'::jsonb;

ALTER TABLE org_merges ADD CONSTRAINT org_merges_marcas_con_primer_movimiento
    CHECK (services = '{}'::jsonb OR first_move_at IS NOT NULL);

-- Nadie escribía `aborted`, pero si alguna fila lo tiene se queda con un motivo que
-- lo dice: el CHECK de abajo no se puede añadir con filas que no lo cumplan.
UPDATE org_merges
   SET cancel_reason = 'cancelada antes de la migración 0136, sin motivo guardado',
       cancelled_at = coalesce(finished_at, updated_at)
 WHERE status = 'aborted';

ALTER TABLE org_merges ADD CONSTRAINT org_merges_cancelada_con_motivo
    CHECK (status <> 'aborted' OR (cancelled_at IS NOT NULL AND length(btrim(cancel_reason)) > 0));

CREATE FUNCTION org_merges_cancelar_guard() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.status = 'aborted' THEN
        RAISE EXCEPTION 'org_merges: una fusión cancelada no cambia (%)', OLD.id USING ERRCODE = '55000';
    END IF;
    -- La primera marca en `services` queda para siempre, aunque luego alguien la
    -- borre: es lo que dice que la fusión pasó el punto de no retorno.
    IF OLD.first_move_at IS NOT NULL THEN
        NEW.first_move_at := OLD.first_move_at;
    ELSIF NEW.services <> '{}'::jsonb THEN
        NEW.first_move_at := coalesce(NEW.first_move_at, now());
    END IF;
    IF NEW.status = 'aborted' THEN
        IF OLD.status <> 'failed' THEN
            RAISE EXCEPTION 'org_merges: solo se cancela una fusión detenida, y esta está en %', OLD.status
                USING ERRCODE = '55000';
        END IF;
        IF NEW.first_move_at IS NOT NULL OR OLD.services <> '{}'::jsonb OR NEW.services <> '{}'::jsonb THEN
            RAISE EXCEPTION 'org_merges: la fusión ya intentó mover servicios (desde %): pasado el punto de no retorno, no se cancela',
                NEW.first_move_at USING ERRCODE = '55000';
        END IF;
        IF EXISTS (SELECT 1 FROM organizations WHERE id = OLD.source_org_id AND status = 'merged') THEN
            RAISE EXCEPTION 'org_merges: el origen ya está fusionado: la identidad se movió y no se cancela'
                USING ERRCODE = '55000';
        END IF;
    END IF;
    RETURN NEW;
END $$;

CREATE TRIGGER org_merges_cancelar_guard BEFORE UPDATE ON org_merges
    FOR EACH ROW EXECUTE FUNCTION org_merges_cancelar_guard();
