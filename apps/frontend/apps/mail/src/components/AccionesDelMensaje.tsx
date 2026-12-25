/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el lector ofrece sobre UN mensaje, aparte de leerlo: el aviso de enlaces que no
 * llevan a donde dicen, copiar su código de verificación, ver un adjunto sin bajarlo,
 * bajarlos todos, ver el original y su menú de acciones. Fuera de `MessageReader.tsx`, que
 * ya decide bastante.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  Dropdown,
  Icon,
  IconButton,
  InlineHelp,
  MenuItem,
  Modal,
  Spinner,
  useToast,
} from '@sytue/ui';
import { RutasZip, nombreDelZip, zipAlmacenado } from '@sytue/ui/browser/zip';
import { paginasDePdf } from '../client/paginasPdf.js';
import type { T } from '../i18n/index.js';
import type { EnlaceEnganoso } from '../lib/revisarHtml.js';
import { partirOriginal, type Original } from '../lib/original.js';
import { TOPE_TEXTO, TOPE_VISTA, tipoDeVista, tipoReal } from '../lib/vistaPrevia.js';
import { Glyph } from './glyphs.js';
import { useCopiar } from './useCopiar.js';

/** Un adjunto del que se pueden pedir sus bytes, venga de donde venga. */
export interface AdjuntoLegible {
  name: string;
  type: string;
  size: number;
  leer: () => Promise<Blob>;
}

/**
 * Los enlaces cuyo texto es una dirección y llevan a OTRA. Encima del mensaje y no al
 * pulsarlos: el cuerpo va en un marco sin scripts y ahí no hay clic que interceptar (en
 * Safari ni se entera la página), y además es lo que hay que leer antes de decidir.
 */
export function AvisoEnlaces({
  t,
  enganosos,
}: {
  t: T;
  enganosos: readonly EnlaceEnganoso[];
}): JSX.Element | null {
  if (enganosos.length === 0) return null;
  return (
    <InlineHelp tone="warning" title={t('reader.deceptiveTitle')} class="mb-3">
      <ul class="[overflow-wrap:anywhere]">
        {enganosos.map((e) => (
          <li key={`${e.dice} ${e.lleva}`}>
            {t('reader.deceptiveItem', { shown: e.dice, actual: e.lleva })}
          </li>
        ))}
      </ul>
    </InlineHelp>
  );
}

/** Copia el código de un correo de verificación: en el teléfono, seleccionarlo cuesta. */
export function BotonCodigo({ t, codigo }: { t: T; codigo: string }): JSX.Element | null {
  const toast = useToast();
  if (!codigo) return null;
  return (
    <div class="mb-3">
      <Button
        size="sm"
        variant="secondary"
        leadingIcon={<Icon name="copies" size={16} />}
        onClick={() => {
          navigator.clipboard.writeText(codigo).then(
            () => toast.notify({ tone: 'success', title: t('reader.codeCopied') }),
            () => toast.notify({ tone: 'danger', title: t('reader.copyAddressFailed') }),
          );
        }}
      >
        {t('reader.copyCode', { code: codigo })}
      </Button>
    </div>
  );
}

/** Guarda en Descargas algo que ya está en la página. */
export function guardar(datos: Blob, nombre: string): void {
  const url = URL.createObjectURL(datos);
  const enlace = document.createElement('a');
  enlace.href = url;
  enlace.download = nombre;
  enlace.click();
  setTimeout(() => URL.revokeObjectURL(url), 0);
}

/** Baja un adjunto y, si no se puede, lo dice. `yaLeido` evita leerlo otra vez. */
export function useGuardarAdjunto(t: T): (a: AdjuntoLegible, yaLeido?: Blob | null) => void {
  const toast = useToast();
  return (a, yaLeido = null) => {
    Promise.resolve(yaLeido ?? a.leer()).then(
      (datos) => guardar(datos, a.name),
      () =>
        toast.notify({
          tone: 'danger',
          title: t('reader.downloadFailed'),
          description: t('reader.downloadFailedDescription', { name: a.name }),
        }),
    );
  };
}

/**
 * Todos los adjuntos en un ZIP con el asunto por nombre. Se arma aquí, con los adjuntos ya
 * descifrados: el servicio no los ve. O van todos o no va ninguno, porque un ZIP al que le
 * falta uno parece completo.
 */
export function DescargarTodo({
  t,
  asunto,
  adjuntos,
}: {
  t: T;
  asunto: string;
  adjuntos: readonly AdjuntoLegible[];
}): JSX.Element | null {
  const toast = useToast();
  const [ocupado, setOcupado] = useState(false);
  if (adjuntos.length < 2) return null;
  const nombre = nombreDelZip(asunto.trim(), t('reader.attachments'));
  async function bajar(): Promise<void> {
    if (ocupado) return;
    setOcupado(true);
    try {
      const rutas = new RutasZip();
      const entradas = [];
      // De uno en uno: descifrarlos a la vez los tendría a todos en memoria dos veces.
      for (const a of adjuntos)
        entradas.push({ ruta: rutas.unica('', a.name), datos: await a.leer() });
      guardar(await zipAlmacenado(entradas), nombre);
    } catch {
      toast.notify({
        tone: 'danger',
        title: t('reader.downloadFailed'),
        description: t('reader.downloadFailedDescription', { name: nombre }),
      });
    } finally {
      setOcupado(false);
    }
  }
  return (
    <Button
      size="xs"
      variant="ghost"
      class="pointer-coarse:min-h-[max(44px,2.75rem)]"
      loading={ocupado}
      disabled={ocupado}
      leadingIcon={<Glyph name="download" size={14} />}
      onClick={() => void bajar()}
    >
      {t('reader.downloadAll')}
    </Button>
  );
}

/** «Ver» en un adjunto, si es de los que se pueden enseñar aquí. */
export function BotonVer({
  t,
  adjunto,
  onVer,
}: {
  t: T;
  adjunto: AdjuntoLegible;
  onVer: (a: AdjuntoLegible) => void;
}): JSX.Element | null {
  if (!tipoDeVista(adjunto.name, adjunto.type)) return null;
  return (
    <Button
      variant="ghost"
      size="xs"
      class="shrink-0 pointer-coarse:min-h-[max(44px,2.75rem)]"
      aria-label={t('reader.previewNamed', { name: adjunto.name })}
      onClick={() => onVer(adjunto)}
    >
      {t('reader.preview')}
    </Button>
  );
}

const SIN_ADJUNTOS: readonly AdjuntoLegible[] = [];

/** ¿Está el foco en algo que usa las flechas para desplazarse de lado, o para escribir? */
function seDesplazaDeLado(desde: EventTarget | null): boolean {
  if (desde instanceof HTMLElement && desde.matches('input,textarea,select')) return true;
  for (let el = desde instanceof HTMLElement ? desde : null; el; el = el.parentElement)
    if (el.scrollWidth > el.clientWidth && /auto|scroll/.test(getComputedStyle(el).overflowX))
      return true;
  return false;
}

/** Un fallo al abrir, con su salida. */
function NoSePudo({
  t,
  texto,
  alReintentar,
}: {
  t: T;
  texto: string;
  alReintentar: (() => void) | null;
}): JSX.Element {
  return (
    <div class="flex flex-col items-center gap-3 py-8">
      <p role="alert" class="text-text-muted text-center text-sm">
        {texto}
      </p>
      {alReintentar ? (
        <Button size="sm" variant="secondary" onClick={alReintentar}>
          {t('common.retry')}
        </Button>
      ) : null}
    </div>
  );
}

type Vista =
  | { estado: 'cargando' }
  | { estado: 'fallo' | 'grande' }
  | { estado: 'texto'; texto: string; cortado: boolean }
  | { estado: 'imagenes'; urls: string[]; total: number };

/**
 * Un adjunto en grande. Lo manda cualquiera, así que solo llega a la pantalla como texto o
 * como imagen: el HTML se enseña escrito, y las páginas de un PDF las dibuja nuestro motor
 * (`paginasPdf.ts`), no el visor del navegador.
 */
export function VistaPrevia({
  t,
  adjunto,
  todos = SIN_ADJUNTOS,
  onVer,
  onClose,
}: {
  t: T;
  adjunto: AdjuntoLegible | null;
  /** Entre cuáles se pasa con las flechas; los que no se pueden ver se saltan. */
  todos?: readonly AdjuntoLegible[];
  onVer?: (a: AdjuntoLegible) => void;
  onClose: () => void;
}): JSX.Element {
  const bajar = useGuardarAdjunto(t);
  const [intento, setIntento] = useState(0);
  const visibles = todos.filter((a) => tipoDeVista(a.name, a.type));
  const sitio = adjunto ? visibles.indexOf(adjunto) : -1;
  const pasar = (paso: number): void => {
    const otro = visibles[sitio + paso];
    if (sitio >= 0 && otro) onVer?.(otro);
  };
  const pasarRef = useRef(pasar);
  pasarRef.current = pasar;
  const abierta = adjunto !== null;
  useEffect(() => {
    if (!abierta) return;
    const alTeclear = (e: KeyboardEvent): void => {
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
      if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey || seDesplazaDeLado(e.target)) return;
      e.preventDefault();
      pasarRef.current(e.key === 'ArrowLeft' ? -1 : 1);
    };
    document.addEventListener('keydown', alTeclear);
    return () => document.removeEventListener('keydown', alTeclear);
  }, [abierta]);
  const [vista, setVista] = useState<Vista>({ estado: 'cargando' });
  const datos = useRef<Blob | null>(null);
  useEffect(() => {
    datos.current = null;
    setVista({ estado: 'cargando' });
    if (!adjunto) return;
    if (adjunto.size > TOPE_VISTA) {
      setVista({ estado: 'grande' });
      return;
    }
    const corte = new AbortController();
    const urls: string[] = [];
    const poner = (v: Vista): void => {
      if (!corte.signal.aborted) setVista(v);
    };
    const ensenar = (dibujos: Blob[], total: number): void => {
      if (corte.signal.aborted) return;
      urls.push(...dibujos.map((d) => URL.createObjectURL(d)));
      poner({ estado: 'imagenes', urls, total });
    };
    void (async () => {
      const blob = await adjunto.leer();
      if (corte.signal.aborted) return;
      datos.current = blob;
      const tipo = tipoDeVista(adjunto.name, adjunto.type);
      if (tipo === 'imagen') {
        // Con SU tipo y no el que diga el blob: un `image/*` de la lista, nunca un documento.
        ensenar([new Blob([blob], { type: tipoReal(adjunto.name, adjunto.type) })], 1);
      } else if (tipo === 'pdf') {
        const pdf = new Uint8Array(await blob.arrayBuffer());
        const { paginas, total } = await paginasDePdf(pdf, corte.signal);
        ensenar(paginas, total);
      } else {
        const texto = await blob.slice(0, TOPE_TEXTO).text();
        poner({ estado: 'texto', texto, cortado: blob.size > TOPE_TEXTO });
      }
    })().catch(() => poner({ estado: 'fallo' }));
    return () => {
      corte.abort();
      for (const u of urls) URL.revokeObjectURL(u);
    };
  }, [adjunto, intento]);

  return (
    <Modal
      open={adjunto !== null}
      onClose={onClose}
      title={adjunto?.name ?? ''}
      size="xl"
      footer={
        <>
          {sitio >= 0 && visibles.length > 1 ? (
            <span class="me-auto flex items-center gap-1 max-md:mx-auto">
              <IconButton
                label={t('reader.previewPrevious')}
                disabled={sitio === 0}
                onClick={() => pasar(-1)}
              >
                <Icon name="chevronLeft" size={18} />
              </IconButton>
              <span class="text-text-muted text-sm tabular-nums" aria-live="polite">
                {sitio + 1} / {visibles.length}
              </span>
              <IconButton
                label={t('reader.previewNext')}
                disabled={sitio === visibles.length - 1}
                onClick={() => pasar(1)}
              >
                <Icon name="chevronRight" size={18} />
              </IconButton>
            </span>
          ) : null}
          <Button variant="ghost" onClick={onClose}>
            {t('common.close')}
          </Button>
          <Button
            variant="primary"
            leadingIcon={<Glyph name="download" />}
            onClick={() => adjunto && bajar(adjunto, datos.current)}
          >
            {t('settings.download')}
          </Button>
        </>
      }
    >
      {vista.estado === 'cargando' ? (
        <div class="grid min-h-40 place-items-center">
          <Spinner size={24} label={t('common.loading')} />
        </div>
      ) : null}
      {vista.estado === 'fallo' || vista.estado === 'grande' ? (
        <NoSePudo
          t={t}
          texto={vista.estado === 'grande' ? t('reader.previewTooBig') : t('reader.previewFailed')}
          alReintentar={vista.estado === 'fallo' ? () => setIntento((n) => n + 1) : null}
        />
      ) : null}
      {vista.estado === 'texto' ? (
        <>
          <Escrito texto={vista.texto} rotulo={adjunto?.name ?? ''} />
          {vista.cortado ? <Recorte>{t('reader.previewCut')}</Recorte> : null}
        </>
      ) : null}
      {vista.estado === 'imagenes' ? (
        <div class="flex flex-col items-center gap-3">
          {vista.urls.map((url, i) => (
            <img
              key={url}
              src={url}
              // Las páginas de un PDF son papel: blanco también de noche.
              class={`border-border-subtle h-auto max-w-full rounded-md border ${vista.total > 1 || tipoDeVista(adjunto?.name ?? '', adjunto?.type ?? '') === 'pdf' ? 'w-full bg-white' : ''}`}
              alt={
                vista.total > 1
                  ? t('reader.previewPage', { page: i + 1, total: vista.total })
                  : (adjunto?.name ?? '')
              }
              onError={() => setVista({ estado: 'fallo' })}
            />
          ))}
          {vista.total > vista.urls.length ? (
            <Recorte>
              {t('reader.previewMore', { count: vista.urls.length, total: vista.total })}
            </Recorte>
          ) : null}
        </div>
      ) : null}
    </Modal>
  );
}

/** Texto tal cual, en un cuadro que se puede recorrer con el teclado. */
function Escrito({ texto, rotulo }: { texto: string; rotulo: string }): JSX.Element {
  return (
    <pre
      // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex -- un cuadro con desplazamiento propio necesita el foco para recorrerse con las flechas
      tabIndex={0}
      role="region"
      aria-label={rotulo}
      class="border-border bg-surface-sunken text-text sytue-focus-ring m-0 max-h-[60dvh] overflow-auto rounded-md border p-3 font-mono text-xs leading-relaxed [overflow-wrap:anywhere] whitespace-pre-wrap"
    >
      {texto}
    </pre>
  );
}

function Recorte({ children }: { children: string }): JSX.Element {
  return <p class="text-text-subtle mt-2 text-sm">{children}</p>;
}

/** El mensaje tal como llegó: cabeceras y contenido, como texto. */
export function OriginalDelMensaje({
  t,
  leer,
  onClose,
}: {
  t: T;
  /** null = cerrado. Devuelve el .eml entero. */
  leer: (() => Promise<Uint8Array>) | null;
  onClose: () => void;
}): JSX.Element {
  const [original, setOriginal] = useState<Original | 'fallo' | null>(null);
  const [intento, setIntento] = useState(0);
  const copiar = useCopiar();
  useEffect(() => {
    setOriginal(null);
    if (!leer) return;
    let vigente = true;
    leer().then(
      (datos) => {
        if (vigente) setOriginal(partirOriginal(datos));
        datos.fill(0); // es correo descifrado: lo que se enseña ya está copiado
      },
      () => vigente && setOriginal('fallo'),
    );
    return () => {
      vigente = false;
    };
  }, [leer, intento]);
  return (
    <Modal
      open={leer !== null}
      onClose={onClose}
      title={t('reader.viewSource')}
      size="xl"
      footer={
        <Button variant="secondary" onClick={onClose}>
          {t('common.close')}
        </Button>
      }
    >
      {original === null ? (
        <div class="grid min-h-40 place-items-center">
          <Spinner size={24} label={t('common.loading')} />
        </div>
      ) : original === 'fallo' ? (
        <NoSePudo
          t={t}
          texto={t('reader.previewFailed')}
          alReintentar={() => setIntento((n) => n + 1)}
        />
      ) : (
        <div class="flex flex-col gap-4">
          <section>
            <div class="mb-1.5 flex items-center justify-between gap-2">
              <h3 class="text-text text-sm font-semibold">{t('reader.sourceHeaders')}</h3>
              <Button
                size="xs"
                variant="ghost"
                class="pointer-coarse:min-h-[max(44px,2.75rem)]"
                leadingIcon={<Icon name="copies" size={14} />}
                onClick={() => void copiar(original.cabeceras)}
              >
                {t('reader.copyHeaders')}
              </Button>
            </div>
            <Escrito texto={original.cabeceras} rotulo={t('reader.sourceHeaders')} />
          </section>
          {original.cuerpo ? (
            <section>
              <h3 class="text-text mb-1.5 text-sm font-semibold">{t('reader.sourceBody')}</h3>
              <Escrito texto={original.cuerpo} rotulo={t('reader.sourceBody')} />
              {original.cortado ? <Recorte>{t('reader.previewCut')}</Recorte> : null}
            </section>
          ) : null}
        </div>
      )}
    </Modal>
  );
}

/** Lo que hay seleccionado dentro de `raiz`, también en el marco del correo con formato. */
export function seleccionEn(raiz: HTMLElement | null): string {
  if (!raiz) return '';
  for (const marco of raiz.querySelectorAll('iframe')) {
    const texto = marco.contentDocument?.getSelection()?.toString().trim();
    if (texto) return texto;
  }
  const seleccion = raiz.ownerDocument.getSelection();
  return seleccion?.anchorNode && raiz.contains(seleccion.anchorNode)
    ? seleccion.toString().trim()
    : '';
}

/** El menú de un mensaje del hilo. Va en su pie, así que existe también en el teléfono. */
export function MenuDelMensaje({
  t,
  seleccion,
  onCitar,
  onReenviarAdjunto,
  onUsarComoNuevo,
  onVerOriginal,
  onEnlaces,
}: {
  t: T;
  /** Lee lo seleccionado del mensaje en este momento. */
  seleccion: () => string;
  onCitar: (texto: string) => void;
  onReenviarAdjunto: (() => void) | null;
  onUsarComoNuevo: (() => void) | null;
  onVerOriginal: (() => void) | null;
  /** «Enlaces de este mensaje»: a dónde llevan, sin abrirlos. */
  onEnlaces: (() => void) | null;
}): JSX.Element {
  // Se lee ANTES de abrir el menú: al mover el foco a él, el navegador puede soltarla.
  const [citado, setCitado] = useState('');
  const leer = (): void => setCitado(seleccion());
  return (
    <span class="contents" onPointerDownCapture={leer} onKeyDownCapture={leer}>
      <Dropdown
        label={t('reader.messageActions')}
        align="start"
        trigger={(props) => (
          <Button
            size="sm"
            variant="ghost"
            iconOnly
            aria-label={t('reader.messageActions')}
            title={t('reader.messageActions')}
            leadingIcon={<Icon name="ellipsis" size={16} />}
            {...props}
          />
        )}
      >
        {(cerrar) => (
          <>
            {/* Apagado sin nada seleccionado, y no escondido: así se sabe que existe. */}
            <MenuItem
              icon={<Glyph name="quote" />}
              disabled={!citado}
              onClick={() => onCitar(citado)}
            >
              {t('reader.quoteSelection')}
            </MenuItem>
            {onReenviarAdjunto ? (
              <MenuItem icon={<Glyph name="paperclip" />} onClick={onReenviarAdjunto}>
                {t('reader.forwardAttachment')}
              </MenuItem>
            ) : null}
            {onUsarComoNuevo ? (
              <MenuItem icon={<Glyph name="compose" />} onClick={onUsarComoNuevo}>
                {t('reader.useAsNew')}
              </MenuItem>
            ) : null}
            {onEnlaces ? (
              <MenuItem
                icon={<Icon name="link" size={16} />}
                onClick={() => {
                  cerrar();
                  onEnlaces();
                }}
              >
                {t('links.action')}
              </MenuItem>
            ) : null}
            {onVerOriginal ? (
              <MenuItem icon={<Icon name="code" size={16} />} onClick={onVerOriginal}>
                {t('reader.viewSource')}
              </MenuItem>
            ) : null}
          </>
        )}
      </Dropdown>
    </span>
  );
}
