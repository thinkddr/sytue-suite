-- SPDX-License-Identifier: Apache-2.0
-- A lease and one encrypted checkpoint per personal connection. The scan
-- reuses 0008 for just the tenant / instance IDs. All writes are tenant scoped.
ALTER TABLE app_instances
  ADD COLUMN external_check_at timestamptz,
  ADD COLUMN external_counts_enc text;
CREATE INDEX app_instances_external_due ON app_instances(external_check_at NULLS FIRST, id)
  WHERE status='active' AND external_chat_actor<>'' AND config->>'_external_alerts'='yes';
