-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LO QUE ROOMS CREA SOLO TAMBIÉN SE JUNTA EN UNA FUSIÓN (decisión D2, segunda
-- revisión, 2026-12-13).
--
-- Rooms crea sin que nadie lo pida filas con una clave única por organización:
--
--   - el equipo «general» (`teams_unique_slug`, tenant y slug), en cuanto alguien
--     abre Rooms (EnsureDefaultTeamMembership);
--   - la suscripción de push del navegador (`push_subscriptions`, tenant y
--     endpoint), que el cliente vuelve a registrar al abrir;
--   - la tarjeta de un enlace (`link_unfurls`, tenant y hash de la URL), en cuanto
--     alguien publica uno;
--   - y las preferencias de aviso de cada persona (`user_notify_prefs`, tenant y
--     subject), al tocar sus palabras clave o pausar los avisos.
--
-- Chocaban con el UPDATE de `tenant` del motor de dos maneras. En una fusión entre
-- dos organizaciones que usan Rooms, siempre: las dos tienen «general», y el
-- informe la daba por no soportada. Y en un renombrado, con el destino vacío,
-- cuando alguien abre Rooms en el origen después de que Rooms se haya movido (el
-- origen sigue en uso hasta que se mueve la identidad): al volver a mover Rooms,
-- en el barrido o al reanudar, lo renacido chocaba con lo ya movido, la fusión se
-- paraba y el ensayo de la reanudación lo veía como choque, así que no se podía
-- reanudar nunca. Datos en el destino e identidad en el origen, sin salida.
--
-- Qué se hace con cada una:
--
--   - Un equipo del origen cuyo slug ya usa uno vivo del destino se renombra
--     añadiendo el origen («general-acme», con «-2», «-3»… si hace falta; el slug
--     original se recorta para no pasar de los 64 caracteres de ValidSlug, salvo
--     con un origen de más de 60, que no cabe ni solo) y su nombre lo dice entre
--     paréntesis. No se junta con el del destino ni se pierde nada: sus canales,
--     mensajes y miembros van con él. Como en Calendar (0030) y Contacts (0014).
--   - Una suscripción, una tarjeta o unas preferencias del origen que el destino
--     ya tiene se descartan y vale la del destino, como la política de contacto de
--     fuera de abajo. La suscripción es la del mismo navegador; la tarjeta es una
--     caché; y las preferencias de quien está en las dos son las que ya usaba en
--     el destino.
--
-- Lo demás es el gancho de la 0083, sin cambios.
--
-- El nombre con el origen y el «vale la del destino» son los mismos que los de
-- Calendar, Contacts, el Hub y Cloud, y viven una sola vez en la plataforma
-- (sytue_fusion_nombre_libre y sytue_fusion_descartar_repetidas,
-- platform/pkg/pg/fusion_ayudas_v1.sql).
--
-- Si una fila nace entre este gancho y el UPDATE, MoveService repite el servicio.

-- sytue:fusion-ayudas-v1

CREATE OR REPLACE FUNCTION platform_merge_prepare(source_tenant text,target_tenant text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE merged bigint; discarded bigint; politicas bigint;
    r record;
    equipos integer := 0; repetidas bigint;
    frases text[] := '{}';
BEGIN
    IF current_setting('app.merge',true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'Organization merge context required';
    END IF;
    IF source_tenant=target_tenant THEN RETURN NULL; END IF;
    IF EXISTS(SELECT 1 FROM matrix_tenant_access s JOIN matrix_tenant_access d USING(subject)
        WHERE s.tenant=source_tenant AND d.tenant=target_tenant AND s.version=d.version AND s.status<>d.status) THEN
        RAISE EXCEPTION 'Conflicting Matrix lifecycle commands share a version';
    END IF;
    UPDATE matrix_tenant_access d SET status=s.status,version=s.version,applied=s.applied
        FROM matrix_tenant_access s WHERE s.tenant=source_tenant AND d.tenant=target_tenant
        AND s.subject=d.subject AND s.version>d.version;
    DELETE FROM matrix_tenant_access s USING matrix_tenant_access d
        WHERE s.tenant=source_tenant AND d.tenant=target_tenant AND s.subject=d.subject;
    GET DIAGNOSTICS merged=ROW_COUNT;
    DELETE FROM matrix_native_consents WHERE tenant=source_tenant;
    GET DIAGNOSTICS discarded=ROW_COUNT;
    DELETE FROM politica_contacto_externo s
        WHERE s.tenant=source_tenant
          AND EXISTS (SELECT 1 FROM politica_contacto_externo d WHERE d.tenant=target_tenant);
    GET DIAGNOSTICS politicas=ROW_COUNT;
    UPDATE politica_contacto_externo p SET confianza = ARRAY(
            SELECT DISTINCT CASE WHEN o = source_tenant THEN target_tenant ELSE o END
            FROM unnest(p.confianza) AS o
            WHERE (CASE WHEN o = source_tenant THEN target_tenant ELSE o END)
                  <> (CASE WHEN p.tenant = source_tenant THEN target_tenant ELSE p.tenant END))
        WHERE source_tenant = ANY (p.confianza);
    IF merged>0 OR discarded>0 OR politicas>0 THEN
        frases := frases || 'Matrix lifecycle versions retained; expired tenant-bound native sign-ins discarded; encrypted draft rooms preserved; the target external contact policy prevails'::text;
    END IF;

    FOR r IN
        SELECT o.id, o.slug FROM teams o
         WHERE o.tenant = source_tenant AND o.deleted_at IS NULL
           AND EXISTS (SELECT 1 FROM teams d
                        WHERE d.tenant = target_tenant AND d.deleted_at IS NULL AND d.slug = o.slug)
         ORDER BY o.slug, o.id
    LOOP
        -- 64: el largo de ValidSlug.
        UPDATE teams SET slug = sytue_fusion_nombre_libre(r.slug, source_tenant, 64,
                   'SELECT EXISTS (SELECT 1 FROM teams t WHERE t.tenant = ANY ($2) AND t.deleted_at IS NULL AND t.slug = $1)',
                   ARRAY[source_tenant, target_tenant]),
               name = name || ' (' || source_tenant || ')', updated_at = now()
         WHERE id = r.id;
        equipos := equipos + 1;
    END LOOP;
    IF equipos > 0 THEN
        frases := frases || format('rooms: %s equipos del origen renombrados con el origen', equipos);
    END IF;

    repetidas := sytue_fusion_descartar_repetidas('push_subscriptions', ARRAY['endpoint'], source_tenant, target_tenant)
               + sytue_fusion_descartar_repetidas('link_unfurls', ARRAY['url_hash'], source_tenant, target_tenant)
               + sytue_fusion_descartar_repetidas('user_notify_prefs', ARRAY['subject'], source_tenant, target_tenant);
    IF repetidas > 0 THEN
        frases := frases || format('rooms: %s suscripciones de push, tarjetas de enlace y preferencias de aviso del origen descartadas porque el destino ya las tenía', repetidas);
    END IF;

    IF cardinality(frases) = 0 THEN RETURN NULL; END IF;
    RETURN array_to_string(frases, '; ');
END $$;
