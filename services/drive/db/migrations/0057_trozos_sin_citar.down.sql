-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
-- Vuelve a la 0056: quita la marca de los trozos sin citar y su índice. Los trozos ya
-- citados y los borrados no cambian; los pendientes se quedan como antes de la 0057.
DROP INDEX IF EXISTS cipher_blobs_sin_citar;
ALTER TABLE cipher_blobs DROP COLUMN IF EXISTS sin_citar_desde;
