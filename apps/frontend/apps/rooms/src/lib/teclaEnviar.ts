/* SPDX-License-Identifier: Apache-2.0 */
/**
 * Con qué tecla se envía. Por defecto Intro; quien escribe mensajes de varias líneas puede
 * pedir Ctrl/⌘+Intro, y entonces Intro parte la línea. Es de este navegador.
 *
 * Gemelo en Fyne: `EnviaLaTecla` (teclaenviar.go), con los mismos casos
 * (testdata/compartido.json).
 */
export const CLAVE_CTRL_INTRO = 'enviar-con-ctrl-intro';

export interface TeclaIntro {
  key: string;
  shiftKey: boolean;
  ctrlKey: boolean;
  metaKey: boolean;
}

export function enviaLaTecla(e: TeclaIntro, conCtrl: boolean): boolean {
  if (e.key !== 'Enter' || e.shiftKey) return false;
  return !conCtrl || e.ctrlKey || e.metaKey;
}
