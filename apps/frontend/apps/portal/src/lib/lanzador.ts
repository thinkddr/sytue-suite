/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué apps y qué altas ofrece el portal a esta persona. Lo usan la galería y ⌘K, que
 * tienen que decir lo mismo: una app que la instalación no levanta no sale en ninguno, y
 * una sustituida abre la aplicación que ha elegido la organización.
 */
import { appUrl, esSoloDeOrganizaciones, type ProductKey } from '@sytue/config';
import { createTranslate, type Locale } from '@sytue/i18n';
import { appsPresentables, CLAVE_ADMIN, hrefDe, suiteApps, type SuiteApp } from '@sytue/ui';

/** Quién sirve cada producto en esta organización; lo que no está lo sirve Sytue. */
export type Sustitutas = Partial<Record<string, { name: string; href: string }>>;

export interface QuienMira {
  locale: Locale;
  desplegadas: string[] | undefined;
  sustitutas: Sustitutas;
  puedeAdmin: boolean;
  cuentaPersonal: boolean;
  org: string | null | undefined;
}

export type AppDelLanzador = SuiteApp & { description: string; disabled: boolean };

/**
 * El catálogo entero menos el propio Hub —es donde ya estás—, derivado y no copiado: una
 * lista a mano dejó a Notepads fuera de la primera pantalla durante versiones. Sytue Admin
 * sale solo si el SERVIDOR dice que esta persona puede entrar.
 *
 * Las sustituidas llevan el nombre de su aplicación en la descripción: quien pulsa «Hojas
 * de cálculo» debe saber ANTES del clic que sale a otro producto.
 */
export function appsDelLanzador(q: QuienMira): AppDelLanzador[] {
  const tc = createTranslate(q.locale);
  return appsPresentables(suiteApps, q.desplegadas)
    .filter((a) => a.key !== 'one' && (a.key !== CLAVE_ADMIN || q.puedeAdmin))
    .map((app) => {
      const description = tc(`app.${app.key}.description`);
      const sub = q.sustitutas[app.key];
      const disabled = q.cuentaPersonal && esSoloDeOrganizaciones(app.key);
      // La sustituida manda —es otra aplicación y ahí no hay org de Sytue—; la nativa sale
      // con la org y aterriza sin el 302 (ADR 0056).
      return sub
        ? { ...app, href: sub.href, description: `${description} · ${sub.name}`, disabled }
        : { ...app, href: hrefDe(app.key, q.org), description, disabled };
    });
}

/**
 * Las altas que la suite sabe abrir desde fuera. La ruta solo ABRE el formulario
 * (`?action=create`): quien crea o envía es la persona, dentro de la app.
 */
export const ALTAS = [
  // Un `/compose` literal no es una ruta de Mail: `MailApp` lee la acción en la raíz.
  { clave: 'quick.compose', app: 'mail', ruta: '/?action=compose' },
  // La página está en `/events/new` y solo abre el formulario con la acción.
  { clave: 'quick.newEvent', app: 'calendar', ruta: '/events/new?action=create' },
  { clave: 'quick.newContact', app: 'contacts', ruta: '/?action=create' },
  { clave: 'quick.newNote', app: 'notes', ruta: '/?action=create' },
  { clave: 'quick.newChannel', app: 'rooms', ruta: '/?action=create' },
] as const satisfies readonly { clave: string; app: ProductKey; ruta: string }[];

export type ClaveDeAlta = (typeof ALTAS)[number]['clave'];

/**
 * Las altas que de verdad abren el formulario para esta persona: la app está desplegada,
 * no desactivada y la sirve Sytue. A una sustituida no se le puede pegar la ruta.
 */
export function altasDe(
  apps: readonly AppDelLanzador[],
  q: Pick<QuienMira, 'sustitutas' | 'org'>,
): { clave: ClaveDeAlta; app: ProductKey; href: string }[] {
  const sirven = new Set(apps.filter((a) => !a.disabled).map((a) => a.key));
  return ALTAS.filter((x) => sirven.has(x.app) && !q.sustitutas[x.app]).map((x) => ({
    clave: x.clave,
    app: x.app,
    href: appUrl(x.app, x.ruta, q.org ?? undefined),
  }));
}
