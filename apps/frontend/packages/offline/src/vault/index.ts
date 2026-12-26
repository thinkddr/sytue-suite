/* SPDX-License-Identifier: Apache-2.0 */
export {
  PqVault,
  PqVaultError,
  pqVaultUnavailable,
  PqVaultDisabledError,
  fetchPqVaultBootstrap,
  parsePqVaultExpect,
  readPqVaultCopy,
  cancelPqVaultCopy,
  type PqVaultBootstrap,
  type PqVaultCopyMarker,
  type PqVaultCopyOptions,
  type PqVaultExpect,
  type PqVaultRelease,
  type PqVaultBridgePort,
  type PqVaultOpenOptions,
  type PqVaultReason,
  type PqVaultStateResponse,
} from './pq-vault.js';
export {
  falloAjenoALoGuardado,
  fusionEnCurso,
  motivoDeRetencion,
  rechazoDelServidor,
  vaciarArreglaDrive,
  vaultFailureCode,
} from './failure-code.js';
export {
  pqVaultProfile,
  bridgeHandoffKey,
  takeHandoff,
  takeUnlockSkip,
  unwrapVaultInBridge,
  wrapVaultInBridge,
  type PqVaultSecret,
  type PqVaultWrapper,
} from '../matrix/unlock-bridge.js';
