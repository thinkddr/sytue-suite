/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los campos Para, CC y CCO como texto: partirlos en direcciones, pegar una lista, ver las
 * repetidas, añadirse en copia y pasar a CCO. Los campos son la cadena separada por comas
 * que espera el envío («Nombre <correo>, otro@dominio.eu»).
 *
 * Gemelos en `apps/fyne/apps/mail/direcciones.go`; los casos, en `testdata/`
 * (`pegar-direcciones`, `copia-para-mi` y `pasar-a-cco`).
 */
import type { CopiaParaMi } from '../client/enElDispositivo.js';

/**
 * Parte por los separadores que no van entre comillas: «"Pérez, Ana" <ana@acme.eu>» es una
 * dirección. Una comilla sin su pareja es una letra más.
 */
export function partirFuera(texto: string, separa: RegExp = /[,;]/): string[] {
  const partes: string[] = [];
  let parte = '';
  for (let i = 0; i < texto.length; i++) {
    const cierre = texto[i] === '"' ? texto.indexOf('"', i + 1) : -1;
    if (cierre > 0) {
      parte += texto.slice(i, cierre + 1);
      i = cierre;
    } else if (separa.test(texto[i]!)) {
      partes.push(parte);
      parte = '';
    } else parte += texto[i]!;
  }
  return [...partes, parte];
}

/** Las direcciones de un campo, sin huecos. */
export const fichasDe = (campo: string): string[] =>
  partirFuera(campo)
    .map((p) => p.trim())
    .filter(Boolean);

/** «Nombre <correo>» → nombre y correo; un correo suelto → solo correo. */
export function leerDireccion(ficha: string): { nombre: string; correo: string } {
  const m = /^(.*?)\s*<([^>]+)>\s*$/.exec(ficha.trim());
  if (m) return { nombre: (m[1] ?? '').replace(/^"|"$/g, '').trim(), correo: (m[2] ?? '').trim() };
  return { nombre: '', correo: ficha.trim() };
}

/** Dirección formateada para el campo Para/CC del compositor: "Nombre <a@b>" o "a@b". */
export function addressToField(a: { name?: string | undefined; email: string }): string {
  const nombre = a.name?.trim();
  if (!nombre) return a.email;
  // «Pérez, Ana» va entre comillas, o la coma partiría la dirección en dos.
  const seguro = /[,;]/.test(nombre) ? `"${nombre.replaceAll('"', '')}"` : nombre;
  return `${seguro} <${a.email}>`;
}

export const tieneFormaDeCorreo = (s: string): boolean =>
  /^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/.test(s);

const claveDe = (ficha: string): string => leerDireccion(ficha).correo.toLowerCase();

/**
 * Las direcciones de lo PEGADO. Una columna de una hoja de cálculo llega con saltos de
 * línea y tabuladores; el espacio solo separa si todo lo que separa son direcciones, o
 * partiría los nombres.
 */
export function partirPegado(texto: string): string[] {
  return partirFuera(texto, /[,;\n\r\t]/)
    .map((p) => p.trim())
    .filter(Boolean)
    .flatMap((p) => {
      const trozos = p.split(/\s+/);
      return trozos.every((t) => tieneFormaDeCorreo(claveDe(t))) ? trozos : [p];
    });
}

/** Los índices de las que repiten una dirección anterior, se llamen como se llamen. */
export function repetidas(fichas: readonly string[]): number[] {
  const claves = fichas.map(claveDe);
  return claves.flatMap((c, i) => (c && claves.indexOf(c) < i ? [i] : []));
}

/** Las direcciones distintas de esos campos juntos, en orden. */
export function distintas(...campos: string[]): string[] {
  const todas = campos.flatMap(fichasDe);
  const sobran = new Set(repetidas(todas));
  return todas.filter((_, i) => !sobran.has(i));
}

/** Añade la dirección propia a CC o CCO si no estaba ya puesta en ningún sitio. */
export function conCopiaParaMi(
  para: string,
  cc: string,
  cco: string,
  propia: string,
  modo: CopiaParaMi,
): { cc: string; cco: string } {
  const quien = claveDe(propia);
  if (modo === 'no' || !quien || distintas(para, cc, cco).some((f) => claveDe(f) === quien))
    return { cc, cco };
  const con = (campo: string): string => [...fichasDe(campo), propia.trim()].join(', ');
  return modo === 'cc' ? { cc: con(cc), cco } : { cc, cco: con(cco) };
}

/** Con más direcciones distintas que estas a la vista se pregunta antes de enviar. */
export const TOPE_A_LA_VISTA = 10;

/** Todas a CCO y solo la propia en Para: quien lo reciba no verá las de los demás. */
export function pasarACco(
  para: string,
  cc: string,
  cco: string,
  propia: string,
): { para: string; cc: string; cco: string } {
  const quien = claveDe(propia);
  return {
    para: propia.trim(),
    cc: '',
    // Lo que ya estaba en CCO va delante: es lo que se había puesto a mano.
    cco: distintas(cco, para, cc)
      .filter((f) => claveDe(f) !== quien)
      .join(', '),
  };
}
