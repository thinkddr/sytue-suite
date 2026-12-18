-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelve al gancho de la 0083: los equipos, las suscripciones de push, las tarjetas
-- de enlace y las preferencias de aviso del origen vuelven a chocar con las del
-- destino.
CREATE OR REPLACE FUNCTION platform_merge_prepare(source_tenant text,target_tenant text) RETURNS text
LANGUAGE plpgsql AS $$
DECLARE merged bigint; discarded bigint; politicas bigint;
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
        RETURN 'Matrix lifecycle versions retained; expired tenant-bound native sign-ins discarded; encrypted draft rooms preserved; the target external contact policy prevails';
    END IF;
    RETURN NULL;
END $$;
-- sytue:fusion-ayudas-down-v1
