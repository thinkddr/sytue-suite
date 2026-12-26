/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que cambia VARIAS notas de una vez y se deshace de una vez: juntar las elegidas,
 * dividir una por sus títulos, pasar sus casillas a tareas y reemplazar en todo el cuaderno.
 * El HTML de cada parte sale de `client/partes.ts` y `client/reemplazo.ts`; aquí van las
 * llamadas, su orden y la vuelta atrás.
 *
 * El orden es siempre el que no pierde nada si se corta a medias: primero se escribe lo
 * nuevo y al final se quita lo viejo, así que lo peor que queda es texto repetido.
 *
 * Todo lee del contexto DE AHORA (`ref`): deshacer se pulsa cuando las notas ya son otras.
 */
import type { RefObject } from 'preact';
import { useMemo } from 'preact/hooks';
import { enTandas, useToast, useUltimo } from '@sytue/ui';
import type { Note, Notebook, NoteInput, NoteLink } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';
import * as api from '../client/notesApi.js';
import { conClientId } from '../client/cola.js';
import { conVersion, esConflicto, mismoContenido, type Versiones } from '../client/conflicto.js';
import { enlacesDeNota, sincronizarEnlaces } from '../client/enlaces.js';
import type { Accion, Historial } from '../client/historial.js';
import { PASO_CASCADA } from '../client/libre.js';
import { estaProtegida } from '../client/marcas.js';
import {
  casillasATareas,
  dividirNota,
  juntarNotas,
  regrupar,
  repartirAdjuntos,
  type Parte,
} from '../client/partes.js';
import { reemplazarEnHtml, reemplazarEnTexto } from '../client/reemplazo.js';
import { adjuntosDe, cabenEnUnaNota } from './adjuntos-texto.js';
import type { ClaroPorNota } from './NoteCanvas.js';

/** Lo que cambia de una nota al escribirla aquí. */
interface Cambio {
  kind?: 'text' | 'todo';
  title?: string;
  content?: string;
  data?: Record<string, unknown>;
  checked?: boolean;
  cancelled?: boolean;
  links?: NoteLink[];
}

export interface ContextoDeVarias {
  t: T;
  activo: Notebook | null;
  notes: Note[];
  claro: ClaroPorNota;
  /** Con red, con permiso, abierto y sin una migración en marcha. */
  puedeEscribir: boolean;
  publicBase: string;
  conCifrado: (
    base: NoteInput,
    titulo: string,
    contenido: string,
    original?: ClaroPorNota[string],
  ) => Promise<NoteInput | null>;
  versiones: RefObject<Versiones>;
  leerOtra: (cuaderno: string, id: string) => Promise<{ otra: Note } | null>;
  setNotes: (f: (prev: Note[]) => Note[]) => void;
  setClaro: (f: (prev: ClaroPorNota) => ClaroPorNota) => void;
  historial: RefObject<Historial>;
  tocarHistorial: () => void;
  avisarConDeshacer: (titulo: string, paso: Accion, h?: Historial) => void;
  confirmar: (o: { titulo: string; mensaje: string; confirmLabel: string }) => Promise<boolean>;
  /** Cierra el editor abierto y espera a lo que quede por guardar; `false` si algo no llega. */
  asentar: () => Promise<boolean>;
}

/** La nota como se lee: en un cuaderno cifrado, lo descifrado. */
function enClaro(c: ContextoDeVarias, n: Note) {
  const x = c.claro[n.id];
  return {
    kind: n.kind,
    title: x?.title ?? n.title ?? '',
    content: x?.content ?? n.content ?? '',
    data: x?.data ?? n.data ?? {},
  };
}

const conAdjuntos = (data: Record<string, unknown>, lista: readonly unknown[]) => ({
  ...data,
  attachments: [...lista],
});

const sitioDe = (n: Note) => ({
  x: n.x,
  y: n.y,
  col: n.col,
  position: n.position,
  group_id: n.group_id ?? null,
});

/** `enTandas`, pero lanza si algo ha fallado: es lo que espera quien deshace. */
async function todas<X>(lista: readonly X[], hacer: (x: X) => Promise<unknown>): Promise<void> {
  const { fallidos, errores } = await enTandas(lista, hacer);
  if (fallidos.length > 0) throw errores[0];
}

export function useVariasNotas(contexto: ContextoDeVarias) {
  const ref = useUltimo(contexto);
  const toast = useToast();
  return useMemo(() => {
    const peligro = (title: string) => toast.notify({ tone: 'danger', title });

    /** Antes de deshacer: un editor abierto volvería a guardar lo que tiene, encima. */
    const cerrarEditor = async () => {
      if (!(await ref.current.asentar())) throw new Error('notes: queda algo sin guardar');
    };

    /** Guarda una nota y devuelve la guardada; si no se puede, lanza. Sin aviso ni historial. */
    const escribir = async (id: string, p: Cambio): Promise<Note> => {
      const c = ref.current;
      const note = c.notes.find((n) => n.id === id);
      const cuaderno = c.activo;
      const abierta = c.claro[id];
      if (!note || !cuaderno || !c.puedeEscribir || (cuaderno.encrypted && !abierta))
        throw new Error('notes: la nota no se puede escribir ahora');
      const antes = enClaro(c, note);
      const titulo = p.title ?? antes.title;
      const contenido = p.content ?? antes.content;
      const data = p.data ?? antes.data;
      // Como `editarNota`: el rótulo de un enlace va en claro, y de un cifrado no sale.
      const links = cuaderno.encrypted
        ? (p.links ?? note.links ?? [])
        : sincronizarEnlaces(
            { ...note, links: p.links ?? note.links ?? [] },
            contenido,
            c.publicBase,
          );
      const cuerpo = await c.conCifrado(
        {
          kind: p.kind ?? note.kind,
          data,
          checked: p.cancelled ? false : (p.checked ?? note.checked),
          ...(p.cancelled === undefined ? {} : { cancelled: p.cancelled }),
          pinned: note.pinned,
          collapsed: note.collapsed,
          links,
          ...(note.visibility ? { visibility: note.visibility } : {}),
        },
        titulo,
        contenido,
        abierta,
      );
      if (!cuerpo) throw new Error('notes: el cuaderno se ha cerrado');
      const versiones = c.versiones.current;
      const hecha = await versiones.enCola(id, async () => {
        const base = versiones.base(note);
        const mandar = (sobre: Note) =>
          api.updateNote(id, cuaderno.id, conVersion(cuerpo, sobre)).then((r) => {
            versiones.guardada(note, r);
            return r;
          });
        try {
          return await mandar(base);
        } catch (err) {
          // Solo se movió, o se etiquetó: se guarda sobre la nueva. Si otro la cambió, no.
          const leida = esConflicto(err) ? await c.leerOtra(cuaderno.id, id) : null;
          if (!leida || !mismoContenido(base, leida.otra)) throw err;
          return await mandar(leida.otra);
        }
      });
      if (ref.current.activo?.id === cuaderno.id) {
        c.setNotes((prev) => prev.map((n) => (n.id === id ? hecha : n)));
        if (cuaderno.encrypted)
          c.setClaro((prev) =>
            prev[id]
              ? { ...prev, [id]: { ...abierta, title: titulo, content: contenido, data } }
              : prev,
          );
      }
      return hecha;
    };

    const aLaPapelera = async (notas: readonly Note[]) => {
      const { setNotes } = ref.current;
      await todas(notas, async (n) => {
        await api.deleteNote(n.id);
        setNotes((prev) => prev.filter((x) => x.id !== n.id));
      });
    };
    const deLaPapelera = async (notas: readonly Note[]) => {
      const { setNotes, activo } = ref.current;
      await todas(notas, async (n) => {
        await api.restoreNote(n.id);
        if (ref.current.activo?.id === activo?.id)
          setNotes((prev) => [...prev.filter((x) => x.id !== n.id), n]);
      });
    };
    const colocar = async (notas: readonly Note[]) => {
      const { setNotes } = ref.current;
      await todas(notas, async (n) => {
        await api.moveNote(n.id, sitioDe(n));
        setNotes((prev) => prev.map((x) => (x.id === n.id ? { ...x, ...sitioDe(n) } : x)));
      });
    };

    /**
     * Crea las partes justo detrás de `nota`, en su grupo y en orden. Una a una y con SU
     * posición: a igual posición manda cuándo se crearon. Si una no sale, las creadas van a
     * la papelera y lanza.
     */
    const crearDetras = async (
      nota: Note,
      partes: readonly (Parte & { kind: 'text' | 'todo'; data: Record<string, unknown> })[],
    ): Promise<Note[]> => {
      const nuevas: Note[] = [];
      try {
        for (const [i, x] of partes.entries()) {
          const c = ref.current;
          if (!c.puedeEscribir || c.activo?.id !== nota.notebook_id)
            throw new Error('notes: el cuaderno ya no es el abierto');
          const cuerpo = await c.conCifrado(
            {
              kind: x.kind,
              col: nota.col,
              position: nota.position,
              x: nota.x + (i + 1) * PASO_CASCADA,
              y: nota.y + (i + 1) * PASO_CASCADA,
              ...(nota.group_id ? { group_id: nota.group_id } : {}),
              data: x.data,
              ...(c.activo.encrypted
                ? {}
                : { links: enlacesDeNota(x.contenido, c.publicBase, '') }),
            },
            x.titulo,
            x.contenido,
          );
          if (!cuerpo) throw new Error('notes: el cuaderno se ha cerrado');
          const nueva = await api.createNote(
            nota.notebook_id,
            conClientId(cuerpo, crypto.randomUUID()),
          );
          nuevas.push(nueva);
          if (ref.current.activo?.id !== nota.notebook_id) continue;
          c.setNotes((prev) => [...prev, nueva]);
          if (c.activo.encrypted)
            c.setClaro((prev) => ({
              ...prev,
              [nueva.id]: { title: x.titulo, content: x.contenido, data: x.data },
            }));
        }
        return nuevas;
      } catch (err) {
        await aLaPapelera(nuevas).catch(() => undefined);
        throw err;
      }
    };

    /** Saca de una nota otras cuantas, la recorta y lo apunta como UN paso. */
    const repartir = async (
      id: string,
      kind: 'text' | 'todo',
      etiqueta: 'history.split' | 'history.boxes',
      hecho: 'note.splitDone' | 'note.boxesDone',
      partir: (titulo: string, html: string) => (Parte & { partes: Parte[] }) | null,
    ): Promise<void> => {
      const c = ref.current;
      const h = c.historial.current;
      const nota = c.notes.find((n) => n.id === id);
      if (!nota) return;
      const antes = enClaro(c, nota);
      const r = partir(antes.title, antes.content);
      if (!r) return;
      const adjuntos = adjuntosDe(antes);
      const { quedan, van } = repartirAdjuntos(
        adjuntos,
        r.contenido,
        r.partes.map((x) => x.contenido),
      );
      const recorte: Cambio = {
        title: r.titulo,
        content: r.contenido,
        ...(quedan.length === adjuntos.length ? {} : { data: conAdjuntos(antes.data, quedan) }),
      };
      let nuevas: Note[] = [];
      try {
        nuevas = await crearDetras(
          nota,
          r.partes.map((x, i) => ({
            ...x,
            kind,
            data: van[i]?.length ? conAdjuntos({}, van[i]) : {},
          })),
        );
        await escribir(id, recorte);
      } catch {
        await aLaPapelera(nuevas).catch(() => undefined);
        peligro(c.t('note.saveFailed'));
        return;
      }
      const paso = h.registrar({
        etiqueta: c.t(etiqueta),
        // La original primero: si se corta aquí, el texto está dos veces y no ninguna.
        deshacer: async () => {
          await cerrarEditor();
          await escribir(id, {
            title: antes.title,
            content: antes.content,
            ...(recorte.data ? { data: antes.data } : {}),
          });
          await aLaPapelera(nuevas);
        },
        rehacer: async () => {
          await cerrarEditor();
          await deLaPapelera(nuevas);
          await escribir(id, recorte);
        },
      });
      c.tocarHistorial();
      c.avisarConDeshacer(c.t(hecho, { count: nuevas.length }), paso, h);
    };

    return {
      /** Junta las elegidas en la primera. `true` si ha salido. */
      juntar: async (elegidas: readonly Note[]): Promise<boolean> => {
        const c = ref.current;
        const h = c.historial.current;
        const [primera, ...resto] = elegidas;
        if (!primera || resto.length === 0) return false;
        const antes = enClaro(c, primera);
        const junta = juntarNotas(
          elegidas.map((n) => ({
            ...enClaro(c, n),
            checked: n.checked,
            cancelled: Boolean(n.cancelled_at),
          })),
        );
        const adjuntos = [
          ...new Map(
            elegidas.flatMap((n) => adjuntosDe(enClaro(c, n))).map((a) => [a.id, a]),
          ).values(),
        ];
        if (!cabenEnUnaNota(adjuntos)) {
          peligro(c.t('editor.attachTooLarge'));
          return false;
        }
        const links = [...(primera.links ?? [])];
        for (const l of resto.flatMap((n) => n.links ?? []))
          if (l.target_kind !== 'note' && !links.some((x) => x.target_id === l.target_id))
            links.push(l);
        // Un texto no tiene casilla: lo hecho o cancelado de la primera se va con ella.
        const deTarea = primera.kind === 'todo';
        const cambio: Cambio = {
          kind: 'text',
          ...junta,
          links,
          ...(adjuntos.length > adjuntosDe(antes).length
            ? { data: conAdjuntos(antes.data, adjuntos) }
            : {}),
          ...(deTarea ? { checked: false } : {}),
          ...(deTarea && primera.cancelled_at ? { cancelled: false } : {}),
        };
        try {
          await escribir(primera.id, cambio);
        } catch {
          peligro(c.t('note.saveFailed'));
          return false;
        }
        const idas: Note[] = [];
        const { fallidos } = await enTandas(resto, async (n) => {
          await aLaPapelera([n]);
          idas.push(n);
        });
        if (fallidos.length > 0) peligro(c.t('select.failed', { count: fallidos.length }));
        // Lo que colgaba de una que se va cuelga de la primera.
        const movidas = regrupar(c.notes, primera.id, new Set(idas.map((n) => n.id)));
        const deAntes = c.notes.filter((n) => movidas.some((m) => m.id === n.id));
        await colocar(movidas).catch(() => peligro(c.t('note.saveFailed')));
        const paso = h.registrar({
          etiqueta: c.t('history.merge'),
          deshacer: async () => {
            await cerrarEditor();
            await deLaPapelera(idas);
            await colocar(deAntes);
            await escribir(primera.id, {
              kind: primera.kind as 'text' | 'todo',
              title: antes.title,
              content: antes.content,
              data: antes.data,
              links: primera.links ?? [],
              checked: primera.checked,
              ...(primera.cancelled_at ? { cancelled: true } : {}),
            });
          },
          rehacer: async () => {
            await cerrarEditor();
            await escribir(primera.id, cambio);
            await aLaPapelera(idas);
            await colocar(movidas);
          },
        });
        c.tocarHistorial();
        c.avisarConDeshacer(
          c.t('select.merged', { name: antes.title.trim() || c.t('note.untitled') }),
          paso,
          h,
        );
        return true;
      },

      /** «Dividir por sus títulos»: pregunta con cuántas notas nuevas salen. */
      dividir: async (id: string): Promise<void> => {
        if (!(await ref.current.asentar())) return;
        const c = ref.current;
        const nota = c.notes.find((n) => n.id === id);
        const antes = nota && enClaro(c, nota);
        const r = antes && dividirNota(antes.title, antes.content);
        if (!r) return;
        const si = await c.confirmar({
          titulo: c.t('note.split'),
          mensaje: c.t('note.splitConfirm', { count: r.partes.length }),
          confirmLabel: c.t('note.split'),
        });
        if (si) await repartir(id, 'text', 'history.split', 'note.splitDone', dividirNota);
      },

      /** «Convertir las casillas en tareas»: cada una por hacer, una nota detrás. */
      pasarCasillas: async (id: string): Promise<void> => {
        if (!(await ref.current.asentar())) return;
        await repartir(id, 'todo', 'history.boxes', 'note.boxesDone', (titulo, html) => {
          const { contenido, tareas } = casillasATareas(html);
          return tareas.length > 0 ? { titulo, contenido, partes: tareas } : null;
        });
      },

      /** Reemplaza en todas las notas sin proteger. `true` si alguna ha cambiado. */
      reemplazar: async (buscar: string, por: string, mayusculas: boolean): Promise<boolean> => {
        const c = ref.current;
        const h = c.historial.current;
        const cambios = c.notes.flatMap((n) => {
          const antes = enClaro(c, n);
          if (estaProtegida(antes.data)) return [];
          const r = reemplazarEnNota(antes, buscar, por, mayusculas);
          return r.veces
            ? [{ id: n.id, antes, ahora: { title: r.title, content: r.content } }]
            : [];
        });
        const { hechos, fallidos } = await enTandas(cambios, (x) => escribir(x.id, x.ahora));
        if (fallidos.length > 0) peligro(c.t('select.failed', { count: fallidos.length }));
        if (hechos.length === 0) return false;
        // La que alguien haya tocado después se deja como está.
        const cambiar = (de: 'antes' | 'ahora', a: 'antes' | 'ahora') => async () => {
          await cerrarEditor();
          const { notes } = ref.current;
          await todas(
            hechos.filter((x) => {
              const n = notes.find((y) => y.id === x.id);
              const hoy = n && enClaro(ref.current, n);
              return hoy?.title === x[de].title && hoy.content === x[de].content;
            }),
            (x) => escribir(x.id, { title: x[a].title, content: x[a].content }),
          );
        };
        const paso = h.registrar({
          etiqueta: c.t('history.replace'),
          deshacer: cambiar('ahora', 'antes'),
          rehacer: cambiar('antes', 'ahora'),
        });
        c.tocarHistorial();
        c.avisarConDeshacer(c.t('replaceAll.done', { count: hechos.length }), paso, h);
        return true;
      },
    };
  }, [ref, toast]);
}

/** El reemplazo en el título y en el texto de una nota; lo que no es HTML, como texto llano. */
export function reemplazarEnNota(
  n: { kind: string; title: string; content: string },
  buscar: string,
  por: string,
  mayusculas: boolean,
): { title: string; content: string; veces: number } {
  const titulo = reemplazarEnTexto(n.title, buscar, por, mayusculas);
  if (n.kind === 'text' || n.kind === 'todo') {
    const cuerpo = reemplazarEnHtml(n.content, buscar, por, mayusculas);
    return { title: titulo.texto, content: cuerpo.html, veces: titulo.veces + cuerpo.veces };
  }
  const cuerpo = reemplazarEnTexto(n.content, buscar, por, mayusculas);
  return { title: titulo.texto, content: cuerpo.texto, veces: titulo.veces + cuerpo.veces };
}
