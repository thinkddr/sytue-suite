-- SPDX-License-Identifier: Apache-2.0
-- LO QUE DRIVE AÚN NO BORRABA DEL ALMACÉN TRAS UNA BAJA (tanda 9, M4).
--
-- sytue:destructive-ok la clave primaria de blobs_candidatos pasa a UNIQUE NULLS NOT DISTINCT (storage_key, organizacion): el binario anterior no la nombra (sus ON CONFLICT van sin columnas) y el gancho de la purga del tenant que sí la nombraba se redefine aquí
--
-- Desde la 0051 el barrido borra la clave propia que suelta la baja de una persona.
-- Tres casos se quedaban en el almacén; esta migración arregla los tres. Lo del
-- almacén externo (ext/) sigue fuera: el barrido no sabe llegar a él y nadie lo
-- encola.
--
-- 1. EL PREFIJO REAL DE CADA CLAVE PROPIA. Los objetos de Drive no cambian de
--    prefijo al fusionar: una fila que pasa del origen al destino sigue apuntando a
--    un objeto bajo tenants/<origen>/, y la cola lo apuntaba con el nombre de la
--    fila (el destino), donde no está. Ahora lo anota el gancho de la fusión,
--    ANTES de mover las filas: blobs_prefijo_real dice, por clave, bajo qué
--    organización está su objeto. Va por clave y no por fila porque es la clave la
--    que vive en un sitio: una copia del fichero en el destino reutiliza la misma
--    clave y el mismo objeto. Una clave que no está en la tabla está bajo el nombre
--    de la fila que la usa, porque solo una fusión mueve filas de organización.
--    Con organizacion NULL NO SE SABE: el barrido pregunta al almacén (punto 4) y,
--    si sigue sin saberse, no la borra y la cuenta (blobs_candidatos.sin_almacen).
--    Pasa en dos casos:
--      - la misma clave en el origen y en el destino de una fusión (dos objetos
--        distintos con el mismo nombre relativo; con UUID, casi imposible);
--      - lo que ya se había fusionado antes de esta migración, que nadie anotó: las
--        claves de las organizaciones que la admisión de ámbito (0039) sabe que han
--        absorbido otra se marcan aquí como dudosas. De las fusiones anteriores a la
--        0039 (2026-11-26) no queda rastro en esta base: si hubo alguna, el barrido
--        buscará el objeto bajo el nombre del destino, no lo encontrará y el objeto
--        se quedará (fuga, no pérdida).
--    Equivocarse de prefijo nunca borra lo que alguien usa: antes de borrar, el
--    barrido mira que NINGUNA fila de ninguna organización use esa clave.
--
-- 2. LA MISMA CLAVE PROPIA EN DOS ORGANIZACIONES. La clave primaria de
--    blobs_candidatos era solo storage_key, y la segunda organización que soltaba
--    la misma clave relativa (otro objeto, bajo otro prefijo) no se encolaba. Ahora
--    es (storage_key, organizacion), con NULLS NOT DISTINCT para que una compartida
--    (sin organización) siga siendo una sola.
--
-- 3. LA BAJA QUE SUELTA UNA CLAVE MIENTRAS EL BARRIDO LA SACA. El barrido veía la
--    clave en uso por la misma fila que la baja estaba borrando; la baja intentaba
--    encolarla, chocaba con la fila de la cola (bloqueada por el barrido, que no
--    hace esperar a un ON CONFLICT DO NOTHING) y no hacía nada; y el barrido sacaba
--    la clave de la cola y, con ella, la fila de la persona recién anotada. La
--    clave se quedaba sin nadie que la borrara y sin la retención de quien la
--    soltó. Ahora quien suelta claves (el disparador de la baja, la papelera y la
--    purga del tenant) toma un cerrojo COMPARTIDO antes de anotar, y el barrido,
--    antes de sacar de la cola una clave porque la ve en uso, toma ese mismo
--    cerrojo EN EXCLUSIVA, sin esperar, y vuelve a mirar: si alguien está soltando,
--    la deja en la cola para la pasada siguiente; si el barrido lo tiene, quien
--    suelta espera a que termine esa clave y anota después. El barrido lo tiene solo
--    lo que tarda en volver a mirar una clave y sacarla —nunca mientras borra del
--    almacén—: quien suelta espera milisegundos, no una pasada entera. Es uno solo y
--    no uno por clave a propósito: una baja suelta miles de claves en una
--    transacción, y miles de cerrojos agotarían la tabla de cerrojos del servidor
--    (max_locks_per_transaction); y como nadie toma dos, no hay interbloqueo
--    posible. Las bajas no se esperan entre sí.
--
--    Borrar no necesita el cerrojo: el barrido solo borra una clave que no usa
--    NINGUNA fila, y quien la suelta la estaba usando; y quien la vuelve a usar
--    (OlvidarBlobCandidato) espera a la fila de la cola, que el barrido tiene
--    bloqueada mientras borra.
--
-- 4. DÓNDE ESTÁ LO DUDOSO. Una clave dudosa (organizacion NULL) no se aparta sin
--    más: antes el barrido pregunta al almacén si su objeto está bajo la
--    organización de la fila o bajo alguno de los nombres que se fusionaron en ella
--    (drive_nombres_anteriores). Si está en uno solo, se borra ahí; si no está en
--    ninguno o está en más de uno, se aparta. Así las claves nativas de una
--    organización que absorbió otra —que la marca de abajo deja todas dudosas— se
--    siguen borrando como con la 0051.
--
-- 5. DE QUIÉN ERA UNA CLAVE QUE ALGUIEN VUELVE A USAR. Con la 0051, cuando una
--    clave salía de la cola porque alguien la usaba (o la olvidaba al subir los
--    mismos bytes), el barrido quitaba también de quién era. Si esa persona estaba
--    en retención y la clave se volvía a soltar después —sin personas, desde la
--    papelera—, el barrido la borraba sin preguntar por la retención. Ahora de quién
--    era una clave solo se quita cuando su objeto se borra (store.PurgarBlobsCandidatos):
--    mientras el objeto exista, la retención de quien lo soltó lo sigue frenando.

-- Esta migración lee filas de todas las organizaciones (la admisión, ficheros,
-- versiones, capturas y la cola): con la RLS forzada, solo en mantenimiento.
SELECT set_config('app.maintenance', 'on', true),
       set_config('app.scope_admission_internal', 'on', true);

CREATE TABLE blobs_prefijo_real (
    storage_key  text PRIMARY KEY
        CHECK (storage_key <> '' AND storage_key NOT LIKE 'shared/%' AND storage_key NOT LIKE 'ext/%'),
    -- No se llama `tenant` a propósito, como blobs_candidatos.organizacion: con ese
    -- nombre la fusión la reescribiría al destino, que es justo lo que no cambia.
    organizacion text CHECK (organizacion ~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$'),
    desde        timestamptz NOT NULL DEFAULT now()
);
-- La escribe el gancho de la fusión y la lee el barrido: nadie más.
ALTER TABLE blobs_prefijo_real ENABLE ROW LEVEL SECURITY;
ALTER TABLE blobs_prefijo_real FORCE ROW LEVEL SECURITY;
CREATE POLICY blobs_prefijo_real_merge ON blobs_prefijo_real
    USING (current_setting('app.merge', true) = 'on')
    WITH CHECK (current_setting('app.merge', true) = 'on');
CREATE POLICY blobs_prefijo_real_maintenance ON blobs_prefijo_real
    USING (current_setting('app.maintenance', true) = 'on')
    WITH CHECK (current_setting('app.maintenance', true) = 'on');

-- Lo ya fusionado sin anotar: dudoso. Una organización ha absorbido otra si la
-- admisión la tiene como destino de su última fusión o como el nombre al que pasó un
-- origen (una cadena A→B→C deja a B y a C). Se marcan las claves propias de sus
-- ficheros, versiones y capturas, y las que ya esperan en la cola con su nombre. Con
-- una fusión abortada también: pudo mover filas antes de pararse.
WITH absorbentes AS (
    SELECT scope_key AS nombre FROM private_scope_admission_control WHERE merge_role = 'target'
    UNION
    SELECT peer FROM private_scope_admission_control WHERE merge_role = 'source' AND peer IS NOT NULL
), claves AS (
    SELECT storage_key FROM files WHERE tenant IN (SELECT nombre FROM absorbentes)
    UNION SELECT storage_key FROM file_versions WHERE tenant IN (SELECT nombre FROM absorbentes)
    UNION SELECT storage_key FROM drive_private_storage_source_blobs WHERE tenant IN (SELECT nombre FROM absorbentes)
    UNION SELECT storage_key FROM blobs_candidatos WHERE organizacion IN (SELECT nombre FROM absorbentes)
)
INSERT INTO blobs_prefijo_real (storage_key, organizacion)
SELECT storage_key, NULL FROM claves
 WHERE storage_key <> '' AND storage_key NOT LIKE 'shared/%' AND storage_key NOT LIKE 'ext/%'
ON CONFLICT DO NOTHING;

-- 2. La cola, por clave y organización. sin_almacen: el barrido no sabe bajo qué
-- organización está el objeto (blobs_prefijo_real con organizacion NULL) y no lo
-- borra; se queda en la cola, fuera de las pasadas, hasta que alguien lo decida
-- (docs/operations.md).
ALTER TABLE blobs_candidatos DROP CONSTRAINT blobs_candidatos_pkey;
ALTER TABLE blobs_candidatos
    ADD CONSTRAINT blobs_candidatos_clave UNIQUE NULLS NOT DISTINCT (storage_key, organizacion),
    ADD COLUMN sin_almacen timestamptz,
    ADD CONSTRAINT blobs_candidatos_sin_almacen_propia CHECK (sin_almacen IS NULL OR organizacion IS NOT NULL);

-- 3. El cerrojo de la cola. Una sola definición para quien suelta claves (el
-- disparador de la baja, la papelera con store.AnotarBlobCandidato y la purga del
-- tenant) y para el barrido cuando saca una que ve en uso
-- (store.PurgarBlobsCandidatos): si cada uno derivara la suya, bastaría que una
-- cambiara para que dejaran de excluirse.
CREATE FUNCTION drive_blobs_candidatos_al_soltar() RETURNS void
LANGUAGE sql SET search_path = pg_catalog, public AS $$
    SELECT pg_advisory_xact_lock_shared(hashtextextended('drive-blobs-candidatos', 0));
$$;
CREATE FUNCTION drive_blobs_candidatos_al_sacar() RETURNS boolean
LANGUAGE sql SET search_path = pg_catalog, public AS $$
    SELECT pg_try_advisory_xact_lock(hashtextextended('drive-blobs-candidatos', 0));
$$;

-- Los nombres que se fusionaron en una organización, directa o indirectamente (una
-- cadena A→B→C da A y B para C): bajo cualquiera de ellos puede estar el objeto de
-- una clave propia de sus filas, porque la fusión mueve filas y no objetos. Lo lee
-- de la admisión de ámbito (0039), cuyos orígenes retirados no cambian nunca. Solo
-- en mantenimiento: es el barrido quien pregunta, y dice qué organizaciones se han
-- fusionado en cuál.
CREATE FUNCTION drive_nombres_anteriores(org text) RETURNS text[]
LANGUAGE plpgsql STABLE SET search_path = pg_catalog, public SET app.scope_admission_internal = 'on' AS $$
DECLARE nombres text[];
BEGIN
    IF current_setting('app.maintenance', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'drive_nombres_anteriores: solo en mantenimiento' USING ERRCODE = '42501';
    END IF;
    -- UNION y no UNION ALL: una vuelta en la cadena no la hace infinita.
    WITH RECURSIVE anteriores(nombre) AS (
        SELECT a.scope_key FROM public.private_scope_admission_control a
         WHERE a.merge_role = 'source' AND a.peer = org
        UNION
        SELECT a.scope_key FROM public.private_scope_admission_control a
          JOIN anteriores p ON a.peer = p.nombre
         WHERE a.merge_role = 'source'
    )
    SELECT coalesce(array_agg(nombre ORDER BY nombre), '{}') INTO nombres
      FROM anteriores WHERE nombre <> org;
    RETURN nombres;
END;
$$;

-- El disparador de la 0051 con el cerrojo, tomado antes de anotar nada: si el
-- barrido está pasando, la baja espera a que termine y anota después. Lo toma en
-- cada fila (el mismo cerrojo otra vez no ocupa más).
CREATE OR REPLACE FUNCTION drive_private_source_blob_purged() RETURNS trigger LANGUAGE plpgsql
 SET search_path=pg_catalog,public AS $$
DECLARE
 baja boolean:=OLD.storage_key NOT LIKE 'ext/%'
  AND coalesce(public.sytue_departed_purging('public.drive_private_storage_source_blobs'::regclass,
      OLD.tenant, OLD.owner_sub), '') IN ('account_deleted', 'account_purged', 'erasure');
BEGIN
 IF NOT baja AND OLD.storage_key NOT LIKE 'shared/%' THEN
  RETURN NULL;
 END IF;
 PERFORM public.drive_blobs_candidatos_al_soltar();
 -- De quién era, en la misma transacción que la clave: el barrido no ve la una sin
 -- la otra.
 IF baja THEN
  INSERT INTO public.blobs_candidatos_personas(storage_key, organizacion, persona)
   VALUES(OLD.storage_key, OLD.tenant, OLD.owner_sub) ON CONFLICT DO NOTHING;
 END IF;
 IF OLD.storage_key LIKE 'shared/%' THEN
  INSERT INTO public.blobs_candidatos(storage_key) VALUES(OLD.storage_key) ON CONFLICT DO NOTHING;
 ELSE
  INSERT INTO public.blobs_candidatos(storage_key, organizacion)
   VALUES(OLD.storage_key, OLD.tenant) ON CONFLICT DO NOTHING;
 END IF;
 RETURN NULL;
END;
$$;

-- El gancho de la purga del tenant de la 0045, igual salvo el ON CONFLICT (ya no hay
-- una restricción solo sobre storage_key que nombrar) y el cerrojo de la cola.
CREATE OR REPLACE FUNCTION platform_tenant_purge_prepare(t text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    candidatos integer := 0;
    almacen    record;
    frases     text[]  := '{}';
BEGIN
    -- Solo dentro de una purga (ver el gancho de la fusión de Mail, mig. 0013).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: solo puede ejecutarse dentro de una purga';
    END IF;
    IF t IS NULL OR t !~ '^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$' THEN
        RAISE EXCEPTION 'platform_tenant_purge_prepare: tenant no válido: %', t;
    END IF;

    -- Los ficheros deduplicados anteriores al 2026-10-16 (mig. 0043). Con el
    -- cerrojo de la cola, como la baja y la papelera: el barrido ve estas claves en
    -- uso por los ficheros que la purga aún no ha borrado, y sin él podría sacarlas
    -- de la cola mientras esta las anota.
    PERFORM drive_blobs_candidatos_al_soltar();
    INSERT INTO blobs_candidatos (storage_key)
        SELECT DISTINCT k.storage_key FROM (
            SELECT storage_key FROM files WHERE tenant = t
            UNION ALL
            SELECT storage_key FROM file_versions WHERE tenant = t
        ) k
        WHERE k.storage_key LIKE 'shared/drive/%'
          AND k.storage_key NOT LIKE 'shared/drive/' || t || '/%'
    ON CONFLICT DO NOTHING;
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

-- El gancho de la fusión de la 0048, con una cosa más al final: antes de que el
-- motor mueva las filas del origen al destino, anota bajo qué organización está el
-- objeto de cada clave propia que usan (ficheros, versiones y capturas). Una clave
-- que ya estaba anotada (llegó al origen por otra fusión) se queda como estaba: su
-- objeto sigue donde se subió. Una que también usa el destino es ambigua (NULL).
-- Repetirlo es inocuo: el motor lo vuelve a llamar cuando reintenta o cuando el
-- barrido de la fusión mueve lo que renació en el origen.
CREATE OR REPLACE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    cuotas integer;
    usos integer;
    raices integer := 0;
    claves integer := 0;
    dudosas integer := 0;
    r record;
    nombre text;
    n integer;
BEGIN
    -- SOLO dentro de una fusión: con su `app.tenant` una conexión normal ve sus
    -- propias filas, y sin esta guarda podría sumarse cuota ajena o descolgar
    -- raíces llamando a la función a mano (ver el gancho de Mail, 0013).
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

    -- Las claves propias del origen. La que también usa el destino es ambigua (dos
    -- objetos con el mismo nombre relativo, o uno que no se sabe de cuál es): NULL,
    -- aunque estuviera anotada. La que solo usa el origen está donde ya estuviera
    -- anotada o, si no, bajo el nombre del origen. Una ya anotada con el nombre del
    -- origen no se vuelve dudosa porque el destino la use: es la segunda pasada de
    -- esta misma fusión (lo que renació en el origen), y el destino la usa porque la
    -- primera le movió esas filas; si el destino hubiera tenido un objeto propio con
    -- esa clave, la primera pasada ya la habría dejado en NULL.
    WITH anotadas AS (
        INSERT INTO blobs_prefijo_real AS m (storage_key, organizacion)
        SELECT k.storage_key,
               CASE WHEN EXISTS (SELECT 1 FROM files f WHERE f.tenant = target AND f.storage_key = k.storage_key)
                      OR EXISTS (SELECT 1 FROM file_versions v WHERE v.tenant = target AND v.storage_key = k.storage_key)
                      OR EXISTS (SELECT 1 FROM drive_private_storage_source_blobs b WHERE b.tenant = target AND b.storage_key = k.storage_key)
                    THEN NULL ELSE source END
          FROM (SELECT storage_key FROM files WHERE tenant = source
                UNION SELECT storage_key FROM file_versions WHERE tenant = source
                UNION SELECT storage_key FROM drive_private_storage_source_blobs WHERE tenant = source) k
         WHERE k.storage_key <> '' AND k.storage_key NOT LIKE 'shared/%' AND k.storage_key NOT LIKE 'ext/%'
        ON CONFLICT (storage_key) DO UPDATE SET organizacion = NULL
         WHERE excluded.organizacion IS NULL AND m.organizacion IS NOT NULL AND m.organizacion <> source
        RETURNING m.organizacion
    )
    SELECT count(*) FILTER (WHERE organizacion IS NOT NULL), count(*) FILTER (WHERE organizacion IS NULL)
      INTO claves, dudosas FROM anotadas;

    -- Lo anotado no sale en el resumen: el motor de la fusión registra cualquier
    -- resumen como material descartado (platform.merge.discarded), y anotar dónde
    -- está un objeto no descarta nada. Sale en el registro del servidor.
    RAISE LOG 'drive: fusión % → %: % clave(s) propia(s) del origen anotadas con su prefijo y % dudosa(s)',
        source, target, claves, dudosas;
    IF cuotas + usos + raices = 0 THEN
        RETURN NULL;
    END IF;
    RETURN format('drive: cuota juntada en el destino (%s), uso de otras apps juntado con el mayor de los dos (%s), raíces personales colgadas de la del destino (%s)',
                  cuotas, usos, raices);
END;
$$;
