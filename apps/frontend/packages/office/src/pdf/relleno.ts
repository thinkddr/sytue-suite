/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo escrito en el formulario y aún sin guardar. Uno solo para el panel y para la
 * página: se empieza un campo en un sitio y se sigue en el otro.
 *
 * Vive fuera del estado de la pantalla: cada letra redibuja el campo en que se escribe y
 * no todas las páginas (`useDelRelleno`). En un impreso de cinco mil campos eran 700 ms
 * por tecla.
 */
import { useLayoutEffect, useMemo, useReducer, useRef } from 'preact/hooks';
import type { Campo, FormularioCalculado, Restablecimiento, SitioDeCampo } from './api';
import { campoRechazado, restablecerCampos } from './campos';
import type { FuentePdf } from './fuente';

type Valores = Record<string, string>;

const NADA: Valores = {};
/** Las cuentas y con qué valores se echaron: las de antes no valen para lo de ahora. */
type Totales = FormularioCalculado & { con: Valores };
const SIN_TOTALES: Totales = { valores: {}, visibles: {}, con: {} };

/** Se elige de golpe: no hay que esperar a que se termine de escribir. */
const deGolpe = (c: Campo) => c.tipo !== 'texto' && !c.editable;

/** El valor que trae el documento; «Off» es como se dice que algo no está marcado. */
export function valorDelDocumento(c: Campo): string {
  const v = c.valor ?? '';
  return v === 'Off' && (c.tipo === 'casilla' || c.tipo === 'opcion') ? '' : v;
}

/** Lo que hay que guardar: solo lo que es distinto de lo que trae el documento. */
export function cambiosDe(campos: readonly Campo[], escrito: Valores): Valores {
  const out: Valores = {};
  for (const c of campos) {
    const v = c.calculado ? undefined : escrito[c.nombre];
    if (v !== undefined && v !== valorDelDocumento(c)) out[c.nombre] = v;
  }
  return out;
}

/** Si ESTE sitio de una casilla o un grupo de opciones queda marcado con ese valor. */
export function quedaMarcado(c: Campo, s: SitioDeCampo, valor: string): boolean {
  if (valor === '' || valor === 'Off') return false;
  if (s.valor === valor) return true;
  if (c.tipo === 'casilla') return valor === 'si' && s.valor === c.estado_activado;
  // El panel elige por el nombre de la opción: si la tienen varios sitios, el primero.
  return c.sitios?.find((x) => (x.opcion ?? x.valor) === valor) === s;
}

export interface Relleno {
  /** El valor de ahora: lo escrito, el total recién calculado o lo que trae el documento. */
  valor: (c: Campo) => string;
  /** Como se lee cuando no se está escribiendo en él: con el formato del impreso. */
  visible: (c: Campo) => string;
  cambiado: (c: Campo) => boolean;
  poner: (c: Campo, valor: string) => void;
  /** Se ha terminado de escribir: toca echar las cuentas. */
  dejar: () => void;
  restablecer: (accion?: Restablecimiento) => void;
  descartar: () => void;
  /** Lo que se guardaría. */
  cambios: () => Valores;
  hayCambios: () => boolean;
  /** El campo que el motor no admite, con el aviso del propio impreso si lo tiene. */
  rechazo: () => { campo: string; aviso: string } | null;
  rechazar: (e: unknown) => void;
  /** Avisa de cada cambio, hasta que se llama a lo que devuelve. */
  suscribir: (f: () => void) => () => void;
}

export function crearRelleno(
  campos: readonly Campo[],
  calcular: (datos: Valores) => Promise<FormularioCalculado>,
): Relleno {
  const conCuentas = campos.some((c) => c.calculado || c.formato);
  const oyentes = new Set<() => void>();
  let escrito = NADA;
  // Lo que ya se dejó de escribir, que es con lo que se echan las cuentas.
  let firme = NADA;
  let totales = SIN_TOTALES;
  let rechazo: ReturnType<Relleno['rechazo']> = null;
  let vuelta = 0;

  const avisar = () => oyentes.forEach((f) => f());
  const valor = (c: Campo) =>
    (c.calculado ? totales.valores[c.nombre] : undefined) ??
    escrito[c.nombre] ??
    valorDelDocumento(c);

  const echarCuentas = () => {
    if (firme === escrito) return;
    firme = escrito;
    const esta = ++vuelta;
    const datos = cambiosDe(campos, firme);
    if (!conCuentas || Object.keys(datos).length === 0) {
      totales = SIN_TOTALES;
      return;
    }
    // Solo vale la última: las de antes pueden llegar después.
    calcular(datos).then(
      (r) => {
        if (esta !== vuelta) return;
        totales = { ...r, con: datos };
        avisar();
      },
      (e: unknown) => {
        if (esta !== vuelta) return;
        // Lo que el impreso no admite se dice al dejar el campo; si el fallo es otro, los
        // totales se verán al guardar.
        rechazo = campoRechazado(e);
        avisar();
      },
    );
  };
  const deUnaVez = (nuevo: Valores) => {
    escrito = nuevo;
    rechazo = null;
    echarCuentas();
    avisar();
  };

  return {
    valor,
    visible: (c) =>
      (c.calculado || totales.con[c.nombre] === valor(c)
        ? totales.visibles[c.nombre]
        : undefined) ?? valor(c),
    cambiado: (c) => valor(c) !== valorDelDocumento(c),
    poner: (c, v) => {
      escrito = { ...escrito, [c.nombre]: v };
      if (rechazo?.campo === c.nombre) rechazo = null;
      if (deGolpe(c)) echarCuentas();
      avisar();
    },
    dejar: () => {
      echarCuentas();
      avisar();
    },
    restablecer: (accion) => {
      const todos: Valores = {};
      for (const c of campos) todos[c.nombre] = escrito[c.nombre] ?? valorDelDocumento(c);
      deUnaVez(restablecerCampos(campos, todos, accion));
    },
    descartar: () => deUnaVez(NADA),
    cambios: () => cambiosDe(campos, escrito),
    hayCambios: () => Object.keys(cambiosDe(campos, escrito)).length > 0,
    rechazo: () => rechazo,
    rechazar: (e) => {
      rechazo = campoRechazado(e);
      avisar();
    },
    suscribir: (f) => {
      oyentes.add(f);
      return () => void oyentes.delete(f);
    },
  };
}

/** Lo escrito en este documento. Con otra lectura empieza de cero: lo escrito ya está en
 *  él, o era de otro. */
export function useRelleno(
  campos: readonly Campo[],
  fuente: Pick<FuentePdf, 'calcular'>,
  clave: string,
): Relleno {
  const con = useRef({ fuente, clave });
  con.current = { fuente, clave };
  return useMemo(
    () =>
      crearRelleno(campos, (d) => con.current.fuente.calcular(d, con.current.clave || undefined)),
    [campos],
  );
}

/** Lee algo del relleno y vuelve a dibujar el componente solo cuando eso cambia. */
export function useDelRelleno<T extends string | boolean>(relleno: Relleno, lee: () => T): T {
  const [, redibujar] = useReducer((n: number) => n + 1, 0);
  const leido = lee();
  const ultimo = useRef({ lee, leido });
  ultimo.current = { lee, leido };
  useLayoutEffect(() => {
    const mirar = () => {
      if (ultimo.current.lee() !== ultimo.current.leido) redibujar(0);
    };
    mirar();
    return relleno.suscribir(mirar);
  }, [relleno]);
  return leido;
}
