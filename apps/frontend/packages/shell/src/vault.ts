/* SPDX-License-Identifier: Apache-2.0 */
/**
 * `@sytue/shell/vault`: las puertas de las apps de la bóveda (ADR 0086) sin Matrix en
 * el JS inicial.
 *
 * `@sytue/shell/matrix` exporta además la puerta de dispositivos de Matrix, y con ella
 * matrix-js-sdk entero. Desde aquí solo `MatrixSourceGate` (Mail, hasta su prueba) baja
 * su rama de Matrix, y solo cuando la pinta (`matrix/matrix-lazy.tsx`);
 * `MatrixStorageGate` no tiene rama de Matrix (ADR 0091). Rooms, que vive en Matrix,
 * sigue con `@sytue/shell/matrix`.
 */
export {
  MatrixSourceGate,
  type MatrixSourceGateHost,
  type MatrixLegacyResolver,
} from './matrix/MatrixSourceGate.js';
export { MatrixStorageGate } from './matrix/MatrixStorageGate.js';
export type { MatrixGateHost, MatrixGateMessage } from './matrix/MatrixDeviceGate.js';
export { PqVaultGate, type PqVaultGateProps } from './matrix/PqVaultGate.js';
export { AvisoIACifrada } from './matrix/AvisoIACifrada.js';
export { SourceReleaseNotice } from './matrix/SourceReleaseNotice.js';
export { avisoDeFallo, avisoDeFusion } from './matrix/aviso-de-fusion.js';
export {
  FranjaDelDiario,
  FranjaDelDiarioDeDrive,
  avisosDelDiario,
  lineasDelDiario,
  textosDelDiario,
  useDiarioDeDrive,
  type LineasDelDiario,
  type TextosDeLosAvisos,
  type TextosDelDiario,
} from './matrix/FranjaDelDiario.js';
