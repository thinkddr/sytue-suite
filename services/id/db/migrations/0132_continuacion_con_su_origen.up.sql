-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- El paso del segundo factor sobre una sesión que ya existe (el SSO que tiene que
-- dar el código antes de soltar una fuente o borrar la cuenta, el step-up de la
-- consola) abría una sesión NUEVA con `auth_time` de ahora y `amr` pwd+mfa. Eso
-- fabricaba frescura —una sesión SSO de hace días quedaba «recién identificada»
-- con solo teclear el código— y el `amr` mentía: decía contraseña a quien había
-- entrado por el SSO de su organización.
--
-- La continuación guarda ahora de dónde viene: el `auth_time` y el primer factor
-- de la sesión de origen. Al dar el código, la sesión nueva conserva los dos y
-- añade `mfa`. El login con contraseña no viene de ninguna sesión: su primer
-- factor es `pwd`, el que acaba de dar, y su `auth_time` es el del código (nulo
-- aquí).
--
-- Nulo y vacío por defecto: una continuación emitida antes de esto (vive cinco
-- minutos) no sabe su origen, y la sesión que abra dirá solo `mfa`.
ALTER TABLE mfa_continuations
    ADD COLUMN IF NOT EXISTS auth_time timestamptz,
    ADD COLUMN IF NOT EXISTS amr text[] NOT NULL DEFAULT '{}';
