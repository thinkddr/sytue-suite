// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// La `base` de astro.config.mjs, que en el build pone Vite. Va en la precarga porque
// src/lib/rutas.ts la lee al importarse, y desde Bun 1.5 sin esto vale '/' en las pruebas.
import.meta.env.BASE_URL = '/bases';
