-- SPDX-License-Identifier: Apache-2.0
DROP INDEX app_instances_external_due;
ALTER TABLE app_instances DROP COLUMN external_check_at, DROP COLUMN external_counts_enc;
