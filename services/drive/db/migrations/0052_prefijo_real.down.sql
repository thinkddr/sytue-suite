-- SPDX-License-Identifier: Apache-2.0
-- Vuelve a la 0051: la cola con storage_key como clave primaria, sin prefijo real
-- ni cerrojo de la cola, y los ganchos de la purga del tenant (0045) y de la fusión
-- (0048) como estaban.
--
-- SE NIEGA si deshacerla perdería algo:
--  * blobs_prefijo_real con alguna fila: es lo único que dice bajo qué organización
--    está el objeto de una clave que pasó por una fusión. Sin ella, el barrido de
--    antes lo buscaría bajo el nombre del destino y el objeto se quedaría para
--    siempre, sin que nadie supiera dónde.
--  * una clave apartada por no saber dónde está (sin_almacen): quitar la columna la
--    devolvería al barrido de antes, que la borraría bajo un nombre que puede no ser
--    el suyo, y se perdería la cuenta de lo que está por decidir.
--  * la misma clave en la cola con dos organizaciones: la clave primaria de antes no
--    las admite y habría que tirar una de las dos.
--  * de quién era una clave que ya no está en la cola (alguien la volvió a usar): el
--    barrido de la 0051 quitaría esas filas en su primera pasada y, si la clave
--    volviera a soltarse, la borraría sin mirar la retención de esas personas.
-- Antes hay que dejar que el barrido vacíe lo que pueda y decidir a mano lo demás
-- (docs/operations.md).
SELECT set_config('app.maintenance', 'on', true);
DO $$
DECLARE prefijos bigint; apartadas bigint; repetidas bigint; personas bigint;
BEGIN
 SELECT count(*) INTO prefijos FROM blobs_prefijo_real;
 SELECT count(*) INTO apartadas FROM blobs_candidatos WHERE sin_almacen IS NOT NULL;
 SELECT count(*) INTO repetidas FROM (SELECT storage_key FROM blobs_candidatos GROUP BY storage_key HAVING count(*) > 1) r;
 SELECT count(*) INTO personas FROM blobs_candidatos_personas p
  WHERE NOT EXISTS (SELECT 1 FROM blobs_candidatos c WHERE c.storage_key = p.storage_key);
 IF prefijos > 0 OR apartadas > 0 OR repetidas > 0 OR personas > 0 THEN
  RAISE EXCEPTION 'blobs_prefijo_real guarda % prefijo(s), blobs_candidatos % clave(s) sin almacén seguro y % clave(s) en más de una organización, y blobs_candidatos_personas % persona(s) de claves que ya no están en la cola', prefijos, apartadas, repetidas, personas
   USING ERRCODE = '55000',
         HINT = 'Deshacer la 0052 perdería dónde está el objeto de cada clave que pasó por una fusión. Deja que el barrido de huérfanos vacíe la cola, decide a mano las claves sin almacén y repite.';
 END IF;
END $$;

-- El disparador de la 0051, sin cerrojo.
CREATE OR REPLACE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
DECLARE
 baja boolean:=OLD.storage_key NOT LIKE 'ext/%'
  AND coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
      OLD.tenant, OLD.owner_sub), '') IN ('account_deleted', 'account_purged', 'erasure');
BEGIN
 IF baja THEN
  INSERT INTO public.blobs_candidatos_personas(storage_key, organizacion, persona)
   VALUES(OLD.storage_key, OLD.tenant, OLD.owner_sub) ON CONFLICT DO NOTHING;
 END IF;
 IF OLD.storage_key LIKE 'shared/%' THEN
  INSERT INTO public.blobs_candidatos(storage_key) VALUES(OLD.storage_key) ON CONFLICT DO NOTHING;
 ELSIF baja THEN
  INSERT INTO public.blobs_candidatos(storage_key, organizacion)
   VALUES(OLD.storage_key, OLD.tenant) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;
DROP FUNCTION IF EXISTS drive_blobs_candidatos_al_sacar();
DROP FUNCTION IF EXISTS drive_nombres_anteriores(text);
DROP FUNCTION IF EXISTS drive_blobs_candidatos_al_soltar();

ALTER TABLE blobs_candidatos
    DROP CONSTRAINT IF EXISTS blobs_candidatos_sin_almacen_propia,
    DROP COLUMN IF EXISTS sin_almacen,
    DROP CONSTRAINT IF EXISTS blobs_candidatos_clave;
ALTER TABLE blobs_candidatos ADD CONSTRAINT blobs_candidatos_pkey PRIMARY KEY (storage_key);

-- El gancho de la purga del tenant de la 0045, con su ON CONFLICT (storage_key).
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    candidatos integer := 0;
    almacen    record;
    frases     text[]  := '{}';
BEGIN
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;

    INSERT INTO blobs_candidatos (storage_key)
        SELECT DISTINCT k.storage_key FROM (
            SELECT storage_key FROM files WHERE tenant = t
            UNION ALL
            SELECT storage_key FROM file_versions WHERE tenant = t
        ) k
        WHERE k.storage_key LIKE 'shared/drive/%'
          AND k.storage_key NOT LIKE 'shared/drive/' || t || '/%'
    ON CONFLICT (storage_key) DO NOTHING;
    GET DIAGNOSTICS candidatos = ROW_COUNT;
    IF candidatos > 0 THEN
        frases := frases || format('%s fichero(s) compartido(s) entre organizaciones, candidatos al barrido de huérfanos', candidatos);
    END IF;

    SELECT kind, tunnel_site_id, tunnel_resource_id INTO almacen FROM external_storage WHERE tenant = t;
    IF FOUND THEN
        IF almacen.kind = 'nas' AND (almacen.tunnel_site_id > 0 OR almacen.tunnel_resource_id > 0) THEN
            INSERT INTO platform_tenant_purges (slug) VALUES (t) ON CONFLICT (slug) DO NOTHING;
            INSERT INTO platform_tenant_purge_keys (slug, key)
                VALUES (t, format('tunel-nas:%s:%s:%s', t, almacen.tunnel_site_id, almacen.tunnel_resource_id))
            ON CONFLICT DO NOTHING;
            frases := frases || 'el túnel de su NAS se desmonta'::text;
        END IF;
        frases := frases || format('lo que guardaba en su propio almacén (%s) se queda allí, porque es suyo', almacen.kind);
    END IF;

    IF cardinality(frases) = 0 THEN
        RETURN NULL;
    END IF;
    RETURN 'Drive: ' || array_to_string(frases, '; ');
END $$;

-- El gancho de la fusión de la 0048, sin anotar prefijos.
CREATE OR REPLACE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    cuotas integer;
    usos integer;
    raices integer := 0;
    r record;
    nombre text;
    n integer;
BEGIN
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;

    UPDATE quotas d SET used_bytes = d.used_bytes + o.used_bytes, updated_at = now()
      FROM quotas o
     WHERE d.tenant = target AND o.tenant = source;
    GET DIAGNOSTICS cuotas = ROW_COUNT;
    DELETE FROM quotas o
     WHERE o.tenant = source AND EXISTS (SELECT 1 FROM quotas d WHERE d.tenant = target);

    UPDATE quota_external_usage d SET bytes = greatest(d.bytes, o.bytes), updated_at = now()
      FROM quota_external_usage o
     WHERE d.tenant = target AND o.tenant = source AND o.app = d.app;
    GET DIAGNOSTICS usos = ROW_COUNT;
    DELETE FROM quota_external_usage o
     WHERE o.tenant = source
       AND EXISTS (SELECT 1 FROM quota_external_usage d WHERE d.tenant = target AND d.app = o.app);

    FOR r IN
        SELECT o.id AS origen, d.id AS destino
          FROM folders o
          JOIN folders d ON d.owner_sub = o.owner_sub AND d.tenant = target AND d.is_root
         WHERE o.tenant = source AND o.is_root
         ORDER BY o.owner_sub
    LOOP
        nombre := 'Mi unidad de ' || source;
        n := 1;
        WHILE EXISTS (
            SELECT 1 FROM folders h
             WHERE h.tenant = target AND h.parent_id = r.destino AND h.deleted_at IS NULL
               AND NOT h.is_root AND lower(h.name) = lower(nombre)
        ) LOOP
            n := n + 1;
            nombre := 'Mi unidad de ' || source || ' (' || n || ')';
        END LOOP;
        UPDATE folders SET is_root = false, parent_id = r.destino, name = nombre, updated_at = now()
         WHERE id = r.origen;
        raices := raices + 1;
    END LOOP;

    IF cuotas + usos + raices = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('drive: cuota juntada en el destino (%s), uso de otras apps juntado con el mayor de los dos (%s), raíces personales colgadas de la del destino (%s)',
                  cuotas, usos, raices);
END;
$$;

DROP TABLE blobs_prefijo_real;
