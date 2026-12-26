/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ha ido publicando de un sitio: volver a poner en línea una publicación anterior y retirar
 * la web. Las dos cambian lo que ve cualquiera en internet sin tocar el borrador, así que son de quien
 * administra y se confirman diciendo qué se verá y en qué dirección.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Badge, Button, ConfirmDialog, EmptyState, Skeleton } from '@sytue/ui';
import { formatDateTime, type Locale } from '@sytue/i18n';
import type { ClaveMensaje } from '../i18n/index.js';
import { useCarga } from '../lib/carga.js';
import { leerFallo } from '../lib/ficha.js';
import { ruta } from '../lib/rutas.js';
import { Aviso, Seccion } from './FichaUI.js';

type T = (k: ClaveMensaje, params?: Record<string, string | number>) => string;

interface Publicacion {
  id: string;
  number: number;
  current: boolean;
  created_at: string;
}

/** Solo lo publicado de verdad: las vistas previas caducan y no son un sitio al que volver. */
function leerPublicaciones(json: unknown): Publicacion[] | null {
  if (!Array.isArray(json)) return null;
  return (json as (Publicacion & { kind: string })[]).filter(
    (p) => p.kind === 'live' && typeof p.number === 'number',
  );
}

/** Lanza una acción sin cuerpo; `null` si ha ido bien, o el estado y el código del fallo. */
async function pedir(url: string): Promise<{ status: number; code: string } | null> {
  try {
    const res = await fetch(ruta(url), { method: 'POST' });
    return res.ok ? null : await leerFallo(res);
  } catch {
    return { status: 0, code: '' };
  }
}

interface Props {
  siteId: string;
  /** La publicación en línea; `null` si la web no está publicada. */
  enLinea: number | null;
  /** Dirección pública, o `null` si no se ha podido consultar. */
  direccion: string | null;
  locale: Locale;
  t: T;
  administra: boolean;
  onCambio: () => void;
}

export function Publicaciones({
  siteId,
  enLinea,
  direccion,
  locale,
  t,
  administra,
  onCambio,
}: Props): JSX.Element {
  const { estado, datos, cargar } = useCarga(
    `/api/sites/${siteId}/publications`,
    leerPublicaciones,
  );
  const [elegida, setElegida] = useState<Publicacion | null>(null);
  const [ocupado, setOcupado] = useState(false);
  const [aviso, setAviso] = useState<{ tono: 'exito' | 'error'; texto: string } | null>(null);

  // Al publicar en la tarjeta de arriba, la lista tiene que enseñar la publicación nueva.
  const vistaRef = useRef(enLinea);
  useEffect(() => {
    if (vistaRef.current === enLinea) return;
    vistaRef.current = enLinea;
    void cargar(true);
  }, [enLinea, cargar]);

  const volver = async () => {
    if (!elegida) return;
    setOcupado(true);
    setAviso(null);
    const fallo = await pedir(`/api/sites/${siteId}/publications/${elegida.number}/rollback`);
    setOcupado(false);
    setElegida(null);
    if (fallo) {
      setAviso({
        tono: 'error',
        texto: t(fallo.status === 403 ? 'publish.err_forbidden' : 'releases.error'),
      });
      return;
    }
    setAviso({ tono: 'exito', texto: t('releases.done', { numero: elegida.number }) });
    onCambio();
  };

  return (
    <Seccion titulo={t('releases.title')} descripcion={t('releases.intro')}>
      {aviso ? (
        <Aviso tono={aviso.tono} class="mb-4">
          {aviso.texto}
        </Aviso>
      ) : null}
      {estado === 'cargando' ? (
        <div class="space-y-3" aria-busy="true" aria-label={t('versions.loading')}>
          <Skeleton height="3rem" class="rounded-lg" />
          <Skeleton height="3rem" class="rounded-lg" />
        </div>
      ) : estado === 'error' || !datos ? (
        <EmptyState
          compact
          headingLevel={3}
          tone="error"
          title={t('releases.load_error')}
          action={
            <Button
              size="sm"
              variant="secondary"
              onClick={() => {
                void cargar();
              }}
            >
              {t('sites.retry')}
            </Button>
          }
        />
      ) : datos.length === 0 ? (
        <EmptyState compact headingLevel={3} title={t('releases.empty')} />
      ) : (
        <ul class="divide-border divide-y">
          {datos.map((p) => (
            <li key={p.id} class="flex items-center gap-3 py-3">
              <div class="min-w-0 flex-1">
                <p class="text-text flex flex-wrap items-center gap-2 font-semibold">
                  {t('releases.number', { numero: p.number })}
                  {p.number === enLinea ? <Badge tone="success">{t('releases.live')}</Badge> : null}
                </p>
                <p class="text-text-muted mt-0.5 text-xs">{formatDateTime(locale, p.created_at)}</p>
              </div>
              {administra && p.number !== enLinea ? (
                <Button
                  size="sm"
                  variant="secondary"
                  class="shrink-0"
                  // Sin saber en qué dirección se vería, no se puede confirmar a ciegas.
                  disabled={direccion === null}
                  aria-label={t('releases.restore_named', { numero: p.number })}
                  onClick={() => setElegida(p)}
                >
                  {t('releases.restore')}
                </Button>
              ) : null}
            </li>
          ))}
        </ul>
      )}
      <ConfirmDialog
        open={elegida !== null}
        onClose={() => {
          if (!ocupado) setElegida(null);
        }}
        onConfirm={() => {
          void volver();
        }}
        title={t('releases.confirm_title', { numero: elegida?.number ?? 0 })}
        confirmLabel={t('releases.restore')}
        busy={ocupado}
      >
        <div class="text-text space-y-2 text-sm">
          <p class="break-words">
            {t('releases.confirm', {
              direccion: direccion ? new URL(direccion).host : '',
              fecha: elegida ? formatDateTime(locale, elegida.created_at) : '',
            })}
          </p>
          <p>{t('releases.confirm_extra')}</p>
        </div>
      </ConfirmDialog>
    </Seccion>
  );
}

/** «Retirar la web», para la zona de peligro de los ajustes. Solo se ofrece si está publicada. */
export function RetirarWeb({
  siteId,
  publicada,
  direccion,
  t,
  onCambio,
}: Pick<Props, 'siteId' | 'direccion' | 't' | 'onCambio'> & {
  publicada: boolean;
}): JSX.Element | null {
  const [abierto, setAbierto] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const [error, setError] = useState<ClaveMensaje | null>(null);
  const [hecho, setHecho] = useState(false);

  const retirar = async () => {
    setOcupado(true);
    setError(null);
    const fallo = await pedir(`/api/sites/${siteId}/unpublish`);
    setOcupado(false);
    if (fallo) {
      // El servicio la da por retirada pero no ha podido avisar a quien la sirve: repetir lo arregla.
      setError(
        fallo.code === 'host_map_unavailable'
          ? 'settings.unpublish_pending'
          : fallo.status === 403
            ? 'settings.admin_only'
            : 'settings.unpublish_error',
      );
      return;
    }
    setAbierto(false);
    setHecho(true);
    onCambio();
  };

  if (!publicada) {
    return hecho ? (
      <Aviso tono="exito" class="mt-4">
        {t('settings.unpublished')}
      </Aviso>
    ) : null;
  }

  return (
    <div class="border-border mt-4 border-b pb-6">
      <p class="text-text-muted text-sm">{t('settings.unpublish_desc')}</p>
      <Button
        class="mt-4"
        variant="secondary"
        disabled={direccion === null}
        onClick={() => {
          setError(null);
          setAbierto(true);
        }}
      >
        {t('settings.unpublish')}
      </Button>
      <ConfirmDialog
        open={abierto}
        onClose={() => {
          if (!ocupado) setAbierto(false);
        }}
        onConfirm={() => {
          void retirar();
        }}
        title={t('settings.unpublish')}
        confirmLabel={t('settings.unpublish')}
        tone="danger"
        busy={ocupado}
      >
        <div class="text-text space-y-3 text-sm">
          <p class="break-words">
            {t('settings.unpublish_confirm', {
              direccion: direccion ? new URL(direccion).host : '',
            })}
          </p>
          {error ? <Aviso tono="error">{t(error)}</Aviso> : null}
        </div>
      </ConfirmDialog>
    </div>
  );
}
