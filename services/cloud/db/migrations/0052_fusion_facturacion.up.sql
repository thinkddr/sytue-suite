-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- QUÉ HACE CLOUD CON LO SUYO DE CADA ORGANIZACIÓN CUANDO DOS SE FUSIONAN
-- (decisión D2, segunda y tercera revisión, 2026-12-07 y 2026-12-13).
--
-- Cloud crea solo dos filas con una clave única por organización, en cuanto alguien
-- lo abre:
--
--   - `organizations` (tenant UNIQUE), la ficha de la organización en Cloud: la
--     crea EnsureOrg al cargar cualquier página de cloud-dashboard;
--   - `billing_accounts` (PRIMARY KEY tenant): la crea GetOrCreateBillingAccount
--     en cuanto alguien mira la facturación.
--
-- Si las dos organizaciones las tenían, el UPDATE de `tenant` chocaba y la fusión
-- salía «no soportada» sin nada que hacer. Y en un renombrado, o en una fusión con
-- el origen todavía en uso, alguien que abre Cloud en el origen después de que Cloud
-- se haya movido las vuelve a crear allí: al volver a mover Cloud (barrido o
-- reanudación) chocaban con las ya movidas, la fusión se paraba y la reanudación
-- volvía a chocar cada vez. Datos de ocho servicios en el destino e identidad en el
-- origen, sin salida.
--
-- La organización que sigue es el destino, y lo suyo es lo que vale. Del origen:
--
--   - La ficha se descarta si no dice nada que no diga ya la del destino: un plan
--     igual o menor que el del destino (free < pro < team, el orden de las cuotas
--     de domain.QuotasFor), y sin URL de aviso de despliegues o la misma. Lo que
--     renace en el origen es siempre así (plan gratuito, sin URL). El nombre
--     visible no cuenta: es el de una organización que desaparece.
--   - La cuenta de facturación se descarta si es la de por defecto (plan gratuito,
--     sin tope de gasto y sin cliente de pago).
--   - Las marcas de «ya se avisó de este umbral de gasto este mes»
--     (`billing_spend_alerts`) que el destino también tiene se descartan: el aviso
--     ya se dio en el destino.
--
-- Y se niega, con un motivo que dice qué hacer (el informe lo enseña como
-- «rechazo», antes de pedir la firma de nadie), cuando descartar perdería algo:
--
--   - una ficha con un plan mejor que el del destino o con su propia URL de aviso;
--   - una facturación propia (plan, tope o cliente de pago);
--   - facturas de los dos del mismo periodo (`invoices`, UNIQUE tenant y periodo,
--     que el emisor mensual crea a toda organización con plan de pago o con uso):
--     una factura emitida no se junta ni se borra, y esta versión no sabe llevar dos
--     al mismo periodo.
--
-- Los motivos se juntan y se dicen todos a la vez: el operador tiene que ver el
-- problema entero, no ir descubriéndolo uno detrás de otro.
--
-- Los descartes «vale la del destino» son los mismos que los del Hub y Rooms, y
-- viven una sola vez en la plataforma (sytue_fusion_descartar_repetidas,
-- platform/pkg/pg/fusion_ayudas_v1.sql).

-- sytue:fusion-ayudas-v1

CREATE FUNCTION platform_merge_prepare(source text, target text) RETURNS text
LANGUAGE plpgsql
AS $$
DECLARE
    cuenta billing_accounts%ROWTYPE;
    ficha_origen organizations%ROWTYPE;
    ficha_destino organizations%ROWTYPE;
    periodos text;
    avisos bigint;
    motivos text[] := '{}';
    frases text[] := '{}';
BEGIN
    -- SOLO dentro de una fusión (ver el gancho de Mail, 0013 de mail).
    IF current_setting('app.merge', true) IS DISTINCT FROM 'on' THEN
        RAISE EXCEPTION 'platform_merge_prepare: solo puede ejecutarse dentro de una transacción de fusión';
    END IF;
    IF source IS NULL OR target IS NULL OR source = target THEN
        RAISE EXCEPTION 'platform_merge_prepare: origen y destino deben ser distintos (% → %)', source, target;
    END IF;

    SELECT * INTO ficha_destino FROM organizations WHERE tenant = target;
    IF FOUND THEN
        SELECT * INTO ficha_origen FROM organizations WHERE tenant = source;
        IF FOUND THEN
            -- Solo un plan MEJOR en el origen se perdería: con el mismo o uno
            -- menor, el del destino ya da a los proyectos del origen al menos su
            -- cuota. Comparar «distinto de free y del destino» negaba también
            -- un origen pro con un destino team, y su motivo pedía al destino un
            -- plan que ya tenía.
            IF array_position(ARRAY['free', 'pro', 'team'], ficha_origen.plan)
               > array_position(ARRAY['free', 'pro', 'team'], ficha_destino.plan) THEN
                motivos := motivos || format('en Cloud el origen tiene el plan %s y el destino el %s, que es menor: hay que dar al destino un plan igual o mejor antes de fusionar, o los proyectos del origen se quedarían con menos cuota',
                                             ficha_origen.plan, ficha_destino.plan);
            END IF;
            IF ficha_origen.notify_webhook_url NOT IN ('', ficha_destino.notify_webhook_url) THEN
                motivos := motivos || 'en Cloud el origen avisa de sus despliegues a una URL propia y el destino no a la misma: hay que quitarla del origen o poner la misma en el destino antes de fusionar'::text;
            END IF;
            IF cardinality(motivos) = 0 THEN
                DELETE FROM organizations WHERE tenant = source;
                frases := frases || 'la ficha de la organización de origen se descarta; sigue la del destino'::text;
            END IF;
        END IF;
    END IF;

    IF EXISTS (SELECT 1 FROM billing_accounts WHERE tenant = target) THEN
        SELECT * INTO cuenta FROM billing_accounts WHERE tenant = source;
        IF FOUND THEN
            IF cuenta.plan = 'free' AND cuenta.spend_limit_eur IS NULL AND cuenta.stripe_customer_id IS NULL THEN
                DELETE FROM billing_accounts WHERE tenant = source;
                frases := frases || 'la cuenta de facturación por defecto del origen se descarta; sigue la del destino'::text;
            ELSE
                motivos := motivos || format('la organización de origen tiene facturación propia (plan %s, tope %s, cliente de pago %s) y esta versión no junta dos facturaciones: hay que pasarla al plan gratuito, sin tope y sin cliente de pago, antes de fusionar',
                                             cuenta.plan, coalesce(cuenta.spend_limit_eur::text, 'ninguno'),
                                             CASE WHEN cuenta.stripe_customer_id IS NULL THEN 'no' ELSE 'sí' END);
            END IF;
        END IF;
    END IF;

    SELECT string_agg(to_char(o.period_from AT TIME ZONE 'UTC', 'YYYY-MM-DD') || ' a ' ||
                      to_char(o.period_to AT TIME ZONE 'UTC', 'YYYY-MM-DD'), ', ' ORDER BY o.period_from)
      INTO periodos
      FROM invoices o
      JOIN invoices d ON d.tenant = target AND d.period_from = o.period_from AND d.period_to = o.period_to
     WHERE o.tenant = source;
    IF periodos IS NOT NULL THEN
        motivos := motivos || format('las dos organizaciones tienen factura de Cloud del mismo periodo (%s): una factura emitida no se junta ni se borra, y esta versión no sabe llevar dos al mismo periodo',
                                     periodos);
    END IF;

    IF cardinality(motivos) > 0 THEN
        RAISE EXCEPTION '%', array_to_string(motivos, '; ');
    END IF;

    avisos := sytue_fusion_descartar_repetidas('billing_spend_alerts', ARRAY['period_start', 'threshold_pct'], source, target);
    IF avisos > 0 THEN
        frases := frases || format('%s avisos de gasto del origen se descartan: el destino ya había avisado de esos umbrales ese mes', avisos);
    END IF;

    IF cardinality(frases) = 0 THEN
        RETURN NULL;
    END IF;
    RETURN 'cloud: ' || array_to_string(frases, '; ');
END;
$$;
