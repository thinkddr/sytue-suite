/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista previa de un fichero de la bóveda, descifrado en memoria: imagen (con zoom, giro
 * y pase), PDF, audio y vídeo, texto (Markdown con formato, CSV como tabla) y un ZIP por
 * dentro. El fichero lo pudo escribir cualquiera: nada de lo que lleva se ejecuta ni carga
 * nada de fuera, cada tipo tiene su tope y las URL de blob se sueltan al cerrar.
 * Pareja de `apps/fyne/apps/drive/vista.go`.
 */
import type { ComponentChildren } from 'preact';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  Icon,
  IconButton,
  Modal,
  SegmentedControl,
  Spinner,
  cx,
  useToast,
  useUltimo,
} from '@sytue/ui';
import { useI18n } from '@sytue/i18n/preact';
import type { DriveResource } from '@sytue/api-clients';
import type { Trozo } from '@sytue/ai';
import { MAX_TEXTO, usePrivateDrive } from '../client/private-browser.js';
import { useT, type T } from '../i18n/index.js';
import { leerMarkdown, leerTabla } from '../lib/lectura.js';
import {
  abrirZip,
  ErrorZip,
  extraer,
  MAX_DESCOMPRIMIDO,
  type EntradaLeida,
} from '@sytue/ui/browser/zip-lectura';
import type { EntradaCarpeta } from '../lib/subir-carpeta.js';
import { FileIcon, formatDate, formatSize, previewKind } from './FileBrowser.js';
import { esEditable } from './TextoDialog.js';

const MB = 1024 * 1024;
/** Lo que se descifra en memoria para enseñarlo. Lo que pase, se descarga. */
const TOPES = {
  text: MAX_TEXTO,
  image: 32 * MB,
  pdf: 32 * MB,
  audio: 128 * MB,
  video: 128 * MB,
  zip: 128 * MB,
} as const;
type Visor = keyof typeof TOPES;

const conExtension = (item: DriveResource, ...exts: string[]): boolean =>
  exts.includes(item.name.slice(item.name.lastIndexOf('.') + 1).toLowerCase());

/** Con qué se enseña, o null si solo cabe la ficha. */
export function visorDe(item: DriveResource): Visor | null {
  if (item.isDirectory) return null;
  if (conExtension(item, 'zip')) return 'zip';
  const kind = previewKind(item);
  // En un teléfono el navegador no suele traer visor de PDF, y el marco se queda en blanco.
  if (kind === 'office' || (kind === 'pdf' && navigator.pdfViewerEnabled === false)) return null;
  return kind;
}

/** Cada cuánto pasa el pase de diapositivas. */
const PASE_MS = 5000;

type Contenido =
  | { visor: 'text'; texto: string }
  | { visor: 'zip'; zip: Blob; entradas: EntradaLeida[] }
  | { visor: 'image' | 'pdf' | 'audio' | 'video'; url: string };

export function PrivatePreview({
  item,
  onClose,
  onDownload,
  onEditar,
  onExtraer,
  anterior,
  siguiente,
  siguienteImagen,
  onCambiar,
  posicion,
}: {
  item: DriveResource;
  onClose: () => void;
  onDownload: (item: DriveResource) => void;
  /** Abre el editor de texto; ausente = no se edita. */
  onEditar?: ((item: DriveResource) => void) | undefined;
  /** Sube lo extraído de un ZIP a una carpeta nueva junto a él. */
  onExtraer?: ((zip: DriveResource, ficheros: EntradaCarpeta[]) => void) | undefined;
  /** Los ficheros de al lado en la lista que se ve: ← y → pasan de uno a otro. */
  anterior?: DriveResource | null;
  siguiente?: DriveResource | null;
  /** La imagen que sigue en la lista, dando la vuelta: la del pase. */
  siguienteImagen?: DriveResource | null;
  onCambiar?: (item: DriveResource) => void;
  /** «3 de 12» entre los ficheros de la lista (las carpetas no cuentan). */
  posicion?: { current: number; total: number } | null;
}) {
  const data = usePrivateDrive(),
    { locale } = useI18n(),
    t = useT(locale),
    // Lo que no tiene visor, o pasa del tope, no se descifra para nada: se enseña su
    // ficha. Antes se quedaba en «No se pudo abrir», como si fallara.
    visor = visorDe(item),
    grande = visor !== null && (item.size ?? 0) > TOPES[visor],
    conVisor = visor !== null && !grande;
  // Lo leído va con su fichero: al pasar al de al lado hay un pintado antes de vaciarlo, y
  // salía el texto del anterior dentro del visor (y con el nombre) del nuevo.
  const [leido, setLeido] = useState<{ de: DriveResource; contenido: Contenido | null }>(),
    [pase, setPase] = useState(false);
  const delFichero = leido?.de === item ? leido : null,
    contenido = delFichero?.contenido ?? null,
    failed = delFichero !== null && !contenido;
  useEffect(() => {
    let owned: string | undefined;
    const controller = new AbortController(),
      signal = controller.signal;
    const setContenido = (contenido: Contenido | null): void => setLeido({ de: item, contenido });
    setLeido(undefined);
    if (!conVisor || !visor) return;
    void (async () => {
      try {
        if (visor === 'text') {
          const blob = await data.blob(item, TOPES.text, signal),
            texto = new TextDecoder('utf-8', { fatal: true }).decode(await blob.arrayBuffer());
          if (!signal.aborted) setContenido({ visor, texto });
        } else if (visor === 'zip') {
          const zip = await data.blob(item, TOPES.zip, signal),
            entradas = await abrirZip(zip);
          if (!signal.aborted) setContenido({ visor, zip, entradas });
        } else {
          const url = await (visor === 'pdf'
            ? data.pdfURL(item, TOPES.pdf, signal)
            : data.blobURL(item, TOPES[visor], signal));
          if (signal.aborted) data.releaseURL(url);
          else {
            owned = url;
            setContenido({ visor, url });
          }
        }
      } catch {
        if (!signal.aborted) setContenido(null);
      }
    })();
    return () => {
      controller.abort();
      if (owned) data.releaseURL(owned);
    };
  }, [data, item, visor, conVisor]);
  // ← y → pasan al fichero de al lado sin cerrar: mirar diez fotos eran diez «abrir y
  // cerrar». `useLayoutEffect` engancha la escucha al montar el diálogo sin esperar al
  // siguiente fotograma (en CI o con pulsaciones rápidas `useEffect` puede llegar tarde).
  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent): void => {
      if (e.altKey || e.ctrlKey || e.metaKey) return;
      // En un vídeo las flechas son suyas (avanzar y retroceder), y en una imagen ampliada
      // la desplazan.
      if (e.target instanceof Element && e.target.closest('video,audio,[data-drive-ampliada]'))
        return;
      const destino = e.key === 'ArrowLeft' ? anterior : e.key === 'ArrowRight' ? siguiente : null;
      if (!destino || !onCambiar) return;
      e.preventDefault();
      onCambiar(destino);
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [anterior, siguiente, onCambiar]);
  // El pase cuenta desde que la imagen se ve, no desde que se pide: una foto grande que
  // tarda en descifrarse no pasa sin haberse enseñado.
  const avanzarRef = useUltimo(() => {
    if (siguienteImagen && onCambiar) onCambiar(siguienteImagen);
  });
  const enPase = pase && !!siguienteImagen && (contenido?.visor === 'image' || failed);
  useEffect(() => {
    if (!enPase) return;
    const timer = setTimeout(() => avanzarRef.current(), PASE_MS);
    return () => clearTimeout(timer);
  }, [enPase, item, avanzarRef]);
  return (
    <Modal
      open
      size="lg"
      title={item.name}
      onClose={onClose}
      footer={
        <>
          {onCambiar ? (
            <>
              <Button
                variant="ghost"
                disabled={!anterior}
                onClick={() => anterior && onCambiar(anterior)}
              >
                {t('preview.prev')}
              </Button>
              <Button
                variant="ghost"
                disabled={!siguiente}
                onClick={() => siguiente && onCambiar(siguiente)}
              >
                {t('preview.next')}
              </Button>
            </>
          ) : null}
          {onEditar && esEditable(item) && !grande ? (
            <Button variant="secondary" onClick={() => onEditar(item)}>
              {t('text.edit')}
            </Button>
          ) : null}
          <Button variant="secondary" onClick={() => onDownload(item)}>
            {t('action.download')}
          </Button>
        </>
      }
    >
      {posicion && posicion.total > 1 ? (
        <p class="sytue-meta mb-2 tabular-nums" data-drive-posicion>
          {t('preview.position', posicion)}
        </p>
      ) : null}
      {!conVisor ? (
        // La ficha: icono, nombre, tamaño y fecha, y por qué no hay vista previa, con
        // «Descargar» abajo. La misma que la de la app nativa.
        <div class="flex flex-col items-center gap-3 py-8 text-center" data-drive-ficha>
          <FileIcon resource={item} size={64} />
          <p class="text-text max-w-full text-base font-semibold break-words">{item.name}</p>
          <p class="sytue-meta tabular-nums">
            {[formatSize(locale, item.size), item.modifiedAt && formatDate(locale, item.modifiedAt)]
              .filter(Boolean)
              .join(' · ')}
          </p>
          <p class="text-text-muted max-w-sm">
            {t(grande ? 'preview.tooLarge' : 'preview.unsupported')}
          </p>
        </div>
      ) : failed ? (
        <p role="alert">{t(visor === 'zip' ? 'zip.failed' : 'preview.failed')}</p>
      ) : !contenido ? (
        <p class="flex items-center gap-2" role="status">
          <Spinner size={18} />
          {t('preview.loading')}
        </p>
      ) : contenido.visor === 'text' ? (
        <VistaTexto key={item.id} item={item} texto={contenido.texto} t={t} />
      ) : contenido.visor === 'zip' ? (
        <VistaZip
          key={item.id}
          zip={contenido.zip}
          entradas={contenido.entradas}
          t={t}
          {...(onExtraer ? { onExtraer: (f: EntradaCarpeta[]) => onExtraer(item, f) } : {})}
        />
      ) : contenido.visor === 'image' ? (
        <VistaImagen
          key={item.id}
          url={contenido.url}
          nombre={item.name}
          t={t}
          onError={() => setLeido({ de: item, contenido: null })}
        >
          {siguienteImagen ? (
            <Button
              variant="ghost"
              size="sm"
              aria-pressed={pase}
              leadingIcon={<Icon name={pase ? 'pause' : 'play'} size={16} />}
              onClick={() => setPase((x) => !x)}
            >
              {t(pase ? 'preview.slideshowStop' : 'preview.slideshow')}
            </Button>
          ) : null}
        </VistaImagen>
      ) : contenido.visor === 'pdf' ? (
        // Sin `sandbox`: dentro de él, Chrome no arranca su visor y salía una cara triste
        // con cualquier PDF. La guarda es el tipo (`pdfURL`).
        <iframe src={contenido.url} title={item.name} class="h-[65dvh] w-full" />
      ) : contenido.visor === 'video' ? (
        // Un vídeo de la persona: no hay pista de subtítulos que enlazar.
        // eslint-disable-next-line jsx-a11y/media-has-caption
        <video
          key={contenido.url}
          src={contenido.url}
          controls
          playsInline
          aria-label={item.name}
          class="bg-surface-sunken mx-auto max-h-[65dvh] max-w-full rounded-md"
          onError={() => setLeido({ de: item, contenido: null })}
        />
      ) : (
        <div class="flex flex-col items-center gap-4 py-6">
          <FileIcon resource={item} size={64} />
          {/* eslint-disable-next-line jsx-a11y/media-has-caption */}
          <audio
            key={contenido.url}
            src={contenido.url}
            controls
            aria-label={item.name}
            class="w-full"
            onError={() => setLeido({ de: item, contenido: null })}
          />
        </div>
      )}
    </Modal>
  );
}

const ESCALAS = [1, 1.5, 2, 3, 4, 6, 8] as const;

/** La imagen, ajustada a la ventana, con zoom y giro. Ampliada se mueve con las barras. */
function VistaImagen({
  url,
  nombre,
  t,
  onError,
  children,
}: {
  url: string;
  nombre: string;
  t: T;
  /** El fichero está dañado: el navegador enseñaba su icono de imagen rota. */
  onError: () => void;
  children?: ComponentChildren;
}) {
  const [paso, setPaso] = useState(0),
    [giro, setGiro] = useState(0),
    [natural, setNatural] = useState<{ w: number; h: number } | null>(null),
    [caja, setCaja] = useState({ w: 0, h: 0 });
  const cajaRef = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = cajaRef.current;
    if (!el) return;
    const medir = (): void => setCaja({ w: el.clientWidth, h: el.clientHeight });
    medir();
    if (typeof ResizeObserver === 'undefined') return;
    const ro = new ResizeObserver(medir);
    ro.observe(el);
    return () => ro.disconnect();
  }, []);
  const acercar = (n: number): void =>
    setPaso((x) => Math.min(Math.max(x + n, 0), ESCALAS.length - 1));
  const teclaRef = useUltimo((e: KeyboardEvent) => {
    if (e.altKey || e.ctrlKey || e.metaKey) return;
    if (e.key === '+' || e.key === '=') acercar(1);
    else if (e.key === '-') acercar(-1);
    else if (e.key === '0') setPaso(0);
    else return;
    e.preventDefault();
  });
  useEffect(() => {
    const onKey = (e: KeyboardEvent): void => teclaRef.current(e);
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [teclaRef]);
  const tumbada = giro % 180 !== 0,
    escala = ESCALAS[paso]!;
  let marco: { width: string; height: string } | undefined,
    foto: { width: string; height: string } | undefined;
  if (natural && caja.w > 0 && caja.h > 0) {
    const w = tumbada ? natural.h : natural.w,
      h = tumbada ? natural.w : natural.h,
      ajuste = Math.min(caja.w / w, caja.h / h, 1) * escala;
    marco = { width: `${w * ajuste}px`, height: `${h * ajuste}px` };
    foto = { width: `${natural.w * ajuste}px`, height: `${natural.h * ajuste}px` };
  }
  return (
    <>
      <div class="mb-2 flex flex-wrap items-center gap-1">
        <IconButton label={t('preview.zoomOut')} disabled={paso === 0} onClick={() => acercar(-1)}>
          <Icon name="minus" size={18} />
        </IconButton>
        <span class="text-text-muted w-12 text-center text-sm tabular-nums" role="status">
          {Math.round(escala * 100)} %
        </span>
        <IconButton
          label={t('preview.zoomIn')}
          disabled={paso === ESCALAS.length - 1}
          onClick={() => acercar(1)}
        >
          <Icon name="plus" size={18} />
        </IconButton>
        <IconButton label={t('preview.rotate')} onClick={() => setGiro((g) => (g + 90) % 360)}>
          <Icon name="rotate" size={18} />
        </IconButton>
        <IconButton
          label={t('preview.fit')}
          disabled={paso === 0 && giro === 0}
          onClick={() => {
            setPaso(0);
            setGiro(0);
          }}
        >
          <Icon name="fitPage" size={18} />
        </IconButton>
        <div class="ms-auto">{children}</div>
      </div>
      <div
        ref={cajaRef}
        class="bg-surface-sunken sytue-focus-ring grid h-[55dvh] overflow-auto rounded-md"
        {...(paso > 0
          ? { 'data-drive-ampliada': '', tabIndex: 0, role: 'group', 'aria-label': nombre }
          : {})}
      >
        <div class="relative m-auto" style={marco}>
          <img
            src={url}
            alt={nombre}
            onError={onError}
            class={cx(
              'max-w-none',
              foto ? 'absolute top-1/2 left-1/2' : 'max-h-[55dvh] max-w-full object-contain',
            )}
            style={
              foto ? { ...foto, transform: `translate(-50%, -50%) rotate(${giro}deg)` } : undefined
            }
            onLoad={(e) => {
              const { naturalWidth: w, naturalHeight: h } = e.currentTarget;
              // Un SVG sin medidas da 0: se queda el ajuste del navegador.
              if (w > 0 && h > 0) setNatural({ w, h });
            }}
          />
        </div>
      </div>
    </>
  );
}

const conFormato = (trozos: readonly Trozo[]) =>
  trozos.map((x, i) =>
    x.negrita ? (
      <strong key={i}>{x.cursiva ? <em>{x.texto}</em> : x.texto}</strong>
    ) : x.cursiva ? (
      <em key={i}>{x.texto}</em>
    ) : (
      x.texto
    ),
  );

/** Un texto; si es Markdown o CSV, con formato y con un selector para ver el original. */
function VistaTexto({ item, texto, t }: { item: DriveResource; texto: string; t: T }) {
  const forma = conExtension(item, 'md', 'markdown')
    ? 'md'
    : conExtension(item, 'csv', 'tsv')
      ? 'tabla'
      : null;
  const [vista, setVista] = useState<'formato' | 'texto'>('formato');
  return (
    <>
      {forma ? (
        <SegmentedControl
          class="mb-3"
          aria-label={t('preview.formatted')}
          opciones={[
            { valor: 'formato', rotulo: t('preview.formatted') },
            { valor: 'texto', rotulo: t('preview.plain') },
          ]}
          valor={vista}
          onChange={setVista}
        />
      ) : null}
      {forma === 'md' && vista === 'formato' ? (
        <Markdown texto={texto} />
      ) : forma === 'tabla' && vista === 'formato' ? (
        <Tabla texto={texto} t={t} />
      ) : (
        <pre class="max-h-[60dvh] overflow-auto break-words whitespace-pre-wrap">{texto}</pre>
      )}
    </>
  );
}

/** Los bloques de `leerMarkdown` con sus elementos: aquí no entra HTML del fichero. */
function Markdown({ texto }: { texto: string }) {
  const bloques = useMemo(() => leerMarkdown(texto), [texto]);
  return (
    <div
      class="text-text max-h-[60dvh] space-y-3 overflow-auto text-base leading-relaxed break-words"
      data-drive-markdown
    >
      {bloques.map((b, i) => {
        switch (b.tipo) {
          case 'h1':
            return (
              <h2 key={i} class="sytue-h3">
                {conFormato(b.trozos)}
              </h2>
            );
          case 'h2':
            return (
              <h3 key={i} class="sytue-h4">
                {conFormato(b.trozos)}
              </h3>
            );
          case 'h3':
            return (
              <h4 key={i} class="font-semibold">
                {conFormato(b.trozos)}
              </h4>
            );
          case 'cita':
            return (
              <blockquote key={i} class="border-border-strong text-text-muted border-s-4 ps-3">
                {conFormato(b.trozos)}
              </blockquote>
            );
          case 'li':
            return (
              <p
                key={i}
                class="!mt-1 flex gap-2"
                style={{ paddingInlineStart: `${b.nivel * 1.25}rem` }}
              >
                <span class="text-text-muted min-w-4 shrink-0 text-end">{b.marca}</span>
                <span class="min-w-0">{conFormato(b.trozos)}</span>
              </p>
            );
          case 'codigo':
            return (
              <pre key={i} class="bg-surface-sunken overflow-x-auto rounded-md p-3 text-sm">
                {b.texto}
              </pre>
            );
          case 'raya':
            return <hr key={i} class="border-border" />;
          default:
            return <p key={i}>{conFormato(b.trozos)}</p>;
        }
      })}
    </div>
  );
}

function Tabla({ texto, t }: { texto: string; t: T }) {
  const { filas, recortada } = useMemo(() => leerTabla(texto), [texto]);
  const columnas = filas.reduce((n, f) => Math.max(n, f.length), 0),
    celdas = Array.from({ length: columnas }, (_, i) => i);
  return (
    <>
      <div class="border-border max-h-[60dvh] overflow-auto rounded-md border" data-drive-tabla>
        <table class="text-text w-full border-collapse text-sm">
          <thead>
            <tr>
              {celdas.map((i) => (
                <th
                  key={i}
                  scope="col"
                  class="bg-surface-sunken border-border sticky top-0 border-b px-3 py-2 text-start font-semibold whitespace-nowrap"
                >
                  {filas[0]?.[i] ?? ''}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {filas.slice(1).map((f, n) => (
              <tr key={n} class="border-border border-b last:border-b-0">
                {celdas.map((i) => (
                  <td key={i} class="max-w-72 px-3 py-1.5 align-top break-words">
                    {f[i] ?? ''}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {recortada ? <p class="sytue-meta mt-2">{t('preview.tableCut')}</p> : null}
    </>
  );
}

/** Entradas que se pintan de una vez: el resto, con «Cargar más». */
const TANDA_ZIP = 200;

/** Lo que hay dentro de un ZIP, sin extraerlo: cada fichero suelto o todo a una carpeta. */
function VistaZip({
  zip,
  entradas,
  t,
  onExtraer,
}: {
  zip: Blob;
  entradas: EntradaLeida[];
  t: T;
  onExtraer?: (ficheros: EntradaCarpeta[]) => void;
}) {
  const data = usePrivateDrive(),
    { locale } = useI18n(),
    toast = useToast();
  const [cuantas, setCuantas] = useState(TANDA_ZIP),
    [ocupada, setOcupada] = useState<string | null>(null);
  const vidaRef = useRef<AbortController | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    vidaRef.current = controller;
    return () => controller.abort();
  }, []);
  const ficheros = useMemo(() => entradas.filter((e) => !e.carpeta), [entradas]);
  const nombreDe = (ruta: string) => ruta.slice(ruta.lastIndexOf('/') + 1);
  const avisar = (error: unknown) => {
    if (vidaRef.current?.signal.aborted) return;
    toast.notify({
      tone: 'danger',
      title: t(
        error instanceof ErrorZip && error.motivo === 'grande' ? 'zip.tooLarge' : 'zip.failed',
      ),
    });
  };
  const sacar = async (e: EntradaLeida) => {
    setOcupada(e.ruta);
    try {
      const datos = await extraer(zip, e, undefined, vidaRef.current?.signal);
      data.entregarBlob(new Blob([datos], { type: 'application/octet-stream' }), nombreDe(e.ruta));
    } catch (error) {
      avisar(error);
    } finally {
      setOcupada(null);
    }
  };
  const sacarTodo = async () => {
    if (!onExtraer) return;
    // El tope es de todo junto y se sabe antes de descomprimir nada: van a memoria.
    const libres = ficheros.filter((e) => !e.cifrada);
    if (libres.reduce((n, e) => n + e.tamano, 0) > MAX_DESCOMPRIMIDO) {
      avisar(new ErrorZip('grande'));
      return;
    }
    setOcupada('*');
    const out: EntradaCarpeta[] = [];
    let restan = MAX_DESCOMPRIMIDO,
      malos = ficheros.length - libres.length;
    for (const e of libres) {
      if (vidaRef.current?.signal.aborted) return;
      try {
        const datos = await extraer(zip, e, restan, vidaRef.current?.signal);
        restan -= datos.length;
        const corte = e.ruta.lastIndexOf('/');
        out.push({
          file: new File(
            [datos],
            nombreDe(e.ruta),
            e.fecha ? { lastModified: e.fecha.getTime() } : undefined,
          ),
          dir: corte < 0 ? '' : e.ruta.slice(0, corte),
        });
      } catch {
        malos++;
      }
    }
    setOcupada(null);
    if (vidaRef.current?.signal.aborted) return;
    if (malos > 0) toast.notify({ tone: 'warning', title: t('zip.skipped', { count: malos }) });
    if (out.length > 0) onExtraer(out);
  };
  if (ficheros.length === 0)
    return <EmptyState class="py-6" spot="emptyDrive" title={t('zip.empty')} />;
  return (
    <div data-drive-zip>
      <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
        <p class="text-text-muted text-base tabular-nums">
          {t('zip.count', { count: ficheros.length })}
        </p>
        {onExtraer && ficheros.some((e) => !e.cifrada) ? (
          <Button
            variant="secondary"
            size="sm"
            loading={ocupada === '*'}
            disabled={ocupada !== null}
            onClick={() => void sacarTodo()}
          >
            {t('zip.extractAll')}
          </Button>
        ) : null}
      </div>
      <ul class="border-border divide-border max-h-[50dvh] divide-y overflow-y-auto rounded-md border">
        {ficheros.slice(0, cuantas).map((e, i) => (
          <li key={i} class="flex items-center gap-3 px-3 py-2">
            <FileIcon
              resource={{ path: e.ruta, name: nombreDe(e.ruta), isDirectory: false }}
              size={32}
            />
            <span class="min-w-0 flex-1">
              <span class="text-text block truncate font-medium" title={e.ruta}>
                {nombreDe(e.ruta)}
              </span>
              <span class="sytue-meta block truncate tabular-nums">
                {[
                  e.ruta.includes('/') ? e.ruta.slice(0, e.ruta.lastIndexOf('/')) : '',
                  formatSize(locale, e.tamano),
                  e.fecha && formatDate(locale, e.fecha.toISOString()),
                  e.cifrada && t('zip.encrypted'),
                ]
                  .filter(Boolean)
                  .join(' · ')}
              </span>
            </span>
            <IconButton
              label={t('action.downloadName', { name: nombreDe(e.ruta) })}
              disabled={e.cifrada || ocupada !== null}
              onClick={() => void sacar(e)}
            >
              {ocupada === e.ruta ? <Spinner size={16} /> : <Icon name="download" size={16} />}
            </IconButton>
          </li>
        ))}
      </ul>
      {ficheros.length > cuantas ? (
        <div class="flex justify-center pt-3">
          <Button variant="ghost" size="sm" onClick={() => setCuantas((n) => n + TANDA_ZIP)}>
            {t('files.loadMore')}
          </Button>
        </div>
      ) : null}
    </div>
  );
}
