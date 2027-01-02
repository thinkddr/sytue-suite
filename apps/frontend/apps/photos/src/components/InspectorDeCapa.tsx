/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de la capa elegida: los suyos, su fusión, su máscara y sus efectos. Qué mandos
 * tiene cada cosa lo dice `editor/catalogo.ts`; aquí solo se dibujan.
 */
import type { JSX } from 'preact';
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import {
  Button,
  cx,
  Dropdown,
  Icon,
  IconButton,
  MenuItem,
  SegmentedControl,
  Textarea,
} from '@sytue/ui';
import type { GaleriaDelEditor } from '../client/galeriaDelEditor.js';
import {
  conOtraLuz,
  conParadas,
  deOficioDeEfecto,
  EFECTOS_DE_ELEMENTO,
  efectoNuevo,
  INTERIOR,
  mandosDeAfinar,
  mandosDeCapa,
  mandosDeEfecto,
  mandosDeMascara,
  MEZCLAS_EN_ORDEN,
  OPACIDAD,
  OPERACION,
  ROTULO_EFECTO,
  ROTULO_MASCARA,
  ROTULO_MEZCLA,
  sinLaUltimaLuz,
  SOMBRA_NUEVA,
} from '../editor/catalogo.js';
import {
  MAX_EFECTOS,
  MAX_PARTES,
  RANGOS_EFECTO,
  type Efecto,
  type Fusion,
  type Rango,
  type TipoEfecto,
} from '../editor/compuestas.js';
import { conModo } from '../editor/deformar.js';
import { JUNTAS } from '../editor/catalogo-nudos.js';
import { LETRAS } from '../editor/encima.js';
import { aPieza, dePieza } from '../editor/marcoDeImagen.js';
import { redondeado } from '../editor/pincelada.js';
import {
  esCapa,
  esContenido,
  MAX_TEXTO,
  OPERACIONES,
  type Mascara,
  type Mezcla,
  textoGuardable,
  type Paso,
  type Receta,
  type TipoMascara,
} from '../editor/receta.js';
import { conParams } from '../editor/sueltas.js';
import { aFoto, largoEnElMarco, type Transformacion } from '../editor/transformacion.js';
import type { T } from '../i18n/index.js';
import { Deslizador, escribir, Fila, Grupo, Lista, Opcion } from './Campos.js';
import { CurvaEditable, iguales, PLANA } from './CurvaEditable.js';
import { MandoDeFiltro } from './MandoDeFiltro.js';
import { Mandos } from './Mandos.js';
import { MandosDeFigura } from './MandosDeFigura.js';
import { MandosDeForma } from './MandosDeForma.js';
import { MandoDeFoto, type OtrasFotosVivas } from './OtrasFotos.js';
import type { HerramientasVivas } from './useHerramientas.js';

interface Comunes {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
}

export function InspectorDeCapa({
  t,
  locale,
  m,
  capa,
  receta,
  galeria,
  otras,
  alEditarDeFrente,
  alFallar,
}: Comunes & {
  capa: Paso;
  receta: Receta;
  galeria: GaleriaDelEditor;
  otras: OtrasFotosVivas;
  alEditarDeFrente: (() => void) | null;
  /** El núcleo no llega. */
  alFallar: () => void;
}): JSX.Element {
  const comunes = { t, locale, m };
  const params = capa.params ?? {};
  const conElemento = capa.tipo === 'texto' || capa.tipo === 'forma';
  const cambiar = (nuevos: Record<string, number>, clave: string) =>
    m.conCapa(
      (p) =>
        p.tipo === 'proyeccion' && nuevos.modo !== undefined
          ? conModo(p, nuevos.modo)
          : conParams(p, nuevos),
      clave,
    );
  // Una copia se gira y se estira alrededor de lo que se ve de ella.
  const { pieza, tx } = m;
  const deCopia = capa.tipo === 'copia' && pieza && tx;
  const foto = [tx?.ow ?? 1, tx?.oh ?? 1] as const;
  const deFigura = (dentro: boolean) => (
    <MandosDeFigura
      {...{ t, locale, alFallar, dentro }}
      paso={capa}
      a={m.ayudas}
      alCambiar={m.conCapa}
      alMedir={() => m.figuras.medir(capa)}
    />
  );
  // De las de una forma compuesta solo cuenta por dónde van: se ven con las tintas y la mezcla de la compuesta.
  if (m.enCompuesta) {
    return (
      <>
        <Lista
          rotulo={t('editor.compoundMode')}
          valor={String(params.op ?? 0)}
          opciones={JUNTAS.map(({ rotulo, op }) => ({ valor: String(op), rotulo: t(rotulo) }))}
          alCambiar={(op) => cambiar({ op: Number(op) }, 'op')}
        />
        {deFigura(true)}
      </>
    );
  }
  return (
    <>
      <Mandos
        t={t}
        locale={locale}
        mandos={mandosDeCapa(capa)}
        de={deCopia ? { params: aPieza(params, foto, pieza) } : capa}
        alCambiar={(nuevos, clave) =>
          deCopia
            ? m.conCapa(
                (p) => ({
                  ...p,
                  params: dePieza({ ...aPieza(p.params!, foto, pieza), ...nuevos }, foto, pieza),
                }),
                clave,
              )
            : cambiar(nuevos, clave)
        }
        alDegradado={(paradas, colores, clave) =>
          m.conCapa((p) => conParadas(p, paradas, colores), clave)
        }
        otros={(mando) =>
          mando.que === 'texto' ? (
            <CampoDeTexto t={t} m={m} capa={capa} />
          ) : mando.que === 'foto' ? (
            <MandoDeFoto {...comunes} {...{ capa, mando, galeria, otras }} />
          ) : mando.que === 'forma' ? (
            <MandosDeForma t={t} f={m.forma} capa={capa} alEditar={alEditarDeFrente} />
          ) : (
            <MandoDeFiltro {...comunes} capa={capa} receta={receta} mando={mando} />
          )
        }
      />
      {capa.tipo === 'trazado' ? deFigura(false) : null}
      {/* El contorno y la sombra de antes de que hubiera efectos: solo donde ya están. */}
      {conElemento && ('borde' in params || 'sombra' in params)
        ? EFECTOS_DE_ELEMENTO.map(({ rotulo, mandos }) => (
            <Grupo key={rotulo} rotulo={t(rotulo)}>
              <Mandos
                t={t}
                locale={locale}
                prefijo={rotulo}
                mandos={mandos}
                de={capa}
                alCambiar={(nuevos, clave) =>
                  cambiar(
                    {
                      ...('sombra' in nuevos && params.sombra === undefined ? SOMBRA_NUEVA : {}),
                      ...nuevos,
                    },
                    clave,
                  )
                }
              />
            </Grupo>
          ))
        : null}
      {capa.tipo === 'corregir' || capa.tipo === 'rellenar' ? (
        <Button variant="secondary" size="sm" onClick={m.otroOrigen}>
          {t('editor.healAgain')}
        </Button>
      ) : null}
      {/* Licuar a medias es lo mismo que licuar con menos fuerza. */}
      {capa.tipo === 'licuar' ? null : (
        <Mandos
          t={t}
          locale={locale}
          mandos={esContenido(capa) ? [OPACIDAD, INTERIOR] : [OPACIDAD]}
          de={capa}
          alCambiar={cambiar}
        />
      )}
      {conMezcla(capa) ? (
        <SelectorDeMezcla
          t={t}
          valor={capa.mezcla}
          grupo={capa.tipo === 'grupo'}
          conBorrar={esCapa(capa)}
          alCambiar={(mezcla) =>
            m.conCapa(({ mezcla: _, ...p }) => (mezcla ? { ...p, mezcla } : p), 'mezcla')
          }
        />
      ) : null}
      {esCapa(capa) ? (
        <>
          <Canales {...comunes} capa={capa} />
          <MascaraDeCapa {...comunes} capa={capa} />
          {esContenido(capa) ? <Efectos {...comunes} capa={capa} /> : null}
          <FusionAvanzada {...comunes} capa={capa} />
        </>
      ) : null}
    </>
  );
}

/** Las capas, y el retoque que pone encima algo de otro sitio. */
const conMezcla = (p: Paso): boolean => esCapa(p) || p.tipo === 'clonar' || p.tipo === 'corregir';

function SelectorDeMezcla({
  t,
  valor,
  grupo = false,
  conBorrar = false,
  alCambiar,
}: {
  t: T;
  valor: Paso['mezcla'];
  /** Sin fusión, un grupo deja pasar; con «Normal», se compone aparte. */
  grupo?: boolean;
  conBorrar?: boolean;
  alCambiar: (mezcla: Paso['mezcla']) => void;
}): JSX.Element {
  return (
    <Lista
      rotulo={t('editor.blend')}
      valor={valor ?? (grupo ? '' : 'normal')}
      opciones={[
        ...(grupo ? [{ valor: '', rotulo: t('editor.blendPassThrough') }] : []),
        { valor: 'normal', rotulo: t('editor.blendNormal') },
        ...MEZCLAS_EN_ORDEN.filter((x) => conBorrar || x !== 'borrar').map((x) => ({
          valor: x,
          rotulo: t(ROTULO_MEZCLA[x]),
        })),
      ]}
      alCambiar={(x) =>
        alCambiar(x === '' || (x === 'normal' && !grupo) ? undefined : (x as Mezcla))
      }
    />
  );
}

const LOS_TRES = ['editor.red', 'editor.green', 'editor.blue'] as const;
const TODOS_LOS_CANALES = 7;

/** En cuáles de los tres se nota la capa. Sin ninguno no se vería, así que uno se queda. */
function Canales({ t, m, capa }: Comunes & { capa: Paso }): JSX.Element {
  const puestos = capa.params?.canales ?? TODOS_LOS_CANALES;
  return (
    <div class="flex flex-col gap-1.5 text-sm">
      <span id="capa-canales">{t('editor.channels')}</span>
      <div class="flex flex-wrap gap-1" role="group" aria-labelledby="capa-canales">
        {LOS_TRES.map((rotulo, i) => {
          const suyo = 1 << i;
          return (
            <Opcion
              key={rotulo}
              puesta={(puestos & suyo) !== 0}
              alPulsar={() => {
                const nuevos = puestos ^ suyo;
                if (nuevos === 0) return;
                m.conCapa((p) => {
                  const { canales: _, ...q } = p.params ?? {};
                  return {
                    ...p,
                    params: nuevos === TODOS_LOS_CANALES ? q : { ...q, canales: nuevos },
                  };
                }, 'canales');
              }}
            >
              {t(rotulo)}
            </Opcion>
          );
        })}
      </div>
    </div>
  );
}

function CampoDeTexto({ t, m, capa }: { t: T; m: HerramientasVivas; capa: Paso }): JSX.Element {
  const campo = useRef<HTMLTextAreaElement>(null);
  // Antes de pintar: lo siguiente que se teclee ya es el texto, y no el atajo de otra herramienta.
  useLayoutEffect(() => {
    campo.current?.focus();
    campo.current?.select();
  }, []);
  return (
    <>
      <Textarea
        ref={campo}
        aria-label={t('editor.text')}
        rows={2}
        maxLength={MAX_TEXTO}
        value={capa.texto ?? ''}
        onInput={(e) => {
          const texto = textoGuardable(e.currentTarget.value);
          m.conCapa((p) => ({ ...p, texto }), 'texto');
        }}
      />
      <Lista
        rotulo={t('editor.font')}
        valor={String(capa.params?.fuente ?? 0)}
        opciones={LETRAS.map((l, i) => ({ valor: String(i), rotulo: l.nombre }))}
        alCambiar={(x) => m.conCapa((p) => conParams(p, { fuente: Number(x) }), 'fuente')}
      />
    </>
  );
}

// ── Máscara ─────────────────────────────────────────────────────────────────

/** Con qué empieza cada máscara, en el centro de lo que se ve. */
function mascaraNueva(tipo: TipoMascara, tx: Transformacion): Mascara {
  const en = (x: number, y: number) => aFoto(tx, x, y).map(redondeado) as [number, number];
  switch (tipo) {
    case 'lineal': {
      const [[x0, y0], [x1, y1]] = [en(0.5, 0.3), en(0.5, 0.7)];
      return { tipo, params: { x0, y0, x1, y1 } };
    }
    case 'radial': {
      const [x, y] = en(0.5, 0.5);
      const r = redondeado(0.3 / Math.max(...largoEnElMarco(tx)));
      return { tipo, params: { x, y, rx: r, ry: r, angulo: 0, difuminado: 0.5 } };
    }
    case 'luces':
      return { tipo, params: { min: 0.6, max: 1, suavidad: 0.3 } };
    case 'color':
      return { tipo, params: { tono: 210, amplitud: 40, suavidad: 0.4 } };
    case 'muestra':
      return {
        tipo,
        params: { r: 0.3, g: 0.5, b: 0.8, modelo: 2, tolerancia: 0.15, suavidad: 0.3 },
      };
    case 'canal':
      return { tipo, params: { canal: 0 } };
    case 'banda':
      return { tipo, params: { fino: 0.001, grueso: 0.006, cantidad: 6 } };
    case 'compuesta':
      return { tipo, partes: [] };
    default:
      return { tipo, trazos: [] };
  }
}

const SENCILLAS = [
  'pincel',
  'lineal',
  'radial',
  'luces',
  'color',
  'muestra',
  'canal',
  'banda',
] as const;

function MascaraDeCapa({ t, locale, m, capa }: Comunes & { capa: Paso }): JSX.Element {
  const { mascara } = capa;
  const suya = m.activa?.mascara;
  const poner = (como: (k: Mascara) => Mascara, clave: string) =>
    m.conCapa((p) => (p.mascara ? { ...p, mascara: como(p.mascara) } : p), `mascara-${clave}`);
  const enSuParte = (como: (k: Mascara) => Mascara, clave: string) =>
    m.conActiva((p) => (p.mascara ? { ...p, mascara: como(p.mascara) } : p), `mascara-${clave}`);
  return (
    <>
      <Lista
        rotulo={t('editor.mask')}
        valor={mascara?.tipo ?? 'ninguna'}
        opciones={(['ninguna', ...SENCILLAS, 'silueta', 'compuesta'] as const)
          // La forma de una capa se coge desde la selección: hay que decir de cuál.
          .filter((x) => x !== 'silueta' || mascara?.tipo === x)
          .map((x) => ({ valor: x, rotulo: t(ROTULO_MASCARA[x]) }))}
        alCambiar={(x) => {
          m.conCapa(({ mascara: antes, ...p }) => {
            if (x === 'ninguna' || !m.tx) return p;
            if (x === antes?.tipo) return { ...p, mascara: antes };
            const nueva = mascaraNueva(x as TipoMascara, m.tx);
            // La que había pasa a ser la primera de la compuesta.
            return {
              ...p,
              mascara: x === 'compuesta' && antes ? { ...nueva, partes: [antes] } : nueva,
            };
          });
          m.usar(x === 'pincel' ? 'pincel' : 'mover', true);
        }}
      />
      {mascara && suya ? (
        <>
          {mascara.partes ? <Partes t={t} m={m} partes={mascara.partes} poner={poner} /> : null}
          <div class="flex flex-wrap gap-1">
            <Opcion
              puesta={mascara.invertida === true}
              alPulsar={() =>
                m.conCapa((p) => {
                  const { invertida, ...k } = p.mascara!;
                  return { ...p, mascara: invertida ? k : { ...k, invertida: true } };
                })
              }
            >
              {t('editor.maskInvert')}
            </Opcion>
            <Opcion puesta={m.verMascara} alPulsar={() => m.setVerMascara(!m.verMascara)}>
              {t('editor.maskShow')}
            </Opcion>
            {suya.tipo === 'pincel' && m.herramienta !== 'pincel' ? (
              <Opcion puesta={false} alPulsar={() => m.usar('pincel')}>
                {t('editor.maskPaint')}
              </Opcion>
            ) : null}
          </div>
          {suya.tipo === 'compuesta' ? null : (
            <Mandos
              t={t}
              locale={locale}
              prefijo="mascara"
              mandos={mandosDeMascara(suya.tipo)}
              de={suya}
              alCambiar={(params, clave) =>
                enSuParte((k) => ({ ...k, params: { ...k.params, ...params } }), clave)
              }
            />
          )}
          <Grupo rotulo={t('editor.maskFine')}>
            <Mandos
              t={t}
              locale={locale}
              prefijo="mascara"
              mandos={mandosDeAfinar(mascara)}
              de={mascara}
              alCambiar={(params, clave) =>
                poner((k) => ({ ...k, params: { ...k.params, ...params } }), clave)
              }
            />
            <CurvaEditable
              t={t}
              puntos={mascara.puntos ?? PLANA}
              alCambiar={(puntos, clave) =>
                poner(
                  ({ puntos: _, ...k }) => (iguales(puntos, PLANA) ? k : { ...k, puntos }),
                  clave ?? 'curva',
                )
              }
            />
          </Grupo>
        </>
      ) : null}
    </>
  );
}

/** Las partes de una máscara compuesta: cada una se junta con las de arriba. */
function Partes({
  t,
  m,
  partes,
  poner,
}: {
  t: T;
  m: HerramientasVivas;
  partes: readonly Mascara[];
  poner: (como: (k: Mascara) => Mascara, clave: string) => void;
}): JSX.Element {
  const conPartes = (como: (p: readonly Mascara[]) => Mascara[], clave: string) =>
    poner((k) => ({ ...k, partes: como(k.partes ?? []) }), clave);
  return (
    <div class="flex flex-col gap-1" role="group" aria-label={t('editor.maskParts')}>
      {partes.map((k, i) => {
        const nombre = `${i + 1}. ${t(ROTULO_MASCARA[k.tipo])}`;
        return (
          <div
            key={i}
            class={cx(
              'border-border-subtle flex items-center gap-1 rounded-sm border px-1',
              i === m.parte && 'bg-selected',
            )}
          >
            <IconButton
              size="sm"
              label={t(k.oculta ? 'editor.layerShow' : 'editor.layerHide', { name: nombre })}
              onClick={() =>
                conPartes((p) => {
                  const { oculta, ...resto } = p[i]!;
                  return p.with(i, oculta ? resto : { ...resto, oculta: true });
                }, `oculta${i}`)
              }
            >
              <Icon name={k.oculta ? 'ojoOff' : 'ojo'} size={16} />
            </IconButton>
            <button
              type="button"
              aria-pressed={i === m.parte}
              class="sytue-focus-ring min-w-0 flex-1 truncate rounded-sm py-1.5 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
              onClick={() => {
                m.setParte(i);
                m.usar(k.tipo === 'pincel' ? 'pincel' : 'mover', true);
              }}
            >
              {nombre}
            </button>
            {i > 0 ? (
              <Dropdown
                label={t('editor.maskOperation')}
                align="end"
                cierraAlElegir
                trigger={(props) => (
                  <Button
                    {...props}
                    variant="ghost"
                    size="sm"
                    aria-label={`${t('editor.maskOperation')}: ${t(OPERACION[k.op ?? 'sumar'].rotulo)}`}
                    title={t(OPERACION[k.op ?? 'sumar'].rotulo)}
                  >
                    <span class="text-base">{OPERACION[k.op ?? 'sumar'].signo}</span>
                  </Button>
                )}
              >
                {(['sumar', ...OPERACIONES] as const).map((op) => (
                  <MenuItem
                    key={op}
                    role="menuitemradio"
                    aria-checked={(k.op ?? 'sumar') === op}
                    onClick={() =>
                      conPartes((p) => {
                        const { op: _, ...resto } = p[i]!;
                        return p.with(i, op === 'sumar' ? resto : { ...resto, op });
                      }, `op${i}`)
                    }
                  >
                    <span aria-hidden="true" class="w-4 text-center">
                      {OPERACION[op].signo}
                    </span>
                    {t(OPERACION[op].rotulo)}
                  </MenuItem>
                ))}
              </Dropdown>
            ) : null}
            <IconButton
              size="sm"
              label={t('editor.maskPartDelete', { name: nombre })}
              onClick={() => {
                conPartes((p) => p.toSpliced(i, 1), `quitar${i}`);
                m.setParte(0);
              }}
            >
              <Icon name="trash" size={16} />
            </IconButton>
          </div>
        );
      })}
      {partes.length < MAX_PARTES ? (
        <Dropdown
          label={t('editor.maskPartAdd')}
          cierraAlElegir
          class="self-start"
          trigger={(props) => (
            <Button {...props} variant="ghost" size="sm" leadingIcon={<Icon name="plus" />}>
              {t('editor.maskPartAdd')}
            </Button>
          )}
        >
          {SENCILLAS.map((x) => (
            <MenuItem
              key={x}
              onClick={() => {
                if (!m.tx) return;
                const nueva = mascaraNueva(x, m.tx);
                conPartes((p) => [...p, nueva], `parte${partes.length}`);
                m.setParte(partes.length);
                m.usar(x === 'pincel' ? 'pincel' : 'mover', true);
              }}
            >
              {t(ROTULO_MASCARA[x])}
            </MenuItem>
          ))}
        </Dropdown>
      ) : null}
    </div>
  );
}

// ── Efectos ─────────────────────────────────────────────────────────────────

const TIPOS_DE_EFECTO = Object.keys(RANGOS_EFECTO) as TipoEfecto[];

function Efectos({ t, locale, m, capa }: Comunes & { capa: Paso }): JSX.Element {
  const efectos = capa.efectos ?? [];
  const [abierto, setAbierto] = useState<number | null>(null);
  const con = (como: (e: readonly Efecto[]) => Efecto[], clave?: string) =>
    m.conCapa(({ efectos: antes = [], ...p }) => {
      const nuevos = como(antes);
      return nuevos.length > 0 ? { ...p, efectos: nuevos } : p;
    }, clave);
  return (
    <Grupo rotulo={t('editor.layerEffects')} abierto={efectos.length > 0}>
      {efectos.map((e, i) => {
        const nombre = t(ROTULO_EFECTO[e.tipo]);
        const cambiar = (como: (x: Efecto) => Efecto, clave?: string) =>
          con((x) => x.with(i, como(x[i]!)), clave && `efecto${i}:${clave}`);
        return (
          <Fila
            key={i}
            nombre={nombre}
            tenue={e.oculto === true}
            abierta={abierto === i}
            alAbrir={() => setAbierto(abierto === i ? null : i)}
            antes={
              <IconButton
                size="sm"
                label={t(e.oculto ? 'editor.layerShow' : 'editor.layerHide', { name: nombre })}
                onClick={() => cambiar(({ oculto, ...x }) => (oculto ? x : { ...x, oculto: true }))}
              >
                <Icon name={e.oculto ? 'ojoOff' : 'ojo'} size={16} />
              </IconButton>
            }
            quitar={t('editor.effectDelete', { name: nombre })}
            alQuitar={() => {
              con((x) => x.toSpliced(i, 1));
              setAbierto(null);
            }}
          >
            <MandosDeEfecto {...{ t, locale }} i={i} e={e} cambiar={cambiar} />
          </Fila>
        );
      })}
      {efectos.length < MAX_EFECTOS ? (
        <Dropdown
          label={t('editor.effectAdd')}
          cierraAlElegir
          class="self-start"
          trigger={(props) => (
            <Button {...props} variant="ghost" size="sm" leadingIcon={<Icon name="plus" />}>
              {t('editor.effectAdd')}
            </Button>
          )}
        >
          {TIPOS_DE_EFECTO.map((tipo) => (
            <MenuItem
              key={tipo}
              onClick={() => {
                con((x) => [...x, efectoNuevo(tipo)]);
                setAbierto(efectos.length);
              }}
            >
              {t(ROTULO_EFECTO[tipo])}
            </MenuItem>
          ))}
        </Dropdown>
      ) : null}
    </Grupo>
  );
}

function MandosDeEfecto({
  t,
  locale,
  i,
  e,
  cambiar,
}: {
  t: T;
  locale: Locale;
  i: number;
  e: Efecto;
  cambiar: (como: (x: Efecto) => Efecto, clave?: string) => void;
}): JSX.Element {
  const conLuz = e.tipo === 'tresd';
  return (
    <>
      <Mandos
        t={t}
        locale={locale}
        prefijo={`efecto${i}`}
        mandos={mandosDeEfecto(e.tipo, e.params ?? {})}
        de={e}
        siFalta={deOficioDeEfecto}
        alCambiar={(params, clave) =>
          cambiar((x) => ({ ...x, params: { ...x.params, ...params } }), clave)
        }
        alDegradado={(paradas, colores, clave) =>
          cambiar((x) => conParadas(x, paradas, colores), clave ?? 'degradado')
        }
      />
      {conLuz ? (
        <div class="flex gap-1">
          {conOtraLuz(e) ? (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => cambiar((x) => conOtraLuz(x) ?? x)}
              leadingIcon={<Icon name="plus" />}
            >
              {t('editor.lightAdd')}
            </Button>
          ) : null}
          {e.params?.angulo1 === undefined ? null : (
            <Button variant="ghost" size="sm" onClick={() => cambiar(sinLaUltimaLuz)}>
              {t('editor.lightRemove')}
            </Button>
          )}
        </div>
      ) : null}
      {e.tipo === 'bisel' || conLuz ? (
        <CurvaEditable
          t={t}
          rotulo={t('editor.fxProfile')}
          puntos={e.puntos ?? PLANA}
          alCambiar={(puntos, clave) =>
            cambiar(
              ({ puntos: _, ...x }) => (iguales(puntos, PLANA) ? x : { ...x, puntos }),
              clave ?? 'perfil',
            )
          }
        />
      ) : null}
      {e.tipo === 'desenfoque' ? null : (
        <>
          <Mandos
            t={t}
            locale={locale}
            prefijo={`efecto${i}`}
            mandos={[OPACIDAD]}
            de={e}
            alCambiar={(params, clave) =>
              cambiar((x) => ({ ...x, params: { ...x.params, ...params } }), clave)
            }
          />
          {/* La luz y la sombra de un bisel llevan cada una la suya. */}
          {e.tipo === 'bisel' ? null : (
            <SelectorDeMezcla
              t={t}
              valor={e.mezcla}
              alCambiar={(mezcla) =>
                cambiar(
                  ({ mezcla: _, ...x }) => (mezcla ? { ...x, mezcla: mezcla as Mezcla } : x),
                  'mezcla',
                )
              }
            />
          )}
        </>
      )}
    </>
  );
}

// ── Fusión avanzada ─────────────────────────────────────────────────────────

const TODO: readonly number[] = [0, 1, 1, 1];
const GAMMA = 2.2;
const CANALES = ['editor.luminance', 'editor.red', 'editor.green', 'editor.blue'] as const;

/** Con qué gamma se mezcla, qué hace con los bordes y en qué tonos se nota. */
function FusionAvanzada({ t, locale, m, capa }: Comunes & { capa: Paso }): JSX.Element {
  const [canal, setCanal] = useState(0);
  const [de, setDe] = useState<'capa' | 'fondo'>('fondo');
  const f = capa.fusion ?? {};
  const rango = f.rangos?.find((r) => r.canal === canal);
  const con = (como: (x: Fusion) => Fusion, clave: string) =>
    m.conCapa(({ fusion = {}, ...p }) => {
      const { gamma, cobertura, rangos } = como(fusion);
      const nueva: Fusion = {
        ...(gamma ? { gamma } : {}),
        ...(cobertura ? { cobertura } : {}),
        ...(rangos?.length ? { rangos } : {}),
      };
      return Object.keys(nueva).length > 0 ? { ...p, fusion: nueva } : p;
    }, `fusion-${clave}`);
  const conRango = (como: (r: Rango) => Rango, clave: string) =>
    con(({ rangos = [], ...x }) => {
      const nuevo = como(rangos.find((r) => r.canal === canal) ?? { canal });
      const otros = rangos.filter((r) => r.canal !== canal);
      return { ...x, rangos: nuevo.capa || nuevo.fondo ? [...otros, nuevo] : otros };
    }, `${canal}${clave}`);
  return (
    <Grupo rotulo={t('editor.blendOptions')} abierto={!!capa.fusion}>
      <Lista
        rotulo={t('editor.channel')}
        valor={String(canal)}
        opciones={CANALES.map((x, i) => ({ valor: String(i), rotulo: t(x) }))}
        alCambiar={(x) => setCanal(Number(x))}
      />
      <SegmentedControl
        aria-label={t('editor.blendRange')}
        size="sm"
        rejilla={2}
        valor={de}
        opciones={[
          { valor: 'fondo', rotulo: t('editor.blendUnder') },
          { valor: 'capa', rotulo: t('editor.blendSource') },
        ]}
        onChange={setDe}
      />
      <CurvaEditable
        key={`${canal}${de}`}
        t={t}
        rotulo={t('editor.blendRange')}
        recta={!rango?.suave}
        puntos={rango?.[de] ?? TODO}
        alCambiar={(puntos, clave) =>
          conRango(
            ({ [de]: _, ...r }) => (iguales(puntos, TODO) ? r : { ...r, [de]: puntos }),
            clave ?? de,
          )
        }
      />
      {rango ? (
        <div>
          <Opcion
            puesta={!!rango.suave}
            alPulsar={() =>
              conRango(({ suave, ...r }) => (suave ? r : { ...r, suave: true }), 'suave')
            }
          >
            {t('editor.blendSmooth')}
          </Opcion>
        </div>
      ) : null}
      <Deslizador
        id="fusion-gamma"
        rotulo={t('editor.blendGamma')}
        valor={f.gamma ?? GAMMA}
        limites={[0.5, 3]}
        paso={0.1}
        neutro={GAMMA}
        escrito={escribir(locale, f.gamma ?? GAMMA, 'suelto')}
        alCambiar={(x) =>
          con(({ gamma: _, ...r }) => (x === GAMMA ? r : { ...r, gamma: redondeado(x) }), 'gamma')
        }
      />
      <CurvaEditable
        t={t}
        rotulo={t('editor.blendCoverage')}
        puntos={f.cobertura ?? PLANA}
        alCambiar={(puntos, clave) =>
          con(
            ({ cobertura: _, ...r }) => (iguales(puntos, PLANA) ? r : { ...r, cobertura: puntos }),
            `cobertura-${clave}`,
          )
        }
      />
    </Grupo>
  );
}
