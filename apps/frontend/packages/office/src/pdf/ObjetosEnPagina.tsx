/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los objetos de una página —sus imágenes y sus formas—, para elegirlos y cambiarlos en ella,
 * como con «Editar objeto» en Foxit. Un clic elige el más pequeño de los que hay debajo;
 * arrastrar en lo vacío, los que quedan enteros dentro. Mayús suma.
 *
 * Una página puede tener miles: no hay un nodo por cada uno, sino una sola superficie que
 * mira cuál está debajo del puntero, y para el teclado, el que tiene el foco y sus vecinos.
 */
import { usePointerDrag } from '@sytue/ui';
import { Fragment, type Ref, type TargetedPointerEvent } from 'preact';
import { useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import type { Pagina } from './api';
import type { Caja } from './comentarios';
import {
  BarraDeElegidos,
  MarcoDeElegidos,
  TECLAS_DE_OBJETO,
  TiradoresDeElegidos,
  useElegidosEnPagina,
  type PropsDeCapa,
} from './ElegidosEnPagina';
import { bajoElPuntero, dentroDe, esFondo } from './objetosDePagina';

/** Lo que se añade a cada lado para acertar en una raya, en píxeles. */
const HOLGURA = 4;
const HOLGURA_DEL_DEDO = 12;

const NOMBRES = {
  imagen: 'slides.box.image',
  forma: 'slides.box.shape',
  degradado: 'pdf.objects.shading',
} as const;

/** Ensanchada hasta donde se puede pulsar en ella, o ver. */
const conHolgura = (c: Caja, holgura: number): Caja => {
  const [x, y] = [Math.max(0, holgura - c.ancho / 2), Math.max(0, holgura - c.alto / 2)];
  return { x: c.x - x, y: c.y - y, ancho: c.ancho + 2 * x, alto: c.alto + 2 * y };
};

/** El marco que se arrastra, de donde se pulsó —también dicho en la hoja— al puntero. */
function marcoHasta(
  { desde, x, y }: { desde: PointerEvent; x: number; y: number },
  e: PointerEvent,
  zoom: number,
): Caja {
  const [dx, dy] = [(e.clientX - desde.clientX) / zoom, (e.clientY - desde.clientY) / zoom];
  return {
    x: Math.min(x, x + dx),
    y: Math.min(y, y + dy),
    ancho: Math.abs(dx),
    alto: Math.abs(dy),
  };
}

export function ObjetosEnPagina(p: PropsDeCapa) {
  const { pagina, zoom, t } = p;
  // Lo que hace un clic en donde se ha pulsado, si al soltar no se ha arrastrado nada.
  const clic = useRef<() => void>(() => undefined);
  const de = useElegidosEnPagina({ ...p, onClic: () => clic.current() });
  const { suyos, cajas, puestos, elegidos, caja, quieto, fijos, varios, agarre } = de;
  const mano = agarre(-1);

  /* --- El teclado ---------------------------------------------------------------- */

  // Al guardar, los de la página son otros: el puesto que se recuerda es de los de antes.
  const [foco, setFoco] = useState<{ de: typeof suyos; i: number } | null>(null);
  const k = foco?.de === suyos ? foco.i : (puestos[0] ?? Math.min(foco?.i ?? -1, suyos.length - 1));
  const conNodo = k < 0 ? [0, suyos.length - 1] : [k - 1, k, k + 1];
  const nodo = useRef<HTMLDivElement>(null);
  const perdido = foco !== null && foco.de !== suyos;
  useLayoutEffect(() => {
    // El elegido; y si se ha quitado, el que viene detrás.
    if (elegidos.length > 0 || (perdido && document.activeElement === document.body))
      nodo.current?.focus({ preventScroll: true });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo al cambiar lo elegido
  }, [elegidos]);
  const nombres = useMemo(() => {
    const van = { imagen: 0, forma: 0, degradado: 0 };
    return suyos.map((o) => [NOMBRES[o.tipo ?? 'imagen'], ++van[o.tipo ?? 'imagen']] as const);
  }, [suyos]);

  /* --- El puntero ---------------------------------------------------------------- */

  const elegir = (lista: readonly string[]) => {
    const i = suyos.findIndex((o) => lista.includes(o.id));
    if (i >= 0) setFoco({ de: suyos, i });
    de.elegir(lista);
  };
  const enLaHoja = (e: TargetedPointerEvent<SVGSVGElement>): [number, number] => {
    const r = e.currentTarget.getBoundingClientRect();
    return [(e.clientX - r.left) / zoom, (e.clientY - r.top) / zoom];
  };

  const [marco, setMarco] = useState<Caja | null>(null);
  const marcar = usePointerDrag<{ desde: PointerEvent; x: number; y: number; suma: boolean }>({
    onMove: ({ data }, e) => setMarco(marcoHasta(data, e, zoom)),
    onEnd: (data, e) => {
      setMarco(null);
      const hecho = marcoHasta(data, e, zoom);
      if (Math.max(hecho.ancho, hecho.alto) * zoom < 4) {
        clic.current();
        return;
      }
      const lista = dentroDe(cajas, hecho).map((i) => suyos[i]!.id);
      elegir(data.suma ? [...new Set([...de.ids, ...lista])] : lista);
    },
    onCancel: () => setMarco(null),
  });

  const movible = (c: Caja) => !esFondo(pagina, c);
  // Lo pulsado que no arrastra nada: al soltar es un clic, si un dedo no ha desplazado el
  // documento.
  const toque = useRef<number | null>(null);
  const pulsar = (e: TargetedPointerEvent<SVGSVGElement>) => {
    toque.current = null;
    e.stopPropagation();
    if (e.button !== 0) return;
    const raton = e.pointerType === 'mouse';
    if (raton) e.preventDefault(); // que el foco no se vaya al documento
    if (quieto || de.guardarYa()) return;
    const [x, y] = enLaHoja(e);
    const holgura = (raton ? HOLGURA : HOLGURA_DEL_DEDO) / zoom;
    const i = bajoElPuntero(cajas, x, y, holgura);
    const o = suyos[i];
    const suma = e.shiftKey || varios;
    clic.current = () => {
      if (!o) {
        if (!suma) de.elegir([]);
      } else if (suma) de.elegirUno(o.id, true);
      else elegir([o.id]);
    };
    if (!raton) {
      if ((e.target as Element).closest('[data-se-arrastra]')) mano.onPointerDown(e);
      else toque.current = e.pointerId;
      return;
    }
    // Con lo elegido debajo, se arrastra eso aunque haya algo más pequeño encima: para
    // elegirlo basta con soltar sin mover.
    const suyo = bajoElPuntero(puestos.map((j) => cajas[j]!).filter(movible), x, y, holgura) >= 0;
    if (!suma && suyo && fijos) toque.current = e.pointerId;
    else if (!suma && suyo) mano.onPointerDown(e);
    else if (!suma && o && movible(cajas[i]!)) {
      elegir([o.id]);
      if (!o.fija) mano.onPointerDown(e);
    } else marcar.iniciarArrastre(e, { desde: e, x, y, suma });
  };

  const [bajo, setBajo] = useState<{ de: typeof suyos; i: number } | null>(null);
  const encima = !quieto && bajo?.de === suyos ? bajo.i : -1;
  const mirar = (e: TargetedPointerEvent<SVGSVGElement>) => {
    if (e.pointerType !== 'mouse' || e.buttons !== 0) return;
    const i = bajoElPuntero(cajas, ...enLaHoja(e), HOLGURA / zoom);
    if (i !== encima) setBajo({ de: suyos, i });
  };

  const contornos = useMemo(
    () =>
      puestos.length > 1
        ? puestos
            .map((i) => cajas[i]!)
            .map((c) => `M${c.x} ${c.y}h${c.ancho}v${c.alto}h${-c.ancho}z`)
            .join('')
        : '',
    [puestos, cajas],
  );
  const raya = 1 / zoom;
  return (
    <>
      <svg
        class="absolute inset-0 z-10 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        aria-hidden="true"
        onPointerDown={pulsar}
        onPointerMove={(e) => {
          mano.onPointerMove(e);
          marcar.onPointerMove(e);
          mirar(e);
        }}
        onPointerUp={(e) => {
          mano.onPointerUp(e);
          marcar.onPointerUp(e);
          if (toque.current === e.pointerId) clic.current();
          toque.current = null;
        }}
        onPointerCancel={(e) => {
          mano.onPointerCancel(e);
          marcar.onPointerCancel(e);
          toque.current = null;
        }}
        onLostPointerCapture={(e) => {
          mano.onLostPointerCapture(e);
          marcar.onLostPointerCapture(e);
        }}
        onPointerLeave={() => setBajo(null)}
        onTouchMove={mano.onTouchMove}
        style={{
          cursor: encima < 0 ? undefined : puestos.includes(encima) && !fijos ? 'move' : 'pointer',
        }}
        data-objetos-en-pagina
        data-se-elige
      >
        {encima >= 0 && !puestos.includes(encima) && !de.arrastre && !marco && (
          <Marco caja={conHolgura(cajas[encima]!, 2 / zoom)} grosor={raya} data-se-elegiria />
        )}
        <TiradoresDeElegidos de={de} zoom={zoom} alrededor />
        {/* Con el dedo, arrastrar desplaza el documento salvo desde lo elegido. */}
        {caja && !quieto && !fijos && movible(caja) && (
          <Marco caja={conHolgura(de.queda, HOLGURA_DEL_DEDO / zoom)} grosor={0} data-se-arrastra />
        )}
        {contornos && !de.arrastre && (
          <path d={contornos} fill="none" stroke="var(--color-accent)" stroke-width={raya} />
        )}
        <MarcoDeElegidos de={de} zoom={zoom} />
        {marco && <Marco caja={marco} grosor={raya} data-marco />}
      </svg>
      {conNodo
        .filter((i, j) => suyos[i] && conNodo.indexOf(i) === j)
        .map((i) => {
          const o = suyos[i]!;
          return (
            <Fragment key={o.id}>
              <Nodo
                caja={conHolgura(cajas[i]!, HOLGURA / zoom)}
                pagina={pagina}
                nombre={`${t(nombres[i]![0])} ${nombres[i]![1]}`}
                elegido={puestos.includes(i)}
                nodo={i === k ? nodo : null}
                onFoco={() => setFoco({ de: suyos, i })}
                onElegir={() => !quieto && de.elegirUno(o.id, varios)}
                onTecla={(e) => de.alPulsarTecla(o, e)}
              />
              {/* Detrás del que tiene el foco: con miles de objetos, al final no se llegaría. */}
              {i === k && (
                <BarraDeElegidos
                  {...p}
                  de={de}
                  barra={t('pdf.tool.objects')}
                  teclas={t('pdf.objects.keys')}
                  seSustituye={elegidos.length === 1 && !elegidos[0]!.tipo}
                />
              )}
            </Fragment>
          );
        })}
    </>
  );
}

function Marco(p: { caja: Caja; grosor: number }) {
  const { caja, grosor, ...resto } = p;
  return (
    <rect
      x={caja.x}
      y={caja.y}
      width={caja.ancho}
      height={caja.alto}
      fill="var(--color-accent)"
      fill-opacity={grosor === 0 ? 0 : 0.08}
      stroke="var(--color-accent)"
      stroke-width={grosor}
      {...resto}
    />
  );
}

/** Lo que recorre el tabulador y dice un lector de pantalla. El puntero va a la superficie. */
function Nodo(p: {
  caja: Caja;
  pagina: Pagina;
  nombre: string;
  elegido: boolean;
  nodo: Ref<HTMLDivElement> | null;
  onFoco: () => void;
  onElegir: () => void;
  onTecla: (e: KeyboardEvent) => void;
}) {
  const { caja, pagina } = p;
  return (
    <div
      ref={p.nodo}
      role="button"
      tabIndex={0}
      aria-label={p.nombre}
      aria-pressed={p.elegido}
      aria-describedby={p.elegido ? TECLAS_DE_OBJETO : undefined}
      class="sytue-focus-ring-inner pointer-events-none absolute z-10 outline-none"
      style={{
        left: `${(caja.x / pagina.ancho) * 100}%`,
        top: `${(caja.y / pagina.alto) * 100}%`,
        width: `${(caja.ancho / pagina.ancho) * 100}%`,
        height: `${(caja.alto / pagina.alto) * 100}%`,
      }}
      onFocus={p.onFoco}
      onClick={p.onElegir}
      onKeyDown={p.onTecla}
      data-objeto
    />
  );
}
