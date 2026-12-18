/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Development benches only (`/dev/*` routes, a 404 in production): mounts the REAL
 * `MatrixStorageGate` of a product screen without a BFF session. The vault gate opens a
 * synthetic vault and the release notice asks no server, so the benches audit the screen
 * behind the gate (layout, keyboard, axe, scroll). The gate's own flow has its tests in
 * PqVaultGate.test.tsx and the browser fixtures of test/e2e.
 */
import type { ComponentChildren, JSX } from 'preact';
import { MatrixStorageFixtureContext } from './storage-fixture-context.js';

export function MatrixStorageFixture({ children }: { children: ComponentChildren }): JSX.Element {
  return (
    <MatrixStorageFixtureContext.Provider value={true}>
      {children}
    </MatrixStorageFixtureContext.Provider>
  );
}
