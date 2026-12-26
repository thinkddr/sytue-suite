/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánto espacio se lleva usado, en la portada: solo se mira. Si Drive no contesta o no
 * hay cuota que enseñar, no sale: es un dato de apoyo, no un aviso de avería.
 */
import { translate, type Locale } from '@sytue/i18n';
import { Card, formatBytes, Meter } from '@sytue/ui';
import { useEffect, useState } from 'preact/hooks';
import { useT } from '../i18n/index.js';

export function Almacenamiento({ locale, href }: { locale: Locale; href: string }) {
  const t = useT(locale);
  const [cuota, setCuota] = useState<{ usedBytes: number; limitBytes: number } | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    fetch('/api/almacenamiento', { credentials: 'include', signal: controller.signal })
      .then((res) => (res.ok ? res.json() : null))
      .then(setCuota)
      .catch(() => undefined);
    return () => controller.abort();
  }, []);
  if (!cuota || !(cuota.limitBytes > 0)) return null;
  return (
    <section aria-label={translate(locale, 'widgets.storage')} class="min-w-0">
      <Card>
        <a
          href={href}
          class="hover:bg-bg-subtle focus-visible:bg-bg-subtle sytue-focus-ring block rounded-[inherit] px-4 py-3 transition-colors"
        >
          <Meter
            value={cuota.usedBytes}
            max={cuota.limitBytes}
            label={translate(locale, 'widgets.storage')}
            valueText={t('storageUsed.of', {
              used: formatBytes(locale, cuota.usedBytes),
              total: formatBytes(locale, cuota.limitBytes),
            })}
          />
        </a>
      </Card>
    </section>
  );
}
