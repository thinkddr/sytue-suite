-- Preferencia privada de navegación. Sin nombres, mensajes ni permisos adicionales.
ALTER TABLE app_instances ADD COLUMN external_channel_selection jsonb;
