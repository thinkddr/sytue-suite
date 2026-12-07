-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LO QUE CLOUD GUARDA FUERA DE SU BASE, AL PURGAR UN TENANT (ADR 0054, enmienda del
-- 2026-12-04). La purga de Sytue ID borra las filas y el trabajador de purga
-- borra los objetos; en Cloud eso no llegaba a lo que las filas describían y no
-- vive en la base: el namespace `tenant-<slug>` del clúster (las apps, sus
-- Postgres con sus volúmenes, sus secretos), los buckets de los servicios de
-- almacenamiento, los logs de build, las copias de los Postgres y las imágenes del
-- registry de cada proyecto.
--
-- 1. El gancho anota en la orden lo que solo nombran las filas que se van a
--    borrar: el objeto del log de cada build (`logs_key`) y el bucket de cada
--    servicio de almacenamiento (`bucket:<nombre>`, el mismo nombre que
--    controller.storageBucketName). El namespace, la caché de builds y las
--    copias (`backups/<slug>/`) se deducen del slug y no hace falta anotarlos.
--
-- 2. El slug de cada proyecto queda RETENIDO (CLOUD-08). Un proyecto borrado
--    retiene su slug hasta que se borran sus imágenes y pasan 90 días, porque
--    quien lo tomara heredaría `<slug>.apps…` y el repositorio `<registry>/<slug>`.
--    La purga borra la fila del proyecto, y con ella la retención: el slug quedaba
--    libre en el acto con las imágenes todavía en el registry. La tabla lleva
--    `slug` y no `tenant`, como la cola, para que la propia purga no se la lleve.
CREATE TABLE slugs_de_tenants_purgados (
    slug                 text        PRIMARY KEY
                         CHECK (slug ~ '^[a-z0-9]([a-z0-9-]{0,38}[a-z0-9])?$'),
    purgado_en           timestamptz NOT NULL DEFAULT now(),
    -- NULL hasta que el controlador borre las imágenes del registry; mientras
    -- tanto, y 90 días desde la purga, nadie puede crear un proyecto con el slug.
    imagenes_borradas_en timestamptz
);

CREATE INDEX slugs_de_tenants_purgados_pendientes_idx
    ON slugs_de_tenants_purgados (purgado_en) WHERE imagenes_borradas_en IS NULL;

-- Sin acceso de ninguna transacción de negocio: la escribe la purga (app.merge)
-- y la leen el alta de proyectos (con su puerta de mantenimiento, como la reserva
-- del slug de un proyecto borrado) y el controlador.
ALTER TABLE slugs_de_tenants_purgados ENABLE ROW LEVEL SECURITY;
ALTER TABLE slugs_de_tenants_purgados FORCE ROW LEVEL SECURITY;
CREATE POLICY slugs_de_tenants_purgados_merge ON slugs_de_tenants_purgados
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
CREATE POLICY slugs_de_tenants_purgados_maintenance ON slugs_de_tenants_purgados
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

CREATE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    logs    integer := 0;
    buckets integer := 0;
    slugs   integer := 0;
BEGIN
    -- Solo dentro de una purga (como los ganchos de Mail, Rooms y Sytue Web).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM projects WHERE tenant = t) THEN
        RETURN NULL;
    END IF;

    INSERT INTO platform_tenant_purges (slug) VALUES (t) ON CONFLICT (slug) DO NOTHING;
    INSERT INTO platform_tenant_purge_keys (slug, key)
        SELECT t, logs_key FROM builds WHERE tenant = t AND logs_key <> ''
    ON CONFLICT DO NOTHING;
    GET DIAGNOSTICS logs = ROW_COUNT;
    INSERT INTO platform_tenant_purge_keys (slug, key)
        SELECT t, 'bucket:sytue-app-' || replace(id::text, '-', '')
        FROM managed_services WHERE tenant = t AND kind = 'storage'
    ON CONFLICT DO NOTHING;
    GET DIAGNOSTICS buckets = ROW_COUNT;

    -- Todos los proyectos que aún retenían su slug: los vivos y los borrados cuya
    -- retención no había acabado. Si el slug ya estaba retenido por otra purga, la
    -- retención empieza de nuevo: puede haber imágenes nuevas.
    INSERT INTO slugs_de_tenants_purgados (slug)
        SELECT DISTINCT slug FROM projects
        WHERE tenant = t
          AND (deleted_at IS NULL OR purged_at IS NULL OR deleted_at > now() - interval '90 days')
    ON CONFLICT (slug) DO UPDATE SET purgado_en = now(), imagenes_borradas_en = NULL;
    GET DIAGNOSTICS slugs = ROW_COUNT;

    RETURN format('Cloud: %s log(s) de build y %s bucket(s) se borran fuera de la base; %s slug(s) retenido(s) hasta borrar sus imágenes',
        logs, buckets, slugs);
END $$;

COMMENT ON FUNCTION platform_tenant_purge_prepare(text) IS
    'Gancho de la purga de tenant: anota los logs de build y los buckets, y retiene los slugs de proyecto. Lo llama pg.PurgarTenant.';
