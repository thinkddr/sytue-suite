/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ha hecho en una foto, para volver a cualquier momento, y las capturas, que son
 * ediciones guardadas con nombre. Los dos sirven también de partida al pincel de deshacer.
 */
import type { ComponentChildren, JSX, RefObject } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { formatDateTime, formatTime, type Locale } from '@sytue/i18n';
import {
  Button,
  cx,
  Dropdown,
  DURACION_DESHACER,
  Icon,
  IconButton,
  MenuItem,
  MenuSeparator,
  usePrompt,
  useToast,
} from '@sytue/ui';
import { SubidaFallida } from '../client/galeriaDelEditor.js';
import type { Captura } from '../editor/archivo.js';
import { capaNueva } from '../editor/catalogo.js';
import { decirMomento } from '../editor/catalogo-historial.js';
import { nombreLimpio } from '../editor/compuestas.js';
import { cabeCaptura, futurosDe, lineaDe, momentoDe } from '../editor/historial.js';
import { ponerPixeles } from '../editor/geometria.js';
import { validaReceta, type Receta } from '../editor/receta.js';
import type { T } from '../i18n/index.js';
import { Deslizador, Opcion } from './Campos.js';
import { nombreDe } from './ListaDeCapas.js';
import { deCaptura, deMomento, type Fijada } from './useHistorial.js';
import type { MesaViva } from './useMesa.js';

/** Lo que depende de dónde esté guardada la foto. */
export interface DeLaFoto {
  /** El historial y las capturas se guardan con ella. */
  guarda: boolean;
  /** Pone en la galería otra foto como esta, con esa edición. */
  crear: (receta: Receta) => Promise<void>;
}

export function PanelDeHistorial({
  t,
  locale,
  mesa,
  deLaFoto,
}: {
  t: T;
  locale: Locale;
  mesa: MesaViva;
  deLaFoto: DeLaFoto;
}): JSX.Element {
  const { h, ayudas, miniatura } = mesa;
  const { historial } = h;
  const { momentos: conMiniatura } = ayudas.prefs;
  const linea = useMemo(() => lineaDe(historial), [historial]);
  const futuros = useMemo(() => futurosDe(historial), [historial]);
  const aqui = linea.findIndex((m) => m.id === historial.ahora);
  const actual = useRef<HTMLLIElement>(null);
  useEffect(() => {
    actual.current?.scrollIntoView?.({ block: 'nearest' });
  }, [historial.ahora]);
  const fila = {
    fijada: h.fijada?.de,
    t,
    alFijar: mesa.herramientas.pintura.fijar,
    miniatura: conMiniatura ? miniatura : null,
  };
  return (
    <>
      <Deslizador
        id="editor-momento"
        rotulo={t('editor.position')}
        valor={aqui + 1}
        limites={[1, Math.max(2, linea.length)]}
        paso={1}
        escrito={`${aqui + 1} / ${linea.length}`}
        alCambiar={(n) => h.irA(linea[Math.min(n, linea.length) - 1]!.id)}
      />
      <div class="flex flex-col gap-2">
        <div class="flex flex-wrap gap-1">
          <Opcion
            puesta={conMiniatura}
            alPulsar={() => ayudas.cambiarPrefs((p) => ({ ...p, momentos: !p.momentos }))}
          >
            {t('editor.historyThumbs')}
          </Opcion>
          {deLaFoto.guarda && !h.deFrente ? (
            <Opcion puesta={h.conHistoria} alPulsar={() => h.setConHistoria(!h.conHistoria)}>
              {t('editor.historyKeep')}
            </Opcion>
          ) : null}
        </div>
        {h.conHistoria ? (
          <p class="text-text-muted text-xs">{t('editor.historyKeepHint')}</p>
        ) : null}
      </div>
      {h.deFrente ? null : <Capturas {...{ t, locale, mesa, deLaFoto, fila }} />}
      <section aria-labelledby="editor-momentos" class="flex flex-col gap-1">
        <h3 id="editor-momentos" class="text-sm font-medium">
          {t('editor.historyMoments')}
        </h3>
        {/* Lo último, arriba: es a donde se vuelve casi siempre. */}
        <ol class="-mx-2 flex flex-col">
          {linea.toReversed().map((m, i) => {
            const suya = m.id === historial.ahora;
            const rotulo = decirMomento(t, (p) => nombreDe(t, p), momentoDe(historial, m.antes), m);
            const otros = futuros.get(m.id);
            return (
              <Fila
                key={m.id}
                {...fila}
                refDe={suya ? actual : undefined}
                rotulo={rotulo}
                cuando={conMiniatura ? hora(locale, m.cuando) : ''}
                receta={m.receta}
                de={deMomento(m.id)}
                suya={suya}
                deshecho={linea.length - 1 - i > aqui}
                alPulsar={() => h.irA(m.id)}
              >
                {otros ? (
                  <IconButton
                    size="sm"
                    label={t('editor.historyFutures', { name: rotulo, count: otros })}
                    onClick={() => h.otroFuturo(m.id)}
                  >
                    <Icon name="swap" size={14} />
                  </IconButton>
                ) : null}
              </Fila>
            );
          })}
        </ol>
      </section>
    </>
  );
}

/** Cuándo fue: si es de hoy, con la hora basta. */
function hora(locale: Locale, cuando: number): string {
  if (!cuando) return '';
  const hoy = new Date(cuando).toDateString() === new Date().toDateString();
  return hoy
    ? formatTime(locale, cuando)
    : formatDateTime(locale, cuando, { dateStyle: 'medium', timeStyle: 'short' });
}

type Miniaturas = MesaViva['miniatura'];

interface DeFila {
  /** De qué parte el pincel de deshacer. */
  fijada: string | undefined;
  t: T;
  alFijar: (cual: Fijada) => void;
  miniatura: Miniaturas | null;
}

/** Una edición a la que se puede volver. */
function Fila({
  refDe,
  rotulo,
  cuando,
  receta,
  de,
  suya = false,
  deshecho = false,
  descripcion,
  alPulsar,
  children,
  fijada,
  t,
  alFijar,
  miniatura,
}: DeFila & {
  refDe?: RefObject<HTMLLIElement | null> | undefined;
  rotulo: string;
  cuando: string;
  receta: Receta;
  de: string;
  /** Es donde se está. */
  suya?: boolean;
  /** Va después de donde se está. */
  deshecho?: boolean;
  /** Lo que hace pulsarla, si su nombre no lo dice. */
  descripcion?: string;
  alPulsar: () => void;
  children?: ComponentChildren;
}): JSX.Element {
  const puesta = fijada === de;
  return (
    <li
      {...(refDe ? { ref: refDe } : {})}
      class={cx('group flex items-center gap-1 rounded-md pr-1', suya && 'bg-primary/10')}
    >
      <button
        type="button"
        aria-current={suya ? 'step' : undefined}
        aria-label={descripcion}
        title={descripcion}
        onClick={alPulsar}
        class={cx(
          'sytue-focus-ring hover:bg-bg-subtle flex min-h-8 min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-1 text-left text-sm pointer-coarse:min-h-[max(44px,2.75rem)]',
          suya && 'font-medium',
          deshecho && 'text-text-muted',
        )}
      >
        {miniatura ? <Miniatura receta={receta} hacer={miniatura} /> : null}
        <span class="flex min-w-0 flex-1 flex-col">
          <span class="truncate">{rotulo}</span>
          {cuando ? (
            <span class="text-text-muted truncate text-xs font-normal tabular-nums">{cuando}</span>
          ) : null}
        </span>
      </button>
      {children}
      <IconButton
        size="sm"
        label={t('editor.historySource', { name: rotulo })}
        aria-pressed={puesta}
        onClick={() => alFijar({ de, receta })}
        class={cx(
          !puesta &&
            'opacity-0 group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100',
        )}
      >
        <Icon name="pincel" size={14} />
      </IconButton>
    </li>
  );
}

/** Las miniaturas se pintan de una en una, para no quitarle el sitio a la foto. */
let turno: Promise<unknown> = Promise.resolve();

function Miniatura({ receta, hacer }: { receta: Receta; hacer: Miniaturas }): JSX.Element {
  const lienzo = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    let vivo = true;
    const pintar = async () => {
      const [c, plano] = [lienzo.current, vivo ? await hacer(receta).catch(() => null) : null];
      if (!vivo || !c || !plano) return;
      ponerPixeles(c, plano);
    };
    // Solo las que se ven: puede haber cientos.
    const obs = new IntersectionObserver((vistas) => {
      if (!vistas.some((x) => x.isIntersecting)) return;
      obs.disconnect();
      turno = turno.then(pintar);
    });
    obs.observe(lienzo.current!);
    return () => {
      vivo = false;
      obs.disconnect();
    };
  }, [receta, hacer]);
  return (
    <canvas
      ref={lienzo}
      aria-hidden="true"
      width={48}
      height={36}
      class="bg-bg-subtle h-9 w-12 shrink-0 rounded-sm object-contain"
    />
  );
}

function Capturas({
  t,
  locale,
  mesa,
  deLaFoto,
  fila,
}: {
  t: T;
  locale: Locale;
  mesa: MesaViva;
  deLaFoto: DeLaFoto;
  fila: DeFila;
}): JSX.Element {
  const { h, herramientas: m } = mesa;
  const { capturas } = h.historial;
  const { preguntar, dialogo } = usePrompt();
  const toast = useToast();
  const [creando, setCreando] = useState(false);
  const llamada = (c: Captura): string => c.nombre ?? hora(locale, c.cuando);
  const anyadir = async () => {
    const nombre = await preguntar({
      titulo: t('editor.snapshotAdd'),
      mensaje: t('editor.snapshotName'),
      confirmLabel: t('editor.save'),
      permitirVacio: true,
    });
    if (nombre !== null) h.capturar(nombreLimpio(nombre));
  };
  const enUnaCapa = (c: Captura) => {
    const capa = capaNueva('antes', {
      nombre: llamada(c),
      ...(c.pasos.length > 0 && { edicion: [...c.pasos] }),
    });
    if (validaReceta({ ...h.receta, pasos: [...h.receta.pasos, capa] }) !== null) {
      mesa.setAviso(t('editor.snapshotTooBig'));
      return;
    }
    mesa.setAviso('');
    m.usar('mover');
    m.estrenar(capa);
  };
  const enOtraFoto = async (c: Captura) => {
    setCreando(true);
    mesa.setAviso(t('editor.snapshotPhotoMaking'));
    try {
      await deLaFoto.crear({ version: 1, pasos: c.pasos });
      mesa.setAviso(t('editor.snapshotPhotoDone'));
    } catch (e) {
      mesa.setAviso(e instanceof SubidaFallida ? e.message : t('editor.snapshotPhotoFailed'));
    } finally {
      setCreando(false);
    }
  };
  const quitar = (c: Captura) => {
    h.quitarCaptura(c.cuando);
    toast.notify({
      title: t('editor.snapshotDeleted'),
      duration: DURACION_DESHACER,
      action: { label: t('editor.undo'), onClick: () => h.ponerCapturas(capturas) },
    });
  };
  const caben = cabeCaptura(h.historial);
  return (
    <section aria-labelledby="editor-capturas" class="flex flex-col gap-1">
      <div class="flex items-center justify-between gap-2">
        <h3 id="editor-capturas" class="text-sm font-medium">
          {t('editor.snapshots')}
        </h3>
        <Button
          variant="ghost"
          size="sm"
          leadingIcon={<Icon name="camera" />}
          disabled={!caben}
          onClick={() => void anyadir()}
        >
          {t('editor.snapshotAdd')}
        </Button>
      </div>
      {!caben || !deLaFoto.guarda ? (
        <p class="text-text-muted text-xs">
          {t(caben ? 'editor.snapshotsLost' : 'editor.snapshotsFull')}
        </p>
      ) : null}
      {capturas.length > 0 ? (
        <ul class="-mx-2 flex flex-col">
          {capturas.map((c) => {
            const name = llamada(c);
            const opciones = t('editor.snapshotOptions', { name });
            return (
              <Fila
                key={c.cuando}
                {...fila}
                rotulo={name}
                cuando={c.nombre && fila.miniatura ? hora(locale, c.cuando) : ''}
                receta={{ version: 1, pasos: c.pasos }}
                de={deCaptura(c)}
                descripcion={t('editor.snapshotRestore', { name })}
                alPulsar={() => h.restaurar(c, name)}
              >
                <Dropdown
                  label={opciones}
                  align="end"
                  cierraAlElegir
                  trigger={(props) => (
                    <IconButton {...props} size="sm" label={opciones}>
                      <Icon name="ellipsis" size={16} />
                    </IconButton>
                  )}
                >
                  <MenuItem icon={<Icon name="capas" size={16} />} onClick={() => enUnaCapa(c)}>
                    {t('editor.snapshotLayer')}
                  </MenuItem>
                  <MenuItem
                    icon={<Icon name="image" size={16} />}
                    disabled={creando}
                    onClick={() => void enOtraFoto(c)}
                  >
                    {t('editor.snapshotPhoto')}
                  </MenuItem>
                  <MenuSeparator />
                  <MenuItem icon={<Icon name="trash" size={16} />} danger onClick={() => quitar(c)}>
                    {t('editor.layerDelete')}
                  </MenuItem>
                </Dropdown>
              </Fila>
            );
          })}
        </ul>
      ) : null}
      {dialogo}
    </section>
  );
}
