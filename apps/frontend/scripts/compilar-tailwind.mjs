#!/usr/bin/env bun
// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//
// Compila una hoja CSS de Tailwind v4 directamente con `@tailwindcss/node` +
// `@tailwindcss/oxide` (ya instalados por `@tailwindcss/vite`), sin depender
// del paquete extra `@tailwindcss/cli`.
//
// Uso:
//   bun scripts/compilar-tailwind.mjs <entrada.css> <salida.css> [--minify]
//   bun scripts/compilar-tailwind.mjs -i <entrada.css> -o <salida.css> [--minify]

import { createRequire } from 'node:module';
import { dirname, resolve } from 'node:path';

const argv = process.argv.slice(2);
let inputArg = '';
let outputArg = '';
let minify = false;
const positional = [];

for (let i = 0; i < argv.length; i++) {
  const arg = argv[i];
  if (arg === '-i' || arg === '--input') {
    inputArg = argv[++i] || '';
  } else if (arg === '-o' || arg === '--output') {
    outputArg = argv[++i] || '';
  } else if (arg === '-m' || arg === '--minify') {
    minify = true;
  } else {
    positional.push(arg);
  }
}

inputArg ||= positional[0] || '';
outputArg ||= positional[1] || '';

if (!inputArg || !outputArg) {
  console.error('Uso: bun compilar-tailwind.mjs <entrada.css> <salida.css> [--minify]');
  process.exit(2);
}

const frontendRoot = resolve(import.meta.dir, '..');
function resolverDesdeVite() {
  for (const base of [
    resolve(frontendRoot, 'package.json'),
    resolve(frontendRoot, 'apps/portal/package.json'),
  ]) {
    try {
      const req = createRequire(base);
      return createRequire(req.resolve('@tailwindcss/vite'));
    } catch {
      // Con el linker aislado de Bun, @tailwindcss/vite vive en las apps y no en la raíz.
    }
  }
  throw new Error('No se encontró @tailwindcss/vite en el workspace frontend');
}
const fromVite = resolverDesdeVite();
const { compile, optimize } = await import(fromVite.resolve('@tailwindcss/node'));
const { Scanner } = await import(fromVite.resolve('@tailwindcss/oxide'));

const inputPath = resolve(inputArg);
const css = await Bun.file(inputPath).text();
const compiler = await compile(css, {
  from: inputPath,
  base: dirname(inputPath),
  onDependency() {},
});

const sources = (
  compiler.root === 'none'
    ? []
    : compiler.root === null
      ? [{ base: process.cwd(), pattern: '**/*', negated: false }]
      : [{ ...compiler.root, negated: false }]
).concat(compiler.sources);
sources.push({ base: dirname(inputPath), pattern: inputPath.split('/').at(-1), negated: false });

const scanner = new Scanner({ sources });
const candidates = scanner.scan();
let output = compiler.build(candidates);
if (minify && typeof optimize === 'function') {
  output = optimize(output, { file: inputPath, minify: true }).code;
}
await Bun.write(resolve(outputArg), output);
