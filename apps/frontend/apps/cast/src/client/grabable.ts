/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */

/** Si este navegador sabe grabar cámara o pantalla. Se mira al pulsar, no al servir. */
export const puedeGrabar = (): boolean =>
  typeof MediaRecorder === 'function' &&
  typeof navigator !== 'undefined' &&
  // Sin HTTPS no hay `mediaDevices`.
  'mediaDevices' in navigator;
