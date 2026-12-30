/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos que no son de un número: la curva, la fórmula, los pesos y las cosas que una capa
 * lleva varias veces —puntos, luces, tramas—, que se eligen también sobre la foto o en la de
 * sus ondas.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { Button, Icon, Input, SegmentedControl, Textarea } from '@sytue/ui';
import { enFichas, type Mando } from '../editor/catalogo.js';
import { ondaEn, sitioDeOnda } from '../editor/espectro.js';
import { ponerPixeles } from '../editor/geometria.js';
import { espectroEnNucleo, falloDeFormula, type Espectro } from '../editor/nucleo.js';
import { redondeado, type Punto } from '../editor/pincelada.js';
import { MAX_TEXTO, textoGuardable, type Paso, type Receta } from '../editor/receta.js';
import { hasta } from '../editor/sueltas.js';
import type { T } from '../i18n/index.js';
import { Fila } from './Campos.js';
import { CurvaEditable, iguales, PLANA } from './CurvaEditable.js';
import { Mandos } from './Mandos.js';
import type { HerramientasVivas } from './useHerramientas.js';

interface Suyos {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
  capa: Paso;
  receta: Receta;
}
type De<Q extends Mando['que']> = Suyos & { mando: Mando & { que: Q } };

export function MandoDeFiltro({ mando, ...de }: Suyos & { mando: Mando }): JSX.Element | null {
  switch (mando.que) {
    case 'curva':
      return <Curva {...de} mando={mando} />;
    case 'formula':
      return <Formula {...de} mando={mando} />;
    case 'matriz':
      return <Pesos {...de} />;
    case 'fichas':
      return <Fichas {...de} mando={mando} />;
    default:
      return null;
  }
}

function Curva({ t, m, capa, mando }: De<'curva'>): JSX.Element {
  return (
    <CurvaEditable
      t={t}
      puntos={capa.puntos ?? PLANA}
      alCambiar={(puntos, clave) =>
        m.conCapa(
          ({ puntos: _, ...p }) =>
            mando.opcional && iguales(puntos, PLANA) ? p : { ...p, puntos },
          clave,
        )
      }
    />
  );
}

// ── Fórmula ─────────────────────────────────────────────────────────────────

function Formula({ t, m, capa, mando }: De<'formula'>): JSX.Element {
  const id = useId();
  const { tipo, texto = '', params } = capa;
  const espacio = params?.espacio ?? 0;
  const [mal, setMal] = useState<{ linea: number; columna: number } | null>(null);
  // Mal escrita la capa no hace nada: se guarda igual, que a medias está siempre.
  useEffect(() => {
    let vivo = true;
    const espera = setTimeout(() => {
      falloDeFormula(tipo, texto, espacio).then(
        (x) => vivo && setMal(x),
        () => undefined,
      );
    }, 250);
    return () => {
      vivo = false;
      clearTimeout(espera);
    };
  }, [tipo, texto, espacio]);
  return (
    <div class="flex flex-col gap-1 text-sm">
      <label htmlFor={id}>{t('editor.formula')}</label>
      <Textarea
        id={id}
        rows={4}
        spellcheck={false}
        autocapitalize="off"
        class="font-mono text-xs pointer-coarse:text-base"
        maxLength={MAX_TEXTO}
        invalid={mal !== null}
        aria-describedby={`${id}-mal ${id}-con`}
        value={texto}
        onInput={(e) => {
          const nuevo = textoGuardable(e.currentTarget.value);
          // Aplicar una foto sin fórmula es ponerla tal cual: borrarla es no llevar ninguna.
          m.conCapa(({ texto: _, ...p }) => {
            return p.tipo === 'aplicar' && !nuevo.trim() ? p : { ...p, texto: nuevo };
          }, 'formula');
        }}
      />
      <p id={`${id}-mal`} role="status" class="text-danger-text text-xs">
        {mal ? t('editor.formulaBad', { line: mal.linea, column: mal.columna }) : ''}
      </p>
      <p id={`${id}-con`} class="text-text-muted text-xs">
        {t('editor.formulaNames', { names: mando.variables[espacio] ?? mando.variables[0]! })}
      </p>
    </div>
  );
}

// ── Pesos ───────────────────────────────────────────────────────────────────

/** Los mismos pesos en otra cuadrícula: el del centro sigue en el centro. */
function enCuadricula(pesos: readonly number[], lado: number): number[] {
  const antes = Math.sqrt(pesos.length);
  const d = (antes - lado) / 2;
  return Array.from({ length: lado * lado }, (_, i) => {
    const [x, y] = [(i % lado) + d, Math.floor(i / lado) + d];
    return x < 0 || y < 0 || x >= antes || y >= antes ? 0 : pesos[y * antes + x]!;
  });
}

function Pesos({ t, m, capa }: Suyos): JSX.Element {
  const pesos = capa.puntos ?? [];
  const lado = Math.sqrt(pesos.length);
  return (
    <div class="flex flex-col gap-2 text-sm" role="group" aria-label={t('editor.kernel')}>
      <span aria-hidden="true">{t('editor.kernel')}</span>
      <SegmentedControl
        aria-label={t('editor.size')}
        size="sm"
        rejilla={2}
        valor={String(lado)}
        opciones={[
          { valor: '3', rotulo: '3 × 3' },
          { valor: '5', rotulo: '5 × 5' },
        ]}
        onChange={(x) => m.conCapa((p) => ({ ...p, puntos: enCuadricula(pesos, Number(x)) }))}
      />
      <div class="grid gap-1" style={{ gridTemplateColumns: `repeat(${lado}, minmax(0, 1fr))` }}>
        {pesos.map((v, i) => (
          <Input
            key={`${lado}-${i}`}
            type="number"
            size="sm"
            step="any"
            min={-100}
            max={100}
            aria-label={t('editor.kernelCell', {
              row: Math.floor(i / lado) + 1,
              column: (i % lado) + 1,
            })}
            class="[appearance:textfield] px-1 text-center tabular-nums [&::-webkit-inner-spin-button]:appearance-none"
            value={v}
            onFocus={(e) => e.currentTarget.select()}
            onInput={(e) => {
              // «-» o nada: aún se está escribiendo.
              const nuevo = e.currentTarget.valueAsNumber;
              if (!Number.isFinite(nuevo)) return;
              const cabe = redondeado(Math.min(100, Math.max(-100, nuevo)));
              m.conCapa((p) => ({ ...p, puntos: (p.puntos ?? []).with(i, cabe) }), `peso${i}`);
            }}
          />
        ))}
      </div>
    </div>
  );
}

// ── Puntos, luces y tramas ──────────────────────────────────────────────────

function Fichas({ t, locale, m, capa, receta, mando }: De<'fichas'>): JSX.Element {
  const { una, anyadir, nueva, minimo, maximo, mandos, espectro } = mando;
  const fichas = enFichas(capa.puntos, nueva.length);
  const con = (como: (f: number[][]) => (readonly number[])[], clave?: string) =>
    m.conCapa(({ puntos: antes, ...p }) => {
      const puntos = como(enFichas(antes, nueva.length)).flat();
      return puntos.length > 0 ? { ...p, puntos } : p;
    }, clave);
  const poner = (ficha: readonly number[]) => {
    con((f) => [...f, ficha]);
    m.setFicha(fichas.length);
  };
  return (
    <>
      {espectro ? (
        <Ondas
          t={t}
          m={m}
          debajo={hasta(receta, m.elegida!)}
          fichas={fichas}
          alElegir={m.setFicha}
          alAnyadir={
            fichas.length < maximo ? ([u, v]) => poner([u, v, ...nueva.slice(2)]) : undefined
          }
        />
      ) : null}
      {fichas.map((f, i) => {
        const nombre = t(una, { n: i + 1 });
        return (
          <Fila
            key={i}
            nombre={nombre}
            abierta={m.ficha === i}
            alAbrir={() => m.setFicha(m.ficha === i ? null : i)}
            quitar={fichas.length > minimo ? t('editor.removeNamed', { name: nombre }) : undefined}
            alQuitar={() => {
              con((x) => x.toSpliced(i, 1));
              m.setFicha(null);
            }}
          >
            <Mandos
              t={t}
              locale={locale}
              prefijo={`ficha${i}`}
              mandos={mandos}
              de={{ params: Object.fromEntries(f.map((v, p) => [String(p), v])) }}
              alCambiar={(cambios, clave) =>
                con(
                  (x) =>
                    x.with(
                      i,
                      x[i]!.map((v, p) => cambios[p] ?? v),
                    ),
                  `ficha${i}-${clave}`,
                )
              }
            />
          </Fila>
        );
      })}
      {fichas.length < maximo ? (
        <Button
          variant="ghost"
          size="sm"
          class="self-start"
          leadingIcon={<Icon name="plus" />}
          onClick={() => poner(nueva)}
        >
          {t(anyadir)}
        </Button>
      ) : null}
    </>
  );
}

/** Las ondas de lo que hay debajo de la capa. Tocar una la añade; tocar una puesta la elige. */
function Ondas({
  t,
  m,
  debajo,
  fichas,
  alElegir,
  alAnyadir,
}: {
  t: T;
  m: HerramientasVivas;
  debajo: Receta;
  fichas: readonly (readonly number[])[];
  alElegir: (i: number) => void;
  alAnyadir: ((onda: Punto) => void) | undefined;
}): JSX.Element {
  const lienzo = useRef<HTMLCanvasElement>(null);
  const [visto, setVisto] = useState<Espectro | null>(null);
  const { fuente } = m;
  const clave = JSON.stringify(debajo);
  useEffect(() => {
    if (!fuente) return;
    let vivo = true;
    // Sin él quedan los deslizadores; que no hay motor lo dice la mesa.
    espectroEnNucleo(fuente, debajo).then(
      (x) => vivo && setVisto(x),
      () => undefined,
    );
    return () => {
      vivo = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave es la receta
  }, [fuente, clave]);
  useEffect(() => {
    if (visto && lienzo.current) ponerPixeles(lienzo.current, visto.plano);
  }, [visto]);
  const alTocar = (e: PointerEvent & { currentTarget: HTMLElement }) => {
    if (!visto) return;
    const r = e.currentTarget.getBoundingClientRect();
    const aqui: Punto = [(e.clientX - r.left) / r.width, (e.clientY - r.top) / r.height];
    const puesta = fichas.findIndex(([u, v, radio]) =>
      [1, -1].some((lado) => {
        const [x, y] = sitioDeOnda(visto.ondas, [lado * u!, lado * v!]);
        return Math.hypot(x - aqui[0], y - aqui[1]) <= Math.max(0.03, radio! / visto.ondas);
      }),
    );
    if (puesta >= 0) alElegir(puesta);
    else alAnyadir?.(ondaEn(visto, aqui));
  };
  return (
    <>
      {/* oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- con el teclado, el botón de añadir y sus deslizadores */}
      <div
        aria-hidden="true"
        class="bg-bg-subtle relative aspect-square w-full cursor-crosshair overflow-hidden rounded-sm"
        onPointerDown={alTocar}
      >
        <canvas ref={lienzo} class="absolute inset-0 size-full" />
        {visto ? (
          <svg
            viewBox={`${-visto.ondas / 2} ${-visto.ondas / 2} ${visto.ondas} ${visto.ondas}`}
            class="absolute inset-0 size-full"
          >
            {fichas.flatMap(([u, v, radio], i) =>
              [1, -1].map((lado) => (
                <circle
                  key={`${i}${lado}`}
                  cx={lado * u!}
                  cy={lado * v!}
                  r={Math.max(visto.ondas / 60, radio!)}
                  fill="none"
                  class={i === m.ficha ? 'stroke-primary' : 'stroke-white'}
                  stroke-width="2"
                  vector-effect="non-scaling-stroke"
                />
              )),
            )}
          </svg>
        ) : null}
      </div>
      <p class="text-text-muted text-xs">{t('editor.spectrum')}</p>
    </>
  );
}
