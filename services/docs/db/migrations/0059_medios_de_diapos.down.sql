-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- A un tipo enumerado no se le quita un valor: se rehace sin él. Las filas de los medios se
-- borran; sus objetos se van cuando se borre cada documento (docs/<id>/ entero).
DELETE FROM doc_blobs WHERE format::text = 'media';
ALTER TYPE blob_format RENAME TO blob_format_con_medios;
CREATE TYPE blob_format AS ENUM ('sytue-crdt', 'ooxml', 'odf', 'pdf', 'html', 'markdown');
ALTER TABLE doc_blobs ALTER COLUMN format TYPE blob_format USING format::text::blob_format;
DROP TYPE blob_format_con_medios;
