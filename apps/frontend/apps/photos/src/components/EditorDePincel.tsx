/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Hacer un pincel a medida: cómo se posa, qué cambia a lo largo del trazo y con qué formas pinta. Lo
 * que se cambia vale desde ya con la herramienta, se guarde o no. Qué mandos hay lo dice
 * `catalogo-punta.ts`, y lo que hace cada uno, `editor/punta.ts`.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import {
  Button,
  Dropdown,
  Icon,
  IconButton,
  MenuItem,
  MenuSeparator,
  Modal,
  Tabs,
  useToast,
} from '@sytue/ui';
import { CON_PINCEL, type ConPincel, type PincelConNombre } from '../editor/biblioteca.js';
import { MEZCLAS_EN_ORDEN, ROTULO_MEZCLA, type Mando } from '../editor/catalogo.js';
import {
  BORDE_MOJADO,
  CUAL_FORMA,
  DINAMICA,
  FORMAS,
  MANDOS_DE_PUNTA,
  PAPELES,
  ROTULO_CON,
  ROTULO_MANDA,
} from '../editor/catalogo-punta.js';
import { formaEnNucleo } from '../editor/nucleo.js';
import { redondeado } from '../editor/pincelada.js';
import {
  MANDAN_EN_PUNTA,
  MAX_DIBUJOS,
  MAX_OTRAS,
  SI_FALTA_EN_PUNTA,
  type Cambia,
  type Manda,
  type Punta,
} from '../editor/pintura.js';
import type { Plano } from '../editor/plano.js';
import {
  conMezcla,
  conMojado,
  conOtraPunta,
  conParams,
  conSerie,
  conVariacion,
  laPunta,
  sinDibujo,
  sinOtraPunta,
  sobrePapel,
} from '../editor/punta.js';
import type { Mezcla } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { Deslizador, escribir, Grupo, Lista } from './Campos.js';
import { CurvaEditable, iguales, PLANA } from './CurvaEditable.js';
import { Mandos } from './Mandos.js';
import { FormaDePincel, MuestraDePincel } from './MuestraDePincel.js';
import { DeUnaImagen, type DeDonde } from './Pinceles.js';
import type { HerramientasVivas } from './useHerramientas.js';

type Clave = Parameters<T>[0];
type Suyo = Omit<PincelConNombre, 'nombre'>;

interface Comunes {
  t: T;
  locale: Locale;
  /** El pincel, y cuál de sus puntas se toca: 0 la principal. */
  pincel: Suyo;
  cual: number;
  alCambiar: (p: Suyo) => void;
}

/** De dos en dos donde caben. */
const CAMPOS = 'grid gap-x-6 gap-y-3 md:grid-cols-2';

export function EditorDePincel({
  t,
  locale,
  m,
  nombre,
  pincel,
  alCambiar,
  imagenDe,
  alRestablecer,
  alGuardar,
  alGuardarComo,
  alCerrar,
}: Omit<Comunes, 'cual'> & {
  m: HerramientasVivas;
  nombre: string;
  /** Una imagen de la que sacar una forma; si no la hay ya se ha dicho. */
  imagenDe: (de: DeDonde) => Promise<Plano | null>;
  /** Como estaba en la biblioteca, si sigue en ella. */
  alRestablecer: (() => void) | undefined;
  /** Solo los propios se cambian. */
  alGuardar: (() => Promise<void>) | undefined;
  alGuardarComo: () => Promise<void>;
  alCerrar: () => void;
}): JSX.Element {
  const [tocada, setCual] = useState(0);
  const { punta } = pincel;
  const cual = Math.min(tocada, punta.otras?.length ?? 0);
  const comunes = { t, locale, pincel, cual, alCambiar };
  const con = (nueva: Punta) => alCambiar({ ...pincel, punta: nueva });
  const dentro = punta.otras ?? [];
  return (
    <Modal
      open
      onClose={alCerrar}
      title={nombre ? `${t('editor.brushEdit')}: ${nombre}` : t('editor.brushEdit')}
      size="lg"
      footer={
        <>
          {alRestablecer ? (
            <Button variant="ghost" onClick={alRestablecer}>
              {t('editor.brushRestore')}
            </Button>
          ) : null}
          <Button
            variant={alGuardar ? 'secondary' : 'primary'}
            onClick={() => void alGuardarComo()}
          >
            {t('editor.brushSaveAs')}
          </Button>
          {alGuardar ? <Button onClick={() => void alGuardar()}>{t('editor.save')}</Button> : null}
        </>
      }
    >
      <div class="flex flex-col gap-3">
        {/* A la vista mientras se baja por los mandos. */}
        <div class="bg-surface-raised sticky -top-3 z-10 -mb-3 pb-3">
          <div class="bg-bg-subtle rounded-md px-3 py-2">
            <MuestraDePincel pincel={pincel} ancho={320} alto={52} viva />
          </div>
        </div>
        <div class="flex items-center gap-1">
          <div class="min-w-0 flex-1 md:max-w-80">
            <Lista
              rotulo={t('editor.tipPart')}
              valor={String(cual)}
              opciones={[
                { valor: '0', rotulo: t('editor.tipMain') },
                ...dentro.map((_, i) => ({
                  valor: String(i + 1),
                  rotulo: t('editor.tipInner', { n: i + 1 }),
                })),
              ]}
              alCambiar={(x) => setCual(Number(x))}
            />
          </div>
          <IconButton
            size="sm"
            label={t('editor.tipAdd')}
            disabled={dentro.length >= MAX_OTRAS}
            onClick={() => {
              con(conOtraPunta(punta));
              setCual(dentro.length + 1);
            }}
          >
            <Icon name="plus" size={16} />
          </IconButton>
          <IconButton
            size="sm"
            label={t('editor.tipRemove')}
            disabled={cual === 0}
            onClick={() => {
              con(sinOtraPunta(punta, cual));
              setCual(cual - 1);
            }}
          >
            <Icon name="trash" size={16} />
          </IconButton>
        </div>
        <Tabs
          label={t('editor.brushEdit')}
          items={[
            {
              id: 'general',
              label: t('editor.tipGeneral'),
              content: <General {...comunes} />,
            },
            {
              id: 'dinamica',
              label: t('editor.tipDynamics'),
              content: (
                <div class="flex flex-col gap-3 pt-3">
                  <p class="text-text-muted text-xs">{t('editor.tipDynamicsHint')}</p>
                  <div class={CAMPOS}>
                    {DINAMICA.map((x) => (
                      <Depende key={`${cual}${x.que}`} {...comunes} {...x} />
                    ))}
                  </div>
                </div>
              ),
            },
            {
              id: 'formas',
              label: t('editor.texture'),
              content: <Formas {...comunes} hay={!!m.seleccion.seleccion} imagenDe={imagenDe} />,
            },
          ]}
        />
      </div>
    </Modal>
  );
}

/** Los mandos de una punta que son un número. */
function DePunta({
  t,
  locale,
  pincel,
  cual,
  alCambiar,
  mandos,
}: Comunes & { mandos: readonly Mando[] }): JSX.Element {
  const suya = laPunta(pincel.punta, cual);
  /** Lo que vale el que no lleva. */
  const siFalta = (p: string): number => {
    if (p === 'dureza') return pincel.dureza; // una de dentro coge la del pincel
    if (p === 'mojado') return suya.mojado?.length ? 1 : 0; // basta con la curva
    return SI_FALTA_EN_PUNTA[p] ?? 0;
  };
  return (
    <Mandos
      {...{ t, locale, mandos, siFalta }}
      prefijo="punta"
      de={suya}
      alCambiar={(x) => alCambiar({ ...pincel, punta: conParams(pincel.punta, cual, x) })}
    />
  );
}

/** Cómo se posa. */
function General(comunes: Comunes): JSX.Element {
  const { t, locale, pincel, cual, alCambiar } = comunes;
  const suya = laPunta(pincel.punta, cual);
  const mezcla = cual === 0 ? pincel.mezcla : suya.mezcla;
  return (
    <div class="flex flex-col gap-3 pt-3">
      <div class={CAMPOS}>
        {cual === 0 ? (
          <>
            <Deslizador
              id="punta-radio"
              rotulo={t('editor.size')}
              valor={Math.sqrt(pincel.radio)}
              limites={[0.04, 0.45]}
              paso={0.005}
              escrito={escribir(locale, pincel.radio, 'porciento')}
              alCambiar={(x) => alCambiar({ ...pincel, radio: redondeado(x * x) })}
            />
            <Deslizador
              id="punta-dureza"
              rotulo={t('editor.hardness')}
              valor={pincel.dureza}
              limites={[0, 1]}
              escrito={escribir(locale, pincel.dureza, 'porciento')}
              alCambiar={(dureza) => alCambiar({ ...pincel, dureza })}
            />
          </>
        ) : (
          <DePunta {...comunes} mandos={MANDOS_DE_PUNTA.dentro} />
        )}
        <DePunta {...comunes} mandos={MANDOS_DE_PUNTA.general} />
        <Lista
          rotulo={t('editor.blend')}
          valor={mezcla ?? ''}
          opciones={[
            { valor: '', rotulo: t('editor.blendNormal') },
            ...MEZCLAS_EN_ORDEN.map((x) => ({ valor: x, rotulo: t(ROTULO_MEZCLA[x]) })),
          ]}
          alCambiar={(x) => {
            const nueva = (x || undefined) as Mezcla | undefined;
            alCambiar(
              cual === 0
                ? { ...pincel, mezcla: nueva }
                : { ...pincel, punta: conMezcla(pincel.punta, cual, nueva) },
            );
          }}
        />
        {cual === 0 ? (
          <Lista
            rotulo={t('editor.tipTool')}
            valor={pincel.con ?? ''}
            opciones={[
              { valor: '', rotulo: t('editor.tipToolAny') },
              ...CON_PINCEL.map((x) => ({ valor: x, rotulo: t(ROTULO_CON[x]) })),
            ]}
            alCambiar={(x) =>
              alCambiar({ ...pincel, con: (x || undefined) as ConPincel | undefined })
            }
          />
        ) : null}
      </div>
      {suya.mojado?.length || suya.params?.mojado ? (
        <Curva
          t={t}
          rotulo="editor.tipWetCurve"
          puntos={suya.mojado ?? BORDE_MOJADO}
          alCambiar={(curva) =>
            alCambiar({ ...pincel, punta: conMojado(pincel.punta, cual, curva) })
          }
        />
      ) : null}
    </div>
  );
}

/** Con qué cambia algo a lo largo del trazo, cuánto y cómo. */
function Depende({
  t,
  locale,
  pincel,
  cual,
  alCambiar,
  que,
  rotulo,
  children,
}: Comunes & { que: Cambia; rotulo: Clave; children?: ComponentChildren }): JSX.Element {
  const v = laPunta(pincel.punta, cual).varia?.find((x) => x.que === que);
  const poner = (nueva: Parameters<typeof conVariacion>[3]) =>
    alCambiar({ ...pincel, punta: conVariacion(pincel.punta, cual, que, nueva) });
  return (
    <div role="group" aria-label={t(rotulo)} class="flex flex-col gap-2">
      <Lista
        rotulo={t(rotulo)}
        valor={v?.con ?? ''}
        opciones={[
          { valor: '', rotulo: t('editor.stabNone') },
          ...MANDAN_EN_PUNTA.map((x) => ({ valor: x, rotulo: t(ROTULO_MANDA[x]) })),
        ]}
        alCambiar={(x) => {
          const { que: _, ...sigue } = v ?? { que, cuanto: 1 };
          poner(x === '' ? null : { ...sigue, con: x as Manda });
        }}
      />
      {v ? (
        <>
          <Deslizador
            id={`punta-varia-${que}`}
            rotulo={t('editor.amount')}
            valor={v.cuanto}
            limites={[0, 1]}
            escrito={escribir(locale, v.cuanto, 'porciento')}
            alCambiar={(cuanto) => poner({ ...sinQue(v), cuanto: redondeado(cuanto) })}
          />
          {children}
          <Curva
            t={t}
            rotulo="editor.curves"
            puntos={v.curva ?? PLANA}
            alCambiar={(curva) => {
              const { curva: _, ...sigue } = sinQue(v);
              poner(iguales(curva, PLANA) ? sigue : { ...sigue, curva });
            }}
          />
        </>
      ) : null}
    </div>
  );
}

const sinQue = <V extends { que: Cambia }>({ que: _, ...v }: V): Omit<V, 'que'> => v;

function Curva({
  t,
  rotulo,
  puntos,
  alCambiar,
}: {
  t: T;
  rotulo: Clave;
  puntos: readonly number[];
  alCambiar: (puntos: number[]) => void;
}): JSX.Element {
  return (
    <Grupo rotulo={t(rotulo)}>
      <div class="max-w-64">
        <CurvaEditable t={t} puntos={puntos} alCambiar={alCambiar} />
      </div>
    </Grupo>
  );
}

/** Con qué formas se posa, y en qué papel. */
function Formas({
  imagenDe,
  hay,
  ...comunes
}: Comunes & {
  hay: boolean;
  imagenDe: (de: DeDonde) => Promise<Plano | null>;
}): JSX.Element {
  const { t, pincel, cual, alCambiar } = comunes;
  const toast = useToast();
  const { punta } = pincel;
  const { dibujos = [], textura } = laPunta(punta, cual);
  const con = (nueva: Punta) => alCambiar({ ...pincel, punta: nueva });
  const deImagen = async (de: DeDonde, como: { color?: boolean; papel?: boolean }) => {
    const plano = await imagenDe(de);
    if (!plano) return;
    try {
      con(await formaEnNucleo(punta, cual, plano, como));
    } catch {
      toast.notify({ tone: 'warning', title: t('editor.tipFull') });
    }
  };
  return (
    <div class="flex flex-col gap-4 pt-3">
      <section class="flex flex-col gap-3" aria-label={t('editor.tipShapes')}>
        <h3 class="text-sm font-semibold">{t('editor.tipShapes')}</h3>
        {dibujos.length > 0 ? (
          <ul class="grid grid-cols-[repeat(auto-fill,minmax(5rem,1fr))] gap-2">
            {dibujos.map((d, i) => {
              const nombre = t(d.serie ? (FORMAS[d.serie] ?? 'editor.image') : 'editor.image');
              return (
                <li
                  // eslint-disable-next-line react/no-array-index-key -- la misma forma puede ir dos veces
                  key={`${i}${d.serie ?? d.pix}`}
                  class="border-border relative rounded-sm border p-2 pb-1 text-center text-xs"
                >
                  <FormaDePincel de={d} />
                  <span class="mt-1 block truncate">{nombre}</span>
                  <IconButton
                    size="sm"
                    class="bg-bg/80 absolute top-0 right-0"
                    label={t('editor.removeNamed', { name: nombre })}
                    onClick={() => con(sinDibujo(punta, cual, i))}
                  >
                    <Icon name="close" size={16} />
                  </IconButton>
                </li>
              );
            })}
          </ul>
        ) : (
          <p class="text-text-muted text-xs">{t('editor.tipShapesHint')}</p>
        )}
        <div>
          <Dropdown
            label={t('editor.tipShapeAdd')}
            align="start"
            cierraAlElegir
            trigger={(props) => (
              <Button
                {...props}
                variant="secondary"
                size="sm"
                disabled={dibujos.length >= MAX_DIBUJOS}
                trailingIcon={<Icon name="chevronDown" size={16} />}
              >
                {t('editor.tipShapeAdd')}
              </Button>
            )}
          >
            <DeUnaImagen t={t} hay={hay} alElegir={(de, color) => deImagen(de, { color })} />
            <MenuSeparator />
            {Object.entries(FORMAS).map(([serie, rotulo]) => (
              <MenuItem
                key={serie}
                icon={
                  <span class="block w-6">
                    <FormaDePincel de={{ serie }} />
                  </span>
                }
                onClick={() => con(conSerie(punta, cual, serie))}
              >
                {t(rotulo)}
              </MenuItem>
            ))}
          </Dropdown>
        </div>
        {dibujos.length > 1 ? (
          <Depende key={cual} {...comunes} {...CUAL_FORMA}>
            <DePunta {...comunes} mandos={MANDOS_DE_PUNTA.formas} />
          </Depende>
        ) : null}
      </section>
      <section class="flex flex-col gap-3" aria-label={t('editor.tipPaper')}>
        <h3 class="text-sm font-semibold">{t('editor.tipPaper')}</h3>
        <div class="flex flex-wrap items-center gap-2">
          <div class="min-w-0 flex-1">
            <Lista
              rotulo={t('editor.texture')}
              valor={textura ? (textura.serie ?? 'imagen') : ''}
              opciones={[
                { valor: '', rotulo: t('editor.stabNone') },
                ...(textura?.pix === undefined
                  ? []
                  : [{ valor: 'imagen', rotulo: t('editor.image') }]),
                ...Object.entries(PAPELES).map(([valor, x]) => ({ valor, rotulo: t(x) })),
              ]}
              alCambiar={(x) => x !== 'imagen' && con(sobrePapel(punta, cual, x))}
            />
          </div>
          <Button
            variant="secondary"
            size="sm"
            onClick={() => void deImagen('imagen', { papel: true })}
          >
            {t('editor.tipOfImage')}
          </Button>
        </div>
        {textura ? (
          <div class={CAMPOS}>
            <DePunta {...comunes} mandos={MANDOS_DE_PUNTA.papel} />
          </div>
        ) : null}
      </section>
    </div>
  );
}
