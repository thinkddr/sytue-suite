/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que Mail recuerda EN ESTE DISPOSITIVO, por persona y organización: la densidad de la
 * lista, las conversaciones fijadas, los avisos de respuesta, las búsquedas, las firmas de
 * más y los dominios de fuera a los que ya se ha dicho que sí.
 *
 * No va en la bóveda por lo mismo que la ventana de deshacer (`ajustesDelDispositivo.ts`):
 * un tipo de documento nuevo dejaría sin buzón a una app sin actualizar. Se pierde que
 * viaje de un equipo a otro, y donde se elige se dice («En este dispositivo»).
 *
 * Las formas y las reglas son las de `apps/fyne/apps/mail/en_el_dispositivo.go`, y los
 * casos de los dos están en `apps/fyne/apps/mail/testdata/en-el-dispositivo.json`. Lo leído
 * se normaliza: algo viejo o tocado a mano se queda en «nada», nunca rompe la lista.
 */
import { useCallback, useMemo, useState } from 'preact/hooks';
import { BUZONES_PERSONALES, dominioRegistrable } from '../lib/dominioRemitente.js';
import { almacenDelNavegador } from './almacenCorreo.js';

export type Densidad = 'comoda' | 'compacta';

/**
 * «Avísame si no contestan»: una conversación que se envió y cuya respuesta se espera. Sin
 * el asunto: aquí se guarda en claro, y se lee del buzón cuando toca avisar.
 */
export interface Seguimiento {
  hilo: string;
  /** Cuándo se envió lo que espera respuesta (ISO). */
  desde: string;
  dias: number;
}

export interface Busquedas {
  recientes: string[];
  guardadas: string[];
}

export interface Firma {
  id: string;
  nombre: string;
  texto: string;
  /** La dirección «De» con la que entra sola; vacía, solo si se elige. */
  de: string;
}

export const TOPE_FIJADAS = 20;
export const TOPE_RECIENTES = 6;
export const TOPE_GUARDADAS = 20;
export const TOPE_FIRMAS = 10;
export const TOPE_SEGUIMIENTOS = 50;
/** Los plazos que se ofrecen, en días. */
export const DIAS_SEGUIMIENTO = [3, 5, 7, 14] as const;

const objeto = (v: unknown): Record<string, unknown> =>
  v && typeof v === 'object' && !Array.isArray(v) ? (v as Record<string, unknown>) : {};
const lista = (v: unknown): unknown[] => (Array.isArray(v) ? v : []);
const texto = (v: unknown): string => (typeof v === 'string' ? v : '');
const cadenas = (v: unknown, tope: number): string[] =>
  [...new Set(lista(v).map(texto).filter(Boolean))].slice(0, tope);

export const normalizarDensidad = (v: unknown): Densidad =>
  v === 'compacta' ? 'compacta' : 'comoda';
export const normalizarFijadas = (v: unknown): string[] => cadenas(v, TOPE_FIJADAS);
export const normalizarDominios = (v: unknown): string[] => cadenas(v, 500);

export function normalizarBusquedas(v: unknown): Busquedas {
  const o = objeto(v);
  return {
    recientes: cadenas(o.recientes, TOPE_RECIENTES),
    guardadas: cadenas(o.guardadas, TOPE_GUARDADAS),
  };
}

export function normalizarSeguimientos(v: unknown): Seguimiento[] {
  return lista(v)
    .map(objeto)
    .map((o) => ({
      hilo: texto(o.hilo),
      desde: texto(o.desde),
      dias: typeof o.dias === 'number' ? o.dias : 0,
    }))
    .filter((s) => s.hilo && s.dias > 0 && !Number.isNaN(Date.parse(s.desde)))
    .slice(0, TOPE_SEGUIMIENTOS);
}

export function normalizarFirmas(v: unknown): Firma[] {
  return lista(v)
    .map(objeto)
    .map((o) => ({
      id: texto(o.id),
      nombre: texto(o.nombre),
      texto: texto(o.texto),
      de: texto(o.de).toLowerCase(),
    }))
    .filter((f) => f.id && f.nombre && f.texto)
    .slice(0, TOPE_FIRMAS);
}

/** Fija o suelta un hilo. `null` si ya no caben más: fijarlo todo es no fijar nada. */
export function alternarFijada(fijadas: readonly string[], hilo: string): string[] | null {
  if (fijadas.includes(hilo)) return fijadas.filter((h) => h !== hilo);
  return fijadas.length >= TOPE_FIJADAS ? null : [hilo, ...fijadas];
}

/** Pone la búsqueda la primera de las recientes, sin repetirla; una guardada no se repite. */
export function anotarBusqueda(b: Busquedas, consulta: string): Busquedas {
  const q = consulta.trim();
  if (!q || b.guardadas.includes(q)) return b;
  return {
    ...b,
    recientes: [q, ...b.recientes.filter((r) => r !== q)].slice(0, TOPE_RECIENTES),
  };
}

/** Guarda la búsqueda (y la quita de las recientes) o, si ya lo estaba, la olvida. */
export function alternarGuardada(b: Busquedas, consulta: string): Busquedas {
  const q = consulta.trim();
  if (!q) return b;
  if (b.guardadas.includes(q)) return { ...b, guardadas: b.guardadas.filter((g) => g !== q) };
  return {
    recientes: b.recientes.filter((r) => r !== q),
    guardadas: [q, ...b.guardadas].slice(0, TOPE_GUARDADAS),
  };
}

/** La firma con la que se empieza a escribir desde `de`: la suya, o la de siempre. */
export function firmaPara(firmas: readonly Firma[], de: string, deSiempre: string): string {
  const quien = de.trim().toLowerCase();
  return (quien && firmas.find((f) => f.de === quien)?.texto) || deSiempre;
}

const DIA_MS = 24 * 60 * 60 * 1000;

/** Cuándo toca avisar de que nadie ha contestado (ISO). */
export const fechaDeAviso = (desde: string, dias: number): string =>
  new Date(Date.parse(desde) + dias * DIA_MS).toISOString();

/** Los seguimientos cuyo plazo ya pasó, el más antiguo primero. */
export function vencidos(seguimientos: readonly Seguimiento[], ahora: number): Seguimiento[] {
  return seguimientos
    .filter((s) => Date.parse(s.desde) + s.dias * DIA_MS <= ahora)
    .sort((a, b) => Date.parse(a.desde) - Date.parse(b.desde));
}

/** ¿Ha contestado alguien después de enviarlo? Lo que uno mismo añada no cuenta. */
export function contestado(
  s: Seguimiento,
  mensajes: readonly { de: string; fecha: string }[],
  propias: readonly string[],
): boolean {
  const mias = new Set(propias.map((p) => p.trim().toLowerCase()));
  return mensajes.some(
    (m) =>
      Date.parse(m.fecha) > Date.parse(s.desde) && m.de && !mias.has(m.de.trim().toLowerCase()),
  );
}

const dominioDe = (correo: string): string =>
  correo
    .slice(correo.lastIndexOf('@') + 1)
    .trim()
    .toLowerCase();
const casaDe = (dominio: string): string => dominioRegistrable(dominio) ?? dominio;

/**
 * Los dominios de fuera de la organización a los que se escribe por primera vez desde este
 * dispositivo, en orden y sin repetir. Una vez por dominio y no en cada correo: preguntar
 * siempre enseña a no leer la pregunta, y así salta también con un «gmial.com» mal escrito.
 *
 * Quien escribe desde un buzón personal (`gmail.com`, `sytue.eu`) no tiene «dentro»: nada
 * que avisar.
 */
export function dominiosDeFuera(
  destinatarios: readonly string[],
  propias: readonly string[],
  conocidos: readonly string[],
): string[] {
  const dentro = new Set(
    propias
      .map(dominioDe)
      .filter((d) => d && !BUZONES_PERSONALES.has(d))
      .map(casaDe),
  );
  if (dentro.size === 0) return [];
  const fuera = destinatarios
    .map(dominioDe)
    .filter((d) => d && !dentro.has(casaDe(d)) && !conocidos.includes(d));
  return [...new Set(fuera)];
}

type Almacen = Pick<Storage, 'getItem' | 'setItem'>;

/** Los nombres base; la clave de cada persona les añade organización y persona. */
export const CLAVES = {
  densidad: 'sytue.mail.densidad',
  fijadas: 'sytue.mail.fijadas',
  seguimiento: 'sytue.mail.seguimiento',
  busquedas: 'sytue.mail.busquedas',
  firmas: 'sytue.mail.firmas',
  dominios: 'sytue.mail.dominios',
} as const;

export function leerDelDispositivo<T>(
  almacen: Almacen | undefined,
  clave: string,
  normalizar: (v: unknown) => T,
): T {
  try {
    return normalizar(JSON.parse(almacen?.getItem(clave) ?? 'null'));
  } catch {
    return normalizar(null);
  }
}

/**
 * Un valor guardado en este dispositivo, como `useState`. Si el navegador no deja guardar
 * (modo privado, cuota), vale para esta sesión: ninguno de estos ajustes pierde correo.
 */
export function useEnElDispositivo<T>(
  base: string,
  normalizar: (v: unknown) => T,
  quien: { id: string; tenant?: string | undefined },
): [T, (v: T) => void] {
  const clave = `${base}:${quien.tenant ?? ''}:${quien.id}`;
  const inicial = useMemo(
    () => leerDelDispositivo(almacenDelNavegador(), clave, normalizar),
    [clave, normalizar],
  );
  const [cambio, setCambio] = useState<{ clave: string; valor: T } | null>(null);
  const poner = useCallback(
    (valor: T) => {
      setCambio({ clave, valor });
      try {
        almacenDelNavegador()?.setItem(clave, JSON.stringify(valor));
      } catch {
        // Sin almacén vale para esta sesión.
      }
    },
    [clave],
  );
  return [cambio?.clave === clave ? cambio.valor : inicial, poner];
}
