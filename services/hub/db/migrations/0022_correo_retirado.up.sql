-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LOS AVISOS DE CORREO SE VAN CON LA COPIA ANTIGUA DEL CORREO (decisión del dueño,
-- 2026-12-22). «Nuevo correo de X» guarda en claro el remitente y el asunto. Cuando Mail
-- retira la copia de una persona (`mail.private_source.retired`), el Hub borra esos
-- avisos (store.RetirarAvisosDeCorreo). Con la fuente de One congelada están además en
-- la captura, y las guardas de la 0011 y la 0015 no dejaban quitarlos de ningún sitio.
--
-- LA CAPTURA SE VACÍA, NO SE BORRA: la fila se queda con su id y `{}`. El recuento de la
-- fila de estado (`source_rows`) no puede cambiar, y una página con menos filas de las
-- declaradas la rechazan el lector (pg.ReadPrivateStorageSourcePage) y quien la importa.
-- Tamaño y huella son columnas generadas: salen de `{}` y siguen cuadrando.
--
-- LA LLAVE (`app.hub_correo_retirado`) nombra a UNA persona de UNA organización y solo la
-- pone esa operación, en su transacción. Como las demás llaves de las fuentes privadas,
-- no es una frontera de autorización: ata el borrado a quien lo pide a propósito.
CREATE FUNCTION hub_retirando_correo(t text, s text) RETURNS boolean
LANGUAGE sql STABLE SET search_path = pg_catalog, public AS $$
 SELECT coalesce(current_setting('app.hub_correo_retirado', true), '') = jsonb_build_array(t, s)::text;
$$;

-- `notifications`: la guarda de la 0015, partida en dos porque el WHEN de un disparador
-- que también es de INSERT no puede mirar OLD. Solo cambia el DELETE, y solo para ellos.
DROP TRIGGER hub_private_notifications_guard ON notifications;
CREATE TRIGGER hub_private_notifications_guard BEFORE INSERT OR UPDATE ON notifications
 FOR EACH ROW EXECUTE FUNCTION hub_private_row_guard();
CREATE TRIGGER hub_private_notifications_delete_guard BEFORE DELETE ON notifications
 FOR EACH ROW WHEN (NOT (OLD.source = 'mail' AND OLD.type = 'mail.message.received'
  AND hub_retirando_correo(OLD.tenant, OLD.subject)))
 EXECUTE FUNCTION hub_private_row_guard();

-- La captura: el guardián de la 0020 con la misma excepción. Lo que se puede hacer lo
-- cierra la política: vaciar un aviso, y nada más. No hay política de DELETE.
DROP TRIGGER hub_private_snapshot_immutable ON hub_private_storage_snapshot;
CREATE TRIGGER hub_private_snapshot_immutable BEFORE UPDATE OR DELETE ON hub_private_storage_snapshot
 FOR EACH ROW WHEN (NOT hub_retirando_correo(OLD.tenant, OLD.owner_sub))
 EXECUTE FUNCTION sytue_private_storage_snapshot_immutable_v2();
ALTER TABLE hub_private_storage_snapshot ENABLE ALWAYS TRIGGER hub_private_snapshot_immutable;
CREATE POLICY hub_private_snapshot_retira_correo ON hub_private_storage_snapshot FOR UPDATE
 USING (kind = 'notification' AND hub_retirando_correo(tenant, owner_sub)
  AND tenant = current_setting('app.tenant', true) AND owner_sub = current_setting('app.owner_sub', true))
 WITH CHECK (kind = 'notification' AND payload = '{}'::bytea
  AND tenant = current_setting('app.tenant', true) AND owner_sub = current_setting('app.owner_sub', true));

-- Las copias que esperan con la fuente congelada (0014) no son parte de ella: las de
-- correo caducan en la purga del servicio, que hasta ahora no las veía.
CREATE POLICY hub_private_notices_maintenance ON hub_private_notices
 USING (current_setting('app.maintenance', true) = 'on');
