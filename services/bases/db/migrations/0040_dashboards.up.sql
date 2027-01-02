-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Sytue Dashboards sobre Sytue Bases (ADR 0103): orígenes de datos externos, tablas que se
-- llenan desde ellos e informes.
--
-- Las reglas de siempre (0001, 0004): RLS forzada con las dos políticas y claves foráneas
-- COMPUESTAS (tenant, …) con ON UPDATE CASCADE y diferidas. Nada de esto entra en la
-- instantánea de la fuente privada (0033), así que, como comentarios y scripts, no se valla
-- aquí; los registros que escribe un refresco sí, con el disparador de base_records (0036).

-- Un origen es a dónde se va a leer y con qué credencial: de UNA base y de su propietario.
CREATE TABLE base_sources (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant      text NOT NULL,
    base_id     uuid NOT NULL,
    name        text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    kind        text NOT NULL CHECK (kind IN ('rest', 'postgres', 'mysql', 'sqlserver', 'gateway')),
    -- Lo público, ya saneado (connectors.SanitizeConfig). Nunca un secreto.
    config      jsonb NOT NULL DEFAULT '{}'::jsonb,
    -- La credencial, cifrada con AES-256-GCM y atada al id de esta fila. NULL = no lleva.
    credentials bytea,
    created_by  text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant, id, base_id),
    FOREIGN KEY (tenant, base_id) REFERENCES bases (tenant, id)
        ON DELETE CASCADE ON UPDATE CASCADE DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX base_sources_por_base ON base_sources (tenant, base_id, created_at);

-- Una tabla ALIMENTADA: su contenido es lo que contesta el origen, y por eso nadie la
-- escribe a mano. Una fila por tabla.
CREATE TABLE base_feeds (
    tenant          text NOT NULL,
    table_id        uuid NOT NULL,
    base_id         uuid NOT NULL,
    source_id       uuid NOT NULL,
    -- Qué se pide (connectors.QuerySpec, saneada).
    spec            jsonb NOT NULL,
    -- [{"name": columna del origen, "field": id del campo}]. Un campo borrado se queda aquí:
    -- es como se recuerda que esa columna no se quiere.
    columns         jsonb NOT NULL DEFAULT '[]'::jsonb,
    -- La columna que identifica cada fila en el origen; '' = se comparan enteras.
    key_column      text NOT NULL DEFAULT '',
    -- NULL = solo a mano.
    refresh_minutes integer CHECK (refresh_minutes BETWEEN 15 AND 10080),
    next_run_at     timestamptz,
    -- El arrendamiento del refresco en curso: quien aplica el resultado comprueba que sigue
    -- siendo el suyo.
    running_until   timestamptz,
    last_run_at     timestamptz,
    last_ok_at      timestamptz,
    -- Código corto del último fallo ('' = salió bien). Nunca el mensaje del origen.
    last_error      text NOT NULL DEFAULT '' CHECK (last_error ~ '^[a-z_]{0,40}$'),
    failures        integer NOT NULL DEFAULT 0,
    -- Valores que no cabían en el tipo de su campo, y si el origen tenía más filas.
    rejected        integer NOT NULL DEFAULT 0,
    truncated       boolean NOT NULL DEFAULT false,
    PRIMARY KEY (tenant, table_id),
    FOREIGN KEY (tenant, table_id, base_id) REFERENCES base_tables (tenant, id, base_id)
        ON DELETE CASCADE ON UPDATE CASCADE DEFERRABLE INITIALLY DEFERRED,
    -- Sin cascada: un origen del que se alimenta una tabla no se borra.
    FOREIGN KEY (tenant, source_id, base_id) REFERENCES base_sources (tenant, id, base_id)
        ON UPDATE CASCADE DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX base_feeds_pendientes ON base_feeds (next_run_at) WHERE next_run_at IS NOT NULL;
CREATE INDEX base_feeds_por_origen ON base_feeds (tenant, source_id);

-- Un informe: páginas con visuales sobre las tablas de la base (dominio.Informe).
CREATE TABLE base_reports (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant     text NOT NULL,
    base_id    uuid NOT NULL,
    name       text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    content    jsonb NOT NULL CHECK (length(content::text) <= 600000),
    rev        bigint NOT NULL DEFAULT 1,
    position   integer NOT NULL DEFAULT 0,
    created_by text NOT NULL,
    updated_by text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant, id),
    FOREIGN KEY (tenant, base_id) REFERENCES bases (tenant, id)
        ON DELETE CASCADE ON UPDATE CASCADE DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX base_reports_por_base ON base_reports (tenant, base_id, position, created_at);

ALTER TABLE base_sources ENABLE ROW LEVEL SECURITY;
ALTER TABLE base_sources FORCE ROW LEVEL SECURITY;
CREATE POLICY base_sources_tenant_isolation ON base_sources
    USING (tenant = current_setting('app.tenant', true))
    WITH CHECK (tenant = current_setting('app.tenant', true));
CREATE POLICY base_sources_platform_merge ON base_sources
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');

ALTER TABLE base_feeds ENABLE ROW LEVEL SECURITY;
ALTER TABLE base_feeds FORCE ROW LEVEL SECURITY;
CREATE POLICY base_feeds_tenant_isolation ON base_feeds
    USING (tenant = current_setting('app.tenant', true))
    WITH CHECK (tenant = current_setting('app.tenant', true));
CREATE POLICY base_feeds_platform_merge ON base_feeds
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
-- Solo lectura, para que el bucle encuentre qué toca sin saber de qué organización es; el
-- refresco en sí va en la transacción de ESA organización (como base_recalc).
CREATE POLICY base_feeds_publico ON base_feeds FOR SELECT
    USING (current_setting('app.bases_publico', true) = 'on');

ALTER TABLE base_reports ENABLE ROW LEVEL SECURITY;
ALTER TABLE base_reports FORCE ROW LEVEL SECURITY;
CREATE POLICY base_reports_tenant_isolation ON base_reports
    USING (tenant = current_setting('app.tenant', true))
    WITH CHECK (tenant = current_setting('app.tenant', true));
CREATE POLICY base_reports_platform_merge ON base_reports
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
