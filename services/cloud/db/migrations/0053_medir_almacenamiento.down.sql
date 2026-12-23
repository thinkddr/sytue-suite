-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

DROP INDEX IF EXISTS managed_services_storage_meter_idx;
ALTER TABLE managed_services DROP COLUMN IF EXISTS metered_at;
