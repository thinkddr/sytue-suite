-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- sytue:destructive-ok vuelta atrás de la 0135: solo sin sobres marcados como caducados
--
-- Se NIEGA si algún sobre de contraseña está marcado. Sin la marca, el servidor
-- volvería a tomarlo por bueno: quitar la última passkey con sobre dejaría los datos
-- cifrados sin abrir donde no lo estén ya, sin que nadie lo avisara. Para bajar,
-- primero que esas personas vuelvan a entrar en un navegador con la clave (el relevo
-- vuelve a cerrar el sobre y quita la marca) o que empiecen de cero.
BEGIN;
LOCK TABLE e2e_unlock_envelopes IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM e2e_unlock_envelopes WHERE stale_at IS NOT NULL) THEN
  RAISE EXCEPTION 'hay sobres de contraseña marcados como caducados (stale_at); bajar la 0135 los daría por buenos: se niega'
   USING ERRCODE = '55000';
 END IF;
END $$;
ALTER TABLE e2e_unlock_envelopes DROP CONSTRAINT IF EXISTS e2e_unlock_envelopes_stale_solo_contrasena;
ALTER TABLE e2e_unlock_envelopes DROP COLUMN IF EXISTS stale_at;
COMMIT;
