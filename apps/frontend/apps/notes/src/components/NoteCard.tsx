/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * NoteCard — UNA nota del lienzo, sea del tipo que sea.
 *
 * Un solo componente para los doce tipos y no doce componentes: lo que cambia
 * entre una nota de texto y un evento vinculado es el CUERPO; el marco, el menú,
 * las etiquetas, el arrastre y el foco son idénticos, y separarlos habría dejado
 * doce copias de la parte que de verdad importa.
 *
 * Editar es pulsar la nota, como una ficha de papel: no hay «modo edición» ni
 * botón de lápiz. Se guarda AL SALIR, se salga como se salga: Escape, Ctrl/Cmd+Enter
 * o llevando el foco a otra parte. Antes Escape descartaba en silencio y un párrafo
 * entero se perdía por pulsarlo por costumbre (medido el 2026-09-09); una ficha de
 * papel no se borra sola, y aquí tampoco.
 */
import type { JSX } from 'preact';
import { colorDeUsuario } from '@sytue/config';
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'preact/hooks';
import {
  Badge,
  IconButton,
  Icon,
  MenuItem,
  MenuSeparator,
  cx,
  withBase,
  Checkbox,
  useUltimo,
  formatBytes,
  copiarAlPortapapeles,
  useToast,
} from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import type { Note, NoteLink, Reminder } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import { Glyph, type GlyphName } from './glyphs.js';
import { MenuDeAcciones } from './MenuDeAcciones.js';
import { conAnclas, destinoInterno, urlDeNota, type DestinoInterno } from '../client/enlaces.js';
import { markdownParaCopiar, textoParaCopiar } from '../client/copiarNota.js';
import { conHashtags, conMenciones } from '../client/hashtags.js';
import type { FuentesDeEnlace } from './LinkTool.js';
import { RichText, type RichTextProps } from './RichText.js';
import { numerarCodigo } from './bloques.js';
import {
  adjuntosDe,
  descargaDe,
  leerAdjuntos,
  losQueCaben,
  pieDe,
  pintarAdjuntos,
} from './adjuntos-texto.js';
import { convertirNota, resumenNota, terminada, vecesTrasladada } from '../client/diario.js';
import { rotuloRecordatorio, yaPaso } from '../client/recordatorios.js';
import { textoDeNota } from '../client/extracto.js';
import { useVistaPreviaEnlaces, type VistaPrevia } from './VistaPreviaEnlace.js';
import { alternarCasilla, alternarPlegado, liPlegable } from '../client/en-nota.js';
import { MAX_CASILLAS, casillasATareas, nivelDeCorte } from '../client/partes.js';
import {
  CLAVE_PLANTILLA,
  CLAVE_PROTEGIDA,
  conMarca,
  estaMarcada,
  estaProtegida,
} from '../client/marcas.js';
import { IndiceDeNota } from './IndiceDeNota.js';
import { VisorDeImagen, type ImagenDelVisor } from './VisorDeImagen.js';

/**
 * Lo que se espera a que pare el teclado antes de guardar solo.
 *
 * 400 ms y no un segundo largo: escribiendo a 60 ppm hay unos 200 ms entre
 * tecla y tecla, asi que esto guarda en cuanto se levanta la vista del teclado
 * —al terminar una palabra, al pensar la siguiente frase—, que es cuando la
 * gente da por hecho que ya esta guardado.
 */
const PAUSA_DE_AUTOGUARDADO_MS = 400;

/**
 * Y un techo, porque la pausa sola no basta: quien escribe seguido puede no
 * dejar NUNCA un hueco de 400 ms, y con solo el debounce se pasaria media nota
 * sin que saliera un byte. Pasados dos segundos desde el primer cambio sin
 * guardar, se guarda aunque las teclas sigan cayendo.
 */
const ESPERA_MAXIMA_MS = 2_000;

/**
 * Cuánto falta para el próximo autoguardado: la pausa normal, o lo que quede
 * del techo si ya se acerca. Se recalcula en cada tecla, así que la cuenta
 * corre desde el primer cambio sin guardar y NO se reinicia al seguir
 * escribiendo, que es lo que hace que el techo sirva de algo.
 */
export function esperaDeAutoguardado(sucioDesde: number, ahora: number): number {
  return Math.min(PAUSA_DE_AUTOGUARDADO_MS, Math.max(0, sucioDesde + ESPERA_MAXIMA_MS - ahora));
}

export interface NoteAttachment {
  id: string;
  name: string;
  size: number;
  type: string;
  dataUrl: string;
}

interface Props {
  t: T;
  note: Note;
  diario?: boolean;
  /** Profundidad de la nota dentro de su sublista (0 en la raíz); solo en filas. */
  nivel?: number;
  /** Contenido en claro de una nota cifrada, ya descifrado por el lienzo. */
  claro?: { title: string; content: string; data?: Record<string, unknown> } | null;
  /** El cuaderno está cifrado y todavía bloqueado. */
  bloqueado?: boolean;
  seleccionada: boolean;
  soloLectura?: boolean;
  /** La tarjeta llena su hueco (vista de árbol): el cuerpo crece con ella, para
   *  que se pueda pulsar en cualquier punto y no solo en las primeras líneas. */
  llenar?: boolean;
  onSelect: () => void;
  onChange: (
    patch: {
      /** Convertir en tarea o en texto (`convertirNota`). */
      kind?: 'text' | 'todo';
      title?: string;
      content?: string;
      checked?: boolean;
      cancelled?: boolean;
      data?: Record<string, unknown>;
    },
    opts?: { fusion?: string },
  ) => void;
  onDelete: () => void;
  onDuplicate: () => void;
  /** «Mover a otro cuaderno…»; sin él no se ofrece (cuaderno cifrado, o único). */
  onMoveTo?: (() => void) | undefined;
  /** «Posponer…» de una tarea: la lleva a otro día con lo que cuelga de ella. */
  onPostpone?: (() => void) | undefined;
  /** «Exportar…»: descarga esta nota sola. */
  onExport?: (() => void) | undefined;
  onTogglePin: () => void;
  onShare?: () => void;
  onTags: () => void;
  /** Abre «qué apunta aquí». Es la vuelta de la referencia entre notas. */
  onBacklinks: () => void;
  /** «Información»: palabras, caracteres, lectura, fechas y cuaderno (NoteInfo.tsx). */
  onInfo?: (() => void) | undefined;
  /** Historial de versiones: verlas y volver a una (VersionesNota.tsx). */
  onVersions?: (() => void) | undefined;
  /** Nueva nota dentro de esta (anidada). */
  onNuevaDentro?: (() => void) | undefined;
  /** Sacar nota de su grupo / nota padre. */
  onSacar?: (() => void) | undefined;
  /** Configurar icono predefinido. */
  onIcon?: (() => void) | undefined;
  /** Mi recordatorio en esta nota, si lo tiene: el indicador de la cabecera. */
  recordatorio?: Reminder | undefined;
  /** «Recordatorio…»: ponerlo, cambiarlo o quitarlo. */
  onReminder?: (() => void) | undefined;
  /**
   * «Compartir con personas»: solo en las notas de quien la escribió. Lleva su rótulo
   * porque es del catálogo común (@sytue/i18n), no del de Notes.
   */
  compartir?: { rotulo: string; onClick: () => void } | undefined;
  /**
   * Sin el menú «Más»: una nota que alguien me ha compartido con edición. Se cambia su
   * título y su contenido, y nada más —fijar, mover, borrar… son de su dueña—.
   */
  sinMenu?: boolean;
  /** Empieza a mover o reordenar desde el asa, con ratón, dedo o lápiz. */
  arrastre?: {
    disabled?: boolean;
    onPointerDown: (e: PointerEvent) => void;
    onPointerMove: (e: PointerEvent) => void;
    onPointerUp: (e: PointerEvent) => void;
    onPointerCancel: (e: PointerEvent) => void;
    onLostPointerCapture: (e: PointerEvent) => void;
  };
  /** Notas y títulos que la herramienta de enlaces del editor puede ofrecer. */
  enlaces?: FuentesDeEnlace;
  /** Un enlace a otra nota, pulsado en el cuerpo: navegar sin recargar. */
  onNavigate?: (d: DestinoInterno) => void;
  /** «Añadir al calendario»: un evento de Sytue Calendar enlazado a la nota. */
  onCrearEvento?: (() => void) | undefined;
  /** «Llevar a una nota nueva» lo seleccionado en el editor (RichText.tsx). */
  onNotaNueva?: RichTextProps['onNotaNueva'];
  /** «Dividir por sus títulos» y «Convertir las casillas en tareas» (useVariasNotas.ts). */
  onDividir?: (() => void) | undefined;
  onPasarCasillas?: (() => void) | undefined;
  /** Quitar un adjunto con su «Deshacer»; sin él se quita y ya. */
  onQuitarAdjunto?: ((a: NoteAttachment) => void) | undefined;
  /** Recién creada desde «Ir a»: se abre ya escribiendo. */
  escribir?: boolean | undefined;
  /** El estado por el que se filtra el cuaderno; con `onFiltrarEstado`, las etiquetas filtran. */
  estadoFiltrado?: string | null | undefined;
  onFiltrarEstado?: ((stateId: string) => void) | undefined;
}

/** Icono de cada tipo de nota, para el rótulo de las que no son texto. */
const GLIFO: Partial<Record<Note['kind'], GlyphName>> = {
  link: 'link',
  image: 'image',
  file: 'file',
  drive: 'file',
  doc: 'file',
  event: 'note',
  room: 'link',
  crossref: 'notebook',
  color: 'palette',
  launcher: 'link',
};

/** Un dato de `data` como texto, sin confiar en su forma. */
function texto(data: Note['data'], clave: string): string {
  const v = data?.[clave];
  return typeof v === 'string' ? v : '';
}

/** Clave de `note.data` que estrecha la hoja del árbol al ancho de lectura. */
export const CLAVE_ANCHO_LECTURA = 'reading_width';

/** Clave de `note.data` con las palabras que se quieren escribir en la nota. */
export const CLAVE_OBJETIVO = 'objetivo_palabras';

export function NoteCard({
  t,
  note: rawNote,
  diario = false,
  nivel = 0,
  claro,
  bloqueado,
  seleccionada,
  soloLectura,
  llenar = false,
  onSelect,
  onChange,
  onDelete,
  onDuplicate,
  onMoveTo,
  onPostpone,
  onExport,
  onTogglePin,
  onShare,
  onTags,
  onBacklinks,
  onInfo,
  onVersions,
  onNuevaDentro,
  onSacar,
  onIcon,
  recordatorio,
  onReminder,
  compartir,
  sinMenu = false,
  arrastre,
  enlaces,
  onNavigate,
  onCrearEvento,
  onNotaNueva,
  onDividir,
  onPasarCasillas,
  onQuitarAdjunto,
  escribir = false,
  estadoFiltrado,
  onFiltrarEstado,
}: Props): JSX.Element {
  const note = bloqueado
    ? { ...rawNote, title: '', content: '', data: {} }
    : claro
      ? { ...rawNote, data: claro.data ?? {} }
      : rawNote;
  const [editando, setEditando] = useState(false);
  const tarjetaRef = useRef<HTMLElement>(null);
  const [ancha, setAncha] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const temporizadorRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const estirada = llenar || (editando && ancha);
  const [renombrando, setRenombrando] = useState(false);
  const [tituloBorrador, setTituloBorrador] = useState('');
  const [indiceAbierto, setIndiceAbierto] = useState(false);
  const [borrador, setBorrador] = useState('');

  const titulo = claro ? claro.title : (note.title ?? '');
  const contenido = claro ? claro.content : (note.content ?? '');
  const enlace: NoteLink | undefined = note.links?.[0];
  // Protegida («Proteger nota»): se lee, se mueve y se etiqueta, pero no se cambia hasta
  // quitarle la protección. Una tarea protegida sí se marca: hacerla no cambia lo escrito.
  const protegida = !bloqueado && estaProtegida(note.data);
  const editable =
    !soloLectura && !bloqueado && !protegida && (note.kind === 'text' || note.kind === 'todo');
  const esPlantilla = estaMarcada(note.data, CLAVE_PLANTILLA);
  // Ancho de lectura (D-NOTA-04): la hoja de un árbol va a todo el ancho del panel, que
  // es lo que eligió el dueño; quien quiera líneas de libro la estrecha a 46rem (~80
  // caracteres) con «Ancho de lectura», como el «Full width» de Notion. Es de la nota y
  // va en su `data`, como el icono: viaja con ella a otro dispositivo y, en un cuaderno
  // cifrado, se sella con el resto del contenido.
  const hoja = llenar && !diario;
  const anchoLectura = hoja && note.data?.[CLAVE_ANCHO_LECTURA] === true;
  const alternarAnchoLectura = () => {
    const { [CLAVE_ANCHO_LECTURA]: _previo, ...resto } = note.data ?? {};
    onChange({ data: anchoLectura ? resto : { ...resto, [CLAVE_ANCHO_LECTURA]: true } });
  };
  const objetivo = Number(note.data?.[CLAVE_OBJETIVO]);
  const ponerObjetivo = (palabras: number | null) => {
    const { [CLAVE_OBJETIVO]: _previo, ...resto } = note.data ?? {};
    onChange({ data: palabras ? { ...resto, [CLAVE_OBJETIVO]: palabras } : resto });
  };

  const adjuntos = adjuntosDe(note);

  const alSubirArchivos = (e: Event) => {
    const files = (e.target as HTMLInputElement).files;
    if (!files || files.length === 0) return;
    const caben = losQueCaben(adjuntos, Array.from(files));
    if (caben.length < files.length)
      toast.notify({ tone: 'danger', title: t('editor.attachTooLarge') });
    if (caben.length > 0) void adjuntarArchivos(caben);
    (e.target as HTMLInputElement).value = '';
  };

  /** Los ficheros, a los adjuntos de la nota; devuelve los nuevos, ya con su id. Es lo
   *  que usan «Adjuntar archivos…» y la imagen o el fichero puestos en el texto. */
  const adjuntarArchivos = async (ficheros: File[]): Promise<NoteAttachment[]> => {
    const nuevos = await leerAdjuntos(ficheros);
    const dataActual = note.data ?? {};
    onChange({
      data: {
        ...dataActual,
        attachments: [...adjuntos, ...nuevos],
      },
    });
    return nuevos;
  };

  const eliminarAdjunto = (adj: NoteAttachment) => {
    if (onQuitarAdjunto) {
      onQuitarAdjunto(adj);
      return;
    }
    const dataActual = note.data ?? {};
    onChange({
      data: {
        ...dataActual,
        attachments: adjuntos.filter((a) => a.id !== adj.id),
      },
    });
  };

  const alCambiarRef = useUltimo(onChange);
  const ultimoRef = useUltimo({ borrador, contenido, editando });
  const intentadoRef = useRef<string | null>(null);
  const sesionRef = useRef('');
  const sucioDesdeRef = useRef(0);

  useEffect(() => {
    if (!editando || borrador === contenido) {
      sucioDesdeRef.current = 0;
      return;
    }
    if (borrador === intentadoRef.current) return;
    if (sucioDesdeRef.current === 0) sucioDesdeRef.current = Date.now();
    const espera = esperaDeAutoguardado(sucioDesdeRef.current, Date.now());
    const temporizador = setTimeout(() => {
      sucioDesdeRef.current = 0;
      intentadoRef.current = borrador;
      alCambiarRef.current({ content: borrador }, { fusion: sesionRef.current });
    }, espera);
    temporizadorRef.current = temporizador;
    return () => {
      clearTimeout(temporizador);
      temporizadorRef.current = null;
    };
  }, [borrador, contenido, editando, alCambiarRef]);

  useEffect(
    () => () => {
      const { borrador: b, contenido: c, editando: e } = ultimoRef.current;
      if (e && b !== c) alCambiarRef.current({ content: b }, { fusion: sesionRef.current });
    },
    [alCambiarRef, ultimoRef],
  );

  const empezarAEditar = () => {
    setBorrador(contenido);
    sesionRef.current = `${note.id}:${Date.now()}`;
    setEditando(true);
  };

  // En la hoja de un árbol, una nota VACÍA se abre ya escribiendo: es lo único que se
  // puede hacer con ella, y enseñarla en lectura dejaba un panel en blanco sin decir
  // dónde pulsar. Solo al llegar a la nota (su `id`), no cada vez que se queda vacía:
  // quien borra todo y se va a otra parte no quiere que el editor le robe el foco.
  const abrirVacia = ((llenar && !diario) || escribir) && editable && !contenido;
  const abrirVaciaRef = useUltimo({ abrirVacia, empezarAEditar });
  useEffect(() => {
    if (abrirVaciaRef.current.abrirVacia) abrirVaciaRef.current.empezarAEditar();
  }, [note.id, escribir, abrirVaciaRef]);

  const empezarARenombrar = () => {
    setTituloBorrador(titulo);
    setRenombrando(true);
  };

  const guardarTitulo = () => {
    setRenombrando(false);
    const nuevo = tituloBorrador.trim();
    if (nuevo !== titulo) onChange({ title: nuevo });
  };

  const guardar = () => {
    if (temporizadorRef.current) {
      clearTimeout(temporizadorRef.current);
      temporizadorRef.current = null;
    }
    setEditando(false);
    setAncha(false);
    if (borrador !== contenido) onChange({ content: borrador }, { fusion: sesionRef.current });
  };
  const guardarRef = useUltimo(guardar);
  useEffect(() => {
    if (!editando) return;
    let pulsando = false;
    let salidaPendiente = false;
    let terminada = false;
    let salidaTrasClick: ReturnType<typeof setTimeout> | undefined;
    const terminar = () => {
      if (terminada || !tarjetaRef.current) return;
      terminada = true;
      guardarRef.current();
    };
    const alApoyar = () => {
      pulsando = true;
    };
    const alPulsar = () => {
      pulsando = false;
      if (!salidaPendiente) return;
      salidaPendiente = false;
      // Cerrar antes de mouseup desplaza la siguiente nota bajo el puntero y
      // pierde su click. La acción receptora debe completarse antes del cierre.
      salidaTrasClick = setTimeout(terminar, 0);
    };
    const alCancelar = () => {
      pulsando = false;
      if (salidaPendiente) terminar();
      salidaPendiente = false;
    };
    // El foco puede salir al portal de una herramienta y desde allí ir a otra
    // nota. Seguir sólo el blur del article perdería ese segundo salto.
    const alEnfocar = (e: FocusEvent) => {
      const destino = e.target;
      if (
        !(destino instanceof Element) ||
        !destino.isConnected ||
        destino === document.body ||
        destino === document.documentElement ||
        tarjetaRef.current?.contains(destino)
      ) {
        salidaPendiente = false;
        return;
      }
      if (
        !destino.closest('[data-notes-editor-exit]') &&
        !destino.closest('[data-note-id]') &&
        destino.closest(
          '[role="toolbar"], [data-notes-editor-tools], [role="menu"], [role="dialog"], [role="listbox"]',
        )
      ) {
        salidaPendiente = false;
        return;
      }
      // El candado retira la clave en click: guardar antes conserva la edición
      // donde el navegador sí entrega foco al botón. Su barra no se desplaza.
      if (pulsando && !destino.closest('[data-notes-editor-exit]')) salidaPendiente = true;
      else terminar();
    };
    const alTeclear = (e: KeyboardEvent) => {
      alCancelar();
      if (e.key !== 'Escape' || e.defaultPrevented) return;
      const destino = e.target;
      if (
        !(destino instanceof Element) ||
        destino.closest(
          '[role="menu"], [role="dialog"], [role="listbox"], [aria-expanded="true"][aria-haspopup]',
        )
      )
        return;
      const nota = destino.closest('[data-note-id]');
      if (
        (nota && nota !== tarjetaRef.current) ||
        !destino.closest('[role="toolbar"], [data-notes-editor-tools]')
      )
        return;
      e.preventDefault();
      terminar();
    };
    document.addEventListener('pointerdown', alApoyar, true);
    document.addEventListener('click', alPulsar, true);
    document.addEventListener('pointercancel', alCancelar, true);
    document.addEventListener('focusin', alEnfocar);
    document.addEventListener('keydown', alTeclear);
    return () => {
      terminada = true;
      clearTimeout(salidaTrasClick);
      document.removeEventListener('pointerdown', alApoyar, true);
      document.removeEventListener('click', alPulsar, true);
      document.removeEventListener('pointercancel', alCancelar, true);
      document.removeEventListener('focusin', alEnfocar);
      document.removeEventListener('keydown', alTeclear);
    };
  }, [editando, guardarRef]);

  /**
   * Una línea de texto pasa a ser tarea y una tarea, texto (`convertirNota`). Solo en
   * lo que se puede editar entero: quien tiene una nota solo por compartida cambia su
   * texto y nada más (el servicio no le deja cambiar el tipo), y un separador no es una
   * cosa apuntada. Si se está escribiendo en ella, lo escrito es lo que se convierte.
   */
  const puedeConvertir = editable && !sinMenu && !/^\s*<hr\s*\/?>\s*$/i.test(contenido);
  const convertir = () => {
    const html = editando ? borrador : contenido;
    if (editando) {
      if (temporizadorRef.current) clearTimeout(temporizadorRef.current);
      temporizadorRef.current = null;
      setEditando(false);
      setAncha(false);
    }
    onChange(
      convertirNota({ kind: note.kind === 'todo' ? 'todo' : 'text', title: titulo, content: html }),
    );
  };
  const raya = <span class="notes-stream-bullet" aria-hidden="true" />;

  const glifo =
    note.data?.icon && typeof note.data.icon === 'string' ? (
      <Glyph
        name={note.data.icon as GlyphName}
        size={20}
        class="text-primary-text mt-0.5 shrink-0"
      />
    ) : note.kind === 'todo' ? (
      // El <label> lleva la diana a 44 con el dedo sin mover la casilla: a los lados, lo que
      // la separa del asa y del título.
      <label class="grid shrink-0 cursor-pointer place-items-center pointer-coarse:-m-3 pointer-coarse:p-3">
        <Checkbox
          ringClass="mt-0.5"
          checked={note.checked}
          disabled={soloLectura || bloqueado}
          aria-label={titulo || t('note.newTodo')}
          onChange={(e) => onChange({ checked: (e.target as HTMLInputElement).checked })}
          class="border-border size-5 shrink-0 rounded accent-[var(--sytue-primary)]"
        />
      </label>
    ) : GLIFO[note.kind] ? (
      <Glyph name={GLIFO[note.kind]!} size={20} class="text-text-subtle mt-0.5 shrink-0" />
    ) : null;
  // En el diario un texto sin título es la fila entera: su cuerpo va en la línea del
  // glifo, sin el «Sin título» que se repetiría en cada captura.
  const enLinea = diario && !titulo && note.kind === 'text' && !bloqueado && !renombrando;
  // «Copiar enlace» y «Copiar el texto»: al portapapeles y un aviso que lo dice (o que
  // no se ha podido, que el portapapeles puede negarse).
  const toast = useToast();
  const copiar = async (
    texto: string,
    hecho: 'note.linkCopied' | 'note.textCopied' | 'note.markdownCopied',
  ) => {
    const ok = await copiarAlPortapapeles(texto);
    toast.notify(
      ok ? { tone: 'success', title: t(hecho) } : { tone: 'danger', title: t('note.copyFailed') },
    );
  };
  // El enlace a un título lleva su texto en la URL (`h=`): en un cuaderno cifrado no.
  const copiarEnlaceATitulo =
    enlaces && !enlaces.cifrado
      ? (slug: string) => {
          // El título al que apunta tiene que ser el guardado: lo pendiente sale ya.
          if (editando && borrador !== contenido) {
            if (temporizadorRef.current) clearTimeout(temporizadorRef.current);
            temporizadorRef.current = null;
            sucioDesdeRef.current = 0;
            intentadoRef.current = borrador;
            onChange({ content: borrador }, { fusion: sesionRef.current });
          }
          void copiar(
            urlDeNota(enlaces.publicBase, enlaces.notebookId, note.id, slug),
            'note.linkCopied',
          );
        }
      : undefined;
  // En la hoja de un cuaderno en árbol, el lector tiene contexto inmediato: palabras,
  // tiempo de lectura, avance de tareas internas e índice clicable si hay varios títulos.
  const statsHoja = useMemo(
    () => (hoja && !bloqueado && !editando && contenido ? analizarNota(contenido) : null),
    [hoja, bloqueado, editando, contenido],
  );
  // Un separador (`---`) es solo su raya: sin viñeta y sin editor que abrir.
  const separador = enLinea && !editando && /^\s*<hr\s*\/?>\s*$/i.test(contenido);
  const cuerpo = bloqueado ? (
    <p class="text-text-subtle text-base">{t('crypto.unlockHint')}</p>
  ) : editando ? (
    <RichText
      t={t}
      initialHtml={contenido}
      ariaLabel={titulo || t('note.new')}
      placeholder={t('note.placeholder')}
      onChange={setBorrador}
      onDone={() => guardar()}
      estirado={estirada}
      // La hoja del árbol (`llenar`) y la fila de lista o diario son papel: sin aro.
      sinAro={llenar || diario}
      {...(enlaces ? { enlaces } : {})}
      // Imágenes y ficheros dentro del texto: adjuntos de la nota (adjuntos-texto.ts).
      adjuntos={adjuntos}
      onAdjuntar={adjuntarArchivos}
      nota={note.id}
      plantilla={esPlantilla}
      {...(copiarEnlaceATitulo ? { onCopiarTitulo: copiarEnlaceATitulo } : {})}
      {...(objetivo > 0 ? { objetivo } : {})}
      {...(sinMenu ? {} : { onObjetivo: ponerObjetivo })}
      {...(onNotaNueva ? { onNotaNueva } : {})}
      // La hoja del árbol elige su ancho también desde la barra del editor.
      {...(hoja ? { anchoCompleto: !anchoLectura, onAncho: alternarAnchoLectura } : {})}
    />
  ) : separador ? (
    <hr class="notes-stream-rule" />
  ) : note.kind === 'todo' && !contenido && !seleccionada ? null : (
    <Cuerpo
      t={t}
      note={note}
      contenido={contenido}
      llenar={estirada}
      {...(enlace ? { enlace } : {})}
      {...(enlaces ? { publicBase: enlaces.publicBase } : {})}
      {...(enlaces?.previa ? { previa: enlaces.previa } : {})}
      {...(onNavigate ? { onNavigate } : {})}
      {...(editable
        ? {
            onPlegar: (html: string) => onChange({ content: html }),
            onEdit: empezarAEditar,
          }
        : {})}
    />
  );

  return (
    <article
      ref={tarjetaRef}
      data-note-id={note.id}
      // `article` y no `div`: cada nota es una unidad de contenido independiente y
      // así los lectores de pantalla ofrecen saltar de una a la siguiente.
      //
      // NO es un objetivo de foco: un `article` con `tabIndex` mete una parada de
      // tabulación que no lleva a ninguna acción. La selección —la que usan los
      // atajos de etiqueta— sigue al foco de lo que hay DENTRO: el cuerpo
      // editable, la casilla de la tarea o el menú «…».
      aria-label={titulo || t('note.new')}
      onFocusCapture={onSelect}
      {...(diario && nivel > 0 ? { style: { marginLeft: `${Math.min(nivel, 4) * 1.75}rem` } } : {})}
      class={cx(
        // `min-w-0`: la tarjeta es hija de una rejilla (la hoja de un árbol, una columna
        // del tablero) y el título no parte (`truncate`), así que su ancho mínimo era el
        // del título entero y la columna crecía con él en vez de recortarlo: la nota se
        // salía 73 px de su panel en una tableta y 34 de su columna a 320.
        'group relative flex min-w-0 flex-col gap-1.5 transition-colors duration-150',
        'focus-visible:outline-none',
        // Tres formas: fila (lista y diario), hoja (la nota de un árbol, que llena su
        // panel) y tarjeta (columnas y lienzo libre). Solo la tarjeta lleva borde, y
        // ninguna sombra: lo que separa es el aire.
        diario
          ? 'notes-stream-note'
          : llenar
            ? cx('notes-sheet', anchoLectura && 'notes-sheet--lectura')
            : 'bg-surface border-border-subtle hover:border-border rounded-lg border p-3',
        // La elegida: un fondo en la fila y un anillo fino en la tarjeta. Editando
        // manda el anillo del propio editor, y la hoja es lo único que hay en su panel.
        seleccionada && !editando && diario && 'notes-stream-note--selected',
        seleccionada && !editando && !diario && !llenar && 'ring-primary/50 ring-1',
        // `col-span-full` y no una posición absoluta: así la nota se ensancha
        // dentro de la rejilla, sin taparlo todo ni pelearse con el scroll.
        editando && ancha ? 'col-span-full min-h-[70dvh]' : '',
      )}
    >
      <header class={cx('flex items-start', diario ? 'gap-2' : 'gap-1.5')}>
        {/* UNA asa por nota: reordena, mueve en el lienzo libre y, soltada sobre un día
            de la semana o un cuaderno del árbol, lleva la nota allí. En una fila vive
            en el margen, fuera de la columna, y solo se ve al pasar por encima o con
            el foco —una lista con un asa azul por línea no se leía—; con el dedo (o en
            una ventana sin margen) va en la fila, que es donde no hay «encima». */}
        {arrastre ? (
          <button
            type="button"
            aria-label={`${t('history.move')}: ${titulo || t('note.new')}`}
            title={t('history.move')}
            {...arrastre}
            class={cx(
              'text-text-subtle hover:text-primary-text sytue-focus-ring grid shrink-0 cursor-grab touch-none place-items-center rounded-md select-none active:cursor-grabbing disabled:cursor-wait disabled:opacity-40 pointer-coarse:size-11',
              // Con el dedo el asa mide 44 de alto para cogerla, pero la línea del título
              // mide 24: sin devolver los 20 de más, la cabecera crecía hasta 44 y en el
              // teléfono había más hueco entre el título y el cuerpo de una nota que entre
              // una nota y la siguiente. El margen negativo deja la zona de toque y quita
              // el alto, y la mantiene centrada en la primera línea. Lo mismo el «…».
              'pointer-coarse:-my-2.5',
              diario
                ? 'size-6 opacity-60 transition-opacity duration-150 sm:pointer-fine:absolute sm:pointer-fine:top-1.5 sm:pointer-fine:-left-4 sm:pointer-fine:opacity-0 sm:pointer-fine:group-focus-within:opacity-100 sm:pointer-fine:group-hover:opacity-100'
                : '-mt-0.5 -ml-1 size-6',
            )}
          >
            <Glyph name="drag" size={16} />
          </button>
        ) : null}
        {diario ? (
          // La columna fija de las marcas: cada fila empieza por su glifo en el mismo
          // sitio, y un texto suelto lleva la viñeta.
          <span class="notes-stream-glyph">
            {separador
              ? null
              : (glifo ??
                (puedeConvertir && note.kind === 'text' ? (
                  // La raya de una cosa es su casilla por marcar: pulsarla la hace tarea.
                  <button
                    type="button"
                    class="notes-stream-bullet-btn sytue-focus-ring"
                    title={t('note.toTodo')}
                    aria-label={`${t('note.toTodo')}: ${resumenNota({ title: titulo, content: contenido }, 60) || t('note.new')}`}
                    onClick={convertir}
                  >
                    {raya}
                  </button>
                ) : (
                  raya
                )))}
          </span>
        ) : (
          glifo
        )}

        {enLinea ? (
          <div class={cx('notes-stream-text min-w-0 flex-1', separador && 'flex min-h-[24px]')}>
            {cuerpo}
          </div>
        ) : (
          <h3
            class={cx(
              'text-text min-w-0 flex-1 text-base break-words',
              // En una fila el título es el texto de la nota, no un encabezado.
              diario ? 'font-normal' : 'font-medium',
              llenar && !diario && 'notes-sheet-title',
              terminada(note) && 'text-text-muted line-through',
            )}
          >
            {bloqueado ? (
              <span class="text-text-subtle inline-flex items-center gap-1">
                <Icon name="lock" size={16} /> {t('crypto.locked')}
              </span>
            ) : renombrando ? (
              <input
                type="text"
                value={tituloBorrador}
                // eslint-disable-next-line jsx-a11y/no-autofocus -- al renombrar, el campo toma el foco
                autoFocus
                maxLength={200}
                placeholder={t('note.titlePlaceholder')}
                aria-label={t('note.rename')}
                onInput={(e) => setTituloBorrador((e.target as HTMLInputElement).value)}
                onBlur={guardarTitulo}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    guardarTitulo();
                  } else if (e.key === 'Escape') {
                    e.preventDefault();
                    setRenombrando(false);
                  }
                }}
                class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-1.5 py-0.5 text-base font-medium"
              />
            ) : soloLectura || protegida ? (
              titulo || (enlace?.label ?? '')
            ) : (
              // Pulsar el título lo edita, que es donde todo el mundo lo intenta
              // primero. `button` y no un `div` con onClick: así llega con el
              // teclado y se anuncia como lo que es.
              <button
                type="button"
                onClick={empezarARenombrar}
                title={t('note.rename')}
                class={cx(
                  'sytue-focus-ring -mx-1 max-w-full truncate rounded-sm px-1 text-left hover:bg-[var(--sytue-bg-subtle)]',
                  // 44 con el dedo sin que la línea crezca, como el asa y el «…».
                  'pointer-coarse:-my-[11px] pointer-coarse:min-w-[max(44px,2.75rem)] pointer-coarse:py-[11px]',
                  // El `line-through` del `<h3>` no llega a un botón (inline-block).
                  terminada(note) && 'text-text-muted line-through',
                )}
              >
                {titulo || (enlace?.label ?? t('note.untitled'))}
              </button>
            )}
          </h3>
        )}

        {vecesTrasladada(note) > 0 && !terminada(note) ? (
          <span
            class="notes-carry"
            title={
              typeof note.data?.['carried_from'] === 'string'
                ? t('task.carriedFrom', { date: note.data['carried_from'] })
                : undefined
            }
          >
            {t('task.carried', { count: vecesTrasladada(note) })}
          </span>
        ) : null}

        {note.pinned ? (
          <Glyph
            name="pin"
            size={16}
            class="text-primary-text mt-1 shrink-0"
            aria-label={t('note.pin')}
          />
        ) : null}

        {protegida ? (
          <Icon
            name="lock"
            size={16}
            class="text-text-subtle mt-1 shrink-0"
            aria-label={t('note.protected')}
          />
        ) : null}

        {recordatorio ? (
          <RecordatorioEnFila
            t={t}
            r={recordatorio}
            {...(onReminder ? { onClick: onReminder } : {})}
          />
        ) : null}

        {editando ? (
          <button
            type="button"
            // Igual que la barra de formato: si este botón se lleva el foco, la
            // tarjeta cree que te has ido de la nota y cierra el editor.
            onMouseDown={(e: MouseEvent) => e.preventDefault()}
            onClick={() => setAncha((v) => !v)}
            aria-pressed={ancha}
            title={ancha ? t('note.narrow') : t('note.widen')}
            aria-label={ancha ? t('note.narrow') : t('note.widen')}
            class="text-text-muted hover:text-text hover:bg-bg-subtle sytue-focus-ring rounded-control flex h-7 w-7 shrink-0 items-center justify-center pointer-coarse:-my-2 pointer-coarse:size-11"
          >
            <Glyph name={ancha ? 'outdent' : 'indent'} size={16} />
          </button>
        ) : null}

        {!soloLectura && !sinMenu ? (
          <MenuDeAcciones
            label={t('common.more')}
            align="end"
            trigger={(props) => (
              <IconButton
                {...props}
                label={t('common.more')}
                size="sm"
                // `-my-2.5` con el dedo, como el asa: el «…» mide 44 para tocarlo y no
                // tiene que estirar la cabecera más allá de la línea del título.
                class="opacity-0 transition-opacity duration-150 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:-my-2.5 pointer-coarse:opacity-100"
              >
                <Icon name="ellipsis" size={16} />
              </IconButton>
            )}
          >
            {/* Lo de cada día arriba, organizar en medio y lo que sale de la nota
                (calendario, compartir, exportar) al final: diecisiete entradas seguidas
                no se leían. */}
            <MenuItem onClick={onTogglePin}>
              {note.pinned ? t('note.unpin') : t('note.pin')}
            </MenuItem>
            {onReminder ? <MenuItem onClick={onReminder}>{t('reminder.set')}</MenuItem> : null}
            {note.kind === 'todo' && onPostpone && !terminada(note) ? (
              <MenuItem onClick={onPostpone}>{t('task.postpone')}</MenuItem>
            ) : null}
            {note.kind === 'todo' ? (
              <MenuItem onClick={() => onChange({ cancelled: !note.cancelled_at })}>
                {t(note.cancelled_at ? 'task.reopen' : 'task.cancel')}
              </MenuItem>
            ) : null}
            {puedeConvertir ? (
              <MenuItem onClick={convertir}>
                {t(note.kind === 'todo' ? 'note.toText' : 'note.toTodo')}
              </MenuItem>
            ) : null}
            <MenuItem onClick={onTags}>{t('tags.apply')}</MenuItem>
            <MenuSeparator />
            {protegida ? null : <MenuItem onClick={empezarARenombrar}>{t('note.rename')}</MenuItem>}
            <MenuItem onClick={onDuplicate}>{t('note.duplicate')}</MenuItem>
            {onNuevaDentro ? (
              <MenuItem onClick={onNuevaDentro}>{t('tree.newInside')}</MenuItem>
            ) : null}
            {note.group_id && onSacar ? (
              <MenuItem onClick={onSacar}>{t('tree.unnest')}</MenuItem>
            ) : null}
            {onMoveTo ? <MenuItem onClick={onMoveTo}>{t('note.moveTo')}</MenuItem> : null}
            {onIcon && !protegida ? (
              <MenuItem onClick={onIcon}>{t('note.setIcon')}</MenuItem>
            ) : null}
            {editable ? (
              <EnVariasNotas
                t={t}
                tipo={note.kind}
                html={editando ? borrador : contenido}
                onDividir={onDividir}
                onPasarCasillas={onPasarCasillas}
              />
            ) : null}
            {!bloqueado ? (
              <>
                <MenuItem
                  onClick={() =>
                    onChange({ data: conMarca(note.data, CLAVE_PROTEGIDA, !protegida) })
                  }
                >
                  {t(protegida ? 'note.unprotect' : 'note.protect')}
                </MenuItem>
                {note.kind === 'text' ? (
                  <MenuItem
                    onClick={() => {
                      onChange({ data: conMarca(note.data, CLAVE_PLANTILLA, !esPlantilla) });
                      if (!esPlantilla)
                        toast.notify({ tone: 'success', title: t('template.saved') });
                    }}
                  >
                    {t(esPlantilla ? 'template.unsave' : 'template.save')}
                  </MenuItem>
                ) : null}
              </>
            ) : null}
            {hoja ? (
              <MenuItem onClick={alternarAnchoLectura}>
                {t(anchoLectura ? 'note.fullWidth' : 'note.readingWidth')}
              </MenuItem>
            ) : null}
            <MenuSeparator />
            {onCrearEvento ? (
              <MenuItem onClick={onCrearEvento}>{t('event.create')}</MenuItem>
            ) : null}
            {compartir ? <MenuItem onClick={compartir.onClick}>{compartir.rotulo}</MenuItem> : null}
            {onShare ? <MenuItem onClick={onShare}>{t('share.toRoom')}</MenuItem> : null}
            {onExport ? <MenuItem onClick={onExport}>{t('note.export')}</MenuItem> : null}
            {!soloLectura && !protegida ? (
              <MenuItem onClick={() => fileInputRef.current?.click()}>{t('note.attach')}</MenuItem>
            ) : null}
            {onInfo ? <MenuItem onClick={onInfo}>{t('note.info')}</MenuItem> : null}
            {/* Copiar sin abrir nada: el ENLACE a esta nota (solo ids: abre a quien ya
                puede leerla, y nada más) y su TEXTO, para pegarlo en un correo o en un
                chat. El texto solo con la nota legible: de una cifrada y cerrada no
                hay nada que copiar. */}
            {enlaces ? (
              <MenuItem
                onClick={() =>
                  void copiar(
                    urlDeNota(enlaces.publicBase, enlaces.notebookId, note.id),
                    'note.linkCopied',
                  )
                }
              >
                {t('note.copyLink')}
              </MenuItem>
            ) : null}
            {!bloqueado ? (
              <MenuItem
                onClick={() =>
                  void textoParaCopiar(titulo, contenido).then((txt) =>
                    copiar(txt, 'note.textCopied'),
                  )
                }
              >
                {t('note.copyText')}
              </MenuItem>
            ) : null}
            {!bloqueado ? (
              <MenuItem
                onClick={() =>
                  void markdownParaCopiar(titulo, contenido).then((md) =>
                    copiar(md, 'note.markdownCopied'),
                  )
                }
              >
                {t('note.copyMarkdown')}
              </MenuItem>
            ) : null}
            {onVersions && !soloLectura && !protegida ? (
              <MenuItem onClick={onVersions}>{t('note.versions')}</MenuItem>
            ) : null}
            <MenuItem onClick={onBacklinks}>{t('backlinks.title')}</MenuItem>
            <MenuSeparator />
            <MenuItem
              danger
              disabled={protegida}
              title={protegida ? t('note.protectedHint') : undefined}
              onClick={onDelete}
            >
              {t('note.delete')}
            </MenuItem>
          </MenuDeAcciones>
        ) : null}
      </header>

      {statsHoja && statsHoja.palabras > 0 ? (
        <div class="flex flex-col">
          <div class="notes-sheet-meta">
            <span>{t('editor.words', { count: statsHoja.palabras })}</span>
            <span aria-hidden="true">·</span>
            <span>{t('note.readingTime', { count: statsHoja.minutos })}</span>
            {statsHoja.tareasTotal > 0 ? (
              <>
                <span aria-hidden="true">·</span>
                <span
                  class={cx(
                    'inline-flex items-center gap-1.5 font-medium',
                    statsHoja.tareasHechas === statsHoja.tareasTotal && 'text-success-text',
                  )}
                >
                  <Icon name="check" size={14} aria-hidden="true" />
                  {statsHoja.tareasHechas}/{statsHoja.tareasTotal}
                </span>
              </>
            ) : null}
            {statsHoja.encabezados.length >= 2 ? (
              <button
                type="button"
                aria-expanded={indiceAbierto}
                onClick={() => setIndiceAbierto((v) => !v)}
                class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 font-medium transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-2.5"
              >
                <Icon name="list" size={14} aria-hidden="true" />
                <span>{t('note.outline')}</span>
                <span class="text-text-subtle">({statsHoja.encabezados.length})</span>
              </button>
            ) : null}
            {!soloLectura ? (
              <button
                type="button"
                onClick={alternarAnchoLectura}
                class="text-text-muted hover:bg-bg-subtle hover:text-text sytue-focus-ring ms-auto inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 font-medium transition-colors duration-150 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-2.5"
              >
                <Icon
                  name={anchoLectura ? 'maximizar' : 'minimizar'}
                  size={14}
                  aria-hidden="true"
                />
                <span>{t(anchoLectura ? 'note.fullWidth' : 'note.readingWidth')}</span>
              </button>
            ) : null}
          </div>
          {indiceAbierto && statsHoja.encabezados.length >= 2 ? (
            <IndiceDeNota
              t={t}
              encabezados={statsHoja.encabezados}
              onCopiarEnlace={copiarEnlaceATitulo}
            />
          ) : null}
        </div>
      ) : null}

      {/* CUERPO — lo único que cambia entre tipos. */}
      {enLinea ? null : diario && cuerpo ? <div class="notes-stream-body">{cuerpo}</div> : cuerpo}
      <input
        type="file"
        multiple
        ref={fileInputRef}
        onChange={alSubirArchivos}
        class="sr-only"
        tabIndex={-1}
        aria-hidden="true"
      />

      {adjuntos.length > 0 ? (
        <div class="border-border mt-2 grid gap-1.5 border-t pt-2">
          <span class="text-text-muted text-xs font-semibold">
            {t('note.attachments')} ({adjuntos.length})
          </span>
          <div class="grid gap-1">
            {adjuntos.map((adj) => (
              <div
                key={adj.id}
                class="border-border bg-bg-subtle/50 flex items-center justify-between gap-2 rounded-md border px-2 py-1 text-xs"
              >
                <div class="flex min-w-0 flex-1 items-center gap-1.5">
                  <Glyph name="file" size={16} class="text-text-subtle shrink-0" />
                  <span class="text-text min-w-0 truncate font-medium sm:max-w-64" title={adj.name}>
                    {adj.name}
                  </span>
                  <span class="text-text-muted shrink-0 text-[10px]">
                    {formatBytes(documentLocale(), adj.size)}
                  </span>
                </div>
                <div class="flex shrink-0 items-center gap-1">
                  {typeof adj.dataUrl === 'string' &&
                  /^data:[^,;]*;base64,[A-Za-z0-9+/\r\n]*={0,2}$/.test(adj.dataUrl) ? (
                    <a
                      href={adj.dataUrl}
                      download={adj.name}
                      class="text-primary-text hover:text-primary sytue-focus-ring flex h-6 w-6 items-center justify-center rounded pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                      title={t('note.downloadAttachment')}
                      aria-label={t('note.downloadAttachment')}
                    >
                      <Glyph name="download" size={16} />
                    </a>
                  ) : (
                    <span
                      aria-disabled="true"
                      class="text-primary-text flex h-6 w-6 items-center justify-center rounded opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                      title={t('note.downloadAttachment')}
                    >
                      <Glyph name="download" size={16} />
                    </span>
                  )}
                  {!soloLectura && !protegida ? (
                    <button
                      type="button"
                      onClick={() => eliminarAdjunto(adj)}
                      class="text-text-muted hover:text-danger-text sytue-focus-ring flex h-6 w-6 items-center justify-center rounded pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                      title={t('note.deleteAttachment')}
                      aria-label={t('note.deleteAttachment')}
                    >
                      <Glyph name="trash" size={16} />
                    </button>
                  ) : null}
                </div>
              </div>
            ))}
          </div>
        </div>
      ) : null}

      {note.states && note.states.length > 0 ? (
        // En una fila, las etiquetas van bajo el texto, no bajo el glifo.
        <footer class={cx('flex flex-wrap gap-1', diario && 'pl-8')}>
          {note.states.map((s) => {
            const puesto = estadoFiltrado === s.state_id;
            const insignia = (
              <Badge
                key={s.state_id}
                tone="neutral"
                class={cx('gap-1', puesto && 'ring-primary ring-1')}
              >
                {puesto ? (
                  <Icon name="check" size={14} />
                ) : (
                  <span
                    aria-hidden="true"
                    class="inline-block h-2 w-2 rounded-full"
                    style={{ background: colorDeUsuario(s.color) ?? s.color }}
                  />
                )}
                {s.emoji ? <span aria-hidden="true">{s.emoji}</span> : null}
                <span class="sr-only">{s.tag_name}: </span>
                {s.name}
              </Badge>
            );
            return onFiltrarEstado ? (
              <button
                key={s.state_id}
                type="button"
                aria-pressed={puesto}
                aria-label={`${t('tags.filterBy')}: ${s.tag_name}: ${s.name}`}
                title={t('tags.filterBy')}
                onClick={() => onFiltrarEstado(s.state_id)}
                class="sytue-focus-ring inline-flex items-center rounded-full pointer-coarse:min-h-[max(44px,2.75rem)]"
              >
                {insignia}
              </button>
            ) : (
              insignia
            );
          })}
        </footer>
      ) : null}
    </article>
  );
}

/**
 * Lo del menú que hace de una nota varias. Va en su componente para mirar el texto solo con
 * el menú abierto, y no en cada pintado de cada nota.
 */
function EnVariasNotas({
  t,
  tipo,
  html,
  onDividir,
  onPasarCasillas,
}: {
  t: T;
  tipo: Note['kind'];
  html: string;
  onDividir: (() => void) | undefined;
  onPasarCasillas: (() => void) | undefined;
}): JSX.Element {
  const casillas = onPasarCasillas ? casillasATareas(html).tareas.length : 0;
  return (
    <>
      {onDividir && tipo === 'text' && nivelDeCorte(html) > 0 ? (
        <MenuItem onClick={onDividir}>{t('note.split')}</MenuItem>
      ) : null}
      {onPasarCasillas && casillas > 0 && casillas <= MAX_CASILLAS ? (
        <MenuItem onClick={onPasarCasillas}>{t('note.boxesToTasks')}</MenuItem>
      ) : null}
    </>
  );
}

/** El cuerpo por tipo de nota. Fuera del componente principal por legibilidad. */
function Cuerpo({
  t,
  note,
  contenido,
  enlace,
  onEdit,
  publicBase,
  onNavigate,
  previa,
  onPlegar,
  llenar = false,
}: {
  t: T;
  note: Note;
  contenido: string;
  /** La ficha de un enlace a otra nota (VistaPreviaEnlace.tsx). */
  previa?: (d: DestinoInterno) => Promise<VistaPrevia | null>;
  /** Pulsar la viñeta de una lista con sublista la pliega: el HTML nuevo, para guardarlo. */
  onPlegar?: (html: string) => void;
  /** La tarjeta está estirada: el cuerpo crece con ella. Ver `NoteCard`. */
  llenar?: boolean;
  enlace?: NoteLink;
  publicBase?: string;
  onNavigate?: (d: DestinoInterno) => void;
  onEdit?: () => void;
}): JSX.Element | null {
  const [ampliada, setAmpliada] = useState<{ imagenes: ImagenDelVisor[]; inicial: number } | null>(
    null,
  );
  const visor = ampliada ? (
    <VisorDeImagen t={t} {...ampliada} onCerrar={() => setAmpliada(null)} />
  ) : null;
  switch (note.kind) {
    case 'color':
      return (
        <div
          class="border-border h-12 rounded-md border"
          style={{ background: texto(note.data, 'color') || '#86198f' }}
          aria-label={texto(note.data, 'color')}
        />
      );

    case 'image':
      if (!/^https?:\/\//i.test(texto(note.data, 'url'))) return null;
      return (
        <>
          <button
            type="button"
            class="sytue-focus-ring block w-full cursor-zoom-in rounded-md"
            aria-label={`${t('note.openImage')}${note.title ? `: ${note.title}` : ''}`}
            onClick={() =>
              setAmpliada({
                imagenes: [{ src: texto(note.data, 'url'), alt: note.title ?? '' }],
                inicial: 0,
              })
            }
          >
            <img
              src={texto(note.data, 'url')}
              alt={note.title ?? ''}
              loading="lazy"
              class="border-border max-h-64 w-full rounded-md border object-contain"
            />
          </button>
          {visor}
        </>
      );

    case 'doc':
      // El documento se pinta a través del BFF de esta app y dentro de un iframe
      // con `sandbox` vacío: origen opaco y sin scripts. Ver api/doc-preview.ts.
      return (
        <div class="grid gap-1.5">
          <iframe
            src={withBase(
              import.meta.env.BASE_URL,
              `/api/doc-preview?id=${encodeURIComponent(enlace?.target_id ?? '')}`,
            )}
            title={enlace?.label ?? t('docs.embedded')}
            sandbox=""
            loading="lazy"
            class="border-border h-64 w-full rounded-md border bg-white"
          />
          <EnlaceExterno
            t={t}
            {...(enlace?.url ? { url: enlace.url } : {})}
            etiqueta={t('docs.openViewer')}
          />
        </div>
      );

    case 'link':
    case 'drive':
    case 'file':
    case 'event':
    case 'room':
    case 'crossref':
    case 'launcher': {
      const textoCuerpo = textoDeNota(contenido);
      return (
        <div class="grid gap-1">
          {textoCuerpo ? <p class="text-text-muted text-base break-words">{textoCuerpo}</p> : null}
          <EnlaceExterno
            t={t}
            url={enlace?.url ?? texto(note.data, 'url')}
            {...(enlace?.label ? { etiqueta: enlace.label } : {})}
          />
        </div>
      );
    }

    default:
      // Texto y tarea: HTML ya saneado por el servicio al guardarlo (allowlist en
      // services/notes/internal/domain/html.go). Es la razón por la que se puede
      // pintar el contenido de una nota escrita por OTRA persona del equipo.
      // Se editable y no editable son DOS elementos y no uno con atributos
      // condicionales: un `role`/`tabIndex` que aparece y desaparece es
      // exactamente lo que ni el linter ni un lector de pantalla saben leer.
      //
      // Nota vacía: se dice qué hacer, en vez de una caja en blanco que no invita.
      // Va ANTES de preparar el cuerpo: sin contenido no hay anclas que calcular
      // ni enlaces que interceptar.
      //
      // Con el lápiz delante y un fondo al pasar por encima, para que se lea como lo que
      // es —un sitio donde pulsar— y no como un texto gris más. En la hoja de un árbol
      // ocupa todo el alto: antes solo era pulsable la primera línea y el resto del
      // panel, en blanco, no hacía nada.
      if (!contenido && onEdit) {
        return (
          <button
            type="button"
            onClick={onEdit}
            class={cx(
              'text-text-subtle hover:text-text hover:bg-bg-subtle sytue-focus-ring -mx-2 flex min-h-[24px] w-[calc(100%+1rem)] cursor-text items-start gap-2 rounded-md px-2 text-left text-base leading-relaxed transition-colors duration-150',
              llenar && 'flex-1',
            )}
          >
            <Icon name="pen" size={16} class="mt-1 shrink-0" />
            <span>{t('note.placeholder')}</span>
          </button>
        );
      }

      // Un clic sobre un enlace a OTRA nota navega dentro de la app, sin
      // recargar; sobre cualquier otro enlace deja hacer al navegador (ya abre
      // en otra pestaña); y sobre el resto del cuerpo, edita. Los títulos llevan
      // su `id` para que un enlace con `h=` llegue hasta ellos.
      const alPulsar = (e: MouseEvent): boolean => {
        // La viñeta de un elemento con sublista pliega o despliega la lista. La
        // viñeta se pinta FUERA de la caja del `<li>` y el clic cae en el `<li>`:
        // así se distingue de pulsar su texto, que edita.
        const objetivo = e.target;
        if (
          objetivo instanceof HTMLLIElement &&
          e.clientX < objetivo.getBoundingClientRect().left &&
          liPlegable(objetivo)
        ) {
          e.preventDefault();
          const n = [...(e.currentTarget as HTMLElement).querySelectorAll('li')].indexOf(objetivo);
          if (onPlegar) onPlegar(alternarPlegado(contenido, n));
          else objetivo.classList.toggle('plegada');
          return true;
        }
        // Una casilla del texto se marca aquí mismo, sin abrir el editor. En el teléfono
        // vale toda la fila a la izquierda del texto: la casilla sola mide 13 px. Se
        // guarda el HTML nuevo, y si no se puede escribir no cambia: la marca que pone
        // el navegador se deshace con `preventDefault`.
        const casilla = casillaPulsada(e);
        if (casilla) {
          e.preventDefault();
          if (onPlegar) {
            const todas = (e.currentTarget as HTMLElement).querySelectorAll('input[type=checkbox]');
            onPlegar(alternarCasilla(contenido, [...todas].indexOf(casilla)));
          }
          return true;
        }
        // Pulsar una imagen del texto la abre a pantalla completa.
        const ampliar = (e.target as HTMLElement | null)?.closest<HTMLElement>('.notes-ampliar');
        const img = ampliar?.querySelector('img');
        if (img) {
          const todas = [
            ...(e.currentTarget as HTMLElement).querySelectorAll<HTMLImageElement>(
              '.notes-ampliar img',
            ),
          ];
          setAmpliada({
            imagenes: todas.map((i) => {
              const a = adjuntos.find((x) => x.id === i.dataset['adjunto']);
              return { src: i.src, alt: i.alt, descarga: a ? descargaDe(a) : null };
            }),
            inicial: Math.max(0, todas.indexOf(img)),
          });
          return true;
        }
        // Botón «Copiar código» inyectado en los bloques `<pre>` de lectura: copiar
        // el fragmento no debe abrir el editor de la nota.
        if ((e.target as HTMLElement | null)?.closest('.notes-code-copy')) return true;
        // El título de una sección que se pliega (`<details data-expandir>`) la abre o la
        // cierra, como en Confluence: no es pulsar la nota para escribir.
        if ((e.target as HTMLElement | null)?.closest('summary')) return true;
        const a = (e.target as HTMLElement | null)?.closest('a');
        if (!a) return false;
        const d = publicBase ? destinoInterno(a.href, publicBase) : null;
        if (d && onNavigate) {
          e.preventDefault();
          onNavigate(d);
        }
        return true;
      };
      const html = conMenciones(conHashtags(conAnclas(contenido || '')));
      const adjuntos = adjuntosDe(note);
      const cuerpo = onEdit ? (
        <CuerpoEditable
          t={t}
          html={html}
          adjuntos={adjuntos}
          llenar={llenar}
          onEdit={onEdit}
          alPulsar={alPulsar}
          {...(publicBase ? { publicBase } : {})}
          {...(previa ? { previa } : {})}
        />
      ) : (
        <CuerpoLectura
          t={t}
          html={html}
          adjuntos={adjuntos}
          alPulsar={alPulsar}
          llenar={llenar}
          {...(publicBase ? { publicBase } : {})}
          {...(previa ? { previa } : {})}
        />
      );
      return (
        <>
          {cuerpo}
          {visor}
        </>
      );
  }
}

/** La casilla del texto que toca un clic: ella, o su fila a la izquierda del texto. */
function casillaPulsada(e: MouseEvent): HTMLInputElement | null {
  const el = e.target;
  if (el instanceof HTMLInputElement && el.type === 'checkbox') return el;
  if (!(el instanceof HTMLElement) || !el.classList.contains('task-row')) return null;
  const texto = el.querySelector('span');
  return texto && e.clientX < texto.getBoundingClientRect().left
    ? el.querySelector<HTMLInputElement>('input[type=checkbox]')
    : null;
}

/** El cuerpo que se puede pulsar para editar. */
function CuerpoEditable({
  t,
  html,
  adjuntos,
  llenar,
  onEdit,
  alPulsar,
  publicBase,
  previa,
}: {
  t: T;
  html: string;
  /** Los de la nota: pintan las imágenes del texto y descargan sus ficheros. */
  adjuntos: readonly NoteAttachment[];
  llenar: boolean;
  onEdit: () => void;
  alPulsar: (e: MouseEvent) => boolean;
  publicBase?: string;
  previa?: (d: DestinoInterno) => Promise<VistaPrevia | null>;
}): JSX.Element {
  const ref = useRef<HTMLDivElement>(null);
  const ficha = useVistaPreviaEnlaces(ref, t, publicBase, previa);
  useLayoutEffect(() => {
    numerarCodigo(ref.current);
    decorarBotonesCopiarCodigo(ref.current, t('note.copyCode'), t('note.codeCopied'));
    pintarAdjuntos(ref.current, adjuntos, true);
    prepararLectura(ref.current, adjuntos, t);
  }, [html, adjuntos, t]);
  return (
    <>
      <div
        ref={ref}
        // `role="button"` con foco y teclado: pulsar la nota la abre para
        // editar, y quien no usa ratón llega igual con Tab y Enter. Meter el
        // HTML dentro de un `<button>` de verdad no vale: un botón solo admite
        // contenido de frase, y aquí hay párrafos y listas.
        role="button"
        tabIndex={0}
        aria-label={t('note.placeholder')}
        // `min-h-[24px]` dejaba la zona pulsable en las primeras líneas y el resto
        // muerto cuando la tarjeta está estirada; el recorte del extracto y el
        // `flex-1` viven los dos en `claseCuerpo`.
        class={cx(claseCuerpo(llenar), 'cursor-text')}
        onClick={(e) => {
          if (!alPulsar(e)) onEdit();
        }}
        onKeyDown={(e) => {
          // La tecla es del cuerpo, no de lo que lleva dentro: una casilla, un enlace o
          // una imagen hacen lo suyo.
          if (e.target === e.currentTarget && (e.key === 'Enter' || e.key === ' ')) {
            e.preventDefault();
            onEdit();
          }
        }}
        // eslint-disable-next-line react/no-danger
        dangerouslySetInnerHTML={{ __html: html }}
      />
      {ficha}
    </>
  );
}

/**
 * El cuerpo de solo lectura. El clic se escucha con `addEventListener` y no con
 * `onClick`: un `div` sin rol con manejador de clic es lo que la accesibilidad
 * prohíbe, y aquí el clic solo sirve para seguir un enlace que ya es un `<a>`
 * de verdad, al que el teclado llega por su cuenta.
 */
/**
 * Las clases del cuerpo de una nota, iguales se pueda editar o no.
 *
 * LA NOTA SE VE ENTERA, POR LARGA QUE SEA: aquí no se recorta nada. Se probó lo
 * contrario —un `max-h` en el extracto— y es justo lo que no se quiere: una
 * nota larga DEBE ocupar lo que ocupe, y quien la abre espera leerla, no ver un
 * resumen. Lo que fallaba era el fondo de la tarjeta, que no acompañaba al
 * texto; eso se arregla en la rejilla de `NoteCanvas`, no aquí.
 *
 * `flex-1` es para el caso contrario: con la tarjeta estirada y una nota corta,
 * el cuerpo crece hasta llenarla para que se pueda escribir en todo el alto.
 */
export function claseCuerpo(llenar: boolean): string {
  return cx(
    'sytue-prose text-text min-h-[24px] text-base leading-relaxed break-words',
    llenar && 'flex-1',
  );
}

function CuerpoLectura({
  t,
  html,
  adjuntos,
  alPulsar,
  llenar,
  publicBase,
  previa,
}: {
  t: T;
  html: string;
  adjuntos: readonly NoteAttachment[];
  alPulsar: (e: MouseEvent) => boolean;
  llenar: boolean;
  publicBase?: string;
  previa?: (d: DestinoInterno) => Promise<VistaPrevia | null>;
}): JSX.Element {
  const ref = useRef<HTMLDivElement>(null);
  const ficha = useVistaPreviaEnlaces(ref, t, publicBase, previa);
  useLayoutEffect(() => {
    numerarCodigo(ref.current);
    decorarBotonesCopiarCodigo(ref.current, t('note.copyCode'), t('note.codeCopied'));
    pintarAdjuntos(ref.current, adjuntos, true);
    prepararLectura(ref.current, adjuntos, t);
  }, [html, adjuntos, t]);
  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const h = (e: MouseEvent) => void alPulsar(e);
    el.addEventListener('click', h);
    return () => el.removeEventListener('click', h);
  }, [alPulsar]);
  return (
    <>
      <div
        ref={ref}
        class={claseCuerpo(llenar)}
        // eslint-disable-next-line react/no-danger
        dangerouslySetInnerHTML={{ __html: html }}
      />
      {ficha}
    </>
  );
}

function EnlaceExterno({
  t,
  url,
  etiqueta,
}: {
  t: T;
  url?: string;
  etiqueta?: string;
}): JSX.Element | null {
  // Solo http(s). El servicio ya lo exige al guardar, pero una fila antigua o
  // un `data.url` de otra ruta no debe convertirse aquí en un `javascript:`
  // pulsable por otra persona del cuaderno.
  if (!url || !/^https?:\/\//i.test(url)) return null;
  return (
    <a
      href={url}
      target="_blank"
      rel="noopener noreferrer"
      class="text-primary-text sytue-focus-ring inline-flex items-center gap-1 rounded text-base hover:underline"
    >
      <Icon name="arrowUpRight" size={16} />
      <span class="truncate">{etiqueta || url}</span>
      <span class="sr-only">{t('note.openIn', { app: 'Sytue' })}</span>
    </a>
  );
}

/**
 * El indicador de recordatorio de una nota: la campana con la fecha corta, y la marca
 * de que repite. En rojo suave si ya pasó (una tarea que repite y sonó sin hacerse).
 * Lo comparten la tarjeta y la fila del árbol.
 */
export function RecordatorioEnFila({
  t,
  r,
  onClick,
}: {
  t: T;
  r: Reminder;
  onClick?: () => void;
}): JSX.Element {
  const cuando = rotuloRecordatorio(r, documentLocale());
  const repite = Boolean(r.rrule) || (r.after_days ?? 0) > 0;
  const pasado = yaPaso(r);
  const rotulo = t('reminder.at', { when: cuando }) + (repite ? ` · ${t('reminder.repeats')}` : '');
  const clases = cx(
    'inline-flex shrink-0 items-center gap-1 rounded-sm px-1 text-xs tabular-nums',
    pasado ? 'text-danger-text' : 'text-text-muted',
  );
  const dentro = (
    <>
      <Icon name="bell" size={14} />
      <span>{cuando}</span>
      {repite ? <Icon name="rotate" size={14} /> : null}
    </>
  );
  return onClick ? (
    <button
      type="button"
      onClick={onClick}
      title={rotulo}
      aria-label={rotulo}
      class={cx(
        clases,
        'sytue-focus-ring hover:bg-bg-subtle pointer-coarse:-my-3.5 pointer-coarse:min-h-[max(44px,2.75rem)]',
      )}
    >
      {dentro}
    </button>
  ) : (
    <span class={clases} title={rotulo} aria-label={rotulo} role="img">
      {dentro}
    </span>
  );
}

/** Estadísticas de lectura e índice de encabezados de una nota HTML (con sus anclas). */
export interface ResumenLecturaNota {
  palabras: number;
  minutos: number;
  tareasHechas: number;
  tareasTotal: number;
  encabezados: { id: string; nivel: number; texto: string }[];
}

export function analizarNota(html: string): ResumenLecturaNota {
  const conIds = conAnclas(html);
  const texto = textoDeNota(conIds).trim();
  const palabras = texto ? texto.split(/\s+/).filter(Boolean).length : 0;
  const minutos = palabras > 0 ? Math.max(1, Math.round(palabras / 200)) : 0;
  if (typeof DOMParser === 'undefined') {
    return { palabras, minutos, tareasHechas: 0, tareasTotal: 0, encabezados: [] };
  }
  const doc = new DOMParser().parseFromString(conIds, 'text/html');
  const casillas = [...doc.querySelectorAll<HTMLInputElement>('.task-row input[type="checkbox"]')];
  const tareasTotal = casillas.length;
  const tareasHechas = casillas.filter((c) => c.hasAttribute('checked') || c.checked).length;
  const encabezados = [...doc.querySelectorAll('h1, h2, h3')]
    .map((el) => ({
      id: el.id,
      nivel: Number(el.tagName.slice(1)),
      texto: (el.textContent ?? '').trim(),
    }))
    .filter((h) => Boolean(h.id && h.texto));
  return { palabras, minutos, tareasHechas, tareasTotal, encabezados };
}

/**
 * Añade un botón discreto «Copiar código» a cada `<pre>` en modo lectura (fuera del
 * HTML guardado), para copiar fragmentos en un clic sin abrir el editor.
 */
function decorarBotonesCopiarCodigo(
  root: HTMLElement | null,
  labelCopiar: string,
  labelCopiado: string,
): void {
  if (!root) return;
  for (const pre of root.querySelectorAll<HTMLElement>('pre')) {
    if (pre.querySelector('.notes-code-copy')) continue;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'notes-code-copy sytue-focus-ring';
    btn.textContent = labelCopiar;
    btn.setAttribute('aria-label', labelCopiar);
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const codigo = pre.querySelector('code')?.textContent ?? pre.textContent ?? '';
      void copiarAlPortapapeles(codigo).then((ok) => {
        if (!ok) return;
        btn.dataset.copied = 'true';
        btn.textContent = labelCopiado;
        window.setTimeout(() => {
          delete btn.dataset.copied;
          btn.textContent = labelCopiar;
        }, 1600);
      });
    });
    pre.appendChild(btn);
  }
}

/**
 * Lo que el cuerpo necesita para usarse sin ratón y no va en el HTML guardado: el nombre de
 * cada casilla (el texto de su tarea) y, alrededor de cada imagen, el botón que la amplía,
 * con su pie debajo.
 */
function prepararLectura(
  root: HTMLElement | null,
  adjuntos: readonly NoteAttachment[],
  t: T,
): void {
  if (!root) return;
  for (const c of root.querySelectorAll<HTMLInputElement>('input[type=checkbox]'))
    c.setAttribute('aria-label', c.parentElement?.textContent?.trim() || t('note.newTodo'));
  for (const img of root.querySelectorAll('img')) {
    // Una imagen que es un enlace lleva a su sitio.
    if (img.closest('a, .notes-ampliar')) continue;
    const boton = document.createElement('button');
    boton.type = 'button';
    boton.className = 'notes-ampliar sytue-focus-ring';
    boton.setAttribute('aria-label', `${t('note.openImage')}${img.alt ? `: ${img.alt}` : ''}`);
    img.replaceWith(boton);
    boton.append(img);
    const texto = pieDe(img.alt, adjuntos);
    if (!texto) continue;
    const pie = document.createElement('span');
    pie.className = 'notes-pie';
    pie.setAttribute('aria-hidden', 'true');
    pie.textContent = texto;
    boton.append(pie);
  }
}
