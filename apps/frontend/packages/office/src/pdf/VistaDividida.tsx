/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las ventanas en que se mira el documento (`ventanas.ts`), una junto a otra, y la barra que las
 * separa. Cada una se desplaza y se ajusta a su hueco, la activa o no. Fyne: `ventanas.go`.
 */
import { cx, useEnHoja, usePointerDrag } from '@sytue/ui';
import type { ComponentChildren } from 'preact';
import { Fragment } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { enMedio, queAjusta, volverAlAncla } from './anclaZoom';
import type { Contenido } from './api';
import { Lupa } from './Lupa';
import { GRUESO_DE_REGLA, ReglasDelVisor } from './ReglasDelVisor';
import { anclaEnLaPagina, hojasDe, ZOOM_MINIMO, type Ventana, type Ventanas } from './ventanas';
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
          ? 'w-1 cursor-col-resize before:-inset-x-0.5 before:inset-y-0 pointer-coarse:before:-inset-x-5'
          : 'h-1 cursor-row-resize before:inset-x-0 before:-inset-y-0.5 pointer-coarse:before:-inset-y-5',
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
  const lista = p.enColumna ? [activa] : p.ventanas.lista;
  const [parte, setParte] = useState(50);
  const partes = `minmax(0,${parte}fr) auto minmax(0,${100 - parte}fr)`;
  const una = 'minmax(0,1fr)';
  return (
    <div
      class="grid min-w-0 flex-1"
      style={{
        gridTemplateColumns: division === 'lados' ? partes : una,
        gridTemplateRows: division === 'altos' ? partes : una,
      }}
    >
      {lista.map((v, i) => (
        <Fragment key={v.id}>
          {i > 0 && (
            <Separador deLado={division === 'lados'} parte={parte} onParte={setParte} t={p.t} />
          )}
          {p.children(v)}
        </Fragment>
      ))}
    </div>
  );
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
  onZoom: (delta: number, punto: WheelEvent) => void;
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

  // La primera que se monta es la activa.
  useLayoutEffect(() => {
    if (activa) ventanas.scrollRef.current = caja.current;
    // eslint-disable-next-line react-hooks/exhaustive-deps -- después la cambia `activar`
  }, []);

  /** Al desplazarse: qué página se está mirando y qué hay que ir pidiendo. */
  const alDesplazar = () => {
    if (enColumna) return;
    const cont = caja.current!;
    const centro = cont.scrollTop + cont.clientHeight / 2;
    const enMedias = hojasDe(cont).filter(
      (h) => h.offsetTop <= centro && h.offsetTop + h.offsetHeight >= centro,
    );
    // De dos que van juntas, la que ya se miraba.
    const hoja = enMedias.find((h) => Number(h.dataset.pagina) === v.pagina) ?? enMedias[0];
    if (!hoja) return;
    const n = Number(hoja.dataset.pagina);
    cambiar({ pagina: n }, v.id);
    p.onVer(n);
  };

  useLayoutEffect(() => {
    const cont = caja.current;
    if (v.ancla && cont) volverAlAncla(cont, hojasDe(cont), v.ancla);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- el ancla es de ese cambio
  }, [zoom, dosPaginas]);
  // Lo ajustado va en medio, aunque otra hoja más ancha haga que se desplace. Aparte de lo de
  // arriba: volver a pedirlo sin que cambie el zoom no lleva a donde se midió la última vez.
  useLayoutEffect(() => {
    const cont = caja.current;
    // Al abrir, siempre: si hay una hoja más ancha, la primera no empieza a la izquierda.
    if (cont && (ajuste !== 'libre' || !v.ancla)) cont.scrollLeft = enMedio(cont);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- lo mismo
  }, [zoom, ajuste, encuadre, dosPaginas]);

  /** La página a la que se ajusta el zoom: la que se veía al pedirlo. Leer las demás, guardar o
   *  cambiar la ventana no la cambian. */
  const ajustada = useRef(v.desde);
  useEffect(() => {
    ajustada.current = ajustada.current ? v.pagina : paginaAlAbrir(vista.sitio, contenido);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al pedirlo
  }, [ajuste, encuadre, dosPaginas, giro]);

  useEffect(() => {
    const cont = caja.current;
    if (!cont || contenido.paginas.length === 0 || enColumna || ajuste === 'libre') return;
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
      const cabe = Math.max(
        ZOOM_MINIMO,
        ajuste === 'ancho' ? porAncho : Math.min(porAncho, porAlto),
      );
      cambiar(
        // Si a la vez cambia lo que mide la ventana, el aviso llega con el ajuste de antes.
        (x) =>
          x.ajuste !== ajuste || x.zoom === cabe
            ? {}
            : { zoom: cabe, ancla: anclaEnLaPagina(cont, x.pagina) },
        v.id,
      );
    };
    medir();
    const obs = new ResizeObserver(medir);
    obs.observe(cont);
    return () => obs.disconnect();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- de la vista, solo el giro
  }, [contenido, ajuste, encuadre, dosPaginas, giro, enColumna]);

  return (
    <div class="relative flex min-h-0 min-w-0">
      <div
        ref={caja}
        onScroll={alDesplazar}
        onPointerDownCapture={(e) => {
          ventanas.activar(v.id, caja.current);
          p.onPulsar(e);
        }}
        onFocusCapture={() => ventanas.activar(v.id, caja.current)}
        onPointerDown={p.onSoltar}
        // Ctrl+rueda (y el pellizco del panel táctil, que llega igual) acerca y aleja la
        // página como en cualquier visor; sin esto ampliaba la interfaz entera.
        onWheel={(e) => {
          if (!(e.ctrlKey || e.metaKey) || e.deltaY === 0) return;
          e.preventDefault();
          ventanas.activar(v.id, caja.current);
          p.onZoom(e.deltaY < 0 ? 0.15 : -0.15, e);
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
        )}
        style={{
          ...(conReglas
            ? { marginTop: `${GRUESO_DE_REGLA}px`, marginLeft: `${GRUESO_DE_REGLA}px` }
            : {}),
          ...(enColumna ? vista.papel.columna : {}),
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
