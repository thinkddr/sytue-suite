-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

ALTER TABLE billing_accounts
    DROP COLUMN IF EXISTS plan_since,
    DROP COLUMN IF EXISTS plan_before;
