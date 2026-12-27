/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BarraDeBloque — la barra flotante del bloque donde está el cursor, como en Confluence:
 * debajo de la tabla, del código, del panel, del estado o de la fecha (encima si abajo
 * no cabe), con lo que se hace con ESE bloque. Sale sola al entrar y se va al salir.
 *
 * Se pinta en un portal con posición fija, así que no empuja el texto ni cambia la altura
 * de la nota: tapa, como mucho, la línea de debajo del bloque mientras se trabaja en él.
 * Es una `Toolbar` (una sola parada de tabulación, flechas dentro) y cada botón lleva su
 * ayuda. Apoyar en un botón no saca el cursor del texto (`preventDefault` al apoyar).
 *
 * Lo que cambia aquí es el DOM del bloque (un atributo, una celda): no entra en la pila de
 * deshacer del navegador, como no entraban las acciones de tabla de siempre.
 */
import { createPortal, type ComponentChildren, type JSX } from 'preact';
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import {
  BOTON_DE_BARRA,
  Dropdown,
  Icon,
  MenuItem,
  MenuSeparator,
  Popover,
  SEPARADOR_DE_BARRA,
  Toolbar,
  Tooltip,
  cx,
} from '@sytue/ui';
import type { NotesMessageKey, T } from '../i18n/index.js';
import {
  COLORES_DE_BLOQUE,
  LENGUAJES,
  TIPOS_DE_PANEL,
  type ColorDeBloque,
  type Contexto,
  type TipoDePanel,
} from './bloques.js';
import { documentLocale } from '@sytue/i18n';
import { decimalDe, type OperacionDeTabla } from '../client/tabla-datos.js';
import {
  alineacionDe,
  esCombinada,
  tieneCombinadas,
  tieneNumeros,
  tieneCabeceraDeColumna,
  tieneCabeceraDeFila,
  vecinaAbajo,
  vecinaDerecha,
} from './tabla-notas.js';
import { Glyph, type GlyphName } from './glyphs.js';

/** El nombre de cada color de bloque (los de la paleta de tokens). */
export const NOMBRE_DE_COLOR: Record<ColorDeBloque, NotesMessageKey> = {
  gris: 'editor.statusGray',
  azul: 'editor.statusBlue',
  verde: 'editor.statusGreen',
  amarillo: 'editor.statusYellow',
  rojo: 'editor.statusRed',
  morado: 'editor.statusPurple',
};

const NOMBRE_DE_PANEL: Record<TipoDePanel, NotesMessageKey> = {
  info: 'editor.panelInfo',
  nota: 'editor.panelNote',
  exito: 'editor.panelSuccess',
  aviso: 'editor.panelWarning',
  error: 'editor.panelError',
};

/** Los lenguajes con su nombre propio (no se traducen); «texto» sí. */
const NOMBRE_DE_LENGUAJE: Record<string, string> = {
  bash: 'Bash',
  c: 'C',
  cpp: 'C++',
  csharp: 'C#',
  css: 'CSS',
  go: 'Go',
  html: 'HTML',
  java: 'Java',
  javascript: 'JavaScript',
  json: 'JSON',
  kotlin: 'Kotlin',
  markdown: 'Markdown',
  php: 'PHP',
  python: 'Python',
  ruby: 'Ruby',
  rust: 'Rust',
  sql: 'SQL',
  swift: 'Swift',
  typescript: 'TypeScript',
  xml: 'XML',
  yaml: 'YAML',
};

/** Lo que la barra pide a quien edita: cada acción ya sabe sobre qué bloque actúa. */
export interface AccionesDeBloque {
  tabla: {
    fila: (lado: 'antes' | 'despues') => void;
    columna: (lado: 'antes' | 'despues') => void;
    quitarFila: () => void;
    quitarColumna: () => void;
    quitarTabla: () => void;
    cabeceraFila: () => void;
    cabeceraColumna: () => void;
    numerada: () => void;
    combinarDerecha: () => void;
    combinarAbajo: () => void;
    separar: () => void;
    fondo: (c: ColorDeBloque | null) => void;
    alinear: (lado: 'left' | 'center' | 'right') => void;
    ordenar: (desc: boolean) => void;
    totales: (op: OperacionDeTabla) => void;
    copiarCsv: () => void;
  };
  codigo: {
    lenguaje: (l: string) => void;
    lineas: () => void;
    ajuste: () => void;
    quitar: () => void;
  };
  panel: { tipo: (t: TipoDePanel) => void; quitar: () => void };
  estado: { color: (c: ColorDeBloque) => void; quitar: () => void };
  fecha: { dia: (iso: string) => void; quitar: () => void };
  expandir: { quitar: () => void };
  /** `ancho` en píxeles; `null`, el de la propia imagen. */
  imagen: {
    ancho: (px: number | null) => void;
    pie: string;
    ponerPie: (v: string) => void;
    quitar: () => void;
  };
}

/** Los tamaños de una imagen del texto: su ancho en píxeles (`width`), o el suyo. */
export const TAMANOS_DE_IMAGEN: readonly (readonly [NotesMessageKey, number | null])[] = [
  ['editor.imageSmall', 240],
  ['editor.imageMedium', 480],
  ['editor.imageLarge', 720],
  ['editor.imageOriginal', null],
];

/** Hasta dónde admite el saneador el texto alternativo (`MaxAltImagen` en html.go). */
const MAX_ALT = 300;

/** Un botón de la barra del bloque, con su ayuda. */
function Boton({
  rotulo,
  dibujo,
  pulsado,
  desactivado,
  onPulsar,
}: {
  rotulo: string;
  dibujo: JSX.Element;
  pulsado?: boolean;
  /** No vale aquí (combinar en la última celda): se ve apagado y no hace nada. */
  desactivado?: boolean;
  onPulsar: () => void;
}): JSX.Element {
  return (
    <Tooltip label={rotulo}>
      <button
        type="button"
        class={BOTON_DE_BARRA}
        aria-label={rotulo}
        disabled={desactivado}
        {...(pulsado === undefined ? {} : { 'aria-pressed': pulsado })}
        onMouseDown={(e) => e.preventDefault()}
        onClick={onPulsar}
      >
        {dibujo}
      </button>
    </Tooltip>
  );
}

const g = (name: GlyphName) => <Glyph name={name} size={16} />;
const Sep = () => <span class={SEPARADOR_DE_BARRA} aria-hidden="true" />;

/** La muestra de un color de bloque: el fondo del token, como lo pinta la nota. */
export function Muestra({ color }: { color: ColorDeBloque | null }): JSX.Element {
  return (
    <span
      class={cx(
        'border-border inline-block h-4 w-4 shrink-0 rounded-sm border',
        color && `notes-fondo-${color}`,
      )}
      aria-hidden="true"
    />
  );
}

/**
 * Ordenar, totales y copiar: las mismas opciones en la barra de la tabla y en el menú de la
 * celda. Con celdas combinadas no hay columnas que ordenar ni sumar, y se dice.
 */
export function OpcionesDeDatos({
  t,
  tabla,
  acciones: a,
  alElegir,
}: {
  t: T;
  tabla: HTMLTableElement;
  acciones: AccionesDeBloque['tabla'];
  alElegir?: () => void;
}): JSX.Element {
  const combinada = tieneCombinadas(tabla);
  const sinNumeros = !tieneNumeros(tabla, decimalDe(documentLocale()));
  const opcion = (clave: NotesMessageKey, hacer: () => void, apagada = false) => (
    <MenuItem
      size="sm"
      disabled={apagada}
      onMouseDown={(e: MouseEvent) => e.preventDefault()}
      onClick={() => {
        alElegir?.();
        hacer();
      }}
    >
      {t(clave)}
    </MenuItem>
  );
  return (
    <>
      {opcion('editor.sortAsc', () => a.ordenar(false), combinada)}
      {opcion('editor.sortDesc', () => a.ordenar(true), combinada)}
      <MenuSeparator />
      {opcion('editor.totalSum', () => a.totales('suma'), sinNumeros)}
      {opcion('editor.totalAverage', () => a.totales('media'), sinNumeros)}
      {opcion('editor.totalCount', () => a.totales('recuento'), combinada)}
      {combinada ? (
        <p class="text-text-muted max-w-56 px-2.5 py-1 text-xs">{t('editor.tableMerged')}</p>
      ) : null}
      <MenuSeparator />
      {opcion('editor.copyCsv', a.copiarCsv)}
    </>
  );
}

export function BarraDeBloque({
  t,
  contexto,
  acciones,
}: {
  t: T;
  contexto: Contexto;
  acciones: AccionesDeBloque;
}): JSX.Element | null {
  const caja = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState<{ top: number; left: number } | null>(null);
  const el = contexto.el;

  // Debajo del bloque, o encima si abajo no cabe; dentro de la ventana siempre. Se
  // recoloca al desplazar (en captura: la nota se desplaza dentro de su panel) y al
  // cambiar de tamaño.
  useLayoutEffect(() => {
    const colocar = () => {
      const r = el.getBoundingClientRect();
      const b = caja.current?.getBoundingClientRect();
      const alto = b?.height ?? 36;
      const ancho = b?.width ?? 240;
      const debajo = r.bottom + 6 + alto <= window.innerHeight - 8;
      setPos({
        top: debajo ? r.bottom + 6 : Math.max(8, r.top - 6 - alto),
        left: Math.max(8, Math.min(r.left, window.innerWidth - ancho - 8)),
      });
    };
    colocar();
    window.addEventListener('scroll', colocar, true);
    window.addEventListener('resize', colocar);
    return () => {
      window.removeEventListener('scroll', colocar, true);
      window.removeEventListener('resize', colocar);
    };
  }, [el, contexto.tipo]);

  let contenido: ComponentChildren = null;
  let rotulo = t('editor.blockTools');
  switch (contexto.tipo) {
    case 'tabla': {
      const a = acciones.tabla;
      const tabla = contexto.el;
      const alineada = alineacionDe(contexto.celda);
      const fondo = (contexto.celda.getAttribute('data-fondo') ?? null) as ColorDeBloque | null;
      rotulo = t('editor.tableTools');
      contenido = (
        <>
          <Boton
            rotulo={t('editor.headerRow')}
            dibujo={g('cabeceraFila')}
            pulsado={tieneCabeceraDeFila(tabla)}
            onPulsar={a.cabeceraFila}
          />
          <Boton
            rotulo={t('editor.headerColumn')}
            dibujo={g('cabeceraColumna')}
            pulsado={tieneCabeceraDeColumna(tabla)}
            onPulsar={a.cabeceraColumna}
          />
          <Boton
            rotulo={t('editor.numberedRows')}
            dibujo={g('numberedList')}
            pulsado={tabla.hasAttribute('data-numerada')}
            onPulsar={a.numerada}
          />
          <Sep />
          <Popover
            label={t('editor.cellBackground')}
            trigger={(props) => (
              <Tooltip label={t('editor.cellBackground')}>
                <button
                  {...props}
                  type="button"
                  class={cx(BOTON_DE_BARRA, 'aria-expanded:bg-bg-subtle')}
                  aria-label={t('editor.cellBackground')}
                  onMouseDown={(e) => e.preventDefault()}
                >
                  <Muestra color={fondo} />
                </button>
              </Tooltip>
            )}
          >
            {(cerrar) => (
              <div
                class="grid grid-cols-4 gap-1.5"
                role="group"
                aria-label={t('editor.cellBackground')}
              >
                {[null, ...COLORES_DE_BLOQUE].map((c) => (
                  <button
                    key={c ?? 'ninguno'}
                    type="button"
                    aria-label={c ? t(NOMBRE_DE_COLOR[c]) : t('editor.noBackground')}
                    title={c ? t(NOMBRE_DE_COLOR[c]) : t('editor.noBackground')}
                    aria-pressed={fondo === c}
                    class="sytue-focus-ring hover:bg-bg-subtle aria-pressed:bg-selected grid h-8 w-8 place-items-center rounded-md pointer-coarse:size-11"
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => {
                      a.fondo(c);
                      cerrar();
                    }}
                  >
                    <Muestra color={c} />
                  </button>
                ))}
              </div>
            )}
          </Popover>
          <Dropdown
            cierraAlElegir
            label={t('editor.align')}
            trigger={(props) => (
              <Tooltip label={t('editor.align')}>
                <button
                  {...props}
                  type="button"
                  class={cx(BOTON_DE_BARRA, 'aria-expanded:bg-bg-subtle')}
                  aria-label={t('editor.align')}
                  onMouseDown={(e) => e.preventDefault()}
                >
                  {g(
                    alineada === 'center'
                      ? 'alignCenter'
                      : alineada === 'right'
                        ? 'alignRight'
                        : 'alignLeft',
                  )}
                </button>
              </Tooltip>
            )}
          >
            {(['left', 'center', 'right'] as const).map((lado) => (
              <MenuItem
                key={lado}
                size="sm"
                role="menuitemradio"
                aria-checked={alineada === lado}
                icon={g(
                  lado === 'left' ? 'alignLeft' : lado === 'center' ? 'alignCenter' : 'alignRight',
                )}
                onMouseDown={(e: MouseEvent) => e.preventDefault()}
                onClick={() => a.alinear(lado)}
              >
                {t(
                  lado === 'left'
                    ? 'editor.alignLeft'
                    : lado === 'center'
                      ? 'editor.alignCenter'
                      : 'editor.alignRight',
                )}
              </MenuItem>
            ))}
          </Dropdown>
          {/* Combinar y separar celdas (tabla-notas.ts), apagados donde no valen. */}
          <Boton
            rotulo={t('editor.mergeRight')}
            dibujo={g('combinar')}
            desactivado={!vecinaDerecha(contexto.celda)}
            onPulsar={a.combinarDerecha}
          />
          <Boton
            rotulo={t('editor.mergeDown')}
            dibujo={g('combinarAbajo')}
            desactivado={!vecinaAbajo(contexto.celda)}
            onPulsar={a.combinarAbajo}
          />
          <Boton
            rotulo={t('editor.splitCell')}
            dibujo={g('separar')}
            desactivado={!esCombinada(contexto.celda)}
            onPulsar={a.separar}
          />
          <Sep />
          <Boton
            rotulo={t('editor.rowAbove')}
            dibujo={g('filaArriba')}
            onPulsar={() => a.fila('antes')}
          />
          <Boton
            rotulo={t('editor.rowBelow')}
            dibujo={g('filaAbajo')}
            onPulsar={() => a.fila('despues')}
          />
          <Boton
            rotulo={t('editor.colBefore')}
            dibujo={g('columnaAntes')}
            onPulsar={() => a.columna('antes')}
          />
          <Boton
            rotulo={t('editor.colAfter')}
            dibujo={g('columnaDespues')}
            onPulsar={() => a.columna('despues')}
          />
          <Sep />
          <Dropdown
            cierraAlElegir
            label={t('editor.tableData')}
            trigger={(props) => (
              <Tooltip label={t('editor.tableData')}>
                <button
                  {...props}
                  type="button"
                  class={cx(BOTON_DE_BARRA, 'aria-expanded:bg-bg-subtle')}
                  aria-label={t('editor.tableData')}
                  onMouseDown={(e) => e.preventDefault()}
                >
                  {g('sort')}
                </button>
              </Tooltip>
            )}
          >
            <OpcionesDeDatos t={t} tabla={tabla} acciones={a} />
          </Dropdown>
          <Sep />
          <Boton rotulo={t('editor.rowDelete')} dibujo={g('filaQuitar')} onPulsar={a.quitarFila} />
          <Boton
            rotulo={t('editor.colDelete')}
            dibujo={g('columnaQuitar')}
            onPulsar={a.quitarColumna}
          />
          <Boton rotulo={t('editor.tableDelete')} dibujo={g('trash')} onPulsar={a.quitarTabla} />
        </>
      );
      break;
    }
    case 'codigo': {
      const a = acciones.codigo;
      const pre = contexto.el;
      const lenguaje = pre.querySelector('code')?.getAttribute('data-lenguaje') ?? 'texto';
      const nombre = (l: string) =>
        l === 'texto' ? t('editor.codeLanguageNone') : (NOMBRE_DE_LENGUAJE[l] ?? l);
      rotulo = t('editor.codeBlock');
      contenido = (
        <>
          <Dropdown
            cierraAlElegir
            label={t('editor.codeLanguage')}
            panelClass="max-h-72"
            trigger={(props) => (
              <Tooltip label={t('editor.codeLanguage')}>
                <button
                  {...props}
                  type="button"
                  class={cx(
                    BOTON_DE_BARRA,
                    'aria-expanded:bg-bg-subtle w-auto gap-1 px-1.5 text-sm',
                  )}
                  aria-label={`${t('editor.codeLanguage')}: ${nombre(lenguaje)}`}
                  onMouseDown={(e) => e.preventDefault()}
                >
                  <Icon name="code" size={16} />
                  <span class="max-w-28 truncate">{nombre(lenguaje)}</span>
                  <Icon name="chevronDown" size={14} />
                </button>
              </Tooltip>
            )}
          >
            {LENGUAJES.map((l) => (
              <MenuItem
                key={l}
                size="sm"
                role="menuitemradio"
                aria-checked={lenguaje === l}
                onMouseDown={(e: MouseEvent) => e.preventDefault()}
                onClick={() => a.lenguaje(l)}
              >
                <span class="min-w-0 flex-1">{nombre(l)}</span>
                {lenguaje === l ? <Icon name="check" size={16} class="text-text-muted" /> : null}
              </MenuItem>
            ))}
          </Dropdown>
          <Sep />
          <Boton
            rotulo={t('editor.lineNumbers')}
            dibujo={g('numberedList')}
            pulsado={pre.hasAttribute('data-lineas')}
            onPulsar={a.lineas}
          />
          <Boton
            rotulo={t('editor.wrap')}
            dibujo={g('ajuste')}
            pulsado={pre.hasAttribute('data-ajuste')}
            onPulsar={a.ajuste}
          />
          <Sep />
          <Boton rotulo={t('editor.delete')} dibujo={g('trash')} onPulsar={a.quitar} />
        </>
      );
      break;
    }
    case 'panel': {
      const a = acciones.panel;
      const actual = contexto.el.getAttribute('data-panel');
      rotulo = t(NOMBRE_DE_PANEL[(actual as TipoDePanel) ?? 'info'] ?? 'editor.panelInfo');
      contenido = (
        <>
          {TIPOS_DE_PANEL.map((tipo) => (
            <Boton
              key={tipo}
              rotulo={t(NOMBRE_DE_PANEL[tipo])}
              dibujo={<span class={`notes-tinta-${tipo}`}>{g('panel')}</span>}
              pulsado={actual === tipo}
              onPulsar={() => a.tipo(tipo)}
            />
          ))}
          <Sep />
          <Boton rotulo={t('editor.delete')} dibujo={g('trash')} onPulsar={a.quitar} />
        </>
      );
      break;
    }
    case 'estado': {
      const a = acciones.estado;
      const actual = contexto.el.getAttribute('data-estado');
      rotulo = t('editor.status');
      contenido = (
        <>
          {COLORES_DE_BLOQUE.map((c) => (
            <Boton
              key={c}
              rotulo={t(NOMBRE_DE_COLOR[c])}
              dibujo={<Muestra color={c} />}
              pulsado={actual === c}
              onPulsar={() => a.color(c)}
            />
          ))}
          <Sep />
          <Boton rotulo={t('editor.delete')} dibujo={g('trash')} onPulsar={a.quitar} />
        </>
      );
      break;
    }
    case 'fecha': {
      const a = acciones.fecha;
      rotulo = t('editor.date');
      contenido = (
        <>
          <input
            type="date"
            class="border-border bg-surface text-text sytue-focus-ring rounded-control h-7 border px-1.5 text-sm"
            aria-label={t('editor.date')}
            value={contexto.el.getAttribute('datetime') ?? ''}
            onChange={(e) => {
              const v = e.currentTarget.value;
              if (v) a.dia(v);
            }}
          />
          <Sep />
          <Boton rotulo={t('editor.delete')} dibujo={g('trash')} onPulsar={a.quitar} />
        </>
      );
      break;
    }
    case 'imagen': {
      const a = acciones.imagen;
      const img = contexto.el;
      const ancho = Number(img.getAttribute('width')) || null;
      rotulo = t('editor.image');
      contenido = (
        <>
          <Dropdown
            cierraAlElegir
            label={t('editor.imageSize')}
            trigger={(props) => (
              <Tooltip label={t('editor.imageSize')}>
                <button
                  {...props}
                  type="button"
                  class={cx(BOTON_DE_BARRA, 'aria-expanded:bg-bg-subtle')}
                  aria-label={t('editor.imageSize')}
                  onMouseDown={(e) => e.preventDefault()}
                >
                  <Icon name="maximizar" size={16} />
                </button>
              </Tooltip>
            )}
          >
            {TAMANOS_DE_IMAGEN.map(([clave, px]) => (
              <MenuItem
                key={clave}
                size="sm"
                role="menuitemradio"
                aria-checked={ancho === px}
                onMouseDown={(e: MouseEvent) => e.preventDefault()}
                onClick={() => a.ancho(px)}
              >
                <span class="min-w-0 flex-1">{t(clave)}</span>
                {ancho === px ? <Icon name="check" size={16} class="text-text-muted" /> : null}
              </MenuItem>
            ))}
          </Dropdown>
          <input
            // `key`: otra imagen es otro campo, con su texto.
            key={img.getAttribute('data-adjunto') ?? img.src}
            type="text"
            class="border-border bg-surface text-text sytue-focus-ring rounded-control h-7 w-56 max-w-[50vw] border px-2 text-sm pointer-coarse:h-11"
            aria-label={t('editor.imageCaption')}
            placeholder={t('editor.imageCaption')}
            title={t('editor.imageCaptionHint')}
            maxLength={MAX_ALT}
            defaultValue={a.pie}
            onChange={(e) => a.ponerPie(e.currentTarget.value.trim())}
            onKeyDown={(e) => {
              if (e.key === 'Enter') e.currentTarget.blur();
            }}
          />
          <Sep />
          <Boton rotulo={t('editor.delete')} dibujo={g('trash')} onPulsar={a.quitar} />
        </>
      );
      break;
    }
    case 'expandir':
      rotulo = t('editor.expand');
      contenido = (
        <Boton
          rotulo={t('editor.delete')}
          dibujo={g('trash')}
          onPulsar={acciones.expandir.quitar}
        />
      );
      break;
  }

  if (typeof document === 'undefined') return null;
  return createPortal(
    <div
      ref={caja}
      class="fixed"
      data-notes-editor-tools
      style={{
        zIndex: 'var(--z-dropdown)',
        top: pos ? `${pos.top}px` : '-9999px',
        left: pos ? `${pos.left}px` : '-9999px',
      }}
    >
      <Toolbar
        aria-label={rotulo}
        omitir='[role="dialog"]'
        class="sytue-pop-in sytue-menu-surface border-border flex items-center gap-0.5 rounded-lg border p-1 shadow-[var(--shadow-md)]"
      >
        {contenido}
      </Toolbar>
    </div>,
    document.body,
  );
}
