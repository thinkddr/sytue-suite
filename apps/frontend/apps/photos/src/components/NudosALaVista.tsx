/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los nudos de las curvas elegidas encima de la foto: los de pico son cuadros y los demás, puntos; los elegidos
 * van rellenos y enseñan sus asas. Quien los toca es `useNudos`, y quien dibuja, `usePluma`: aquí solo se ven.
 */
import type { JSX } from 'preact';
import {
  asasDeNudos,
  caminoDe,
  curvaDe,
  finalesDe,
  NUDO,
  nudoDe,
  tramosDe,
  type Nudo,
  type Vista,
} from '../editor/nudos.js';
import type { Punto } from '../editor/pincelada.js';
import { Linea } from './Linea.js';
import type { HerramientasVivas } from './useHerramientas.js';

const FINA = { fill: 'none', 'vector-effect': 'non-scaling-stroke' } as const;

/** Un punto que mide lo mismo se acerque lo que se acerque la foto: una línea de nada, con sus remates. */
const puntos = (en: readonly Punto[]): string => en.map(([x, y]) => `M${x} ${y}h0`).join('');
const lineas = (de: readonly (readonly [Punto, Punto])[]): string =>
  de.map(([a, b]) => `M${a.join(' ')}L${b.join(' ')}`).join('');

function Puntos({
  en,
  ancho,
  relleno = false,
  redondos,
  clase = 'text-primary',
}: {
  en: readonly Punto[];
  ancho: number;
  relleno?: boolean;
  redondos: boolean;
  clase?: string;
}): JSX.Element | null {
  if (en.length === 0) return null;
  const comunes = {
    ...FINA,
    d: puntos(en),
    'stroke-linecap': redondos ? 'round' : 'square',
  } as const;
  return (
    <g class={clase}>
      <path {...comunes} stroke={relleno ? 'white' : 'currentColor'} stroke-width={ancho + 3} />
      <path {...comunes} stroke={relleno ? 'currentColor' : 'white'} stroke-width={ancho} />
    </g>
  );
}

/** Los de una clase, según se vean. */
function nudosDe(v: Vista, cuales: readonly number[]) {
  const son = new Set(cuales);
  const todos = v.flatMap((c) =>
    c.nudos.map((x, i) => ({
      en: x.p,
      pico: x.clase === NUDO.pico,
      elegido: son.has(c.primero + i),
    })),
  );
  return (pico: boolean, elegido: boolean): Punto[] =>
    todos.filter((x) => x.pico === pico && x.elegido === elegido).map((x) => x.en);
}

export function NudosALaVista({
  m: { nudos, pluma, herramienta },
  marco: [w, h],
}: {
  m: HerramientasVivas;
  /** Lo que mide el marco, en píxeles. */
  marco: Punto;
}): JSX.Element | null {
  const { vista, cuales, guias, rodeando, sobre } = nudos;
  const conPluma = herramienta === 'pluma';
  const { primero } = pluma;
  if (vista.length === 0 && !primero && !rodeando && !conPluma) return null;
  const camino = caminoDe(vista);
  const de = nudosDe(vista, cuales);
  const asas = asasDeNudos(vista, cuales);
  const encima = sobre && nudoDe(vista, sobre.nudo);
  const tramo = sobre?.que === 'tramo' ? tramoDe(vista, sobre.nudo) : null;
  const conAsa: Nudo[] = primero
    ? [
        {
          p: primero.p,
          antes: [primero.p[0] - primero.sale[0], primero.p[1] - primero.sale[1]],
          despues: [primero.p[0] + primero.sale[0], primero.p[1] + primero.sale[1]],
          clase: primero.clase,
        },
      ]
    : [];
  return (
    <svg
      aria-hidden="true"
      data-nudos={cuales.join()}
      viewBox={`0 0 ${w} ${h}`}
      class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
    >
      {camino ? (
        <>
          <path {...FINA} d={camino} stroke="white" stroke-opacity="0.8" stroke-width="3" />
          <path
            {...FINA}
            d={camino}
            class="text-primary"
            stroke="currentColor"
            stroke-width="1.25"
          />
        </>
      ) : null}
      {nudos.sentido ? (
        <path
          {...FINA}
          d={finalesDe(vista)}
          class="text-danger"
          stroke="currentColor"
          stroke-width="2"
        />
      ) : null}
      {tramo ? (
        <path {...FINA} d={tramo} class="text-primary" stroke="currentColor" stroke-width="3" />
      ) : null}
      {conPluma && pluma.goma ? (
        <path ref={pluma.trazoDeGoma} {...FINA} class="text-primary" stroke="currentColor" />
      ) : null}
      {asas.length + conAsa.length > 0 ? (
        <path
          {...FINA}
          d={lineas([
            ...asas.map(({ nudo, en }) => [nudoDe(vista, nudo)!.p, en] as const),
            ...conAsa.flatMap((x) => [[x.antes, x.despues] as const]),
          ])}
          class="text-primary"
          stroke="currentColor"
          stroke-width="1"
        />
      ) : null}
      <Puntos en={asas.map((x) => x.en)} ancho={4} redondos />
      {primero && (primero.sale[0] || primero.sale[1]) ? (
        <Puntos en={conAsa.flatMap((x) => [x.antes, x.despues])} ancho={4} redondos />
      ) : null}
      <Puntos en={de(true, false)} ancho={5} redondos={false} />
      <Puntos en={de(false, false)} ancho={6} redondos />
      <Puntos en={de(true, true)} ancho={6} redondos={false} relleno />
      <Puntos en={de(false, true)} ancho={7} redondos relleno />
      {primero ? <Puntos en={[primero.p]} ancho={6} redondos={false} relleno /> : null}
      {encima && sobre.que !== 'tramo' ? (
        <Puntos
          en={[sobre.que === 'nudo' ? encima.p : sobre.asa ? encima.despues : encima.antes]}
          ancho={8}
          redondos={sobre.que === 'asa' || encima.clase !== NUDO.pico}
          relleno
        />
      ) : null}
      {guias.length > 0 ? (
        <g class="text-danger">
          <path
            {...FINA}
            d={lineas(guias.map((g) => [g.de, g.a] as const))}
            stroke="currentColor"
            stroke-width="1"
          />
          <Puntos
            en={guias.filter((g) => g.clase === 'trazo').map((g) => g.a)}
            ancho={5}
            redondos
            relleno
            clase=""
          />
        </g>
      ) : null}
      {rodeando && rodeando.length > 1 ? (
        <Linea puntos={[...rodeando, rodeando[0]!]} aTrazos />
      ) : null}
    </svg>
  );
}

function tramoDe(v: Vista, n: number): string {
  const [c, i] = curvaDe(v, n)!;
  const [de, ...a] = tramosDe(c)[i]!;
  return `M${de.join(' ')}C${a.map((p) => p.join(' ')).join(' ')}`;
}
