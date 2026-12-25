/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo poco que la pantalla decide sobre el valor de un campo de formulario. Leer,
 * escribir, calcular, validar y dibujar es del motor.
 */
import {
  ErrorPDF,
  type AccionDeBoton,
  type Campo,
  type CodigoDeCampo,
  type CuentaDeCampo,
  type FormatoCampo,
  type FormatoPuesto,
  type Restablecimiento,
  type SitioDeCampo,
} from './api';

/** Lo que se puede cambiar de un campo ya puesto. */
export interface PropiedadesDeCampo {
  nuevo_nombre: string;
  etiqueta: string;
  /** Lo que vale ese sitio de una casilla o de un grupo de opciones. */
  opcion: string;
  opciones: string[];
  obligatorio: boolean;
  solo_lectura: boolean;
  varias_lineas: boolean;
  contrasena: boolean;
  peine: boolean;
  editable: boolean;
  multiple: boolean;
  /** 0, sin tope. */
  max_longitud: number;
  alineacion: number;
  /** 0, el que quepa. */
  tamano: number;
  color: string;
  /** Vacíos, sin él. */
  fondo: string;
  borde: string;
  formato: FormatoPuesto;
  cuenta: CuentaDeCampo;
  codigo: CodigoDeCampo | undefined;
  /** Lo que deja «Restablecer». */
  por_defecto: string;
  rotulo: string;
  accion: AccionDeBoton;
}

/** Lo que cambia de un campo, como lo espera el motor (`CampoCambiado`). */
export interface CambioDeCampo extends Partial<PropiedadesDeCampo> {
  nombre: string;
  /** Uno de sus sitios; sin él, `borrar` se lleva el campo entero. */
  sitio?: number;
  borrar?: boolean;
  rect?: [number, number, number, number];
}

/** Un campo y uno de sus sitios. */
export interface CampoElegido {
  nombre: string;
  sitio: number;
}

/** Los sitios que antes no estaban. */
export function losQueNoEstaban(antes: readonly Campo[], ahora: readonly Campo[]): CampoElegido[] {
  const donde = (s: SitioDeCampo) => JSON.stringify([s.pagina, s.rect]);
  const habia = new Map(antes.map((c) => [c.nombre, (c.sitios ?? []).map(donde)]));
  return ahora.flatMap((c) => {
    const suyos = habia.get(c.nombre) ?? [];
    return (c.sitios ?? []).flatMap((s, sitio) => {
      const i = suyos.indexOf(donde(s));
      if (i >= 0) suyos.splice(i, 1);
      return i >= 0 ? [] : [{ nombre: c.nombre, sitio }];
    });
  });
}

/** Un campo que se repite, como lo espera el motor (`CampoDuplicado`). */
export interface CampoDuplicado {
  nombre: string;
  sitios: number[];
  /** Desde 0, dónde se pone el mismo; sin ellas se hace otro campo al lado. */
  paginas?: number[];
}

export const propiedadesDe = (c: Campo, s: SitioDeCampo): PropiedadesDeCampo => ({
  nuevo_nombre: c.nombre,
  etiqueta: c.etiqueta ?? '',
  opcion: s.opcion ?? s.valor ?? '',
  opciones: c.opciones ?? [],
  obligatorio: c.obligatorio,
  solo_lectura: c.solo_lectura ?? false,
  varias_lineas: c.varias_lineas ?? false,
  contrasena: c.contrasena ?? false,
  peine: c.peine ?? false,
  editable: c.editable ?? false,
  multiple: c.multiple ?? false,
  max_longitud: c.max_longitud ?? 0,
  alineacion: c.alineacion ?? 0,
  tamano: s.tamano ?? 0,
  color: s.color ?? '#000000',
  fondo: s.fondo ?? '',
  borde: s.borde ?? '',
  formato: c.formato_puesto ?? { clase: '' },
  cuenta: c.cuenta ?? { operacion: '' },
  codigo: c.codigo,
  por_defecto: c.por_defecto ?? '',
  rotulo: s.rotulo ?? '',
  accion: s.accion ?? { hace: '', destino: 0 },
});

/** Lo que varios tienen igual; lo demás, sin valor. */
export function enComun(todas: readonly PropiedadesDeCampo[]): Partial<PropiedadesDeCampo> {
  const [una, ...otras] = todas.map((x) => Object.entries(x));
  return Object.fromEntries(
    (una ?? []).filter(([, v], i) =>
      otras.every((o) => JSON.stringify(o[i]?.[1]) === JSON.stringify(v)),
    ),
  );
}

/** Un código nuevo: con un texto fijo o, sin él, con los datos de esos campos. */
export const codigoNuevo = (texto: string, campos: readonly Campo[]): CodigoDeCampo => ({
  clase: 'qr',
  nivel: NIVEL_DE_CODIGO.qr!,
  ...(texto ? { texto } : { campos: campos.filter(conDato).map((c) => c.nombre) }),
});

/** La corrección con la que se empieza; un Data Matrix lleva siempre la suya. */
export const NIVEL_DE_CODIGO: Partial<Record<CodigoDeCampo['clase'], number>> = {
  qr: 1,
  pdf417: 4,
};

const todosSusSitios = (c: Campo): SitioDeCampo[] => [...(c.sitios ?? []), ...(c.ocultos ?? [])];

/** Un botón que, al pulsarlo, deja elegir una imagen y la enseña. */
export const deImagen = (c: Campo): boolean => todosSusSitios(c).some((s) => s.imagen);

/** Si el documento ya trae la suya. */
export const conImagen = (c: Campo): boolean => todosSusSitios(c).some((s) => s.imagen?.hay);

/** Los tipos de campo que se pueden dibujar. Firma incluida: un impreso que se
 *  va a firmar necesita el recuadro puesto por quien lo prepara, no por quien
 *  lo firma. */
export type TipoCampoNuevo =
  | 'texto'
  | 'numero'
  | 'fecha'
  | 'casilla'
  | 'opcion'
  | 'desplegable'
  | 'lista'
  | 'boton'
  | 'imagen'
  | 'firma'
  | 'codigo';

/** Lo que se le pide al motor por cada uno: el formato, el código y la imagen son propiedades. */
export function loQueSeCrea(
  tipo: TipoCampoNuevo,
  valor: string | undefined,
  campos: readonly Campo[],
  locale: string,
): object {
  switch (tipo) {
    case 'numero':
    case 'fecha':
      return { tipo: 'texto', formato: formatoNuevo(tipo, locale) };
    case 'codigo':
      return { tipo: 'texto', codigo: codigoNuevo(valor ?? '', campos) };
    case 'imagen':
      return { tipo: 'boton', imagen: true };
  }
  return { tipo };
}

/** Los que tienen algo que calcular o que meter en un código. */
export const conDato = (c: Campo): boolean =>
  c.tipo !== 'boton' && c.tipo !== 'firma' && !c.codigo && c.nombre !== '';

/** El formato con el que se empieza al elegir una clase, a la manera del idioma. */
export function formatoNuevo(clase: FormatoPuesto['clase'], locale: string): FormatoPuesto {
  switch (clase) {
    case 'numero':
    case 'porcentaje':
      return { clase, decimales: 2, separadores: separadoresDe(locale) };
    case 'fecha':
      return { clase, patron: fechaDe(locale) };
    case 'hora':
      return { clase, patron: HORAS[0]! };
    case 'especial':
      return { clase, patron: MASCARAS[0]! };
    case '':
    case 'propio':
  }
  return { clase };
}

/** Las horas que sabe escribir el motor, las de Acrobat. */
export const HORAS = ['HH:MM', 'h:MM tt', 'HH:MM:ss', 'h:MM:ss tt'];
export const MASCARAS = ['99999', '99999-9999', '(999) 999-9999', '999-99-9999', '99999999A'];
export const FECHAS = ['dd/mm/yyyy', 'dd.mm.yyyy', 'dd-mm-yyyy', 'yyyy-mm-dd', 'mm/dd/yyyy'];
export const SEPARADORES = ['1,234.56', '1234.56', '1.234,56', '1234,56', "1'234.56"];

function separadoresDe(locale: string): number {
  const partes = new Intl.NumberFormat(locale, { useGrouping: true }).formatToParts(1234567.8);
  const la = (tipo: string) => partes.find((p) => p.type === tipo)?.value ?? '';
  if (la('decimal') === '.') return la('group') === ',' ? 0 : 1;
  return la('group') === '.' ? 2 : 3; // con espacio de millares no hay ninguno: sin él
}

/** La fecha corta del idioma, como patrón. Con letras no: serían de un campo. */
function fechaDe(locale: string): string {
  const opciones = { day: '2-digit', month: '2-digit', year: 'numeric' } as const;
  const letras: Record<string, string> = { day: 'dd', month: 'mm', year: 'yyyy' };
  return new Intl.DateTimeFormat(locale, { ...opciones, calendar: 'gregory' })
    .formatToParts(new Date(2026, 11, 31))
    .map((p) => letras[p.type] ?? p.value.replace(/[\p{L}\p{Cf}]/gu, ''))
    .join('')
    .replace(/[\s.]+$/u, '');
}

/** Solo lo que se ha tocado: lo demás se queda como lo dejó quien hizo el impreso. */
export function loCambiado(
  antes: Partial<PropiedadesDeCampo>,
  ahora: Partial<PropiedadesDeCampo>,
): Partial<PropiedadesDeCampo> {
  const distinto = (k: keyof PropiedadesDeCampo) =>
    JSON.stringify(antes[k]) !== JSON.stringify(ahora[k]);
  return Object.fromEntries(
    Object.entries(ahora).filter(([k]) => distinto(k as keyof PropiedadesDeCampo)),
  );
}

/** Las opciones escritas en un texto, una por línea o separadas por `;`. */
export const opcionesEscritas = (texto: string, separador: string): string[] =>
  texto
    .split(separador)
    .map((o) => o.trim())
    .filter((o) => o !== '');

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
