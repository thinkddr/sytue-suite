/* SPDX-License-Identifier: Apache-2.0 */
/**
 * La fusión en curso CON LA APP YA ABIERTA.
 *
 * Mientras una fusión tiene cerrada la organización, services/drive contesta el 503
 * `private_storage_admission_closed` a cualquier escritura en la bóveda: subir, crear
 * una carpeta, renombrar, mover, borrar, guardar un borrador o un adjunto en Drive. La
 * puerta (`PqVaultGate`) ya lo decía al abrir; con la app montada, cada operación lo
 * enseñaba como su fallo propio y en rojo («No se ha podido subir»), cuando no ha
 * fallado nada y basta con esperar.
 *
 * Aquí está lo que dicen todas: el mismo texto de la puerta (`vault.releaseMerging`),
 * sin tono de error (`info`, como `SourceReleaseNotice`), sin «Vaciar» (la fusión no es
 * de lo guardado) y sin repetir nada solo: lo vuelve a intentar la persona cuando
 * acabe. Quién es una fusión lo decide `fusionEnCurso` (`@sytue/offline/vault`), la
 * misma pieza de la puerta, venga el 503 de la bóveda, del cliente HTTP o del núcleo.
 * Es la `vacioDeFallo` de la app nativa (apps/fyne/cifrado/codigo_fallo.go).
 */
import { translate, type Locale } from '@sytue/i18n';
import { fusionEnCurso } from '@sytue/offline/vault';
import type { ToastInput } from '@sytue/ui';

/** El aviso de una fusión en curso: el texto de la puerta, sin tono de error. */
export function avisoDeFusion(locale: Locale): ToastInput {
  return { tone: 'info', title: translate(locale, 'vault.releaseMerging') };
}

/**
 * Lo que se avisa cuando falla una escritura en la bóveda con la app abierta: si es
 * la valla de una fusión, `avisoDeFusion`; si no, el aviso `propio` de quien llama,
 * tal cual. Lo que la persona estaba haciendo no lo toca: eso es de cada pantalla.
 *
 * `detalle` va debajo del aviso de la fusión cuando quedó algo a medias que hay que
 * contar: un lote en que una parte se hizo antes de que empezara («Se enviaron 2
 * elementos a la papelera») o un «Deshacer» que no pudo deshacer («siguen en la
 * papelera»). Sin él, el aviso solo decía la fusión y se perdía qué había pasado.
 */
export function avisoDeFallo(
  error: unknown,
  locale: Locale,
  propio: ToastInput,
  detalle?: string,
): ToastInput {
  if (!fusionEnCurso(error)) return propio;
  return detalle ? { ...avisoDeFusion(locale), description: detalle } : avisoDeFusion(locale);
}
