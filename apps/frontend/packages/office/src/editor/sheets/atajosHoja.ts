/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los atajos de la rejilla de Calcus que no son de un comando de la cinta —rellenar
 * hacia abajo y a la derecha, la fecha de hoy, la fila o la columna entera— y la hoja
 * de atajos (`ShortcutsModal`) que los enseña junto a los de siempre. Quien viene de
 * Excel o de Sheets los busca con los dedos antes que con el ratón, y una tecla que
 * nadie enseña no la usa nadie.
 *
 * Aquí vive lo que no es pantalla: qué rango se copia sobre cuál, qué número es «hoy»
 * y la lista de la hoja. La app nativa tiene lo mismo en `apps/fyne/calcus/atajos.go`.
 */
import { esMac, type GrupoDeAtajos } from '@sytue/ui';
import type { DocsKey, DocsT } from '../../i18n';
import { ATAJOS_DEL_MARCO, atajosDelRegistro, textoAtajo } from '../atajosAyuda';
import { parseEsDate } from './format';
import type { ZonaMenu } from './menuContextual';

export interface RectHoja {
  c1: number;
  c2: number;
  r1: number;
  r2: number;
}

/**
 * Ctrl+D (abajo) y Ctrl+R (derecha), con el criterio de Excel: con un rango, la primera
 * fila (o columna) se copia sobre el resto; con una sola fila (o columna) seleccionada,
 * se copia la de encima (o la de la izquierda). Null si no hay de dónde copiar: la fila 1
 * con Ctrl+D o la columna A con Ctrl+R.
 */
export function rellenoDeAtajo(
  rc: RectHoja,
  sentido: 'abajo' | 'derecha',
): { origen: RectHoja; destino: RectHoja } | null {
  if (sentido === 'abajo') {
    if (rc.r1 === rc.r2) {
      if (rc.r1 === 0) return null;
      return { origen: { ...rc, r1: rc.r1 - 1, r2: rc.r1 - 1 }, destino: rc };
    }
    return { origen: { ...rc, r2: rc.r1 }, destino: { ...rc, r1: rc.r1 + 1 } };
  }
  if (rc.c1 === rc.c2) {
    if (rc.c1 === 0) return null;
    return { origen: { ...rc, c1: rc.c1 - 1, c2: rc.c1 - 1 }, destino: rc };
  }
  return { origen: { ...rc, c2: rc.c1 }, destino: { ...rc, c1: rc.c1 + 1 } };
}

/**
 * Ctrl+; escribe la fecha de HOY como valor (no `=HOY()`, que cambia cada día): el número
 * de serie del día del calendario de quien teclea, el mismo que da teclear la fecha.
 */
export function serialDeHoy(ahora: Date): number {
  const iso = `${ahora.getFullYear()}-${ahora.getMonth() + 1}-${ahora.getDate()}`;
  return parseEsDate(iso) ?? 0;
}

/** Mayús+Espacio (filas enteras) y Ctrl+Espacio (columnas enteras) del rango, como el
 *  clic en las cabeceras: el ancla va a la columna A o a la fila 1. */
export function seleccionEntera(
  rc: RectHoja,
  eje: 'fila' | 'columna',
  nCols: number,
  nRows: number,
): { sel: { c: number; r: number }; ext: { c: number; r: number } } {
  return eje === 'fila'
    ? { sel: { c: 0, r: rc.r1 }, ext: { c: nCols - 1, r: rc.r2 } }
    : { sel: { c: rc.c1, r: 0 }, ext: { c: rc.c2, r: nRows - 1 } };
}

/** Lo que hace la rejilla con una pulsación que no es de la cinta. */
export type AtajoHoja =
  | 'rellenarAbajo'
  | 'rellenarDerecha'
  | 'rellenoRapido'
  | 'analisisRapido'
  | 'hoy'
  | 'fila'
  | 'columna'
  | 'ayuda'
  | 'irA'
  | 'autosuma'
  | 'hojaSiguiente'
  | 'hojaAnterior'
  | 'insertar'
  | 'eliminar'
  | FormatoDeAtajo;

/**
 * Los formatos de número con teclado, por la TECLA y no por el carácter (Control+Mayús+1,
 * 3, 4 y 5, los de Sheets): «!», «#», «$» y «%» no caen en el mismo sitio en un teclado
 * español que en uno inglés, y lo que se recuerda es la cifra. Con Control también en el
 * Mac, como Excel: ⌘⇧3, ⌘⇧4 y ⌘⇧5 son las capturas de pantalla del sistema.
 */
export const FORMATOS_DE_ATAJO = {
  Digit1: 'thousands',
  Digit3: 'date',
  Digit4: 'currency',
  Digit5: 'percent',
} as const;
export type FormatoDeAtajo =
  `formato:${(typeof FORMATOS_DE_ATAJO)[keyof typeof FORMATOS_DE_ATAJO]}`;

/** La hoja de al lado (`dir` 1, la siguiente), sin dar la vuelta y saltándose las ocultas:
 *  como Excel, en la última Ctrl+AvPág no hace nada. */
export function hojaVecina(
  activa: number,
  total: number,
  dir: 1 | -1,
  oculta: (i: number) => boolean = () => false,
): number {
  let i = activa + dir;
  while (i >= 0 && i < total && oculta(i)) i += dir;
  return i >= 0 && i < total ? i : activa;
}

/**
 * Siguiente celda dentro de una selección de varias celdas al pulsar Intro / Mayús+Intro
 * (`vertical`: baja por columnas y envuelve a la siguiente) o Tab / Mayús+Tab (`horizontal`:
 * avanza por filas y envuelve a la siguiente), criterio Excel. `salta` omite filas/columnas
 * ocultas, celdas cubiertas de una combinada o no seleccionables. Devuelve null si el rango
 * es una sola celda o no hay otra seleccionable.
 */
export function pasoEnSeleccion(
  r: RectHoja,
  actual: { c: number; r: number },
  eje: 'vertical' | 'horizontal',
  dir: 1 | -1,
  salta?: (c: number, r: number) => boolean,
): { c: number; r: number } | null {
  const cols = r.c2 - r.c1 + 1;
  const rows = r.r2 - r.r1 + 1;
  const total = cols * rows;
  if (total <= 1) return null;
  const c0 = Math.min(Math.max(actual.c, r.c1), r.c2);
  const r0 = Math.min(Math.max(actual.r, r.r1), r.r2);
  const idx =
    eje === 'vertical' ? (c0 - r.c1) * rows + (r0 - r.r1) : (r0 - r.r1) * cols + (c0 - r.c1);
  const limite = Math.min(total, 10_000);
  for (let paso = 1; paso <= limite; paso++) {
    const sig = (((idx + dir * paso) % total) + total) % total;
    const c = eje === 'vertical' ? r.c1 + Math.floor(sig / rows) : r.c1 + (sig % cols);
    const f = eje === 'vertical' ? r.r1 + (sig % rows) : r.r1 + Math.floor(sig / cols);
    if (!salta?.(c, f)) return { c, r: f };
  }
  return null;
}

/** Lo que importa de un `keydown` (así se prueba sin DOM). */
export interface PulsacionHoja {
  key: string;
  /** La tecla física (`KeyboardEvent.code`): para los atajos que van por la tecla. */
  code?: string;
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
}

/**
 * El atajo de una pulsación con la rejilla enfocada, o null. Ctrl+; y Ctrl+/ se leen por
 * el CARÁCTER y no por la tecla: en un teclado español «;» y «/» van con Mayúsculas, y lo
 * que la persona busca es el signo. Con Alt no hay atajo: AltGr es Ctrl+Alt en Windows y
 * escribe caracteres. Ctrl+G y F5 son «Ir a» de Excel: llevan al cuadro de nombres (y
 * quien los atiende les quita lo que hace el navegador, buscar y recargar). Ctrl++ y Ctrl+-
 * insertan y eliminan filas o columnas enteras (`zona`), como en Excel; con otra cosa
 * elegida son el zoom del editor.
 */
export function atajoDeHoja(e: PulsacionHoja, zona: ZonaMenu = 'celdas'): AtajoHoja | null {
  const ctrl = e.ctrlKey || e.metaKey;
  // Alt+= es la Σ de Excel. Por el carácter («=» va con Mayúsculas en un teclado
  // español: Alt+Mayús+0) o por la tecla, que en el Mac con Opción escribe «≠».
  if (e.altKey && !ctrl && (e.key === '=' || (e.code === 'Equal' && !e.shiftKey))) {
    return 'autosuma';
  }
  if (e.altKey) return null;
  // Ctrl+AvPág y Ctrl+RePág cambian de hoja; con Mayúsculas también, que es el de Sheets
  // (el navegador se queda el de sin Mayúsculas para sus pestañas).
  if (ctrl && (e.key === 'PageDown' || e.key === 'PageUp')) {
    return e.key === 'PageDown' ? 'hojaSiguiente' : 'hojaAnterior';
  }
  if (e.ctrlKey && !e.metaKey && e.shiftKey && e.code && e.code in FORMATOS_DE_ATAJO) {
    return `formato:${FORMATOS_DE_ATAJO[e.code as keyof typeof FORMATOS_DE_ATAJO]}`;
  }
  if (e.key === 'F5') return ctrl || e.shiftKey ? null : 'irA';
  if (e.key === ' ') {
    if (ctrl && !e.shiftKey) return 'columna';
    if (e.shiftKey && !ctrl) return 'fila';
    return null;
  }
  // Con Control también en el Mac: ⌘Q cierra el programa.
  if (e.ctrlKey && !e.metaKey && !e.shiftKey && e.key.toLowerCase() === 'q') {
    return 'analisisRapido';
  }
  if (!ctrl) return null;
  if (zona !== 'celdas' && e.key === '+') return 'insertar';
  if (zona !== 'celdas' && e.key === '-') return 'eliminar';
  if (e.key === ';') return 'hoy';
  if (e.key === '/') return 'ayuda';
  if (e.shiftKey) return null;
  const k = e.key.toLowerCase();
  if (k === 'd') return 'rellenarAbajo';
  if (k === 'r') return 'rellenarDerecha';
  if (k === 'e') return 'rellenoRapido';
  if (k === 'g') return 'irA';
  return null;
}

/** Una fila de la hoja: las combinaciones en notación de la cinta («Ctrl+Shift+V») y la
 *  clave de lo que hacen. `{x}` es el nombre de una tecla que va por el catálogo. */
interface FilaAtajo {
  teclas: string[];
  descripcion: DocsKey;
}

/** Las teclas con nombre, por el catálogo («Intro», «AvPág»). */
const NOMBRES: Record<string, DocsKey> = {
  '{space}': 'slides.present.key.space',
  '{enter}': 'slides.present.key.enter',
  '{pageDown}': 'slides.present.key.pageDown',
  '{pageUp}': 'slides.present.key.pageUp',
  '{home}': 'slides.present.key.home',
  '{end}': 'slides.present.key.end',
  '{esc}': 'slides.present.key.esc',
  '{tab}': 'sheet.shortcuts.key.tab',
  '{delete}': 'sheet.shortcuts.key.delete',
};

/**
 * La hoja, en el orden de lo que más se usa. Cada tecla que sale aquí la atiende la
 * rejilla de las dos apps; la nativa monta la misma lista en `GruposDeAtajosHoja`.
 */
export const GRUPOS_HOJA: { titulo: DocsKey; filas: FilaAtajo[] }[] = [
  {
    titulo: 'sheet.shortcuts.group.move',
    filas: [
      { teclas: ['←', '↑', '→', '↓'], descripcion: 'sheet.shortcuts.move' },
      { teclas: ['Ctrl+→'], descripcion: 'sheet.shortcuts.jump' },
      { teclas: ['{home}', 'Ctrl+{home}'], descripcion: 'sheet.shortcuts.home' },
      { teclas: ['{end}', 'Ctrl+{end}'], descripcion: 'sheet.shortcuts.end' },
      { teclas: ['{pageDown}', '{pageUp}'], descripcion: 'sheet.shortcuts.page' },
      { teclas: ['{tab}', 'Shift+{tab}'], descripcion: 'sheet.shortcuts.tab' },
      { teclas: ['{esc}'], descripcion: 'sheet.shortcuts.escape' },
      { teclas: ['Ctrl+G', 'F5'], descripcion: 'sheet.shortcuts.goTo' },
      { teclas: ['Ctrl+{pageDown}', 'Ctrl+{pageUp}'], descripcion: 'sheet.shortcuts.sheets' },
      { teclas: ['F6', 'Shift+F6'], descripcion: 'shortcut.nextPane' },
    ],
  },
  {
    titulo: 'sheet.shortcuts.group.select',
    filas: [
      { teclas: ['Shift+→'], descripcion: 'sheet.shortcuts.extend' },
      { teclas: ['Shift+{space}'], descripcion: 'sheet.shortcuts.row' },
      { teclas: ['Control+{space}'], descripcion: 'sheet.shortcuts.column' },
      { teclas: ['Ctrl+A'], descripcion: 'sheet.shortcuts.all' },
    ],
  },
  {
    titulo: 'sheet.shortcuts.group.edit',
    filas: [
      { teclas: ['{enter}', 'F2'], descripcion: 'sheet.shortcuts.edit' },
      { teclas: ['{delete}'], descripcion: 'sheet.ctx.clear' },
      { teclas: ['Ctrl++', 'Ctrl+-'], descripcion: 'sheet.shortcuts.insertDelete' },
      { teclas: ['Ctrl+D'], descripcion: 'sheet.shortcuts.fillDown' },
      { teclas: ['Ctrl+R'], descripcion: 'sheet.shortcuts.fillRight' },
      { teclas: ['Ctrl+E'], descripcion: 'sheet.flashFill' },
      { teclas: ['Control+Q'], descripcion: 'sheet.quick' },
      { teclas: ['Ctrl+;'], descripcion: 'sheet.shortcuts.today' },
      { teclas: ['Alt+='], descripcion: 'sheet.autosum' },
      {
        teclas: ['Control+Shift+1', 'Control+Shift+3', 'Control+Shift+4', 'Control+Shift+5'],
        descripcion: 'sheet.shortcuts.numberFormats',
      },
      { teclas: ['Ctrl+C'], descripcion: 'cmd.copy' },
      { teclas: ['Ctrl+X'], descripcion: 'cmd.cut' },
      { teclas: ['Ctrl+V'], descripcion: 'cmd.paste' },
      { teclas: ['Ctrl+Shift+V'], descripcion: 'cmd.pasteValues' },
      { teclas: ['Ctrl+Z'], descripcion: 'action.undo' },
      { teclas: ['Ctrl+Y'], descripcion: 'action.redo' },
      { teclas: ['Ctrl+B'], descripcion: 'format.bold' },
      { teclas: ['Ctrl+I'], descripcion: 'format.italic' },
      { teclas: ['Alt+{enter}'], descripcion: 'sheet.shortcuts.link' },
      // El menú de la selección (menuContextual.ts), el del clic derecho, para quien no usa
      // el ratón: en la rejilla y en la pestaña activa.
      { teclas: ['Shift+F10'], descripcion: 'sheet.shortcuts.contextMenu' },
      { teclas: ['Ctrl+/'], descripcion: 'sheet.shortcuts.help' },
    ],
  },
];

/** Una combinación como se dibuja: modificadores del sistema (⌘ en el Mac) y las teclas
 *  con nombre en el idioma de quien lee. «Control+» es la tecla Control también en el
 *  Mac (⌃): ⌘+Espacio es de Spotlight, y Excel para Mac marca la columna con ⌃Espacio. */
export function teclaDeHoja(combinacion: string, t: DocsT, mac: boolean = esMac()): string {
  const conNombres = combinacion.replace(/\{[a-zA-Z]+\}/g, (m) => {
    const clave = NOMBRES[m];
    return clave ? t(clave) : m;
  });
  return textoAtajo(conNombres, t, mac);
}

/** Los grupos de la hoja de atajos de Calcus, en el idioma de `t`. */
export function gruposDeAtajosHoja(
  t: DocsT,
  mac: boolean = esMac(),
  omitir: ReadonlySet<string> = new Set(),
): GrupoDeAtajos[] {
  return GRUPOS_HOJA.map((g) => ({
    titulo: t(g.titulo),
    atajos: g.filas
      .filter((f) => !f.teclas.every((k) => omitir.has(k)))
      .map((f) => ({
        teclas: f.teclas.map((k) => teclaDeHoja(k, t, mac)),
        descripcion: t(f.descripcion),
      })),
  })).filter((g) => g.atajos.length > 0);
}

/**
 * Lo que la hoja de atajos del editor (`atajosAyuda.ts`, Ctrl+/ y Vista) añade en Calcus:
 * los de la rejilla, sin repetir los que ya salen del marco o del registro (copiar, pegar,
 * deshacer, negrita, la propia Ctrl+/). Una sola hoja para todo el editor: la rejilla y la
 * cinta abren la misma.
 */
export function atajosPropiosDeHoja(t: DocsT, mac: boolean = esMac()): GrupoDeAtajos[] {
  const yaEstan = new Set<string>(ATAJOS_DEL_MARCO.map((f) => f.keys));
  for (const g of atajosDelRegistro('spreadsheet')) for (const f of g.filas) yaEstan.add(f.keys);
  return gruposDeAtajosHoja(t, mac, yaEstan);
}
