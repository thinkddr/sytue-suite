-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- UN CERTIFICADO S/MIME POR DIRECCIÓN, no por cuenta: la principal y cada alias
-- tienen el suyo. Con uno por cuenta, lo que salía de un alias iba sin firmar
-- —firmado con el de la principal, el cliente de quien lo recibe avisa de que no
-- coincide con el remitente— y meter todas las direcciones en un mismo
-- certificado se las enseñaría a cualquiera que reciba un correo firmado.
--
-- Las filas que hay ya son de una dirección cada una (la que dice `address`, que
-- es la del certificado), así que no hay nada que mover: solo cambia la clave.
--
-- Durante el despliegue, un pod de la versión anterior todavía busca por cuenta:
-- si la cuenta ya tiene más de un certificado puede leer el de otra de sus
-- direcciones, y al renovar no encuentra la restricción de su ON CONFLICT y ese
-- correo sale sin firmar (firmar nunca impide enviar). Dura lo que el rollout.
--
-- sytue:destructive-ok no cabe un expand: con la clave por cuenta no puede haber un segundo certificado, y lo que rompe a la versión anterior (arriba) dura lo que el rollout y no pierde datos.
ALTER TABLE smime_identities DROP CONSTRAINT smime_identities_pkey;
ALTER TABLE smime_identities ADD PRIMARY KEY (account_id, address);
