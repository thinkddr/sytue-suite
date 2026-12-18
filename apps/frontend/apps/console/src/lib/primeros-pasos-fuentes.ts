/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LAS FUENTES DE LA GUÍA DE PRIMEROS PASOS, del lado del SERVIDOR.
 *
 * Habla con el BFF (`admin.js`), así que solo lo importa la página (`index.astro`).
 * Lo que decide el estado de cada paso, que también usa la tarjeta en el navegador,
 * está en `primeros-pasos.ts` y no puede importar nada de aquí.
 */
import type { SytueSession } from '@sytue/auth';
import {
  loadInsightsSourced,
  loadOidcApps,
  loadSsoProviders,
  type OrgMailDomainsState,
  type Sourced,
} from './admin.js';
import { conPlazo, PLAZO_GUIA_MS, type SetupSources } from './primeros-pasos.js';

const contar = <T>(p: Promise<Sourced<T[]>>): Promise<Sourced<number>> =>
  p.then((r) => ({ live: r.live, data: r.data.length }));

/**
 * Carga en paralelo las fuentes que la portada aún no tenía. Las que ya cargó
 * (dominios, usuarios) se le pasan para no pedirlas dos veces.
 */
export async function loadSetupSources(
  session: SytueSession,
  ya: { mailDomains: Sourced<OrgMailDomainsState | null>; users: Sourced<number> },
  plazo = PLAZO_GUIA_MS,
): Promise<SetupSources> {
  const [insights, ssoProviders, apps] = await Promise.all([
    conPlazo(loadInsightsSourced(session), plazo, {
      live: false,
      data: {
        without_mfa: 0,
        suspended: 0,
        unverified_email: 0,
        invitations_expired: 0,
        invitations_pending: 0,
      },
    }),
    conPlazo(contar(loadSsoProviders(session)), plazo, { live: false, data: 0 }),
    conPlazo(contar(loadOidcApps(session)), plazo, { live: false, data: 0 }),
  ]);
  return { ...ya, insights, ssoProviders, apps };
}
