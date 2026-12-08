-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve a la guarda común de 0036 para `favorites`: la baja de una cuenta con
-- Drive fuera de legacy vuelve a fallar con PST01.
CREATE OR REPLACE TRIGGER drive_private_favorites_guard BEFORE INSERT OR UPDATE OR DELETE ON favorites
    FOR EACH ROW EXECUTE FUNCTION drive_private_storage_row_guard();
DROP FUNCTION IF EXISTS drive_private_favorites_guard();
