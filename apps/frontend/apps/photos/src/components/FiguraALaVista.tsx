/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ve encima de la forma elegida: su contorno, las asas rojas de lo que se le mueve a su figura,
 * los cabos de una línea y por dónde va su degradado. El contorno y dónde está cada asa los dice el núcleo.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { cx, usePointerDrag } from '@sytue/ui';
import { LINEAL, ELIPTICA, formaDe, MANDOS_DE_FIGURA, PAREJAS } from '../editor/catalogo-formas.js';
import { paradasDe, type Mando } from '../editor/catalogo.js';
import { deUnaEnUna, figuraEnNucleo, type MandosDeFigura } from '../editor/nucleo.js';
import { preciso, redondeado, type Punto } from '../editor/pincelada.js';
import type { Paso } from '../editor/receta.js';
import { conParams } from '../editor/sueltas.js';
import { limiteDeTrazado, valeElAsa, type AsaDeFigura, type Figura } from '../editor/trazado.js';
import {
  apartadas,
  asasDeTinta,
  cabosDe,
  cajaDeForma,
  conAsaDeTinta,
  conCabo,
  conLoSuyo,
  emparejados,
  enElSitio,
  enLaFigura,
} from '../editor/trazando.js';
import type { T } from '../i18n/index.js';
import { cajaEnMesa } from '../lib/puntero.js';
import { Tirador } from './AsasDeForma.js';
import { ASA } from './Linea.js';
import type { HerramientasVivas } from './useHerramientas.js';

/** Lo que dice el núcleo de una forma, y de cuál lo dice. */
interface Dicho extends MandosDeFigura {
  de: Paso;
  w: number;
  h: number;
}

/** El contorno y las asas de una forma. Mientras llega lo de ahora, vale lo de antes: se nota menos. */
function useMandosDeFigura(paso: Paso, [w, h]: Punto, alFallar: () => void): Dicho | null {
  const [dicho, setDicho] = useState<Dicho | null>(null);
  const [enCola] = useState(deUnaEnUna);
  const vivo = useRef(true);
  const fallar = useRef(alFallar);
  fallar.current = alFallar;
  useEffect(() => {
    vivo.current = true;
    return () => {
      vivo.current = false;
    };
  }, []);
  useEffect(() => {
    enCola(async () => {
      try {
        const mandos = await figuraEnNucleo(paso, [w, h]);
        const c = cajaDeForma(paso.params!, [w, h]);
        if (vivo.current) setDicho({ ...mandos, de: paso, w: c.w, h: c.h });
      } catch {
        if (vivo.current) fallar.current();
      }
    });
  }, [paso, w, h, enCola]);
  return dicho;
}

interface Comunes {
  t: T;
  m: HerramientasVivas;
  capa: Paso;
  /** Lo que mide el marco, en píxeles. */
  marco: Punto;
}

/** Su contorno, encima de cómo ha quedado. */
export function ContornoDeFigura({
  capa,
  marco,
  camino,
}: Omit<Comunes, 't' | 'm'> & { camino: string }): JSX.Element {
  const q = capa.params!;
  const c = cajaDeForma(q, marco);
  const comunes = { d: camino, fill: 'none', 'vector-effect': 'non-scaling-stroke' } as const;
  return (
    <svg
      aria-hidden="true"
      viewBox={`0 0 ${marco[0]} ${marco[1]}`}
      class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
    >
      <g
        transform={`translate(${c.cx} ${c.cy}) rotate(${q.angulo ?? 0}) skewX(${q.inclinar ?? 0}) scale(${
          q.espejoh ? -c.w : c.w
        } ${q.espejov ? -c.h : c.h}) translate(-0.5 -0.5)`}
      >
        <path {...comunes} stroke="white" stroke-opacity="0.8" stroke-width="3" />
        <path {...comunes} class="text-primary" stroke="currentColor" stroke-width="1.25" />
      </g>
    </svg>
  );
}

export function AsasDeFigura({
  t,
  m,
  capa,
  marco,
  alFallar,
  conAsas,
}: Comunes & { alFallar: () => void; conAsas: boolean }): JSX.Element | null {
  const dicho = useMandosDeFigura(capa, marco, alFallar);
  if (!dicho || dicho.de.figura !== capa.figura) return null;
  const c = cajaDeForma(capa.params!, marco);
  // Mientras se estira, donde caería en la caja de ahora.
  const enEsta = ([x, y]: Punto): Punto => [(x * c.w) / (dicho.w || 1), (y * c.h) / (dicho.h || 1)];
  const asas = conAsas
    ? dicho.asas.map((a) => ({ ...a, en: enEsta(a.en), hasta: enEsta(a.hasta) }))
    : [];
  const enMesa = m.caja.current ? cajaEnMesa(m.caja.current).ancho : 0;
  const sitios = apartadas(capa.params!, marco, enMesa ? marco[0] / enMesa : 1, asas);
  return (
    <>
      {/* El de un código es el de cada uno de sus cuadros: taparía lo que hay que leer. */}
      {capa.figura === 'qr' ? null : (
        <ContornoDeFigura {...{ capa, marco }} camino={dicho.camino} />
      )}
      {asas.map((asa, i) => (
        <AsaRoja
          key={asa.param}
          {...{ t, m, capa, marco, asa }}
          en={enElSitio(c, capa.params!, asa.en)}
          aLaVista={sitios[i]!}
        />
      ))}
    </>
  );
}

const rotuloDe = (t: T, figura: string | undefined, p: string): string => {
  const suyo = MANDOS_DE_FIGURA[(figura ?? '') as Figura].find(
    (x): x is Mando & { que: 'deslizador' } => x.que === 'deslizador' && x.p === p && !x.medida,
  );
  if (!suyo) return t('editor.shape');
  return suyo.de ? `${t(suyo.de)}: ${t(suyo.rotulo)}` : t(suyo.rotulo);
};

/**
 * El asa de un parámetro de la figura. Con Mayús, los ángulos van de quince en quince; con Ctrl, los que son
 * pareja se mueven a la vez, y con un doble clic vuelve a donde empieza.
 */
function AsaRoja({
  t,
  m,
  capa,
  marco,
  asa,
  en,
  aLaVista: [ex, ey],
}: Comunes & { asa: AsaDeFigura; en: Punto; aLaVista: Punto }): JSX.Element {
  const { param, gira } = asa;
  const { figura } = capa;
  const v = capa.params?.[param] ?? 0;
  const [min, max] = limiteDeTrazado(figura, param);
  const poner = (x: number, juntos: boolean, recto = false) => {
    const paso = gira ? (recto ? 15 : 1) : 0;
    const vale = Math.min(max, Math.max(min, paso ? paso * Math.round(x / paso) : preciso(x)));
    const parejas = juntos ? PAREJAS[(figura ?? '') as Figura] : undefined;
    m.conCapa(
      (p) => conLoSuyo(p, emparejados(p.params!, parejas ?? [], param, vale)),
      `asa:${param}`,
    );
  };
  // La recta por la que va es la de cuando se cogió: que cambie mientras se arrastra la haría saltar.
  const arrastre = usePointerDrag<{ asa: AsaDeFigura; lejos: Punto }>({
    onMove: ({ data }, e) => {
      const q = capa.params!;
      const [x, y] = m.enMarco(e);
      const donde = enLaFigura(cajaDeForma(q, marco), q, [
        x * marco[0] + data.lejos[0],
        y * marco[1] + data.lejos[1],
      ]);
      poner(valeElAsa(data.asa, donde), e.ctrlKey || e.metaKey, e.shiftKey);
    },
  });
  const rotulo = rotuloDe(t, figura, param);
  return (
    <div
      role="slider"
      tabIndex={0}
      aria-label={rotulo}
      title={rotulo}
      aria-valuemin={min}
      aria-valuemax={max}
      aria-valuenow={v}
      class={cx(ASA, 'sytue-focus-ring rounded-full')}
      style={{ left: `${(ex / marco[0]) * 100}%`, top: `${(ey / marco[1]) * 100}%` }}
      onPointerDown={(e) => {
        if (e.pointerType === 'mouse' && e.button !== 0) return;
        e.stopPropagation();
        const [x, y] = m.enMarco(e);
        arrastre.iniciarArrastre(e, { asa, lejos: [en[0] - x * marco[0], en[1] - y * marco[1]] });
      }}
      onPointerMove={arrastre.onPointerMove}
      onPointerUp={arrastre.onPointerUp}
      onPointerCancel={arrastre.onPointerCancel}
      onLostPointerCapture={arrastre.onLostPointerCapture}
      onDblClick={() => poner(formaDe(figura).params[param] ?? 0, false)}
      onKeyDown={(e) => {
        const signo = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 }[e.key];
        if (!signo) return;
        const cuanto = gira ? (e.shiftKey ? 15 : 1) : e.shiftKey ? 0.1 : 0.01;
        poner(v + signo * cuanto, e.ctrlKey || e.metaKey);
        e.preventDefault();
        e.stopPropagation();
      }}
    >
      <span class="bg-danger size-2.5 rounded-full shadow-[0_0_2px_rgba(0,0,0,0.8)] ring-1 ring-white" />
    </div>
  );
}

/** Los dos cabos de una línea recta: se lleva cada uno por su lado. */
export function CabosDeLinea({ t, m, capa, marco }: Comunes): JSX.Element {
  const cabos = cabosDe(capa.params!, marco);
  return (
    <>
      {cabos.map(([x, y], i) => (
        <Tirador
          key={i}
          m={m}
          en={[x / marco[0], y / marco[1]]}
          rotulo={t(i === 0 ? 'editor.start' : 'editor.end')}
          como={{ movidas: m.elegida === null ? [] : [m.elegida] }}
          alLlevar={([a, b], clave, e) =>
            m.conCapa(
              (p) => ({
                ...p,
                params: conCabo(
                  p.params!,
                  marco,
                  i as 0 | 1,
                  [a * marco[0], b * marco[1]],
                  e.shiftKey,
                ),
              }),
              `cabo${i}:${clave}`,
            )
          }
        />
      ))}
    </>
  );
}

/** Por dónde va el degradado del relleno o de la línea, y sus colores. */
export function AsasDeDegradado({
  t,
  m,
  capa,
  marco,
  l,
}: Comunes & { l: '' | 'l' }): JSX.Element | null {
  const q = capa.params!;
  const clase = q[`${l && 'linea'}tinta`] ?? 0;
  if (clase < LINEAL) return null;
  const c = cajaDeForma(q, marco);
  const suya: Punto = [c.w, c.h];
  const enPartes = (p: Punto): Punto => {
    const [x, y] = enElSitio(c, q, p);
    return [x / marco[0], y / marco[1]];
  };
  const enCaja = ([x, y]: Punto): Punto => enLaFigura(c, q, [x * marco[0], y * marco[1]]);
  const [a, b, ancho] = asasDeTinta(q, l, suya);
  const asas = clase === ELIPTICA ? [a, b, ancho] : [a, b];
  const cual = l ? 'paradaslinea' : 'paradas';
  const plano = capa[cual];
  const paradas = paradasDe(plano ? { paradas: plano } : {}, 2);
  const mover = (i: number, donde: Punto, clave: string) => {
    const [x, y] = enCaja(donde);
    const [dx, dy] = [b[0] - a[0], b[1] - a[1]];
    const k = ((x - a[0]) * dx + (y - a[1]) * dy) / (dx * dx + dy * dy || 1);
    const en = redondeado(Math.min(paradas[i + 1]![0], Math.max(paradas[i - 1]![0], k)));
    m.conCapa(
      (p) => ({ ...p, [cual]: paradas.with(i, paradas[i]!.with(0, en) as never).flat() }),
      `parada${i}:${clave}`,
    );
  };
  const enPx = (p: Punto): Punto => enElSitio(c, q, p);
  const recta = [enPx(a), enPx(b)].map((p) => p.join(' ')).join('L');
  return (
    <>
      <svg
        aria-hidden="true"
        viewBox={`0 0 ${marco[0]} ${marco[1]}`}
        class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
      >
        {[
          ['black', 3, 0.6],
          ['white', 1.25, 1],
        ].map(([color, grueso, tapa]) => (
          <path
            key={color}
            d={`M${recta}${clase === ELIPTICA ? `M${enPx(a).join(' ')}L${enPx(ancho).join(' ')}` : ''}`}
            fill="none"
            stroke={color as string}
            stroke-width={grueso}
            stroke-opacity={tapa}
            vector-effect="non-scaling-stroke"
          />
        ))}
      </svg>
      {asas.map((p, i) => (
        <Tirador
          key={i}
          m={m}
          en={enPartes(p)}
          rotulo={`${t('editor.gradient')}: ${t(
            (['editor.start', 'editor.end', 'editor.stretch'] as const)[i]!,
          )}`}
          cuadrado={i === 2}
          alLlevar={(donde, clave) =>
            m.conCapa(
              (x) => conParams(x, conAsaDeTinta(x.params!, l, suya, i, enCaja(donde))),
              `tinta${i}:${clave}`,
            )
          }
        />
      ))}
      {paradas.slice(1, -1).map(([en, r, g, bb], i) => (
        <Tirador
          key={`parada${i}`}
          m={m}
          pequenyo
          en={enPartes([a[0] + (b[0] - a[0]) * en, a[1] + (b[1] - a[1]) * en])}
          color={`rgb(${[r, g, bb].map((v) => Math.round(v * 255)).join(' ')})`}
          rotulo={t('editor.gradientStop', { index: i + 2 })}
          alLlevar={(donde, clave) => mover(i + 1, donde, clave)}
        />
      ))}
    </>
  );
}
