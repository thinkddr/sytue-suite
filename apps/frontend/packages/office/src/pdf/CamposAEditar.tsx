/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los campos de una página, para moverlos, estirarlos, duplicarlos, borrarlos y cambiar sus
 * propiedades, como en Foxit. Se ven con la herramienta de campos: arrastrando fuera de
 * ellos se pone otro. Con Mayús se eligen varios.
 */
import { cx } from '@sytue/ui';
import type { TargetedPointerEvent } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import { ACOMODOS, acomodar, envolvente, type Acomodo } from './acomodar';
import { MenuDeAcomodo } from './MenuDeAcomodo';
import { rectEnSVG, type Campo, type Pagina } from './api';
import {
  BOTON_EN_PAGINA,
  ElegirVarios,
  esquinasDe,
  JuntoALaCaja,
  Tiradores,
  useCajaMovil,
  type Arrastre,
} from './cajaMovil';
import type { CambioDeCampo, CampoDuplicado, CampoElegido } from './campos';
import { sitioDe, type CampoEnSitio } from './CamposEnPagina';
import { estirar, mover, rectEnPDF, type Caja } from './comentarios';
import { PropiedadesDeCampos } from './PropiedadesDeCampos';
import { useVista } from './vista';

/** Lo que es de todo el documento, esté o no en esta página. */
export interface EdicionDeCampos {
  todos: readonly Campo[];
  /** Cuántas páginas hay. */
  total: number;
  /** Los que se cambian, en el orden en que se eligieron, de una sola página. */
  elegidos: readonly CampoElegido[];
  onElegir: (c: CampoElegido[]) => void;
  onCambiar: (cambios: CambioDeCampo[]) => Promise<boolean>;
  onDuplicar: (c: CampoDuplicado[]) => void;
  /** Preguntar en qué otras páginas. */
  onRepetir: (c: CampoDuplicado[]) => void;
  locale: string;
}

interface Props extends EdicionDeCampos {
  pagina: Pagina;
  zoom: number;
  campos: readonly CampoEnSitio[];
  trabajando: boolean;
  t: ReturnType<typeof docsT>;
}

const TECLAS = 'pdf-campo-teclas';
const cual = (c: CampoEnSitio): CampoElegido => ({ nombre: c.campo.nombre, sitio: sitioDe(c) });

export function CamposAEditar(p: Props) {
  const { pagina, zoom, trabajando } = p;
  const [abierto, setAbierto] = useState(false);
  const varios = useVista()?.varios === true;
  const suyos = p.elegidos.flatMap(
    (e) => p.campos.find((c) => c.campo.nombre === e.nombre && sitioDe(c) === e.sitio) ?? [],
  );
  const hay = suyos.length > 0;
  useEffect(() => {
    if (!hay) setAbierto(false);
  }, [hay]);
  // Mientras se guarda, el botón pulsado se inhabilita y suelta el teclado.
  const hoja = useRef<SVGSVGElement>(null);
  useEffect(() => {
    if (!trabajando && document.activeElement === document.body)
      hoja.current
        ?.querySelector<SVGGElement>('[aria-pressed="true"]')
        ?.focus({ preventScroll: true });
  }, [trabajando]);

  const cajas = suyos.map((c) => rectEnSVG(pagina, c.sitio.rect));
  const juntas = envolvente(cajas);
  const esquinas = hay ? esquinasDe(juntas) : [];
  const con = (x: Arrastre | null): Caja[] => {
    if (!x) return cajas;
    if (x.tirador >= 0) return cajas.map((c) => estirar(c, x.tirador, x.dx, x.dy));
    const m = mover(pagina, juntas, x.dx, x.dy);
    return cajas.map((c) => ({ ...c, x: c.x + m.x - juntas.x, y: c.y + m.y - juntas.y }));
  };
  const guardar = (quedan: Caja[]) =>
    p.onCambiar(suyos.map((c, i) => ({ ...cual(c), rect: rectEnPDF(pagina, quedan[i]!) })));
  // Lo movido con las flechas se guarda un momento después: si entretanto se sueltan, se
  // guarda con los que se movieron.
  const soltar = useRef<(x: Arrastre) => Promise<unknown>>(() => Promise.resolve());
  if (hay) soltar.current = (x) => guardar(con(x));
  const { arrastre, agarre, conFlechas, guardarYa } = useCajaMovil({
    zoom,
    elegido: true, // lo mira `pulsar`, que sabe de cuál se trata
    quieto: trabajando,
    seEstira: suyos.length === 1,
    seAjusta: { pagina: pagina.numero, entero: esquinas, tiradores: esquinas },
    onElegir: () => undefined,
    onSoltar: (x) => soltar.current(x),
  });

  const elegir = (c: CampoEnSitio, conOtros: boolean) => {
    const quedan = !conOtros
      ? [c]
      : suyos.includes(c)
        ? suyos.filter((x) => x !== c)
        : [...suyos, c];
    p.onElegir(quedan.map(cual));
  };
  // De atrás adelante: al quitar uno, los sitios que le siguen en su campo cambian de número.
  const borrar = () =>
    void p.onCambiar(
      suyos.map((c) => ({ ...cual(c), borrar: true })).sort((a, b) => b.sitio - a.sitio),
    );
  const pulsar = (c: CampoEnSitio, e: TargetedPointerEvent<SVGElement>) => {
    e.stopPropagation();
    if (guardarYa()) return;
    e.currentTarget.closest<SVGGElement>('[data-campo-puesto]')?.focus({ preventScroll: true });
    const estaba = suyos.includes(c);
    if (varios && !e.shiftKey && !estaba) return; // al soltar
    if (e.shiftKey || !estaba) elegir(c, e.shiftKey);
    // Con el dedo, el primer toque lo elige: arrastrar desplaza el documento.
    if (e.shiftKey || trabajando || (!estaba && e.pointerType === 'touch')) return;
    agarre(-1).onPointerDown(e);
  };
  const alPulsarTecla = (c: CampoEnSitio, e: KeyboardEvent) => {
    const elegido = suyos.includes(c);
    if (elegido && conFlechas(e)) {
      // Ya se ha movido.
    } else if (e.key === 'Enter' || e.key === ' ') {
      if (guardarYa()) return;
      const suma = e.shiftKey || varios;
      if (elegido && !suma) setAbierto(true);
      else elegir(c, suma);
    } else if ((e.key === 'Delete' || e.key === 'Backspace') && elegido && !trabajando) {
      borrar();
    } else if (e.key === 'Escape' && hay) {
      p.onElegir([]);
    } else return;
    e.preventDefault();
    e.stopPropagation(); // las flechas pasarían de página
  };

  const quedan = con(arrastre);
  return (
    <>
      <svg
        class="pointer-events-none absolute inset-0 z-10 h-full w-full"
        viewBox={`0 0 ${pagina.ancho} ${pagina.alto}`}
        ref={hoja}
        data-campos-a-editar
      >
        {p.campos.map((c, i) => {
          // Sin nombre no hay cómo pedirle nada.
          if (c.campo.nombre === '') return null;
          const k = suyos.indexOf(c);
          return (
            <CampoPuesto
              key={c.sitio.orden}
              c={c}
              caja={quedan[k] ?? rectEnSVG(pagina, c.sitio.rect)}
              zoom={zoom}
              turno={i + 1}
              elegido={k >= 0}
              agarre={agarre(-1)}
              onPulsar={(e) => pulsar(c, e)}
              onTecla={(e) => alPulsarTecla(c, e)}
              onClic={(e) => varios && !e.shiftKey && !arrastre && elegir(c, true)}
              onAbrir={() => !varios && setAbierto(true)}
            />
          );
        })}
        {suyos.length === 1 && !trabajando && (
          <Tiradores puntos={esquinasDe(quedan[0]!)} zoom={zoom} esquinas agarre={agarre} />
        )}
      </svg>
      {hay && (
        <JuntoALaCaja
          pagina={pagina}
          zoom={zoom}
          caja={juntas}
          barra={abierto ? undefined : p.t('pdf.field.options')}
          debajo={abierto}
        >
          <p id={TECLAS} class="sr-only">
            {p.t('pdf.field.keys')}
          </p>
          {abierto ? (
            <PropiedadesDeCampos
              key={suyos.map((c) => c.sitio.orden).join()}
              {...p}
              elegidos={suyos}
              onCerrar={() => setAbierto(false)}
            />
          ) : (
            <Opciones
              {...p}
              suyos={suyos}
              onAbrir={() => setAbierto(true)}
              onBorrar={borrar}
              onAcomodar={(como) => void guardar(acomodar(pagina, cajas, como))}
            />
          )}
        </JuntoALaCaja>
      )}
    </>
  );
}

function Opciones(
  p: Props & {
    suyos: readonly CampoEnSitio[];
    onAbrir: () => void;
    onBorrar: () => void;
    onAcomodar: (como: Acomodo) => void;
  },
) {
  const { t, suyos } = p;
  const boton = (rotulo: string, onClick: () => void, clase?: string) => (
    <button
      type="button"
      disabled={p.trabajando}
      class={cx(BOTON_EN_PAGINA, clase)}
      onClick={onClick}
    >
      {rotulo}
    </button>
  );
  const pedidos = [...new Set(suyos.map((c) => c.campo.nombre))].map((nombre) => ({
    nombre,
    sitios: suyos.filter((c) => c.campo.nombre === nombre).map(sitioDe),
  }));
  return (
    <>
      {boton(t('drawing.properties'), p.onAbrir)}
      <MenuDeAcomodo
        t={t}
        grupos={ACOMODOS}
        cuantas={suyos.length}
        quieto={p.trabajando}
        onAcomodar={p.onAcomodar}
      />
      {boton(t('slides.layout.duplicate'), () => p.onDuplicar(pedidos))}
      {/* Una firma es de un solo sitio. */}
      {p.total > 1 &&
        !suyos.some((c) => c.campo.tipo === 'firma') &&
        boton(t('pdf.field.repeat'), () => p.onRepetir(pedidos))}
      <ElegirVarios t={t} />
      {boton(t('pdf.comments.delete'), p.onBorrar, 'text-danger-text')}
    </>
  );
}

function CampoPuesto(p: {
  c: CampoEnSitio;
  caja: Caja;
  zoom: number;
  turno: number;
  elegido: boolean;
  agarre: ReturnType<ReturnType<typeof useCajaMovil>['agarre']>;
  onPulsar: (e: TargetedPointerEvent<SVGElement>) => void;
  onClic: (e: MouseEvent) => void;
  onTecla: (e: KeyboardEvent) => void;
  onAbrir: () => void;
}) {
  const { c, caja: q, zoom, elegido } = p;
  const grupo = useRef<SVGGElement>(null);
  useEffect(() => {
    if (elegido) grupo.current?.focus({ preventScroll: true });
  }, [elegido]);
  const rect = { x: q.x, y: q.y, width: q.ancho, height: q.alto };
  const letra = Math.min(q.alto * 0.7, 10 / zoom);
  return (
    <g
      ref={grupo}
      role="button"
      // En minúsculas: en un SVG el atributo se escribe tal cual, y `tabIndex` no existe.
      tabindex={0}
      aria-label={c.campo.etiqueta || c.campo.nombre}
      aria-pressed={elegido}
      aria-describedby={elegido ? TECLAS : undefined}
      class="sytue-focus-ring-inner outline-none"
      onKeyDown={p.onTecla}
      onDblClick={p.onAbrir}
      data-campo-puesto={c.campo.nombre}
      data-se-elige
    >
      <title>{c.campo.nombre}</title>
      <rect
        {...rect}
        fill="var(--color-accent)"
        fill-opacity={0.12}
        stroke="var(--color-accent)"
        stroke-width={(elegido ? 1.6 : 0.8) / zoom}
        stroke-dasharray={elegido ? `${4 / zoom} ${3 / zoom}` : undefined}
        pointer-events="all"
        {...p.agarre}
        onPointerDown={p.onPulsar}
        onClick={p.onClic}
        style={{
          cursor: elegido ? 'move' : 'pointer',
          touchAction: elegido ? 'none' : undefined,
        }}
      />
      {/* Su turno con el tabulador y su nombre; lo que no cabe se corta. */}
      <svg {...rect} pointer-events="none" class="select-none" aria-hidden="true">
        <text x={2 / zoom} y={letra * 1.05} font-size={letra} fill="var(--color-accent-text)">
          {`${p.turno}. ${c.campo.nombre}`}
        </text>
      </svg>
    </g>
  );
}
