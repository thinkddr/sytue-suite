/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la búsqueda de la lista mira ADEMÁS del nombre, los correos, la organización
 * y el teléfono: el apodo («Pili»), el cargo («fontanero»), la ciudad de sus
 * direcciones y la nota. Es como se recuerda a mucha gente —«el de Zaragoza», «la
 * abogada»— y hasta ahora no la encontraba nadie.
 *
 * Fyne mira los mismos campos (`coincide` en apps/fyne/contactos/app.go).
 */
import type { Contact } from '@sytue/api-clients';
import { parseVcardDetails } from '../lib/vcard.js';
import type { FichaBuscable } from './consulta.js';
import { cumpleanosDe } from './cumpleanos.js';
import { hasEmbeddedPhoto } from './vcard.js';

/** Lo que `casa` (`consulta.ts`) mira de un contacto; sin vCard legible, lo proyectado. */
export function fichaBuscable(c: Contact, etiquetas: readonly string[]): FichaBuscable {
  const base = {
    nombre: c.fullName,
    organizacion: c.organization,
    correos: c.emails,
    telefonos: c.phones,
    etiquetas,
  };
  try {
    const d = parseVcardDetails(c.vcard);
    return {
      ...base,
      apodo: d.nickname,
      cargo: d.title,
      nota: d.note,
      ciudades: d.addresses.map((a) => a.city ?? ''),
      foto: hasEmbeddedPhoto(c.vcard),
      cumple: cumpleanosDe(c.vcard) !== null,
    };
  } catch {
    return { ...base, ciudades: [] };
  }
}

/** El apellido del N del vCard, para «Ordenar por apellido»; vacío si no lo trae. */
export function apellidoDe(vcard: string): string {
  try {
    return parseVcardDetails(vcard).lastName.trim();
  } catch {
    return '';
  }
}
