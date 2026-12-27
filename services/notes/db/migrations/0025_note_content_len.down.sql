-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
-- Refuse a rollback while notes exceed the old bound; never truncate.
ALTER TABLE notes DROP CONSTRAINT note_content_len;
ALTER TABLE notes ADD CONSTRAINT note_content_len CHECK (length(content) <= 200000);
ALTER TABLE notes ALTER COLUMN search
    SET EXPRESSION AS (
        setweight(to_tsvector('simple', plegar(coalesce(title, ''))), 'A') ||
        setweight(to_tsvector('simple', plegar(coalesce(content, ''))), 'B')
    );
