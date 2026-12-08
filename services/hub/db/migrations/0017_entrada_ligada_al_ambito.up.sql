-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- LAS CUATRO TABLAS DE ENTRADA DEL HUB, CON SU CONTRATO DE FUSIÓN (decisión D2 del
-- dueño, 2026-12-07).
--
-- La 0014 trajo la entrada privada de avisos con la DDL compartida de Mail y
-- Calendar. Las tablas que esa DDL registra por sí misma (bodies, scopes,
-- claim_history, handoffs y handoff_rejections) ya estaban ligadas al ámbito. Estas
-- cuatro solo tienen la política del dueño, y Mail (0024) y Calendar (0019) las
-- registran aparte; aquí no se hizo. El inventario de la fusión las daba por «sin
-- política» y TODA fusión o renombrado de organización fallaba en el preflight del
-- Hub, tuviera o no filas en ellas.
--
-- Registrarlas no las hace movibles: las declara ligadas al ámbito, porque lo que
-- guardan está cifrado o firmado con el tenant dentro y el servidor no puede
-- rehacerlo. Una organización con filas aquí no se puede fusionar ni renombrar, y
-- la consola lo dice antes de pedir la firma; una sin filas, sí.
SELECT sytue_scope_merge_register('private_ingress_key_plans'::regclass);
SELECT sytue_scope_merge_register('private_ingress_devices'::regclass);
SELECT sytue_scope_merge_register('private_ingress_tasks'::regclass);
SELECT sytue_scope_merge_register('private_ingress_actions'::regclass);

-- Y su admisión de ámbito, como el resto de las ligadas: mientras una fusión la
-- tiene cerrada, nada nuevo entra en el origen ni en el destino. Mismo bloque que la
-- 0014: registra solo las que todavía no llevan el disparador.
DO $$
DECLARE tab record;
BEGIN
 FOR tab IN SELECT * FROM sytue_scope_admission_tables() s
             WHERE NOT EXISTS (SELECT 1 FROM pg_trigger t WHERE t.tgrelid = s.scope_table
                                AND t.tgname = 'scope_bound_admission')
 LOOP
  PERFORM sytue_scope_admission_register(tab.scope_table::regclass, tab.state_only);
 END LOOP;
END $$;
