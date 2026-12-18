/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo poco que la pantalla decide sobre el valor de un campo de formulario. Leer,
 * escribir, calcular, validar y dibujar es del motor.
 */
import { ErrorPDF, type Campo, type FormatoCampo, type Restablecimiento } from './api';

/** Las opciones elegidas en una lista de selección múltiple: `valor` las lleva una
 *  por línea, que es como las lee y las escribe el motor. */
export function elegidasDeLista(valor: string): string[] {
  return valor === '' ? [] : valor.split('\n');
}

/** El valor de la lista tras marcar o desmarcar una opción: las elegidas, una por
 *  línea y en el orden de la lista, se marquen en el orden que se marquen. */
export function conOpcionDeLista(
  opciones: readonly string[],
  valor: string,
  opcion: string,
  marcada: boolean,
): string {
  const antes = elegidasDeLista(valor);
  return opciones.filter((o) => (o === opcion ? marcada : antes.includes(o))).join('\n');
}

/**
 * «Restablecer formulario», como Acrobat y Foxit: cada campo que alcanza la
 * acción vuelve a su valor por defecto. Es lo mismo que hace el motor
 * (`pdfformrestablecer.go`), aquí sobre lo que hay en pantalla: se guarda con
 * el relleno de siempre. Los botones no tienen valor y las firmas no se tocan.
 */
export function restablecerCampos(
  campos: readonly Campo[],
  valores: Readonly<Record<string, string>>,
  accion: Restablecimiento = {},
): Record<string, string> {
  const nombrados = accion.campos ?? [];
  const alcanza = (nombre: string) =>
    nombrados.length === 0 ||
    nombrados.some((n) => nombre === n || nombre.startsWith(`${n}.`)) !== Boolean(accion.excepto);
  const out = { ...valores };
  for (const c of campos) {
    if (c.tipo === 'boton' || c.tipo === 'firma' || !alcanza(c.nombre)) continue;
    out[c.nombre] = c.por_defecto ?? '';
  }
  return out;
}

/** Por qué un valor no encaja con lo que pide el campo, dicho antes de guardar. */
export type Reparo = 'formato' | 'rango' | 'minimo' | 'maximo';

/**
 * Lo que se puede avisar al vuelo de un valor con lo que el motor dice del campo:
 * su expresión y su rango. Es un aviso, no un veto: la expresión es necesaria pero
 * no suficiente (un 31 de febrero la cumple), y al guardar decide el motor.
 */
export function reparoDeValor(formato: FormatoCampo | undefined, valor: string): Reparo | null {
  if (!formato || valor === '') return null;
  if (formato.admite && expresion(formato.admite)?.test(valor) === false) return 'formato';
  const n = numero(valor);
  const { minimo, maximo } = formato;
  if (
    n === null ||
    ((minimo === undefined || n >= minimo) && (maximo === undefined || n <= maximo))
  )
    return null;
  if (minimo !== undefined && maximo !== undefined) return 'rango';
  return minimo !== undefined ? 'minimo' : 'maximo';
}

/** La expresión del motor, que se escribe para valer igual aquí que en Go; si
 *  alguna no compila, no se avisa de nada en vez de avisar de todo. */
function expresion(fuente: string): RegExp | null {
  try {
    return new RegExp(fuente, 'u');
  } catch {
    return null;
  }
}

/** Un número como lo lee el motor (una coma decimal vale; con punto y coma a la
 *  vez no es número), y nada que él no leyera: avisar del rango de algo que no es
 *  un número sobra. */
function numero(valor: string): number | null {
  const s = valor.trim().replace(',', '.');
  return /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/.test(s) ? Number(s) : null;
}

/** El campo que el motor no admitió al guardar, con el aviso del propio impreso
 *  si lo tiene; `null` si el fallo es de otra cosa. */
export function campoRechazado(e: unknown): { campo: string; aviso: string } | null {
  if (!(e instanceof ErrorPDF) || e.codigo !== 'pdf_field_invalid') return null;
  const campo = e.detalles?.field;
  return campo ? { campo, aviso: e.detalles?.alert ?? '' } : null;
}
