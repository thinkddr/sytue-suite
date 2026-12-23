/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Leer en una columna»: el documento como texto seguido, al ancho que haya y con la letra del
 * tamaño que se quiera. Va en el mismo contenedor que las hojas, con un `data-pagina` por página
 * como ellas. Solo están montadas las que hay cerca de lo que se ve; las demás son un hueco con su
 * alto, o el que se les calcula.
 *
 * Por dónde se va es qué pieza es lo primero que se ve, y no a qué altura cae, que cambia con la
 * letra, con el ancho y con cada página que llega: tras cada cambio se vuelve a poner ahí.
 */
import type { RefObject } from 'preact';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import { Button, cx, Dropdown, Icon, MenuItem, useUltimo, type PuntoDeMenu } from '@sytue/ui';
import type { DocsT } from '../i18n';
import { rectEnSVG, type Contenido, type Pagina } from './api';
import type { FuentePdf } from './fuente';
import { svgComoURL } from './imagenes';
import {
  altoEstimado,
  esEscaneo,
  estaEnLaPagina,
  franjaDe,
  juntarLaPalabra,
  lasQueFaltan,
  marcasDe,
  paginaDibujada,
  piezaDeLaZona,
  piezaEnLaFranja,
  piezasDe,
  PIXELES_POR_PUNTO,
  sitioDe,
  type BloqueRefluido,
  type Caja,
  type Franja,
  type PaginaRefluida,
} from './columna';
import { Bloques, type EnColumna } from './RefluidoBloques';
import { useNombreDePagina } from './rotulos';
import { TrozoDePagina } from './TrozoDePagina';
import type { VistaPdf } from './vista';

/** Los márgenes de la columna, y lo que se deja encima de lo que se va a mirar. */
const MARGEN = 20;
const AIRE_AL_SALTAR = 24;
/** Las que se piden a la vez. */
const TANDAS = 2;

/** Lo primero que se lee. */
interface Punto {
  pagina: number;
  /** La pieza. Sin ella es una altura de la página. */
  ruta?: string;
  /** Qué parte de la pieza, o de la página, queda por encima. */
  parte: number;
  /** Los píxeles que se dejan encima. */
  aire: number;
  /** Dónde está eso en la página dibujada. Si no se dice, en su principio. */
  sitio?: Omit<EnLaPagina, 'pagina'> | undefined;
  /** Lo que se veía de la página dibujada: se sabrá qué pieza es cuando se lea. */
  franja?: Franja | undefined;
  /** Se quiere ver lo hallado, en cuanto se sepa dónde cae. */
  hallazgo?: boolean;
}

/** Un sitio de la página dibujada. */
interface EnLaPagina {
  pagina: number;
  caja?: Caja | undefined;
  parte: number;
}

type Leidas = ReadonlyMap<number, PaginaRefluida>;
const NINGUNA: Leidas = new Map();

const principioDe = (pagina: number): Punto => ({ pagina, parte: 0, aire: MARGEN });

export interface Columna {
  puesta: boolean;
  scrollRef: RefObject<HTMLDivElement | null>;
  punto: RefObject<Punto>;
  leidas: Leidas;
  pedir: (a: number, b: number) => void;
  /** Quien lee se ha movido: al salir ya no se vuelve a donde se entró. */
  movida: () => void;
  irA: (n: number) => void;
  /** Vuelve a la página: a ese sitio o, sin él, a lo que se estaba leyendo. */
  dejar: (sitio?: EnLaPagina) => void;
  /** Lo mismo, y lo dice, para lo que se hace sobre ella. Sin columna puesta, nada. */
  aLaPagina: (sitio?: EnLaPagina) => void;
}

export function useColumna({
  t,
  vista,
  contenido,
  fuente,
  clave,
  scrollRef,
  paginaActual,
  onPagina,
  onEntrar,
  onAviso,
}: {
  t: DocsT;
  vista: VistaPdf;
  contenido: Contenido | null;
  fuente: FuentePdf;
  clave: string;
  scrollRef: RefObject<HTMLDivElement | null>;
  paginaActual: number;
  onPagina: (n: number) => void;
  /** Suelta lo que se hiciera sobre la página. */
  onEntrar: () => void;
  onAviso: (mensaje: string) => void;
}): Columna {
  const puesta = vista.columna;
  const punto = useRef<Punto>(principioDe(paginaActual));
  /** Dónde estaba la página al entrar: sin haberse movido, se vuelve ahí mismo. */
  const entrada = useRef<{ top: number; left: number } | null>(null);
  const salida = useRef<EnLaPagina | { top: number; left: number } | null>(null);
  const [, repintar] = useState(0);

  // Lo leído es de un documento: con otro no vale, y lo que llegue del de antes, tampoco.
  const [hay, setHay] = useState<{ de: Contenido | null; leidas: Leidas }>({
    de: null,
    leidas: NINGUNA,
  });
  const leidas = hay.de === contenido ? hay.leidas : NINGUNA;
  const pidiendo = useRef<{ de: Contenido | null; paginas: Set<number>; tandas: number }>({
    de: null,
    paginas: new Set(),
    tandas: 0,
  });
  const pedir = (a: number, b: number): void => {
    if (!contenido) return;
    if (pidiendo.current.de !== contenido) {
      pidiendo.current = { de: contenido, paginas: new Set(), tandas: 0 };
    }
    const p = pidiendo.current;
    if (p.tandas >= TANDAS) return;
    const faltan = lasQueFaltan(
      a,
      b,
      contenido.paginas.length,
      (n) => leidas.has(n) || p.paginas.has(n),
    );
    if (faltan.length === 0) return;
    faltan.forEach((n) => p.paginas.add(n));
    p.tandas++;
    void fuente
      .refluido(faltan.join(','), clave || undefined)
      .then(
        (r) => r.paginas ?? [],
        () => [],
      )
      .then((paginas) => {
        p.tandas--;
        setHay((antes) => {
          const m = new Map(antes.de === contenido ? antes.leidas : NINGUNA);
          for (const x of paginas) m.set(x.pagina + 1, x);
          // La que no llega se enseña dibujada.
          for (const n of faltan) {
            const suya = contenido.paginas[n - 1];
            if (!m.has(n) && suya) m.set(n, { ...paginaDibujada(suya), fallida: true });
          }
          for (const n of new Set(faltan.flatMap((x) => [x - 1, x]))) {
            const [una, otra] = [m.get(n), m.get(n + 1)];
            const juntas = una && otra && juntarLaPalabra(una, otra);
            if (juntas) m.set(n, juntas[0]).set(n + 1, juntas[1]);
          }
          return pidiendo.current === p ? { de: contenido, leidas: m } : antes;
        });
      });
  };

  const entrar = () => {
    const cont = scrollRef.current;
    if (!cont || !contenido) return;
    // Las que no se pudieron leer se vuelven a intentar: quizá era la red.
    for (const [n, x] of leidas) if (x.fallida) pidiendo.current.paginas.delete(n);
    setHay((v) => ({ ...v, leidas: new Map([...v.leidas].filter(([, x]) => !x.fallida)) }));
    punto.current = loQueSeVe(cont, contenido.paginas, paginaActual, vista.giro);
    entrada.current = vista.giro === 0 ? { top: cont.scrollTop, left: cont.scrollLeft } : null;
    onEntrar();
    vista.setBajada(null);
    vista.setGiro(0);
    vista.setColumna(true);
  };
  const dejar = (sitio?: EnLaPagina) => {
    if (!puesta) return;
    const { pagina, sitio: leyendo } = punto.current;
    salida.current = sitio ?? entrada.current ?? { parte: 0, ...leyendo, pagina };
    vista.setBajada(null);
    vista.setColumna(false);
  };
  vista.acciones.current.columna = () => (puesta ? dejar() : entrar());

  // Con las hojas ya puestas, y antes de que se vean.
  useLayoutEffect(() => {
    const cont = scrollRef.current;
    const s = salida.current;
    salida.current = null;
    if (puesta || !cont || !s || !contenido) return;
    // Lo que se ha pulsado se ha ido con la columna: el teclado sigue en el documento.
    if (document.activeElement === document.body) cont.focus({ preventScroll: true });
    if ('top' in s) cont.scrollTo(s);
    else {
      const n = Math.min(s.pagina, contenido.paginas.length);
      verEnLaHoja(cont, contenido.paginas[n - 1], s);
      onPagina(n);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al salir
  }, [puesta]);

  return {
    puesta,
    scrollRef,
    punto,
    leidas,
    pedir,
    movida: () => {
      entrada.current = null;
    },
    irA: (n) => {
      entrada.current = null;
      punto.current = principioDe(n);
      repintar((v) => v + 1);
    },
    dejar,
    aLaPagina: (sitio) => {
      if (!puesta) return;
      dejar(sitio);
      onAviso(t('pdf.view.reflow.leave'));
    },
  };
}

/** La hoja de una página dentro de lo que se desplaza, y cuántos píxeles son un punto en ella. */
function hojaDe(cont: HTMLElement, p: Pagina): { caja: DOMRect; escala: number } | null {
  const hoja = cont.querySelector(`[data-pagina="${p.numero}"]`)?.firstElementChild;
  const caja = hoja?.getBoundingClientRect();
  return caja && caja.height > 0 ? { caja, escala: caja.height / p.alto } : null;
}

/** Lo que asoma de la primera página que se ve casi entera, o de la que se mira; si se ve su
 *  principio, desde él. */
function loQueSeVe(
  cont: HTMLElement,
  paginas: readonly Pagina[],
  actual: number,
  giro: number,
): Punto {
  const { top } = cont.getBoundingClientRect();
  const entera = paginas.slice(0, actual).find((x) => {
    const caja = hojaDe(cont, x)?.caja;
    return caja && caja.top + caja.height / 2 > top;
  });
  const p = entera ?? paginas[actual - 1];
  const punto = principioDe(p?.numero ?? 1);
  const hoja = p && giro === 0 ? hojaDe(cont, p) : null;
  if (!p || !hoja) return punto;
  const desde = (top - hoja.caja.top) / hoja.escala;
  if (desde <= 0) return punto;
  return {
    ...punto,
    parte: desde / p.alto,
    aire: 0,
    franja: { desde, hasta: desde + cont.clientHeight / hoja.escala },
  };
}

/** Con la hoja centrada, y corrida solo si no se vería entero lo que se busca. */
export function verEnLaHoja(cont: HTMLElement, p: Pagina | undefined, s: EnLaPagina): void {
  const hoja = p && hojaDe(cont, p);
  if (!p || !hoja) return;
  const marco = cont.getBoundingClientRect();
  const arriba = cont.scrollTop + hoja.caja.top - marco.top;
  const izquierda = cont.scrollLeft + hoja.caja.left - marco.left;
  const centrada = Math.max(0, izquierda + (hoja.caja.width - cont.clientWidth) / 2);
  if (!s.caja) return cont.scrollTo({ top: arriba - 12, left: centrada });
  const c = rectEnSVG(p, s.caja);
  const [x0, x1] = [izquierda + c.x * hoja.escala, izquierda + (c.x + c.ancho) * hoja.escala];
  const cabe = x0 >= centrada && x1 <= centrada + cont.clientWidth;
  cont.scrollTo({
    top: arriba + (c.y + s.parte * c.alto) * hoja.escala - (s.parte === 0 ? AIRE_AL_SALTAR : 0),
    left: cabe ? centrada : x0 - AIRE_AL_SALTAR,
  });
}

/* ------------------------------------------------------------------------------ */

export interface RefluidoProps {
  t: DocsT;
  vista: VistaPdf;
  columna: Columna;
  contenido: Contenido;
  svgs: Record<number, string>;
  /** Pide el dibujo de una página, para sus figuras. */
  onDibujar: (n: number) => void;
  /** La que se está leyendo. */
  onPagina: (n: number) => void;
  onIrA: (n: number) => void;
  /** Sacar el texto de un escaneo, si aquí se puede. */
  onReconocer?: (() => void) | undefined;
}

export function Refluido(props: RefluidoProps) {
  const { t, vista, columna, contenido, svgs } = props;
  const { scrollRef, punto, leidas } = columna;
  const { letra, hallazgos } = vista;
  const total = contenido.paginas.length;
  const nombre = useNombreDePagina();
  const raiz = useRef<HTMLDivElement>(null);
  const [montadas, setMontadas] = useState<readonly number[]>([]);
  const [ancho, setAncho] = useState(0);
  const [menu, setMenu] = useState<{
    en: PuntoDeMenu;
    pagina: number;
    bloque: BloqueRefluido;
    texto: string;
  } | null>(null);
  /** Lo que miden las que se han visto, con esta letra y a este ancho. */
  // eslint-disable-next-line react-hooks/exhaustive-deps -- cambian con ellos
  const altos = useMemo(() => new Map<number, number>(), [letra, ancho, contenido]);
  /** Dónde se dejó la última vez: el desplazamiento que llega de ahí no es de quien lee. */
  const puesto = useRef(-1);

  const seccion = (n: number) => raiz.current?.children[n - 1] as HTMLElement | undefined;
  /** A qué altura de lo que se desplaza empieza algo. */
  const arriba = (el: Element): number => {
    const cont = scrollRef.current!;
    return el.getBoundingClientRect().top - cont.getBoundingClientRect().top + cont.scrollTop;
  };

  /** Pasa a una pieza lo que se dijo por su sitio en la página, si ya se ha leído. */
  const resolver = () => {
    const a = punto.current;
    const leida = leidas.get(a.pagina);
    const p = contenido.paginas[a.pagina - 1];
    if (!leida || !p) return;
    if (a.hallazgo) {
      const cont = scrollRef.current!;
      const marca = seccion(a.pagina)?.querySelector('[data-hallazgo="actual"]');
      if (!marca && !montadas.includes(a.pagina)) return;
      const h = hallazgos.lista[hallazgos.cual];
      const pieza = h && piezaDeLaZona(piezasDe(leida.bloques), h);
      const el =
        marca ?? (pieza && seccion(a.pagina)?.querySelector(`[data-pieza="${pieza.ruta}"]`));
      if (!el) punto.current = principioDe(a.pagina);
      else {
        const { top, height } = el.getBoundingClientRect();
        const y = top - cont.getBoundingClientRect().top;
        el.scrollIntoView?.({ block: 'nearest', inline: 'nearest', behavior: 'auto' });
        // Si ya se veía, no se mueve nada.
        const seVe = y >= AIRE_AL_SALTAR && y + height <= cont.clientHeight - AIRE_AL_SALTAR;
        punto.current = anclar(arriba(el) - (seVe ? y : cont.clientHeight / 3)) ?? a;
      }
    } else if (a.franja) {
      const piezas = piezasDe(leida.bloques);
      // La que se leía, si sigue ahí: a su altura puede haber otra al lado.
      const caja = a.sitio?.caja?.join();
      const suya = caja ? piezas.find((x) => x.bloque.caja.join() === caja) : undefined;
      const x = suya
        ? { pieza: suya, parte: a.sitio!.parte }
        : piezaEnLaFranja(p, piezas, a.franja);
      punto.current = {
        ...a,
        franja: undefined,
        sitio: undefined,
        ...(x && {
          ruta: x.pieza.ruta,
          parte: x.parte,
          aire: suya ? a.aire : x.parte === 0 ? 12 * letra : 0,
          sitio: { caja: x.pieza.bloque.caja, parte: x.parte },
        }),
      };
    }
  };

  /** Lo primero que se ve si lo de arriba está a esa altura. */
  const anclar = (y: number): Punto | null => {
    let n = Math.min(punto.current.pagina, total);
    while (n < total && seccion(n + 1)!.offsetTop <= y) n++;
    while (n > 1 && seccion(n)!.offsetTop > y) n--;
    const s = seccion(n);
    if (!s) return null;
    for (const el of s.querySelectorAll<HTMLElement>('[data-pieza]')) {
      const { height } = el.getBoundingClientRect();
      const en = arriba(el);
      if (height <= 0 || en + height <= y + 0.5) continue;
      const ruta = el.dataset.pieza!;
      const parte = Math.max(0, y - en) / height;
      const aire = Math.max(0, en - y);
      const sitio = sitioDe(piezasDe(leidas.get(n)?.bloques ?? null), ruta, parte, aire);
      return { pagina: n, ruta, parte, aire, sitio };
    }
    // Por debajo de lo último de una página, lo que viene es la siguiente.
    const siguiente = leidas.has(n) && seccion(n + 1);
    if (siguiente && n < total) return { pagina: n + 1, parte: 0, aire: siguiente.offsetTop - y };
    return { pagina: n, parte: (y - s.offsetTop) / Math.max(s.offsetHeight, 1), aire: 0 };
  };

  /** A qué altura cae un punto. */
  const alturaDe = (a: Punto): number | null => {
    const s = seccion(a.pagina);
    if (!s) return null;
    const el = a.ruta && s.querySelector(`[data-pieza="${a.ruta}"]`);
    return el
      ? arriba(el) + a.parte * el.getBoundingClientRect().height - a.aire
      : s.offsetTop + a.parte * s.offsetHeight - a.aire;
  };

  /** Pone cada página con el alto que tiene, sin que se mueva lo que se está leyendo, monta las
   *  que hay cerca y pide las que faltan. */
  const colocar = () => {
    const cont = scrollRef.current;
    if (!cont || !raiz.current) return;
    for (const n of montadas) {
      const s = leidas.has(n) && seccion(n);
      if (s && s.offsetHeight > 0) altos.set(n, s.offsetHeight);
    }
    const estimado = altoEstimado(altos.values(), Math.min(cont.clientWidth, 36 * 16 * letra));
    raiz.current.style.setProperty('--alto-estimado', `${Math.round(estimado)}px`);
    if (punto.current.pagina > total) punto.current = principioDe(total);
    resolver();
    const y = alturaDe(punto.current);
    if (y !== null && Math.abs(y - cont.scrollTop) >= 1) cont.scrollTop = y;
    puesto.current = cont.scrollTop;

    const ve = cont.clientHeight;
    const asoma = (n: number, pantallas: number): boolean => {
      const s = seccion(n)!;
      const desde = s.offsetTop - cont.scrollTop;
      return desde < (1 + pantallas) * ve && desde + s.offsetHeight > -pantallas * ve;
    };
    const cerca = new Set(deLaSeleccion(raiz.current).filter((n) => leidas.has(n)));
    let [a, b] = [punto.current.pagina, punto.current.pagina];
    for (let n = a; n <= total && asoma(n, 2); n++) {
      if (asoma(n, 0)) b = n;
      // Una vez montada, no se quita hasta que se aleja algo más.
      if (asoma(n, 1) || montadas.includes(n)) cerca.add(n);
    }
    for (let n = a - 1; n >= 1 && asoma(n, 2); n--) {
      if (asoma(n, 0)) a = n;
      if (asoma(n, 1) || montadas.includes(n)) cerca.add(n);
    }
    cerca.add(punto.current.pagina);
    const ahora = [...cerca].toSorted((x, z) => x - z);
    if (ahora.join() !== montadas.join()) setMontadas(ahora);
    columna.pedir(a, b);
  };

  /* --- Cuándo se coloca -------------------------------------------------------- */

  // Lo hallado manda sobre a dónde se iba: el buscador lleva antes a su página.
  const vistos = useRef(hallazgos);
  // El documento ha cambiado: lo que se leía, por su sitio en la página.
  const documento = useRef(contenido);
  useLayoutEffect(() => {
    if (documento.current !== contenido) {
      documento.current = contenido;
      const { pagina, ruta, parte, aire, sitio } = punto.current;
      const p = contenido.paginas[pagina - 1];
      if (p && sitio?.caja) {
        const franja = franjaDe(p, sitio.caja, sitio.parte);
        punto.current = { pagina, parte: franja.desde / p.alto, aire, franja, sitio };
      } else punto.current = ruta ? principioDe(pagina) : { pagina, parte, aire: 0 };
    }
    if (vistos.current !== hallazgos) {
      vistos.current = hallazgos;
      const h = hallazgos.lista[hallazgos.cual];
      if (h && h.pagina >= 0 && !hallazgos.quieto) {
        columna.movida();
        punto.current = { ...principioDe(h.pagina + 1), hallazgo: true };
      }
    }
    colocar();
  });

  const colocarYa = useUltimo(colocar);
  const movida = useUltimo(columna.movida);
  const alDesplazar = useUltimo(() => {
    const cont = scrollRef.current!;
    if (Math.abs(cont.scrollTop - puesto.current) < 1) return;
    columna.movida();
    punto.current = anclar(cont.scrollTop) ?? punto.current;
    colocar();
    // La de arriba y, al final del documento, la última.
    const alFinal = cont.scrollTop + cont.clientHeight >= cont.scrollHeight - 1;
    const enCurso = anclar(cont.scrollTop + AIRE_AL_SALTAR)?.pagina ?? punto.current.pagina;
    props.onPagina(alFinal ? total : enCurso);
  });
  useLayoutEffect(() => {
    const cont = scrollRef.current;
    if (!cont) return;
    const mover = () => alDesplazar.current();
    cont.addEventListener('scroll', mover, { passive: true });
    const alEntrar = cont.clientWidth;
    const medidas = new ResizeObserver(() => {
      // Con otro ancho las hojas miden otra cosa: donde estaban ya no es el mismo sitio.
      if (cont.clientWidth !== alEntrar) movida.current();
      setAncho(cont.clientWidth);
      colocarYa.current();
    });
    medidas.observe(cont);
    return () => {
      cont.removeEventListener('scroll', mover);
      medidas.disconnect();
    };
  }, [scrollRef, alDesplazar, colocarYa, movida]);

  /* --- Lo que se ve -------------------------------------------------------------- */

  const verEnLaPagina = (pagina: number, caja: Caja) => columna.dejar({ pagina, caja, parte: 0 });

  /** El menú de una pieza, con el ratón. Lo seleccionado, un enlace y el dedo tienen el suyo. */
  const abrirMenu = (e: MouseEvent) => {
    const el = (e.target as Element).closest<HTMLElement>('[data-pieza]');
    const n = Number(el?.closest<HTMLElement>('[data-pagina]')?.dataset.pagina);
    const conRaton = (e as PointerEvent).pointerType !== 'touch';
    if (!el || !conRaton || (e.target as Element).closest('a')) return;
    if (document.getSelection()?.isCollapsed === false) return;
    const bloque = piezasDe(leidas.get(n)?.bloques ?? null).find(
      (x) => x.ruta === el.dataset.pieza,
    )?.bloque;
    if (!bloque) return;
    e.preventDefault();
    const texto = [bloque.rotulo, el.innerText].filter(Boolean).join(' ').trim();
    setMenu({ en: { x: e.clientX, y: e.clientY }, pagina: n, bloque, texto });
  };

  return (
    // eslint-disable-next-line jsx-a11y/no-static-element-interactions -- el menú repite lo que hacen el botón de la cinta y Ctrl+C
    <div
      ref={raiz}
      data-columna
      class="mx-auto leading-[1.55] [overflow-anchor:none]"
      style={{
        '--letra': `calc(1rem * ${letra})`,
        fontSize: 'var(--letra)',
        width: `min(100% - ${2 * MARGEN}px, 36em)`,
        paddingBlock: `${MARGEN}px`,
      }}
      onContextMenu={abrirMenu}
    >
      {contenido.paginas.map((p) => {
        const n = p.numero;
        const montada = montadas.includes(n);
        const leida = montada ? leidas.get(n) : undefined;
        const alto = altos.get(n);
        return (
          <div
            key={n}
            data-pagina={n}
            dir={leida?.rtl ? 'rtl' : 'ltr'}
            class="pb-[1.5em]"
            style={leida ? {} : { height: alto ? `${alto}px` : 'var(--alto-estimado)' }}
          >
            {montada && n > 1 && (
              <p
                dir="auto"
                class="mb-[1.5em] border-t border-[var(--columna-raya)] pt-[0.4em] text-[0.8em] text-[var(--columna-suave)]"
              >
                {t('pdf.page.n', { n: nombre(n) })}
              </p>
            )}
            {leida ? (
              <PaginaEnColumna
                {...props}
                pagina={p}
                leida={leida}
                svg={svgs[n]}
                nombre={nombre}
                verEnLaPagina={verEnLaPagina}
              />
            ) : (
              montada && (
                <p class="text-[0.8em] text-[var(--columna-suave)]">{t('pdf.page.loading')}</p>
              )
            )}
          </div>
        );
      })}
      <Dropdown
        label={t('pdf.view.reflow')}
        abiertoEn={menu ? menu.en : null}
        onCerrar={() => setMenu(null)}
      >
        {(close) =>
          menu && (
            <>
              {menu.texto !== '' && (
                <MenuItem
                  icon={<Icon name="copies" size={16} />}
                  onClick={() => {
                    void navigator.clipboard.writeText(menu.texto);
                    close();
                  }}
                >
                  {t('cmd.copy')}
                </MenuItem>
              )}
              {estaEnLaPagina(menu.bloque) && (
                <MenuItem
                  icon={<Icon name="search" size={16} />}
                  onClick={() => {
                    close();
                    verEnLaPagina(menu.pagina, menu.bloque.caja);
                  }}
                >
                  {t('pdf.view.reflow.onPage')}
                </MenuItem>
              )}
            </>
          )
        }
      </Dropdown>
    </div>
  );
}

/** Las páginas por las que pasa la selección, y la que tiene el teclado: si se quitaran, se
 *  perderían con ellas. */
function deLaSeleccion(raiz: HTMLElement): number[] {
  const deNodo = (nodo: Node | null | undefined): number => {
    const el = nodo instanceof Element ? nodo : nodo?.parentElement;
    const suya = el && raiz.contains(el) ? el.closest<HTMLElement>('[data-pagina]') : null;
    return Number(suya?.dataset.pagina ?? 0);
  };
  const s = document.getSelection();
  const extremos =
    s && !s.isCollapsed ? [deNodo(s.anchorNode), deNodo(s.focusNode)].filter((n) => n > 0) : [];
  const out = [deNodo(document.activeElement)].filter((n) => n > 0);
  for (let n = Math.min(...extremos); n <= Math.max(...extremos); n++) out.push(n);
  return out;
}

/* ---- Una página ---------------------------------------------------------------- */

function PaginaEnColumna({
  t,
  vista,
  pagina,
  leida,
  svg,
  nombre,
  onDibujar,
  onIrA,
  onReconocer,
  contenido,
  verEnLaPagina,
}: RefluidoProps & {
  pagina: Pagina;
  leida: PaginaRefluida;
  svg: string | undefined;
  nombre: (n: number) => string;
  verEnLaPagina: (pagina: number, caja: Caja) => void;
}) {
  const { hallazgos } = vista;
  const conFiguras = useMemo(
    () => piezasDe(leida.bloques).some((x) => !x.bloque.trozos?.length),
    [leida],
  );
  const pedirDibujo = useUltimo(onDibujar);
  useEffect(() => {
    if (conFiguras && svg === undefined) pedirDibujo.current(pagina.numero);
  }, [conFiguras, svg, pagina, pedirDibujo]);
  const dibujo = useMemo(() => (conFiguras && svg ? svgComoURL(svg) : svg), [conFiguras, svg]);
  const irA = useUltimo(onIrA);
  const ver = useUltimo(verEnLaPagina);
  const nombrar = useUltimo(nombre);
  const texto = useMemo(() => {
    const c: EnColumna = {
      t,
      nombre: (n) => nombrar.current(n),
      rtl: leida.rtl === true,
      marcas: marcasDe(leida, hallazgos),
      onIrA: (n) => irA.current(n),
      dibujar: (b, ruta) => (
        <Figura
          t={t}
          b={b}
          ruta={ruta}
          pagina={pagina}
          dibujo={dibujo}
          onVer={() => ver.current(pagina.numero, b.caja)}
        />
      ),
    };
    // Lo mismo que antes no se vuelve a recorrer: al desplazarse cambia lo de alrededor.
    return <Bloques bloques={leida.bloques} c={c} />;
  }, [t, leida, hallazgos, pagina, dibujo, irA, ver, nombrar]);
  return (
    // Sin saber el idioma se dice que no se sabe: el de la interfaz no es el del documento.
    <div class="[container-type:inline-size]" lang={contenido.huella.Idioma || ''}>
      {texto}
      {onReconocer && esEscaneo(pagina, leida) && (
        <Button variant="secondary" class="mt-3" onClick={onReconocer}>
          {t('pdf.tools.ocr')}
        </Button>
      )}
    </div>
  );
}

/** Lo que no es texto, recortado de la página: el dibujo entero, corrido dentro de su caja. Al
 *  pulsarlo se ve en ella, donde se puede ampliar. */
function Figura({
  t,
  b,
  ruta,
  pagina,
  dibujo,
  onVer,
}: {
  t: DocsT;
  b: BloqueRefluido;
  ruta: string;
  pagina: Pagina;
  /** Sin llegar, `undefined`; si no se ha podido dibujar, vacío. */
  dibujo: string | undefined;
  onVer: () => void;
}) {
  const c = rectEnSVG(pagina, b.caja);
  const nombre = b.alt || t('group.image');
  return (
    <button
      type="button"
      data-pieza={ruta}
      title={t('pdf.view.reflow.onPage')}
      aria-label={`${nombre}. ${t('pdf.view.reflow.onPage')}`}
      onClick={onVer}
      class="sytue-focus-ring block max-w-full cursor-zoom-in rounded-[2px]"
    >
      <span
        class={cx(
          'relative block max-w-full overflow-hidden',
          dibujo ? 'bg-white' : 'bg-[color-mix(in_srgb,currentColor_4%,transparent)]',
        )}
        style={{
          width: `calc(var(--letra) * ${((c.ancho * PIXELES_POR_PUNTO) / 16).toFixed(3)})`,
          aspectRatio: `${c.ancho} / ${c.alto}`,
        }}
      >
        {dibujo ? (
          <TrozoDePagina pagina={pagina} zona={c} dibujo={dibujo} />
        ) : (
          dibujo === '' && (
            <span class="absolute inset-0 grid place-items-center p-2 text-[0.8em] text-[var(--columna-suave)]">
              {t('pdf.page.failed')}
            </span>
          )
        )}
      </span>
    </button>
  );
}
