/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una foto cifrada (ADR 0086) en el visor de siempre y en su editor. Se descifra en
 * memoria, y su URL de objeto se revoca al pasar a otra y al cerrar. Editar guarda una
 * versión nueva cifrada: el original sigue en el historial de versiones de Drive.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Icon, Modal, Spinner, useToast } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { avisoDeFallo } from '@sytue/shell/vault';
import { MAXIMO_A_LA_VISTA } from '../client/driveCifrado.js';
import type { FotoDeGaleria } from '../client/galeriaCifrada.js';
import type { Foto } from '../client/photosApi.js';
import { aplicarColorCPU, aplicarGeometria } from '../editor/motor.js';
import type { Receta } from '../editor/receta.js';
import { posicionVisor } from '../lib/posicionVisor.js';
import { useT } from '../i18n/index.js';
import type { AccionesCifradas, GaleriaCifradaViva } from './FotosCifradas.js';
import {
  MandosDeHistorial,
  PanelDeAjustes,
  SobreElLienzo,
  useAtajosDeEdicion,
  useHistorial,
  useRecorte,
} from './PanelDeAjustes.js';
import { Visor } from './Visor.js';

/** Lado del lienzo de la vista previa del editor; guardar usa la foto entera. */
const LADO_PREVIA = 1600;

/** Lo que el visor enseña de una foto cifrada: lo que sabe su índice y nada más. */
export const comoFoto = (f: FotoDeGaleria): Foto => ({
  id: f.id,
  name: f.entrada.nombre || f.nombre,
  contentType: f.tipo,
  sizeBytes: f.bytes,
  width: f.entrada.ancho,
  height: f.entrada.alto,
  takenAt: f.entrada.tomada,
  takenAtFromExif: f.entrada.exif,
  favorite: f.entrada.favorita,
  driveFileId: '',
});

/** El visor de una foto cifrada, con favorita, álbumes, papelera y edición. */
export function VisorCifrado({
  locale,
  persona,
  viva,
  acciones,
  fotos,
  inicial,
  alCerrar,
}: {
  locale: Locale;
  persona: string;
  viva: GaleriaCifradaViva;
  acciones: AccionesCifradas;
  /** Las fotos por las que se pasa con anterior/siguiente. */
  fotos: readonly FotoDeGaleria[];
  inicial: string;
  alCerrar: () => void;
}): JSX.Element | null {
  const t = useT(locale);
  const toast = useToast();
  const [id, setId] = useState(inicial);
  const [original, setOriginal] = useState<{ id: string; blob: Blob; url: string } | null>(null);
  const [editando, setEditando] = useState(false);
  const posicion = fotos.findIndex((f) => f.id === id);
  // La foto viva del índice (favorita y álbumes al día), no la que se abrió.
  const foto = viva.indice?.fotos.find((f) => f.id === id) ?? fotos[posicion];

  useEffect(() => {
    if (!foto || !viva.galeria || foto.bytes > MAXIMO_A_LA_VISTA) return;
    let vivo = true;
    let url = '';
    viva.galeria.original(foto).then(
      (blob) => {
        if (!vivo) return;
        url = URL.createObjectURL(blob);
        setOriginal({ id: foto.id, blob, url });
      },
      () => {
        if (vivo) toast.notify({ tone: 'danger', title: t('gallery.encrypted.failed') });
      },
    );
    return () => {
      vivo = false;
      if (url) URL.revokeObjectURL(url);
    };
    // Por id y versión del contenido: favorita o álbumes no vuelven a descifrar.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [foto?.id, foto?.entrada.suma, viva.galeria]);

  if (!foto) return null;
  const suya = original?.id === foto.id ? original : null;

  if (editando && suya && viva.galeria) {
    const galeria = viva.galeria;
    return (
      <EditorCifrado
        locale={locale}
        nombre={foto.entrada.nombre || foto.nombre}
        original={suya.blob}
        alCancelar={() => setEditando(false)}
        alGuardar={async (editada) => {
          try {
            viva.cambiar(foto, await galeria.guardarEdicion(foto, editada));
            setOriginal(null);
            setEditando(false);
            toast.notify({ tone: 'success', title: t('gallery.encrypted.saved') });
          } catch (error) {
            // El editor sigue abierto con la edición: con una fusión en curso se
            // guarda cuando acabe, y se dice como la puerta.
            toast.notify(
              avisoDeFallo(error, locale, { tone: 'danger', title: t('editor.saveFailed') }),
            );
          }
        }}
      />
    );
  }

  const ir = (i: number) => {
    const otra = fotos[i];
    if (otra) setId(otra.id);
  };
  return (
    <>
      <Visor
        foto={comoFoto(foto)}
        persona={persona}
        privada={{
          // Mientras se descifra el original se ve su miniatura, si ya está.
          url: suya?.url ?? viva.url(foto),
          original: suya?.blob,
          onEditar: () => setEditando(true),
          albumes: (viva.indice?.albumes ?? []).map((a) => ({
            id: a.id,
            titulo: a.titulo,
            dentro: foto.entrada.albumes.includes(a.id),
          })),
          onAlbum: (album, dentro) => void acciones.album([foto], album, dentro),
          onNuevoAlbum: (visor) =>
            void acciones.crearAlbum(visor).then((a) => {
              if (a) void acciones.album([foto], a.id, true);
            }),
        }}
        t={t}
        locale={locale}
        onClose={alCerrar}
        posicion={posicionVisor(posicion, fotos.length)}
        onIr={ir}
        onPrev={posicion > 0 ? () => ir(posicion - 1) : undefined}
        onNext={posicion >= 0 && posicion < fotos.length - 1 ? () => ir(posicion + 1) : undefined}
        onFavorite={(_, valor) => void acciones.favorita([foto], valor)}
        onDelete={(_, visor) =>
          void acciones.tirar([foto], visor).then((fallidas) => {
            if (fallidas?.length === 0) alCerrar();
          })
        }
      />
    </>
  );
}

/** Pinta la receta sobre una imagen: geometría y luego color, con el motor del editor. */
export function pintarReceta(bm: ImageBitmap, receta: Receta, lado = Infinity): HTMLCanvasElement {
  const escala = Math.min(1, lado / Math.max(bm.width, bm.height));
  const fuente = aplicarGeometria(
    bm,
    Math.max(1, Math.round(bm.width * escala)),
    Math.max(1, Math.round(bm.height * escala)),
    receta,
  );
  const ctx = fuente.getContext('2d')!;
  const img = ctx.getImageData(0, 0, fuente.width, fuente.height);
  aplicarColorCPU(img, receta);
  ctx.putImageData(img, 0, 0);
  return fuente;
}

/**
 * El editor de una foto cifrada: los mandos del editor de la galería, todo en el
 * navegador. Guardar pinta la foto entera y la sube como versión nueva del mismo fichero.
 */
export function EditorCifrado({
  locale,
  nombre,
  original,
  alGuardar,
  alCancelar,
}: {
  locale: Locale;
  nombre: string;
  original: Blob;
  alGuardar: (editada: Blob) => Promise<void>;
  alCancelar: () => void;
}): JSX.Element {
  const t = useT(locale);
  const h = useHistorial();
  const { receta } = h;
  const [bitmap, setBitmap] = useState<ImageBitmap | null>(null);
  const [guardando, setGuardando] = useState(false);
  const [enderezando, setEnderezando] = useState(false);
  const contenedor = useRef<HTMLDivElement>(null);
  const recorte = useRecorte(contenedor, h.cambiar);

  useEffect(() => {
    let vivo = true;
    let bm: ImageBitmap | null = null;
    void createImageBitmap(original, { imageOrientation: 'from-image' }).then(
      (b) => {
        bm = b;
        if (vivo) setBitmap(b);
        else b.close();
      },
      () => {},
    );
    return () => {
      vivo = false;
      bm?.close();
    };
  }, [original]);

  useEffect(() => {
    const caja = contenedor.current;
    if (!bitmap || !caja) return;
    const lienzo = pintarReceta(bitmap, receta, LADO_PREVIA);
    lienzo.className = 'block max-h-[55dvh] max-w-full';
    lienzo.setAttribute('role', 'img');
    lienzo.setAttribute('aria-label', nombre);
    caja.replaceChildren(lienzo);
  }, [bitmap, receta, nombre]);

  const guardar = async () => {
    if (!bitmap || guardando || receta.pasos.length === 0) return;
    setGuardando(true);
    try {
      const lienzo = pintarReceta(bitmap, receta);
      const blob = await new Promise<Blob | null>((ok) => lienzo.toBlob(ok, 'image/jpeg', 0.92));
      if (blob) await alGuardar(blob);
    } finally {
      setGuardando(false);
    }
  };
  useAtajosDeEdicion(h, recorte, { guardar: () => void guardar() });

  return (
    <Modal
      open
      onClose={alCancelar}
      title={nombre}
      size="xl"
      footer={
        <>
          <Button variant="secondary" onClick={alCancelar}>
            {t('viewer.close')}
          </Button>
          <Button
            variant="primary"
            leadingIcon={<Icon name="save" />}
            disabled={!bitmap || guardando || receta.pasos.length === 0}
            onClick={() => void guardar()}
          >
            {t('gallery.encrypted.saveVersion')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4 md:flex-row">
        <div class="flex min-h-48 min-w-0 flex-1 items-center justify-center">
          {bitmap ? null : <Spinner />}
          {/* La caja mide lo que el lienzo: las fracciones del recorte salen de ella. */}
          <div
            class={
              recorte.recortando
                ? 'relative cursor-crosshair touch-none overflow-hidden'
                : 'relative overflow-hidden'
            }
            {...recorte.gestos}
          >
            <div ref={contenedor} />
            <SobreElLienzo recorte={recorte} cuadricula={enderezando} />
          </div>
        </div>
        <div class="flex flex-col gap-3 md:w-72 md:shrink-0">
          <div class="flex gap-1">
            <MandosDeHistorial t={t} h={h} />
          </div>
          <PanelDeAjustes t={t} h={h} recorte={recorte} alEnderezar={setEnderezando} />
          <p class="text-text-muted text-xs">{t('gallery.encrypted.editHint')}</p>
        </div>
      </div>
    </Modal>
  );
}
