-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- EL SOBRE DE CONTRASEÑA DE LA CLAVE DE DESBLOQUEO, CADUCADO (ADR 0084, D25).
--
-- El sobre de contraseña (mig 0122) lo cierra el navegador con la contraseña de la
-- cuenta. «Olvidé mi contraseña», el reset de administración y la contraseña
-- temporal de la plataforma cambian el hash sin que ningún navegador lo vuelva a
-- cerrar con la nueva: el sobre sigue abriendo, pero solo con la contraseña de
-- antes. El servidor no lo sabía, y quitar después la última passkey con sobre se
-- hacía sin avisar de que los datos cifrados solo se abrirían donde ya estuvieran
-- abiertos.
--
--   * `stale_at` dice desde cuándo el sobre está cerrado con una contraseña que ya
--     no es la de la cuenta. Lo escribe la misma sentencia que cambia el hash
--     (store.SetPassword, store.SetTemporaryPassword) y lo borra volver a cerrarlo
--     con la contraseña nueva (store.PutUnlockEnvelope). Cambiarla sabiendo la
--     actual desde «Mi cuenta» o /account manda ese sobre nuevo con el cambio, así
--     que no queda marcado; si el navegador no lo pudo cerrar, sí, porque entonces
--     el sobre también abre solo con la de antes. El relevo del siguiente inicio de
--     sesión en un navegador que tiene la clave también lo vuelve a cerrar.
--   * Marcado, no borrado: en la duda no se borra. Quien recuerde la contraseña de
--     antes todavía lo puede abrir, y la huella de la clave sigue en la fila.
--   * Un sobre marcado no cuenta como forma de abrir la clave: ni al quitar una
--     passkey (aviso de «Mi cuenta» y de /account) ni en lo que se le dice a la
--     persona. El relevo lo sigue recibiendo, para decir que la contraseña cambió.
--   * Solo los de contraseña: una passkey no cambia al restablecer la contraseña.
--   * Los que ya caducaron antes de esta migración se marcan aquí, desde la
--     auditoría, solo donde no hay duda (abajo). Los demás quedan sin marca, y por
--     eso quitar la ÚLTIMA passkey sigue avisando siempre.
ALTER TABLE e2e_unlock_envelopes ADD COLUMN stale_at timestamptz;
ALTER TABLE e2e_unlock_envelopes ADD CONSTRAINT e2e_unlock_envelopes_stale_solo_contrasena
    CHECK (stale_at IS NULL OR kind = 'password');

-- LOS QUE CADUCARON ANTES. Un sobre de contraseña cuyo `updated_at` es anterior a un
-- cambio de contraseña de la misma persona se cerró con la de antes. Las dos horas
-- son de la base (now() de su transacción), así que se pueden comparar, y los tres
-- caminos que se miran escriben su auditoría DESPUÉS de confirmar el hash nuevo, y
-- así ha sido desde que existen los sobres (0122):
--   * `auth.password.reset_completed` («olvidé mi contraseña»; la persona es actor_id),
--   * `user.password.reset` (reset de administración; la persona es `target`),
--   * `user.password.changed` (sabiendo la actual; la persona es actor_id). Este manda
--     el sobre nuevo DESPUÉS de auditar (guardarSobreDeContrasena), así que, si llegó,
--     su `updated_at` es posterior y no se marca; si no llegó, el sobre abre solo con
--     la de antes y la marca es lo cierto.
-- Lo vuelto a cerrar después (el relevo del siguiente inicio de sesión) tiene un
-- `updated_at` posterior y tampoco se marca. La comparación es estricta: con la misma
-- hora no se sabe, y en la duda no se marca.
--
-- Fuera, a propósito, y por eso siguen sin marca y con el aviso de siempre:
--   * la contraseña temporal de la plataforma: su auditoría nombra a la persona por
--     su correo dentro de un texto libre (`correo: motivo`), y el correo pudo cambiar;
--   * un cambio cuya auditoría no se escribió (`_ = s.store.Audit`, no aborta nada) o
--     cuya fila ya no está.
-- Lo que esto puede marcar de más es un sobre vuelto a cerrar con la contraseña nueva
-- en el instante entre confirmar el hash y escribir la auditoría: le sobraría un
-- aviso, no le faltaría ninguno.
--
-- `occurred_at` acotado por el sobre más antiguo: la auditoría no se purga nunca, y
-- así solo se recorre lo posterior a 0122 (audit_log_occurred_idx). Sin ámbito de RLS
-- (la migración no fija app.*), las políticas de 0127 dejan pasar.
WITH cambios AS (
    SELECT CASE a.action WHEN 'user.password.reset' THEN lower(a.target)
                         ELSE a.actor_id::text END AS persona,
           a.occurred_at
    FROM audit_log a
    WHERE a.action IN ('auth.password.reset_completed', 'user.password.reset', 'user.password.changed')
      AND a.occurred_at > (SELECT min(updated_at) FROM e2e_unlock_envelopes WHERE kind = 'password')
),
caducados AS (
    SELECT e.user_id, min(c.occurred_at) AS desde
    FROM e2e_unlock_envelopes e
    JOIN cambios c ON c.persona = e.user_id::text AND c.occurred_at > e.updated_at
    WHERE e.kind = 'password'
    GROUP BY e.user_id
)
UPDATE e2e_unlock_envelopes e SET stale_at = k.desde
FROM caducados k
WHERE e.user_id = k.user_id AND e.kind = 'password' AND e.stale_at IS NULL;
