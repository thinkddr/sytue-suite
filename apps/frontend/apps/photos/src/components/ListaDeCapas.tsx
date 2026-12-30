/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La lista de capas: arriba, la que está encima; dentro de cada grupo, las suyas. Con el
 * ratón se arrastran a su sitio, y con Mayús o Ctrl se eligen varias; el menú de cada una
 * hace lo mismo con el teclado y con el dedo.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import {
  cx,
  Dropdown,
  Icon,
  IconButton,
  Input,
  MenuItem,
  MenuSeparator,
  Popover,
  usePointerDrag,
  usePrompt,
} from '@sytue/ui';
import { ETIQUETAS, ICONO, ROTULO, ROTULO_COMPARTIDO } from '../editor/catalogo.js';
import { esDeCurvas } from '../editor/nudos.js';
import { esBorrador } from '../editor/pintando.js';
import { MAX_NOMBRE, nombreLimpio, type Consulta } from '../editor/compuestas.js';
import { esCapa, type Paso, type Receta } from '../editor/receta.js';
import { esContenedor } from '../editor/retoques.js';
import {
  agrupadas,
  aplicado,
  cabeEn,
  COMPARTIDO,
  conEstado,
  conSueltas,
  cumple,
  desagrupada,
  desenlazada,
  duplicada,
  enlazadas,
  esDesagrupable,
  llevada,
  movida,
  sacada,
  sinEstado,
  sitioDe,
  sueltasDe,
  tiposDe,
  vecinaDe,
  type Compartido,
  type Donde,
  type Suelta,
} from '../editor/sueltas.js';
import { FORMAS } from '../editor/catalogo-formas.js';
import { cualEs } from '../editor/trazando.js';
import { esCompuesta } from '../editor/trazado.js';
import type { T } from '../i18n/index.js';
import { Lista, Opcion } from './Campos.js';
import { GrupoDeMenu, Marcable } from './MenuDeOpciones.js';
import type { HistorialVivo } from './useHistorial.js';
import type { HerramientasVivas } from './useHerramientas.js';

export const nombreDe = (t: T, p: Paso): string =>
  p.nombre || (p.tipo === 'texto' && p.texto?.trim()) || t(rotuloDeCapa(p));

/** Las dos mitades de una separación son grupos, y se llaman por lo que llevan. */
const rotuloDeCapa = (p: Paso) => {
  if (p.tipo === 'grupo' && p.params?.alta !== undefined) {
    return p.params.alta ? 'editor.groupDetail' : 'editor.lightAndColor';
  }
  if (p.tipo === 'trazado') {
    const forma = cualEs(p);
    if (forma) return FORMAS[forma].rotulo;
    return esCompuesta(p) ? 'editor.compound' : 'editor.curve';
  }
  if (esBorrador(p)) return 'editor.eraser';
  return p.eje === 'v' ? 'editor.flipV' : ROTULO[p.tipo];
};

interface Fila extends Suelta {
  n: number;
}

/** De arriba abajo: lo último de cada lista, primero, y el retoque debajo de todo. */
function filasDe(r: Receta, plegados: ReadonlySet<string>): Fila[] {
  const todas = sueltasDe(r).map((s, n) => ({ ...s, n }));
  const dentro = (de: readonly number[]): Fila[] =>
    todas
      .filter((f) => f.ruta.length === de.length + 1 && de.every((x, i) => x === f.ruta[i]))
      .sort((a, b) => Number(esCapa(b.paso)) - Number(esCapa(a.paso)) || b.n - a.n)
      .flatMap((f) => [f, ...(plegados.has(f.ruta.join('.')) ? [] : dentro(f.ruta))]);
  return dentro([]);
}

export function ListaDeCapas({
  t,
  h,
  m,
}: {
  t: T;
  h: HistorialVivo;
  m: HerramientasVivas;
}): JSX.Element {
  const { receta } = h;
  const { sueltas, elegidas } = m;
  const [plegados, setPlegados] = useState<ReadonlySet<string>>(new Set());
  const [buscada, setBuscada] = useState<Consulta>({});
  const { preguntar, dialogo } = usePrompt();
  const nombre = (p: Paso) => nombreDe(t, p);
  const filtrando = Object.values(buscada).some((x) => x !== undefined && x !== '');
  const filas = filtrando
    ? sueltas
        .map((s, n) => ({ ...s, n }))
        .filter((f) => cumple(f.paso, buscada, nombre))
        .toReversed()
    : filasDe(receta, plegados);

  // Arrastrar: dónde caería, y sobre qué fila.
  const [caida, setCaida] = useState<{ n: number; donde: Donde } | null>(null);
  const arrastrada = useRef(false);
  const lista = useRef<HTMLUListElement>(null);
  const arrastre = usePointerDrag<number>({
    // El panel entero es lo que se desplaza: la lista crece con sus capas.
    scrollContainer: () => lista.current?.closest<HTMLElement>('.overflow-y-auto') ?? null,
    onMove: ({ data, dyRaw }, e) => {
      if (!arrastrada.current && Math.abs(dyRaw) < 5) return;
      arrastrada.current = true;
      const fila = document
        .elementFromPoint(e.clientX, e.clientY)
        ?.closest<HTMLElement>('[data-capa]');
      const n = Number(fila?.dataset.capa ?? Number.NaN);
      const otra = sueltas[n];
      if (!fila || !otra || n === data) {
        setCaida(null);
        return;
      }
      const { top, height } = fila.getBoundingClientRect();
      const y = (e.clientY - top) / height;
      const donde =
        esContenedor(otra.paso) && y > 0.3 && y < 0.75 ? 'dentro' : y < 0.5 ? 'encima' : 'debajo';
      setCaida(llevada(receta, data, n, donde) === receta ? null : { n, donde });
    },
    onEnd: (n) => {
      if (caida) poner(llevada(receta, n, caida.n, caida.donde), sueltas[n]!.paso);
      setCaida(null);
    },
    onCancel: () => setCaida(null),
  });

  /** Deja otra receta, con esa capa elegida. */
  const poner = (r: Receta, paso: Paso | null) => {
    if (r === receta) return;
    h.cambiar(() => r);
    m.elegir(paso && sitioDe(r, paso));
  };
  const elegir = (n: number, e: MouseEvent) => {
    if (arrastrada.current) {
      arrastrada.current = false;
      return;
    }
    if (e.shiftKey && elegidas.length > 0) {
      const orden = filas.map((f) => f.n);
      const [a, b] = [orden.indexOf(elegidas[0]!), orden.indexOf(n)];
      const tramo = orden.slice(Math.min(a, b), Math.max(a, b) + 1);
      m.elegirVarias([elegidas[0]!, ...tramo.filter((x) => x !== elegidas[0])]);
    } else if (e.ctrlKey || e.metaKey || e.shiftKey) {
      m.elegirVarias(alternada(elegidas, n));
    } else m.elegir(elegidas.length === 1 && n === m.elegida ? null : n);
  };
  const renombrar = async (n: number) => {
    const p = sueltas[n]!.paso;
    const nuevo = await preguntar({
      mensaje: t('editor.layerName'),
      titulo: t('editor.layerRename'),
      valor: nombre(p),
    });
    if (nuevo === null) return;
    h.cambiar((r) =>
      conSueltas(r, [n], ({ nombre: _, ...q }) => ({ ...q, nombre: nombreLimpio(nuevo) })),
    );
  };

  return (
    <>
      {sueltas.length > 1 ? (
        <Barra
          t={t}
          h={h}
          buscada={filtrando ? buscada : null}
          alBuscar={setBuscada}
          preguntar={preguntar}
        />
      ) : null}
      <ul ref={lista} class="border-border-subtle divide-border-subtle divide-y rounded-md border">
        {filas.map(({ paso, ruta, n }) => {
          const clave = ruta.join('.');
          const plegado = plegados.has(clave);
          const elegida = elegidas.includes(n);
          const etiqueta = ETIQUETAS[(paso.etiqueta ?? 0) - 1];
          const cae = caida?.n === n ? caida.donde : null;
          return (
            <li
              key={n}
              data-capa={n}
              class={cx(
                'relative flex items-center gap-1 px-1 first:rounded-t-md last:rounded-b-md',
                elegida && 'bg-selected',
                cae === 'dentro' && 'ring-primary ring-2 ring-inset',
              )}
              style={filtrando ? undefined : { paddingInlineStart: `${ruta.length - 0.75}rem` }}
            >
              {cae && cae !== 'dentro' ? (
                <span
                  aria-hidden="true"
                  class={cx(
                    'bg-primary absolute inset-x-0 z-10 h-0.5',
                    cae === 'encima' ? '-top-px' : '-bottom-px',
                  )}
                />
              ) : null}
              <IconButton
                size="sm"
                label={t(paso.oculto ? 'editor.layerShow' : 'editor.layerHide', {
                  name: nombre(paso),
                })}
                onClick={() =>
                  h.cambiar((r) =>
                    conSueltas(r, elegida ? elegidas : [n], (p) => conVer(p, paso.oculto === true)),
                  )
                }
              >
                <Icon name={paso.oculto ? 'ojoOff' : 'ojo'} size={16} />
              </IconButton>
              {esContenedor(paso) && !filtrando ? (
                <IconButton
                  size="sm"
                  label={t(plegado ? 'editor.groupExpand' : 'editor.groupCollapse', {
                    name: nombre(paso),
                  })}
                  aria-expanded={!plegado}
                  onClick={() => {
                    const otros = new Set(plegados);
                    if (!otros.delete(clave)) otros.add(clave);
                    setPlegados(otros);
                  }}
                >
                  <Icon name={plegado ? 'chevronRight' : 'chevronDown'} size={16} />
                </IconButton>
              ) : null}
              <button
                type="button"
                aria-pressed={elegida}
                onClick={(e) => elegir(n, e)}
                onDblClick={() => void renombrar(n)}
                onPointerDown={(e) => {
                  arrastrada.current = false;
                  if (e.pointerType !== 'touch' && !filtrando && !paso.bloqueo) {
                    e.currentTarget.focus();
                    arrastre.iniciarArrastre(e, n);
                  }
                }}
                onPointerMove={arrastre.onPointerMove}
                onPointerUp={arrastre.onPointerUp}
                onPointerCancel={arrastre.onPointerCancel}
                onLostPointerCapture={arrastre.onLostPointerCapture}
                class={cx(
                  'sytue-focus-ring flex min-w-0 flex-1 items-center gap-2 rounded-sm py-1.5 text-left text-sm select-none pointer-coarse:min-h-[max(44px,2.75rem)]',
                  elegida ? 'text-primary-text font-medium' : 'text-text',
                  paso.oculto && 'opacity-60',
                )}
              >
                {etiqueta ? (
                  <span
                    role="img"
                    aria-label={t(etiqueta.rotulo)}
                    class="border-border size-2.5 shrink-0 rounded-full border"
                    style={{ background: etiqueta.color }}
                  />
                ) : null}
                <Icon
                  name={
                    (esBorrador(paso) && 'goma') ||
                    (esDeCurvas(paso) && 'pluma') ||
                    (ICONO[paso.tipo] ?? 'capas')
                  }
                  size={16}
                  class="shrink-0"
                />
                <span class="truncate">{nombre(paso)}</span>
                {paso.recorta ? <Marca icono="clip" rotulo={t('editor.layerClipped')} /> : null}
                {paso.enlace ? <Marca icono="link" rotulo={t('editor.layerLinked')} /> : null}
                {paso.bloqueo ? <Marca icono="lock" rotulo={t('editor.layerLocked')} /> : null}
                {paso.siniman ? <Marca icono="imanOff" rotulo={t('editor.layerNoSnap')} /> : null}
              </button>
              <MenuDeCapa
                t={t}
                h={h}
                m={m}
                n={n}
                paso={paso}
                cuales={elegida ? elegidas : [n]}
                poner={poner}
                renombrar={() => void renombrar(n)}
              />
            </li>
          );
        })}
      </ul>
      {filas.length === 0 ? <p class="text-text-muted text-sm">{t('editor.layersNone')}</p> : null}
      {dialogo}
    </>
  );
}

function Marca({ icono, rotulo }: { icono: 'clip' | 'link' | 'lock' | 'imanOff'; rotulo: string }) {
  return (
    <span class="text-text-muted shrink-0" role="img" aria-label={rotulo} title={rotulo}>
      <Icon name={icono} size={14} />
    </span>
  );
}

function conVer({ oculto: _, ...p }: Paso, seVe: boolean): Paso {
  return seVe ? p : { ...p, oculto: true };
}

const alternada = (elegidas: readonly number[], n: number): number[] =>
  elegidas.includes(n) ? elegidas.filter((x) => x !== n) : [...elegidas, n];

const alternado = (p: Paso, campo: 'recorta' | 'bloqueo' | 'siniman'): Paso => {
  const { [campo]: puesto, ...resto } = p;
  return puesto ? resto : { ...resto, [campo]: true };
};

/** Las que ponen algo encima de la foto, y a eso se puede pegar lo demás. */
const ES_OBJETO: readonly Paso['tipo'][] = ['texto', 'forma', 'trazado', 'imagen', 'grupo'];

/** Lo que se le hace a una capa, o a todas las elegidas si es una de ellas. */
function MenuDeCapa({
  t,
  h,
  m,
  n,
  paso,
  cuales,
  poner,
  renombrar,
}: {
  t: T;
  h: HistorialVivo;
  m: HerramientasVivas;
  n: number;
  paso: Paso;
  cuales: readonly number[];
  poner: (r: Receta, paso: Paso | null) => void;
  renombrar: () => void;
}): JSX.Element {
  const rotulo = t('editor.layerOptions', { name: nombreDe(t, paso) });
  const capa = esCapa(paso);
  const { receta } = h;
  /** El grupo de al lado en el que cabría. */
  const alLado = ([-1, 1] as const)
    .map((hacia) => vecinaDe(receta, n, hacia))
    .find((v) => v !== null && cabeEn(m.sueltas[v]!.paso, paso));
  return (
    <Dropdown
      label={rotulo}
      align="end"
      cierraAlElegir
      trigger={(props) => (
        <IconButton {...props} size="sm" label={rotulo}>
          <Icon name="ellipsis" size={16} />
        </IconButton>
      )}
    >
      {/* Con el dedo no hay Ctrl: así se eligen varias. */}
      <Marcable
        puesta={m.elegidas.includes(n)}
        onClick={() => m.elegirVarias(alternada(m.elegidas, n))}
      >
        {t('gallery.select')}
      </Marcable>
      <MenuSeparator />
      {([1, -1] as const).map((hacia) => (
        <MenuItem
          key={hacia}
          icon={<Icon name={hacia === 1 ? 'chevronUp' : 'chevronDown'} size={16} />}
          disabled={paso.bloqueo || vecinaDe(receta, n, hacia) === null}
          onClick={() => poner(movida(receta, n, hacia), paso)}
        >
          {t(hacia === 1 ? 'editor.layerUp' : 'editor.layerDown')}
        </MenuItem>
      ))}
      {alLado === undefined || alLado === null ? null : (
        <MenuItem
          disabled={paso.bloqueo}
          onClick={() => poner(llevada(receta, n, alLado, 'dentro'), paso)}
        >
          {t('editor.layerIntoGroup')}
        </MenuItem>
      )}
      {m.sueltas[n]!.ruta.length > 1 ? (
        <MenuItem disabled={paso.bloqueo} onClick={() => poner(sacada(receta, n), paso)}>
          {t('editor.layerOutOfGroup')}
        </MenuItem>
      ) : null}
      <MenuSeparator />
      <MenuItem icon={<Icon name="pen" size={16} />} onClick={renombrar}>
        {t('editor.layerRename')}
      </MenuItem>
      <MenuItem
        icon={<Icon name="copies" size={16} />}
        onClick={() => {
          let ultima: Paso | null = null;
          const r = cuales
            .toSorted((a, b) => b - a)
            .reduce((x, i) => {
              const [con, copia] = duplicada(x, i);
              ultima ??= copia;
              return con;
            }, receta);
          poner(r, ultima);
        }}
      >
        {t('editor.layerDuplicate')}
      </MenuItem>
      {capa ? (
        <>
          <MenuItem
            icon={<Icon name="cajas" size={16} />}
            onClick={() => poner(...agrupadas(receta, cuales))}
          >
            {t('editor.groupLayers')}
          </MenuItem>
          {esDesagrupable(paso) ? (
            <MenuItem disabled={paso.bloqueo} onClick={() => poner(desagrupada(receta, n), null)}>
              {t('editor.ungroup')}
            </MenuItem>
          ) : null}
          <MenuSeparator />
          <Marcable
            puesta={!!paso.recorta}
            onClick={() => h.cambiar((r) => conSueltas(r, cuales, (p) => alternado(p, 'recorta')))}
          >
            {t('editor.layerClip')}
          </Marcable>
          <Marcable
            puesta={m.aislando && n === m.elegida}
            onClick={() => {
              m.setAislando(!(m.aislando && n === m.elegida));
              m.elegir(n);
            }}
          >
            {t('editor.layerIsolate')}
          </Marcable>
        </>
      ) : null}
      <Marcable
        puesta={!!paso.bloqueo}
        onClick={() =>
          h.cambiar((r) =>
            conSueltas(r, cuales, (p) =>
              !!p.bloqueo === !!paso.bloqueo ? alternado(p, 'bloqueo') : p,
            ),
          )
        }
      >
        {t('editor.layerLock')}
      </Marcable>
      {ES_OBJETO.includes(paso.tipo) ? (
        <Marcable
          puesta={!!paso.siniman}
          onClick={() =>
            h.cambiar((r) =>
              conSueltas(r, cuales, (p) =>
                !!p.siniman === !!paso.siniman ? alternado(p, 'siniman') : p,
              ),
            )
          }
        >
          {t('editor.layerNoSnap')}
        </Marcable>
      ) : null}
      {paso.enlace ? (
        <>
          <MenuItem
            icon={<Icon name="link" size={16} />}
            onClick={() => poner(desenlazada(receta, n), null)}
          >
            {t('editor.layerUnlink')}
          </MenuItem>
          <GrupoDeMenu rotulo={t('editor.layerNotShared')}>
            {COMPARTIDO.map((x) => (
              <Marcable
                key={x}
                puesta={!!paso.propios?.includes(x)}
                onClick={() => h.cambiar((r) => conSueltas(r, [n], (p) => conPropio(p, x)))}
              >
                {t(ROTULO_COMPARTIDO[x])}
              </Marcable>
            ))}
          </GrupoDeMenu>
        </>
      ) : cuales.length > 1 ? (
        <MenuItem
          icon={<Icon name="link" size={16} />}
          onClick={() => h.cambiar((r) => enlazadas(r, cuales))}
        >
          {t('editor.layerLink')}
        </MenuItem>
      ) : null}
      <GrupoDeMenu rotulo={t('editor.layerTag')}>
        <div class="flex flex-wrap px-1.5 pb-1">
          {([null, ...ETIQUETAS] as const).map((e, i) => {
            const nombre = t(e?.rotulo ?? 'editor.tagNone');
            return (
              <MenuItem
                key={nombre}
                role="menuitemradio"
                aria-checked={(paso.etiqueta ?? 0) === i}
                aria-label={nombre}
                title={nombre}
                class="aria-checked:bg-selected !w-auto !p-1.5"
                onClick={() =>
                  h.cambiar((r) =>
                    conSueltas(r, cuales, ({ etiqueta: _, ...p }) =>
                      i ? { ...p, etiqueta: i } : p,
                    ),
                  )
                }
              >
                <span
                  class="border-border-strong block size-4 rounded-full border"
                  style={e ? { background: e.color } : undefined}
                />
              </MenuItem>
            );
          })}
        </div>
      </GrupoDeMenu>
      <MenuSeparator />
      <MenuItem
        icon={<Icon name="trash" size={16} />}
        danger
        disabled={cuales.every((i) => m.sueltas[i]!.paso.bloqueo)}
        onClick={() =>
          poner(
            conSueltas(receta, cuales, (p) => (p.bloqueo ? p : null)),
            null,
          )
        }
      >
        {t('editor.layerDelete')}
      </MenuItem>
    </Dropdown>
  );
}

function conPropio({ propios = [], ...p }: Paso, que: Compartido): Paso {
  const nuevos = propios.includes(que) ? propios.filter((x) => x !== que) : [...propios, que];
  return nuevos.length > 0 ? { ...p, propios: nuevos } : p;
}

/** Buscar entre las capas, y las combinaciones guardadas de capas a la vista. */
function Barra({
  t,
  h,
  buscada,
  alBuscar,
  preguntar,
}: {
  t: T;
  h: HistorialVivo;
  /** `null`: no se está buscando nada. */
  buscada: Consulta | null;
  alBuscar: (c: Consulta) => void;
  preguntar: ReturnType<typeof usePrompt>['preguntar'];
}): JSX.Element {
  const c = buscada ?? {};
  const { receta } = h;
  const estados = receta.estados ?? [];
  const con = (mas: { [K in keyof Consulta]?: Consulta[K] | undefined }) =>
    alBuscar(
      Object.fromEntries(
        Object.entries({ ...c, ...mas }).filter(([, v]) => v !== undefined && v !== ''),
      ),
    );
  const guardar = async () => {
    const nombre = (
      await preguntar({
        mensaje: t('editor.stateName'),
        titulo: t('editor.stateSave'),
        ...(estados.length > 0
          ? {
              permitirVacio: false,
              elegir: { rotulo: t('editor.states'), opciones: estados.map((e) => e.nombre) },
            }
          : {}),
      })
    )?.trim();
    if (!nombre) return;
    const corto = Array.from(nombre).slice(0, MAX_NOMBRE).join('');
    h.cambiar((r) => conEstado(r, corto, buscada ? { ...c, resto: true } : undefined));
  };
  return (
    <div class="flex items-center gap-1">
      <Input
        type="search"
        size="sm"
        aria-label={t('editor.layerSearch')}
        placeholder={t('editor.layerSearch')}
        class="min-w-0 flex-1"
        value={c.nombre ?? ''}
        onInput={(e) => con({ nombre: e.currentTarget.value })}
      />
      <Popover
        label={t('editor.layerFilter')}
        align="end"
        trigger={(props) => (
          <IconButton
            {...props}
            size="sm"
            label={t('editor.layerFilter')}
            pressed={!!buscada && (c.tipo ?? c.etiqueta ?? c.bloqueo) !== undefined}
          >
            <Icon name="tag" size={16} />
          </IconButton>
        )}
      >
        <div class="flex w-64 max-w-full flex-col gap-3 p-1">
          <Lista
            rotulo={t('editor.layerKind')}
            valor={c.tipo ?? ''}
            opciones={[
              { valor: '', rotulo: t('editor.layerAny') },
              ...tiposDe(receta).map((x) => ({ valor: x, rotulo: t(ROTULO[x]) })),
            ]}
            alCambiar={(x) => con({ tipo: (x || undefined) as Consulta['tipo'] })}
          />
          <Lista
            rotulo={t('editor.layerTag')}
            valor={c.etiqueta === undefined ? '' : String(c.etiqueta)}
            opciones={[
              { valor: '', rotulo: t('editor.layerAny') },
              { valor: '0', rotulo: t('editor.tagNone') },
              ...ETIQUETAS.map((e, i) => ({ valor: String(i + 1), rotulo: t(e.rotulo) })),
            ]}
            alCambiar={(x) => con({ etiqueta: x === '' ? undefined : Number(x) })}
          />
          <div>
            <Opcion
              puesta={c.bloqueo === true}
              alPulsar={() => con({ bloqueo: c.bloqueo ? undefined : true })}
            >
              {t('editor.layerLocked')}
            </Opcion>
          </div>
        </div>
      </Popover>
      {h.deFrente ? null : (
        <Dropdown
          label={t('editor.states')}
          align="end"
          cierraAlElegir
          trigger={(props) => (
            <IconButton {...props} size="sm" label={t('editor.states')}>
              <Icon name="album" size={16} />
            </IconButton>
          )}
        >
          {estados.map((e) => (
            <MenuItem
              key={e.nombre}
              icon={<Icon name={e.consulta ? 'search' : 'ojo'} size={16} />}
              onClick={() => h.cambiar((r) => aplicado(r, e.nombre, (p) => nombreDe(t, p)))}
            >
              <span class="truncate">{e.nombre}</span>
            </MenuItem>
          ))}
          {estados.length > 0 ? <MenuSeparator /> : null}
          <MenuItem icon={<Icon name="plus" size={16} />} onClick={() => void guardar()}>
            {t(buscada ? 'editor.stateSaveQuery' : 'editor.stateSave')}
          </MenuItem>
          {estados.map((e) => (
            <MenuItem
              key={e.nombre}
              danger
              icon={<Icon name="trash" size={16} />}
              onClick={() => h.cambiar((r) => sinEstado(r, e.nombre))}
            >
              <span class="truncate">{t('editor.stateDelete', { name: e.nombre })}</span>
            </MenuItem>
          ))}
        </Dropdown>
      )}
    </div>
  );
}
