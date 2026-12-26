/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que dice una página, en una columna: cada bloque del motor con su elemento de HTML —títulos,
 * listas, tablas, enlaces—, que es lo que un lector de pantalla recorre y lo que el navegador deja
 * seleccionar y copiar. Cada pieza lleva su ruta en `data-pieza`: por ella se sabe por dónde se va.
 */
import type { ComponentChildren, CSSProperties, JSX } from 'preact';
import { cx, mascaraScrollX, useScrollRestante } from '@sytue/ui';
import type { DocsT } from '../i18n';
import {
  pedazosDe,
  seDibuja,
  sentidoDe,
  tamDe,
  textoDe,
  type BloqueRefluido,
  type Marca,
  type TrozoRefluido,
} from './columna';

/** Lo que comparten los bloques de una página. */
export interface EnColumna {
  t: DocsT;
  /** Cómo se llama una página, para decir a cuál lleva un enlace. */
  nombre: (n: number) => string;
  rtl: boolean;
  marcas: ReadonlyMap<string, Marca[]>;
  onIrA: (n: number) => void;
  dibujar: (b: BloqueRefluido, ruta: string) => ComponentChildren;
}

interface DeBloque {
  b: BloqueRefluido;
  ruta: string;
  c: EnColumna;
}

export function Bloques({
  bloques,
  delante = '',
  c,
}: {
  bloques: readonly BloqueRefluido[] | null | undefined;
  delante?: string;
  c: EnColumna;
}) {
  return (
    <>
      {bloques?.map((b, i) => (
        <Bloque key={i} b={b} ruta={`${delante}${i}`} c={c} />
      ))}
    </>
  );
}

const Dentro = ({ b, ruta, c }: DeBloque) => (
  <Bloques bloques={b.bloques} delante={`${ruta}.`} c={c} />
);

/** Un título se encoge antes que partir sus palabras, pero no por debajo del texto corriente. */
const letraDe = (b: BloqueRefluido): CSSProperties =>
  b.tam === undefined
    ? {}
    : {
        fontSize:
          tamDe(b) > 1
            ? `max(var(--letra), min(var(--letra) * ${tamDe(b)}, 11cqi))`
            : `calc(var(--letra) * ${tamDe(b)})`,
        ...(tamDe(b) >= 1.3 ? { lineHeight: 1.3 } : {}),
      };

function Bloque({ b, ruta, c }: DeBloque) {
  if (seDibuja(b)) {
    return (
      <>
        <div class="my-[0.75em] first:mt-0 last:mb-0">{c.dibujar(b, ruta)}</div>
        <Dentro b={b} ruta={ruta} c={c} />
      </>
    );
  }
  if (/^H[1-6]?$/.test(b.tipo)) {
    // Sin número es el de su apartado; `h2` deja el primero para el título del documento.
    const nivel = (b.tipo === 'H' ? 'h2' : b.tipo.toLowerCase()) as 'h1';
    return <Texto b={b} ruta={ruta} c={c} como={nivel} class={TITULO} />;
  }
  switch (b.tipo) {
    case 'L':
    case 'TOC':
      return <Lista b={b} ruta={ruta} c={c} />;
    case 'LI':
    case 'TOCI':
      // Suelto, sin su lista: es una de uno.
      return (
        // eslint-disable-next-line jsx-a11y/no-redundant-roles -- sin viñetas, deja de contarse como lista
        <ul role="list" class={LISTA}>
          <Punto b={b} ruta={ruta} c={c} signo={anchoDelSigno([b])} />
        </ul>
      );
    case 'Table':
      return <Tabla b={b} ruta={ruta} c={c} />;
    case 'BlockQuote':
      return (
        <blockquote class="my-[0.75em] border-s-[3px] border-[var(--columna-raya-fuerte)] ps-[1em] first:mt-0 last:mb-0">
          <Texto b={b} ruta={ruta} c={c} class={PARRAFO} />
        </blockquote>
      );
    case 'Code':
      return (
        <Texto b={b} ruta={ruta} c={c} como="pre" class={cx(PARRAFO, 'font-mono text-[0.9em]')} />
      );
    case 'Caption':
    case 'Note':
      return <Texto b={b} ruta={ruta} c={c} class={cx(PARRAFO, 'text-[0.92em]')} />;
    default:
      return <Texto b={b} ruta={ruta} c={c} class={PARRAFO} />;
  }
}

const PARRAFO = 'my-[0.75em] first:mt-0 last:mb-0';
const TITULO = 'mt-[1.2em] mb-[0.4em] leading-[1.3] font-semibold first:mt-0';
const LISTA = 'my-[0.75em] list-none first:mt-0 last:mb-0';

/** El texto de un bloque y, detrás, los que lleve dentro. */
function Texto({
  b,
  ruta,
  c,
  como: Elemento = 'p',
  class: cls,
  trozos = b.trozos,
  desde = 0,
}: DeBloque & {
  como?: 'p' | 'h1' | 'pre';
  class?: string;
  /** Solo unos, que empiezan en la letra `desde`. */
  trozos?: TrozoRefluido[] | undefined;
  desde?: number;
}) {
  return (
    <>
      {trozos && trozos.length > 0 && (
        <Elemento
          data-pieza={ruta}
          dir={sentidoDe(textoDe(b), c.rtl)}
          class={cx(cls, '[overflow-wrap:anywhere] whitespace-pre-line')}
          style={letraDe(b)}
        >
          <Trozos trozos={trozos} desde={desde} ruta={ruta} c={c} codigo={Elemento === 'pre'} />
        </Elemento>
      )}
      <Dentro b={b} ruta={ruta} c={c} />
    </>
  );
}

const mismoEnlace = (a: TrozoRefluido['enlace'], b: TrozoRefluido['enlace']): boolean =>
  a === b || (!!a && !!b && a.url === b.url && a.destino === b.destino);

/** Los trozos, con cada enlace entero en un solo elemento: el tabulador pasa por él una vez. */
function Trozos({
  trozos,
  desde,
  ruta,
  c,
  codigo,
}: {
  trozos: readonly TrozoRefluido[];
  desde: number;
  ruta: string;
  c: EnColumna;
  codigo?: boolean;
}) {
  const grupos: { enlace: TrozoRefluido['enlace']; hijos: JSX.Element[] }[] = [];
  let i = desde;
  for (const [k, x] of trozos.entries()) {
    const ultimo = grupos.at(-1);
    const hijo = (
      <Letras key={k} x={x} desde={i} marcas={c.marcas.get(ruta) ?? []} {...{ codigo }} />
    );
    if (ultimo && mismoEnlace(ultimo.enlace, x.enlace)) ultimo.hijos.push(hijo);
    else grupos.push({ enlace: x.enlace, hijos: [hijo] });
    i += x.texto.length;
  }
  return (
    <>
      {grupos.map((g, k) =>
        g.enlace ? (
          <Enlace key={k} a={g.enlace} c={c}>
            {g.hijos}
          </Enlace>
        ) : (
          g.hijos
        ),
      )}
    </>
  );
}

function Letras({
  x,
  desde,
  marcas,
  codigo,
}: {
  x: TrozoRefluido;
  desde: number;
  marcas: readonly Marca[];
  codigo?: boolean | undefined;
}) {
  let v: ComponentChildren = pedazosDe(x.texto, desde, marcas).map((p, k) =>
    p.marca ? (
      <mark
        key={k}
        data-hallazgo={p.marca.actual ? 'actual' : ''}
        class={cx(
          'rounded-[2px] text-inherit',
          p.marca.actual
            ? 'bg-[color-mix(in_srgb,var(--color-warning)_45%,transparent)] outline-[1.5px] outline-[var(--columna-enlace)]'
            : 'bg-[color-mix(in_srgb,var(--color-warning)_25%,transparent)]',
        )}
      >
        {p.texto}
      </mark>
    ) : (
      p.texto
    ),
  );
  if (x.ancho_fijo && !codigo) v = <code class="font-mono text-[0.9em]">{v}</code>;
  if (x.cursiva) v = <em>{v}</em>;
  if (x.negrita) v = <strong class="font-semibold">{v}</strong>;
  if (x.sube && x.sube > 0) v = <sup class="text-[0.72em] leading-none">{v}</sup>;
  if (x.sube && x.sube < 0) v = <sub class="text-[0.72em] leading-none">{v}</sub>;
  return <>{v}</>;
}

function Enlace({
  a,
  c,
  children,
}: {
  a: NonNullable<TrozoRefluido['enlace']>;
  c: EnColumna;
  children: ComponentChildren;
}) {
  const clase = 'sytue-focus-ring rounded-[2px] text-[var(--columna-enlace)] underline';
  if (a.url) {
    return (
      // Como los de la página dibujada: el documento puede venir de cualquier parte.
      <a
        href={a.url}
        target="_blank"
        rel="noopener noreferrer nofollow"
        class={clase}
        title={a.url}
      >
        {children}
      </a>
    );
  }
  const n = a.destino + 1;
  return (
    <a
      href={`#${n}`}
      class={clase}
      title={c.t('pdf.link.internal', { n: c.nombre(n) })}
      onClick={(e) => {
        e.preventDefault();
        c.onIrA(n);
      }}
    >
      {children}
    </a>
  );
}

/* ---- Listas e índices -------------------------------------------------------- */

/** Un signo más ancho no es un signo: va con el texto. */
const TOPE_DEL_SIGNO = 7;
const esSigno = (rotulo: string | undefined): rotulo is string =>
  !!rotulo && Array.from(rotulo).length <= TOPE_DEL_SIGNO;

/** Lo que ocupa el más ancho de la lista, para que todos sus textos empiecen a la par. */
const anchoDelSigno = (puntos: readonly BloqueRefluido[]): number =>
  Math.max(1, ...puntos.map((b) => (esSigno(b.rotulo) ? Array.from(b.rotulo).length : 0)));

function Lista({ b, ruta, c }: DeBloque) {
  const puntos = b.bloques ?? [];
  const signo = anchoDelSigno(puntos);
  return (
    // eslint-disable-next-line jsx-a11y/no-redundant-roles -- sin viñetas, deja de contarse como lista
    <ul role="list" class={LISTA} style={letraDe(b)}>
      {puntos.map((x, i) =>
        ['LI', 'TOCI'].includes(x.tipo) ? (
          <Punto key={i} b={x} ruta={`${ruta}.${i}`} c={c} signo={signo} />
        ) : (
          <li key={i} class="ps-[1.5em]">
            <Bloque b={x} ruta={`${ruta}.${i}`} c={c} />
          </li>
        ),
      )}
    </ul>
  );
}

function Punto({ b, ruta, c, signo }: DeBloque & { signo: number }) {
  if (b.tipo === 'TOCI') {
    return (
      <li class="my-[0.3em]">
        <DelIndice b={b} ruta={ruta} c={c} />
      </li>
    );
  }
  return (
    <li class="my-[0.3em] flex gap-[0.5em]" style={letraDe(b)}>
      {esSigno(b.rotulo) && (
        <span class="shrink-0 text-end tabular-nums" style={{ minWidth: `${signo * 0.55}em` }}>
          {b.rotulo}
        </span>
      )}
      <div class="min-w-0 flex-1">
        {b.rotulo && !esSigno(b.rotulo) && <p>{b.rotulo}</p>}
        <Texto b={b} ruta={ruta} c={c} class={PARRAFO} />
      </div>
    </li>
  );
}

/** Una línea de un índice: el número que va detrás del tabulador, pegado al otro borde. */
function DelIndice({ b, ruta, c }: DeBloque) {
  const donde = textoDe(b).lastIndexOf('\t');
  if (donde < 0) return <Texto b={b} ruta={ruta} c={c} />;
  const [titulo, numero] = partirEn(b.trozos ?? [], donde);
  const marcas = { ruta, c };
  return (
    <>
      <p
        data-pieza={ruta}
        dir={sentidoDe(textoDe(b), c.rtl)}
        class="flex items-end gap-[1em]"
        style={letraDe(b)}
      >
        <span class="min-w-0 flex-1 [overflow-wrap:anywhere] whitespace-pre-line">
          <Trozos trozos={titulo} desde={0} {...marcas} />
        </span>
        <span class="shrink-0 tabular-nums">
          {/* Al copiarlo no se pegan el título y su número. */}
          <span class="sr-only"> </span>
          <Trozos trozos={numero} desde={donde + 1} {...marcas} />
        </span>
      </p>
      <Dentro b={b} ruta={ruta} c={c} />
    </>
  );
}

/** Los de antes y los de después de una letra, que se queda fuera. */
function partirEn(
  trozos: readonly TrozoRefluido[],
  donde: number,
): [TrozoRefluido[], TrozoRefluido[]] {
  const antes: TrozoRefluido[] = [];
  const despues: TrozoRefluido[] = [];
  let i = 0;
  for (const x of trozos) {
    const k = donde - i;
    if (k > 0) antes.push({ ...x, texto: x.texto.slice(0, k) });
    if (k < x.texto.length - 1) despues.push({ ...x, texto: x.texto.slice(Math.max(0, k + 1)) });
    i += x.texto.length;
  }
  return [antes, despues];
}

/* ---- Tablas ------------------------------------------------------------------ */

interface Fila {
  ruta: string;
  celdas: BloqueRefluido[];
}

/** Sus filas, vayan sueltas o dentro de su cabecera, su cuerpo o su pie. */
function filasDe(b: BloqueRefluido, ruta: string): Fila[] {
  return (b.bloques ?? []).flatMap((x, i) => {
    const suya = `${ruta}.${i}`;
    if (x.tipo === 'TR') return [{ ruta: suya, celdas: x.bloques ?? [] }];
    return ['THead', 'TBody', 'TFoot'].includes(x.tipo) ? filasDe(x, suya) : [];
  });
}

const DE_LA_TABLA = ['TR', 'THead', 'TBody', 'TFoot'];

/** Una tabla más ancha que la columna se desplaza dentro de su caja. */
function Tabla({ b, ruta, c }: DeBloque) {
  const { ref, antes, queda } = useScrollRestante<HTMLDivElement>();
  const filas = filasDe(b, ruta);
  const ancha = antes || queda;
  // Lo que no es una fila —su título, una nota— va fuera, antes o después según dónde estuviera.
  const primera = (b.bloques ?? []).findIndex((x) => DE_LA_TABLA.includes(x.tipo));
  const sueltos = (antesDe: boolean) =>
    (b.bloques ?? []).map((x, i) =>
      DE_LA_TABLA.includes(x.tipo) || i < primera !== antesDe ? null : (
        <Bloque key={i} b={x} ruta={`${ruta}.${i}`} c={c} />
      ),
    );
  return (
    <div class="my-[0.75em] first:mt-0 last:mb-0" style={letraDe(b)}>
      {sueltos(true)}
      <div
        ref={ref}
        class={cx('sytue-focus-ring overflow-x-auto', !c.rtl && mascaraScrollX(antes, queda))}
        // Con el teclado, solo si hay algo que desplazar.
        {...(ancha ? { tabIndex: 0, role: 'region', 'aria-label': c.t('settings.table') } : {})}
      >
        <table class={cx('border-collapse', b.tam === undefined && 'text-[0.92em]')}>
          <tbody>
            {filas.map((f) => (
              <tr key={f.ruta}>
                {f.celdas.map((x, i) => (
                  <Celda
                    key={i}
                    b={x}
                    ruta={`${f.ruta}.${i}`}
                    c={c}
                    deColumna={f.celdas.every((y) => y.tipo === 'TH')}
                  />
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {sueltos(false)}
    </div>
  );
}

function Celda({ b, ruta, c, deColumna }: DeBloque & { deColumna: boolean }) {
  const comunes = {
    ...((b.filas ?? 1) > 1 ? { rowSpan: b.filas } : {}),
    ...((b.columnas ?? 1) > 1 ? { colSpan: b.columnas } : {}),
    // La palabra más larga cabe: partirla en cada celda no hay quien la lea.
    class:
      'border border-[var(--columna-raya)] px-[0.5em] py-[0.35em] text-start align-top [&_*]:[overflow-wrap:normal]',
  };
  const dentro = <Texto b={b} ruta={ruta} c={c} class={PARRAFO} />;
  return b.tipo === 'TH' ? (
    <th
      {...comunes}
      scope={deColumna ? 'col' : 'row'}
      class={cx(comunes.class, 'bg-[color-mix(in_srgb,currentColor_6%,transparent)] font-semibold')}
    >
      {dentro}
    </th>
  ) : (
    <td {...comunes}>{dentro}</td>
  );
}
