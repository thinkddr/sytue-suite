/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Graba lo que contesta este motor mientras corren sus pruebas, para que el de Go conteste
 * lo mismo (`apps/nucleo/formula/trazas_test.go` repite cada traza). Se vuelve a grabar cada
 * vez que cambia una respuesta o se añade una prueba:
 *
 *   cd apps/frontend/packages/formula && bun test --preload ./scripts/grabar-formulas.ts
 *
 * Una traza por `Engine`, con sus operaciones en orden, lo que contestó y cada vez que miró
 * el reloj, el azar o las tablas. No se graba lo que el lector no sabe repetir, ni lo de
 * APARTE: el corpus de LibreOffice y ETS tienen en Go su propio contraste, y cargar las
 * funciones a trozos es cosa de la web.
 */
import { afterAll } from 'bun:test';
import { Engine, type EngineOptions } from '../src/engine.js';
import { FormulaError } from '../src/values.js';

interface Traza {
  origen: string;
  hojas: string[];
  ops: unknown[][];
  relojes: number[];
  azares: number[];
  tablas: Record<string, unknown>;
}

const SALIDA = new URL('../../../../nucleo/formula/testdata/trazas.json', import.meta.url);
const APARTE = /^src\/(?:functions\/ets\.|perezosas\.)/;
const GRABADOS = [
  'setCell',
  'getValue',
  'getDisplay',
  'getRaw',
  'defineName',
  'deleteName',
  'definedNameList',
  'sheetNames',
  'recalc',
] as const;
/** Cambian lo que se contesta después y el lector no los repite: la traza no vale. */
const SIN_LECTOR = ['setHiddenRows', 'evaluate'] as const;

const trazas: Traza[] = [];
const deMotor = new WeakMap<object, Traza | null>();
let dentro = 0; // un método que llama a otro es UNA operación

function resultado(v: unknown): unknown {
  if (v instanceof FormulaError) return { e: v.code };
  if (typeof v === 'number') return { n: Object.is(v, -0) ? '-0' : String(v) };
  if (typeof v === 'string') return { s: v };
  if (typeof v === 'boolean') return { b: v };
  if (Array.isArray(v)) return { l: v };
  return { x: true };
}

/** «src/x.test.ts:12», de la pila de quien creó el motor; null si no es una prueba grabable. */
function origen(): string | null {
  const m = /\/(src\/[^\s:]*\.test\.ts):(\d+)/.exec(new Error('origen').stack ?? '');
  return m && !APARTE.test(m[1]!) ? `${m[1]}:${m[2]}` : null;
}

function trazaDe(motor: Engine): Traza | null {
  const ya = deMotor.get(motor);
  if (ya !== undefined) return ya;
  const de = origen();
  const t: Traza | null = de
    ? { origen: de, hojas: motor.sheetNames(), ops: [], relojes: [], azares: [], tablas: {} }
    : null;
  deMotor.set(motor, t);
  if (!t) return null;
  trazas.push(t);
  const m = motor as unknown as {
    clock: () => Date;
    rng: () => number;
    tableResolver: EngineOptions['resolveTable'];
  };
  const { clock, rng, tableResolver } = m;
  m.clock = () => {
    const d = clock();
    t.relojes.push(d.getTime());
    return d;
  };
  m.rng = () => {
    const r = rng();
    t.azares.push(r);
    return r;
  };
  if (tableResolver)
    m.tableResolver = (q, aqui) => {
      const r = tableResolver(q, aqui);
      const clave = JSON.stringify([
        {
          table: q.table,
          column: q.column ?? null,
          columnTo: q.columnTo,
          area: q.area,
          thisRow: q.thisRow,
        },
        aqui,
      ]);
      t.tablas[clave] = r instanceof FormulaError ? { e: r.code } : (r ?? null);
      return r;
    };
  return t;
}

type Metodo = (this: Engine, ...args: unknown[]) => unknown;
const proto = Engine.prototype as unknown as Record<string, Metodo>;
for (const nombre of [...GRABADOS, ...SIN_LECTOR]) {
  const suyo = proto[nombre]!;
  proto[nombre] = function (...args) {
    if (dentro > 0) return suyo.apply(this, args);
    dentro++;
    try {
      const t = trazaDe(this);
      const v = suyo.apply(this, args);
      const repetible =
        (GRABADOS as readonly string[]).includes(nombre) &&
        args.every((a) => a === undefined || typeof a === 'string');
      if (t && repetible)
        t.ops.push([nombre, ...args.filter((a) => a !== undefined), resultado(v)]);
      else if (t) t.origen = '';
      return v;
    } finally {
      dentro--;
    }
  };
}

afterAll(async () => {
  // En orden de fichero y de línea: así, al añadir una prueba, el resto no se mueve.
  const buenas = trazas
    .filter((t) => t.origen !== '' && t.ops.length > 0)
    .map((t) => ({ t, de: t.origen.split(':') }))
    .sort(
      (a, b) => (a.de[0]! < b.de[0]! ? -1 : a.de[0]! > b.de[0]! ? 1 : 0) || +a.de[1]! - +b.de[1]!,
    );
  await Bun.write(SALIDA, `[\n${buenas.map(({ t }) => JSON.stringify(t)).join(',\n')}\n]\n`);
});
