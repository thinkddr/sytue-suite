-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Retira el gancho. Sin él, la fusión de dos organizaciones que han usado Drive
-- vuelve a salir «no soportada» por la cuota (y por la raíz de quien está en las
-- dos), pero no rompe nada más: el motor solo lo llama si existe.

DROP FUNCTION IF EXISTS platform_merge_prepare(text, text);
