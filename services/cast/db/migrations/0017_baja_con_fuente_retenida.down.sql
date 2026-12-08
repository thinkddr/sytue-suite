-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve a la guarda común de 0013 para `person_blocks`: la baja de quien bloqueó
-- a alguien con Cast fuera de legacy vuelve a fallar con PST01.
CREATE OR REPLACE TRIGGER cast_private_blocks BEFORE INSERT OR UPDATE OR DELETE ON person_blocks
 FOR EACH ROW EXECUTE FUNCTION cast_private_row_guard();
DROP FUNCTION IF EXISTS cast_private_blocks_guard();
