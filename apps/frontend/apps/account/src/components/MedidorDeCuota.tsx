/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El espacio usado, como lo cuenta Drive: el medidor y lo que añade el almacenamiento
 * conectado. Lo pintan «Plan y almacenamiento» (cuentas personales) y «Almacenamiento»
 * (cuentas de una organización), con la misma lectura.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Meter, formatBytes } from '@sytue/ui';
import {
  driveQuotaFromResponse,
  hasCompleteExternalCapacity,
  type DriveQuota,
  type DriveQuotaResponse,
} from '@sytue/api-clients/drive';
import type { Locale } from '@sytue/i18n';
import { appDomains } from '@sytue/config';
import { getAccessToken } from '@sytue/auth/client';
import type { T } from '../i18n/index.js';

/** La cuota de Drive, con el access token de la isla como el resto de llamadas a los servicios. */
export function useCuota(): {
  cuota: DriveQuota | null;
  error: boolean;
  releer: () => Promise<void>;
} {
  const [cuota, setCuota] = useState<DriveQuota | null>(null);
  const [error, setError] = useState(false);
  const releer = useCallback(async (): Promise<void> => {
    setError(false);
    try {
      const res = await fetch(`${appDomains.drive}/api/v1/quota`, {
        headers: { authorization: `Bearer ${await getAccessToken()}` },
      });
      if (!res.ok) throw new Error(String(res.status));
      setCuota(driveQuotaFromResponse((await res.json()) as DriveQuotaResponse));
    } catch {
      setError(true);
    }
  }, []);
  useEffect(() => void releer(), [releer]);
  return { cuota, error, releer };
}

export function MedidorDeCuota({
  t,
  locale,
  cuota,
}: {
  t: T;
  locale: string;
  cuota: DriveQuota;
}): JSX.Element {
  const bytes = (n: number): string => formatBytes(locale as Locale, n);
  const externa = cuota.externalCapacity;
  return (
    <div>
      <Meter
        value={cuota.usedBytes}
        max={cuota.limitBytes}
        label={t('plan.storage')}
        valueText={`${bytes(cuota.usedBytes)} / ${bytes(cuota.limitBytes)}`}
      />
      {cuota.externalStorage ? (
        <div class="text-text-muted mt-2 space-y-1 text-sm">
          <p>{t('plan.externalNote')}</p>
          <p>
            {hasCompleteExternalCapacity(externa)
              ? t('plan.externalCapacity', { capacity: bytes(externa.totalBytes) })
              : t('plan.externalUnknown')}
          </p>
          {hasCompleteExternalCapacity(externa) && externa.partial ? (
            <p>{t('plan.externalUnknown')}</p>
          ) : null}
          <p>
            {t('plan.baseUsage', {
              used: bytes(cuota.baseUsedBytes),
              total: bytes(cuota.baseLimitBytes),
            })}
          </p>
        </div>
      ) : null}
    </div>
  );
}
