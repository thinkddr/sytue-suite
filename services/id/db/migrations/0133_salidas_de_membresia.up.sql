-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- CUÁNDO SE QUITÓ A ALGUIEN DE UNA ORGANIZACIÓN (D6, ventana de gracia).
--
-- El barrido de las fuentes de quien se va (merge.DecidirSuelta) soltaba lo
-- congelado de un ex miembro con la cuenta viva en la primera pasada después de
-- quitarle, diez minutos como mucho. Un error al quitar a alguien no tenía arreglo:
-- volver a invitarle le devolvía la membresía, pero no lo que ya se había soltado.
-- El dueño eligió 30 días de gracia (merge.GraciaExMiembro), y para contarlos hay
-- que saber CUÁNDO se le quitó: quitar una membresía borra su fila, y con ella su
-- fecha.
--
--   * Una fila por organización y persona, escrita en la misma sentencia que borra
--     la membresía (store.quitarMembresias: quitarle desde la consola y la fusión,
--     que vacía la organización absorbida). Volver a darle membresía la borra
--     (UpsertMembership, y la fusión en el destino): la gracia se cuenta desde la
--     ÚLTIMA vez que se le quitó.
--   * La purga de una cuenta borrada no la escribe: borra las suyas. Una cuenta
--     borrada no vuelve, la gracia no le sirve de nada, y la purga existe para
--     romper el vínculo entre la persona y sus organizaciones.
--
-- Quien se fue ANTES de esta migración no tiene fila, y no se sabe cuándo se fue.
-- En la duda se espera: su gracia se cuenta desde que esta migración se aplicó, y
-- eso es lo que guarda `membership_departures_since`, una sola fila.
--
-- RLS como `memberships` (0127): por organización Y por persona.

CREATE TABLE membership_departures (
    org_id     uuid        NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    removed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);

-- La purga de una cuenta borra las suyas por persona.
CREATE INDEX membership_departures_user_idx ON membership_departures (user_id);

ALTER TABLE membership_departures ENABLE ROW LEVEL SECURITY;
ALTER TABLE membership_departures FORCE ROW LEVEL SECURITY;
CREATE POLICY membership_departures_ambito ON membership_departures
    USING (id_ambito_org(org_id) AND id_ambito_persona(user_id))
    WITH CHECK (id_ambito_org(org_id) AND id_ambito_persona(user_id));

-- Desde cuándo se guardan las salidas. Sin organización ni persona: no lleva RLS.
CREATE TABLE membership_departures_since (
    unica boolean     PRIMARY KEY DEFAULT true CHECK (unica),
    since timestamptz NOT NULL DEFAULT now()
);
INSERT INTO membership_departures_since DEFAULT VALUES;
