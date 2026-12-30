/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Subir fotos desde una pantalla: el selector de ficheros, soltarlos encima, pegar una
 * imagen, el progreso con su «Parar» y cómo acabó. Lo comparten la galería y el álbum
 * abierto; cambia lo que hace cada una con las que han subido (`alSubir`).
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  cx,
  enCampoDeTexto,
  haySuperposicionAbierta,
  Icon,
  Spinner,
  useAvisoAlSalir,
  useToast,
  useUltimo,
} from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import type { Foto } from '../client/photosApi.js';
import { destinoCifrado, type DriveCifrado } from '../client/driveCifrado.js';
import { GaleriaCifrada } from '../client/galeriaCifrada.js';
import { DriveEnBoveda, esImagen, subirFotos } from '../client/subida.js';
import { avisoDeEspera } from '../lib/aviso-de-espera.js';
import { nombreDePegada } from '../lib/pegada.js';
import type { T } from '../i18n/index.js';
import type { useDriveCifrado } from './FotosCifradas.js';
import { useAvisoDeFallo } from './Fallo.js';

/** Cuántos nombres de los que fallaron se escriben; los demás, «…». */
const NOMBRES_A_LA_VISTA = 3;

interface Progreso {
  hechas: number;
  total: number;
  /** Se ha pulsado «Parar» y se espera a que acabe la que va. */
  parando?: boolean;
}

/** Las imágenes que se pegan en la página, ya con nombre; con `quieta`, no son para ella. */
export function useImagenesPegadas(
  t: T,
  quieta: () => boolean,
  alPegarlas: (imagenes: File[]) => void,
): void {
  const alPegar = useUltimo((e: ClipboardEvent) => {
    if (enCampoDeTexto(e.target) || quieta()) return;
    // Sin imagen en el portapapeles no se dice nada: Ctrl+V no era para esto.
    const imagenes = Array.from(e.clipboardData?.files ?? []).filter(esImagen);
    if (imagenes.length === 0) return;
    e.preventDefault();
    const ahora = new Date();
    alPegarlas(
      imagenes.map((f) => {
        const nombre = nombreDePegada(f, ahora, (date) => t('gallery.pastedName', { date }));
        return nombre === f.name ? f : new File([f], nombre, { type: f.type });
      }),
    );
  });
  useEffect(() => {
    const oir = (e: ClipboardEvent) => alPegar.current(e);
    window.addEventListener('paste', oir);
    return () => window.removeEventListener('paste', oir);
  }, [alPegar]);
}

export function useSubida({
  t,
  locale,
  boveda,
  quieta,
  avisar,
  alSubir,
}: {
  t: T;
  locale: Locale;
  /**
   * El Drive de la bóveda, adonde van si el del servidor ya no admite escrituras. Sin él
   * (un álbum del servidor, que no admite fotos cifradas) no se sube nada y se dice.
   */
  boveda?: ReturnType<typeof useDriveCifrado>;
  /** Con el visor abierto, lo pegado no es para la pantalla de debajo. */
  quieta: boolean;
  /** La línea de estado de la pantalla; `null` la borra. */
  avisar: (texto: string | null) => void;
  /** Con las que han entrado. Devuelve `true` si ya ha dicho cómo acabó. */
  alSubir: (fotos: Foto[]) => Promise<boolean>;
}) {
  const toast = useToast();
  const avisarFallo = useAvisoDeFallo(locale);
  const [subida, setSubida] = useState<Progreso | null>(null);
  const [arrastrando, setArrastrando] = useState(false);
  const selector = useRef<HTMLInputElement>(null);
  // Cerrar la pestaña a mitad cortaba la subida sin decir nada.
  useAvisoAlSalir(subida !== null);
  /** Cuántas veces se ha parado: una tanda en cola antes de «Parar» tampoco empieza. */
  const paradas = useRef(0);
  const turno = useRef<Promise<void>>(Promise.resolve());

  const subirYa = async (ficheros: readonly File[], seguir: () => boolean): Promise<void> => {
    setSubida({ hechas: 0, total: ficheros.length });
    let abierto: DriveCifrado | undefined;
    let sinBoveda = false;
    const porRepetir: File[] = [];
    try {
      const r = await subirFotos(
        ficheros,
        (hechas, total) => setSubida((s) => ({ ...s, hechas, total })),
        {
          seguir,
          alFallar: (f) => porRepetir.push(f),
          cifrado: async () => {
            if (!boveda) {
              sinBoveda = true;
              throw new DriveEnBoveda();
            }
            const drive = await boveda.abrir();
            abierto = drive;
            // Cada foto se apunta en el índice cifrado al subirla (fecha EXIF, medidas,
            // miniatura cifrada); si falla, se reconstruye al leer la galería.
            const indice = new GaleriaCifrada(drive.repositorio, { signal: drive.signal });
            return destinoCifrado(drive, (fila, fichero) => indice.indexar(fila, fichero));
          },
        },
      );
      let dicho = false;
      if (r.fotos.length > 0) {
        try {
          dicho = await alSubir(r.fotos);
        } catch (e) {
          // Lo que falló es volver a pedir la lista: las fotos ya están arriba.
          avisarFallo(e);
        }
      }
      if (r.cifradas.length > 0) {
        boveda?.tocar();
        toast.notify({
          tone: 'success',
          title: t('gallery.uploadedEncrypted', { count: r.cifradas.length }),
        });
      }
      // Una fusión de la organización no deja escribir en la bóveda hasta que acabe: no
      // es un fallo de esas fotos, se dice como la puerta, con las que no se subieron
      // para volver a subir esas cuando acabe. Lo que falló antes de la fusión, si algo,
      // se dice abajo como siempre.
      if (r.motivoCifrado === 'fusion') toast.notify(avisoDeEspera(r.enEspera, locale, t));
      // La que chocó y quedó en el diario de Drive no espera en el aviso: la nombra la
      // franja del diario (`FotosCifradas`) en cuanto se reanude, que es ahora. Durante
      // la fusión queda en él; cuando acabe, su «Reintentar» la publica.
      if (r.enDiario !== undefined) void abierto?.diario.resume().catch(() => {});
      // Con la bóveda que no abre (o que aquí no vale), el motivo dice qué hacer; el fallo
      // genérico con «Reintentar» no llevaría a ningún sitio.
      if (sinBoveda) {
        toast.notify({ tone: 'warning', title: t('album.uploadEncrypted') });
        return;
      }
      if (r.motivoCifrado === 'entrar' || r.motivoCifrado === 'pendiente') {
        toast.notify({
          tone: 'danger',
          title: t(
            r.motivoCifrado === 'entrar'
              ? 'gallery.uploadVaultSignIn'
              : 'gallery.uploadVaultNotReady',
          ),
        });
        return;
      }
      if (porRepetir.length > 0) {
        const nombres = porRepetir.slice(0, NOMBRES_A_LA_VISTA).map((f) => f.name);
        toast.notify({
          tone: 'danger',
          title: t('gallery.uploadFailedCount', { count: porRepetir.length }),
          description: nombres.join(', ') + (porRepetir.length > NOMBRES_A_LA_VISTA ? '…' : ''),
          // Los `File` siguen en memoria mientras viva el aviso: se suben esos y no todos.
          action: { label: translate(locale, 'action.retry'), onClick: () => subir(porRepetir) },
        });
      }
      if (r.parada) {
        toast.notify({
          tone: 'info',
          title: t('gallery.uploadStopped', {
            done: r.fotos.length + r.cifradas.length,
            total: ficheros.length,
          }),
        });
      } else if (r.fotos.length > 0 && porRepetir.length === 0 && !dicho) {
        toast.notify({
          tone: 'success',
          title: t('gallery.uploaded', { count: r.fotos.length }),
        });
      }
    } finally {
      setSubida(null);
    }
  };

  /** Una tanda detrás de otra: soltar más con una en marcha no pisa su progreso. */
  const subir = (ficheros: readonly File[]): void => {
    const mia = paradas.current;
    turno.current = turno.current
      .then(() => subirYa(ficheros, () => paradas.current === mia))
      .catch(avisarFallo);
  };

  const anyadir = (lista: FileList | readonly File[]): void => {
    const todos = Array.from(lista);
    const imagenes = todos.filter(esImagen);
    if (imagenes.length === 0) {
      avisar(t('gallery.onlyImages'));
      return;
    }
    avisar(null);
    // Dos PDF entre diez fotos desaparecían sin decirlo.
    if (imagenes.length < todos.length)
      toast.notify({
        tone: 'info',
        title: t('gallery.skippedFiles', { count: todos.length - imagenes.length }),
      });
    subir(imagenes);
  };

  useImagenesPegadas(t, () => quieta || haySuperposicionAbierta(), anyadir);

  return {
    subida,
    arrastrando,
    anyadir,
    elegir: () => selector.current?.click(),
    parar: () => {
      paradas.current++;
      setSubida((s) => s && { ...s, parando: true });
    },
    /** La zona de soltar: se extiende sobre el contenedor de la página. */
    zona: {
      onDragOver: (e: DragEvent) => {
        e.preventDefault();
        setArrastrando(true);
      },
      onDragLeave: () => setArrastrando(false),
      onDrop: (e: DragEvent) => {
        e.preventDefault();
        setArrastrando(false);
        if (e.dataTransfer?.files.length) anyadir(e.dataTransfer.files);
      },
    },
    selector: (
      <input
        ref={selector}
        type="file"
        accept="image/*"
        multiple
        class="hidden"
        onChange={(e) => {
          const el = e.currentTarget;
          if (el.files?.length) anyadir(el.files);
          el.value = '';
        }}
      />
    ),
  };
}
export type Subida = ReturnType<typeof useSubida>;

/** El progreso con su «Parar», el hueco de soltar o la línea de estado de la pantalla. */
export function EstadoDeSubida({
  t,
  subida: { subida, arrastrando, parar },
  aviso = null,
}: {
  t: T;
  subida: Subida;
  aviso?: string | null;
}): JSX.Element | null {
  if (!subida && !aviso && !arrastrando) return null;
  return (
    <div
      class={cx(
        'mb-4 rounded-md px-3 py-2 text-sm',
        arrastrando
          ? 'sytue-photos-dropbar border-primary text-primary-text flex items-center justify-center gap-2 border border-dashed font-medium'
          : subida
            ? 'border-border bg-bg-subtle text-text border'
            : 'text-text-muted',
      )}
    >
      {/* El `status` no envuelve al botón: con cada foto se releería «Parar» también. */}
      <div role="status" class={cx(arrastrando && 'flex items-center gap-2')}>
        {arrastrando ? (
          <>
            <Icon name="upload" size={16} />
            <span>{t('gallery.dropHere')}</span>
          </>
        ) : subida ? (
          <span class="flex items-center gap-2">
            <Spinner size={14} />
            <span class="tabular-nums">
              {t('gallery.uploading', { done: subida.hechas, total: subida.total })}
            </span>
          </span>
        ) : (
          aviso
        )}
      </div>
      {subida && !arrastrando ? (
        <div class="mt-1.5 flex items-center gap-3">
          <div class="bg-border h-1 flex-1 overflow-hidden rounded-full" aria-hidden="true">
            <div
              class="bg-primary h-full transition-[width] duration-150"
              style={{
                width: `${Math.min(100, (subida.hechas / Math.max(subida.total, 1)) * 100)}%`,
              }}
            />
          </div>
          <Button variant="secondary" size="sm" disabled={subida.parando === true} onClick={parar}>
            {t('gallery.describeStop')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
