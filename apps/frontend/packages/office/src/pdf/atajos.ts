/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los atajos de teclado del visor de PDF, en UNA tabla: de ella salen lo que hace
 * cada tecla (el `alPulsar` de PdfApp) y la hoja de «?» (`ShortcutsModal`). El visor
 * tenía diez atajos de escritorio y ninguna pantalla que los enseñara; con la tabla
 * la hoja no puede prometer una tecla que no hace nada, ni quedarse una sin explicar.
 * Fyne monta la misma hoja en `atajos.go` (`gruposDeAtajos`).
 */
import { atajoDelSistema, esMac, type GrupoDeAtajos } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';

/** Lo que hace el visor con una tecla. */
export type AccionVisor =
  | 'imprimir'
  | 'guardar'
  | 'buscar'
  | 'acercar'
  | 'alejar'
  | 'ancho'
  | 'soltar'
  | 'siguiente'
  | 'anterior'
  | 'primera'
  | 'ultima'
  | 'irA'
  | 'atras'
  | 'adelante'
  | 'hallazgoSiguiente'
  | 'hallazgoAnterior'
  | 'buscarEnVarios'
  | 'deshacer'
  | 'funciones'
  | 'soloLaHoja'
  | 'ayuda';

/** Una pulsación: `KeyboardEvent.key`, con Ctrl (⌘ en el Mac), Alt o Mayúsculas, o sin ellas. */
export interface Combinacion {
  key: string;
  ctrl?: boolean;
  alt?: boolean;
  /** Si importa: `+` y «?» la llevan o no según el teclado. */
  shift?: boolean;
}

export interface AtajoVisor {
  /** Las teclas como se dibujan; las de nombre largo («AvPág») van por el catálogo. */
  teclas: (t: DocsT) => string[];
  descripcion: DocsKey;
  /**
   * Lo que engancha el visor: cada pulsación y su acción. Vacío cuando lo hace el
   * navegador (las flechas y Espacio desplazan el `overflow-auto`, Ctrl+C copia la
   * capa de texto), que también es un atajo activo y se enseña igual.
   */
  combinaciones: { combinacion: Combinacion; accion: AccionVisor }[];
}

const ctrl = (key: string): Combinacion => ({ key, ctrl: true });
const tecla = (key: string): Combinacion => ({ key });
const conCtrl = (letra: string) => (): string[] => [atajoDelSistema(`Ctrl+${letra}`)];

export const GRUPOS_VISOR: { titulo: DocsKey; atajos: AtajoVisor[] }[] = [
  {
    titulo: 'pdf.shortcuts.group.move',
    atajos: [
      {
        teclas: (t) => [t('slides.present.key.pageDown')],
        descripcion: 'pdf.shortcuts.nextPage',
        combinaciones: [{ combinacion: tecla('PageDown'), accion: 'siguiente' }],
      },
      {
        teclas: (t) => [t('slides.present.key.pageUp')],
        descripcion: 'pdf.shortcuts.prevPage',
        combinaciones: [{ combinacion: tecla('PageUp'), accion: 'anterior' }],
      },
      {
        teclas: (t) => [t('slides.present.key.home'), t('slides.present.key.end')],
        descripcion: 'pdf.shortcuts.ends',
        // Con Ctrl también, que es lo que hace cualquier visor de escritorio: sin él,
        // Ctrl+Inicio no hacía nada y había que soltar la tecla para volver al principio.
        combinaciones: [
          { combinacion: tecla('Home'), accion: 'primera' },
          { combinacion: tecla('End'), accion: 'ultima' },
          { combinacion: ctrl('Home'), accion: 'primera' },
          { combinacion: ctrl('End'), accion: 'ultima' },
        ],
      },
      {
        teclas: conCtrl('G'),
        descripcion: 'pdf.shortcuts.goTo',
        combinaciones: [{ combinacion: ctrl('g'), accion: 'irA' }],
      },
      {
        teclas: () => [atajoDelSistema('Alt+←')],
        descripcion: 'pdf.page.back',
        combinaciones: [{ combinacion: { key: 'ArrowLeft', alt: true }, accion: 'atras' }],
      },
      {
        teclas: () => [atajoDelSistema('Alt+→')],
        descripcion: 'pdf.page.forward',
        combinaciones: [{ combinacion: { key: 'ArrowRight', alt: true }, accion: 'adelante' }],
      },
      {
        teclas: () => ['↑', '↓', '←', '→'],
        descripcion: 'pdf.shortcuts.scroll',
        combinaciones: [],
      },
      {
        teclas: (t) => [t('slides.present.key.space')],
        descripcion: 'pdf.shortcuts.screen',
        combinaciones: [],
      },
    ],
  },
  {
    titulo: 'pdf.shortcuts.group.view',
    atajos: [
      {
        teclas: conCtrl('F'),
        descripcion: 'pdf.shortcuts.search',
        combinaciones: [{ combinacion: { ...ctrl('f'), shift: false }, accion: 'buscar' }],
      },
      {
        teclas: (t) => [atajoDelSistema('Ctrl+Mayús+F').replace('Mayús', t('shortcut.shift'))],
        descripcion: 'pdf.many.title',
        combinaciones: [{ combinacion: { ...ctrl('f'), shift: true }, accion: 'buscarEnVarios' }],
      },
      {
        teclas: () => ['F3'],
        descripcion: 'find.next',
        combinaciones: [{ combinacion: { key: 'F3', shift: false }, accion: 'hallazgoSiguiente' }],
      },
      {
        teclas: (t) => [atajoDelSistema('Mayús+F3').replace('Mayús', t('shortcut.shift'))],
        descripcion: 'find.previous',
        combinaciones: [{ combinacion: { key: 'F3', shift: true }, accion: 'hallazgoAnterior' }],
      },
      {
        teclas: conCtrl('+'),
        descripcion: 'pdf.zoom.in',
        // `=` es el `+` sin Mayúsculas del teclado estadounidense.
        combinaciones: [
          { combinacion: ctrl('+'), accion: 'acercar' },
          { combinacion: ctrl('='), accion: 'acercar' },
        ],
      },
      {
        teclas: conCtrl('−'),
        descripcion: 'pdf.zoom.out',
        combinaciones: [{ combinacion: ctrl('-'), accion: 'alejar' }],
      },
      {
        teclas: conCtrl('0'),
        descripcion: 'pdf.zoom.width',
        combinaciones: [{ combinacion: ctrl('0'), accion: 'ancho' }],
      },
    ],
  },
  {
    titulo: 'pdf.shortcuts.group.actions',
    atajos: [
      { teclas: conCtrl('C'), descripcion: 'pdf.shortcuts.copy', combinaciones: [] },
      {
        teclas: conCtrl('S'),
        descripcion: 'pdf.shortcuts.save',
        combinaciones: [{ combinacion: ctrl('s'), accion: 'guardar' }],
      },
      {
        teclas: conCtrl('Z'),
        descripcion: 'pdf.shortcuts.undo',
        combinaciones: [
          { combinacion: { key: 'z', ctrl: true, shift: false }, accion: 'deshacer' },
        ],
      },
      {
        teclas: conCtrl('P'),
        descripcion: 'pdf.menu.print',
        combinaciones: [{ combinacion: ctrl('p'), accion: 'imprimir' }],
      },
      {
        // Ctrl+K lo abre la suite. Alt+Q es el de Foxit; en el Mac esas teclas escriben «œ».
        teclas: () => [atajoDelSistema('Ctrl+K'), ...(esMac() ? [] : ['Alt+Q'])],
        descripcion: 'pdf.functions.search',
        combinaciones: [{ combinacion: { key: 'q', alt: true }, accion: 'funciones' }],
      },
      // En el Mac, ⌘H esconde la aplicación y no llega aquí.
      ...(esMac()
        ? []
        : [
            {
              teclas: conCtrl('H'),
              descripcion: 'pdf.view.read' as const,
              combinaciones: [{ combinacion: ctrl('h'), accion: 'soloLaHoja' as const }],
            },
          ]),
      {
        teclas: (t) => [t('slides.present.key.esc')],
        descripcion: 'pdf.shortcuts.escape',
        combinaciones: [{ combinacion: tecla('Escape'), accion: 'soltar' }],
      },
      {
        teclas: () => ['?'],
        descripcion: 'pdf.shortcuts.help',
        combinaciones: [{ combinacion: tecla('?'), accion: 'ayuda' }],
      },
    ],
  },
];

/** Lo que importa de un `keydown` (así se prueba sin DOM). */
export interface Pulsacion {
  key: string;
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
  shiftKey: boolean;
}

const DE_LO_ESCRITO: readonly AccionVisor[] = ['deshacer', 'primera', 'ultima'];

/**
 * La acción de una pulsación, o null si no es un atajo del visor. Las de Ctrl van
 * aunque el foco esté en un campo (Ctrl+F desde el propio buscador sigue buscando
 * en el documento), menos las que allí son de lo escrito: Ctrl+Z lo deshace, y Ctrl+Inicio
 * y Ctrl+Fin van a su principio y a su final. Las sueltas no, que
 * Inicio en un campo va al principio de la línea, y F3 sí, que no escribe nada. Ctrl y Alt
 * juntos no son atajo: AltGr es eso en Windows y escribe caracteres.
 */
export function accionDeTecla(e: Pulsacion, enCampo: boolean): AccionVisor | null {
  const conCtrl = e.ctrlKey || e.metaKey;
  if (e.altKey && conCtrl) return null;
  if (enCampo && !conCtrl && e.key !== 'F3') return null;
  const key = e.key.length === 1 ? e.key.toLowerCase() : e.key;
  for (const g of GRUPOS_VISOR)
    for (const a of g.atajos)
      for (const { combinacion, accion } of a.combinaciones)
        if (
          combinacion.key === key &&
          Boolean(combinacion.ctrl) === conCtrl &&
          Boolean(combinacion.alt) === e.altKey &&
          (combinacion.shift ?? e.shiftKey) === e.shiftKey
        )
          return enCampo && DE_LO_ESCRITO.includes(accion) ? null : accion;
  return null;
}

/** Los grupos de la hoja de «?», en el idioma de `t`. */
export function gruposDeAtajos(t: DocsT): GrupoDeAtajos[] {
  return GRUPOS_VISOR.map((g) => ({
    titulo: t(g.titulo),
    atajos: g.atajos.map((a) => ({ teclas: a.teclas(t), descripcion: t(a.descripcion) })),
  }));
}
