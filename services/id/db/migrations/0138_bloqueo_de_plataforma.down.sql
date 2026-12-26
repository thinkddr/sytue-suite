-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Las cuentas bloqueadas siguen suspendidas: bajar no devuelve el acceso a nadie. Pero sin
-- la marca, el directorio de su empresa vuelve a poder reactivarlas (ver la subida). Volver
-- a subir la rehace desde la auditoría.
ALTER TABLE users DROP COLUMN platform_blocked_at;
