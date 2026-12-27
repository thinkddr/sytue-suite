/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ventanas en que se mira el documento (`ventanas.ts`), una junto a otra, y la barra que las
 * separa. Cada una se desplaza y se ajusta a su hueco, la activa o no. Fyne: `ventanas.go`.
 */
import { cx, useEnHoja, usePointerDrag } from '@sytue/ui';
import { Fragment, type ComponentChildren } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { useAmpliarRecuadro } from './AmpliarRecuadro';
import { aLoAncho, enMedio, queAjusta, volverAlAncla } from './anclaZoom';
import type { Contenido } from './api';
import type { Caja } from './comentarios';
import { Lupa } from './Lupa';
import { GRUESO_DE_REGLA, ReglasDelVisor } from './ReglasDelVisor';
import { loDibujado } from './imagenes';
import { anclaEnLaPagina, hojaEn, hojasDe, type Ventana, type Ventanas } from './ventanas';
import { acotarZoom, PASO_DE_ZOOM } from './visor';
import { paginaAlAbrir, type VistaPdf } from './vista';

/** Lo menos que ocupa una ventana, en tanto por ciento, y lo que la mueve una flecha. */
const MINIMO = 15;
const PASO = 5;

/** La barra que separa dos ventanas. Lo que se ve es más fino que lo que se coge. */
function Separador(p: {
  /** De pie, entre dos que van lado a lado. */
  deLado: boolean;
  /** El tanto por ciento de la primera. */
  parte: number;
  onParte: (n: number) => void;
  t: DocsT;
}) {
  const { deLado, parte, t } = p;
  const poner = (n: number) => p.onParte(Math.min(100 - MINIMO, Math.max(MINIMO, n)));
  const gesto = usePointerDrag<{ parte: number; largo: number }>({
    onMove: (m) => poner(m.data.parte + ((deLado ? m.dxRaw : m.dyRaw) / m.data.largo) * 100),
    onCancel: (d) => poner(d.parte),
  });
  const teclas: Record<string, number> = {
    [deLado ? 'ArrowLeft' : 'ArrowUp']: parte - PASO,
    [deLado ? 'ArrowRight' : 'ArrowDown']: parte + PASO,
    Home: MINIMO,
    End: 100 - MINIMO,
  };
  return (
    <div
      role="separator"
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- WAI-ARIA Window Splitter: con aria-valuenow se enfoca y se mueve con las flechas
      tabIndex={0}
      aria-label={t('pdf.view.split.bar')}
      aria-orientation={deLado ? 'vertical' : 'horizontal'}
      aria-valuemin={MINIMO}
      aria-valuemax={100 - MINIMO}
      aria-valuenow={Math.round(parte)}
      class={cx(
        'bg-border-strong hover:bg-primary focus-visible:bg-primary relative z-10 touch-none select-none focus-visible:outline-none',
        "before:absolute before:content-['']",
        deLado
          ? 'col-start-2 row-span-full w-1 cursor-col-resize before:-inset-x-0.5 before:inset-y-0 pointer-coarse:before:-inset-x-5'
          : 'col-span-full row-start-2 h-1 cursor-row-resize before:inset-x-0 before:-inset-y-0.5 pointer-coarse:before:-inset-y-5',
      )}
      onPointerDown={(e) => {
        const barra = e.currentTarget;
        const caja = barra.parentElement!.getBoundingClientRect();
        barra.focus();
        gesto.iniciarArrastre(e, { parte, largo: deLado ? caja.width : caja.height });
      }}
      onPointerMove={gesto.onPointerMove}
      onPointerUp={gesto.onPointerUp}
      onPointerCancel={gesto.onPointerCancel}
      onLostPointerCapture={gesto.onLostPointerCapture}
      onDblClick={() => poner(50)}
      onKeyDown={(e) => {
        const n = teclas[e.key];
        if (n === undefined) return;
        e.preventDefault();
        e.stopPropagation();
        poner(n);
      }}
    />
  );
}

/** Reparte el sitio entre las ventanas. Sin dividir, la única lo ocupa todo. */
export function VistaDividida(p: {
  ventanas: Ventanas;
  /** Leyendo en una columna solo hay una. */
  enColumna: boolean;
  t: DocsT;
  children: (v: Ventana) => ComponentChildren;
}) {
  const { division, dividir, activa } = p.ventanas;
  const estrecha = useEnHoja();
  useEffect(() => {
    if (estrecha && division) dividir(''); // en un teléfono no caben dos
  }, [estrecha, division, dividir]);
  // En cuatro, al cambiar el zoom manda la activa: si no, el aviso de desplazarse de las demás, que
  // puede llegar antes, la sacaría de donde ha quedado.
  useLayoutEffect(() => {
    p.ventanas.llevar(activa.id);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- con las hojas ya cambiadas
  }, [activa.zoom, activa.dosPaginas]);
  const lista = p.enColumna ? [activa] : p.ventanas.lista;
  const [ancho, setAncho] = useState(50);
  const [alto, setAlto] = useState(50);
  const deLado = !p.enColumna && (division === 'lados' || division === 'cuatro');
  const deAlto = !p.enColumna && (division === 'altos' || division === 'cuatro');
  const enDos = (si: boolean, n: number) =>
    si ? `minmax(0,${n}fr) auto minmax(0,${100 - n}fr)` : 'minmax(0,1fr)';
  return (
    <div
      class="grid min-w-0 flex-1"
      style={{
        gridTemplateColumns: enDos(deLado, ancho),
        gridTemplateRows: enDos(deAlto, alto),
      }}
    >
      {/* Las ventanas ocupan, en su orden, lo que dejan las barras. */}
      {lista.flatMap((v, i) => [
        <Fragment key={v.id}>{p.children(v)}</Fragment>,
        i === 0 && deLado && (
          <Separador key="ancho" deLado parte={ancho} onParte={setAncho} t={p.t} />
        ),
        i === 0 && deAlto && (
          <Separador key="alto" deLado={false} parte={alto} onParte={setAlto} t={p.t} />
        ),
      ])}
    </div>
  );
}

/** Una hoja de la fila a la que se ajusta: lo que mide de ancho, y de dónde a dónde tiene algo. */
interface HojaDibujada {
  pagina: number;
  ancho: number;
  dibujado: [number, number];
}

/** Desde donde empieza lo de la primera hasta donde acaba lo de la última, sin el hueco. */
const anchoDeFila = (fila: readonly HojaDibujada[]): number => {
  const [una, otra] = [fila[0]!, fila.at(-1)!];
  return una === otra
    ? una.dibujado[1] - una.dibujado[0]
    : una.ancho - una.dibujado[0] + otra.dibujado[1];
};

/** El desplazamiento que deja en medio lo que tiene esa fila. */
function enMedioDe(cont: HTMLElement, fila: readonly HojaDibujada[], zoom: number): number {
  const en = (h: HojaDibujada, punto: number) => {
    const hoja = cont.querySelector<HTMLElement>(`[data-pagina="${h.pagina}"]`)!;
    // Girada, su caja es la de antes de girarla: por el centro.
    return hoja.offsetLeft + hoja.offsetWidth / 2 + (punto - h.ancho / 2) * zoom;
  };
  const [una, otra] = [fila[0]!, fila.at(-1)!];
  return (en(una, una.dibujado[0]) + en(otra, otra.dibujado[1]) - cont.clientWidth) / 2;
}

/**
 * Lo que tienen dibujado las páginas a las que se ajusta. Se mide una vez al pedirlo, y no con cada
 * cambio: un comentario en el margen no mueve el zoom. `filaDibujada` es nulo si aún no se sabe, y
 * `undefined` si no tienen nada.
 */
function useLoDibujado(
  p: { ventana: Ventana; vista: VistaPdf; contenido: Contenido; svgs: Record<number, string> },
  ajustada: () => number,
  mide: boolean,
) {
  const { ajuste, encuadre, dosPaginas } = p.ventana;
  const { giro, girada } = p.vista;
  const cajas = useRef(new Map<number, Caja | null | undefined>());
  const [medido, setMedido] = useState(0);
  const suyas = (): number[] => {
    const i = Math.max(ajustada(), 1) - 1;
    const fila = dosPaginas ? [i & ~1, i | 1] : [i];
    return fila.filter((n) => p.contenido.paginas[n]).map((n) => n + 1);
  };
  useLayoutEffect(() => {
    cajas.current = new Map();
  }, [ajuste, encuadre, dosPaginas]);
  useEffect(() => {
    if (!mide || ajuste !== 'contenido') return;
    const deAhora = cajas.current;
    for (const n of suyas()) {
      const svg = p.svgs[n];
      if (!svg || deAhora.has(n)) continue;
      deAhora.set(n, undefined);
      void loDibujado(svg, p.contenido.paginas[n - 1]!)
        .catch(() => null)
        .then((caja) => {
          if (cajas.current !== deAhora) return;
          deAhora.set(n, caja);
          setMedido((m) => m + 1);
        });
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps -- las suyas salen de esto
  }, [mide, ajuste, encuadre, dosPaginas, p.svgs, p.contenido]);
  const filaDibujada = (): HojaDibujada[] | null | undefined => {
    const fila: HojaDibujada[] = [];
    for (const n of suyas()) {
      const caja = cajas.current.get(n);
      if (caja === undefined) return null;
      const pagina = p.contenido.paginas[n - 1]!;
      if (caja)
        fila.push({
          pagina: n,
          ancho: girada(pagina).ancho,
          dibujado: aLoAncho(caja, pagina, giro),
        });
    }
    return fila.length > 0 ? fila : undefined;
  };
  return { filaDibujada, medido };
}

/** Una ventana: su desplazador, con las hojas (o la columna) dentro, y sus reglas. */
export function VentanaDeHojas(p: {
  ventana: Ventana;
  vista: VistaPdf;
  contenido: Contenido;
  svgs: Record<number, string>;
  /** Leyendo en una columna no hay hojas que medir. */
  enColumna: boolean;
  herramienta: string;
  /** Se está viendo esa página: hay que ir pidiendo lo de alrededor. */
  onVer: (n: number) => void;
  onZoom: (delta: number, punto: MouseEvent) => void;
  onPulsar: (e: PointerEvent) => void;
  onSoltar: (e: PointerEvent) => void;
  t: DocsT;
  children: ComponentChildren;
}) {
  const { ventana: v, vista, contenido, enColumna, t } = p;
  const { ventanas, giro } = vista;
  const { cambiar } = ventanas;
  const { zoom, ajuste, encuadre, dosPaginas } = v;
  const activa = v === ventanas.activa;
  const varias = ventanas.lista.length > 1;
  const caja = useRef<HTMLDivElement>(null);
  const conReglas = vista.reglas.reglas && giro === 0 && !enColumna;
  const ampliando = p.herramienta === 'ampliar';
  const { alPulsar, gesto, dibujo } = useAmpliarRecuadro({
    puesta: ampliando,
    ventana: v,
    ventanas,
    scrollRef: caja,
    onZoom: p.onZoom,
  });

  const { suyos } = ventanas;
  useLayoutEffect(() => {
    suyos.set(v.id, caja.current!);
    if (activa) ventanas.scrollRef.current = caja.current; // la primera; después, `activar`
    return () => void suyos.delete(v.id);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al montarla
  }, []);

  const ultimoTop = useRef<number | null>(null);
  /** Al desplazarse: qué página se está mirando y qué hay que ir pidiendo. */
  const alDesplazar = () => {
    if (enColumna) return;
    const cont = caja.current!;
    const top = cont.scrollTop;
    // Leer geometría ANTES de escribir el scroll en las ventanas hermanas (evita layout thrash)
    // y saltarse el barrido de páginas cuando solo se mueve a lo ancho.
    let n: number | null = null;
    if (top !== ultimoTop.current) {
      ultimoTop.current = top;
      const centro = top + cont.clientHeight / 2;
      n = hojaEn(cont.querySelectorAll<HTMLElement>('[data-pagina]'), centro, v.pagina);
    }
    ventanas.llevar(v.id);
    if (n !== null && n !== v.pagina) {
      cambiar({ pagina: n }, v.id);
      p.onVer(n);
    }
  };

  useLayoutEffect(() => {
    const cont = caja.current;
    if (v.ancla && cont) volverAlAncla(cont, hojasDe(cont), v.ancla);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- el ancla es de ese cambio
  }, [zoom, dosPaginas, giro]);
  /** La página a la que se ajusta el zoom: la que se veía al pedirlo. Leer las demás, guardar o
   *  cambiar la ventana no la cambian. */
  const ajustada = useRef(v.desde);
  useLayoutEffect(() => {
    ajustada.current = ajustada.current ? v.pagina : paginaAlAbrir(vista.sitio, contenido);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al pedirlo
  }, [ajuste, encuadre, dosPaginas, giro]);
  const { filaDibujada, medido } = useLoDibujado(
    p,
    () => ajustada.current,
    ventanas.division !== 'cuatro' || activa,
  );
  /** Lo que hay que dejar en medio aunque el ajuste no se quede, que es lo que pasa en cuatro. */
  const alSoltar = useRef<readonly HojaDibujada[] | undefined>(undefined);
  // Lo ajustado va en medio, aunque otra hoja más ancha haga que se desplace. Aparte de lo de
  // arriba: volver a pedirlo sin que cambie el zoom no lleva a donde se midió la última vez.
  useLayoutEffect(() => {
    const cont = caja.current;
    // Al abrir, siempre: si hay una hoja más ancha, la primera no empieza a la izquierda.
    const fila = alSoltar.current ?? (ajuste === 'contenido' ? filaDibujada() : undefined);
    alSoltar.current = undefined;
    if (!cont || fila === null || (!fila && ajuste === 'libre' && v.ancla)) return;
    cont.scrollLeft = fila ? enMedioDe(cont, fila, zoom) : enMedio(cont);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- lo mismo
  }, [zoom, ajuste, encuadre, dosPaginas, giro, medido]);

  useEffect(() => {
    const cont = caja.current;
    if (!cont || contenido.paginas.length === 0 || enColumna || ajuste === 'libre') return;
    // En cuatro el zoom es de todas y cada una mide lo suyo: se ajusta a la activa, y una vez.
    const enCuatro = ventanas.division === 'cuatro';
    if (enCuatro && !activa) return;
    const medir = () => {
      const { ancho, alto } = queAjusta(
        contenido.paginas.map(vista.girada),
        ajustada.current,
        dosPaginas,
      );
      const disponible = cont.clientWidth - 48;
      // Con dos hojas por fila cada una dispone de la mitad menos el hueco: sin
      // esto, «ajustar al ancho» dejaría la segunda columna fuera de la pantalla.
      const porAncho = (dosPaginas ? (disponible - 24) / 2 : disponible) / ancho;
      const porAlto = (cont.clientHeight - 48) / alto;
      const fila = ajuste === 'contenido' ? filaDibujada() : undefined;
      if (fila === null) return; // aún no se sabe
      const cabe = acotarZoom(
        fila
          ? (disponible - (fila.length - 1) * 24) / anchoDeFila(fila)
          : ajuste === 'pagina'
            ? Math.min(porAncho, porAlto)
            : porAncho,
      );
      const suelto = enCuatro ? { ajuste: 'libre' as const } : {};
      if (enCuatro) alSoltar.current = fila;
      cambiar(
        // Si a la vez cambia lo que mide la ventana, el aviso llega con el ajuste de antes.
        (x) =>
          x.ajuste !== ajuste
            ? {}
            : {
                ...suelto,
                ...(x.zoom === cabe ? {} : { zoom: cabe, ancla: anclaEnLaPagina(cont, x.pagina) }),
              },
        v.id,
      );
    };
    medir();
    const obs = new ResizeObserver(medir);
    obs.observe(cont);
    return () => obs.disconnect();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- de la vista, solo el giro
  }, [contenido, ajuste, encuadre, dosPaginas, giro, enColumna, medido]);

  return (
    <div class="relative flex min-h-0 min-w-0">
      <div
        ref={caja}
        onScroll={alDesplazar}
        onPointerDownCapture={(e) => {
          ventanas.activar(v.id);
          p.onPulsar(e);
          alPulsar(e);
        }}
        onPointerMove={gesto.onPointerMove}
        onPointerUp={gesto.onPointerUp}
        onPointerCancel={gesto.onPointerCancel}
        onLostPointerCapture={gesto.onLostPointerCapture}
        // El clic de después de soltar no es para el enlace o la casilla que haya debajo.
        onClickCapture={(e) => {
          if (!ampliando || e.detail === 0) return;
          e.preventDefault();
          e.stopPropagation();
        }}
        onFocusCapture={() => ventanas.activar(v.id)}
        onPointerDown={p.onSoltar}
        // Ctrl+rueda (y el pellizco del panel táctil, que llega igual) acerca y aleja la
        // página como en cualquier visor; sin esto ampliaba la interfaz entera.
        onWheel={(e) => {
          if (!(e.ctrlKey || e.metaKey) || e.deltaY === 0) return;
          e.preventDefault();
          ventanas.activar(v.id);
          p.onZoom(e.deltaY < 0 ? PASO_DE_ZOOM : -PASO_DE_ZOOM, e);
        }}
        // `relative` no es decoración: hace que este contenedor sea el
        // `offsetParent` de las hojas, que es lo que `irAPagina` y
        // `alDesplazar` dan por hecho al comparar `offsetTop` con
        // `scrollTop`. Sin él, el ancestro posicionado era el <body> y las
        // dos cuentas iban desplazadas por la altura del cromo (medido: 148
        // px en vez de 24 para la primera página).
        class={cx(
          'sytue-focus-ring-inner relative min-w-0 flex-1',
          enColumna ? 'overflow-x-hidden overflow-y-auto' : 'overflow-auto px-6 py-6',
          ampliando && 'cursor-crosshair touch-none select-none **:cursor-crosshair!',
        )}
        style={{
          ...(conReglas
            ? { marginTop: `${GRUESO_DE_REGLA}px`, marginLeft: `${GRUESO_DE_REGLA}px` }
            : {}),
          ...(enColumna ? vista.papel.columna : {}),
          // La barrita del modo lectura no tapa el final de la última página.
          ...(vista.soloLaHoja ? { paddingBottom: '5rem' } : {}),
        }}
        data-herramienta={p.herramienta}
        // Una región con scroll se enfoca por sí misma (WCAG 2.1.1): el teclado desplaza el
        // documento con las flechas, y `scrollable-region-focusable` lo exige a la vista.
        role="region"
        aria-label={
          varias
            ? t('pdf.view.split.pane', {
                n: ventanas.lista.indexOf(v) + 1,
                total: ventanas.lista.length,
              })
            : t('pdf.panel.pages')
        }
        aria-current={varias && activa ? 'true' : undefined}
        // eslint-disable-next-line jsx-a11y/no-noninteractive-tabindex
        tabIndex={0}
      >
        {p.children}
      </div>
      {dibujo}
      {varias && activa && (
        <div
          data-ventana-activa
          class="border-primary pointer-events-none absolute inset-0 z-10 border-2"
        />
      )}
      {conReglas && (
        <ReglasDelVisor
          scrollRef={caja}
          pagina={contenido.paginas[v.pagina - 1] ?? contenido.paginas[0]!}
          zoom={zoom}
          t={t}
        />
      )}
      {vista.lupa && !enColumna && activa && (
        <Lupa scrollRef={caja} paginas={contenido.paginas} svgs={p.svgs} zoom={zoom} t={t} />
      )}
    </div>
  );
}
