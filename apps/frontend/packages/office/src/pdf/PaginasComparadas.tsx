/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las páginas de los dos documentos, cada una al lado de la suya, con lo que cambia marcado
 * encima. Solo existen las filas que se ven: con cien páginas no se dibujan las cien.
 *
 * Hay un solo desplazamiento para los dos. A lo ancho, cuando las páginas no caben, las columnas
 * se quedan quietas y son las hojas las que se corren, las dos lo mismo: si no, al ampliar se
 * vería un documento o el otro.
 */
import { cx } from '@sytue/ui';
import type { ComponentChildren } from 'preact';
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { rectEnSVG, type Pagina } from './api';
import {
  alturaDe,
  cajaDe,
  enUnaFrase,
  filasEntre,
  LADOS,
  MARCAS,
  medir,
  principal,
  puntoEn,
  type Cambio,
  type Cotejo,
  type FilaComparada,
  type Lado,
  type Punto,
  type Zona,
} from './comparado';
import { CopiaDePagina } from './CopiaDePagina';
import { useDibujosAlVer, type PaginaQueSeVe } from './dibujosAlVer';
import { pixelEnPuntos } from './mapa';
import { useVista, type VistaPdf } from './vista';

/** Por debajo de esto, un documento cada vez. */
const CABEN_DOS = 640;
/** A los lados, y entre las dos columnas. */
const MARGEN = 12;
/** Entre una fila y la siguiente. */
const HUECO = 20;

export interface DocumentoComparado {
  paginas: Pagina[];
  dibujar: (paginas: string, escala: number) => Promise<{ paginas: Record<string, string> }>;
  /** Cómo se llama cada página. */
  nombre: (n: number) => string;
  /** Las que no tienen texto que leer. */
  sinTexto: readonly number[];
}

/** Adónde se va: a un cambio y, si está en dos sitios, a cuál. Otro objeto es otra vez. */
export interface Destino {
  cual: number;
  lado?: Lado | undefined;
}

const pct = (v: number, total: number) => `${(v / total) * 100}%`;

/** A qué altura de la ventana y en qué punto de su columna está el cambio elegido, si se ve. */
function dondeElegida(ventana: HTMLElement, columna: number): [number, number] | null {
  const marca = ventana.querySelector('[data-elegida]');
  if (!marca) return null;
  const r = marca.getBoundingClientRect();
  const y = r.top + r.height / 2 - ventana.getBoundingClientRect().top;
  const x = r.left + r.width / 2 - marca.closest('[data-lado]')!.getBoundingClientRect().left;
  return y > 0 && y < ventana.clientHeight && x > 0 && x < columna ? [y, x] : null;
}

export function PaginasComparadas({
  cotejo,
  documentos,
  abierto,
  oculto,
  actual,
  destino,
  onElegir,
  aumento,
  onAumento,
  lado,
  onLado,
  onUnaColumna,
  nombre,
  t,
}: {
  cotejo: Cotejo;
  documentos: Record<Lado, DocumentoComparado>;
  /** En qué lado está el que se tiene abierto. */
  abierto: Lado;
  /** Los que no dejan ver los filtros. */
  oculto: (c: Cambio) => boolean;
  actual: number;
  destino: Destino | null;
  onElegir: (cual: number) => void;
  /** 1 es que la página ocupa el ancho de su columna. */
  aumento: number;
  onAumento: (nuevo: number) => void;
  /** Con una sola columna, cuál se ve. */
  lado: Lado;
  onLado: (l: Lado) => void;
  onUnaColumna: (una: boolean) => void;
  nombre: string;
  t: DocsT;
}) {
  const papel = useVista()?.papel;
  const ventana = useRef<HTMLDivElement>(null);
  const [caja, setCaja] = useState({ ancho: 0, alto: 0, rem: 16 });
  const [seVen, setSeVen] = useState<readonly [number, number]>([0, 0]);
  const { filas } = cotejo;
  const una = caja.ancho < CABEN_DOS;
  const columna = Math.max(0, una ? caja.ancho - 2 * MARGEN : (caja.ancho - 3 * MARGEN) / 2);
  const rotulo = 1.75 * caja.rem;
  const [pa, pb] = [documentos.a.paginas, documentos.b.paginas];
  const medidas = useMemo(
    () => medir(filas, { a: pa, b: pb }, { ancho: columna * aumento, rotulo, hueco: HUECO }),
    [filas, pa, pb, columna, aumento, rotulo],
  );

  useLayoutEffect(() => {
    const el = ventana.current;
    if (!el) return;
    const alCambiar = () =>
      setCaja({
        ancho: el.clientWidth,
        alto: el.clientHeight,
        rem: parseFloat(getComputedStyle(document.documentElement).fontSize) || 16,
      });
    alCambiar();
    const obs = new ResizeObserver(alCambiar);
    obs.observe(el);
    return () => obs.disconnect();
  }, []);
  useLayoutEffect(() => {
    if (caja.ancho > 0) onUnaColumna(una);
  }, [una, caja.ancho, onUnaColumna]);

  /* --- Qué se ve, y que siga en su sitio al cambiar el tamaño --- */

  /** El punto que no se mueve: a qué altura de la ventana está, y qué parte del ancho. */
  const quieto = useRef<{ punto: Punto; y: number; parteX: number; x: number | undefined }>({
    punto: { fila: 0, delRotulo: 0, puntos: 0 },
    y: 0,
    parteX: 0.5,
    x: undefined,
  });
  /** Lo que ocupa a lo ancho lo que se corre en cada columna. */
  const ancho = columna * Math.max(1, aumento);
  const fijar = useCallback(
    (y?: number, x?: number) => {
      const el = ventana.current;
      if (!el || columna === 0) return;
      // Si no se dice otra cosa, el cambio en que se está mientras se vea: al ampliar no se pierde.
      if (y === undefined) [y, x] = dondeElegida(el, columna) ?? [0];
      const parteX = (el.scrollLeft + (x ?? columna / 2)) / ancho;
      quieto.current = { punto: puntoEn(medidas, el.scrollTop + y), y, parteX, x };
    },
    [medidas, columna, ancho],
  );
  const mirar = useCallback(() => {
    const el = ventana.current;
    if (!el || columna === 0) return;
    el.style.setProperty('--corrido', `${-el.scrollLeft}px`);
    // Media ventana por delante y por detrás, para que al llegar ya esté.
    const [desde, hasta] = [el.scrollTop - caja.alto / 2, el.scrollTop + caja.alto * 1.5];
    const [ini, fin] = filasEntre(medidas, desde, hasta);
    setSeVen((v) => (v[0] === ini && v[1] === fin ? v : [ini, fin]));
  }, [medidas, columna, caja.alto]);
  useLayoutEffect(() => {
    const el = ventana.current;
    if (!el || columna === 0) return;
    const q = quieto.current;
    el.scrollTop = alturaDe(medidas, q.punto) - q.y;
    el.scrollLeft = q.parteX * ancho - (q.x ?? columna / 2);
    mirar();
  }, [medidas, columna, ancho, mirar]);

  /* --- Ir a un cambio --- */

  const llevar = useCallback(
    ({ cual, lado: pedido }: Destino) => {
      const el = ventana.current;
      const c = cotejo.cambios[cual];
      if (!el || !c) return;
      const l = pedido ?? principal(c);
      const fila = c.filas[l];
      if (fila === undefined) return;
      onLado(l);
      const escala = medidas.escalas[fila]!;
      const paginas = { a: pa, b: pb };
      // Lo que se ve de él en esa fila, en los dos lados.
      const cajas = LADOS.flatMap((k) => {
        const suya = filas[fila]?.[k];
        const zonas = (c[k].sitios ?? []).filter((s) => s.pagina === suya).flatMap((s) => s.zonas);
        const p = paginas[k][(suya ?? 0) - 1];
        const donde = p && cajaDe(p, zonas);
        return donde && (!una || k === l) ? [{ k, p, ...donde }] : [];
      });
      const cima = medidas.cimas[fila]!;
      if (cajas.length === 0) {
        el.scrollTop = cima;
        return;
      }
      const suya = cajas.find((x) => x.k === l) ?? cajas[0]!;
      const arriba = Math.min(...cajas.map((x) => x.y)) * escala + cima + rotulo;
      const abajo = Math.max(...cajas.map((x) => x.y + x.alto)) * escala + cima + rotulo;
      if (arriba < el.scrollTop + rotulo || abajo > el.scrollTop + caja.alto - rotulo) {
        const cabe = abajo - arriba < caja.alto - 2 * rotulo;
        el.scrollTop = cabe
          ? (arriba + abajo - caja.alto) / 2
          : suya.y * escala + cima + rotulo - caja.alto / 5;
      }
      const sangria = Math.max(0, (ancho - suya.p.ancho * escala) / 2);
      const izquierda = sangria + suya.x * escala;
      const derecha = izquierda + suya.ancho * escala;
      if (izquierda < el.scrollLeft || derecha > el.scrollLeft + columna) {
        el.scrollLeft = Math.min(izquierda - MARGEN, (izquierda + derecha - columna) / 2);
      }
    },
    [cotejo, medidas, filas, pa, pb, una, caja.alto, rotulo, columna, ancho, onLado],
  );
  const ido = useRef<Destino | null>(null);
  useLayoutEffect(() => {
    if (columna === 0 || !destino || ido.current === destino) return;
    ido.current = destino;
    llevar(destino);
    fijar();
    mirar();
  }, [destino, columna, llevar, fijar, mirar]);

  /* --- Los dibujos --- */

  const [ini, fin] = seVen;
  const pedidas = useMemo(() => {
    const de = (l: Lado): PaginaQueSeVe[] =>
      una && l !== lado
        ? []
        : filas.slice(ini, fin).flatMap((f, i) => {
            const zoom = (medidas.escalas[ini + i] ?? 1) * (window.devicePixelRatio || 1);
            return f[l] ? [{ numero: f[l], zoom }] : [];
          });
    return { a: de('a'), b: de('b') };
  }, [filas, ini, fin, una, lado, medidas]);
  // Van con su documento: al cambiarlos de lado no se vuelven a pedir.
  const elOtro = abierto === 'a' ? 'b' : 'a';
  const delAbierto = useDibujosAlVer(documentos[abierto].dibujar, pedidas[abierto]);
  const delOtro = useDibujosAlVer(documentos[elOtro].dibujar, pedidas[elOtro]);
  const dibujos = { a: delAbierto, b: delAbierto, [elOtro]: delOtro };

  // Al ampliar con la rueda, el navegador ampliaría también la interfaz: hace falta poder pararlo.
  const conRueda = useRef<(e: WheelEvent) => void>(() => undefined);
  useLayoutEffect(() => {
    conRueda.current = (e) => {
      if (!(e.ctrlKey || e.metaKey) || e.deltaY === 0) return;
      e.preventDefault();
      const r = ventana.current!.getBoundingClientRect();
      const x = e.clientX - r.left - MARGEN;
      fijar(e.clientY - r.top, x > columna ? x - columna - MARGEN : x);
      // El panel táctil manda decenas de giros pequeños por gesto, y una rueda uno grande.
      onAumento(aumento * Math.min(1.25, Math.max(0.8, Math.exp(-e.deltaY / 200))));
    };
  });
  useEffect(() => {
    const el = ventana.current;
    const alGirar = (e: WheelEvent) => conRueda.current(e);
    el?.addEventListener('wheel', alGirar, { passive: false });
    return () => el?.removeEventListener('wheel', alGirar);
  }, []);

  const lados = una ? [lado] : LADOS;
  return (
    <div
      ref={ventana}
      onScroll={() => {
        fijar();
        mirar();
      }}
      role="region"
      aria-label={nombre}
      // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- lo que se desplaza se alcanza con el teclado
      tabIndex={0}
      data-sin-tactil
      class="sytue-focus-ring-inner bg-bg-subtle relative min-h-0 min-w-0 flex-1 overflow-auto"
    >
      <div
        style={{
          width: `${caja.ancho + ancho - columna}px`,
          height: `${medidas.cimas.at(-1)! + HUECO}px`,
        }}
      >
        <div class="sticky left-0 h-full" style={{ width: `${caja.ancho}px` }}>
          {columna > 0 &&
            filas.slice(ini, fin).map((f, i) => {
              const fila = ini + i;
              const escala = medidas.escalas[fila]!;
              const alto = medidas.cimas[fila + 1]! - medidas.cimas[fila]! - HUECO;
              return (
                <div
                  key={fila}
                  data-fila={fila}
                  class="absolute grid"
                  style={{
                    top: `${medidas.cimas[fila]}px`,
                    left: `${MARGEN}px`,
                    height: `${alto}px`,
                    gridTemplateColumns: lados.map(() => `${columna}px`).join(' '),
                    columnGap: `${MARGEN}px`,
                  }}
                >
                  {lados.map((l) => (
                    <div key={l} data-lado={l} class="flex min-w-0 flex-col overflow-clip">
                      <Celda
                        lado={l}
                        fila={f}
                        documento={documentos[l]}
                        svg={dibujos[l].svgs[f[l] ?? 0]}
                        onReintentar={dibujos[l].reintentar}
                        escala={escala}
                        ancho={ancho}
                        rotulo={rotulo}
                        papel={papel}
                        t={t}
                      >
                        {(cotejo.enPagina[l].get(f[l] ?? 0) ?? []).map(({ cual, zonas }) => {
                          const c = cotejo.cambios[cual]!;
                          return oculto(c)
                            ? null
                            : zonas.map((z, k) => (
                                <Marca
                                  key={`${cual}.${k}`}
                                  c={c}
                                  pagina={documentos[l].paginas[f[l]! - 1]!}
                                  zona={z}
                                  elegida={cual === actual}
                                  onElegir={() => onElegir(cual)}
                                  t={t}
                                />
                              ));
                        })}
                      </Celda>
                    </div>
                  ))}
                </div>
              );
            })}
        </div>
      </div>
    </div>
  );
}

/** Una página con su nombre encima, o por qué ahí no hay ninguna. */
function Celda({
  lado,
  fila,
  documento,
  svg,
  onReintentar,
  escala,
  ancho,
  rotulo,
  papel,
  children,
  t,
}: {
  lado: Lado;
  fila: FilaComparada;
  documento: DocumentoComparado;
  svg: string | undefined;
  onReintentar: (n: number) => void;
  escala: number;
  ancho: number;
  rotulo: number;
  papel: VistaPdf['papel'] | undefined;
  children: ComponentChildren;
  t: DocsT;
}) {
  const n = fila[lado];
  const p = documento.paginas[(n ?? 0) - 1];
  if (!n || !p) {
    return (
      <div
        style={{ marginTop: `${rotulo}px` }}
        class="border-border-strong text-text-muted flex-1 rounded-sm border border-dashed text-center text-xs"
      >
        <p class="sticky top-0 px-4 py-8">
          {t(fila.nueva ? 'pdf.compare.pageMissing' : 'pdf.compare.pageLonger')}
        </p>
      </div>
    );
  }
  const soloEsta =
    fila.nueva && t(lado === 'a' ? 'pdf.compare.pageRemoved' : 'pdf.compare.pageAdded');
  return (
    <>
      <p
        style={{ height: `${rotulo}px` }}
        class="text-text-muted flex shrink-0 items-center gap-2 truncate text-xs"
      >
        <span class="shrink-0 tabular-nums">{t('pdf.page.n', { n: documento.nombre(n) })}</span>
        {soloEsta && (
          <span
            class={cx('truncate font-medium', MARCAS[lado === 'a' ? 'quitado' : 'anadido'].clase)}
          >
            {soloEsta}
          </span>
        )}
        {documento.sinTexto.includes(n) && (
          <span class="text-warning-text truncate">{t('pdf.compare.noText')}</span>
        )}
      </p>
      <div style={{ width: `${ancho}px`, transform: 'translateX(var(--corrido, 0px))' }}>
        <div
          data-pagina={n}
          class="border-border relative mx-auto border bg-white text-sm text-black shadow-sm"
          style={{
            ...pixelEnPuntos(escala, window.devicePixelRatio || 1),
            width: `${p.ancho * escala}px`,
            height: `${p.alto * escala}px`,
            ...papel?.hoja,
          }}
        >
          {svg ? (
            <div class="absolute inset-0" style={papel?.dibujo}>
              <CopiaDePagina sitio={`comparado-${lado}`} svg={svg} />
            </div>
          ) : (
            <div
              class="flex h-full flex-col items-center justify-center gap-2 text-center text-xs"
              // Sobre el papel, que no va con el tema.
              style={{ color: '#5b6472' }}
            >
              {t(svg === '' ? 'pdf.page.failed' : 'pdf.page.loading')}
              {svg === '' && (
                <button
                  type="button"
                  onClick={() => onReintentar(n)}
                  class="sytue-focus-ring min-h-[24px] rounded-sm underline pointer-coarse:min-h-[max(44px,2.75rem)]"
                >
                  {t('pdf.retry')}
                </button>
              )}
            </div>
          )}
          {children}
        </div>
      </div>
    </>
  );
}

const raya = (color: string, hacia: string) =>
  `linear-gradient(${hacia}, transparent calc(50% - 1px), ${color} calc(50% - 1px), ${color} calc(50% + 1px), transparent calc(50% + 1px))`;

/** Lo que cambia, sobre la página. La lista es la que se recorre con el teclado. */
function Marca({
  c,
  pagina,
  zona,
  elegida,
  onElegir,
  t,
}: {
  c: Cambio;
  pagina: Pagina;
  zona: Zona;
  elegida: boolean;
  onElegir: () => void;
  t: DocsT;
}) {
  const { color, raya: como } = MARCAS[c.hace];
  const r = rectEnSVG(pagina, zona);
  const tachado = como === 'tachado';
  const deTexto = c.tipo === 'texto';
  const borde = `2px ${tachado ? 'solid' : como} ${color}`;
  const estilo =
    r.ancho === 0 || r.alto === 0
      ? // Por donde iría: una raya, con algo de sitio alrededor para atinar.
        {
          minWidth: '2px',
          minHeight: '2px',
          padding: '5px',
          margin: '-6px',
          backgroundColor: color,
          backgroundClip: 'content-box',
        }
      : {
          backgroundColor: `${color}${elegida ? '55' : '2e'}`,
          ...(tachado
            ? { backgroundImage: raya(color, deTexto ? 'to bottom' : 'to top right') }
            : {}),
          ...(deTexto
            ? tachado
              ? {}
              : { borderBottom: borde }
            : { border: borde, margin: '-2px' }),
        };
  return (
    <button
      type="button"
      tabIndex={-1}
      data-marca={c.hace}
      data-elegida={elegida ? '' : undefined}
      aria-label={enUnaFrase(c, t)}
      onClick={onElegir}
      class="absolute block cursor-pointer"
      style={{
        left: pct(r.x, pagina.ancho),
        top: pct(r.y, pagina.alto),
        width: pct(r.ancho, pagina.ancho),
        height: pct(r.alto, pagina.alto),
        // Las rayas, por fuera: lo marcado se tiene que poder leer.
        boxSizing: 'content-box',
        ...estilo,
        ...(elegida ? { outline: `2px solid ${color}`, zIndex: 1 } : {}),
      }}
    />
  );
}
