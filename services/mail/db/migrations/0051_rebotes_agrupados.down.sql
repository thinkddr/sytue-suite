-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Deshace 0051. Se niega si hay alguna fila con el aviso de su rebote pendiente
-- (bounce_pending) que aún no se ha cerrado: sin la columna, el worker anterior la
-- tomaría por un aplazamiento cualquiera y volvería a entregar un mensaje que el
-- destino ya rechazó o cuyo plazo ya venció, y el aviso que esperaba —por qué no se
-- entregó— no saldría nunca. Basta esperar a que el worker de esta versión las
-- cierre: lo normal es un minuto o dos, pero una fila espera mientras una hermana del
-- mismo mensaje siga en marcha, y si la réplica que la entregaba murió, hasta que el
-- barrido la recoge (30 min). Si la bajada se niega otra vez, no es que algo vaya
-- mal: es que aún queda alguna.
--
-- La cola se mira en mantenimiento: con la RLS forzada, sin una política que la deje
-- ver, la comprobación no vería nada y la bajada seguiría.
DO $$
DECLARE pendientes bigint;
BEGIN
 PERFORM set_config('app.maintenance','on',true);
 SELECT count(*) INTO pendientes FROM outbound
  WHERE bounce_pending <> '' AND state IN ('queued','deferred','sending');
 PERFORM set_config('app.maintenance','',true);
 IF pendientes>0 THEN
  RAISE EXCEPTION 'outbound tiene % fila(s) rebotada(s) con el aviso pendiente: deshacer la 0051 las volvería a entregar y su aviso no saldría', pendientes
   USING ERRCODE='55000',
         HINT='Deja que el worker de Mail de esta versión las cierre (lo normal es un minuto o dos; como mucho, 30 min si una entrega se quedó colgada) y vuelve a bajarla.';
 END IF;
END $$;

ALTER TABLE outbound
    DROP COLUMN IF EXISTS bounce_pending;
