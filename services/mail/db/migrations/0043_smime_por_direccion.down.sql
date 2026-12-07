-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Vuelta a un certificado por cuenta: se queda el de la principal y, si la
-- principal no tiene, el más reciente. Los de los alias se pierden: el correo
-- que salga de ellos vuelve a ir sin firmar.
--
-- Ningún código baja migraciones: esto lo ejecuta a mano el rol dueño de la base,
-- un superusuario, que no pasa por la RLS de la tabla.
DELETE FROM smime_identities v
USING (
    SELECT i.account_id, i.address,
           row_number() OVER (
               PARTITION BY i.account_id
               ORDER BY (i.address = lower(a.address)) DESC, i.updated_at DESC
           ) AS orden
    FROM smime_identities i
    JOIN accounts a ON a.id = i.account_id
) r
WHERE r.account_id = v.account_id AND r.address = v.address AND r.orden > 1;
ALTER TABLE smime_identities DROP CONSTRAINT smime_identities_pkey;
ALTER TABLE smime_identities ADD PRIMARY KEY (account_id);
