/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Por dónde se coge una capa que cambia la foto de forma: los nudos de una malla con sus asas, las
 * esquinas de una perspectiva y a dónde mira una vista. Con el teclado, cada punto es un botón que
 * se mueve con las flechas.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { cx, usePointerDrag } from '@sytue/ui';
import {
  asasQueSalen,
  bordeDe,
  enPuntos,
  lineasDe,
  mira,
  mirando,
  nudosDe,
} from '../editor/deformar.js';
import type { OrdenDeForma } from '../editor/nucleo.js';
import type { Punto } from '../editor/pincelada.js';
import type { T } from '../i18n/index.js';
import { ASA, Linea, PUNTO_DE_ASA } from './Linea.js';
import type { ComoVa } from './useAyudas.js';
import type { GestoDeForma } from './useForma.js';
import type { HerramientasVivas } from './useHerramientas.js';

/** Las casillas de la cuadrícula de un cuadro. */
const CASILLAS = 8;

export function AsasDeForma({ t, m }: { t: T; m: HerramientasVivas }): JSX.Element | null {
  const f = m.forma;
  const vista = f.seVe;
  if (!vista || !m.tx) return null;
  const { tipo } = vista;
  if (tipo === 'anclas') return <DondeAnyadir m={m} />;
  if (tipo !== 'malla' && tipo !== 'planos' && tipo !== 'proyeccion') return null;
  const deMalla = tipo === 'malla';
  // Una malla que no se ve se sigue pudiendo mover: sus puntos salen al pasar por encima.
  const oculta = deMalla && !f.ver;
  const { w, h } = m.tx;
  const enPx = (l: readonly Punto[]): Punto[] => l.map(([x, y]) => [x * w, y * h]);
  const nudos = deMalla ? nudosDe(vista) : [];
  const { columnas = 2, caras = 1 } = vista.params ?? {};
  const asas = (oculta ? [] : f.cuales).flatMap((n) =>
    asasQueSalen(n, columnas, nudos.length).map((asa) => ({ n, asa, en: nudos[n]!.asas[asa]! })),
  );
  const esquinas = deMalla ? [] : enPuntos((vista.puntos ?? []).slice(0, 4 * (caras + 1)));
  return (
    <>
      <svg
        viewBox={`0 0 ${w} ${h}`}
        class="pointer-events-none absolute inset-0 h-full w-full overflow-visible"
        aria-hidden="true"
      >
        <PorDentro m={m} bordes={bordeDe(vista).map(enPx)} nudos={nudos.map((x) => x.en)} />
        {(oculta ? [] : lineasDe(vista, f.ver ? CASILLAS : 1)).map((l, i) => (
          <Linea key={i} puntos={enPx(l)} />
        ))}
        {asas.map(({ n, asa, en }) => (
          <Linea key={`${n}-${asa}`} puntos={enPx([nudos[n]!.en, en])} aTrazos />
        ))}
      </svg>
      {nudos.map(({ en, agudo }, n) => (
        <Tirador
          key={n}
          m={m}
          en={en}
          rotulo={t('editor.pointN', { n: n + 1 })}
          elegido={f.cuales.includes(n)}
          cuadrado={agudo}
          oculto={oculta}
          alCoger={(conMas) => {
            const ya = f.cuales.includes(n);
            const cuales = !conMas
              ? ya
                ? f.cuales
                : [n]
              : ya
                ? f.cuales.filter((x) => x !== n)
                : [...f.cuales, n];
            f.setCuales(cuales);
            return cuales;
          }}
          orden={(d, cuales) => ({
            que: 'mover',
            cuales,
            dx: d[0],
            dy: d[1],
            fuente: f.fuente,
          })}
          alQuitar={(cuales) => {
            f.ordenar({ que: 'quitar', cuales });
            f.setCuales([]);
          }}
        />
      ))}
      {asas.map(({ n, asa, en }) => (
        <Tirador
          key={`${n}-${asa}`}
          m={m}
          en={en}
          rotulo={t('editor.meshHandle', { n: n + 1 })}
          pequenyo
          orden={(d, _, e) => ({
            que: 'asa',
            cuales: [n],
            asa,
            x: en[0] + d[0],
            y: en[1] + d[1],
            fuente: f.fuente,
            suelto: e.altKey,
          })}
        />
      ))}
      {esquinas.map((en, i) => (
        <Tirador
          key={`esquina${i}`}
          m={m}
          en={en}
          rotulo={t('editor.cornerN', { n: i + 1 })}
          orden={(d, _, e) => ({
            que: 'esquina',
            cuales: [i],
            x: en[0] + d[0],
            y: en[1] + d[1],
            recto: e.shiftKey,
            iman: f.iman,
            ...(tipo === 'planos' ? { fuente: f.fuente } : {}),
          })}
        />
      ))}
      {tipo === 'proyeccion' && vista.params!.modo === 1 ? (
        <Tirador
          m={m}
          en={mira(vista.params)}
          rotulo={t('editor.viewCenter')}
          alLlevar={(a, clave) => m.conCapa((p) => mirando(p, a), clave)}
        />
      ) : null}
    </>
  );
}

/** Con dos toques, un punto más donde se dan. */
const anyadirDonde =
  (m: HerramientasVivas) =>
  (e: Pick<MouseEvent, 'clientX' | 'clientY'>): void => {
    const [x, y] = m.enMarco(e);
    m.forma.ordenar({ que: 'anyadir', x, y });
  };

function DondeAnyadir({ m }: { m: HerramientasVivas }): JSX.Element {
  return (
    // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- en el panel hay un botón que hace lo mismo
    <div class="absolute inset-0" onDblClick={anyadirDonde(m)} />
  );
}

/** Lo que se anda antes de que una pulsación sea arrastrar, en píxeles. */
const SIN_QUERER = 3;

/** Lo de dentro: se tira de la foto por donde se coja, y un cuadro se mueve entero. */
function PorDentro({
  m,
  bordes,
  nudos,
}: {
  m: HerramientasVivas;
  bordes: readonly (readonly Punto[])[];
  /** Los de una malla: con Mayús se eligen los de un marco. */
  nudos: readonly Punto[];
}): JSX.Element {
  const f = m.forma;
  const [marcado, setMarcado] = useState<readonly [Punto, Punto] | null>(null);
  const arrastre = usePointerDrag<{
    g: GestoDeForma;
    de: Punto;
    marca: boolean;
    ya: boolean;
  }>({
    onMove: ({ data, dxRaw, dyRaw }, e) => {
      if (!data.ya && Math.hypot(dxRaw, dyRaw) < SIN_QUERER) return;
      data.ya = true;
      const [x, y] = data.de;
      const a = m.enMarco(e);
      if (data.marca) setMarcado([data.de, a]);
      else {
        f.pedir(data.g, { que: 'tirar', x, y, dx: a[0] - x, dy: a[1] - y, fuente: f.fuente });
      }
    },
    onEnd: ({ ya, marca, de }, e) => {
      setMarcado(null);
      // Pulsar fuera de los nudos los suelta.
      if (!ya) f.setCuales([]);
      else if (marca) {
        const a = m.enMarco(e);
        const dentro = (p: Punto) => p.every((v, i) => (v - de[i]!) * (v - a[i]!) <= 0);
        f.setCuales(nudos.flatMap((p, n) => (dentro(p) ? [n] : [])));
      }
    },
    onCancel: () => setMarcado(null),
  });
  const { w, h } = m.tx!;
  return (
    <>
      {bordes.map((b, i) => (
        <polygon
          key={i}
          points={b.map((p) => p.join(',')).join(' ')}
          fill="transparent"
          class={cx(
            'pointer-events-auto touch-none',
            nudos.length > 0 ? 'cursor-grab' : 'cursor-move',
          )}
          onPointerDown={(e) => {
            if (e.pointerType === 'mouse' && e.button !== 0) return;
            e.stopPropagation();
            const marca = e.shiftKey && nudos.length > 0;
            arrastre.iniciarArrastre(e, { g: f.gesto(), de: m.enMarco(e), marca, ya: false });
          }}
          onPointerMove={arrastre.onPointerMove}
          onPointerUp={arrastre.onPointerUp}
          onPointerCancel={arrastre.onPointerCancel}
          onLostPointerCapture={arrastre.onLostPointerCapture}
          onDblClick={nudos.length > 0 ? anyadirDonde(m) : undefined}
        />
      ))}
      {marcado ? (
        <Linea
          puntos={[
            [0, 0],
            [1, 0],
            [1, 1],
            [0, 1],
            [0, 0],
          ].map(([i, j]) => [marcado[i!]![0] * w, marcado[j!]![1] * h] as const)}
          aTrazos
        />
      ) : null}
    </>
  );
}

/** Un gesto con las flechas o arrastrando: Mayús endereza y Alt suelta el asa. */
type Tecla = Pick<PointerEvent | KeyboardEvent, 'shiftKey' | 'altKey'>;

export function Tirador({
  m,
  en,
  rotulo,
  elegido,
  cuadrado = false,
  oculto = false,
  pequenyo = false,
  color,
  como,
  alCoger = () => NINGUNO,
  orden,
  alLlevar,
  alQuitar,
}: {
  m: HerramientasVivas;
  en: Punto;
  rotulo: string;
  /** Sin él, no se elige: solo se mueve. */
  elegido?: boolean;
  cuadrado?: boolean;
  /** Solo se ve al pasar por encima o al llegar con el teclado. */
  oculto?: boolean;
  pequenyo?: boolean;
  /** De qué color es lo que se lleva. */
  color?: string;
  /** A qué no se pega. */
  como?: ComoVa;
  /** Se ha cogido, con otros si `conMas`: los que se mueven con él. */
  alCoger?: (conMas: boolean) => readonly number[];
  /** Lo que se le pide al núcleo al llevarlo a `d` de donde estaba. */
  orden?: (d: Punto, cuales: readonly number[], e: Tecla) => OrdenDeForma;
  /** Lo que se mueve sin pedírselo. */
  alLlevar?: (a: Punto, clave: string, e: Tecla) => void;
  alQuitar?: (cuales: readonly number[]) => void;
}): JSX.Element {
  const f = m.forma;
  const arrastre = usePointerDrag<{
    g: GestoDeForma;
    de: Punto;
    en: Punto;
    cuales: readonly number[];
    pide: typeof orden;
  }>({
    onMove: ({ data: { g, de, en: estaba, cuales, pide } }, e) => {
      const [x, y] = m.enMarco(e);
      // Lo que se pega es el punto, y no el puntero que lo lleva.
      const a = m.ayudas.punto(e, [estaba[0] + x - de[0], estaba[1] + y - de[1]], como);
      const d = [a[0] - estaba[0], a[1] - estaba[1]] as const;
      if (pide) f.pedir(g, pide(d, cuales, e));
      else alLlevar?.(a, g.clave, e);
    },
  });
  return (
    <button
      type="button"
      aria-label={rotulo}
      {...(elegido === undefined ? {} : { 'aria-pressed': elegido })}
      class={cx(
        ASA,
        'sytue-focus-ring rounded-full',
        oculto && 'opacity-0 hover:opacity-100 focus-visible:opacity-100',
      )}
      style={{ left: `${en[0] * 100}%`, top: `${en[1] * 100}%` }}
      onPointerDown={(e) => {
        if (e.pointerType === 'mouse' && e.button !== 0) return;
        e.stopPropagation();
        const cuales = alCoger(e.shiftKey);
        arrastre.iniciarArrastre(e, { g: f.gesto(), de: m.enMarco(e), en, cuales, pide: orden });
      }}
      onPointerMove={arrastre.onPointerMove}
      onPointerUp={arrastre.onPointerUp}
      onPointerCancel={arrastre.onPointerCancel}
      onLostPointerCapture={arrastre.onLostPointerCapture}
      onClick={(e) => {
        // Con el teclado; el ratón ya lo ha elegido al pulsar.
        if (e.detail === 0) alCoger(true);
      }}
      onKeyDown={(e) => {
        const paso = e.shiftKey ? 0.05 : 0.01;
        const d = FLECHAS[e.key]?.map((v) => v * paso) as unknown as Punto | undefined;
        if (d) {
          const con = elegido === false ? alCoger(false) : f.cuales;
          const sin = { shiftKey: false, altKey: false };
          if (orden) f.ordenar(orden(d, con, sin), `flechas${rotulo}`);
          else alLlevar?.([en[0] + d[0], en[1] + d[1]], 'flechas', sin);
        } else if (alQuitar && (e.key === 'Delete' || e.key === 'Backspace')) {
          alQuitar(elegido ? f.cuales : alCoger(false));
        } else return;
        e.preventDefault();
        e.stopPropagation();
      }}
    >
      <span
        class={cx(
          PUNTO_DE_ASA,
          cuadrado && 'rounded-none',
          pequenyo && 'size-2',
          elegido && 'ring-primary ring-2',
          color && 'ring-1 ring-white',
        )}
        style={color ? { background: color } : undefined}
      />
    </button>
  );
}
const NINGUNO: readonly number[] = [];

const FLECHAS: Record<string, Punto> = {
  ArrowLeft: [-1, 0],
  ArrowRight: [1, 0],
  ArrowUp: [0, -1],
  ArrowDown: [0, 1],
};
