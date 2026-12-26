-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

-- Despliegues que no se quedan a medias ni dejan restos en el clúster.

-- checked_at: cuándo miró el controlador por última vez, como en domains y
-- managed_services (0047). Los pendientes se recorrían por updated_at, que un
-- fallo no mueve: cincuenta que fallan siempre paraban a los demás.
ALTER TABLE deployments ADD COLUMN IF NOT EXISTS checked_at timestamptz;

-- Por qué no se ha podido aprovisionar un servicio. Hasta ahora solo estaba en el
-- registro de la plataforma y el cliente veía «aprovisionando» sin fin.
ALTER TABLE managed_services ADD COLUMN IF NOT EXISTS last_error text NOT NULL DEFAULT '';

-- El desmontaje mira también los despliegues que fallaron hace más de una hora.
CREATE INDEX IF NOT EXISTS deployments_teardown_error_idx ON deployments (updated_at)
    WHERE status = 'error' AND torn_down_at IS NULL;

-- Una versión a la que se volvió con un rollback llevaba ya puesta la marca de
-- desmontada, así que al sustituirla después nadie la desmontó: sigue en el clúster
-- contestando en la dirección del proyecto. Se reconocen porque la marca es ANTERIOR
-- a su último cambio de estado. Sin la marca, el controlador las recoge en el
-- siguiente ciclo.
--
-- La puerta de mantenimiento: deployments lleva RLS forzada.
SELECT set_config('app.maintenance', 'on', false);
UPDATE deployments SET torn_down_at = NULL
 WHERE status IN ('retired', 'canceled') AND torn_down_at < updated_at;
SELECT set_config('app.maintenance', '', false);
