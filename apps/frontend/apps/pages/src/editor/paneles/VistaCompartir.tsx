/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La imagen que acompaña a la web al compartirla, su icono, y cómo se verá una página en un buscador
 * y en un mensaje. Las vistas usan lo mismo que escribe el exportador, así que no prometen de más.
 */

import { useState } from 'preact/hooks';
import type { JSX } from 'preact';
import type { ImagenRef, Pagina } from '@sytue/pages-render';
import { Button, Icon } from '@sytue/ui';
import { ruta } from '../../lib/rutas.js';
import { enIdioma, traductorDe, type ContextoEditor } from '../contexto';
import { GestorRecursos } from '../recursos/GestorRecursos';

/** La dirección de una imagen del diseño en el editor; `null` si no hay o ya no existe. */
export function urlDeImagen(
  ctx: Pick<ContextoEditor, 'siteId' | 'datosRender'>,
  imagen: ImagenRef | undefined,
): string | null {
  if (!imagen || 'placeholder' in imagen) return null;
  const clave = 'asset' in imagen ? `a:${imagen.asset}` : `l:${imagen.library}`;
  const dato = ctx.datosRender.images[clave];
  return dato
    ? ruta(`/api/sites/${encodeURIComponent(ctx.siteId)}/files/${encodeURIComponent(dato.file)}`)
    : null;
}

interface CampoImagenProps {
  ctx: ContextoEditor;
  etiqueta: string;
  ayuda?: string;
  valor: ImagenRef | undefined;
  /** Sin `opcional` no se puede quitar, solo cambiar (la imagen de un bloque). */
  opcional?: boolean;
  onCambiar: (imagen: ImagenRef | undefined) => void;
}

/** Elegir, cambiar o quitar una imagen, con su miniatura. */
export function CampoImagen({
  ctx,
  etiqueta,
  ayuda,
  valor,
  opcional = false,
  onCambiar,
}: CampoImagenProps): JSX.Element {
  const t = traductorDe(ctx.locale);
  const [eligiendo, setEligiendo] = useState(false);
  const src = urlDeImagen(ctx, valor);
  return (
    <div role="group" aria-label={etiqueta} class="flex flex-col gap-1.5">
      <span class="text-text-muted text-xs">{etiqueta}</span>
      <div class="flex items-center gap-2">
        <span class="border-border bg-bg-subtle flex h-12 w-16 shrink-0 items-center justify-center overflow-hidden rounded border">
          {src ? (
            <img src={src} alt="" class="h-full w-full object-cover" />
          ) : (
            <Icon name="image" size={18} />
          )}
        </span>
        <span class="flex flex-wrap gap-1">
          <Button size="sm" variant="secondary" onClick={() => setEligiendo(true)}>
            {t('editor.files.choose_image')}
          </Button>
          {opcional && valor ? (
            <Button size="sm" variant="ghost" onClick={() => onCambiar(undefined)}>
              {t('store.shipping_remove')}
            </Button>
          ) : null}
        </span>
      </div>
      {ayuda ? <p class="text-text-muted text-xs">{ayuda}</p> : null}
      {eligiendo ? (
        <GestorRecursos
          siteId={ctx.siteId}
          locale={ctx.locale}
          tipo="imagen"
          onCambio={ctx.recargarRecursos}
          onCerrar={() => setEligiendo(false)}
          onElegir={(r) => {
            setEligiendo(false);
            onCambiar(r);
          }}
        />
      ) : null}
    </div>
  );
}

/** Cómo se verá la página en un buscador y al pegar su enlace en un mensaje. */
export function VistaCompartir({
  ctx,
  pagina,
}: {
  ctx: ContextoEditor;
  pagina: Pagina;
}): JSX.Element {
  const t = traductorDe(ctx.locale);
  const { ir, datosRender } = ctx;
  const sitio = enIdioma(ir.seo.site_name, ctx);
  const titulo = enIdioma(pagina.title, ctx) || t('store.product_unnamed');
  const descripcion = enIdioma(pagina.description, ctx);
  const direccion = [datosRender.site.canonical_host, enIdioma(pagina.slug, ctx)]
    .filter(Boolean)
    .join('/');
  const imagen = urlDeImagen(ctx, pagina.og_image ?? ir.seo.og_image);
  const icono = urlDeImagen(ctx, ir.seo.favicon);
  return (
    <div class="flex flex-col gap-3">
      <figure class="flex flex-col gap-1">
        <figcaption class="text-text-muted text-xs">{t('editor.share.search')}</figcaption>
        <div class="border-border bg-surface rounded-lg border p-3">
          <p class="text-text-muted flex items-center gap-1.5 text-xs">
            {icono ? (
              <img src={icono} alt="" class="h-4 w-4 rounded-sm" />
            ) : (
              <Icon name="globe" size={14} />
            )}
            <span class="truncate">{direccion}</span>
          </p>
          <p class="text-primary-text line-clamp-2 text-sm font-medium">{titulo}</p>
          <p class="text-text-muted line-clamp-2 text-xs">
            {descripcion || t('seo.description_missing')}
          </p>
        </div>
      </figure>
      <figure class="flex flex-col gap-1">
        <figcaption class="text-text-muted text-xs">{t('editor.share.message')}</figcaption>
        <div class="border-border bg-surface overflow-hidden rounded-lg border">
          {imagen ? <img src={imagen} alt="" class="aspect-[1.91/1] w-full object-cover" /> : null}
          <div class="p-3">
            <p class="text-text-muted truncate text-xs">{sitio}</p>
            <p class="text-text line-clamp-2 text-sm font-medium">{titulo}</p>
            {descripcion ? <p class="text-text-muted line-clamp-2 text-xs">{descripcion}</p> : null}
          </div>
        </div>
      </figure>
      <p class="text-text-muted text-xs">{t('editor.share.approx')}</p>
    </div>
  );
}
