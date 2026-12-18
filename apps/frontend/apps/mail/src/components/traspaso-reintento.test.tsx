/*
 * SPDX-License-Identifier: Apache-2.0
 *
 * El traspaso del correo de Matrix a la bóveda en la web (ADR 0087): la primera
 * apertura vacía y crea una bóveda nueva con la marca de traspaso; «Reintentar»
 * tras un fallo al preparar el correo abre ESA bóveda, sin vaciarla otra vez. Lo
 * que la primera ya hubiera reclamado del servidor (correo que llegó a la
 * entrada) se perdería. Es `puertaTraspasoVaciada` del nativo
 * (`apps/fyne/cifrado/aplicacion_correo.go`).
 * Ejecutar: `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { expect, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';
import { createTranslate } from '@sytue/i18n';
import { pqVaultProfile, type PqVault, type PqVaultOpenOptions } from '@sytue/offline/vault';
import { PqVaultGate } from '@sytue/shell/vault';
import { aperturasDelTraspaso } from '../client/privateMailVault.js';

if (typeof document === 'undefined') GlobalRegistrator.register();

const actor = '11111111-1111-4111-8111-111111111111';
const t = createTranslate('es');

async function hasta(cond: () => boolean): Promise<void> {
  for (let i = 0; i < 100; i++) {
    if (cond()) return;
    await new Promise((r) => setTimeout(r, 10));
  }
  throw new Error('tiempo agotado');
}

function bovedaFalsa(id: string): PqVault {
  let cerrada = false;
  return {
    scope: Object.freeze({ tenant: 'acme', subject: actor, product: 'mail' as const }),
    profile: pqVaultProfile,
    idOrigin: 'https://id.sytue.eu',
    vaultId: id,
    keyId: 'abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789',
    recipient: 'age1pq1prueba',
    get isClosed() {
      return cerrada;
    },
    close() {
      cerrada = true;
    },
    async closeAndDrain() {
      cerrada = true;
    },
  } as unknown as PqVault;
}

const boton = (texto: string): HTMLButtonElement | undefined =>
  [...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === texto);

// VISTO EN ROJO (2026-12-06): «expect(received).toEqual(expected) … - "abrir:traspaso",
// - "preparar:!pq_1", + "vaciar:traspaso", + "preparar:!pq_2"».
test('traspaso: «Reintentar» tras un fallo al preparar abre la bóveda nueva, no vacía otra', async () => {
  const pasos: string[] = [];
  const marca = (o: PqVaultOpenOptions) => (o.handover ? ':traspaso' : ':sin-marca');
  let creadas = 0;
  const aperturas = aperturasDelTraspaso(
    async (o) => {
      pasos.push('abrir' + marca(o));
      return bovedaFalsa('!pq_' + creadas);
    },
    async (o) => {
      creadas++;
      pasos.push('vaciar' + marca(o));
      return bovedaFalsa('!pq_' + creadas);
    },
  );
  let preparaciones = 0;
  const root = document.createElement('div');
  document.body.appendChild(root);
  try {
    await act(() => {
      render(
        <PqVaultGate
          autoSignIn={false}
          actor={actor}
          tenant="acme"
          locale="es"
          product="mail"
          sourceReleaser={null}
          {...aperturas}
          prepare={async (vault) => {
            preparaciones++;
            pasos.push('preparar:' + vault.vaultId);
            // La primera vez se corta a mitad (la red), cuando ya pudo reclamar correo.
            if (preparaciones === 1) throw new Error('red');
          }}
        >
          {(vault) => <p data-correo="true">{vault.vaultId}</p>}
        </PqVaultGate>,
        root,
      );
    });
    await hasta(() => boton(t('action.retry')) !== undefined);
    expect(pasos).toEqual(['vaciar:traspaso', 'preparar:!pq_1']);

    await act(() => {
      boton(t('action.retry'))!.click();
    });
    await hasta(() => root.querySelector('[data-correo]') !== null);
    // La misma bóveda, abierta con la marca: no se vació otra vez.
    expect(pasos).toEqual([
      'vaciar:traspaso',
      'preparar:!pq_1',
      'abrir:traspaso',
      'preparar:!pq_1',
    ]);
    expect(root.querySelector('[data-correo]')?.textContent).toBe('!pq_1');
  } finally {
    await act(() => {
      render(null, root);
    });
    root.remove();
  }
});
