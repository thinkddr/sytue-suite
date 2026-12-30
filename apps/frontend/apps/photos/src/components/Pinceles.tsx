/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La biblioteca de pinceles: los que vienen puestos y los de cada uno, por clases. El que se coge se
 * cambia en `EditorDePincel.tsx`; lo que se hace con las clases lo sabe `editor/biblioteca.ts`.
 */
import type { JSX } from 'preact';
import { useMemo, useRef, useState } from 'preact/hooks';
import { translate, type Locale } from '@sytue/i18n';
import {
  Button,
  cx,
  Dropdown,
  DURACION_DESHACER,
  Icon,
  IconButton,
  Input,
  MenuItem,
  MenuSeparator,
  usePrompt,
  useToast,
} from '@sytue/ui';
import {
  busca,
  cambiado,
  conClase,
  conPincel,
  conPinceles,
  deFichero,
  devuelta,
  enFichero,
  enOrden,
  llevado,
  NUEVOS,
  renombrada,
  sinClase,
  sinPincel,
  type Biblioteca,
  type ClasePropia,
  type PincelConNombre,
  type PincelPropio,
} from '../editor/biblioteca.js';
import { PINCELES_DE_SERIE } from '../editor/catalogo-pinceles.js';
import { formaEnNucleo, LADO_DE_FORMA, pincelesDe } from '../editor/nucleo.js';
import type { DePintar } from '../editor/pintando.js';
import type { Plano } from '../editor/plano.js';
import type { T } from '../i18n/index.js';
import { descargarBlob } from '../lib/descargar.js';
import { planoDeImagen } from '../lib/imagenLocal.js';
import { coincide } from '../lib/personal.js';
import { useBiblioteca } from '../lib/pinceles.js';
import { Grupo, Lista } from './Campos.js';
import { EditorDePincel } from './EditorDePincel.js';
import { GrupoDeMenu } from './MenuDeOpciones.js';
import { MuestraDePincel } from './MuestraDePincel.js';
import type { HerramientasVivas } from './useHerramientas.js';

type Clave = Parameters<T>[0];

/** De dónde se saca una forma. */
export type DeDonde = 'imagen' | 'seleccion';

/** Una clase, de serie o propia, como se ve. */
interface Clase {
  id: string;
  nombre: string;
  propia: boolean;
  pinceles: readonly PincelPropio[];
}

const sinExtension = (nombre: string): string => nombre.replace(/\.[^.]{1,6}$/, '');
const uuid = () => crypto.randomUUID();

const deSerie = (t: T): Clase[] =>
  PINCELES_DE_SERIE.map((c) => ({
    id: c.id,
    nombre: t(c.rotulo),
    propia: false,
    pinceles: c.pinceles.map(({ rotulo, ...p }) => ({ ...p, nombre: t(rotulo) })),
  }));

export function Pinceles({
  t,
  locale,
  m,
  h,
  persona,
}: {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
  h: DePintar;
  persona: string;
}): JSX.Element {
  const { pintura } = m;
  const { id } = pintura.cogidos[h];
  const toast = useToast();
  const { preguntar, dialogo } = usePrompt();
  const [propias, cambiar] = useBiblioteca(persona, () =>
    toast.notify({ tone: 'warning', title: t('editor.brushNotKept') }),
  );
  const serie = useMemo(() => deSerie(t), [t]);
  const clases = [...serie, ...propias.map((c) => ({ ...c, propia: true }))];
  const suya = clases.find((c) => c.pinceles.some((p) => p.id === id));
  const puesto = suya?.pinceles.find((p) => p.id === id);
  const [mirada, setMirada] = useState<string | null>(null);
  const clase = clases.find((c) => c.id === mirada) ?? suya ?? clases[0]!;
  const [buscado, setBuscado] = useState('');
  const [editando, setEditando] = useState(false);
  const fichero = useFichero();

  const avisar = (title: string): void => {
    toast.notify({ tone: 'warning', title });
  };
  const pedirNombre = async (titulo: Clave, mensaje: Clave, valor = '') =>
    (await preguntar({ titulo: t(titulo), mensaje: t(mensaje), valor }))?.trim() || null;

  const renombrar = async (
    mensaje: Clave,
    antes: string,
    como: (b: Biblioteca, nombre: string) => Biblioteca,
  ) => {
    const nombre = await pedirNombre('editor.layerRename', mensaje, antes);
    if (nombre) await cambiar((b) => como(b, nombre));
  };

  const coger = (p: PincelPropio) => {
    // El que es para otra herramienta se la pone.
    const con = p.con ?? h;
    if (con !== h) m.usar(con);
    pintura.coger(con, p.id, p);
  };

  /** Uno nuevo, en la clase que se mira si es suya, y puesto; si cabe. */
  const guardar = async (p: PincelConNombre, tras?: string) => {
    const nuevo = { ...p, id: uuid() };
    const nueva: ClasePropia = {
      id: uuid(),
      nombre: t('editor.brushMine'),
      creada: Date.now(),
      pinceles: [],
    };
    const queda = await cambiar((b) => conPincel(b, nuevo, clase.id, nueva, tras));
    const suClase = busca(queda, nuevo.id)?.clase;
    if (!suClase) {
      avisar(t('editor.brushNotKept')); // su clase está llena
      return false;
    }
    setMirada(suClase);
    setBuscado('');
    pintura.coger(h, nuevo.id, nuevo);
    return true;
  };

  /** Una imagen para una forma: de un fichero o de lo seleccionado; `null` si no la hay. */
  const imagenDe = async (de: DeDonde): Promise<readonly [Plano, string] | null> => {
    try {
      if (de === 'imagen') {
        const f = await fichero.elegir('image/*');
        return f && [await planoDeImagen(f, LADO_DE_FORMA), sinExtension(f.name)];
      }
      const plano = await pintura.deLoSeleccionado();
      if (plano) return [plano, t('editor.tabSelection')];
      avisar(t('editor.tipNothing'));
    } catch {
      avisar(t('editor.tipFailed'));
    }
    return null;
  };

  const estrenar = async (p: Omit<PincelConNombre, 'nombre'>, nombre: string) => {
    if (await guardar({ ...p, nombre })) setEditando(true);
  };
  const deImagen = async (de: DeDonde, color: boolean) => {
    const una = await imagenDe(de);
    if (!una) return;
    try {
      const punta = await formaEnNucleo(NUEVOS.imagen.punta, 0, una[0], { color });
      await estrenar({ ...NUEVOS.imagen, punta }, una[1]);
    } catch {
      avisar(t('editor.tipFailed'));
    }
  };

  const importar = async () => {
    const f = await fichero.elegir('.json,.abr');
    if (!f) return;
    const suyos = await pincelesDe(f).catch(() => null);
    if (!suyos?.pinceles.length) {
      avisar(t('editor.brushBad'));
      return;
    }
    const pinceles = deFichero(suyos, t('editor.paintBrush'), uuid);
    const nombre = suyos.nombre || sinExtension(f.name);
    const nueva: ClasePropia = { id: uuid(), nombre, creada: Date.now(), pinceles };
    const queda = await cambiar((b) => conClase(b, nueva));
    if (!busca(queda, pinceles[0]!.id)) return avisar(t('editor.brushNotKept')); // no caben más
    setMirada(nueva.id);
    toast.notify({
      tone: 'success',
      title: t('editor.brushImported', { count: pinceles.length }),
    });
  };

  const nuevaClase = async () => {
    const nombre = await pedirNombre('editor.brushGroupNew', 'editor.brushGroupName');
    if (!nombre) return;
    const nueva: ClasePropia = { id: uuid(), nombre, creada: Date.now(), pinceles: [] };
    await cambiar((b) => conClase(b, nueva));
    setMirada(nueva.id);
  };
  const duplicarClase = async () => {
    const { nombre } = clase;
    const pinceles = clase.pinceles.map((p) => ({ ...p, id: uuid() }));
    const suya: ClasePropia = { id: uuid(), nombre, creada: Date.now(), pinceles };
    await cambiar((b) => conClase(b, suya, clase.id));
    setMirada(suya.id);
  };
  /** Quita algo y ofrece volver a ponerlo como estaba. */
  const quitar = async (nombre: string, como: (b: Biblioteca) => Biblioteca) => {
    const antes = propias;
    await cambiar(como);
    toast.notify({
      tone: 'success',
      title: t('editor.brushDeleted', { name: nombre }),
      duration: DURACION_DESHACER,
      action: { label: t('gallery.undo'), onClick: () => void cambiar((b) => devuelta(b, antes)) },
    });
  };

  const vistos = buscado.trim()
    ? clases.flatMap((c) => c.pinceles.filter((p) => coincide(buscado, [p.nombre, c.nombre])))
    : clase.pinceles;
  const propio = suya?.propia ? puesto : undefined;

  return (
    <Grupo rotulo={t('editor.brushes')} dicho={puesto?.nombre}>
      <Input
        type="search"
        size="sm"
        aria-label={t('editor.brushSearch')}
        placeholder={t('editor.brushSearch')}
        value={buscado}
        onInput={(e) => setBuscado(e.currentTarget.value)}
      />
      {buscado.trim() ? null : (
        <div class="flex items-center gap-1">
          <div class="min-w-0 flex-1">
            <Lista
              rotulo={t('editor.brushGroup')}
              valor={clase.id}
              opciones={clases.map((c) => ({ valor: c.id, rotulo: c.nombre }))}
              alCambiar={setMirada}
            />
          </div>
          <Dropdown
            label={t('editor.selMore', { name: clase.nombre })}
            align="end"
            cierraAlElegir
            trigger={(props) => (
              <IconButton {...props} size="sm" label={t('editor.selMore', { name: clase.nombre })}>
                <Icon name="ellipsis" size={16} />
              </IconButton>
            )}
          >
            <MenuItem icon={<Icon name="plus" size={16} />} onClick={() => void nuevaClase()}>
              {t('editor.brushGroupNew')}
            </MenuItem>
            <MenuItem
              disabled={!clase.propia}
              icon={<Icon name="pen" size={16} />}
              onClick={() =>
                void renombrar('editor.brushGroupName', clase.nombre, (b, x) =>
                  renombrada(b, clase.id, x),
                )
              }
            >
              {t('editor.layerRename')}
            </MenuItem>
            <MenuItem icon={<Icon name="copies" size={16} />} onClick={() => void duplicarClase()}>
              {t('editor.layerDuplicate')}
            </MenuItem>
            <MenuItem
              disabled={clase.pinceles.length === 0}
              icon={<Icon name="download" size={16} />}
              onClick={() =>
                descargarBlob(
                  new Blob([enFichero({ ...clase, creada: 0 })], { type: 'application/json' }),
                  `${clase.nombre}.json`,
                )
              }
            >
              {t('editor.brushExport')}
            </MenuItem>
            <MenuItem icon={<Icon name="upload" size={16} />} onClick={() => void importar()}>
              {t('editor.brushImport')}
            </MenuItem>
            <MenuSeparator />
            {(['nombre', 'fecha'] as const).map((por) => (
              <MenuItem
                key={por}
                disabled={propias.length < 2}
                onClick={() => void cambiar((b) => enOrden(b, por))}
              >
                {t(por === 'nombre' ? 'editor.brushSortName' : 'editor.brushSortDate')}
              </MenuItem>
            ))}
            <MenuSeparator />
            <MenuItem
              danger
              disabled={!clase.propia}
              icon={<Icon name="trash" size={16} />}
              onClick={() => void quitar(clase.nombre, (b) => sinClase(b, clase.id))}
            >
              {t('editor.layerDelete')}
            </MenuItem>
          </Dropdown>
        </div>
      )}
      {vistos.length === 0 ? (
        <p class="text-text-muted text-xs">
          {t(buscado.trim() ? 'editor.brushNone' : 'editor.brushEmpty')}
        </p>
      ) : (
        <Muestras
          key={buscado.trim() || clase.id}
          locale={locale}
          rotulo={buscado.trim() ? t('editor.brushSearch') : clase.nombre}
          pinceles={vistos}
          puesto={id}
          alCoger={coger}
        />
      )}
      <div class="flex items-center gap-1">
        <Button
          variant="secondary"
          size="sm"
          class="mr-auto min-w-0"
          onClick={() => setEditando(true)}
        >
          {t('editor.brushEdit')}
        </Button>
        <Dropdown
          label={t('editor.brushCreate')}
          align="end"
          cierraAlElegir
          trigger={(props) => (
            <IconButton {...props} size="sm" label={t('editor.brushCreate')}>
              <Icon name="plus" size={16} />
            </IconButton>
          )}
        >
          {(['redondo', 'cuadrado'] as const).map((x) => {
            const rotulo = t(x === 'redondo' ? 'editor.tipRound' : 'editor.tipSquare');
            return (
              <MenuItem key={x} onClick={() => void estrenar(NUEVOS[x], rotulo)}>
                {rotulo}
              </MenuItem>
            );
          })}
          <MenuSeparator />
          <DeUnaImagen t={t} hay={!!m.seleccion.seleccion} alElegir={deImagen} />
        </Dropdown>
        {propio ? (
          <Dropdown
            label={t('editor.selMore', { name: propio.nombre })}
            align="end"
            cierraAlElegir
            trigger={(props) => (
              <IconButton {...props} size="sm" label={t('editor.selMore', { name: propio.nombre })}>
                <Icon name="ellipsis" size={16} />
              </IconButton>
            )}
          >
            <MenuItem
              icon={<Icon name="pen" size={16} />}
              onClick={() =>
                void renombrar('editor.brushName', propio.nombre, (b, x) =>
                  cambiado(b, id, { nombre: x }),
                )
              }
            >
              {t('editor.layerRename')}
            </MenuItem>
            <MenuItem
              icon={<Icon name="copies" size={16} />}
              onClick={() => {
                const copia = { ...propio, id: uuid() };
                void cambiar((b) => conPinceles(b, suya!.id, [copia], id));
              }}
            >
              {t('editor.layerDuplicate')}
            </MenuItem>
            {(['editor.brushMoveTo', 'editor.selCopyTo'] as const).map((rotulo) => (
              <Destinos
                key={rotulo}
                rotulo={t(rotulo)}
                clases={propias.filter((c) => c.id !== suya!.id)}
                alElegir={(otra) =>
                  void cambiar((b) =>
                    llevado(b, id, otra, rotulo === 'editor.selCopyTo' ? uuid() : undefined),
                  )
                }
              />
            ))}
            <MenuSeparator />
            <MenuItem
              danger
              icon={<Icon name="trash" size={16} />}
              onClick={() => void quitar(propio.nombre, (b) => sinPincel(b, id))}
            >
              {t('editor.layerDelete')}
            </MenuItem>
          </Dropdown>
        ) : null}
      </div>
      {editando ? (
        <EditorDePincel
          {...{ t, locale, m }}
          nombre={puesto?.nombre ?? ''}
          pincel={pintura.deAhora(h)}
          alCambiar={(p) => pintura.coger(h, id, p)}
          imagenDe={async (de) => (await imagenDe(de))?.[0] ?? null}
          alRestablecer={puesto && (() => pintura.coger(h, id, puesto))}
          alGuardar={
            propio &&
            (async () => {
              const ahora = pintura.deAhora(h);
              await cambiar((b) => cambiado(b, id, ahora));
              toast.notify({ tone: 'success', title: t('editor.brushSaved') });
            })
          }
          alGuardarComo={async () => {
            const nombre = await pedirNombre(
              'editor.brushSaveAs',
              'editor.brushName',
              puesto?.nombre,
            );
            if (nombre) await guardar({ ...pintura.deAhora(h), nombre }, propio && id);
          }}
          alCerrar={() => setEditando(false)}
        />
      ) : null}
      {fichero.campo}
      {dialogo}
    </Grupo>
  );
}

/** Los que se enseñan de una vez: en los ficheros que se reparten van cientos. */
const A_LA_VISTA = 60;

/** Unos pinceles, cada uno con un trazo suyo, y cómo ver los que falten. */
function Muestras({
  locale,
  rotulo,
  pinceles,
  puesto,
  alCoger,
}: {
  locale: Locale;
  rotulo: string;
  pinceles: readonly PincelPropio[];
  puesto: string;
  alCoger: (p: PincelPropio) => void;
}): JSX.Element {
  const [cuantos, setCuantos] = useState(A_LA_VISTA);
  return (
    <>
      <div class="grid grid-cols-2 gap-1" role="group" aria-label={rotulo}>
        {pinceles.slice(0, cuantos).map((p) => (
          <button
            key={p.id}
            type="button"
            aria-pressed={p.id === puesto}
            title={p.nombre}
            onClick={() => alCoger(p)}
            class={cx(
              'sytue-focus-ring flex min-w-0 flex-col gap-1 rounded-sm border px-1.5 py-1 text-left text-xs transition-colors duration-150',
              p.id === puesto
                ? 'border-primary bg-selected text-primary-text'
                : 'border-border hover:bg-bg-subtle',
            )}
          >
            <MuestraDePincel pincel={p} />
            <span class="max-w-full truncate">{p.nombre}</span>
          </button>
        ))}
      </div>
      {pinceles.length > cuantos ? (
        <Button
          variant="ghost"
          size="sm"
          class="mx-auto"
          onClick={() => setCuantos(cuantos + A_LA_VISTA)}
        >
          {translate(locale, 'notifications.loadMore')}
        </Button>
      ) : null}
    </>
  );
}

/** Las clases propias a las que se puede llevar un pincel. */
function Destinos({
  rotulo,
  clases,
  alElegir,
}: {
  rotulo: string;
  clases: Biblioteca;
  alElegir: (clase: string) => void;
}): JSX.Element | null {
  return clases.length > 0 ? (
    <GrupoDeMenu rotulo={rotulo}>
      {clases.map((c) => (
        <MenuItem key={c.id} onClick={() => alElegir(c.id)}>
          <span class="truncate">{c.nombre}</span>
        </MenuItem>
      ))}
    </GrupoDeMenu>
  ) : null;
}

/** De qué imagen se saca una forma, con sus colores o sin ellos. */
export function DeUnaImagen({
  t,
  hay,
  alElegir,
}: {
  t: T;
  /** Hay algo seleccionado. */
  hay: boolean;
  alElegir: (de: DeDonde, color: boolean) => Promise<void>;
}): JSX.Element {
  return (
    <>
      {(
        [
          ['imagen', false, 'editor.tipOfImage'],
          ['imagen', true, 'editor.tipOfImageColor'],
          ['seleccion', false, 'editor.tipOfSelection'],
          ['seleccion', true, 'editor.tipOfSelectionColor'],
        ] as const
      ).map(([de, color, rotulo]) => (
        <MenuItem
          key={rotulo}
          disabled={de === 'seleccion' && !hay}
          icon={<Icon name={de === 'imagen' ? 'image' : 'marquesina'} size={16} />}
          onClick={() => void alElegir(de, color)}
        >
          {t(rotulo)}
        </MenuItem>
      ))}
    </>
  );
}

/** Pide un fichero; `null` si no se elige ninguno. */
function useFichero() {
  const campo = useRef<HTMLInputElement>(null);
  const elegido = useRef<((f: File | null) => void) | null>(null);
  const acabar = (f: File | null) => {
    elegido.current?.(f);
    elegido.current = null;
  };
  return {
    elegir: (acepta: string) =>
      new Promise<File | null>((si) => {
        acabar(null);
        elegido.current = si;
        campo.current!.accept = acepta;
        campo.current!.click();
      }),
    campo: (
      <input
        ref={campo}
        type="file"
        class="hidden"
        tabIndex={-1}
        aria-hidden="true"
        onCancel={() => acabar(null)}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0] ?? null;
          e.currentTarget.value = '';
          acabar(f);
        }}
      />
    ),
  };
}
