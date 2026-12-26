-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos (thinkddr)

-- La factura de un mes se emite al empezar el siguiente, y se calculaba con el plan que la
-- cuenta tuviera ESE día: quien contrataba el 1 de diciembre pagaba también noviembre, y
-- quien lo dejaba el 1 no pagaba el mes que había usado. Desde cuándo rige el plan y cuál
-- regía al empezar ese mes bastan para saber cuál era el de un mes ya cerrado.
--
-- NULL = el plan de siempre: las cuentas que ya existen se siguen facturando igual.
ALTER TABLE billing_accounts
    ADD COLUMN plan_since  timestamptz,
    ADD COLUMN plan_before text;
