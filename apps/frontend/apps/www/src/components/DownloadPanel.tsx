/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DownloadPanel — descarga de las apps nativas. Destaca la plataforma detectada
 * y deja el resto a un clic: la detección solo REORDENA, nunca esconde, así que
 * un user agent raro no deja a nadie sin su binario.
 *
 * Lo único que esta isla necesita del navegador es el user agent. Los textos y
 * los enlaces llegan ya resueltos desde la página (`downloads.astro`): si la isla
 * importara el catálogo, los 26 idiomas enteros acabarían en el bundle.
 */
import { useEffect, useState } from 'preact/hooks';
import { Button, Card, CardBody } from '@sytue/ui';
import { detectPlatform, type PlatformId } from '../lib/downloads';

/** Enlace secundario dentro de una tarjeta (p. ej. ARM64 en Ubuntu/Linux). */
export interface DownloadExtra {
  label: string;
  href: string;
  /** Nombre accesible único para distinguir enlaces con distinto destino (WCAG 4.1.2). */
  ariaLabel: string;
}

/** Una tarjeta de descarga, con todo su texto ya traducido. */
export interface DownloadCard {
  id: PlatformId;
  /** Plataforma (macOS, Windows, Ubuntu / Debian, Linux…): marca, no se traduce. */
  label: string;
  /** Requisito mínimo del sistema. */
  requirement: string;
  /** Texto del botón: descargar, ver en la tienda o «próximamente». */
  cta: string;
  /** Nombre accesible único del control principal (contiene el texto visible). */
  ariaLabel: string;
  /** Vacío = el binario o ficha aún no existe: el botón se muestra desactivado. */
  href: string;
  /** True para binarios directos (añade el atributo HTML `download`). */
  direct?: boolean;
  /** Descargas alternativas de la misma plataforma (p. ej. ARM64). */
  extras?: readonly DownloadExtra[];
}

export interface DownloadPanelProps {
  desktop: DownloadCard[];
  mobile: DownloadCard[];
  /** Textos del panel (secciones, APK y sistema detectado), ya traducidos. */
  labels: {
    desktopTitle: string;
    desktopBody: string;
    mobileTitle: string;
    mobileBody: string;
    selfhostTitle: string;
    selfhostBody: string;
    yourSystem: string;
  };
}

function TargetCard({
  card,
  featured,
  featuredLabel,
}: {
  card: DownloadCard;
  featured: boolean;
  featuredLabel: string;
}) {
  const extras = (card.extras ?? []).filter((e) => Boolean(e.href));
  return (
    <article class="h-full">
      <Card class={featured ? 'border-border-strong h-full' : 'h-full'}>
        <CardBody class="flex h-full flex-col gap-3">
          <div class="flex items-baseline justify-between gap-2">
            <h3 class="text-text font-semibold">{card.label}</h3>
            {featured ? (
              <span class="text-primary-text text-xs font-semibold">{featuredLabel}</span>
            ) : null}
          </div>
          <p class="text-text-muted text-sm">{card.requirement}</p>
          <div class="mt-auto flex flex-col gap-2 pt-1">
            {card.href ? (
              <Button
                href={card.href}
                {...(card.direct ? { download: true } : {})}
                data-platform={card.id}
                aria-label={card.ariaLabel}
                variant={featured ? 'primary' : 'secondary'}
                fullWidth
              >
                {card.cta}
              </Button>
            ) : (
              <Button variant="secondary" fullWidth disabled>
                {card.cta}
              </Button>
            )}
            {extras.length > 0 ? (
              <div class="flex flex-wrap gap-x-3 gap-y-1">
                {extras.map((extra) => (
                  <a
                    key={extra.href}
                    href={extra.href}
                    {...(card.direct ? { download: true } : {})}
                    aria-label={extra.ariaLabel}
                    class="text-primary-text sytue-focus-ring inline-flex min-h-[24px] items-center rounded text-xs font-medium hover:underline"
                  >
                    {extra.label}
                  </a>
                ))}
              </div>
            ) : null}
          </div>
        </CardBody>
      </Card>
    </article>
  );
}

export default function DownloadPanel({ desktop, mobile, labels }: DownloadPanelProps) {
  const [current, setCurrent] = useState<PlatformId | null>(null);

  // En SSR no hay user agent: se detecta al hidratar y ninguna tarjeta nace
  // destacada, de modo que el HTML servido ya es completo y navegable sin JS.
  useEffect(() => setCurrent(detectPlatform(navigator.userAgent, navigator.maxTouchPoints)), []);

  const byCurrentFirst = (list: DownloadCard[]) =>
    [...list].sort((a, b) => Number(b.id === current) - Number(a.id === current));

  const render = (card: DownloadCard) => (
    <TargetCard
      key={card.id}
      card={card}
      featured={card.id === current}
      featuredLabel={labels.yourSystem}
    />
  );

  return (
    <div class="flex flex-col gap-12">
      <section aria-labelledby="desktop">
        <h2 id="desktop" class="sytue-h3 text-text text-balance">
          {labels.desktopTitle}
        </h2>
        <p class="text-text-muted mt-2 text-base text-pretty">{labels.desktopBody}</p>
        <div class="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {byCurrentFirst(desktop).map(render)}
        </div>
      </section>

      <section aria-labelledby="mobile">
        <h2 id="mobile" class="sytue-h3 text-text text-balance">
          {labels.mobileTitle}
        </h2>
        <p class="text-text-muted mt-2 text-base text-pretty">{labels.mobileBody}</p>
        <div class="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2">
          {byCurrentFirst(mobile).map(render)}
        </div>
      </section>

      <section aria-labelledby="selfhost" class="border-border border-t pt-8">
        <h2 id="selfhost" class="sytue-h3 text-text text-balance">
          {labels.selfhostTitle}
        </h2>
        <p class="text-text-muted mt-2 text-base text-pretty">{labels.selfhostBody}</p>
      </section>
    </div>
  );
}
