/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El vídeo y el sonido que un documento lleva en sus páginas. Nada se pone solo ni se pide
 * a ninguna dirección: hay un botón en su sitio, y los bytes salen del documento al
 * pulsarlo. Lo que no es un vídeo o un sonido (Flash, 3D, cualquier otra cosa) solo se
 * puede guardar, y de lo que no va dentro del documento se dice eso.
 */
import { documentLocale } from '@sytue/i18n';
import { cx, formatBytes, Icon, useConfirm, useUltimo } from '@sytue/ui';
import type { CSSProperties } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import { rectEnSVG, type Multimedia, type Pagina } from './api';
import { BOTON_EN_PAGINA } from './cajaMovil';
import { descargarBlob } from '../lib/blob';
import { useNombreDePagina } from './rotulos';

type T = ReturnType<typeof docsT>;
/** Los bytes de uno, por su `id`. */
export type SacarMultimedia = (id: string) => Promise<Blob>;

/** Se intenta poner todo vídeo o sonido: el navegador sabe más que una lista de formatos. */
const sePone = (m: Multimedia): boolean => !m.fuera && (m.clase === 'video' || m.clase === 'audio');

export function MultimediaEnPagina(p: {
  pagina: Pagina;
  medios: Multimedia[];
  sacar: SacarMultimedia;
  t: T;
}) {
  return (
    <>
      {p.medios.map((m) => (
        <Medio key={m.id} {...p} medio={m} />
      ))}
    </>
  );
}

function Medio(p: { pagina: Pagina; medio: Multimedia; sacar: SacarMultimedia; t: T }) {
  const { medio, t } = p;
  const [abierto, setAbierto] = useState(false);
  const boton = useRef<HTMLButtonElement>(null);
  const volver = useRef(false);
  useEffect(() => {
    if (!abierto && volver.current) boton.current?.focus();
    volver.current = abierto;
  }, [abierto]);

  const c = rectEnSVG(p.pagina, medio.rect);
  const [x, ancho] = [c.x, c.ancho].map((v) => `${(v / p.pagina.ancho) * 100}%`);
  const [y, alto] = [c.y, c.alto].map((v) => `${(v / p.pagina.alto) * 100}%`);
  if (abierto) {
    // En su sitio, y si no cabe —el icono de un sonido mide un dedo—, a partir de él y sin
    // salirse de la página.
    const w = `max(${ancho}, min(18rem, 100%))`;
    const video = medio.clase === 'video' && !medio.fuera;
    return (
      <Reproductor
        {...p}
        onCerrar={() => setAbierto(false)}
        estilo={{
          left: `clamp(0px, ${x}, calc(100% - ${w}))`,
          width: w,
          ...(c.y > p.pagina.alto / 2 && !video
            ? { bottom: `calc(100% - ${y} - ${alto})` }
            : { top: y }),
          ...(video && { height: `max(${alto}, 12rem)` }),
        }}
      />
    );
  }
  const rotulo = t(sePone(medio) ? 'pdf.media.play' : 'pdf.media.about', {
    name: medio.texto ?? medio.nombre,
  });
  return (
    <button
      ref={boton}
      type="button"
      data-multimedia={medio.id}
      title={rotulo}
      aria-label={rotulo}
      onClick={() => setAbierto(true)}
      class="sytue-focus-ring hover:bg-accent/10 absolute z-10 grid min-h-7 min-w-7 -translate-x-1/2 -translate-y-1/2 place-items-center rounded-[2px] pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
      style={{
        left: `calc(${x} + ${ancho} / 2)`,
        top: `calc(${y} + ${alto} / 2)`,
        width: ancho,
        height: alto,
      }}
    >
      <span class="border-border bg-surface text-text grid h-7 w-7 place-items-center rounded-full border shadow">
        <Icon name={sePone(medio) ? 'play' : 'info'} size={14} />
      </span>
    </button>
  );
}

function Reproductor(p: {
  medio: Multimedia;
  sacar: SacarMultimedia;
  onCerrar: () => void;
  estilo: CSSProperties;
  t: T;
}) {
  const { medio, t } = p;
  const [url, setUrl] = useState('');
  const [aviso, setAviso] = useState(() =>
    medio.fuera
      ? t('pdf.media.outside', { name: medio.nombre })
      : sePone(medio)
        ? ''
        : t('pdf.media.onlySave'),
  );
  const caja = useRef<HTMLDivElement>(null);
  const bytes = useRef<Promise<Blob> | null>(null);
  const noSale = (): void => setAviso(t('pdf.attachments.failed', { name: medio.nombre }));
  const pedir = useUltimo(() => {
    bytes.current ??= p.sacar(medio.id);
    // Si falla, la próxima vez se vuelve a pedir.
    bytes.current.catch(() => (bytes.current = null));
    return bytes.current;
  });
  useEffect(() => {
    caja.current?.focus();
    if (!sePone(medio)) return;
    let suya = '';
    let cerrado = false;
    pedir.current().then(
      (b) => {
        if (cerrado) return;
        // Con el tipo que dicen sus bytes: el servicio lo manda todo como una descarga.
        suya = URL.createObjectURL(new Blob([b], { type: medio.tipo ?? '' }));
        setUrl(suya);
      },
      () => cerrado || noSale(),
    );
    return () => {
      cerrado = true;
      if (suya !== '') URL.revokeObjectURL(suya);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- se saca una vez, al abrirlo
  }, [medio.id]);

  const nombre = medio.texto ?? medio.nombre;
  const delMedio = {
    src: url,
    controls: true,
    autoPlay: true, // se acaba de pulsar «reproducir»
    'aria-label': nombre,
    onError: () => setAviso(t('pdf.media.notPlayable')),
    // El teclado pasa a sus controles, salvo que ya se haya ido a otro sitio.
    onLoadedMetadata: (e: Event) =>
      document.activeElement === caja.current && (e.currentTarget as HTMLElement).focus(),
  };
  return (
    // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- técnico: aislar el reproductor de la página
    <div
      ref={caja}
      role="group"
      aria-label={nombre}
      tabIndex={-1}
      data-reproductor={medio.id}
      data-opciones-en-pagina
      class="border-border bg-surface text-text absolute z-20 flex flex-col overflow-hidden rounded-lg border shadow-lg outline-none"
      // Un aviso no ocupa lo que el vídeo.
      style={aviso === '' ? p.estilo : { ...p.estilo, height: 'auto' }}
      onPointerDown={(e) => e.stopPropagation()}
      onKeyDown={(e) => {
        // Las teclas son del reproductor: el espacio y las flechas no pasan de página.
        e.stopPropagation();
        if (e.key === 'Escape') p.onCerrar();
      }}
    >
      <div class="flex shrink-0 items-center gap-1 p-1">
        <p class="m-0 min-w-0 flex-1 truncate px-1 text-xs font-medium" title={medio.nombre}>
          {medio.nombre}
        </p>
        {!medio.fuera && (
          <button
            type="button"
            class={BOTON_EN_PAGINA}
            onClick={() =>
              void pedir
                .current()
                .then((b) => descargarBlob(b, medio.nombre))
                .catch(noSale)
            }
          >
            {t('pdf.media.save')}
          </button>
        )}
        <button
          type="button"
          class={cx(BOTON_EN_PAGINA, 'grid place-items-center')}
          title={t('pdf.close')}
          aria-label={t('pdf.close')}
          onClick={p.onCerrar}
        >
          <Icon name="close" size={14} />
        </button>
      </div>
      {aviso !== '' || url === '' ? (
        <p class="text-text-muted m-0 px-2 pb-2 text-xs" role="status">
          {aviso || t('pdf.working')}
        </p>
      ) : medio.clase === 'video' ? (
        // eslint-disable-next-line jsx-a11y/media-has-caption -- es del documento, que no trae subtítulos aparte
        <video
          {...delMedio}
          class="min-h-0 w-full flex-1 bg-black object-contain -outline-offset-2"
        />
      ) : (
        // eslint-disable-next-line jsx-a11y/media-has-caption -- es del documento, que no trae subtítulos aparte
        <audio {...delMedio} class="w-full -outline-offset-2" />
      )}
    </div>
  );
}

/** Los de todo el documento, en el panel de adjuntos: para dar con ellos y guardarlos. */
export function ListaDeMultimedia(p: {
  medios: Multimedia[];
  sacar: SacarMultimedia;
  onIrA: (n: number) => void;
  /** Sin él no se quitan. */
  onQuitar?: ((m: Multimedia) => void) | undefined;
  t: T;
}) {
  const { t } = p;
  const pagina = useNombreDePagina();
  const [bajando, setBajando] = useState('');
  const [error, setError] = useState('');
  const { confirmar, dialogo } = useConfirm();
  if (p.medios.length === 0) return null;
  const guardar = (m: Multimedia): void => {
    setBajando(m.id);
    setError('');
    void p
      .sacar(m.id)
      .then((b) => descargarBlob(b, m.nombre))
      .catch(() => setError(t('pdf.attachments.failed', { name: m.nombre })))
      .finally(() => setBajando(''));
  };
  const quitar = (m: Multimedia): void =>
    void confirmar({
      titulo: t('pdf.attachments.remove.title'),
      mensaje: t('pdf.attachments.remove.confirm', { name: m.nombre }),
      confirmLabel: t('pdf.attachments.remove'),
      tone: 'danger',
    }).then((si) => si && p.onQuitar?.(m));
  const boton =
    'border-border text-text sytue-focus-ring text-2xs rounded-control border px-2 py-1 disabled:opacity-40';
  return (
    <section class="mt-3 flex flex-col gap-1.5">
      <h3 class="text-text-subtle text-2xs m-0 px-1 font-medium">{t('pdf.media.title')}</h3>
      {error !== '' && <p class="text-danger-text text-2xs m-0 px-1">{error}</p>}
      <ul class="m-0 flex list-none flex-col gap-1.5 p-0">
        {p.medios.map((m) => (
          <li key={m.id} class="border-border rounded-md border p-2">
            <p class="text-text truncate text-xs font-medium" title={m.nombre}>
              {m.nombre}
            </p>
            {m.texto && <p class="sytue-meta-dense truncate">{m.texto}</p>}
            <p class="sytue-meta-dense">
              {m.fuera
                ? t('pdf.media.outside', { name: m.nombre })
                : formatBytes(documentLocale(), m.tamano_bytes ?? 0) +
                  (m.tipo ? ` · ${m.tipo}` : '')}
            </p>
            <div class="mt-1.5 flex flex-wrap gap-1.5">
              <button type="button" onClick={() => p.onIrA(m.pagina + 1)} class={boton}>
                {t('pdf.link.internal', { n: pagina(m.pagina + 1) })}
              </button>
              {!m.fuera && (
                <button
                  type="button"
                  disabled={bajando !== ''}
                  onClick={() => guardar(m)}
                  class={boton}
                >
                  {bajando === m.id ? t('pdf.attachments.saving') : t('pdf.media.save')}
                </button>
              )}
              {p.onQuitar && !m.fijo && (
                <button type="button" onClick={() => quitar(m)} class={boton}>
                  {t('pdf.attachments.remove')}
                </button>
              )}
            </div>
          </li>
        ))}
      </ul>
      {dialogo}
    </section>
  );
}
