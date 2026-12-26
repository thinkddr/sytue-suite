/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuánto espacio queda en una cuenta de ORGANIZACIÓN. Solo para mirar: la cuota es de la
 * organización entera, no de la persona, y ampliarla es cosa de su administración. Las
 * cuentas personales lo ven dentro de «Plan y almacenamiento».
 */
import type { JSX } from 'preact';
import { Button, Card } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { FilasCargando } from './FilasCargando.js';
import { MedidorDeCuota, useCuota } from './MedidorDeCuota.js';

export function AlmacenamientoCard({ t, locale }: { t: T; locale: string }): JSX.Element {
  const { cuota, error, releer } = useCuota();
  return (
    <Card id="almacenamiento">
      <div class="flex flex-col gap-4 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('storage.title')}</h2>
        {cuota ? (
          <>
            <MedidorDeCuota t={t} locale={locale} cuota={cuota} />
            <p class="text-text-muted text-xs">{t('storage.org_hint')}</p>
          </>
        ) : error ? (
          <div role="alert" class="flex items-center justify-between gap-3">
            <p class="text-danger-text text-sm">{t('storage.failed')}</p>
            <Button variant="ghost" onClick={() => void releer()}>
              {t('common.retry')}
            </Button>
          </div>
        ) : (
          <FilasCargando etiqueta={t('common.loading')} filas={1} />
        )}
      </div>
    </Card>
  );
}

export default AlmacenamientoCard;
