/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuerpo de cada herramienta de Docus que pide algo antes de actuar: enlace, marcadores,
 * símbolos, ordenar una tabla, convertirla, numerar una lista, el número de página, el papel a
 * medida y la autocorrección. La cinta los enseña en un popover y la hoja del teléfono, en su
 * página: es el mismo formulario, no una copia para cada tamaño.
 *
 * Todos actúan con `ctx.exec`, que repone la última selección del folio: abrir un formulario
 * se lleva el foco, y sin eso el cambio caería al principio del documento.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { formatDate, formatNumber } from '@sytue/i18n';
import { Button, Checkbox, EmptyState, IconButton, useToast } from '@sytue/ui';
import type { DocsKey } from '../../../i18n';
import { EditorIcon } from '../../icons';
import type { EditorContext, PageSetup } from '../../types';
import {
  currentAuthor,
  getEditorRoot,
  insertarEnlace,
  insertText,
  normalizarEnlace,
  rangoVivo,
} from '../../canvas/exec';
import {
  enlaceDelCursor,
  estadoDeTabla,
  ladosConBorde,
  marcasDeTexto,
  parrafoDelCursor,
  SEPARADORES,
} from '../../canvas/ordenes';
import {
  CADA_MAX,
  DESDE_MAX,
  leerLineas,
  sinNumeros,
  type Lineas,
  type ModoDeLineas,
} from '../../canvas/lineas';
import { leerCapital, parrafoDeCapital, RENGLONES_MAX, RENGLONES_MIN } from '../../canvas/capital';
import { conDeshacer } from '../../canvas/historia';
import { numeracionDeSeccion, paginaActual } from '../../canvas/ordenesDeSeccion';
import { PORTADAS, tienePortada, type TextosDePortada } from '../../canvas/portada';
import type { Salto } from '../../canvas/secciones';
import {
  ESTILOS_DE_LISTA,
  estiloDeLista,
  numeroDeElemento,
  rotuloDeLista,
} from '../../canvas/listas';
import { destinos, idDeTitulo, marcadores, nombreDeMarcador } from '../../canvas/marcadores';
import { abrirEnlace, irAlElemento } from '../../canvas/vista';
import {
  buscarCaracteres,
  codigoDe,
  GRUPOS_DE_CARACTERES,
  INVISIBLES,
  type Caracter,
} from '../../caracteres';
import { FORMATOS_DE_PAGINA, numeroEscrito, type FormatoDePagina } from '../../numeroPagina';
import { margenesPagina, medidasPagina, PAPEL_MM, PX_POR_MM } from '../../pagedecor';
import { TOPE_DE_LISTA, type Autocorreccion } from '../../autocorreccion';
import { guardarAutocorreccion, leerAutocorreccion } from '../../recuerdos';
import type { TipoDeOrden } from '../../ordenTabla';
import { FIELD_CLASS, HIGHLIGHT_PALETTE, RibbonColorSwatch } from '../primitives';

export interface CuerpoProps {
  ctx: EditorContext;
  close: () => void;
}

const FOCO = 'sytue-focus-ring';
const TACTIL = 'pointer-coarse:min-h-[max(44px,2.75rem)]';
const CAMPO = `${FIELD_CLASS} w-full min-w-0 ${TACTIL}`;
const FILA =
  'text-text hover:bg-bg-subtle flex h-8 w-full min-w-0 items-center gap-2 rounded-sm px-2 text-left text-sm ' +
  `pointer-coarse:h-auto ${TACTIL} disabled:pointer-events-none disabled:opacity-40 ${FOCO}`;
const ELEGIBLE =
  'border-border bg-surface text-text hover:bg-bg-subtle aria-pressed:bg-selected aria-pressed:border-primary ' +
  `inline-flex h-8 items-center justify-center rounded-sm border px-2 text-xs ${TACTIL} ` +
  `disabled:pointer-events-none disabled:opacity-40 ${FOCO}`;

function Rotulo({ texto, children }: { texto: string; children: ComponentChildren }): JSX.Element {
  return (
    <label class="sytue-label flex min-w-0 flex-col gap-0.5">
      {texto}
      {children}
    </label>
  );
}

export function Casilla(p: {
  texto: string;
  marcada: boolean;
  alCambiar: (v: boolean) => void;
  apagada?: boolean;
}): JSX.Element {
  return (
    <label
      class={`text-text flex cursor-pointer items-center gap-2 text-sm ${TACTIL} ${p.apagada ? 'opacity-40' : ''}`}
    >
      <Checkbox
        checked={p.marcada}
        disabled={p.apagada ?? false}
        onChange={(e) => p.alCambiar(e.currentTarget.checked)}
      />
      {p.texto}
    </label>
  );
}

/** El foco al primer campo: sin él, lo tecleado seguiría yendo al documento. */
function useFocoInicial<T extends HTMLElement>(): { current: T | null } {
  const ref = useRef<T>(null);
  useEffect(() => ref.current?.focus({ preventScroll: true }), []);
  return ref;
}

/* ---------- Enlace: poner, cambiar, abrir y quitar ---------- */

export function EnlaceCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t } = ctx;
  const root = getEditorRoot();
  // Lo que había al abrir: el formulario se lleva el cursor, no el enlace.
  const [previo] = useState(enlaceDelCursor);
  const [elegido] = useState(() => (previo ? previo.texto : (rangoVivo()?.toString() ?? '')));
  const [lugares] = useState(() => (root ? destinos(root) : []));
  const [url, setUrl] = useState(previo?.href ?? '');
  const [texto, setTexto] = useState(elegido);
  const campo = useFocoInicial<HTMLInputElement>();
  const lugar = lugares.findIndex((d) => d.id !== '' && `#${d.id}` === url);

  const enviar = (e: Event): void => {
    e.preventDefault();
    if (!url.trim()) return;
    if (previo) ctx.exec('editLink', url);
    else if (elegido.trim() && texto === elegido) ctx.exec('insertLink', url);
    else insertarEnlace(url, texto);
    close();
  };
  const elegirLugar = (i: number): void => {
    const d = lugares[i];
    if (!d || !root) return;
    // Un título sin id lo recibe al enlazarlo, como cuando se hace el índice.
    if (!d.id) conDeshacer(root, () => (d.id = idDeTitulo(root, d.el)));
    setUrl(`#${d.id}`);
    if (!texto.trim()) setTexto(d.texto);
  };

  return (
    <form class="flex w-full min-w-0 flex-col gap-2" onSubmit={enviar}>
      <Rotulo texto="URL">
        <input
          ref={campo}
          class={CAMPO}
          type="text"
          inputMode="url"
          value={url}
          placeholder={t('insert.link.urlExample')}
          onInput={(e) => setUrl(e.currentTarget.value)}
        />
      </Rotulo>
      {lugares.length > 0 && (
        <Rotulo texto={t('link.place')}>
          <select
            class={CAMPO}
            value={String(lugar)}
            onChange={(e) => elegirLugar(Number(e.currentTarget.value))}
          >
            <option value="-1">—</option>
            {lugares.map((d, i) => (
              <option key={i} value={String(i)}>
                {d.nivel === 0 ? `# ${d.id}` : `${'\u2003'.repeat(d.nivel - 1)}${d.texto}`}
              </option>
            ))}
          </select>
        </Rotulo>
      )}
      {!previo && (
        <Rotulo texto={t('insert.link.text')}>
          <input
            class={CAMPO}
            type="text"
            value={texto}
            placeholder={t('insert.visibleText')}
            onInput={(e) => setTexto(e.currentTarget.value)}
          />
        </Rotulo>
      )}
      <Button type="submit" variant="primary" size="sm" disabled={!url.trim()}>
        {previo ? t('action.save') : t('insert.link.insert')}
      </Button>
      {previo && (
        <div class="border-border flex flex-col border-t pt-1">
          <button
            type="button"
            class={FILA}
            onClick={() => {
              close();
              if (root) abrirEnlace(root, normalizarEnlace(previo.href));
            }}
          >
            {t('link.open')}
          </button>
          <button
            type="button"
            class={FILA}
            onClick={() => {
              ctx.exec('removeLink');
              close();
            }}
          >
            {t('link.remove')}
          </button>
        </div>
      )}
    </form>
  );
}

/* ---------- Marcadores ---------- */

export function MarcadoresCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t } = ctx;
  const root = getEditorRoot();
  const [lista, setLista] = useState(() => (root ? marcadores(root) : []));
  const [nombre, setNombre] = useState('');
  const campo = useFocoInicial<HTMLInputElement>();
  const vale = nombreDeMarcador(nombre);
  const repetido = vale !== null && lista.some((m) => m.id === vale);
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <form
        class="flex flex-col gap-2"
        onSubmit={(e) => {
          e.preventDefault();
          if (!vale || repetido) return;
          ctx.exec('insertBookmark', vale);
          setNombre('');
          if (root) setLista(marcadores(root));
        }}
      >
        <Rotulo texto={t('common.name')}>
          <input
            ref={campo}
            class={CAMPO}
            type="text"
            maxLength={40}
            value={nombre}
            aria-describedby="sytue-marcador-ayuda"
            onInput={(e) => setNombre(e.currentTarget.value)}
          />
        </Rotulo>
        <p id="sytue-marcador-ayuda" class="text-text-muted m-0 text-xs">
          {t('bookmark.hint')}
        </p>
        <Button type="submit" variant="primary" size="sm" disabled={!vale || repetido}>
          {t('bookmark.add')}
        </Button>
      </form>
      {lista.length === 0 ? (
        <EmptyState compact headingLevel={4} title={t('bookmark.empty')} />
      ) : (
        <ul class="border-border m-0 flex max-h-48 list-none flex-col overflow-y-auto border-t p-0 pt-1">
          {lista.map((m) => (
            <li key={m.id} class="flex items-center">
              <button
                type="button"
                class={FILA}
                title={m.texto}
                onClick={() => {
                  close();
                  if (root) irAlElemento(root, m.el);
                }}
              >
                <span class="truncate">{m.id}</span>
              </button>
              <IconButton
                size="sm"
                label={t('bib.source.delete', { name: m.id })}
                onClick={() => {
                  ctx.exec('removeBookmark', m.id);
                  if (root) setLista(marcadores(root));
                }}
              >
                <EditorIcon name="close" size="md" />
              </IconButton>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

/* ---------- Aspecto del texto: versalitas, mayúsculas y espaciado ---------- */

/** Espaciados que se ofrecen, en px: de apretado a muy suelto. */
const ESPACIADOS = [-1, -0.5, 0, 0.5, 1, 2, 3] as const;

export function AspectoDeTexto({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [m, setM] = useState(marcasDeTexto);
  const espaciados = ESPACIADOS.some((v) => v === m.letterSpacing)
    ? [...ESPACIADOS]
    : [...ESPACIADOS, m.letterSpacing].toSorted((a, b) => a - b);
  const alternar = (c: 'smallCaps' | 'allCaps'): void => {
    ctx.exec(c);
    setM(marcasDeTexto());
  };
  return (
    <div class="flex min-w-0 flex-col gap-1 px-2 py-1">
      <Casilla
        texto={t('format.smallCaps')}
        marcada={m.smallCaps}
        alCambiar={() => alternar('smallCaps')}
      />
      <Casilla
        texto={t('format.allCaps')}
        marcada={m.allCaps}
        alCambiar={() => alternar('allCaps')}
      />
      <Rotulo texto={t('format.letterSpacing')}>
        <select
          class={CAMPO}
          value={String(m.letterSpacing)}
          onChange={(e) => {
            ctx.exec('letterSpacing', e.currentTarget.value);
            setM(marcasDeTexto());
          }}
        >
          {espaciados.map((v) => (
            <option key={v} value={String(v)}>
              {v === 0 ? t('style.normal') : `${v > 0 ? '+' : ''}${formatNumber(ctx.locale, v)} px`}
            </option>
          ))}
        </select>
      </Rotulo>
    </div>
  );
}

/* ---------- Borde y sombreado del párrafo ---------- */

const LADOS_DE_BORDE: readonly { v: string; k: DocsKey }[] = [
  { v: 'top', k: 'chart.legend.top' },
  { v: 'bottom', k: 'chart.legend.bottom' },
  { v: 'left', k: 'image.align.left' },
  { v: 'right', k: 'image.align.right' },
];

export function BordeDeParrafoCuerpo({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const p = parrafoDelCursor();
  const lados: string[] = p ? ladosConBorde(p) : [];
  const [, pintar] = useState(0);
  const mandar = (v: string): void => {
    ctx.exec('paragraphBorder', v);
    pintar((n) => n + 1);
  };
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div role="group" aria-label={t('settings.table.borders')} class="grid grid-cols-2 gap-1">
        {LADOS_DE_BORDE.map((l) => (
          <button
            key={l.v}
            type="button"
            class={ELEGIBLE}
            aria-pressed={lados.includes(l.v)}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => mandar(l.v)}
          >
            {t(l.k)}
          </button>
        ))}
        <button
          type="button"
          class={ELEGIBLE}
          aria-pressed={lados.length === 4}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => mandar('box')}
        >
          {t('sheet.borders.all')}
        </button>
        <button
          type="button"
          class={ELEGIBLE}
          disabled={lados.length === 0}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => mandar('none')}
        >
          {t('sheet.borders.none')}
        </button>
      </div>
      <div class="flex items-center justify-between gap-2">
        <span class="text-text text-sm">{t('paragraph.shading')}</span>
        <RibbonColorSwatch
          commandId="paragraphShading"
          icon="highlight"
          color={p?.style.backgroundColor || 'transparent'}
          palette={HIGHLIGHT_PALETTE}
          onPick={(c) => {
            ctx.exec('paragraphShading', c);
            pintar((n) => n + 1);
          }}
        />
      </div>
    </div>
  );
}

/* ---------- Símbolos ---------- */

export function SimbolosCuerpo(p: {
  ctx: EditorContext;
  alElegir: (c: string) => void;
}): JSX.Element {
  const { t } = p.ctx;
  const [busca, setBusca] = useState('');
  const campo = useFocoInicial<HTMLInputElement>();
  const casan = useMemo(() => buscarCaracteres(busca, t), [busca, t]);
  const boton = (x: Caracter): JSX.Element => {
    const oculto = INVISIBLES[x.c];
    const nombre = oculto ? t(oculto.nombre) : x.c;
    return (
      <button
        key={x.c}
        type="button"
        class={
          'text-text hover:bg-bg-subtle rounded-sm text-base ' +
          (oculto
            ? `flex h-8 w-full items-center gap-2 px-2 text-left text-sm ${TACTIL} `
            : 'inline-flex h-8 min-w-8 items-center justify-center px-1 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)] ') +
          FOCO
        }
        aria-label={t('insert.shape', { shape: nombre })}
        title={`${nombre} · ${codigoDe(x.c)}`}
        onClick={() => p.alElegir(x.c)}
      >
        {oculto ? (
          <>
            <span aria-hidden="true" class="text-text-muted w-4 text-center">
              {oculto.muestra}
            </span>
            <span class="truncate">{nombre}</span>
          </>
        ) : (
          x.c
        )}
      </button>
    );
  };
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <input
        ref={campo}
        type="search"
        class={CAMPO}
        value={busca}
        placeholder={t('chars.search')}
        aria-label={t('chars.search')}
        onInput={(e) => setBusca(e.currentTarget.value)}
        onKeyDown={(e) => {
          // Intro pone el primero: «euro» e Intro, sin soltar el teclado.
          if (e.key !== 'Enter' || !casan[0]) return;
          e.preventDefault();
          p.alElegir(casan[0].c);
        }}
      />
      <div class="relative max-h-64 overflow-y-auto" tabIndex={-1}>
        {casan.length === 0 && (
          <div role="status">
            <EmptyState compact headingLevel={4} title={t('chars.empty')} />
          </div>
        )}
        {GRUPOS_DE_CARACTERES.map((g) => {
          const suyos = casan.filter((x) => x.g === g);
          if (suyos.length === 0) return null;
          return (
            <section key={g} aria-label={t(`chars.group.${g}`)} class="mb-2">
              <h3 class="sytue-label m-0 mb-0.5">{t(`chars.group.${g}`)}</h3>
              <div class={g === 'espacios' ? 'flex flex-col' : 'flex flex-wrap'}>
                {suyos.map(boton)}
              </div>
            </section>
          );
        })}
      </div>
    </div>
  );
}

/* ---------- Tablas: ordenar y convertir ---------- */

const TIPOS_DE_ORDEN: readonly { v: TipoDeOrden; k: DocsKey }[] = [
  { v: 'auto', k: 'chart.series.auto' },
  { v: 'texto', k: 'query.type.text' },
  { v: 'numero', k: 'query.type.number' },
  { v: 'fecha', k: 'query.type.date' },
];

export function OrdenarTablaCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t } = ctx;
  const [estado] = useState(estadoDeTabla);
  const [tipo, setTipo] = useState<TipoDeOrden>('auto');
  const [cabecera, setCabecera] = useState(estado?.cabecera ?? true);
  if (!estado || estado.combinadas)
    return <p class="text-text-muted m-0 text-sm">{t('table.sort.merged')}</p>;
  const ordenar = (sentido: 'asc' | 'desc'): void => {
    ctx.exec('tableSort', `${sentido}:${tipo}:${cabecera ? 1 : 0}`);
    close();
  };
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <Rotulo texto={t('table.sort.kind')}>
        <select
          class={CAMPO}
          value={tipo}
          onChange={(e) => setTipo(e.currentTarget.value as TipoDeOrden)}
        >
          {TIPOS_DE_ORDEN.map((o) => (
            <option key={o.v} value={o.v}>
              {t(o.k)}
            </option>
          ))}
        </select>
      </Rotulo>
      <Casilla texto={t('table.header')} marcada={cabecera} alCambiar={setCabecera} />
      <div class="grid grid-cols-2 gap-1.5">
        <Button size="sm" variant="secondary" onClick={() => ordenar('asc')}>
          {t('query.sort.asc')}
        </Button>
        <Button size="sm" variant="secondary" onClick={() => ordenar('desc')}>
          {t('query.sort.desc')}
        </Button>
      </div>
    </div>
  );
}

const NOMBRE_DE_SEPARADOR: readonly { v: string; k: DocsKey }[] = [
  { v: SEPARADORES.tab, k: 'data.delim.tab' },
  { v: SEPARADORES.puntoYComa, k: 'data.delim.semicolon' },
  { v: SEPARADORES.coma, k: 'data.delim.comma' },
  { v: SEPARADORES.barra, k: 'table.separator.pipe' },
];

/** El separador de «Convertir»: elegirlo ES convertir. */
export function ConvertirCuerpo({
  ctx,
  close,
  sentido,
}: CuerpoProps & { sentido: 'tableToText' | 'textToTable' }): JSX.Element {
  const { t } = ctx;
  const opciones = [
    ...(sentido === 'textToTable' ? [{ v: 'auto', k: 'chart.series.auto' as DocsKey }] : []),
    ...NOMBRE_DE_SEPARADOR,
    ...(sentido === 'tableToText' ? [{ v: 'parrafo', k: 'wordcount.paragraphs' as DocsKey }] : []),
  ];
  return (
    <div role="group" aria-label={t('table.separator')} class="flex w-full min-w-0 flex-col">
      <p class="sytue-label m-0 px-2 pb-1">{t('table.separator')}</p>
      {opciones.map((o) => (
        <button
          key={o.v}
          type="button"
          class={FILA}
          onClick={() => {
            ctx.exec(sentido, o.v);
            close();
          }}
        >
          {t(o.k)}
        </button>
      ))}
    </div>
  );
}

/* ---------- Numeración de una lista ---------- */

export function ListaCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t } = ctx;
  const [li] = useState(() => {
    const n = rangoVivo()?.startContainer;
    const el = n instanceof Element ? n : n?.parentElement;
    return el?.closest<HTMLElement>('ol > li') ?? null;
  });
  const [desde, setDesde] = useState(() => (li ? String(numeroDeElemento(li)) : '1'));
  const estilo = li ? estiloDeLista(li.parentElement) : null;
  const n = Number(desde);
  const mandar = (v: string): void => {
    ctx.exec('listStart', v);
    close();
  };
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div role="group" aria-label={t('list.style')} class="grid grid-cols-3 gap-1">
        {ESTILOS_DE_LISTA.map(([id]) => {
          const muestra = [1, 2, 3].map((x) => rotuloDeLista(x, id));
          return (
            <button
              key={id}
              type="button"
              class={ELEGIBLE}
              aria-label={muestra.join(' ')}
              aria-pressed={estilo === id}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => {
                ctx.exec('listStyle', id);
                close();
              }}
            >
              {muestra.slice(0, 2).join(' ')}
            </button>
          );
        })}
      </div>
      {li && (
        <form
          class="border-border flex flex-col gap-1 border-t pt-2"
          onSubmit={(e) => {
            e.preventDefault();
            if (Number.isInteger(n) && n >= 1 && n <= 9999) mandar(desde);
          }}
        >
          <div class="flex items-end gap-1.5">
            <Rotulo texto={t('list.startAt')}>
              <input
                class={CAMPO}
                type="number"
                min={1}
                max={9999}
                value={desde}
                onInput={(e) => setDesde(e.currentTarget.value)}
              />
            </Rotulo>
            <Button type="submit" size="sm" variant="secondary">
              {t('action.apply')}
            </Button>
          </div>
          <button type="button" class={FILA} onClick={() => mandar('1')}>
            {t('list.restart')}
          </button>
          <button type="button" class={FILA} onClick={() => mandar('continue')}>
            {t('list.continue')}
          </button>
        </form>
      )}
    </div>
  );
}

/* ---------- La letra capital ---------- */

const CAPITALES = [
  ['none', 'dropCap.none'],
  ['drop', 'dropCap.text'],
  ['margin', 'dropCap.margin'],
] as const;

export function CapitalCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t } = ctx;
  const [p] = useState(() => {
    const root = getEditorRoot();
    return root && parrafoDeCapital(root);
  });
  const [ahora] = useState(() => leerCapital(p?.previousElementSibling));
  const [renglones, setRenglones] = useState(String(ahora?.renglones ?? 3));
  const n = Number(renglones);
  const vale = Number.isInteger(n) && n >= RENGLONES_MIN && n <= RENGLONES_MAX;
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <Rotulo texto={t('dropCap.lines')}>
        <input
          class={CAMPO}
          type="number"
          min={RENGLONES_MIN}
          max={RENGLONES_MAX}
          value={renglones}
          disabled={!p}
          aria-invalid={!vale}
          onInput={(e) => setRenglones(e.currentTarget.value)}
        />
      </Rotulo>
      <div role="group" aria-label={t('dropCap.title')} class="grid grid-cols-1 gap-1">
        {CAPITALES.map(([modo, clave]) => (
          <button
            key={modo}
            type="button"
            class={ELEGIBLE}
            aria-pressed={modo === (ahora?.modo ?? 'none')}
            disabled={!p || (modo !== 'none' && !vale)}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => {
              ctx.exec('dropCap', modo === 'none' ? modo : `${modo} ${n}`);
              close();
            }}
          >
            {t(clave)}
          </button>
        ))}
      </div>
    </div>
  );
}

/* ---------- La portada ---------- */

const TONO = { a: 'fill-primary', t: 'fill-text-subtle', b: 'fill-surface' } as const;

export function PortadaCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  const { t, locale } = ctx;
  const [hay] = useState(() => tienePortada(getEditorRoot()));
  const poner = (id: string): void => {
    const autor = currentAuthor();
    const textos: TextosDePortada = {
      titulo: ctx.title,
      subtitulo: t('cover.subtitle'),
      autor: autor.id === 'anon' ? t('bib.field.author') : autor.name,
      fecha: formatDate(locale, new Date(), { day: 'numeric', month: 'long', year: 'numeric' }),
      organizacion: t('cover.organization'),
    };
    ctx.exec('coverPage', JSON.stringify({ id, ...textos }));
    close();
  };
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div role="group" aria-label={t('cover.title')} class="grid grid-cols-3 gap-1">
        {PORTADAS.map((p) => (
          <button
            key={p.id}
            type="button"
            class={`text-text hover:bg-bg-subtle flex min-w-0 flex-col items-center gap-1 rounded-sm p-1.5 text-xs ${FOCO}`}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => poner(p.id)}
          >
            <svg viewBox="0 0 52 68" class="w-full max-w-16" aria-hidden="true">
              <rect
                x="0.5"
                y="0.5"
                width="51"
                height="67"
                class="fill-surface stroke-border-strong"
              />
              {p.dibujo.map(([x, y, w, h, tono], i) => (
                <rect key={i} x={x} y={y} width={w} height={h} class={TONO[tono]} />
              ))}
            </svg>
            {t(p.labelKey)}
          </button>
        ))}
      </div>
      {hay && (
        <button
          type="button"
          class={FILA}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => {
            ctx.exec('coverPage', '');
            close();
          }}
        >
          {t('cover.remove')}
        </button>
      )}
    </div>
  );
}

/* ---------- Número de página ---------- */

export function NumeroDePaginaCuerpo({
  ctx,
  close,
  insertar,
}: CuerpoProps & { insertar: () => void }): JSX.Element {
  const { t } = ctx;
  const [previo] = useState(numeracionDeSeccion);
  const [formato, setFormato] = useState<FormatoDePagina>(previo.formato);
  const [desde, setDesde] = useState(String(previo.desde ?? 1));
  // Una sección nueva puede seguir la cuenta de la anterior.
  const [sigue, setSigue] = useState(previo.desde === undefined);
  const n = Number(desde);
  const vale = sigue || (desde.trim() !== '' && Number.isInteger(n) && n >= 0 && n <= 9999);
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div role="group" aria-label={t('pagenum.format')} class="grid grid-cols-3 gap-1">
        {FORMATOS_DE_PAGINA.map((f) => {
          const muestra = [1, 2, 3].map((p) => numeroEscrito(p, { formato: f, desde: 1 }));
          return (
            <button
              key={f}
              type="button"
              class={ELEGIBLE}
              aria-pressed={formato === f}
              onClick={() => setFormato(f)}
            >
              {muestra.join(', ')}
            </button>
          );
        })}
      </div>
      {!previo.primera && (
        <Checkbox
          label={t('list.continue')}
          checked={sigue}
          onChange={(e) => setSigue(e.currentTarget.checked)}
        />
      )}
      <Rotulo texto={t('list.startAt')}>
        <input
          class={CAMPO}
          type="number"
          min={0}
          max={9999}
          disabled={sigue}
          value={desde}
          onInput={(e) => setDesde(e.currentTarget.value)}
        />
      </Rotulo>
      <Button
        size="sm"
        variant="primary"
        disabled={!vale}
        onClick={() => {
          // Sin número en el documento, se pone uno en el cursor y se le da el formato.
          if (!previo.hayCampo) insertar();
          ctx.exec('pageNumberFormat', `${formato} ${sigue ? 'sigue' : n}`);
          close();
        }}
      >
        {t(previo.hayCampo ? 'action.apply' : 'action.insert')}
      </Button>
    </div>
  );
}

/* ---------- Salto de sección ---------- */

const SALTOS = [
  ['pagina', 'layout.sectionBreak.next'],
  ['impar', 'layout.sectionBreak.odd'],
  ['par', 'layout.sectionBreak.even'],
] as const satisfies readonly (readonly [Salto, DocsKey])[];

/** Dónde empieza la sección nueva, que se abre en el cursor. */
export function SaltoDeSeccionCuerpo({ ctx, close }: CuerpoProps): JSX.Element {
  return (
    <div class="flex w-full min-w-0 flex-col">
      {SALTOS.map(([salto, rotulo]) => (
        <button
          key={salto}
          type="button"
          class={FILA}
          onClick={() => {
            ctx.exec('sectionBreak', salto);
            close();
          }}
        >
          {ctx.t(rotulo)}
        </button>
      ))}
    </div>
  );
}

/* ---------- Números de línea ---------- */

const LINEAS: readonly [ModoDeLineas | 'ninguna', DocsKey][] = [
  ['ninguna', 'lineNumbers.none'],
  ['seguida', 'lineNumbers.continuous'],
  ['pagina', 'lineNumbers.page'],
  ['seccion', 'lineNumbers.section'],
];

/** Los de la sección del cursor y, debajo, si su párrafo los lleva. */
export function LineasCuerpo({
  ctx,
  close,
  aplicar,
}: CuerpoProps & { aplicar: (p: { lineas: Lineas | undefined }) => void }): JSX.Element {
  const { t } = ctx;
  const ahora = paginaActual(ctx).lineas;
  const [cada, setCada] = useState(String(ahora?.cada ?? 1));
  const [desde, setDesde] = useState(String(ahora?.desde ?? 1));
  const [sin, setSin] = useState(() => sinNumeros(parrafoDelCursor()));
  const vale = leerLineas(`seguida ${cada.trim()} ${desde.trim()}`);
  const campo = (
    rotulo: DocsKey,
    v: string,
    max: number,
    set: (v: string) => void,
  ): JSX.Element => (
    <Rotulo texto={t(rotulo)}>
      <input
        class={CAMPO}
        type="number"
        min={1}
        max={max}
        value={v}
        aria-invalid={!vale}
        onInput={(e) => set(e.currentTarget.value)}
      />
    </Rotulo>
  );
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div class="grid grid-cols-2 items-end gap-1.5">
        {campo('list.startAt', desde, DESDE_MAX, setDesde)}
        {campo('lineNumbers.every', cada, CADA_MAX, setCada)}
      </div>
      <div role="group" aria-label={t('lineNumbers.title')} class="grid grid-cols-1 gap-1">
        {LINEAS.map(([modo, clave]) => (
          <button
            key={modo}
            type="button"
            class={ELEGIBLE}
            aria-pressed={modo === (ahora?.modo ?? 'ninguna')}
            disabled={modo !== 'ninguna' && !vale}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => {
              aplicar({ lineas: modo === 'ninguna' || !vale ? undefined : { ...vale, modo } });
              close();
            }}
          >
            {t(clave)}
          </button>
        ))}
      </div>
      <Casilla
        texto={t('lineNumbers.skip')}
        marcada={sin}
        alCambiar={(v) => {
          ctx.exec('suppressLineNumbers');
          setSin(v);
        }}
      />
    </div>
  );
}

/* ---------- Guiones ---------- */

const GUIONES: readonly (readonly [boolean, DocsKey])[] = [
  [false, 'hyphenation.none'],
  [true, 'hyphenation.auto'],
];
const DE_GUION: readonly (readonly [string, DocsKey])[] = [
  ['\u00ad', 'chars.shy'],
  ['\u2011', 'chars.nbhyphen'],
];

/** Si el documento divide las palabras al final del renglón, y los dos guiones que se escriben a mano. */
export function GuionesCuerpo({
  ctx,
  close,
  aplicar,
}: CuerpoProps & {
  aplicar: (p: { guiones: true | undefined; lang?: PageSetup['lang'] }) => void;
}): JSX.Element {
  const { t } = ctx;
  const ahora = ctx.pageSetup;
  const boton = (clave: DocsKey, puesto: boolean, hacer: () => void): JSX.Element => (
    <button
      key={clave}
      type="button"
      class={ELEGIBLE}
      aria-pressed={puesto}
      onMouseDown={(e) => e.preventDefault()}
      onClick={() => {
        hacer();
        close();
      }}
    >
      {t(clave)}
    </button>
  );
  return (
    <div role="group" aria-label={t('hyphenation.title')} class="grid w-full grid-cols-1 gap-1">
      {GUIONES.map(([divide, clave]) =>
        boton(clave, divide === (ahora.guiones === true), () => {
          // Se divide en el idioma del documento, no en el de quien lo abre.
          aplicar(
            divide
              ? { guiones: true, lang: ahora.lang ?? ctx.locale }
              : { guiones: undefined, lang: ahora.lang },
          );
        }),
      )}
      {DE_GUION.map(([guion, clave]) => boton(clave, false, () => insertText(guion, true)))}
    </div>
  );
}

/* ---------- Papel y márgenes a medida ---------- */

/** Un A4 de 794 px son 210 mm, no 210,1; lo que se mide en medias pulgadas sí lleva decimal. */
function mm(px: number): string {
  const entero = Math.round(px / PX_POR_MM);
  const vale = px % 48 !== 0 && Math.abs(entero * PX_POR_MM - px) < 0.5;
  return String(vale ? entero : Math.round((px / PX_POR_MM) * 10) / 10);
}
const MARGENES: readonly DocsKey[] = [
  'chart.legend.top',
  'image.align.right',
  'chart.legend.bottom',
  'image.align.left',
];

export function PapelCuerpo({
  ctx,
  close,
  aplicar,
}: CuerpoProps & {
  aplicar: (p: {
    size: undefined;
    width: number;
    height: number;
    landscape: boolean;
    margin: number;
    margins: [number, number, number, number];
  }) => void;
}): JSX.Element {
  const { t } = ctx;
  const pagina = paginaActual(ctx);
  const { w, h } = medidasPagina(pagina);
  const [v, setV] = useState(() => [w, h, ...margenesPagina(pagina)].map(mm));
  const n = v.map((x) => Number(x.replace(',', '.')));
  const [an, al, ar, de, ab, iz] = n as [number, number, number, number, number, number];
  const papel = [an, al].every((x) => x >= PAPEL_MM.min && x <= PAPEL_MM.max);
  // Tiene que quedar sitio donde escribir: 20 mm a lo ancho y a lo alto.
  const cabe = [ar, de, ab, iz].every((x) => x >= 0) && iz + de <= an - 20 && ar + ab <= al - 20;
  const campo = (i: number, rotulo: string): JSX.Element => (
    <Rotulo texto={`${rotulo} (mm)`}>
      <input
        class={CAMPO}
        type="text"
        inputMode="decimal"
        value={v[i]}
        aria-invalid={i < 2 ? !papel : !cabe}
        onInput={(e) => {
          const x = e.currentTarget.value;
          setV((a) => a.map((y, k) => (k === i ? x : y)));
        }}
      />
    </Rotulo>
  );
  const px = (x: number): number => Math.round(x * PX_POR_MM * 100) / 100;
  return (
    <form
      class="flex w-full min-w-0 flex-col gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (!papel || !cabe) return;
        const margins = [ar, de, ab, iz].map(px) as [number, number, number, number];
        aplicar({
          size: undefined,
          width: px(an),
          height: px(al),
          landscape: an > al,
          margin: margins[0],
          margins,
        });
        close();
      }}
    >
      <div class="grid grid-cols-2 gap-1.5">
        {campo(0, t('slides.size.width'))}
        {campo(1, t('slides.size.height'))}
      </div>
      <p class="sytue-label m-0">{t('layout.margins')}</p>
      <div class="grid grid-cols-2 gap-1.5">{MARGENES.map((k, i) => campo(i + 2, t(k)))}</div>
      <Button type="submit" size="sm" variant="primary" disabled={!papel || !cabe}>
        {t('action.apply')}
      </Button>
    </form>
  );
}

/* ---------- Autocorrección ---------- */

export function AutocorreccionCuerpo({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const toast = useToast();
  const [pref, setPref] = useState(leerAutocorreccion);
  const [de, setDe] = useState('');
  const [a, setA] = useState('');
  const fijar = (p: Partial<Autocorreccion>): void => {
    const v = { ...pref, ...p };
    setPref(v);
    guardarAutocorreccion(v);
  };
  const casilla = (k: 'comillas' | 'signos' | 'mayuscula', rotulo: DocsKey): JSX.Element => (
    <Casilla
      texto={t(rotulo)}
      marcada={pref[k]}
      apagada={!pref.activa}
      alCambiar={(v) => fijar({ [k]: v })}
    />
  );
  return (
    <div class="flex w-full min-w-0 flex-col gap-1.5">
      <Casilla
        texto={t('autocorrect.enabled')}
        marcada={pref.activa}
        alCambiar={(activa) => fijar({ activa })}
      />
      <div class="flex flex-col gap-1 pl-6">
        {casilla('comillas', 'autocorrect.quotes')}
        {casilla('signos', 'autocorrect.signs')}
        {casilla('mayuscula', 'autocorrect.capital')}
      </div>
      <p class="sytue-label border-border m-0 border-t pt-2">{t('autocorrect.list')}</p>
      <form
        class="flex items-end gap-1.5"
        onSubmit={(e) => {
          e.preventDefault();
          const clave = de.trim();
          if (!clave || !a.trim()) return;
          if (pref.lista.length >= TOPE_DE_LISTA) {
            toast.notify({ tone: 'warning', title: t('autocorrect.full', { n: TOPE_DE_LISTA }) });
            return;
          }
          fijar({ lista: [[clave, a.trim()], ...pref.lista.filter(([x]) => x !== clave)] });
          setDe('');
          setA('');
        }}
      >
        <Rotulo texto={t('autocorrect.from')}>
          <input
            class={CAMPO}
            type="text"
            maxLength={40}
            value={de}
            onInput={(e) => setDe(e.currentTarget.value)}
          />
        </Rotulo>
        <Rotulo texto={t('find.replace.label')}>
          <input
            class={CAMPO}
            type="text"
            maxLength={200}
            value={a}
            onInput={(e) => setA(e.currentTarget.value)}
          />
        </Rotulo>
        <Button type="submit" size="sm" variant="secondary" disabled={!de.trim() || !a.trim()}>
          {t('action.add')}
        </Button>
      </form>
      <ul class="relative m-0 flex max-h-40 list-none flex-col overflow-y-auto p-0">
        {pref.lista.map(([x, y]) => (
          <li key={x} class={`flex items-center gap-2 text-sm ${TACTIL}`}>
            <span class="min-w-0 flex-1 truncate">{x}</span>
            <span aria-hidden="true" class="text-text-muted">
              →
            </span>
            <span class="min-w-0 flex-1 truncate">{y}</span>
            <IconButton
              size="sm"
              label={t('bib.source.delete', { name: x })}
              onClick={() => fijar({ lista: pref.lista.filter(([z]) => z !== x) })}
            >
              <EditorIcon name="close" size="md" />
            </IconButton>
          </li>
        ))}
      </ul>
    </div>
  );
}
