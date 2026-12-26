// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Precarga de las pruebas (`[test] preload` en el bunfig.toml de cada app): fija la
// rama de SERVIDOR de los catálogos de i18n, que es la que lleva los 26 idiomas.
//
// Desde Bun 1.5, `bun test` da valor a `import.meta.env.SSR` como Vitest: `true` sin DOM
// y `false` en cuanto happy-dom registra `document`. Con `false`, `src/i18n/index.ts`
// toma la rama del navegador, que solo baja el idioma de `<html lang>`, y las pruebas que
// piden otro lo ven en inglés. En Bun 1.4 no existía y salía siempre la de servidor.
//
// En los builds no interviene: ahí la constante la sustituye Vite.
import.meta.env.SSR = true;
