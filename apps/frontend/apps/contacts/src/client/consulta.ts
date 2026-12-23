/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los operadores del buscador: `org:acme`, `label:clientes`, `-has:email`… El texto
 * suelto se busca entero y como siempre (nombre, correos, organización, apodo, cargo,
 * ciudad, nota y teléfono por dígitos); los operadores acotan DÓNDE se mira, y un guion
 * delante niega.
 *
 * Los nombres van en inglés y no se traducen, como los de Mail (`from:`, `has:`). Lo que
 * no es un operador conocido es texto: quien busca «nota: llamar» no ha escrito ninguno.
 * Los mismos casos los pasa Fyne (`apps/fyne/contactos/testdata/consulta.json`).
 */
import { contiene } from '@sytue/i18n';

const CAMPOS = ['name', 'email', 'phone', 'org', 'title', 'city', 'note', 'label', 'has'] as const;
type Campo = (typeof CAMPOS)[number];

export interface Condicion {
  campo: Campo;
  valor: string;
  niega: boolean;
}

export interface Consulta {
  /** Lo que no era un operador, junto: se busca como una sola aguja. */
  texto: string;
  condiciones: Condicion[];
}

/** Lo que se mira de un contacto, ya sacado del vCard (una vez por carga, no por tecla). */
export interface FichaBuscable {
  nombre: string;
  apodo?: string | undefined;
  organizacion?: string | undefined;
  cargo?: string | undefined;
  nota?: string | undefined;
  correos: readonly string[];
  telefonos: readonly string[];
  /** Una por dirección, aunque vaya vacía: cuántas hay es lo que mira `has:address`. */
  ciudades: readonly string[];
  etiquetas: readonly string[];
  foto?: boolean | undefined;
  cumple?: boolean | undefined;
}

// Un trozo es `-campo:"con espacios"`, `campo:valor` o una palabra. La comilla sin cerrar
// llega hasta el final: es como está la consulta mientras se escribe.
const TROZO = /(-?)([a-z]+):(?:"([^"]*)"?|(\S*))|\S+/gi;

export function leerConsulta(consulta: string): Consulta {
  const condiciones: Condicion[] = [];
  const palabras: string[] = [];
  for (const m of consulta.matchAll(TROZO)) {
    const campo = CAMPOS.find((c) => c === m[2]?.toLowerCase());
    if (!campo) {
      palabras.push(m[0]);
      continue;
    }
    const valor = (m[3] ?? m[4] ?? '').trim();
    // `org:` a medio escribir no acota todavía: vaciaría la lista en cada tecla.
    if (valor) condiciones.push({ campo, valor, niega: m[1] === '-' });
  }
  return { texto: palabras.join(' '), condiciones };
}

const digitos = (s: string): string => s.replace(/\D/g, '');

/** El teléfono se busca por DÍGITOS, y desde tres: con menos saldría media libreta. */
function porTelefono(telefonos: readonly string[], aguja: string): boolean {
  const d = digitos(aguja);
  return d.length >= 3 && telefonos.some((p) => digitos(p).includes(d));
}

function tiene(f: FichaBuscable, que: string): boolean {
  switch (que.toLowerCase()) {
    case 'email':
      return f.correos.length > 0;
    case 'phone':
      return f.telefonos.length > 0;
    case 'address':
      return f.ciudades.length > 0;
    case 'label':
      return f.etiquetas.length > 0;
    case 'photo':
      return f.foto === true;
    case 'birthday':
      return f.cumple === true;
    default:
      return false;
  }
}

function cumple(f: FichaBuscable, { campo, valor }: Condicion): boolean {
  const alguno = (vs: readonly (string | undefined)[]): boolean =>
    vs.some((v) => v !== undefined && contiene(v, valor));
  switch (campo) {
    case 'name':
      return alguno([f.nombre, f.apodo]);
    case 'email':
      return alguno(f.correos);
    case 'phone':
      return porTelefono(f.telefonos, valor);
    case 'org':
      return alguno([f.organizacion]);
    case 'title':
      return alguno([f.cargo]);
    case 'city':
      return alguno(f.ciudades);
    case 'note':
      return alguno([f.nota]);
    case 'label':
      return alguno(f.etiquetas);
    case 'has':
      return tiene(f, valor);
  }
}

export function casa(f: FichaBuscable, { texto, condiciones }: Consulta): boolean {
  const enTexto =
    !texto ||
    [f.nombre, f.organizacion, f.apodo, f.cargo, f.nota, ...f.correos, ...f.ciudades].some(
      (v) => v !== undefined && contiene(v, texto),
    ) ||
    porTelefono(f.telefonos, texto);
  return enTexto && condiciones.every((c) => cumple(f, c) !== c.niega);
}
