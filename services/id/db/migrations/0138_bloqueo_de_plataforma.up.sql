-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUIÉN SUSPENDIÓ LA CUENTA: EL BLOQUEO DE LA PLATAFORMA, MARCADO (2026-12-22).
--
-- Bloquear una cuenta desde la plataforma y suspenderla el directorio de su empresa
-- dejaban lo mismo: `users.status = 'suspended'`. Y el directorio repite `active: true`
-- en cada sincronización, así que levantaba el bloqueo sin que nadie lo pidiera. Con la
-- marca, store.UpdateUser (la vía de SCIM) no toca el estado de una cuenta bloqueada.
--
-- Tampoco la reactiva quien administra su organización (store.SetUserStatus): la marca la
-- pone store.BloquearDesdeLaPlataforma en la transacción que suspende, y solo la quita
-- DesbloquearDesdeLaPlataforma.
ALTER TABLE users ADD COLUMN platform_blocked_at timestamptz;

-- LAS YA BLOQUEADAS, desde la auditoría: cuentas que siguen suspendidas y cuya última
-- acción de la plataforma fue bloquearlas. El `target` es «correo: motivo»
-- (handlePlatformBlockUser); el motivo puede llevar «: », el correo no.
--
-- Fuera, la que su organización reactivó después (`user.reactivated`, con su id): si vuelve a
-- estar suspendida, no es por la plataforma. Reactivada en un lote no se distingue, porque su
-- auditoría solo dice cuántas fueron: queda marcada de más y la desbloquea la plataforma. Y
-- la que cambió de correo tras el bloqueo se queda sin marca: la auditoría no guarda su id.
--
-- `action LIKE 'platform.%'` va para usar audit_log_platform_idx (0045). Sin ámbito de RLS
-- (la migración no fija app.*), las políticas de 0127 dejan pasar.
WITH ultima AS (
    SELECT DISTINCT ON (lower(split_part(target, ': ', 1)))
           lower(split_part(target, ': ', 1)) AS correo, action, occurred_at
    FROM audit_log
    WHERE action LIKE 'platform.%'
      AND action IN ('platform.user.blocked', 'platform.user.unblocked')
    ORDER BY lower(split_part(target, ': ', 1)), occurred_at DESC, id DESC
)
UPDATE users u SET platform_blocked_at = b.occurred_at
FROM ultima b
WHERE b.action = 'platform.user.blocked'
  AND b.correo = lower(u.email)
  AND u.status = 'suspended'
  AND u.created_at <= b.occurred_at
  AND NOT EXISTS (SELECT 1 FROM audit_log r
                   WHERE r.action = 'user.reactivated' AND r.target = u.id::text
                     AND r.occurred_at > b.occurred_at);
