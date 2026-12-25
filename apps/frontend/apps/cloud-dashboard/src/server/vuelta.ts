/*
 * El último paso de una vuelta de otro sitio (github.com, Sytue Git): dejar a la persona en
 * una página del panel, con el resultado en un código corto.
 *
 * La página va sin organización: su guarda pone la de la sesión (`canonicaConOrg`). El
 * código lo pinta esa página en su idioma; el motivo de un fallo no viaja en la dirección,
 * que acaba en el historial.
 */
import { getBff } from './bff.js';

export function alPanel(ruta: string): Response {
  return irA(`${getBff().basePath}${ruta}`);
}

/** Salto que no deja rastro: la dirección de la que se viene lleva un código de un solo uso. */
export function irA(location: string): Response {
  return new Response(null, {
    status: 302,
    headers: { location, 'cache-control': 'no-store', 'referrer-policy': 'no-referrer' },
  });
}
