/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Ventas APARCADAS: una cesta que se deja a un lado para atender a otra persona. Viven solo
 * en este dispositivo, por persona, organización y caja; ni descuentan existencias ni crean
 * nada en el servicio. NO tienen nada que ver con el cobro pendiente de confirmar
 * (`erp-tpv`/`cobro`), que guarda una petición ya enviada: van en otro espacio.
 *
 * Al recuperar una se vuelve a mirar cada producto: el precio de entonces no es un trato.
 * Espejo en `apps/fyne/apps/erp/tpv_aparcadas.go`, con los casos de `testdata/aparcadas.json`.
 */
import { mutateOfflineValue, readOfflineValue } from '@sytue/offline';
import type { Registro } from '../components/tipos.js';
import { nombreDe } from '../components/formato.js';

const ESPACIO = 'erp-tpv-aparcadas';
export const MAX_APARCADAS = 30;

export interface LineaAparcada {
  producto: string;
  nombre: string;
  cantidad: number;
  /** El precio con IVA que se vio al aparcarla, en céntimos. */
  precio: number;
}

export interface VentaAparcada {
  id: string;
  /** Cuándo se aparcó, RFC 3339. */
  cuando: string;
  cliente: string;
  nombreCliente: string;
  lineas: LineaAparcada[];
}

/** La caja por su NOMBRE: la sesión de mañana es otra, y lo aparcado sigue en su sitio. */
export function claveCaja(nombre: string): string {
  return nombre.trim().toLowerCase();
}

export async function leerAparcadas(cuenta: string, caja: string): Promise<VentaAparcada[]> {
  return (await readOfflineValue<VentaAparcada[]>(cuenta, ESPACIO, claveCaja(caja))) ?? [];
}

/** Aparca una venta y devuelve cómo queda la lista. */
export async function aparcar(
  cuenta: string,
  caja: string,
  venta: VentaAparcada,
): Promise<VentaAparcada[]> {
  let queda: VentaAparcada[] = [];
  await mutateOfflineValue<VentaAparcada[]>(cuenta, ESPACIO, claveCaja(caja), (antes) => {
    if ((antes ?? []).length >= MAX_APARCADAS) {
      queda = antes ?? [];
      return antes;
    }
    queda = [...(antes ?? []), venta];
    return queda;
  });
  return queda;
}

/**
 * Saca una venta de la lista. `estaba` es false si otra pestaña ya la había recuperado: la
 * misma cesta no puede acabar en dos ventas.
 */
export async function sacarAparcada(
  cuenta: string,
  caja: string,
  id: string,
): Promise<{ estaba: boolean; queda: VentaAparcada[] }> {
  let estaba = false;
  let queda: VentaAparcada[] = [];
  await mutateOfflineValue<VentaAparcada[]>(cuenta, ESPACIO, claveCaja(caja), (antes) => {
    estaba = (antes ?? []).some((v) => v.id === id);
    queda = (antes ?? []).filter((v) => v.id !== id);
    return queda.length > 0 ? queda : null;
  });
  return { estaba, queda };
}

/** ¿Se puede vender en el TPV? Con precio con IVA y un tipo de los que admite. */
export function listoParaVender(p: Registro): boolean {
  const precio = p.data.precio_con_iva;
  return (
    typeof precio === 'number' &&
    precio >= 0 &&
    ['21', '10', '5', '4'].includes(String(p.data.tipo_iva))
  );
}

export type AvisoAparcada =
  | { que: 'quitado'; nombre: string }
  | { que: 'precio'; nombre: string; antes: number; ahora: number }
  | { que: 'existencias'; nombre: string; hay: string; pide: number };

/** «2.50» y «0.125» a millonésimas enteras: sumar existencias no puede perder decimales. */
function aMillonesimas(decimal: string): bigint | null {
  const m = /^(-?)(\d+)(?:\.(\d{1,6}))?$/.exec(decimal);
  if (!m) return null;
  const n = BigInt(m[2]!) * 1_000_000n + BigInt((m[3] ?? '').padEnd(6, '0'));
  return m[1] ? -n : n;
}

/** La suma de unas cantidades decimales, en su forma canónica. */
export function sumarCantidades(cantidades: readonly string[]): string {
  let total = 0n;
  for (const c of cantidades) total += aMillonesimas(c) ?? 0n;
  const abs = total < 0n ? -total : total;
  const decimales = String(abs % 1_000_000n)
    .padStart(6, '0')
    .replace(/0+$/, '');
  return `${total < 0n ? '-' : ''}${abs / 1_000_000n}${decimales ? `.${decimales}` : ''}`;
}

/**
 * La venta aparcada con los productos de AHORA. `productos` trae los que siguen existiendo;
 * `existencias`, lo que hay de cada uno (sin entrada, no se lleva la cuenta de ese producto).
 * Lo que ya no se vende se quita; el precio pasa al de hoy; lo que no alcanza se avisa y se
 * deja, que decide quien cobra.
 */
export function revisarAparcada(
  venta: VentaAparcada,
  productos: ReadonlyMap<string, Registro>,
  existencias: ReadonlyMap<string, string>,
): { lineas: { producto: Registro; cantidad: number }[]; avisos: AvisoAparcada[] } {
  const lineas: { producto: Registro; cantidad: number }[] = [];
  const avisos: AvisoAparcada[] = [];
  for (const l of venta.lineas) {
    const p = productos.get(l.producto);
    if (!p || p.estado === 'pausada' || !listoParaVender(p)) {
      avisos.push({ que: 'quitado', nombre: p ? nombreDe(p) : l.nombre });
      continue;
    }
    lineas.push({ producto: p, cantidad: l.cantidad });
    const ahora = Number(p.data.precio_con_iva);
    if (ahora !== l.precio)
      avisos.push({ que: 'precio', nombre: nombreDe(p), antes: l.precio, ahora });
    const hay = existencias.get(l.producto);
    const tiene = hay === undefined ? null : aMillonesimas(hay);
    if (hay !== undefined && tiene !== null && tiene < BigInt(l.cantidad) * 1_000_000n)
      avisos.push({ que: 'existencias', nombre: nombreDe(p), hay, pide: l.cantidad });
  }
  return { lineas, avisos };
}
