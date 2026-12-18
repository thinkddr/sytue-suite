-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- sytue:destructive-ok vuelta atrás de la 0136, que se niega si hay una cancelación con su motivo
--
-- Se NIEGA si alguna fusión se ha cancelado con `id cancel-merge`: bajar quitaría su
-- motivo y su fecha, y la fila se quedaría en `aborted` sin decir por qué ni cuándo.
-- Las que ya estaban en `aborted` antes de la 0136 solo tienen el motivo de relleno,
-- y esas no pierden nada.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM org_merges
                WHERE status = 'aborted'
                  AND cancel_reason <> 'cancelada antes de la migración 0136, sin motivo guardado') THEN
        RAISE EXCEPTION 'hay fusiones canceladas con su motivo: no se puede bajar la 0136 sin perderlo'
            USING ERRCODE = '55000';
    END IF;
END $$;
DROP TRIGGER IF EXISTS org_merges_cancelar_guard ON org_merges;
DROP FUNCTION IF EXISTS org_merges_cancelar_guard();
ALTER TABLE org_merges DROP CONSTRAINT IF EXISTS org_merges_cancelada_con_motivo;
ALTER TABLE org_merges DROP CONSTRAINT IF EXISTS org_merges_marcas_con_primer_movimiento;
-- `first_move_at` no lleva nada que no esté en `services` mientras nadie lo vacíe,
-- y sin la 0136 no hay cancelación que lo necesite.
ALTER TABLE org_merges DROP COLUMN IF EXISTS cancelled_at, DROP COLUMN IF EXISTS cancel_reason,
    DROP COLUMN IF EXISTS first_move_at;
