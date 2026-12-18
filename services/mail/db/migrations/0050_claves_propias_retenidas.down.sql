-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Deshace 0050. Se niega si deshacerla perdería algo:
--   * una clave en `mail_claves_propias_retenidas` es el correo de un mensaje ya
--     purgado que espera a que la captura lo suelte; sin la tabla, nadie volvería a
--     saber que hay que borrarlo;
--   * una clave propia en `mail_private_purge_objects` aún no se ha borrado del
--     almacén; la restricción de 0048 no la admite y el trabajador anterior no
--     sabría borrarla.
-- Las dos se miran en mantenimiento: con la RLS forzada, sin una política que las
-- deje ver, la comprobación no vería nada y la bajada seguiría.
DO $$
DECLARE retenidas bigint; encoladas bigint;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT count(*) INTO retenidas FROM mail_claves_propias_retenidas;
 SELECT count(*) INTO encoladas FROM mail_private_purge_objects WHERE key LIKE 'messages/%';
 PERFORM set_config('app.maintenance','',true);
 IF retenidas>0 OR encoladas>0 THEN
  RAISE EXCEPTION 'mail_claves_propias_retenidas guarda % clave(s) propia(s) retenida(s) y mail_private_purge_objects % por borrar: deshacer la 0050 las perdería', retenidas, encoladas
   USING ERRCODE='55000',
         HINT='Espera a que se borren las capturas que las retienen y a que el trabajador de Mail vacíe la cola, o decide a mano qué hacer con ellas.';
 END IF;
END $$;

DROP FUNCTION mail_clave_propia_retenida(text);
ALTER TABLE mail_private_purge_objects DROP CONSTRAINT mail_private_purge_objects_key_check;
ALTER TABLE mail_private_purge_objects ADD CONSTRAINT mail_private_purge_objects_key_check CHECK (
    key ~ '^private-ingress/mail/[A-Za-z0-9_-]{1,128}\.age$'
    OR key ~ '^shared/mensajes/([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?/)?[0-9a-f]{64}\.eml$'
);
DROP TABLE mail_claves_propias_retenidas;
