/* SPDX-License-Identifier: Apache-2.0 */
import type { ComponentChildren, JSX } from 'preact';
import type { MatrixStorageProduct } from '@sytue/config/matrix';
import { prefijoDeApp } from '@sytue/config/tokens';
import type { Locale } from '@sytue/i18n';
import { SourceReleaseNotice } from './SourceReleaseNotice.js';

/**
 * Puerta compartida de almacenamiento para las doce apps sin bóveda propia
 * (Hub/Portal, Calendar, Notes, CertiPDF, Docus, Calcus, Diapos, Contacts, Photos,
 * Bases, Cast, ERP).
 *
 * ADR 0091 y ADR 0095: ninguna de estas apps abre Matrix ni abre una bóveda
 * post-cuántica por su cuenta al cargar. Solo comprueba por REST si una cuenta
 * heredada dejó su fuente del servidor congelada (`SourceReleaseNotice`) para
 * ofrecer soltarla, sin cargar `PqVaultGate`, `pqc-wasm`, `matrix-js-sdk` ni el
 * iframe del puente de Sytue ID. Solo Drive y Mail montan `PqVaultGate`, y las
 * consumidoras (Photos, la ofimática y Mail) abren bajo demanda la bóveda
 * compartida de Drive.
 */
export function MatrixStorageGate({
  actor,
  tenant,
  locale,
  product,
  basePath,
  children,
}: {
  actor: string;
  tenant?: string | undefined;
  locale: Locale;
  product: MatrixStorageProduct;
  basePath?: string | undefined;
  children: ComponentChildren;
}): JSX.Element {
  return (
    <>
      <SourceReleaseNotice
        actor={actor}
        tenant={tenant}
        locale={locale}
        product={product}
        basePath={basePath ?? prefijoDeApp(product === 'hub' ? 'one' : product) ?? '/'}
      />
      {children}
    </>
  );
}
