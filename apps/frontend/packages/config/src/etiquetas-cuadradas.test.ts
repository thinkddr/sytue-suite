/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ETIQUETAS, FILTROS, BUSCADORES Y PESTAÑAS VAN CON ESQUINA, NO EN PÍLDORA.
 *
 * Los estilos modernized de Marco trajeron buscadores en píldora, pestañas y filtros
 * redondos (2026-12-20), y el mismo día se volvió a la esquina de control: en un móvil,
 * el filtro de Notepads era una píldora de 176 px con «Filtrar las nota» cortado, y las
 * píldoras de texto se leían blandas al lado del resto de controles. La regla es la de
 * docs/design.md §4.3: chips, insignias, etiquetas y filtros llevan la esquina de un
 * control (`rounded-control`, `rounded-md` o `rounded-sm`), y `pill` queda para lo que
 * es redondo por naturaleza —un contador, un avatar, un punto, un interruptor, el «+»
 * flotante— y para las barras que flotan sobre el contenido.
 *
 * Se mira cada literal de texto (y cada línea de CSS) que redondea del todo con
 * `marco:` o que lleva relleno de texto (`px-2` o más): un contador es `px-1` o
 * `px-1.5` con su ancho mínimo; con más relleno, lo de dentro es una palabra. Lo que se
 * queda redondo a propósito está abajo con su motivo, y si deja de existir, el test
 * cae: una excepción que ya no se encuentra es una excepción que sobra.
 * VISTO EN ROJO (2026-12-20) con las 22 píldoras de antes del arreglo.
 */
import { expect, test } from 'bun:test';
import { leerFuentes } from './guardianes.js';

const RAIZ = new URL('../../../', import.meta.url);
const RECORRIDOS = [
  { glob: 'apps/*/src/**/*.{tsx,astro,css}', minimo: 650 },
  { glob: 'packages/*/src/**/*.{tsx,astro,css}', minimo: 180 },
];

const LITERAL = /'[^'\n]*'|"[^"\n]*"|`[^`]*`/g;
/** `rounded-full` o `rounded-pill` del propio elemento: `before:`/`after:` son otra caja. */
const PILDORA = /(?<![\w:-])(?!(?:before|after):)(?:[\w-]+:)*rounded-(?:full|pill)(?![\w-])/g;
/** Relleno lateral de texto: `px-2` en adelante, con o sin variante. */
const RELLENO_DE_TEXTO = /(?<![\w-])(?:[\w-]+:)*px-(?:[2-9]|1\d)(?:\.5)?(?![\w-])/;

/** Lo redondo a propósito: [fichero, trozo que lo identifica, por qué]. */
const REDONDOS: [fichero: string, trozo: string, motivo: string][] = [
  [
    'packages/ui/src/components/BulkActionBar.tsx',
    'marco:max-md:rounded-full marco:max-md:py-1.5',
    'la barra de lote flota sobre la lista en el teléfono',
  ],
  ['packages/ui/src/components/BulkActionBar.tsx', 'marco:min-w-7', 'el contador del teléfono'],
  [
    'packages/ui/src/components/BulkActionBar.tsx',
    'marco:rounded-full max-md:shrink-0',
    'la ✕ de la barra flotante, un botón de solo icono',
  ],
  [
    'packages/ui/src/components/Toast.tsx',
    'marco:rounded-full mt-1',
    'la ✕ del aviso, de solo icono',
  ],
  [
    'packages/ui/src/components/Sidebar.tsx',
    'marco:max-md:rounded-full',
    'el ítem del cajón de navegación del teléfono: navegación, no un filtro',
  ],
  [
    'apps/rooms/src/components/AccionesDeMensaje.tsx',
    'marco:rounded-full marco:px-1',
    'la barra de acciones que flota sobre el mensaje',
  ],
  [
    'apps/mail/src/components/MessageList.tsx',
    'marco:rounded-full marco:px-1 pointer-events-none',
    'la barra de acciones que flota sobre la fila',
  ],
  [
    'apps/mail/src/components/BarraFlotanteMovil.tsx',
    'min-w-[2.25rem]',
    'el contador de la barra flotante del teléfono',
  ],
];

/** Las píldoras de texto de un fichero, sin las de `REDONDOS`. */
export function pildorasDeTexto(rel: string, texto: string): string[] {
  const trozos = rel.endsWith('.css') ? texto.split('\n') : (texto.match(LITERAL) ?? []);
  return trozos.filter((t) => {
    const pildoras = t.match(PILDORA) ?? [];
    if (pildoras.length === 0) return false;
    const conMarco = pildoras.some((p) => p.startsWith('marco:'));
    if (!conMarco && !RELLENO_DE_TEXTO.test(t)) return false;
    return !REDONDOS.some(([f, trozo]) => f === rel && t.includes(trozo));
  });
}

test('la regla ve el filtro en píldora y deja pasar el contador y el punto', () => {
  const css = 'packages/x/src/a.css';
  const tsx = 'packages/x/src/a.tsx';
  expect(pildorasDeTexto(css, '@apply marco:rounded-full inline-flex px-2 text-sm;')).toHaveLength(
    1,
  );
  expect(pildorasDeTexto(tsx, `'inline-flex h-9 rounded-full border px-3.5 text-sm'`)).toHaveLength(
    1,
  );
  expect(pildorasDeTexto(tsx, `'marco:rounded-full marco:bg-surface-raised'`)).toHaveLength(1);
  // Un contador (px-1.5 y su mínimo), un punto, un avatar: redondos por naturaleza.
  expect(pildorasDeTexto(tsx, `'h-[18px] min-w-[18px] rounded-full px-1.5 text-xs'`)).toEqual([]);
  expect(pildorasDeTexto(tsx, `"h-2 w-2 shrink-0 rounded-full"`)).toEqual([]);
  // La barra de «estás aquí» de un ítem es su `before:`, no el ítem.
  expect(pildorasDeTexto(tsx, `'rounded-nav px-3 before:rounded-full'`)).toEqual([]);
});

test('ninguna etiqueta, filtro, buscador ni pestaña de la suite va en píldora', async () => {
  const hallazgos: string[] = [];
  const vistos = new Set<number>();
  let leidos = 0;
  for (const { glob, minimo } of RECORRIDOS) {
    for (const [rel, texto] of await leerFuentes({
      glob,
      cwd: RAIZ,
      minimo,
      filtro: (r) => !r.includes('node_modules') && !/\.test\.tsx?$/.test(r),
    })) {
      leidos++;
      REDONDOS.forEach(([f, trozo], i) => {
        if (f === rel && texto.includes(trozo)) vistos.add(i);
      });
      for (const t of pildorasDeTexto(rel, texto))
        hallazgos.push(`${rel}: ${t.trim().slice(0, 110)}`);
    }
  }
  expect(leidos).toBeGreaterThan(830);
  expect(hallazgos).toEqual([]);
  // Cada excepción sigue existiendo: si no, sobra.
  expect(REDONDOS.filter((_, i) => !vistos.has(i)).map(([f, t]) => `${f}: ${t}`)).toEqual([]);
});
