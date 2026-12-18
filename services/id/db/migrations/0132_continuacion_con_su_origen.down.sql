-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- sytue:destructive-ok vuelta atrás de la 0132: solo guardaban el origen de continuaciones de cinco minutos
ALTER TABLE mfa_continuations
    DROP COLUMN IF EXISTS amr,
    DROP COLUMN IF EXISTS auth_time;
