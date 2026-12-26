-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Las guardas vuelven a ser las de la 0015 y la 0020. Lo ya borrado no vuelve.
DROP POLICY hub_private_notices_maintenance ON hub_private_notices;
DROP POLICY hub_private_snapshot_retira_correo ON hub_private_storage_snapshot;
DROP TRIGGER hub_private_snapshot_immutable ON hub_private_storage_snapshot;
CREATE TRIGGER hub_private_snapshot_immutable BEFORE UPDATE OR DELETE ON hub_private_storage_snapshot
 FOR EACH ROW EXECUTE FUNCTION sytue_private_storage_snapshot_immutable_v2();
ALTER TABLE hub_private_storage_snapshot ENABLE ALWAYS TRIGGER hub_private_snapshot_immutable;
DROP TRIGGER hub_private_notifications_delete_guard ON notifications;
DROP TRIGGER hub_private_notifications_guard ON notifications;
CREATE TRIGGER hub_private_notifications_guard BEFORE INSERT OR UPDATE OR DELETE ON notifications
 FOR EACH ROW EXECUTE FUNCTION hub_private_row_guard();
DROP FUNCTION hub_retirando_correo(text, text);
