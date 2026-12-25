/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La rejilla editable de una tabla de Bases, con el patrón «grid» de WAI-ARIA: una sola
 * celda en el orden de tabulación (foco itinerante), flechas/Inicio/Fin/RePág/AvPág
 * para moverse (`lib/rejilla.ts`), Intro o F2 o escribir para editar, Escape para
 * cancelar y Espacio para marcar una casilla. Lo que se edita se envía al servidor,
 * que vuelve a validarlo: aquí solo se evita mandar lo que ya se sabe inválido.
 *
 * Al propietario, cada cabecera le da un menú ▾ con lo que se hace con el campo
 * (renombrarlo, cambiar su fórmula o sus opciones, moverlo, borrarlo) y una última
 * cabecera «+» añade otro: el campo se arregla donde se ve, no buscando en otro menú. Las
 * columnas se reordenan arrastrando la cabecera o, con el foco en su botón ▾, con
 * Alt+← y Alt+→; las dos vías acaban en el mismo `onMoverCampo`.
 *
 * Lo copiado de una hoja de cálculo se pega (Ctrl+V) desde la celda con el foco, y las
 * filas que sobran son registros nuevos (`lib/pegar.ts`); lo mismo al soltar ese texto
 * sobre una celda. Y Ctrl+C copia la celda con el foco como texto, el mismo que se pega:
 * Fyne ya lo hacía y la web no, así que copiar de una tabla a otra iba en un solo sentido. Los ficheros soltados sobre una fila van a sus adjuntos: mientras se
 * arrastran, la rejilla se recuadra y la fila de debajo se marca.
 *
 * Mayús con las flechas (o con el clic) marca un RANGO de celdas: se copia entero, se
 * vacía y se rellena hacia abajo con Ctrl+D (`lib/rango.ts`). Con las casillas de la
 * cabecera de cada fila se marcan registros enteros; lo que se hace con ellos lo pinta
 * quien la usa. Y las filas se pueden agrupar por un campo de selección: los grupos se
 * pliegan, y las filas plegadas no están (ni el foco ni un pegado pasan por ellas), pero
 * cada una conserva su número.
 *
 * El ancho de las columnas, el color de las filas y el cálculo del pie son de quien mira y
 * de su dispositivo (`lib/recuerdos.ts`): por eso su menú lo tiene también quien solo lee.
 */
import type { JSX } from 'preact';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  cx,
  Dropdown,
  Icon,
  IconButton,
  Input,
  MenuItem,
  MenuSeparator,
  Select,
  Badge,
  marcarConTramo,
  usePointerDrag,
} from '@sytue/ui';
import type { BasesField, BasesRecord, BasesSummary, BasesValue } from '@sytue/api-clients/bases';
import type { T } from '../i18n/index.js';
import { moverFoco, type Celda } from '../lib/rejilla.js';
import { vecino } from '../lib/esquema.js';
import { opcionesDeSelect } from '../lib/ficha.js';
import { esNumerico, FONDO_DE_FILA, ICONO_DE_TIPO, tonoDeOpcion } from '../lib/aspecto.js';
import { vacioDe } from '../lib/vacios.js';
import { llevaFicheros, planDePegado } from '../lib/pegar.js';
import {
  celdasDe,
  enRango,
  planDeRelleno,
  planDeVaciado,
  rangoEntre,
  textoDeRango,
  type CambioDeFila,
} from '../lib/rango.js';
import { acotarAncho } from '../lib/recuerdos.js';
import { calculosDe, pieDeColumna, recuento, type Calculo } from '../lib/resumen.js';
import { columnasDeTablero, SIN_VALOR } from '../lib/vistas.js';
import { admiteDefecto } from '../lib/defectos.js';
import { InsigniaOpcion } from './InsigniaOpcion.js';
import { VacioGuiado } from './VacioGuiado.js';
import {
  enlaceDeValor,
  enlacesDe,
  MODO_DE_ENTRADA,
  nombresDeEnlace,
  TIPO_DE_INPUT,
  textoDeValor,
  textoVisible,
  valorDeTexto,
} from '../lib/valores.js';

/** La celda que se edita: dónde estaba al abrirla, y el registro y el campo de entonces. */
interface Edicion extends Celda {
  registro: BasesRecord;
  campo: BasesField;
}

export interface OpcionEnlace {
  id: string;
  etiqueta: string;
}

/** Lo que se hace con un campo desde su cabecera. */
export type AccionCampo = 'renombrar' | 'formula' | 'opciones' | 'defecto' | 'borrar';

export interface RejillaProps {
  t: T;
  nombreTabla: string;
  campos: BasesField[];
  registros: BasesRecord[];
  puedeEditar: boolean;
  /**
   * Si lo que se mira es un recorte (`'busqueda'` o una `'vista'` con filtros): sin filas
   * no es «aún no hay registros», sino que nada pasa el recorte, y se ofrece verlo todo.
   */
  recorte?: 'busqueda' | 'vista';
  /** Vuelve a todos los registros: quita la búsqueda y la vista filtrada. */
  onVerTodos?: () => void;
  /** Etiquetas de los registros de cada tabla enlazada, por id de tabla. */
  etiquetas: Record<string, Map<string, string>>;
  /** Cambia una celda. Devuelve el mensaje de error, o null si salió bien. */
  onCambiar: (
    r: BasesRecord,
    data: Record<string, BasesValue>,
    links?: Record<string, string[]>,
  ) => Promise<string | null>;
  /**
   * Cambia muchas celdas de una vez (pegar, rellenar, vaciar un rango): un solo paso de
   * deshacer. Sin ella se hace fila a fila con `onCambiar`.
   */
  onCambiarVarios?: (cambios: CambioDeFila[]) => Promise<string | null>;
  /** Abre el selector de varios (selección múltiple o enlace) para una celda. */
  onElegirVarios: (r: BasesRecord, campo: BasesField) => void;
  /** Abre los ficheros de una celda de adjuntos (también quien solo lee: para descargar). */
  onAdjuntos: (r: BasesRecord, campo: BasesField) => void;
  /** Abre la ficha del registro: todos sus campos en un formulario (y borrarlo, allí). */
  onAbrir: (r: BasesRecord) => void;
  /** Abre los comentarios de un registro. Sin ella no se pinta el botón. */
  onComentar?: (r: BasesRecord) => void;
  /** Quién más está en cada celda (clave `registro:campo`): se marca y se anuncia. */
  presentes?: Map<string, string[]>;
  /** La celda que tiene el foco, para decírsela a los demás. */
  onFoco?: (r: BasesRecord, campo: BasesField) => void;
  onNuevo: () => void;
  /**
   * Crea registros con sus valores, en orden: las filas de un bloque pegado que no caben
   * en las que hay. Devuelve el mensaje de error, o null si salió bien.
   */
  onCrearVarios?: (filas: Record<string, BasesValue>[]) => Promise<string | null>;
  /**
   * Ficheros soltados sobre una fila; `col` es la columna sobre la que caen (adjuntos, o
   * un CSV que se importa: lo decide quien los recibe). Sin ella no se aceptan.
   */
  onSoltarFicheros?: (ficheros: File[], r: BasesRecord, col: number) => void;
  /**
   * Solo para quien puede cambiar el esquema (el propietario): con ella cada cabecera
   * lleva su menú. Sin ella no se pinta, y el servicio tampoco lo dejaría.
   */
  onCampo?: (accion: AccionCampo, campo: BasesField) => void;
  /**
   * Mueve `campo` al sitio de `destino` (arrastrando su cabecera o con Alt+flechas). Solo
   * para el propietario y cuando la rejilla enseña el orden de la tabla.
   */
  onMoverCampo?: (campo: BasesField, destino: BasesField) => void;
  /** Añadir un campo desde la cabecera «+» del final. Va con `onCampo`. */
  onNuevoCampo?: () => void;
  /**
   * El pie con los totales de la vista entera (`lib/resumen.ts`). Sin él no se pinta: lo
   * pide quien lo enciende, porque cuesta una pasada por toda la tabla.
   */
  resumen?: BasesSummary | null;
  /** Agrupa las filas por un campo de selección; `plegadas` son los valores cerrados. */
  grupos?: { campo: BasesField; plegadas: readonly string[]; onPlegar: (valor: string) => void };
  /** Las filas marcadas, por id de registro. Sin ella no hay casillas. */
  seleccion?: {
    marcadas: ReadonlySet<string>;
    onMarcar: (marcadas: Set<string>) => void;
  };
  /** Abre un registro enlazado desde su nombre en la celda. */
  onAbrirEnlazado?: (campo: BasesField, id: string) => void;
  /** Lo que este dispositivo recuerda de las columnas. Sin ello no se puede ajustar. */
  ajustes?: {
    anchos: Readonly<Record<string, number>>;
    /** `undefined` vuelve al ancho automático. */
    onAncho: (campo: BasesField, px: number | undefined) => void;
    calculos: Readonly<Record<string, Calculo>>;
    onCalculo: (campo: BasesField, calculo: Calculo) => void;
    /** El campo de selección que da color a las filas; '' es ninguno. */
    color: string;
    onColor: (campo: string) => void;
  };
  /** Cuántos registros hay ANTES de los que se enseñan (carga por ventanas). */
  desde: number;
  hayAntes: boolean;
  onAntes: () => void;
  hayMas: boolean;
  onMas: () => void;
}

const IMPRIMIBLE = /^[^\s]$/u;

/** Lo que ensancha o estrecha cada toque del menú, y el ancho de partida sin ajustar. */
const PASO_DE_ANCHO = 40;
const ANCHO_DE_PARTIDA = 160;
/** Desde qué ancho cabe el icono del tipo junto al nombre de una columna ajustada. */
const ANCHO_CON_ICONO = 128;
/** `px-3` a los dos lados: lo que le queda al contenido de una columna ajustada. */
const RELLENO_DE_CELDA = 24;

/** Los tipos cuya celda empieza a editarse al teclear (los demás, con Intro). */
const TECLEABLES = new Set<BasesField['kind']>([
  'text',
  'number',
  'date',
  'url',
  'email',
  'phone',
  'currency',
  'rating',
]);

export function Rejilla(p: RejillaProps): JSX.Element {
  const { t, campos, puedeEditar, grupos: agrupar, ajustes, seleccion } = p;
  const secciones = useMemo(
    () =>
      agrupar
        ? columnasDeTablero(agrupar.campo, p.registros).filter((g) => g.registros.length > 0)
        : null,
    [agrupar, p.registros],
  );
  // Las filas que se ven, en su orden: es sobre lo que se mueve el foco y se pega.
  const registros = useMemo(
    () =>
      secciones
        ? secciones.flatMap((g) => (agrupar?.plegadas.includes(g.valor) ? [] : g.registros))
        : p.registros,
    [secciones, agrupar, p.registros],
  );
  /** El número de cada fila: su sitio en lo cargado, esté agrupada o no (el de su ficha). */
  const numeros = useMemo(
    () => new Map(p.registros.map((r, i) => [r.id, p.desde + i + 1])),
    [p.registros, p.desde],
  );
  const colorear = campos.find((c) => c.id === ajustes?.color && c.kind === 'select');
  // Sin filas, el estado vacío dice si la tabla está vacía o si nada pasa el recorte.
  const vacio =
    p.registros.length === 0
      ? p.recorte
        ? vacioDe(
            'sinResultados',
            { esquema: false, escribir: puedeEditar },
            p.recorte === 'busqueda',
          )
        : vacioDe('sinRegistros', { esquema: false, escribir: puedeEditar })
      : null;
  const [foco, setFoco] = useState<Celda>({ fila: 0, col: 0 });
  // La otra esquina del rango marcado; null, solo la celda con el foco.
  const [ancla, setAncla] = useState<Celda | null>(null);
  const rango = rangoEntre(ancla ?? foco, foco);
  const abarca = celdasDe(rango);
  // La última fila marcada sin Mayús: de ella sale el tramo de Mayús+clic.
  const [anclaFila, setAnclaFila] = useState(-1);
  // Lo que se edita es una celda de un registro TAL COMO SE ABRIÓ: mientras se escribe
  // puede llegar lo de otra persona, o moverse la fila, y lo escrito es sobre lo que se veía.
  const [editando, setEditando] = useState<Edicion | null>(null);
  const [borrador, setBorrador] = useState('');
  const [aviso, setAviso] = useState('');
  // Lo que no se ha escrito (una celda rechazada, lo que no entró de un bloque pegado) se
  // dice a la vista, no solo al lector de pantalla: quien pega cien filas tiene que saber
  // que faltan valores.
  const [avisoPegado, setAvisoPegado] = useState('');
  // La fila sobre la que hay ficheros arrastrándose (recuadro de «suelta aquí»).
  const [sueltaEn, setSueltaEn] = useState<number | null>(null);
  const tabla = useRef<HTMLTableElement>(null);
  const [arrastrado, setArrastrado] = useState<string | null>(null);
  const [sobre, setSobre] = useState<string | null>(null);
  // Tras mover con el teclado, el foco vuelve al botón ▾ del campo en su nuevo sitio.
  const [focoMenu, setFocoMenu] = useState<string | null>(null);
  useEffect(() => {
    if (!focoMenu) return;
    tabla.current?.querySelector<HTMLElement>(`[data-menu-campo="${focoMenu}"]`)?.focus();
    setFocoMenu(null);
  }, [campos, focoMenu]);

  function mover(c: BasesField, paso: -1 | 1): void {
    const destino = vecino(
      campos.map((x) => x.id),
      c.id,
      paso,
    );
    const d = campos.find((x) => x.id === destino);
    if (!d || !p.onMoverCampo) return;
    setFocoMenu(c.id);
    p.onMoverCampo(c, d);
    setAviso(t('field.moved', { name: c.name, n: campos.indexOf(d) + 1 }));
  }

  // Una fila borrada o una página nueva puede dejar el foco fuera: se recoloca.
  useEffect(() => {
    setFoco((f) => ({
      fila: Math.min(f.fila, Math.max(registros.length - 1, 0)),
      col: Math.min(f.col, Math.max(campos.length - 1, 0)),
    }));
    setAncla(null);
  }, [registros.length, campos.length]);

  // El ancho mientras se arrastra el borde: se guarda al soltar, no en cada píxel.
  const [tirando, setTirando] = useState<{ campo: string; px: number } | null>(null);
  const anchoDe = (c: BasesField): number | undefined =>
    tirando?.campo === c.id ? tirando.px : ajustes?.anchos[c.id];
  const tirar = usePointerDrag<{ campo: BasesField; px: number; signo: 1 | -1 }>({
    onMove: ({ data, dxRaw }) =>
      setTirando({ campo: data.campo.id, px: acotarAncho(data.px + dxRaw * data.signo) }),
    onCancel: () => setTirando(null),
    onEnd: ({ campo }) => {
      if (tirando) ajustes?.onAncho(campo, tirando.px);
      setTirando(null);
    },
  });
  const hayAnchos = campos.some((c) => anchoDe(c) !== undefined);
  /** La medida de una columna ajustada, y en `--ancho` lo que le queda al contenido. */
  const medida = (c: BasesField): Record<string, string> | undefined => {
    const px = anchoDe(c);
    if (px === undefined) return undefined;
    return {
      width: `${px}px`,
      minWidth: `${px}px`,
      maxWidth: `${px}px`,
      '--ancho': `${px - RELLENO_DE_CELDA}px`,
    };
  };

  /** Marca o desmarca una fila; con Mayús, el tramo desde la última. */
  function marcarFila(fila: number, mayus: boolean): void {
    if (!seleccion) return;
    const nueva = marcarConTramo(seleccion.marcadas, registros, fila, anclaFila, mayus);
    setAnclaFila(nueva.ancla);
    seleccion.onMarcar(nueva.marcadas);
  }

  // El editor recibe foco y cursor al montarse, antes de que llegue otra tecla.
  // Un efecto pasivo puede mover el cursor después de Ctrl+A o de empezar a escribir.
  useLayoutEffect(() => {
    if (!editando) return;
    const el = document.getElementById(`ed-${editando.fila}-${editando.col}`);
    el?.focus();
    // Los campos de fecha no admiten selección de texto; los números usan type=text.
    if (el instanceof HTMLInputElement && el.type === 'text') {
      el.setSelectionRange(el.value.length, el.value.length);
    }
  }, [editando]);

  // Si el registro que se edita deja de estar (lo han borrado), la edición se cierra.
  useEffect(() => {
    setEditando((e) => (e && registros.some((r) => r.id === e.registro.id) ? e : null));
  }, [registros]);

  function enfocar(c: Celda): void {
    setFoco(c);
    tabla.current
      ?.querySelector<HTMLElement>(`[data-fila="${c.fila}"][data-col="${c.col}"]`)
      ?.focus();
  }

  function empezarEdicion(c: Celda, inicial?: string): void {
    const campo = campos[c.col];
    const r = registros[c.fila];
    if (campo && r && campo.kind === 'attachment') {
      p.onAdjuntos(r, campo);
      return;
    }
    if (!campo || !r || !puedeEditar) return;
    if (campo.kind === 'formula') {
      // Lo calcula el servicio: no se edita, y se dice.
      setAviso(t('grid.formulaReadOnly'));
      return;
    }
    if (campo.kind === 'checkbox') {
      void guardar(r, campo, r.data[campo.id] === true ? null : true);
      return;
    }
    if (campo.kind === 'multiselect' || campo.kind === 'link') {
      p.onElegirVarios(r, campo);
      return;
    }
    setBorrador(inicial ?? textoDeValor(campo, r.data[campo.id]));
    setEditando({ ...c, registro: r, campo });
  }

  async function guardar(r: BasesRecord, campo: BasesField, valor: BasesValue): Promise<boolean> {
    const error = await p.onCambiar(r, { [campo.id]: valor });
    setAviso(error ?? t('grid.saved'));
    // Sin error se quita también el aviso anterior: ya no habla de lo que se ve.
    setAvisoPegado(error ?? '');
    return error === null;
  }

  async function confirmar(): Promise<boolean> {
    if (!editando) return true;
    const { registro: r, campo } = editando;
    // Sin cambios no se valida: una opción retirada que el registro conserva se puede
    // abrir y cerrar sin que salte «no encaja».
    if (textoDeValor(campo, r.data[campo.id]) === borrador) {
      setEditando(null);
      return true;
    }
    const valor = valorDeTexto(campo, borrador);
    if (valor === undefined) {
      setAviso(t('grid.invalidValue'));
      return false;
    }
    setEditando(null);
    if (textoDeValor(campo, r.data[campo.id]) === textoDeValor(campo, valor)) return true;
    return guardar(r, campo, valor);
  }

  async function escribirVarias(cambios: CambioDeFila[]): Promise<string | null> {
    if (cambios.length === 0) return null;
    if (p.onCambiarVarios) return p.onCambiarVarios(cambios);
    let error: string | null = null;
    for (const { registro, datos } of cambios) {
      error = (await p.onCambiar(registro, datos)) ?? error;
    }
    return error;
  }

  /** Rellena hacia abajo o vacía el rango, y dice cómo ha ido. */
  async function aplicarAlRango(plan: typeof planDeRelleno): Promise<void> {
    if (!puedeEditar) return;
    const cambios = plan(campos, registros, rango);
    if (cambios.length === 0) return;
    const error = await escribirVarias(cambios);
    setAviso(error ?? t('grid.saved'));
    setAvisoPegado(error ?? '');
  }

  /** Pega un bloque copiado de una hoja a partir de la celda `desde`. */
  async function pegar(desde: Celda, texto: string): Promise<void> {
    if (!puedeEditar) return;
    const plan = planDePegado(campos, registros, desde, texto);
    if (plan.celdas.length === 0 && plan.nuevos.length === 0 && plan.saltados === 0) return;
    let error = await escribirVarias(plan.celdas);
    if (plan.nuevos.length > 0 && p.onCrearVarios) {
      error = (await p.onCrearVarios(plan.nuevos)) ?? error;
    }
    const saltados = plan.saltados > 0 ? t('grid.pasteSkipped', { n: plan.saltados }) : '';
    setAvisoPegado([error, saltados].filter(Boolean).join(' '));
    setAviso(error ?? (saltados || (plan.nuevos.length > 0 ? t('grid.added') : t('grid.saved'))));
  }

  /** El texto que se copia de una celda: el que se escribiría en ella al pegarlo. */
  function textoDeCelda(c: Celda): string {
    const campo = campos[c.col];
    const r = registros[c.fila];
    if (!campo || !r) return '';
    if (campo.kind === 'link') {
      const mapa = p.etiquetas[campo.link_table_id ?? ''];
      return enlacesDe(r, campo)
        .map((id) => mapa?.get(id) ?? id)
        .join(', ');
    }
    if (campo.kind === 'attachment') {
      return (r.attachments?.[campo.id] ?? []).map((a) => a.name).join(', ');
    }
    if (campo.kind === 'multiselect') {
      const v = r.data[campo.id];
      return Array.isArray(v) ? v.join(', ') : '';
    }
    return textoDeValor(campo, r.data[campo.id]);
  }

  /** El texto de esa celda o, si está en el rango marcado, el del rango entero. */
  const textoMarcado = (c: Celda): string =>
    abarca > 1 && enRango(rango, c) ? textoDeRango(rango, textoDeCelda) : textoDeCelda(c);

  function alCopiar(e: ClipboardEvent, c: Celda): void {
    // En edición, lo seleccionado del editor se copia como en cualquier campo.
    if (editando || !e.clipboardData) return;
    e.preventDefault();
    e.clipboardData.setData('text/plain', textoMarcado(c));
  }

  /** «Copiar» del rango, para quien no usa el teclado. */
  async function copiarRango(): Promise<void> {
    try {
      await navigator.clipboard.writeText(textoMarcado(foco));
      setAviso(t('formlink.copied'));
    } catch {
      setAviso(t('err.generic'));
    }
  }

  function alPegar(e: ClipboardEvent, c: Celda): void {
    // En edición, el texto va al editor como en cualquier campo.
    if (editando || !puedeEditar) return;
    const texto = e.clipboardData?.getData('text/plain') ?? '';
    if (!texto) return;
    e.preventDefault();
    void pegar(c, texto);
  }

  /** Lo que se arrastra sobre una celda: ficheros (adjuntos) o texto (se pega). */
  function aceptaSoltar(e: DragEvent): 'ficheros' | 'texto' | null {
    // Una cabecera arrastrada para reordenar también lleva texto: no se pega.
    if (!puedeEditar || arrastrado || editando) return null;
    if (llevaFicheros(e.dataTransfer)) return p.onSoltarFicheros ? 'ficheros' : null;
    return e.dataTransfer?.types.includes('text/plain') ? 'texto' : null;
  }

  function alSoltar(e: DragEvent, c: Celda): void {
    const que = aceptaSoltar(e);
    setSueltaEn(null);
    if (!que) return;
    e.preventDefault();
    e.stopPropagation();
    const r = registros[c.fila];
    if (que === 'ficheros') {
      const ficheros = Array.from(e.dataTransfer?.files ?? []);
      if (r && ficheros.length > 0) p.onSoltarFicheros?.(ficheros, r, c.col);
      return;
    }
    const texto = e.dataTransfer?.getData('text/plain') ?? '';
    if (texto) {
      enfocar(c);
      void pegar(c, texto);
    }
  }

  function alPulsarCelda(e: KeyboardEvent, c: Celda): void {
    if (editando) return;
    const destino = moverFoco(c, e.key, e.ctrlKey || e.metaKey, registros.length, campos.length);
    if (destino) {
      e.preventDefault();
      setAncla(e.shiftKey ? (ancla ?? c) : null);
      enfocar(destino);
      return;
    }
    if ((e.ctrlKey || e.metaKey) && !e.shiftKey && !e.altKey && e.key.toLowerCase() === 'd') {
      // En el navegador es «añadir a marcadores»: en una celda, rellenar hacia abajo.
      e.preventDefault();
      void aplicarAlRango(planDeRelleno);
    } else if (e.key === 'Escape' && ancla) {
      e.preventDefault();
      setAncla(null);
    } else if (abarca > 1 && (e.key === 'Delete' || e.key === 'Backspace')) {
      e.preventDefault();
      void aplicarAlRango(planDeVaciado);
    } else if (e.key === 'Enter' || e.key === 'F2') {
      e.preventDefault();
      empezarEdicion(c);
    } else if (e.key === ' ' && campos[c.col]?.kind === 'checkbox') {
      e.preventDefault();
      empezarEdicion(c);
    } else if (e.key === 'Delete' || e.key === 'Backspace') {
      const campo = campos[c.col];
      const r = registros[c.fila];
      if (
        campo &&
        r &&
        puedeEditar &&
        campo.kind !== 'link' &&
        campo.kind !== 'formula' &&
        campo.kind !== 'attachment'
      ) {
        e.preventDefault();
        void guardar(r, campo, null);
      }
    } else if (
      IMPRIMIBLE.test(e.key) &&
      !e.ctrlKey &&
      !e.metaKey &&
      !e.altKey &&
      campos[c.col] &&
      TECLEABLES.has(campos[c.col]!.kind)
    ) {
      e.preventDefault();
      empezarEdicion(c, e.key);
    }
  }

  async function alPulsarEditor(e: KeyboardEvent, c: Celda): Promise<void> {
    // El blur del editor llega ANTES del render que lo desmonta: se marca en el propio
    // elemento que ya está resuelto, o un Escape se confirmaría al perder el foco.
    // Y la tecla no sube a la celda: tras confirmar, la celda ya no está «en edición» y
    // volvería a abrir el editor con el mismo Intro.
    e.stopPropagation();
    const editor = e.currentTarget as HTMLElement;
    if (e.key === 'Escape') {
      e.preventDefault();
      editor.dataset.resuelto = '1';
      setEditando(null);
      enfocar(c);
    } else if (e.key === 'Enter' || (e.key === 'Tab' && !e.shiftKey)) {
      e.preventDefault();
      editor.dataset.resuelto = '1';
      if (await confirmar()) {
        const sig =
          e.key === 'Enter'
            ? moverFoco(c, 'ArrowDown', false, registros.length, campos.length)
            : moverFoco(c, 'ArrowRight', false, registros.length, campos.length);
        enfocar(sig ?? c);
      } else {
        delete editor.dataset.resuelto; // sigue abierto: el valor no encajaba
      }
    }
  }

  function contenido(c: Celda, campo: BasesField, r: BasesRecord): JSX.Element | string {
    if (editando?.registro.id === r.id && editando.campo.id === campo.id) {
      const comun = {
        id: `ed-${c.fila}-${c.col}`,
        'aria-label': campo.name,
        onKeyDown: (e: KeyboardEvent) => void alPulsarEditor(e, c),
        onBlur: (e: FocusEvent) => {
          if (!(e.currentTarget as HTMLElement).dataset.resuelto) void confirmar();
        },
        // Con el dedo el campo mide 44, y lo que crece lo devuelve en margen: al abrirlo,
        // la fila se queda en su alto, como en Fyne, que lo pone encima de la celda.
        class: 'pointer-coarse:-my-2.5',
      };
      if (campo.kind === 'select') {
        return (
          <Select
            size="sm"
            {...comun}
            value={borrador}
            onChange={(e) => setBorrador(e.currentTarget.value)}
          >
            <option value="" />
            {opcionesDeSelect(
              campo,
              typeof r.data[campo.id] === 'string' ? (r.data[campo.id] as string) : '',
            ).map((o) => (
              <option key={o} value={o}>
                {o}
              </option>
            ))}
          </Select>
        );
      }
      return (
        <Input
          size="sm"
          {...comun}
          type={TIPO_DE_INPUT[campo.kind] ?? 'text'}
          inputMode={MODO_DE_ENTRADA[campo.kind]}
          value={borrador}
          onInput={(e) => setBorrador(e.currentTarget.value)}
        />
      );
    }
    if (campo.kind === 'checkbox') {
      return (
        <Checkbox
          tabIndex={-1}
          checked={r.data[campo.id] === true}
          aria-label={campo.name}
          disabled={!puedeEditar}
          class="border-border-strong accent-primary pointer-events-none h-4 w-4"
          onChange={() => undefined}
        />
      );
    }
    if (campo.kind === 'attachment') {
      const nombres = (r.attachments?.[campo.id] ?? []).map((a) => a.name).join(', ');
      return (
        <span class="block max-w-[var(--ancho,18rem)] break-words whitespace-normal">
          {nombres}
        </span>
      );
    }
    if (campo.kind === 'link') {
      const nombres = nombresDeEnlace(r, campo, p.etiquetas);
      const abrir = p.onAbrirEnlazado;
      if (!abrir)
        return (
          <span class="block max-w-[var(--ancho,18rem)] break-words whitespace-normal">
            {nombres.join(', ')}
          </span>
        );
      // tabIndex -1, como el enlace de una URL: la parada de la rejilla es la celda. Con el
      // teclado se abre desde la ficha.
      return (
        <span class="flex max-w-[var(--ancho,18rem)] flex-wrap gap-x-2 gap-y-1">
          {enlacesDe(r, campo).map((id, i) => (
            <button
              key={id}
              type="button"
              tabIndex={-1}
              class="text-primary-text cursor-pointer text-start break-words whitespace-normal underline-offset-2 hover:underline"
              title={t('record.openLinked', { name: nombres[i]! })}
              onClick={(e) => {
                e.stopPropagation();
                abrir(campo, id);
              }}
              onDblClick={(e) => e.stopPropagation()}
            >
              {nombres[i]}
            </button>
          ))}
        </span>
      );
    }
    if (campo.kind === 'select' || campo.kind === 'multiselect') {
      const valor = r.data[campo.id];
      const opciones = Array.isArray(valor)
        ? valor
        : typeof valor === 'string' && valor
          ? [valor]
          : [];
      return (
        <span class="flex max-w-[var(--ancho,18rem)] flex-wrap gap-1">
          {opciones.map((opcion) => (
            <InsigniaOpcion key={opcion} t={t} campo={campo} opcion={opcion} />
          ))}
        </span>
      );
    }
    const texto = textoVisible(campo, r.data[campo.id]);
    const href = enlaceDeValor(campo, r.data[campo.id]);
    if (href) {
      // tabIndex -1: la celda es la parada de tabulación de la rejilla; el enlace se abre
      // con el ratón o desde la ficha.
      return (
        <a
          href={href}
          tabIndex={-1}
          {...(campo.kind === 'url' ? { target: '_blank', rel: 'noopener noreferrer' } : {})}
          class="text-primary block max-w-[var(--ancho,18rem)] break-all whitespace-normal underline-offset-2 hover:underline"
          onClick={(e) => e.stopPropagation()}
        >
          {texto}
        </a>
      );
    }
    const valoracion = r.data[campo.id];
    if (campo.kind === 'rating' && typeof valoracion === 'number') {
      // role="img": un aria-label en un <span> sin rol no se anuncia, y las estrellas
      // sueltas se leerían una a una. Sin valor no hay nada que anunciar.
      return (
        <span
          role="img"
          class="text-warning-text tracking-wider"
          aria-label={t('field.ratingValue', { n: String(valoracion) })}
        >
          {texto}
        </span>
      );
    }
    return (
      <span class="block max-w-[var(--ancho,18rem)] break-words whitespace-normal">{texto}</span>
    );
  }

  if (campos.length === 0) {
    // Sin campos no hay rejilla que pintar: solo el paso siguiente, si es suyo darlo.
    const onNuevoCampo = p.onNuevoCampo;
    return (
      <VacioGuiado
        t={t}
        vacio={vacioDe('sinCampos', { esquema: !!onNuevoCampo, escribir: puedeEditar })}
        acciones={onNuevoCampo ? { anadirCampo: onNuevoCampo } : {}}
      />
    );
  }

  const menuCampo = (c: BasesField): JSX.Element | null => {
    const onCampo = p.onCampo;
    if (!onCampo && !ajustes) return null;
    const ancho = anchoDe(c);
    const cambiarAncho = (paso: number): void =>
      ajustes?.onAncho(c, acotarAncho((ancho ?? ANCHO_DE_PARTIDA) + paso));
    const etiqueta = t('field.actions', { name: c.name });
    return (
      <Dropdown
        // La diana de 44 del dedo ocupa el relleno de la cabecera, sin hacerla más alta.
        class="shrink-0 pointer-coarse:-my-2.5"
        align={esNumerico(c) ? 'end' : 'start'}
        label={etiqueta}
        trigger={(props) => (
          <IconButton
            {...props}
            size="sm"
            label={etiqueta}
            showTitle
            data-menu-campo={c.id}
            {...(p.onMoverCampo
              ? {
                  'aria-keyshortcuts': 'Alt+ArrowLeft Alt+ArrowRight',
                  onKeyDown: (e: KeyboardEvent) => {
                    if (!e.altKey || (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight')) return;
                    e.preventDefault();
                    // En una página de derecha a izquierda, «izquierda» es avanzar.
                    const rtl = getComputedStyle(e.currentTarget as Element).direction === 'rtl';
                    mover(c, (e.key === 'ArrowLeft') !== rtl ? -1 : 1);
                  },
                }
              : {})}
          >
            <Icon name="chevronDown" size={14} />
          </IconButton>
        )}
      >
        {(cerrar) => (
          <>
            {onCampo ? (
              <>
                <MenuItem
                  size="sm"
                  icon={<Icon name="pen" size={14} />}
                  onClick={() => {
                    cerrar();
                    onCampo('renombrar', c);
                  }}
                >
                  {t('field.rename')}
                </MenuItem>
                {c.kind === 'formula' ? (
                  <MenuItem
                    size="sm"
                    icon={<Icon name="code" size={14} />}
                    onClick={() => {
                      cerrar();
                      onCampo('formula', c);
                    }}
                  >
                    {t('field.editFormula')}
                  </MenuItem>
                ) : null}
                {c.kind === 'select' || c.kind === 'multiselect' ? (
                  <MenuItem
                    size="sm"
                    icon={<Icon name="list" size={14} />}
                    onClick={() => {
                      cerrar();
                      onCampo('opciones', c);
                    }}
                  >
                    {t('field.editChoices')}
                  </MenuItem>
                ) : null}
                {admiteDefecto(c) ? (
                  <MenuItem
                    size="sm"
                    icon={<Icon name="tag" size={14} />}
                    onClick={() => {
                      cerrar();
                      onCampo('defecto', c);
                    }}
                  >
                    {t('field.default')}
                  </MenuItem>
                ) : null}
                {p.onMoverCampo ? (
                  <>
                    <MenuSeparator />
                    <MenuItem
                      size="sm"
                      icon={<Icon name="chevronLeft" size={14} />}
                      disabled={campos[0]?.id === c.id}
                      onClick={() => {
                        cerrar();
                        mover(c, -1);
                      }}
                    >
                      {t('field.moveLeft')}
                    </MenuItem>
                    <MenuItem
                      size="sm"
                      icon={<Icon name="chevronRight" size={14} />}
                      disabled={campos[campos.length - 1]?.id === c.id}
                      onClick={() => {
                        cerrar();
                        mover(c, 1);
                      }}
                    >
                      {t('field.moveRight')}
                    </MenuItem>
                  </>
                ) : null}
              </>
            ) : null}
            {ajustes ? (
              <>
                {onCampo ? <MenuSeparator /> : null}
                {c.kind === 'select' ? (
                  <MenuItem
                    size="sm"
                    icon={<Icon name="highlighter" size={14} />}
                    onClick={() => {
                      cerrar();
                      ajustes.onColor(colorear?.id === c.id ? '' : c.id);
                    }}
                  >
                    {colorear?.id === c.id ? t('grid.colorOff') : t('grid.colorBy')}
                  </MenuItem>
                ) : null}
                <MenuItem
                  size="sm"
                  icon={<Icon name="plus" size={14} />}
                  onClick={() => cambiarAncho(PASO_DE_ANCHO)}
                >
                  {t('grid.wider')}
                </MenuItem>
                <MenuItem
                  size="sm"
                  icon={<Icon name="minus" size={14} />}
                  onClick={() => cambiarAncho(-PASO_DE_ANCHO)}
                >
                  {t('grid.narrower')}
                </MenuItem>
                {ancho !== undefined ? (
                  <MenuItem
                    size="sm"
                    icon={<Icon name="fitWidth" size={14} />}
                    onClick={() => {
                      cerrar();
                      ajustes.onAncho(c, undefined);
                    }}
                  >
                    {t('grid.autoWidth')}
                  </MenuItem>
                ) : null}
              </>
            ) : null}
            {onCampo ? (
              <>
                <MenuSeparator />
                <MenuItem
                  size="sm"
                  danger
                  icon={<Icon name="trash" size={14} />}
                  onClick={() => {
                    cerrar();
                    onCampo('borrar', c);
                  }}
                >
                  {t('field.delete')}
                </MenuItem>
              </>
            ) : null}
          </>
        )}
      </Dropdown>
    );
  };

  // Dónde está cada fila entre las que se ven: con grupos no es su número.
  const sitio = new Map(registros.map((r, i) => [r.id, i]));
  const filaDe = (r: BasesRecord): JSX.Element => {
    const fila = sitio.get(r.id) ?? 0;
    const n = numeros.get(r.id) ?? fila + 1;
    const marcada = seleccion?.marcadas.has(r.id) ?? false;
    // La casilla y su número son una sola diana: con el dedo, 44 × 44 (app.css).
    const Diana = seleccion ? 'label' : 'span';
    return (
      <tr
        key={r.id}
        data-suelta={sueltaEn === fila ? '' : undefined}
        aria-selected={seleccion ? marcada : undefined}
        class={cx(
          colorear && FONDO_DE_FILA[tonoDeOpcion(colorear, String(r.data[colorear.id] ?? ''))],
        )}
      >
        <th
          scope="row"
          class="border-border text-text-muted w-12 border-b px-2 py-2 text-start font-normal"
        >
          <span class="inline-flex items-center gap-1">
            <Diana class="inline-flex items-center gap-1 select-none">
              {seleccion ? (
                <Checkbox
                  aria-label={t('grid.selectRow', { n })}
                  checked={marcada}
                  // `onClick` y no `onChange`: es el que trae la tecla Mayús, y Espacio
                  // también lo dispara.
                  onClick={(e: MouseEvent) => marcarFila(fila, e.shiftKey)}
                />
              ) : null}
              <span aria-hidden="true" class="min-w-4 text-end text-xs tabular-nums">
                {n}
              </span>
            </Diana>
            <span class="sr-only">{t('grid.row', { n: n })}</span>
            <Button
              variant="ghost"
              size="sm"
              iconOnly
              aria-label={t('grid.openRecord', { n: n })}
              title={t('grid.openRecord', { n: n })}
              leadingIcon={<Icon name="maximizar" size={14} />}
              onClick={() => p.onAbrir(r)}
            />
            {p.onComentar ? (
              <Button
                variant="ghost"
                size="sm"
                iconOnly
                aria-label={t('comments.open', {
                  name: t('grid.row', { n: n }),
                })}
                leadingIcon={<Icon name="comment" size={14} />}
                onClick={() => p.onComentar?.(r)}
              />
            ) : null}
          </span>
        </th>
        {campos.map((campo, col) => {
          const c = { fila, col };
          const activa = foco.fila === fila && foco.col === col;
          const marcado = abarca > 1 && enRango(rango, c);
          const otros = p.presentes?.get(`${r.id}:${campo.id}`);
          return (
            <td
              key={campo.id}
              tabIndex={activa ? 0 : -1}
              data-fila={fila}
              data-col={col}
              aria-selected={marcado || undefined}
              style={medida(campo)}
              class={`sytue-focus-ring-inset border-border text-text min-w-36 border-b px-3 py-2 align-middle ${esNumerico(campo) ? 'text-end tabular-nums' : ''} ${otros ? 'ring-primary relative ring-2 ring-inset' : ''} ${sueltaEn === fila || marcado ? 'bg-selected' : ''}`}
              onFocus={() => {
                setFoco(c);
                p.onFoco?.(r, campo);
              }}
              onMouseDown={(e: MouseEvent) => {
                if (editando || e.button !== 0) return;
                if (e.shiftKey) {
                  // Sin esto se seleccionaría el texto de en medio.
                  e.preventDefault();
                  setAncla(ancla ?? foco);
                  enfocar(c);
                } else if (ancla) setAncla(null);
              }}
              onKeyDown={(e) => alPulsarCelda(e, c)}
              onPaste={(e) => alPegar(e, c)}
              onCopy={(e) => alCopiar(e, c)}
              onDragOver={(e: DragEvent) => {
                const que = aceptaSoltar(e);
                if (!que) return;
                e.preventDefault();
                if (e.dataTransfer) e.dataTransfer.dropEffect = 'copy';
                setSueltaEn(que === 'ficheros' ? fila : null);
              }}
              onDrop={(e: DragEvent) => alSoltar(e, c)}
              onDblClick={() => empezarEdicion(c)}
            >
              {contenido(c, campo, r)}
              {otros ? (
                <span class="bg-selected text-primary-text ml-2 inline-block max-w-32 truncate rounded px-1 align-middle text-xs">
                  <span aria-hidden="true">{otros.join(', ')}</span>
                  <span class="sr-only">{t('rt.inCell', { names: otros.join(', ') })}</span>
                </span>
              ) : null}
            </td>
          );
        })}
        {p.onNuevoCampo ? <td class="border-border border-b" aria-hidden="true" /> : null}
      </tr>
    );
  };

  return (
    <div class="flex min-h-0 flex-col gap-2">
      {/* La ayuda de teclado no dice nada en una pantalla táctil —ahí se toca la celda o
          se abre la ficha de la fila— y se queda solo para el lector (`aria-describedby`),
          como en la app nativa. Que no se pueda cambiar, en cambio, se dice siempre. */}
      <div class="flex flex-wrap items-center gap-2 pointer-fine:min-h-8">
        <p
          class={cx(
            'text-text-muted text-xs',
            abarca > 1 ? 'sr-only' : puedeEditar && 'pointer-coarse:sr-only',
          )}
          id="ayuda-rejilla"
        >
          {puedeEditar ? t('grid.help') : t('grid.readOnly')}
        </p>
        {/* Lo que se hace con un rango, a la vista: en su sitio para no mover la tabla. */}
        {abarca > 1 ? (
          <>
            <span class="text-text text-xs font-medium tabular-nums" role="status">
              {t('grid.rangeCount', { n: abarca })}
            </span>
            <Button variant="ghost" size="sm" onClick={() => void copiarRango()}>
              {t('formlink.copy')}
            </Button>
            {puedeEditar && rango.hasta.fila > rango.desde.fila ? (
              <Button variant="ghost" size="sm" onClick={() => void aplicarAlRango(planDeRelleno)}>
                {t('grid.fillDown')}
              </Button>
            ) : null}
          </>
        ) : null}
      </div>
      {p.hayAntes ? (
        <div>
          <Button variant="ghost" size="sm" onClick={p.onAntes}>
            {t('grid.loadPrevious')}
          </Button>
        </div>
      ) : null}
      {avisoPegado ? (
        <p class="text-warning-text text-sm" data-aviso-pegado>
          {avisoPegado}
        </p>
      ) : null}
      <div
        class={`bases-grid-scroll border-border bg-surface max-w-full overflow-auto rounded-lg border ${sueltaEn !== null ? 'ring-primary ring-2' : ''}`}
        data-scroll-x
        data-soltando={sueltaEn !== null ? '' : undefined}
        onDragLeave={(e: DragEvent) => {
          // Solo al salir de la rejilla, no al pasar de una celda a otra.
          const a = e.relatedTarget as Node | null;
          if (!a || !(e.currentTarget as HTMLElement).contains(a)) setSueltaEn(null);
        }}
      >
        <table
          ref={tabla}
          role="grid"
          aria-label={t('grid.label', { table: p.nombreTabla })}
          aria-describedby="ayuda-rejilla"
          aria-multiselectable="true"
          aria-rowcount={
            p.hayMas || p.hayAntes
              ? -1
              : registros.length + (secciones?.length ?? 0) + 1 + (p.resumen ? 1 : 0)
          }
          aria-colcount={campos.length + (p.onNuevoCampo ? 2 : 1)}
          aria-readonly={!puedeEditar}
          // Con una columna ajustada la tabla no se estira: repartiría lo que sobra entre
          // todas y ninguna mediría lo que se le ha dado.
          class={cx(
            'bases-grid min-w-max border-separate border-spacing-0 text-sm',
            hayAnchos ? '' : 'w-full',
          )}
        >
          <thead class="bg-bg-subtle">
            <tr>
              <th scope="col" class="border-border w-12 border-b px-2 py-3 text-start">
                {seleccion ? (
                  // La diana del dedo ocupa el relleno de la cabecera, sin hacerla más alta.
                  <label class="inline-flex items-center pointer-coarse:-my-3">
                    <Checkbox
                      aria-label={t('grid.selectAll')}
                      checked={
                        registros.length > 0 && registros.every((r) => seleccion.marcadas.has(r.id))
                      }
                      disabled={registros.length === 0}
                      onChange={(e) => {
                        setAnclaFila(-1);
                        seleccion.onMarcar(
                          new Set(e.currentTarget.checked ? registros.map((r) => r.id) : []),
                        );
                      }}
                    />
                  </label>
                ) : null}
                <span class="sr-only">{t('grid.rowCol')}</span>
              </th>
              {campos.map((c) => (
                <th
                  key={c.id}
                  scope="col"
                  style={medida(c)}
                  class={`border-border text-text relative border-b px-3 py-3 font-semibold whitespace-nowrap ${esNumerico(c) ? 'text-end' : 'text-start'} ${p.onMoverCampo ? 'cursor-grab' : ''} ${arrastrado === c.id ? 'opacity-50' : ''} ${sobre === c.id && arrastrado !== c.id ? 'bg-selected' : ''}`}
                  {...(p.onMoverCampo
                    ? {
                        draggable: true,
                        'data-campo': c.id,
                        onDragStart: (e: DragEvent) => {
                          e.dataTransfer?.setData('text/plain', c.id);
                          if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
                          setArrastrado(c.id);
                        },
                        onDragOver: (e: DragEvent) => {
                          if (!arrastrado) return;
                          e.preventDefault();
                          setSobre(c.id);
                        },
                        onDragLeave: () => setSobre((s) => (s === c.id ? null : s)),
                        onDrop: (e: DragEvent) => {
                          e.preventDefault();
                          const de = campos.find((x) => x.id === arrastrado);
                          setArrastrado(null);
                          setSobre(null);
                          if (de && de.id !== c.id) {
                            p.onMoverCampo?.(de, c);
                            setAviso(t('field.moved', { name: de.name, n: campos.indexOf(c) + 1 }));
                          }
                        },
                        onDragEnd: () => {
                          setArrastrado(null);
                          setSobre(null);
                        },
                      }
                    : {})}
                >
                  <span class={`flex items-center gap-2 ${esNumerico(c) ? 'justify-end' : ''}`}>
                    {/* En una columna estrecha manda el nombre: el icono solo repite el tipo. */}
                    {(anchoDe(c) ?? Infinity) >= ANCHO_CON_ICONO ? (
                      <Icon
                        name={ICONO_DE_TIPO[c.kind]}
                        size={15}
                        class="text-text-muted shrink-0"
                      />
                    ) : null}
                    <span class="max-w-72 min-w-0 truncate" title={c.name}>
                      {c.name}
                    </span>
                    <span class="sr-only"> · {t(`field.kind.${c.kind}`)}</span>
                    {menuCampo(c)}
                  </span>
                  {ajustes ? (
                    // El borde que se arrastra es del ratón: con el dedo o el teclado, lo
                    // mismo está en el menú de la columna.
                    <span
                      aria-hidden="true"
                      data-ajustar-ancho={c.id}
                      class="hover:bg-primary absolute inset-y-0 end-0 w-1.5 cursor-col-resize touch-none pointer-coarse:hidden"
                      // Sin esto, arrastrar el borde movería la columna entera.
                      draggable
                      onDragStart={(e: DragEvent) => {
                        e.preventDefault();
                        e.stopPropagation();
                      }}
                      onPointerDown={(e: PointerEvent) => {
                        const th = (e.currentTarget as HTMLElement).closest('th')!;
                        const px = acotarAncho(th.getBoundingClientRect().width);
                        const signo = getComputedStyle(th).direction === 'rtl' ? -1 : 1;
                        tirar.iniciarArrastre(e, { campo: c, px, signo });
                      }}
                      onPointerMove={tirar.onPointerMove}
                      onPointerUp={tirar.onPointerUp}
                      onPointerCancel={tirar.onPointerCancel}
                      onLostPointerCapture={tirar.onLostPointerCapture}
                      onDblClick={() => ajustes.onAncho(c, undefined)}
                    />
                  ) : null}
                </th>
              ))}
              {p.onNuevoCampo ? (
                <th scope="col" class="border-border w-12 border-b px-2 py-2 text-start">
                  <IconButton
                    size="sm"
                    class="pointer-coarse:-my-2.5"
                    label={t('field.add')}
                    showTitle
                    onClick={p.onNuevoCampo}
                  >
                    <Icon name="plus" size={14} />
                  </IconButton>
                </th>
              ) : null}
            </tr>
          </thead>
          <tbody>
            {secciones && agrupar
              ? secciones.map((g) => {
                  const plegado = agrupar.plegadas.includes(g.valor);
                  const nombre = g.valor === SIN_VALOR ? t('board.noValue') : g.valor;
                  return [
                    <tr key={`grupo:${g.valor}`} data-grupo={g.valor} class="bases-grupo">
                      <th
                        scope="rowgroup"
                        colSpan={campos.length + (p.onNuevoCampo ? 2 : 1)}
                        class="border-border border-b px-2 py-1 text-start"
                      >
                        <button
                          type="button"
                          aria-expanded={!plegado}
                          class="sytue-focus-ring sticky start-2 inline-flex cursor-pointer items-center gap-2 rounded-sm px-1 py-1"
                          onClick={() => agrupar.onPlegar(g.valor)}
                        >
                          <Icon name={plegado ? 'chevronRight' : 'chevronDown'} size={14} />
                          <Badge tone={tonoDeOpcion(agrupar.campo, g.valor)}>{nombre}</Badge>
                          <span class="text-text-muted text-xs font-medium tabular-nums">
                            {g.registros.length}
                          </span>
                        </button>
                      </th>
                    </tr>,
                    ...(plegado ? [] : g.registros.map(filaDe)),
                  ];
                })
              : registros.map(filaDe)}
          </tbody>
          {p.resumen ? (
            <tfoot class="bg-bg-subtle" data-pie-resumen>
              <tr>
                <th
                  scope="row"
                  class="text-text-muted px-2 py-2 text-start text-xs font-medium whitespace-nowrap tabular-nums"
                >
                  {recuento(p.resumen, t)}
                </th>
                {campos.map((campo) => {
                  const calculo = ajustes?.calculos[campo.id];
                  const pie = pieDeColumna(
                    campo,
                    p.resumen?.fields[campo.id],
                    t,
                    undefined,
                    calculo,
                  );
                  const rotulo = t('summary.calcOf', { name: campo.name });
                  return (
                    <td
                      key={campo.id}
                      class={`text-text-muted px-3 py-2 text-xs whitespace-nowrap tabular-nums ${esNumerico(campo) ? 'text-end' : ''}`}
                      {...(pie?.detalle ? { title: pie.detalle } : {})}
                    >
                      {ajustes ? (
                        <Dropdown
                          align={esNumerico(campo) ? 'end' : 'start'}
                          label={rotulo}
                          trigger={(props) => (
                            <button
                              {...props}
                              type="button"
                              aria-label={`${rotulo}${pie ? ` · ${pie.texto}` : ''}`}
                              class="hover:bg-border sytue-focus-ring inline-flex cursor-pointer items-center gap-1 rounded-sm px-1 py-0.5"
                            >
                              {pie?.texto ?? '—'}
                              <Icon name="chevronDown" size={12} />
                            </button>
                          )}
                        >
                          {(cerrar) =>
                            calculosDe(campo).map((x) => {
                              const actual = calculo ?? calculosDe(campo)[0];
                              return (
                                <MenuItem
                                  key={x}
                                  size="sm"
                                  role="menuitemradio"
                                  aria-checked={actual === x}
                                  icon={
                                    <span class="inline-flex w-3.5">
                                      {actual === x ? <Icon name="check" size={14} /> : null}
                                    </span>
                                  }
                                  onClick={() => {
                                    cerrar();
                                    ajustes.onCalculo(campo, x);
                                  }}
                                >
                                  {t(`summary.calc.${x}`)}
                                </MenuItem>
                              );
                            })
                          }
                        </Dropdown>
                      ) : pie ? (
                        pie.texto
                      ) : null}
                      {pie?.detalle ? <span class="sr-only"> · {pie.detalle}</span> : null}
                    </td>
                  );
                })}
                {p.onNuevoCampo ? <td aria-hidden="true" /> : null}
              </tr>
            </tfoot>
          ) : null}
        </table>
      </div>
      {vacio ? (
        <VacioGuiado
          t={t}
          compact
          vacio={vacio}
          acciones={{
            anadirRegistro: p.onNuevo,
            ...(p.onVerTodos ? { verTodos: p.onVerTodos } : {}),
          }}
        />
      ) : null}
      <div class="flex flex-wrap items-center gap-2">
        {/* Con la tabla vacía, «Añadir registro» ya es la acción del estado vacío. */}
        {puedeEditar && !(vacio && !p.recorte) ? (
          <Button
            variant="secondary"
            size="sm"
            leadingIcon={<Icon name="plus" size={14} />}
            onClick={p.onNuevo}
          >
            {t('grid.addRecord')}
          </Button>
        ) : null}
        {p.hayMas ? (
          <Button variant="ghost" size="sm" onClick={p.onMas}>
            {t('grid.loadMore')}
          </Button>
        ) : null}
      </div>
      <p class="sr-only" role="status" aria-live="polite">
        {aviso}
      </p>
    </div>
  );
}
