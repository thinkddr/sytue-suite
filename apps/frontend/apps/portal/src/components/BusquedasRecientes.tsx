/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las últimas búsquedas de esta persona en este navegador, bajo el buscador vacío. No salen
 * de aquí, se borran una a una o todas, y al cerrar sesión se van (`Shell`).
 */
import type { Locale } from '@sytue/i18n';
import { Icon, IconButton } from '@sytue/ui';
import { useEffect, useState } from 'preact/hooks';
import { useT } from '../i18n/index.js';
import { conBusqueda, guardarBusquedas, leerBusquedas } from '../lib/personal.js';
import { r } from '../lib/rutas.js';

export function BusquedasRecientes({
  locale,
  sujeto,
  org,
  hecha,
}: {
  locale: Locale;
  sujeto: string;
  org?: string | null | undefined;
  /** La que se acaba de hacer: se apunta y no se pinta la lista, que ahí van los resultados. */
  hecha?: string | undefined;
}) {
  const t = useT(locale);
  const [lista, setLista] = useState<string[]>([]);
  useEffect(() => {
    const antes = leerBusquedas({ sujeto, org });
    if (hecha) guardarBusquedas({ sujeto, org }, conBusqueda(antes, hecha));
    else setLista(antes);
  }, [sujeto, org, hecha]);

  function poner(nueva: string[]): void {
    setLista(nueva);
    guardarBusquedas({ sujeto, org }, nueva);
  }

  if (hecha || lista.length === 0) return null;
  return (
    <section aria-labelledby="busquedas-recientes" class="mt-8 max-w-xl">
      <div class="mb-2 flex items-center justify-between gap-3">
        <h2 id="busquedas-recientes" class="sytue-overline text-text-muted">
          {t('search.recent')}
        </h2>
        <button
          type="button"
          onClick={() => poner([])}
          class="text-primary-text sytue-focus-ring rounded-sm text-sm font-medium hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
        >
          {t('search.recentClear')}
        </button>
      </div>
      <ul class="divide-border border-border bg-surface divide-y overflow-hidden rounded-lg border">
        {lista.map((q) => (
          <li key={q} class="flex items-center pr-2 pointer-coarse:pr-0">
            <a
              href={r(`/buscar?${new URLSearchParams({ q })}`, org)}
              class="hover:bg-bg-subtle focus-visible:bg-bg-subtle text-text flex min-w-0 flex-1 items-center gap-3 px-4 py-2.5 text-sm transition-colors focus-visible:outline-none pointer-coarse:min-h-[max(44px,2.75rem)]"
            >
              <Icon name="clock" size={16} class="text-text-subtle shrink-0" />
              <span class="truncate" title={q}>
                {q}
              </span>
            </a>
            <IconButton
              label={t('search.recentRemove', { query: q })}
              onClick={() => poner(lista.filter((x) => x !== q))}
            >
              <Icon name="close" />
            </IconButton>
          </li>
        ))}
      </ul>
      <p class="text-text-muted mt-2 text-xs">{t('search.recentNote')}</p>
    </section>
  );
}
