-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- EL AVISO DE QUE EL CORREO NUEVO ESPERA A PASAR A LA BÓVEDA (ADR 0087, entrega 5).
--
-- Con Matrix retirada del correo, el MX aplaza (450 4.2.1) el correo de quien
-- todavía no ha pasado a la bóveda (delivery/aplazar.go). El remitente reintenta y,
-- a los pocos días, se rinde y le devuelve el mensaje. Hasta ahora solo quedaba en el
-- registro: quien no abría Mail perdía correo sin enterarse. Ahora se le avisa en la
-- campana del Hub, como mucho UNA VEZ POR CUENTA Y DÍA.
--
-- El límite va en la base y no en memoria (hubnotify.UnaVez) porque el MX corre en
-- todas las réplicas de Mail (de 2 a 8 con el HPA) y cada reintento de cada remitente
-- cae en una cualquiera: en memoria serían hasta ocho avisos al día, y otro tras cada
-- reinicio. Aquí cada aviso se RESERVA con una sola sentencia (INSERT … ON CONFLICT
-- … WHERE … RETURNING), así que dos réplicas a la vez no lo mandan dos veces.
--
-- Una fila por cuenta: cuándo se le avisó por última vez. Nada del correo, ni el
-- remitente, ni el motivo. Se va con la cuenta.
CREATE TABLE mail_deferred_notices (
    account_id  uuid        PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
    tenant      text        NOT NULL,
    notified_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE mail_deferred_notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE mail_deferred_notices FORCE  ROW LEVEL SECURITY;

CREATE POLICY mail_deferred_notices_tenant_isolation ON mail_deferred_notices
    USING (tenant = current_setting('app.tenant', true))
    WITH CHECK (tenant = current_setting('app.tenant', true));

-- La de fusión de organizaciones (ver 0010): sin ella, la fusión abortaría en el
-- preflight por esta tabla.
CREATE POLICY mail_deferred_notices_platform_merge ON mail_deferred_notices
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
