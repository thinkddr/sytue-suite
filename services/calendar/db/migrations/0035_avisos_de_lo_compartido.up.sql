-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LOS RECORDATORIOS DE UN CALENDARIO COMPARTIDO AVISAN A TODOS LOS QUE LO VEN (decisión
-- del dueño, 2026-12-28; ADR 0039). Hasta aquí el destinatario era solo el dueño (0002).
--
-- La fila sigue siendo una por aviso, la del dueño: a quién llega se resuelve con
-- calendar_shares al dispararse. Lo que cada persona hace con el suyo —descartarlo,
-- posponerlo— no puede tocar el de las demás, y va en una COPIA de la fila:
--
--   copia_de  de qué recordatorio es copia. Se va con él (editar el evento lo rehace).
--   share_id  por qué permiso lo ve su dueña o dueño. Al dejar de compartir se va la
--             copia, y con ella lo que hubiera pospuesto. NULL en la del dueño.
--   faltan    a quiénes no les ha llegado todavía, cuando el Hub recogió unos sí y otros
--             no: se reintenta solo con ellos. NULL: con todos.

ALTER TABLE calendar_reminders
    ADD COLUMN copia_de uuid REFERENCES calendar_reminders (id) ON DELETE CASCADE,
    ADD COLUMN share_id uuid REFERENCES calendar_shares (id) ON DELETE CASCADE,
    ADD COLUMN faltan   text[];

-- «¿Tiene ya copia esta persona?», y el borrado en cascada desde cada lado.
CREATE INDEX calendar_reminders_copia_idx
    ON calendar_reminders (copia_de, owner_sub)
    WHERE copia_de IS NOT NULL;
CREATE INDEX calendar_reminders_share_idx
    ON calendar_reminders (share_id)
    WHERE share_id IS NOT NULL;

-- Los de los calendarios que alguien tiene compartidos, por calendario y hora: su
-- campana y lo que su dispositivo deja programado.
CREATE INDEX calendar_reminders_calendario_idx
    ON calendar_reminders (tenant, calendar_id, trigger_at, id)
    WHERE copia_de IS NULL;
