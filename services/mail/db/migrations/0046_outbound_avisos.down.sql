-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

ALTER TABLE outbound
    DROP COLUMN IF EXISTS auto_submitted,
    DROP COLUMN IF EXISTS delay_notified_at,
    DROP COLUMN IF EXISTS recoveries;
