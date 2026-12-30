/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la interfaz hace con las vistas guardadas: agrupar para el tablero, armar la
 * configuración de una vista nueva y volver a abrir una guardada para editarla. El servidor
 * valida y ejecuta los filtros y el orden (no se evalúa nada aquí); esto solo decide cómo se
 * PINTA. Fyne hace lo mismo (`apps/fyne/apps/bases/vistas.go`) y las dos pasan los casos de
 * `apps/fyne/apps/bases/testdata/vistas.json`.
 */
import type {
  BasesAttachment,
  BasesField,
  BasesFilter,
  BasesRecord,
  BasesValue,
  BasesView,
  BasesViewConfig,
  BasesViewKind,
} from '@sytue/api-clients/bases';
import { efectivo } from './formulas.js';

/** La columna de las tarjetas sin valor en el campo de agrupación. */
export const SIN_VALOR = '';

export interface Columna {
  /** El valor de la opción, o SIN_VALOR. */
  valor: string;
  registros: BasesRecord[];
}

/**
 * Reparte los registros en columnas, una por opción del campo de selección y, al final,
 * la de «sin valor». Un valor que ya no es una opción (se borró la opción) cae en «sin
 * valor» y no desaparece: un registro nunca se pierde de la vista.
 */
export function columnasDeTablero(campo: BasesField, registros: readonly BasesRecord[]): Columna[] {
  const opciones = campo.choices ?? [];
  const cols: Columna[] = opciones.map((valor) => ({ valor, registros: [] }));
  const sin: Columna = { valor: SIN_VALOR, registros: [] };
  for (const r of registros) {
    const v = r.data[campo.id];
    const destino = typeof v === 'string' ? cols.find((c) => c.valor === v) : undefined;
    (destino ?? sin).registros.push(r);
  }
  return [...cols, sin];
}

/**
 * La portada de una tarjeta de galería: el primer adjunto de imagen del registro,
 * recorriendo los campos de adjuntos en el orden de la tabla y sus ficheros en el orden
 * en que se subieron. Solo vale una imagen con miniatura: el servicio la genera de lo
 * que el CONTENIDO dice que es imagen, y la tarjeta nunca baja el original entero. Sin
 * ninguna, `null` (la tarjeta pinta su hueco).
 */
export function portadaDe(campos: readonly BasesField[], r: BasesRecord): BasesAttachment | null {
  for (const c of campos) {
    if (c.kind !== 'attachment') continue;
    const imagen = (r.attachments?.[c.id] ?? []).find(
      (a) => a.has_thumb && a.mime.startsWith('image/'),
    );
    if (imagen) return imagen;
  }
  return null;
}

/**
 * Los datos con los que nace una tarjeta añadida al pie de una columna: el valor de esa
 * columna en el campo de agrupación, para que no haya que crearla en la rejilla y moverla.
 * La de «sin valor» nace vacía.
 */
export function datosDeColumna(campo: BasesField, valor: string): Record<string, BasesValue> {
  return valor === SIN_VALOR ? {} : { [campo.id]: valor };
}

/** Los campos que admite un formulario público: todos menos enlaces, fórmulas y adjuntos. */
export function camposDeFormulario(campos: readonly BasesField[]): BasesField[] {
  return campos.filter((c) => c.kind !== 'link' && c.kind !== 'formula' && c.kind !== 'attachment');
}

/** Los topes del servicio (`domain.MaxFiltros` y `domain.MaxOrden`). */
export const MAX_FILTROS = 10;
export const MAX_ORDEN = 3;

/** Una condición como se lleva escrita en el diálogo; sin `campo`, aún no filtra. */
export interface FiltroBorrador {
  campo: string;
  op: string;
  valor: string;
}

/** Un criterio de orden del diálogo; sin `campo`, aún no ordena. */
export interface OrdenBorrador {
  campo: string;
  dir: 'asc' | 'desc';
}

export interface BorradorVista {
  nombre: string;
  tipo: BasesViewKind;
  /** El campo de selección por el que se agrupa: obligatorio en un tablero, opcional en el resto. */
  agrupar: string;
  /**
   * Los campos que enseña la vista, en orden. En un formulario, los que se piden; en las
   * demás, vacío quiere decir «todos, en el orden de la tabla», también los que se añadan.
   */
  campos: string[];
  /** Formulario: los incluidos que hay que rellenar para enviarlo. */
  obligatorios?: string[];
  /** Las condiciones: un registro sale si las cumple TODAS. */
  filtros: FiltroBorrador[];
  /** Los criterios de orden, el primero manda. */
  orden: OrdenBorrador[];
}

/** Una condición guardada, como se escribe en un formulario. */
export const borradorDeFiltro = (f: {
  field: string;
  op: string;
  value?: unknown;
}): FiltroBorrador => ({
  campo: f.field,
  op: f.op,
  valor:
    typeof f.value === 'string' || typeof f.value === 'number' || typeof f.value === 'boolean'
      ? String(f.value)
      : '',
});

/** El borrador de una vista guardada, para abrirla en el diálogo y editarla. */
export function borradorDeVista(v: BasesView, campos: readonly BasesField[]): BorradorVista {
  // Lo de un campo borrado no se abre ni se reenvía: el servicio rechazaría la vista entera.
  const existe = (id: string): boolean => campos.some((c) => c.id === id);
  const primera = campos.find((c) => efectivo(c).kind === 'select')?.id ?? '';
  const guardado = v.config.group_by && existe(v.config.group_by) ? v.config.group_by : '';
  return {
    nombre: v.name,
    tipo: v.kind,
    // Solo el tablero necesita uno: proponerlo en una rejilla la agruparía al guardarla.
    agrupar: guardado || (v.kind === 'kanban' ? primera : ''),
    // Un formulario sin lista pide todos los que admite: se abre con todos marcados, que
    // es lo mismo que guardarlo así.
    campos:
      v.kind === 'form' && (v.config.fields ?? []).length === 0
        ? camposDeFormulario(campos).map((c) => c.id)
        : (v.config.fields ?? []).filter(existe),
    obligatorios: [...(v.config.required ?? [])],
    filtros: (v.config.filters ?? []).filter((f) => existe(f.field)).map(borradorDeFiltro),
    orden: (v.config.sort ?? [])
      .filter((o) => existe(o.field))
      .map((o) => ({ campo: o.field, dir: o.dir })),
  };
}

/**
 * Los campos que enseña una vista, en su orden. Sin lista (o con una en la que ya no queda
 * ninguno), todos los de la tabla. El servicio devuelve siempre el registro entero:
 * ocultar una columna es cosa de la interfaz, no un permiso.
 */
export function camposVisibles(
  campos: readonly BasesField[],
  ids: readonly string[] | undefined,
): BasesField[] {
  const elegidos = (ids ?? [])
    .map((id) => campos.find((c) => c.id === id))
    .filter((c): c is BasesField => c !== undefined);
  return elegidos.length > 0 ? elegidos : [...campos];
}

/** «Todos y en el orden de la tabla» se guarda vacío: un campo nuevo saldrá solo. */
function comoLista(campos: readonly BasesField[], ids: readonly string[]): string[] {
  const todos = ids.length === campos.length && ids.every((id, i) => campos[i]?.id === id);
  return todos ? [] : [...ids];
}

/**
 * Enseña u oculta un campo de la vista. El que vuelve se pone tras el que le precede en la
 * tabla, así que ocultar y enseñar deja la vista como estaba. El último no se oculta: una
 * vista sin columnas no enseña nada.
 */
export function alternarVisible(
  campos: readonly BasesField[],
  ids: readonly string[],
  id: string,
): string[] {
  const vistos = camposVisibles(campos, ids).map((c) => c.id);
  if (vistos.includes(id)) {
    return vistos.length === 1
      ? [...ids]
      : comoLista(
          campos,
          vistos.filter((x) => x !== id),
        );
  }
  const donde = campos.findIndex((c) => c.id === id);
  if (donde < 0) return [...ids];
  const previos = new Set(campos.slice(0, donde).map((c) => c.id));
  let tras = -1;
  vistos.forEach((x, i) => {
    if (previos.has(x)) tras = i;
  });
  vistos.splice(tras + 1, 0, id);
  return comoLista(campos, vistos);
}

/** Mueve un campo visible un puesto (-1 antes, 1 después); en el borde se queda. */
export function moverVisible(
  campos: readonly BasesField[],
  ids: readonly string[],
  id: string,
  paso: -1 | 1,
): string[] {
  const vistos = camposVisibles(campos, ids).map((c) => c.id);
  const de = vistos.indexOf(id);
  const a = de + paso;
  if (de < 0 || a < 0 || a >= vistos.length) return [...ids];
  vistos.splice(de, 1);
  vistos.splice(a, 0, id);
  return comoLista(campos, vistos);
}

/** Operadores por tipo de campo, espejo de `domain.operadores` del servicio. */
export type Operador =
  | 'eq'
  | 'neq'
  | 'contains'
  | 'gt'
  | 'gte'
  | 'lt'
  | 'lte'
  | 'empty'
  | 'notempty'
  | 'today'
  | 'this_month'
  | 'past_days'
  | 'next_days';

/**
 * Los operadores que no llevan valor: vacío o no, y los relativos a un día que pone la
 * lectura («hoy», «este mes»).
 */
export const OPS_SIN_VALOR: readonly string[] = ['empty', 'notempty', 'today', 'this_month'];

/** Los relativos que llevan un número de días (hoy incluido), de 1 a `MAX_DIAS`. */
export const OPS_CON_DIAS: readonly string[] = ['past_days', 'next_days'];

/** El tope de días de un filtro relativo, `domain.MaxDiasRelativos` del servicio. */
export const MAX_DIAS = 3650;

export const OPERADORES: Record<
  Exclude<
    BasesField['kind'],
    'formula' | 'attachment' | 'url' | 'email' | 'phone' | 'currency' | 'rating'
  >,
  readonly Operador[]
> = {
  text: ['contains', 'eq', 'neq', 'empty', 'notempty'],
  number: ['eq', 'neq', 'gt', 'gte', 'lt', 'lte', 'empty', 'notempty'],
  date: [
    'eq',
    'neq',
    'gt',
    'gte',
    'lt',
    'lte',
    'empty',
    'notempty',
    'today',
    'past_days',
    'next_days',
    'this_month',
  ],
  checkbox: ['eq'],
  select: ['eq', 'neq', 'empty', 'notempty'],
  multiselect: ['contains', 'empty', 'notempty'],
  link: ['empty', 'notempty'],
};

/** Los operadores de un campo; una fórmula o un campo con formato, los de lo que guarda. */
export function operadoresDe(campo: BasesField): readonly Operador[] {
  const k = efectivo(campo).kind;
  return k in OPERADORES ? OPERADORES[k as keyof typeof OPERADORES] : [];
}

/** Con qué compara una condición, en el tipo del campo; `undefined`, lo escrito no vale. */
function valorDeFiltro(
  f: BasesField,
  op: string,
  texto: string,
): string | number | boolean | null | undefined {
  const t = texto.trim();
  if (OPS_CON_DIAS.includes(op)) {
    const n = Number(t);
    return t === '' || !Number.isInteger(n) || n < 1 || n > MAX_DIAS ? undefined : n;
  }
  if (OPS_SIN_VALOR.includes(op)) return null;
  if (f.kind === 'number') {
    const n = Number(t.replace(',', '.'));
    return t === '' || !Number.isFinite(n) ? undefined : n;
  }
  if (f.kind === 'checkbox') return texto === 'true';
  return t === '' ? undefined : texto;
}

/** La condición que se envía, o `null` si lo escrito todavía no vale. */
export function filtroDeBorrador(x: FiltroBorrador, campo: BasesField): BasesFilter | null {
  const f = efectivo(campo);
  if (!(operadoresDe(f) as readonly string[]).includes(x.op)) return null;
  const valor = valorDeFiltro(f, x.op, x.valor);
  if (valor === undefined) return null;
  return { field: f.id, op: x.op, ...(valor === null ? {} : { value: valor }) };
}

/** Una condición nueva sobre `c`: con «es» si su tipo lo tiene; si no, con la primera suya. */
export function filtroDe(c: BasesField): FiltroBorrador {
  const ops = operadoresDe(c);
  return {
    campo: c.id,
    op: ops.includes('eq') ? 'eq' : (ops[0] ?? ''),
    valor: c.kind === 'checkbox' ? 'true' : '',
  };
}

/**
 * La configuración que se envía al servicio, o `null` si el borrador no es válido todavía.
 * Lo que la vista lleva y su tipo admite viaja SIEMPRE: el servicio guarda la configuración
 * entera, así que lo que aquí se calle se pierde (pasaba con `fields` y `group_by` de una
 * rejilla, que se iban al editarle el filtro).
 */
export function configDeBorrador(
  b: BorradorVista,
  campos: readonly BasesField[],
): BasesViewConfig | null {
  const cfg: BasesViewConfig = {};
  if (b.tipo === 'form') {
    if (b.campos.length === 0) return null;
    cfg.fields = b.campos;
    // Obligatorio solo lo que el formulario enseña, en su orden: el servicio rechaza
    // la vista entera por un obligatorio que no sale.
    const obligatorios = b.campos.filter((id) => (b.obligatorios ?? []).includes(id));
    if (obligatorios.length > 0) cfg.required = obligatorios;
    return cfg;
  }
  const campoDe = (id: string): BasesField | undefined => campos.find((c) => c.id === id);
  if (campoDe(b.agrupar)?.kind === 'select') cfg.group_by = b.agrupar;
  else if (b.tipo === 'kanban') return null;
  const visibles = b.campos.filter((id) => campoDe(id));
  if (visibles.length > 0) cfg.fields = visibles;
  const filtros: BasesFilter[] = [];
  for (const x of b.filtros) {
    const elegido = campoDe(x.campo);
    if (!elegido) continue;
    const f = filtroDeBorrador(x, elegido);
    if (!f) return null;
    filtros.push(f);
  }
  if (filtros.length > 0) cfg.filters = filtros.slice(0, MAX_FILTROS);
  // Ordenar dos veces por el mismo campo no dice nada: manda la primera.
  const orden = b.orden.filter(
    (o, i, todos) => campoDe(o.campo) && todos.findIndex((x) => x.campo === o.campo) === i,
  );
  if (orden.length > 0)
    cfg.sort = orden.slice(0, MAX_ORDEN).map((o) => ({ field: o.campo, dir: o.dir }));
  return cfg;
}
