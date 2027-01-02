/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La galería cifrada en la web (ADR 0086): las fotos que viven cifradas en «Fotos»
 * del Drive de la bóveda, con su índice cifrado (`client/galeriaCifrada.ts`).
 *
 * - `useDriveCifrado` abre el Drive de la bóveda en cuanto sabe que el Drive está en
 *   ella, sin que la persona pulse nada, y `useGaleriaCifrada` lee su índice,
 *   reconstruye las entradas que falten y descifra las miniaturas en memoria.
 * - Las fotos cifradas entran en la línea de tiempo por fecha (`MiniaturaCifrada`),
 *   en favoritas, en la búsqueda (en el navegador) y en sus álbumes cifrados; se
 *   abren descifradas en memoria (`VisorCifrado.tsx`) y se editan guardando una versión
 *   nueva cifrada. Solas o varias a la vez, todo se escribe SOLO en la bóveda
 *   (`useAccionesCifradas`).
 * - Lo que necesita al servidor (Sytue AI, parecidas, cerca, recuerdos) no las
 *   incluye, y se dice (`gallery.encrypted.note`), no se calla.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useMemo, useState } from 'preact/hooks';
import {
  Button,
  DURACION_DESHACER,
  EmptyState,
  Icon,
  Spinner,
  cx,
  enTandas,
  useConfirm,
  useLongPress,
  usePrompt,
  useToast,
} from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import {
  abrirDriveCifrado,
  driveEnBoveda,
  entrarSolo,
  urlDeDesbloqueo,
} from '@sytue/shell/drive-boveda';
import { FranjaDelDiarioDeDrive, avisoDeFallo, textosDelDiario } from '@sytue/shell/vault';
import {
  AperturaDriveCifrado,
  MAXIMO_A_LA_VISTA,
  MiniaturasCifradas,
  destinoCifrado,
  motivoDriveCifrado,
  type DriveCifrado,
  type EstadoDriveCifrado,
  type MotivoDriveCifrado,
} from '../client/driveCifrado.js';
import {
  GaleriaCifrada,
  juntar,
  type AlbumCifrado,
  type EntradaFoto,
  type FotoDeGaleria,
  type IndiceCifrado,
} from '../client/galeriaCifrada.js';
import { TOPE_DESCARGA } from '../lib/descargaEnLote.js';
import { descargarBlob } from '../lib/descargar.js';
import { estiloDeTesela } from '../lib/filas.js';
import { useT } from '../i18n/index.js';
import { apuntado, apuntar } from '../lib/personal.js';
import { MarcaDeSeleccion } from './MarcaDeSeleccion.js';

const DEPS_DRIVE_CIFRADO = {
  enBoveda: (actor: string, tenant: string | undefined, signal: AbortSignal) =>
    driveEnBoveda(actor, tenant, undefined, signal),
  abrir: (actor: string, tenant: string | undefined) => abrirDriveCifrado({ actor, tenant }),
  entrarSolo: () => entrarSolo(),
};

/** Cuántas entradas que faltan se reconstruyen por apertura (cada una descifra el original). */
const RECONSTRUIR_POR_VEZ = 30;

/**
 * El Drive de la bóveda de la persona para la galería: si está en la bóveda (sin
 * claves) y, si lo está, abierto. Una sola apertura a la vez (`AperturaDriveCifrado`),
 * que se cierra al desmontar o al cambiar de cuenta.
 *
 * Se abre SOLO, en cuanto el estado de la fuente dice que el Drive está en la bóveda:
 * la bóveda abre con la clave de Sytue ID (el puente), sin preguntar nada. Antes
 * esperaba a que la persona pulsara «Mostrar» en «En tu Drive cifrado», y hasta
 * entonces sus fotos cifradas no salían en la galería. Si no puede abrir (hay que
 * volver a entrar, Drive aún no terminó de pasar a la bóveda), la tarjeta lo dice y
 * ofrece reintentar.
 */
export function useDriveCifrado(
  actor: string,
  tenant: string | undefined,
  /** Sustituibles en pruebas: el estado de la fuente y la apertura de verdad. */
  deps: {
    enBoveda: (actor: string, tenant: string | undefined, signal: AbortSignal) => Promise<boolean>;
    abrir: (actor: string, tenant: string | undefined) => Promise<DriveCifrado>;
    /** Va a por la clave que falta (una vez) y dice si se ha ido. */
    entrarSolo?: () => boolean;
  } = DEPS_DRIVE_CIFRADO,
) {
  const [enBoveda, setEnBoveda] = useState(false);
  const [estado, setEstado] = useState<EstadoDriveCifrado>({ fase: 'cerrado' });
  const [version, setVersion] = useState(0);
  const apertura = useMemo(
    () => new AperturaDriveCifrado(() => deps.abrir(actor, tenant), setEstado),
    [actor, tenant, deps],
  );

  useEffect(() => {
    const vida = new AbortController();
    setEstado({ fase: 'cerrado' });
    void deps.enBoveda(actor, tenant, vida.signal).then((si) => {
      if (vida.signal.aborted) return;
      setEnBoveda(si);
      // Lo que cuenta un fallo es el estado (`fase: 'fallo'`), no esta promesa. Si lo que
      // falta es la clave, se va a por ella sin pedir nada, como Drive y Mail (ADR 0105).
      if (si)
        void apertura.abrir().catch((error: unknown) => {
          if (!vida.signal.aborted && motivoDriveCifrado(error) === 'entrar') deps.entrarSolo?.();
        });
    });
    return () => {
      vida.abort();
      void apertura.cerrar().catch(() => {});
    };
  }, [actor, tenant, apertura, deps]);

  return {
    // Si se abrió es que está: también tras un 409 que llegó antes que el estado.
    enBoveda: enBoveda || estado.fase === 'abierto',
    estado,
    abrir: useCallback(() => apertura.abrir(), [apertura]),
    /** Vuelve a leer el índice (tras subir). */
    version,
    tocar: useCallback(() => setVersion((v) => v + 1), []),
  };
}

export type DriveCifradoVivo = ReturnType<typeof useDriveCifrado>;

/** Una foto con la entrada nueva que acaba de escribirse. */
function conEntrada(foto: FotoDeGaleria, entrada: EntradaFoto): FotoDeGaleria {
  return {
    ...foto,
    entrada,
    conEntrada: true,
    pendiente: !entrada.miniatura || (foto.suma !== '' && entrada.suma !== foto.suma),
  };
}

const claveDeMiniatura = (f: FotoDeGaleria): string => `${f.id}:${f.entrada.miniatura}`;

/**
 * Las miniaturas que se piden, descifradas de una en una y sin repetir. Vive fuera
 * de los hooks para no mutar refs; una por galería abierta.
 */
class ColaMiniaturas {
  private readonly pedidas = new Set<string>();
  private readonly cola: FotoDeGaleria[] = [];
  private activos = 0;
  private static readonly carriles = 4;
  constructor(
    private readonly galeria: GaleriaCifrada,
    private readonly miniaturas: MiniaturasCifradas,
    private readonly alCambiar: (urls: Record<string, string>) => void,
  ) {}

  /** Olvida las de fotos que ya no están en el índice; si alguna vuelve, se pide otra vez. */
  conservar(fotos: readonly FotoDeGaleria[]): void {
    const vivas = new Set(fotos.map(claveDeMiniatura));
    for (const clave of this.pedidas) if (!vivas.has(clave)) this.pedidas.delete(clave);
    this.miniaturas.conservar(vivas);
    this.alCambiar(this.miniaturas.todas());
  }

  pedir(fotos: readonly FotoDeGaleria[]): void {
    for (const f of fotos) {
      const clave = claveDeMiniatura(f);
      if (this.pedidas.has(clave)) continue;
      this.pedidas.add(clave);
      this.cola.push(f);
    }
    while (this.activos < ColaMiniaturas.carriles && this.cola.length > 0) {
      this.activos++;
      void this.correr().finally(() => {
        this.activos--;
      });
    }
  }

  private async correr(): Promise<void> {
    for (let f = this.cola.shift(); f; f = this.cola.shift()) {
      try {
        const blob = f.entrada.miniatura
          ? await this.galeria.miniatura(f)
          : f.bytes <= MAXIMO_A_LA_VISTA
            ? await this.galeria.original(f)
            : null;
        if (blob) {
          this.miniaturas.poner(claveDeMiniatura(f), blob);
          this.alCambiar(this.miniaturas.todas());
        }
      } catch {
        // Se queda el candado.
      }
    }
  }
}

/**
 * El índice de la galería cifrada del Drive abierto: lo lee, reconstruye en segundo
 * plano las entradas que faltan (unas pocas por apertura) y descifra en memoria las
 * miniaturas que se piden. Las URL se sueltan al cerrar el Drive o desmontar.
 */
export function useGaleriaCifrada(cifrado: DriveCifradoVivo) {
  const drive = cifrado.estado.fase === 'abierto' ? cifrado.estado.drive : null;
  const galeria = useMemo(
    () => (drive ? new GaleriaCifrada(drive.repositorio, { signal: drive.signal }) : null),
    [drive],
  );
  const [indice, setIndice] = useState<IndiceCifrado | null>(null);
  const [fallo, setFallo] = useState(false);
  const [urls, setUrls] = useState<Record<string, string>>({});
  const miniaturas = useMemo(() => new MiniaturasCifradas(drive?.signal), [drive]);
  useEffect(() => () => miniaturas.soltar(), [miniaturas]);
  const cola = useMemo(
    () => (galeria ? new ColaMiniaturas(galeria, miniaturas, setUrls) : null),
    [galeria, miniaturas],
  );

  useEffect(() => {
    if (!galeria) {
      setIndice(null);
      return;
    }
    let vivo = true;
    setFallo(false);
    void (async () => {
      let leido: IndiceCifrado;
      try {
        leido = await galeria.leer();
      } catch {
        if (vivo) setFallo(true);
        return;
      }
      if (!vivo) return;
      setIndice(leido);
      cola?.conservar(leido.fotos);
      // Lo que falta o es de otro contenido se rehace desde el original: nunca se
      // pierde nada, solo se completa el índice.
      const pendientes = leido.fotos
        .filter((f) => f.pendiente && f.bytes <= MAXIMO_A_LA_VISTA)
        .slice(0, RECONSTRUIR_POR_VEZ);
      for (const foto of pendientes) {
        if (!vivo) return;
        try {
          const entrada = await galeria.reconstruir(foto);
          if (!vivo) return;
          setIndice((i) =>
            i
              ? { ...i, fotos: i.fotos.map((f) => (f.id === foto.id ? conEntrada(f, entrada) : f)) }
              : i,
          );
        } catch {
          // Esa foto sigue saliendo con lo que dice Drive.
        }
      }
    })();
    return () => {
      vivo = false;
    };
  }, [galeria, cola, cifrado.version]);

  const pedir = useCallback((fotos: readonly FotoDeGaleria[]) => cola?.pedir(fotos), [cola]);
  const reponer = useCallback((fotos: readonly FotoDeGaleria[]) => {
    setIndice((i) => {
      if (!i) return i;
      const estan = new Set(i.fotos.map((f) => f.id));
      const todas = [...i.fotos, ...fotos.filter((f) => !estan.has(f.id))];
      todas.sort((a, b) => Date.parse(b.entrada.tomada) - Date.parse(a.entrada.tomada));
      return { ...i, fotos: todas };
    });
  }, []);

  return {
    abierta: drive !== null,
    galeria,
    indice,
    fallo,
    /** La URL en memoria de la miniatura de una foto, si ya se descifró. */
    url: (f: FotoDeGaleria) => urls[claveDeMiniatura(f)],
    pedir,
    cambiar: useCallback((foto: FotoDeGaleria, entrada: EntradaFoto) => {
      setIndice((i) =>
        i
          ? { ...i, fotos: i.fotos.map((f) => (f.id === foto.id ? conEntrada(f, entrada) : f)) }
          : i,
      );
    }, []),
    /** Pone un álbum en la lista, o lo cambia si ya estaba. */
    ponerAlbum: useCallback((album: AlbumCifrado) => {
      setIndice((i) =>
        i ? { ...i, albumes: [...i.albumes.filter((a) => a.id !== album.id), album] } : i,
      );
    }, []),
    quitarAlbum: useCallback((id: string) => {
      setIndice((i) => (i ? { ...i, albumes: i.albumes.filter((a) => a.id !== id) } : i));
    }, []),
    /** Las que han ido a la papelera dejan de verse ya, sin releer el índice. */
    quitar: useCallback((ids: ReadonlySet<string>) => {
      setIndice((i) => (i ? { ...i, fotos: i.fotos.filter((f) => !ids.has(f.id)) } : i));
    }, []),
    /** Las que han vuelto de la papelera, a su sitio por fecha. */
    reponer,
    /** Sube una más, y la pone en la lista. */
    subir: useCallback(
      async (fichero: File, tomada?: string): Promise<FotoDeGaleria> => {
        if (!drive || !galeria) throw new Error('galeria_cerrada');
        let fila: Record<string, unknown> = {};
        let entrada: EntradaFoto | null = null;
        await destinoCifrado(drive, async (suya, contenido) => {
          fila = tomada ? { ...suya, created_at: tomada } : suya;
          // Sin ella la foto está subida igual: se rehace al volver a leer la galería.
          entrada = await galeria.indexar(fila, contenido);
        }).subir(fichero);
        const foto = juntar(fila, entrada);
        reponer([foto]);
        return foto;
      },
      [drive, galeria, reponer],
    ),
  };
}

export type GaleriaCifradaViva = ReturnType<typeof useGaleriaCifrada>;

export function MotivoDeDriveCifrado({
  locale,
  motivo,
  alReintentar,
}: {
  locale: Locale;
  motivo: MotivoDriveCifrado;
  alReintentar: () => void;
}): JSX.Element {
  const t = useT(locale);
  // Una fusión de la organización no es un fallo: se dice como la puerta, sin alerta,
  // y «Reintentar» sirve cuando acabe.
  return (
    <div
      class="flex flex-wrap items-center gap-2 text-sm"
      role={motivo === 'fusion' ? 'status' : 'alert'}
    >
      <span class="text-text-muted">
        {motivo === 'entrar'
          ? t('gallery.uploadVaultSignIn')
          : motivo === 'pendiente'
            ? t('gallery.uploadVaultNotReady')
            : motivo === 'fusion'
              ? translate(locale, 'vault.releaseMerging')
              : t('gallery.encrypted.failed')}
      </span>
      {motivo === 'entrar' ? (
        <Button size="sm" onClick={() => window.location.assign(urlDeDesbloqueo())}>
          {t('gallery.encrypted.signIn')}
        </Button>
      ) : (
        <Button size="sm" variant="secondary" onClick={alReintentar}>
          {translate(locale, 'action.retry')}
        </Button>
      )}
    </div>
  );
}

/**
 * La franja de la galería cifrada: dice que existe y que se está abriendo, cuenta
 * por qué no abre y avisa de lo que no la incluye. Las fotos van en la línea de
 * tiempo, no aquí.
 */
export function FotosCifradas({
  locale,
  persona,
  cifrado,
  viva,
}: {
  locale: Locale;
  /** De quién es el «Entendido» de la nota. */
  persona: string;
  cifrado: DriveCifradoVivo;
  viva: GaleriaCifradaViva;
}): JSX.Element | null {
  const t = useT(locale);
  // Leída una vez, «Entendido» la quita de aquí para siempre en este dispositivo: sigue en
  // la ficha de cada foto cifrada.
  const [conNota, setConNota] = useState(() => apuntado('nota-cifradas', persona) !== '1');
  const { enBoveda, estado, abrir } = cifrado;
  if (!enBoveda && estado.fase === 'cerrado') return null;
  return (
    <section
      class="border-border mb-6 rounded-md border px-4 py-3"
      aria-label={t('gallery.encrypted.title')}
    >
      <header class="flex flex-wrap items-center gap-2">
        <Icon name="lock" size={16} />
        <h2 class="text-sm font-semibold">{t('gallery.encrypted.title')}</h2>
      </header>
      {conNota ? (
        <div class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1">
          <p class="text-text-muted min-w-0 flex-1 basis-64 text-xs">
            {t('gallery.encrypted.note')}
          </p>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              apuntar('nota-cifradas', persona, '1');
              setConNota(false);
            }}
          >
            {t('gallery.encrypted.hideNote')}
          </Button>
        </div>
      ) : null}
      {/* `cerrado` con el Drive en la bóveda es el instante antes de que se abra solo
          (`useDriveCifrado`): ya se está abriendo, no hay nada que pulsar. */}
      {estado.fase === 'abriendo' ||
      estado.fase === 'cerrado' ||
      (viva.abierta && viva.indice === null && !viva.fallo) ? (
        <p class="mt-2 flex items-center gap-2 text-sm" role="status">
          <Spinner size={16} />
          {t('gallery.encrypted.opening')}
        </p>
      ) : null}
      {estado.fase === 'fallo' ? (
        <MotivoDeDriveCifrado
          locale={locale}
          motivo={estado.motivo}
          alReintentar={() => void abrir().catch(() => {})}
        />
      ) : null}
      {viva.abierta && viva.fallo ? (
        <MotivoDeDriveCifrado locale={locale} motivo="fallo" alReintentar={() => cifrado.tocar()} />
      ) : null}
      {viva.indice && viva.indice.fotos.length === 0 ? (
        <EmptyState compact class="mt-2" title={t('gallery.encrypted.empty')} />
      ) : null}
      {/* Abrir el Drive de la bóveda reanuda su diario en este dispositivo: lo que dejó
          sin subir (de aquí, de Drive o de la ofimática) se dice como en Drive, con
          «Reintentar» y «Ocultar». Antes se reanudaba en silencio. */}
      <FranjaDelDiarioDeDrive
        diario={estado.fase === 'abierto' ? estado.drive.diario : null}
        textos={textosDelDiario(locale)}
        alReanudar={cifrado.tocar}
        class="mt-2"
      />
    </section>
  );
}

/** Una foto cifrada en las filas de la galería: su miniatura descifrada y un candado. */
export function MiniaturaCifrada({
  foto,
  url,
  locale,
  seleccionada,
  onToggle,
  onMantener,
  onOpen,
  onFavorite,
}: {
  foto: FotoDeGaleria;
  url: string | undefined;
  locale: Locale;
  /** En modo selección, marca y desmarca en vez de abrir (ver `Miniatura`). */
  seleccionada?: boolean;
  onToggle?: (mayus: boolean) => void;
  onMantener?: (() => void) | undefined;
  onOpen: () => void;
  onFavorite?: (() => void) | undefined;
}): JSX.Element {
  const t = useT(locale);
  const nombre = foto.entrada.nombre || foto.nombre;
  const favorita = foto.entrada.favorita;
  const seleccionando = onToggle !== undefined;
  const mantener = useLongPress<undefined>(seleccionando ? undefined : onMantener);
  return (
    <li
      style={estiloDeTesela({ width: foto.entrada.ancho, height: foto.entrada.alto })}
      class={cx('group bg-bg-subtle relative rounded-sm', seleccionada && 'ring-primary ring-2')}
      data-cifrada=""
    >
      <button
        type="button"
        data-foto-tesela={foto.id}
        class="sytue-focus-ring-inset block h-full w-full scroll-mt-24 overflow-hidden rounded-sm"
        title={nombre}
        aria-label={
          seleccionando
            ? t('gallery.selectTile', { name: nombre })
            : t('gallery.encrypted.open', { name: nombre })
        }
        {...(seleccionando
          ? { 'aria-pressed': seleccionada === true }
          : { 'aria-haspopup': 'dialog' as const })}
        onClick={(e) => (onToggle ? onToggle(e.shiftKey) : onOpen())}
        onMouseDown={(e) => {
          if (seleccionando && e.shiftKey) e.preventDefault();
        }}
        onPointerDown={(e) => mantener.iniciar(e, undefined)}
        onClickCapture={mantener.onClickCapture}
        onContextMenuCapture={mantener.onContextMenuCapture}
      >
        {url ? (
          <img
            src={url}
            alt={nombre}
            loading="lazy"
            decoding="async"
            class={cx('h-full w-full object-cover', seleccionada && 'opacity-70')}
          />
        ) : (
          <span class="text-text-muted absolute inset-0 flex items-center justify-center">
            <Icon name="lock" size={18} />
          </span>
        )}
      </button>
      {seleccionando ? <MarcaDeSeleccion puesta={seleccionada === true} /> : null}
      <span
        class="pointer-events-none absolute top-1 right-1 rounded-full bg-black/60 p-1 text-white"
        title={t('gallery.encrypted.badge')}
      >
        <Icon name="lock" size={12} label={t('gallery.encrypted.badge')} />
      </span>
      {onFavorite && !seleccionando ? (
        <button
          type="button"
          onClick={onFavorite}
          aria-label={t(favorita ? 'gallery.unfavorite' : 'gallery.favorite')}
          aria-pressed={favorita}
          class={cx(
            'sytue-focus-ring rounded-control absolute bottom-0 left-0 p-1',
            // Con el dedo, solo el de las favoritas: como en la galería del servidor
            // (PhotosApp) y en las apps nativas; se marca desde el visor o la selección.
            !favorita &&
              'opacity-0 group-hover:opacity-100 focus-visible:opacity-100 pointer-coarse:hidden',
          )}
        >
          <span class="rounded-control block bg-black/60 p-1 text-white">
            <Icon name="corazon" size={16} {...(favorita ? { fill: 'currentColor' } : {})} />
          </span>
        </button>
      ) : null}
    </li>
  );
}

/**
 * Lo que se hace con las fotos cifradas, una o varias, solo en la bóveda. Lo comparten la
 * línea de tiempo, el visor y los álbumes cifrados. Lo que cambia varias dice cuáles no
 * salieron, para dejarlas marcadas: cada cambio relee la entrada y pone un valor, así que
 * repetirlo no hace nada dos veces. Quien lo usa pinta `dialogo`.
 */
export function useAccionesCifradas(viva: GaleriaCifradaViva, locale: Locale) {
  const t = useT(locale);
  const toast = useToast();
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const { preguntar, dialogo: dialogoPreguntar } = usePrompt();
  // Favorita y álbumes escriben en la bóveda, y una fusión de la organización no lo
  // deja hasta que acabe: eso se dice como la puerta, sin rojo (`avisoDeFallo`).
  const fallo = (error: unknown) =>
    toast.notify(
      avisoDeFallo(error, locale, {
        tone: 'danger',
        title: t('gallery.encrypted.actionFailed'),
      }),
    );
  /** Cambia la entrada de cada foto, unas pocas a la vez, y devuelve las que no salieron. */
  const enLote = async (
    fotos: readonly FotoDeGaleria[],
    hacer: (g: GaleriaCifrada, f: FotoDeGaleria) => Promise<EntradaFoto>,
  ): Promise<string[]> => {
    const g = viva.galeria;
    if (!g) return fotos.map((f) => f.id);
    const { fallidos, errores } = await enTandas(fotos, async (f) =>
      viva.cambiar(f, await hacer(g, f)),
    );
    if (errores.length > 0) fallo(errores[0]);
    return fallidos.map((f) => f.id);
  };
  /** Hace una cosa con el álbum y dice si salió. */
  const conAlbum = async <R,>(hacer: (g: GaleriaCifrada) => Promise<R>): Promise<R | null> => {
    if (!viva.galeria) return null;
    try {
      return await hacer(viva.galeria);
    } catch (error) {
      fallo(error);
      return null;
    }
  };
  const devolver = async (fotos: readonly FotoDeGaleria[]) => {
    const g = viva.galeria;
    if (!g) return;
    const { hechos, fallidos } = await enTandas(fotos, (f) => g.devolver(f));
    viva.reponer(hechos);
    if (fallidos.length > 0)
      toast.notify({
        tone: 'danger',
        title: t('gallery.restoreFailed', { count: fallidos.length }),
      });
    else toast.notify({ tone: 'success', title: t('gallery.restored', { count: hechos.length }) });
  };
  return {
    favorita: (fotos: readonly FotoDeGaleria[], valor: boolean) =>
      enLote(fotos, (g, f) => g.marcarFavorita(f, valor)),
    album: (fotos: readonly FotoDeGaleria[], album: string, dentro: boolean) =>
      enLote(fotos, (g, f) => g.ponerEnAlbum(f, album, dentro)),
    /** Pregunta el nombre y crea el álbum. `container`: ver `Modal`. */
    crearAlbum: async (container?: Element | null): Promise<AlbumCifrado | null> => {
      const titulo = await preguntar({
        titulo: t('gallery.encrypted.newAlbum'),
        mensaje: t('albums.title'),
        confirmLabel: t('gallery.newAlbumCreate'),
        container,
      });
      if (!titulo?.trim()) return null;
      const album = await conAlbum((g) => g.crearAlbum(titulo));
      if (album) viva.ponerAlbum(album);
      return album;
    },
    renombrarAlbum: async (album: AlbumCifrado): Promise<void> => {
      const titulo = await preguntar({
        titulo: t('album.rename'),
        mensaje: t('album.renamePrompt'),
        valor: album.titulo,
      });
      if (!titulo?.trim() || titulo.trim() === album.titulo) return;
      const nuevo = await conAlbum((g) => g.renombrarAlbum(album.id, titulo));
      if (!nuevo) return;
      viva.ponerAlbum(nuevo);
      toast.notify({ tone: 'success', title: t('album.renamed') });
    },
    /** Borra el álbum, nunca sus fotos: se dice al preguntar, y se puede deshacer. */
    borrarAlbum: async (album: AlbumCifrado): Promise<boolean> => {
      const si = await confirmar({
        mensaje: t('albums.deleteConfirm'),
        confirmLabel: t('albums.delete'),
        tone: 'danger',
      });
      if (!si) return false;
      const hecho = await conAlbum((g) => g.borrarAlbum(album.id).then(() => true));
      if (!hecho) return false;
      viva.quitarAlbum(album.id);
      toast.notify({
        tone: 'success',
        title: t('gallery.encrypted.albumDeleted', { title: album.titulo }),
        duration: DURACION_DESHACER,
        action: {
          label: t('gallery.undo'),
          onClick: () =>
            void conAlbum((g) => g.escribirAlbum(album)).then((a) => {
              if (a) viva.ponerAlbum(a);
            }),
        },
      });
      return true;
    },
    /**
     * A la papelera de DRIVE, de donde se recuperan. Pregunta siempre, y además se deshace:
     * una foto cifrada solo se puede volver a ver desde un dispositivo con la bóveda
     * abierta. Devuelve las que no se pudieron, o `null` si se dijo que no.
     */
    tirar: async (
      fotos: readonly FotoDeGaleria[],
      container?: Element | null,
    ): Promise<string[] | null> => {
      const g = viva.galeria;
      if (!g || fotos.length === 0) return null;
      const si = await confirmar({
        mensaje: t('gallery.encrypted.trashConfirm', { count: fotos.length }),
        confirmLabel: t('viewer.delete'),
        tone: 'danger',
        container,
      });
      if (!si) return null;
      const { hechos, fallidos, errores } = await enTandas(fotos, (f) => g.tirar(f));
      if (hechos.length > 0) {
        viva.quitar(new Set(hechos.map((f) => f.id)));
        toast.notify({
          tone: 'success',
          title: t('gallery.encrypted.trashed', { count: hechos.length }),
          duration: DURACION_DESHACER,
          action: { label: t('gallery.undo'), onClick: () => void devolver(hechos) },
        });
      }
      if (fallidos.length > 0)
        toast.notify(
          avisoDeFallo(errores[0], locale, {
            tone: 'danger',
            title: t('gallery.trashFailed', { count: fallidos.length }),
          }),
        );
      return fallidos.map((f) => f.id);
    },
    /**
     * Descifra y descarga cada una. De una en una: cada original entra entero en memoria.
     * Devuelve las que no salieron y las que quedan fuera del tope de una vez.
     */
    descargar: async (fotos: readonly FotoDeGaleria[]): Promise<string[]> => {
      const g = viva.galeria;
      if (!g) return fotos.map((f) => f.id);
      const { fallidos, errores } = await enTandas(
        fotos.slice(0, TOPE_DESCARGA),
        async (f) => descargarBlob(await g.original(f), f.nombre),
        1,
      );
      if (errores.length > 0)
        toast.notify({
          tone: 'danger',
          title: t('gallery.encrypted.downloadFailed', { count: fallidos.length }),
        });
      return [...fallidos, ...fotos.slice(TOPE_DESCARGA)].map((f) => f.id);
    },
    dialogo: (
      <>
        {dialogoConfirmar}
        {dialogoPreguntar}
      </>
    ),
  };
}
export type AccionesCifradas = ReturnType<typeof useAccionesCifradas>;
