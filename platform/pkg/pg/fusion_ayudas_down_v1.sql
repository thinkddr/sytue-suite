-- SPDX-License-Identifier: Apache-2.0
-- Retira las ayudas de los ganchos de fusión (fusion_ayudas_v1.sql).
DROP FUNCTION IF EXISTS sytue_fusion_apartar_colecciones(regclass, text, text);
DROP FUNCTION IF EXISTS sytue_fusion_descartar_repetidas(regclass, text[], text, text);
DROP FUNCTION IF EXISTS sytue_fusion_nombre_libre(text, text, integer, text, text[]);
DROP FUNCTION IF EXISTS sytue_fusion_nombre_con_origen(text, text, integer, integer);
