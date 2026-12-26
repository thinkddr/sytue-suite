/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una foto cifrada (ADR 0086) en el visor de siempre y en su editor. Se descifra en
 * memoria, y su URL de objeto se revoca al pasar a otra y al cerrar. Editar guarda una
 * versión nueva cifrada: el original sigue en el historial de versiones de Drive.
 */
import type { JSX } from 'preact';
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { Button, cx, Icon, Modal, Spinner, useAvisoAlSalir, useConfirm, useToast } from '@sytue/ui';
import { translate, type Locale } from '@sytue/i18n';
import { avisoDeFallo } from '@sytue/shell/vault';
import { MAXIMO_A_LA_VISTA } from '../client/driveCifrado.js';
import type { FotoDeGaleria } from '../client/galeriaCifrada.js';
import type { Foto } from '../client/photosApi.js';
import { aplicarColorCPU, aplicarGeometria, esDeGeometria } from '../editor/motor.js';
import type { Receta } from '../editor/receta.js';
import { posicionVisor } from '../lib/posicionVisor.js';
import { useT } from '../i18n/index.js';
import type { AccionesCifradas, GaleriaCifradaViva } from './FotosCifradas.js';
import { Cortina, MandosDeComparar, useComparacion } from './Comparacion.js';
import { SobreElLienzo, useRecorte } from './MarcoDelRecorte.js';
import {
  MandosDeHistorial,
  PanelDeAjustes,
  useAtajosDeEdicion,
  useHistorial,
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
  alPasar,
  onVerEnGaleria,
}: {
  locale: Locale;
  persona: string;
  viva: GaleriaCifradaViva;
  acciones: AccionesCifradas;
  /** Las fotos por las que se pasa con anterior/siguiente. */
  fotos: readonly FotoDeGaleria[];
  inicial: string;
  alCerrar: () => void;
  /** Qué foto se mira ahora: al cerrar, la página vuelve a ella. */
  alPasar?: (id: string) => void;
  /** «Ver en la galería»; sin él, el visor se abrió desde ella. */
  onVerEnGaleria?: ((foto: Foto) => void) | undefined;
}): JSX.Element | null {
  const t = useT(locale);
  const toast = useToast();
  const [id, setId] = useState(inicial);
  const [original, setOriginal] = useState<{ id: string; blob: Blob; url: string } | null>(null);
  const [editando, setEditando] = useState(false);
  // La foto cuyo original no se pudo descifrar, y las veces que se ha vuelto a pedir.
  const [fallida, setFallida] = useState<string | null>(null);
  const [intento, setIntento] = useState(0);
  const posicion = fotos.findIndex((f) => f.id === id);
  // La foto viva del índice (favorita y álbumes al día), no la que se abrió.
  const hallada = viva.indice?.fotos.find((f) => f.id === id) ?? fotos[posicion];
  // Al tirarla sale del índice antes de que se pase a la siguiente: se sigue viendo ese
  // instante, y el visor no se cierra y se vuelve a abrir.
  const [ultima, setUltima] = useState(hallada);
  if (hallada && hallada !== ultima) setUltima(hallada);
  const foto = hallada ?? ultima;

  useEffect(() => {
    if (!foto || !viva.galeria || foto.bytes > MAXIMO_A_LA_VISTA) return;
    let vivo = true;
    let url = '';
    setFallida(null);
    viva.galeria.original(foto).then(
      (blob) => {
        if (!vivo) return;
        url = URL.createObjectURL(blob);
        setOriginal({ id: foto.id, blob, url });
      },
      // Se dice sobre la foto y ahí se queda: un aviso que se va dejaba la miniatura
      // puesta como si fuera la foto.
      () => {
        if (vivo) setFallida(foto.id);
      },
    );
    return () => {
      vivo = false;
      if (url) URL.revokeObjectURL(url);
    };
    // Por id y versión del contenido: favorita o álbumes no vuelven a descifrar.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [foto?.id, foto?.entrada.suma, viva.galeria, intento]);

  if (!foto) return null;
  const suya = original?.id === foto.id ? original : null;

  if (editando && suya && viva.galeria) {
    const galeria = viva.galeria;
    return (
      <EditorCifrado
        locale={locale}
        persona={persona}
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
    if (!otra) return;
    setId(otra.id);
    alPasar?.(otra.id);
  };
  const sinOriginal =
    foto.bytes > MAXIMO_A_LA_VISTA
      ? { texto: t('viewer.originalTooBig') }
      : fallida === foto.id
        ? {
            texto: t('viewer.originalFailed'),
            alReintentar: () => setIntento((n) => n + 1),
          }
        : undefined;
  return (
    <>
      <Visor
        foto={comoFoto(foto)}
        persona={persona}
        privada={{
          // Mientras se descifra el original se ve su miniatura, si ya está.
          url: suya?.url ?? viva.url(foto),
          original: suya?.blob,
          sinOriginal,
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
        onVerEnGaleria={onVerEnGaleria}
        onDelete={(_, visor) => {
          // La que sigue se mira ANTES: al volver, la tirada ya no está en la lista.
          const sigue = posicion < fotos.length - 1 ? posicion + 1 : posicion - 1;
          void acciones.tirar([foto], visor).then((fallidas) => {
            if (fallidas?.length !== 0) return;
            if (fotos[sigue]) ir(sigue);
            else alCerrar();
          });
        }}
      />
    </>
  );
}

/** La geometría de la receta sobre una imagen, reducida a `lado` como mucho. */
function geometriaDe(bm: ImageBitmap, receta: Receta, lado = Infinity): HTMLCanvasElement {
  const escala = Math.min(1, lado / Math.max(bm.width, bm.height));
  return aplicarGeometria(
    bm,
    Math.max(1, Math.round(bm.width * escala)),
    Math.max(1, Math.round(bm.height * escala)),
    receta,
  );
}

/** El color de la receta sobre `lienzo`, en su sitio. */
function pintarColor(lienzo: HTMLCanvasElement, receta: Receta): HTMLCanvasElement {
  const ctx = lienzo.getContext('2d')!;
  const img = ctx.getImageData(0, 0, lienzo.width, lienzo.height);
  aplicarColorCPU(img, receta);
  ctx.putImageData(img, 0, 0);
  return lienzo;
}

/** Pinta la receta sobre una imagen: geometría y luego color, con el motor del editor. */
export const pintarReceta = (bm: ImageBitmap, receta: Receta, lado = Infinity) =>
  pintarColor(geometriaDe(bm, receta, lado), receta);

/**
 * El editor de una foto cifrada: los mandos del editor de la galería, todo en el
 * navegador. Guardar pinta la foto entera y la sube como versión nueva del mismo fichero.
 */
export function EditorCifrado({
  locale,
  persona,
  nombre,
  original,
  alGuardar,
  alCancelar,
}: {
  locale: Locale;
  /** De quién son los filtros propios. */
  persona: string;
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
  // Solo se rehace con la geometría: mover un deslizador repinta el color sobre ella.
  const claveGeometria = JSON.stringify(receta.pasos.filter(esDeGeometria));
  const fuente = useMemo(
    () => bitmap && geometriaDe(bitmap, receta, LADO_PREVIA),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- la clave resume lo que mira
    [bitmap, claveGeometria],
  );
  const recorte = useRecorte(contenedor, fuente, h.cambiar);
  const comparacion = useComparacion(receta, recorte.recortando);
  // La que no se pudo abrir, y las veces que se ha vuelto a intentar.
  const [fallida, setFallida] = useState(false);
  const [intento, setIntento] = useState(0);
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const sucia = receta.pasos.length > 0;
  useAvisoAlSalir(sucia);
  const salir = async () => {
    if (
      sucia &&
      !(await confirmar({
        mensaje: t('editor.leaveConfirm'),
        confirmLabel: t('editor.leave'),
        tone: 'danger',
      }))
    )
      return;
    alCancelar();
  };

  useEffect(() => {
    let vivo = true;
    let bm: ImageBitmap | null = null;
    setFallida(false);
    void createImageBitmap(original, { imageOrientation: 'from-image' }).then(
      (b) => {
        bm = b;
        if (vivo) setBitmap(b);
        else b.close();
      },
      () => {
        if (vivo) setFallida(true);
      },
    );
    return () => {
      vivo = false;
      bm?.close();
    };
  }, [original, intento]);

  const sinColor = comparacion.modo === 'original';
  // eslint-disable-next-line react-hooks/exhaustive-deps -- `vista` solo mira el modo
  const vista = useMemo(() => comparacion.vista(receta), [receta, sinColor]);

  useEffect(() => {
    const caja = contenedor.current;
    if (!fuente || !caja) return;
    const lienzo = document.createElement('canvas');
    lienzo.width = fuente.width;
    lienzo.height = fuente.height;
    lienzo.getContext('2d')!.drawImage(fuente, 0, 0);
    pintarColor(lienzo, vista);
    lienzo.className = 'block max-h-[55dvh] max-w-full';
    lienzo.setAttribute('role', 'img');
    lienzo.setAttribute('aria-label', nombre);
    caja.replaceChildren(lienzo);
  }, [fuente, vista, nombre]);

  const guardar = async () => {
    if (!bitmap || guardando || !sucia) return;
    setGuardando(true);
    try {
      const lienzo = pintarReceta(bitmap, receta);
      const blob = await new Promise<Blob | null>((ok) => lienzo.toBlob(ok, 'image/jpeg', 0.92));
      if (blob) await alGuardar(blob);
    } finally {
      setGuardando(false);
    }
  };
  useAtajosDeEdicion(h, recorte, {
    guardar: () => void guardar(),
    comparar: () => comparacion.alternar('original'),
  });

  return (
    <Modal
      open
      onClose={() => void salir()}
      title={nombre}
      size="xl"
      footer={
        <>
          <Button variant="secondary" onClick={() => void salir()}>
            {t('viewer.close')}
          </Button>
          <Button
            variant="primary"
            leadingIcon={<Icon name="save" />}
            disabled={!bitmap || guardando || !sucia}
            onClick={() => void guardar()}
          >
            {t('gallery.encrypted.saveVersion')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4 md:flex-row">
        <div class="flex min-h-48 min-w-0 flex-1 items-center justify-center">
          {fallida ? (
            <div role="alert" class="flex flex-col items-center gap-3 text-sm">
              <p>{t('editor.loadFailed')}</p>
              <Button variant="secondary" size="sm" onClick={() => setIntento((n) => n + 1)}>
                {translate(locale, 'action.retry')}
              </Button>
            </div>
          ) : bitmap ? null : (
            <Spinner label={t('editor.loading')} />
          )}
          {/* La caja mide lo que el lienzo: las fracciones del recorte salen de ella. */}
          <div
            class={cx('relative', recorte.recortando && 'cursor-crosshair touch-none select-none')}
            {...recorte.gestos}
          >
            <div ref={contenedor} />
            <Cortina t={t} c={comparacion} fuente={fuente} />
            <SobreElLienzo t={t} recorte={recorte} cuadricula={enderezando} />
          </div>
        </div>
        {/* Sin foto no hay nada que ajustar: el panel se ve, y apagado. */}
        <div
          inert={!bitmap}
          class={cx('flex flex-col gap-3 md:w-72 md:shrink-0', !bitmap && 'opacity-50')}
        >
          <div class="flex gap-1">
            <MandosDeHistorial t={t} h={h} />
            <MandosDeComparar t={t} c={comparacion} />
          </div>
          <PanelDeAjustes
            t={t}
            locale={locale}
            persona={persona}
            h={h}
            recorte={recorte}
            fuente={fuente}
            vista={vista}
            alEnderezar={setEnderezando}
          />
          <p class="text-text-muted text-xs">{t('gallery.encrypted.editHint')}</p>
        </div>
      </div>
      {dialogoConfirmar}
    </Modal>
  );
}
