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
import type {
  AccionDeBoton,
  Campo,
  FormularioCalculado,
  Restablecimiento,
  SitioDeCampo,
} from './api';
import { campoRechazado, conImagen, restablecerCampos } from './campos';
import {
  conLoEscrito,
  guardarEntradas,
  leerEntradas,
  seRecuerda,
  sugerencias,
} from './entradasDeFormulario';
import type { FuentePdf } from './fuente';
import type { ImagenElegida } from './imagenElegida';

type Valores = Record<string, string>;

/** Sugerir no lo hace un desplegable: sin la flecha con la que los marca Chromium. */
export const SIN_FLECHA = '[&::-webkit-calendar-picker-indicator]:hidden!';

const NADA: Valores = {};

type Imagenes = Record<string, ImagenElegida | null>;

/** Lo escrito, los campos que ha ocultado (true) o enseñado un botón y las imágenes elegidas. */
interface Pendiente {
  valores: Valores;
  ocultos: Record<string, boolean>;
  imagenes: Imagenes;
}
const NADA_PENDIENTE: Pendiente = { valores: NADA, ocultos: {}, imagenes: {} };

/** De lo que hay puesto, lo que no va en lo que se está guardando: también lo que va y ya se ha
 *  deshecho. */
function loQueQueda<T>(
  ahora: Record<string, T>,
  mandado: Record<string, T>,
  deshecho: (v: T) => T,
): Record<string, T> {
  return Object.fromEntries(
    Object.keys({ ...mandado, ...ahora })
      .map((n) => [n, n in ahora ? ahora[n]! : deshecho(mandado[n]!)] as const)
      .filter(([n, v]) => !(n in mandado) || mandado[n] !== v),
  );
}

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

/** Lo que hay que guardar: solo lo que es distinto de lo que trae el documento, o de lo que ya se
 *  ha guardado en él. */
export function cambiosDe(campos: readonly Campo[], escrito: Valores, guardado = NADA): Valores {
  const out: Valores = {};
  for (const c of campos) {
    const v = c.calculado ? undefined : escrito[c.nombre];
    if (v !== undefined && v !== (guardado[c.nombre] ?? valorDelDocumento(c))) out[c.nombre] = v;
  }
  return out;
}

/** Si ESTE sitio de una casilla o un grupo de opciones queda marcado con ese valor. */
export function quedaMarcado(c: Campo, s: SitioDeCampo, valor: string): boolean {
  if (valor === '' || valor === 'Off') return false;
  if (s.valor === valor) return true;
  if (c.tipo === 'casilla') return valor === 'si' && s.valor === c.estado_activado;
  // El panel elige por el nombre de la opción: si la tienen varios sitios, el primero.
  const todos = [...(c.sitios ?? []), ...(c.ocultos ?? [])];
  return todos.find((x) => (x.opcion ?? x.valor) === valor) === s;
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
  /** Enseña y oculta los campos que dice un botón. */
  ocultar: (accion: Pick<AccionDeBoton, 'muestra' | 'oculta'>) => void;
  /** Si uno de los sitios de un campo se ve ahora. */
  seVe: (c: Campo, s: SitioDeCampo) => boolean;
  /** Los campos que un botón ha ocultado (true) o enseñado, y el documento aún no. */
  ocultos: () => Record<string, boolean>;
  /** La elegida para un campo de imagen; `null` si se le quita la que trae el documento. */
  imagen: (c: Campo) => ImagenElegida | null | undefined;
  ponerImagen: (c: Campo, imagen: ImagenElegida | null) => void;
  /** Las elegidas, en base64, y vacío en los que se quedan sin ella. */
  imagenes: () => Valores;
  descartar: () => void;
  /** Los valores que se guardarían. */
  cambios: () => Valores;
  hayCambios: () => boolean;
  /** Dice qué se está guardando, con lo oculto y las imágenes de ahora: al volver a leer el documento, eso ya está
   *  en él. Con `null`, que al final no se ha guardado. */
  guardando: (datos: Valores | null) => void;
  /** Lo que se ha hecho y no va en lo que se está guardando. */
  pendiente: () => Pendiente;
  /** El campo que el motor no admite, con el aviso del propio impreso si lo tiene. */
  rechazo: () => { campo: string; aviso: string } | null;
  rechazar: (e: unknown) => void;
  /** Lo que se ha elegido para ese campo no vale, y por qué. */
  noVale: (c: Campo, aviso: string) => void;
  /** Si aquí se puede recordar lo que se escribe: de un documento de la bóveda, nada. */
  recuerda: boolean;
  /** Lo de otras veces que empieza como lo escrito; `null` en un campo del que no se recuerda. */
  sugerir: (c: Campo) => string[] | null;
  /** Lo que se acaba de guardar, para otra vez. */
  recordar: (datos: Valores) => void;
  /** Avisa de cada cambio, hasta que se llama a lo que devuelve. */
  suscribir: (f: () => void) => () => void;
}

export function crearRelleno(
  campos: readonly Campo[],
  calcular: (datos: Valores) => Promise<FormularioCalculado>,
  recuerda = false,
  pendiente = NADA_PENDIENTE,
): Relleno {
  const conCuentas = campos.some((c) => c.calculado || c.formato);
  const oyentes = new Set<() => void>();
  const porNombre = new Map(campos.map((c) => [c.nombre, c]));
  let escrito = pendiente.valores;
  let ocultos: Record<string, boolean> = {};
  let mandado = NADA_PENDIENTE;
  let imagenes: Imagenes = {};
  // Lo que ya se dejó de escribir, que es con lo que se echan las cuentas.
  let firme = NADA;
  let totales = SIN_TOTALES;
  let rechazo: ReturnType<Relleno['rechazo']> = null;
  let vuelta = 0;

  const ponerOculto = (nombre: string, si: boolean) => {
    const c = porNombre.get(nombre);
    // Solo lo que es distinto de como está en el documento.
    if ((si ? c?.sitios : c?.ocultos)?.length) ocultos[nombre] = si;
    else delete ocultos[nombre];
  };
  for (const [n, si] of Object.entries(pendiente.ocultos)) ponerOculto(n, si);
  const ponerImagen = (c: Campo, imagen: ImagenElegida | null) => {
    imagenes = { ...imagenes };
    if (imagen || conImagen(c)) imagenes[c.nombre] = imagen;
    else delete imagenes[c.nombre];
  };
  for (const [n, i] of Object.entries(pendiente.imagenes)) {
    const c = porNombre.get(n);
    if (c) ponerImagen(c, i);
  }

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
    cambiado: (c) => valor(c) !== valorDelDocumento(c) || c.nombre in imagenes,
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
    ocultar: ({ muestra = [], oculta = [] }) => {
      ocultos = { ...ocultos };
      for (const n of muestra) ponerOculto(n, false);
      for (const n of oculta) ponerOculto(n, true);
      avisar();
    },
    seVe: (c, s) => !(ocultos[c.nombre] ?? c.ocultos?.includes(s) ?? false),
    ocultos: () => ocultos,
    imagen: (c) => imagenes[c.nombre],
    ponerImagen: (c, imagen) => {
      ponerImagen(c, imagen);
      if (rechazo?.campo === c.nombre) rechazo = null;
      avisar();
    },
    imagenes: () =>
      Object.fromEntries(
        Object.entries(imagenes).map(([n, i]) => [n, i?.url.slice(i.url.indexOf(',') + 1) ?? '']),
      ),
    descartar: () => {
      ocultos = {};
      imagenes = {};
      deUnaVez(NADA);
    },
    cambios: () => cambiosDe(campos, escrito),
    hayCambios: () =>
      Object.keys({ ...cambiosDe(campos, escrito), ...ocultos, ...imagenes }).length > 0,
    guardando: (valores) => {
      mandado = valores === null ? NADA_PENDIENTE : { valores, ocultos, imagenes };
    },
    pendiente: () => ({
      valores: cambiosDe(campos, escrito, mandado.valores),
      // Lo que se manda ocultar y ya se ha vuelto a enseñar, también: al leerlo estará oculto.
      ocultos: loQueQueda(ocultos, mandado.ocultos, (si) => !si),
      imagenes: loQueQueda<ImagenElegida | null>(imagenes, mandado.imagenes, () => null),
    }),
    rechazo: () => rechazo,
    rechazar: (e) => {
      rechazo = campoRechazado(e);
      avisar();
    },
    noVale: (c, aviso) => {
      rechazo = { campo: c.nombre, aviso };
      avisar();
    },
    recuerda,
    sugerir: (c) => {
      const e = recuerda && seRecuerda(c) ? leerEntradas() : null;
      return e && sugerencias(e, c, valor(c));
    },
    recordar: (datos) => {
      const e = recuerda ? leerEntradas() : null;
      if (e) guardarEntradas(conLoEscrito(e, campos, datos));
    },
    suscribir: (f) => {
      oyentes.add(f);
      return () => void oyentes.delete(f);
    },
  };
}

/** Lo escrito en este documento. Al volver a leerlo queda lo que se escribió mientras se
 *  guardaba lo demás; si es otro, nada. */
export function useRelleno(
  campos: readonly Campo[],
  fuente: Pick<FuentePdf, 'calcular' | 'local'>,
  clave: string,
): Relleno {
  const con = useRef({ fuente, clave });
  con.current = { fuente, clave };
  const antes = useRef<{ relleno: Relleno; de: typeof fuente } | null>(null);
  return useMemo(() => {
    const { fuente: de } = con.current;
    const relleno = crearRelleno(
      campos,
      (d) => con.current.fuente.calcular(d, con.current.clave || undefined),
      !de.local,
      antes.current?.de === de ? antes.current.relleno.pendiente() : undefined,
    );
    relleno.dejar();
    antes.current = { relleno, de };
    return relleno;
  }, [campos]);
}

/** Lee algo del relleno y vuelve a dibujar el componente solo cuando eso cambia. */
export function useDelRelleno<T extends string | boolean | ImagenElegida | null | undefined>(
  relleno: Relleno,
  lee: () => T,
): T {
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
