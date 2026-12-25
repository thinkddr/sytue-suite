-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

DROP INDEX IF EXISTS deployments_teardown_error_idx;
ALTER TABLE managed_services DROP COLUMN IF EXISTS last_error;
ALTER TABLE deployments DROP COLUMN IF EXISTS checked_at;
