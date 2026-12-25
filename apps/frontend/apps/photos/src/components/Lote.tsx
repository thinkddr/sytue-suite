/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La barra de selección y lo que se hace con varias fotos a la vez. La comparten la
 * galería, un álbum y los álbumes cifrados: cambia qué mandos lleva cada una.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  cx,
  Dropdown,
  DURACION_DESHACER,
  FILA_UNICA_EN_MOVIL,
  formatBytes,
  Icon,
  IconButton,
  MASCARA_SCROLL_X,
  MenuItem,
  MenuSeparator,
  Spinner,
  Toolbar,
  useScrollRestante,
  useToast,
  type IconName,
  type ToastInput,
} from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import {
  albumesParaAnyadir,
  ErrorDeFotos,
  guardarReceta,
  obtenerReceta,
  type Album,
  type Foto,
} from '../client/photosApi.js';
import { girada, pegarAjustes } from '../editor/ajustes.js';
import type { Receta } from '../editor/receta.js';
import {
  ajustesCopiados,
  copiarAjustes,
  RecetasEnLote,
  type RecetaCambiada,
} from '../lib/recetasEnLote.js';
import { rutaDelAlbum } from '../lib/ruta.js';
import type { useT } from '../i18n/index.js';
import { useAvisoDeFallo } from './Fallo.js';
import { Filete } from './Visor.js';

type T = ReturnType<typeof useT>;

/**
 * El rótulo de un mando de la barra de selección: a la vista desde `xl`, y por
 * debajo solo para el lector de pantalla (el `title` del botón lo enseña al pasar).
 *
 * A 1280 la barra entera cabe en una línea con sitio de sobra. A 1024 solo hay 942 px, y
 * con los rótulos de los idiomas largos ya no cabría y se partiría en dos líneas, que es
 * justo lo que tenía. Sin rótulos cabe en un teléfono.
 */
const ROTULO_DE_LOTE = 'max-xl:sr-only';

/** Un mando de la barra: icono y rótulo, de fantasma. */
export function MandoDeLote({
  icono,
  rotulo,
  children,
  ...resto
}: {
  icono: JSX.Element;
  rotulo: string;
  /** Lo que se lee siempre en vez del rótulo (un progreso). */
  children?: ComponentChildren;
  disabled?: boolean;
  loading?: boolean;
  onClick?: () => void;
}): JSX.Element {
  return (
    <Button variant="ghost" size="sm" leadingIcon={icono} title={rotulo} {...resto}>
      {children ?? <span class={ROTULO_DE_LOTE}>{rotulo}</span>}
    </Button>
  );
}

/**
 * Los álbumes que ofrece un menú. Se piden al ir a abrirlo; un FALLO no se guarda como
 * lista vacía —el menú salía en blanco y no volvía a pedirse—: se dice y se reintenta, o
 * se vuelve a pedir al abrirlo otra vez.
 */
export function useAlbumesDeMenu(): {
  albumes: Album[] | null;
  estado: 'cargando' | 'fallo' | null;
  cargar: () => void;
  /** Tras crear uno: la próxima vez se vuelven a pedir. */
  olvidar: () => void;
} {
  const [albumes, setAlbumes] = useState<Album[] | null>(null);
  const [fallo, setFallo] = useState(false);
  // El ratón abre el menú con `mousedown` y con `focus`: es una sola petición.
  const pidiendo = useRef(false);
  const montado = useRef(true);
  useEffect(() => {
    montado.current = true;
    return () => {
      montado.current = false;
    };
  }, []);
  const cargar = useCallback(() => {
    if (albumes !== null || pidiendo.current) return;
    pidiendo.current = true;
    setFallo(false);
    albumesParaAnyadir()
      .then((l) => montado.current && setAlbumes(l))
      .catch(() => montado.current && setFallo(true))
      .finally(() => {
        pidiendo.current = false;
      });
  }, [albumes]);
  const olvidar = useCallback(() => setAlbumes(null), []);
  return {
    albumes,
    estado: albumes !== null ? null : fallo ? 'fallo' : 'cargando',
    cargar,
    olvidar,
  };
}

/** La fila que va donde iría la lista mientras llega, o si no ha llegado. */
export function EstadoDeAlbumes({
  t,
  locale,
  estado,
  alReintentar,
}: {
  t: T;
  locale: Locale;
  estado: 'cargando' | 'fallo';
  alReintentar: () => void;
}): JSX.Element {
  return estado === 'cargando' ? (
    <div class="flex items-center justify-center px-3 py-2">
      <Spinner size={16} />
    </div>
  ) : (
    <>
      <p role="alert" class="text-text-muted px-3 py-1.5 text-sm">
        {t('albums.loadFailed')}
      </p>
      <MenuItem icon={<Icon name="rotate" size={16} />} onClick={alReintentar}>
        {translate(locale, 'action.retry')}
      </MenuItem>
    </>
  );
}

/** «Añadidas a X», con la salida a verlo. Lleva UNA acción: con «Deshacer», no va esta. */
export const avisoDeAnyadidas = (
  t: T,
  count: number,
  album: { id: string; title: string },
): ToastInput => ({
  tone: 'success',
  title: t('gallery.addedToAlbum', { count, title: album.title }),
  duration: DURACION_DESHACER,
  action: {
    label: t('gallery.viewAlbum'),
    onClick: () => {
      window.location.href = rutaDelAlbum(album.id);
    },
  },
});

/** Una lista de álbumes dentro del menú de la barra: los del servidor o los cifrados. */
export interface SeccionDeAlbumes {
  clave: string;
  /** Mientras no ha llegado la lista, o si falló; `null` con ella. */
  estado?: 'cargando' | 'fallo' | null;
  alReintentar?: () => void;
  icono?: IconName;
  /** Rótulo y acción de «Álbum nuevo»; sin él, solo se elige uno de los que hay. */
  nuevo?: { rotulo: string; alElegir: () => void };
  albumes: readonly { id: string; titulo: string }[];
  alElegir: (id: string) => void;
}

/** «¿A qué álbum van?»: un solo menú, con el nuevo arriba. */
export function MenuDeAlbumes({
  t,
  locale,
  rotulo,
  disabled,
  alAbrir,
  secciones,
}: {
  t: T;
  locale: Locale;
  rotulo: string;
  disabled: boolean;
  /** Al ir a abrirlo: la lista se pide entonces, no al entrar en la selección. */
  alAbrir: () => void;
  secciones: readonly SeccionDeAlbumes[];
}): JSX.Element {
  return (
    <Dropdown
      label={rotulo}
      align="end"
      trigger={(props) => (
        <Button
          {...props}
          variant="ghost"
          size="sm"
          leadingIcon={<Icon name="album" />}
          disabled={disabled}
          title={rotulo}
          onMouseDown={alAbrir}
          onFocus={alAbrir}
        >
          <span class={ROTULO_DE_LOTE}>{rotulo}</span>
        </Button>
      )}
    >
      {(cerrar) =>
        secciones.map(({ clave, icono, nuevo, albumes, alElegir, estado, alReintentar }, i) => (
          <div key={clave} role="group">
            {i > 0 ? <MenuSeparator /> : null}
            {nuevo ? (
              <MenuItem
                icon={<Icon name="plus" size={16} />}
                onClick={() => {
                  cerrar();
                  nuevo.alElegir();
                }}
              >
                {nuevo.rotulo}
              </MenuItem>
            ) : null}
            {nuevo && (albumes.length > 0 || estado) ? <MenuSeparator /> : null}
            {estado ? (
              <EstadoDeAlbumes
                t={t}
                locale={locale}
                estado={estado}
                alReintentar={alReintentar ?? alAbrir}
              />
            ) : null}
            {albumes.map((a) => (
              <MenuItem
                key={a.id}
                {...(icono ? { icon: <Icon name={icono} size={16} /> } : {})}
                onClick={() => {
                  cerrar();
                  alElegir(a.id);
                }}
              >
                {a.titulo}
              </MenuItem>
            ))}
          </div>
        ))
      }
    </Dropdown>
  );
}

/**
 * UNA BARRA DE CONTEXTO, NO UNA FILA DE BOTONES. Se lee de izquierda a derecha: cómo se
 * sale y cuántas van, con lo que pesan; lo que se puede hacer con ellas, de fantasma y con
 * su icono; lo menos frecuente, en «Más acciones»; y, tras un filete y en el extremo, lo
 * que las quita. Eso va SOLO a la derecha a propósito: sin vecino a ese lado, un clic que
 * se pasa no lo pulsa.
 *
 * Pegajosa: en una galería de miles tiene que seguir a mano cuando lo marcado está tres
 * pantallas más arriba. En móvil es UNA fila que se desplaza de lado (ver scrollX.ts).
 * `bg-surface-raised` y no `bg-surface`: va encima de las fotos, y `surface` es translúcida
 * en el tema traslúcido.
 */
export function BarraDeLote({
  t,
  locale,
  cuantas,
  bytes,
  todas,
  parcial = false,
  alSalir,
  alElegirTodas,
  alInvertir,
  children,
  mas,
  quitar,
}: {
  t: T;
  locale: Locale;
  cuantas: number;
  /** Lo que pesan juntas. */
  bytes: number;
  /** Ya están marcadas todas las que hay a la vista. */
  todas: boolean;
  /** Quedan fotos sin cargar: «todas» son las cargadas, y se dice. */
  parcial?: boolean;
  alSalir: () => void;
  alElegirTodas: () => void;
  alInvertir: () => void;
  children?: ComponentChildren;
  /** Los elementos de «Más acciones», debajo de invertir. */
  mas?: (cerrar: () => void) => ComponentChildren;
  quitar?: { icono: IconName; rotulo: string; ocupado?: boolean; alPulsar: () => void } | undefined;
}): JSX.Element {
  const { ref, queda } = useScrollRestante<HTMLDivElement>(true);
  return (
    <Toolbar
      aria-label={t('gallery.select')}
      ref={ref}
      data-scroll-x
      class={cx(
        'border-border bg-surface-raised sticky top-0 z-20 mb-4 flex flex-wrap items-center gap-1 rounded-md border px-2 py-1.5 shadow-[var(--shadow-sm)]',
        FILA_UNICA_EN_MOVIL,
        queda && MASCARA_SCROLL_X,
      )}
    >
      <IconButton label={t('gallery.cancelSelection')} size="lg" onClick={alSalir}>
        <Icon name="close" />
      </IconButton>
      <span
        class="mr-auto flex items-baseline gap-2 px-1 text-sm font-medium whitespace-nowrap tabular-nums"
        role="status"
        aria-live="polite"
      >
        {t('gallery.selectedCount', { count: cuantas })}
        {cuantas > 0 ? (
          <span class="text-text-muted text-xs font-normal">
            {formatBytes(locale, bytes)}
            {todas && parcial ? ` · ${t('gallery.selectedLoaded')}` : ''}
          </span>
        ) : null}
      </span>
      <MandoDeLote
        icono={<Icon name="check" />}
        rotulo={t('gallery.selectAll')}
        disabled={todas}
        onClick={alElegirTodas}
      />
      {children}
      <Dropdown
        label={t('gallery.more')}
        align="end"
        trigger={(props) => (
          <IconButton {...props} label={t('gallery.more')} size="lg">
            <Icon name="ellipsis" />
          </IconButton>
        )}
      >
        {(cerrar) => (
          <>
            <MenuItem
              icon={<Icon name="swap" size={16} />}
              onClick={() => {
                cerrar();
                alInvertir();
              }}
            >
              {t('gallery.invertSelection')}
            </MenuItem>
            {mas?.(cerrar)}
          </>
        )}
      </Dropdown>
      {quitar ? (
        <>
          <Filete />
          <IconButton
            label={quitar.rotulo}
            tone="danger"
            size="lg"
            disabled={cuantas === 0 || quitar.ocupado === true}
            onClick={quitar.alPulsar}
          >
            <Icon name={quitar.icono} />
          </IconButton>
        </>
      ) : null}
    </Toolbar>
  );
}

const PUERTO_DE_RECETAS = { obtener: obtenerReceta, guardar: guardarReceta };

/**
 * Girar varias y copiar y pegar ajustes. Nada toca el original: es la receta de cada foto.
 * Las dos acciones devuelven las que no se pudieron, que son las que hay que dejar
 * marcadas: repetir sobre ellas no gira dos veces (`RecetasEnLote`).
 */
export function useAjustesEnLote({
  t,
  locale,
  alCambiar,
}: {
  t: T;
  locale: Locale;
  alCambiar: (cambiadas: readonly RecetaCambiada[]) => void;
}) {
  const toast = useToast();
  const avisarFallo = useAvisoDeFallo(locale);
  const [recetas] = useState(() => new RecetasEnLote(PUERTO_DE_RECETAS));
  const [copiada, setCopiada] = useState<Receta | null>(ajustesCopiados);
  const [ocupado, setOcupado] = useState(false);

  const aplicar = async (
    accion: string,
    ids: readonly string[],
    cambio: (r: Receta) => Receta,
  ): Promise<{ cambiadas: RecetaCambiada[]; fallidas: string[] }> => {
    setOcupado(true);
    const { cambiadas, fallidas, errores } = await recetas.aplicar(accion, ids, cambio);
    setOcupado(false);
    if (cambiadas.length > 0) alCambiar(cambiadas);
    if (fallidas.length > 0) {
      // Un servicio sin actualizar no conoce el paso de enderezar y contesta 400.
      const noEndereza =
        copiada?.pasos.some((p) => p.tipo === 'enderezar') &&
        errores.some((e) => e instanceof ErrorDeFotos && e.status === 400);
      toast.notify({
        tone: 'danger',
        title: t('gallery.batchFailed', { count: fallidas.length }),
        description: t(noEndereza ? 'editor.straightenUnsupported' : 'gallery.batchRetry'),
      });
    }
    return { cambiadas, fallidas };
  };

  /** El «Deshacer» de lo que cambió esta tanda: la receta que tenía cada una. */
  const conDeshacer = (cambiadas: readonly RecetaCambiada[]): Partial<ToastInput> => ({
    duration: DURACION_DESHACER,
    action: {
      label: t('gallery.undo'),
      onClick: () =>
        void recetas.deshacer(cambiadas).then((r) => {
          alCambiar(r.devueltas);
          if (r.fallidas > 0)
            toast.notify({
              tone: 'danger',
              title: t('gallery.batchFailed', { count: r.fallidas }),
            });
        }),
    },
  });

  return {
    ocupado,
    hayAjustes: copiada !== null,
    /** Al salir de la selección: lo que se pida después es un cambio nuevo. */
    olvidar: () => recetas.olvidar(),
    girar: async (ids: readonly string[]): Promise<string[]> => {
      const { cambiadas, fallidas } = await aplicar('girar', ids, girada);
      if (cambiadas.length > 0)
        toast.notify({
          tone: 'success',
          title: t('gallery.rotatedCount', { count: cambiadas.length }),
          ...conDeshacer(cambiadas),
        });
      return fallidas;
    },
    copiar: async (id: string): Promise<void> => {
      try {
        const { recipe } = await obtenerReceta(id);
        if (recipe.pasos.length === 0) {
          toast.notify({ tone: 'info', title: t('gallery.settingsNone') });
          return;
        }
        copiarAjustes(recipe);
        setCopiada(recipe);
        toast.notify({ tone: 'success', title: t('gallery.settingsCopied') });
      } catch (e) {
        avisarFallo(e);
      }
    },
    pegar: async (ids: readonly string[], todo: boolean): Promise<string[]> => {
      if (!copiada) return [...ids];
      const { cambiadas, fallidas } = await aplicar(`pegar${todo ? '-todo' : ''}`, ids, (r) =>
        pegarAjustes(r, copiada, todo),
      );
      const hechas = ids.length - fallidas.length;
      if (hechas > 0)
        toast.notify({
          tone: 'success',
          title: t('gallery.settingsPasted', { count: hechas }),
          // Las que ya tenían esos ajustes no han cambiado: no hay qué deshacer en ellas.
          ...(cambiadas.length > 0 ? conDeshacer(cambiadas) : {}),
        });
      return fallidas;
    },
  };
}
export type AjustesEnLote = ReturnType<typeof useAjustesEnLote>;

/** Girar y copiar y pegar ajustes, en «Más acciones». */
export function MenuDeAjustes({
  t,
  ajustes,
  marcadas,
  cerrar,
  alAcabar,
}: {
  t: T;
  ajustes: AjustesEnLote;
  /** Las del servidor que hay marcadas; las cifradas no guardan receta. */
  marcadas: readonly Foto[];
  cerrar: () => void;
  /** Con las que no se pudieron, para dejarlas marcadas. */
  alAcabar: (fallidas: readonly string[]) => void;
}): JSX.Element {
  const ids = marcadas.map((f) => f.id);
  const nada = ids.length === 0 || ajustes.ocupado;
  const [sola] = marcadas;
  return (
    <>
      <MenuItem
        icon={<Icon name="rotate" size={16} />}
        disabled={nada}
        onClick={() => {
          cerrar();
          void ajustes.girar(ids).then(alAcabar);
        }}
      >
        {t('viewer.rotate')}
      </MenuItem>
      <MenuItem
        icon={<Icon name="copies" size={16} />}
        disabled={ids.length !== 1 || ajustes.ocupado}
        onClick={() => {
          cerrar();
          if (sola) void ajustes.copiar(sola.id);
        }}
      >
        {t('gallery.copySettings')}
      </MenuItem>
      {ajustes.hayAjustes ? (
        <>
          <MenuItem
            icon={<Icon name="clip" size={16} />}
            disabled={nada}
            onClick={() => {
              cerrar();
              void ajustes.pegar(ids, false).then(alAcabar);
            }}
          >
            {t('gallery.pasteSettings')}
          </MenuItem>
          <MenuItem
            icon={<Icon name="recorte" size={16} />}
            disabled={nada}
            onClick={() => {
              cerrar();
              void ajustes.pegar(ids, true).then(alAcabar);
            }}
          >
            {t('gallery.pasteSettingsAll')}
          </MenuItem>
        </>
      ) : null}
    </>
  );
}
