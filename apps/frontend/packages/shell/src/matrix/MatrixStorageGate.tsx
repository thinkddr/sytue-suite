/* SPDX-License-Identifier: Apache-2.0 */
import type { ComponentChildren, JSX } from 'preact';
import type { MatrixStorageProduct } from '@sytue/config/matrix';
import { prefijoDeApp } from '@sytue/config/tokens';
import type { Locale } from '@sytue/i18n';
import { PqVaultGate } from './PqVaultGate.js';
import { SourceReleaseNotice } from './SourceReleaseNotice.js';

/**
 * Puerta compartida de almacenamiento cifrado para los productos de la suite.
 *
 * ADR 0086: las pantallas de producto usan la bóveda post-cuántica directa
 * (`PqVaultGate`, `age-MLKEM768-X25519-v1`) sin Synapse/Matrix. Desde el ADR 0091
 * ninguna app de la bóveda abre Matrix: esta puerta no tiene rama de Matrix, ni
 * diferida. La tenía para un llamador que pidiera `(client: SuiteMatrix)`, y ninguno lo
 * hacía; aun así cada app llevaba en su dist el trozo de matrix-js-sdk. Mail, que sigue
 * en Matrix hasta su prueba (ADR 0087), usa `MatrixSourceGate`; Rooms, su propia puerta.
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
  // La salida de «soltar la fuente» va fuera de la puerta: se ve aunque la
  // bóveda no abra, que es justo cuando hace falta.
  return (
    <>
      <SourceReleaseNotice
        actor={actor}
        tenant={tenant}
        locale={locale}
        product={product}
        basePath={basePath ?? prefijoDeApp(product === 'hub' ? 'one' : product) ?? '/'}
      />
      {/* Sus hijos nunca reciben la bóveda: la app se pinta ya y la bóveda se abre
          en segundo plano (ADR 0086, «La puerta no bloquea la app»). */}
      <PqVaultGate
        actor={actor}
        tenant={tenant}
        locale={locale}
        product={product}
        basePath={basePath}
        background
      >
        {children}
      </PqVaultGate>
    </>
  );
}
