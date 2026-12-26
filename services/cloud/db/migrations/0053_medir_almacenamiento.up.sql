-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- MEDIR EL ALMACENAMIENTO UNA SOLA VEZ (dueño, 2026-12-22).
--
-- storage_gb se anotaba al LISTAR el bucket desde el panel: cada visita sumaba en la
-- factura el tamaño entero, en GB sueltos y cobrados a precio de GB·mes, y lo que había
-- dentro de las carpetas no contaba. Ahora lo mide el controlador
-- (controller/metering_storage.go) y metered_at es hasta cuándo está cobrado cada bucket:
-- avanza en la misma transacción que escribe el consumo (store.RecordStorageUsage).
--
-- El DEFAULT hace las dos cosas que hacen falta: lo que ya existe empieza a contar en el
-- momento de migrar, sin cobrar nada hacia atrás, y lo nuevo desde que se crea.
ALTER TABLE managed_services ADD COLUMN metered_at timestamptz NOT NULL DEFAULT now();

-- Los buckets por medir, los más atrasados primero (store.ListBucketsToMeter).
CREATE INDEX managed_services_storage_meter_idx ON managed_services (metered_at)
    WHERE kind = 'storage' AND status = 'ready' AND deleted_at IS NULL;
