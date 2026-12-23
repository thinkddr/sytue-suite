/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la ficha dice de la gente que rodea a un contacto, sacado de la libreta ya
 * cargada: quién más trabaja en su organización y quién es la persona de «Relaciones».
 * Fyne hace lo mismo en `contactos/entorno.go`.
 */
import type { Contact } from '@sytue/api-clients';
import { plegar } from '@sytue/i18n';

/** Cuántos compañeros enseña la ficha: con más, el sitio para verlos es la lista. */
export const TOPE_COMPANEROS = 6;

const clave = (s: string | undefined): string => plegar((s ?? '').trim());

/** Los demás contactos con la misma organización, en el orden de la libreta. */
export function companeros(contacto: Contact, libreta: readonly Contact[]): Contact[] {
  const org = clave(contacto.organization);
  if (!org) return [];
  return libreta.filter((c) => c.href !== contacto.href && clave(c.organization) === org);
}

/**
 * El contacto que se llama como una persona relacionada. Solo si hay UNO: con dos «Ana
 * García» no se sabe cuál es, y abrir la que no es peor que no enlazar.
 */
export function contactoPorNombre(nombre: string, libreta: readonly Contact[]): Contact | null {
  const n = clave(nombre);
  if (!n) return null;
  const hay = libreta.filter((c) => clave(c.fullName) === n);
  return hay.length === 1 ? hay[0]! : null;
}

/**
 * Quién tiene ya uno de estos correos o teléfonos: el aviso de «ya existe» del
 * formulario. El teléfono se compara por sus nueve últimos dígitos, para que
 * «600 11 22 33» y «+34 600 11 22 33» sean el mismo; con menos de seis no se compara.
 */
export function yaGuardado(
  correos: readonly string[],
  telefonos: readonly string[],
  libreta: readonly Contact[],
  salvo?: string | null,
): Contact | null {
  const cola = (t: string): string => t.replace(/\D/g, '').slice(-9);
  const buscados = new Set(correos.map((c) => c.trim().toLowerCase()).filter(Boolean));
  const numeros = new Set(telefonos.map(cola).filter((t) => t.length >= 6));
  if (buscados.size === 0 && numeros.size === 0) return null;
  return (
    libreta.find(
      (c) =>
        c.href !== salvo &&
        (c.emails.some((e) => buscados.has(e.trim().toLowerCase())) ||
          c.phones.some((p) => numeros.has(cola(p)))),
    ) ?? null
  );
}
