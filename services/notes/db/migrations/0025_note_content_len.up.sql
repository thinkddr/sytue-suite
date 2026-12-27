-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
-- Permite notas largas (importadas o escritas) hasta 4 MiB en vez de 200 KB,
-- acotando el tsvector generado a los primeros 200 000 caracteres para no
-- superar el tope de 1 MiB de tsvector en PostgreSQL.
ALTER TABLE notes DROP CONSTRAINT note_content_len;
ALTER TABLE notes ADD CONSTRAINT note_content_len CHECK (octet_length(content) <= 4194304);
ALTER TABLE notes ALTER COLUMN search
    SET EXPRESSION AS (
        setweight(to_tsvector('simple', plegar(coalesce(title, ''))), 'A') ||
        setweight(to_tsvector('simple', plegar(left(coalesce(content, ''), 200000))), 'B')
    );
