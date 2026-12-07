-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Retira el estado del limitador compartido. Sin la tabla, el cubo de los avisos de
-- llamada falla en cada consulta y Docs deja de avisar (la llamada sigue): revertir
-- esto exige revertir también el código que lo usa.
--
-- sytue:destructive-ok solo guarda contadores efímeros de ventana; perderlos
-- reinicia los cubos, no borra contenido de nadie.

DROP TABLE IF EXISTS platform_rate_limits;
