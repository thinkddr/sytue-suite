-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos
--
-- Estado del limitador token-bucket COMPARTIDO entre réplicas (pg.RateLimiter,
-- platform/pkg/pg). Copia literal de la migración de plataforma, como ya hacen Sytue
-- ID (0005), Notes (0007), ERP (0004) y Cast (0004): golang-migrate usa UNA tabla de
-- versiones por base de datos, así que el FS de plataforma no puede aplicarse en
-- paralelo. El DDL es IF NOT EXISTS e idempotente.
--
-- PARA QUÉ AQUÍ. «Llamar desde el documento» avisa a quien colabora y calla el
-- documento diez minutos. Esa ventana vivía en memoria, o sea POR RÉPLICA: con N
-- réplicas, una llamada que se cuelga y se vuelve a abrir en otra avisaba otra vez a
-- todos, hasta N veces por ventana.

CREATE TABLE IF NOT EXISTS platform_rate_limits (
    bucket_key text PRIMARY KEY,
    tokens     double precision NOT NULL,
    updated_at timestamptz      NOT NULL DEFAULT now()
);

-- Índice para la purga periódica de buckets ociosos.
CREATE INDEX IF NOT EXISTS platform_rate_limits_updated_at_idx
    ON platform_rate_limits (updated_at);
