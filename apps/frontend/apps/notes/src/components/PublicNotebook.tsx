/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PublicNotebook — el cuaderno publicado, tal como lo ve quien llega por el
 * enlace. Sin sesión y sin shell: es una página de lectura; si el cuaderno
 * está cifrado, permite desbloquearlo en memoria del navegador con su frase de
 * paso sin enviar nada por la red.
 *
 * No reutiliza `NoteCanvas` porque ahí todo son manejadores —arrastrar, editar,
 * etiquetar, compartir— y aquí no hay edición. Traer ese componente con diez
 * props apagadas sería más código, no menos.
 */
import type { JSX } from 'preact';
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { Button, Icon, cx } from '@sytue/ui';
import type { Note, Notebook } from '@sytue/api-clients';
import { useT, type T } from '../i18n/index.js';
import { conAnclas, enlacesAAnclas } from '../client/enlaces.js';
import { textoDeNota } from '../client/extracto.js';
import { abrirContenidoNota } from '../client/notesEncrypted.js';
import { PassphraseDialog } from './PassphraseDialog.js';
import { adjuntosDe, pintarAdjuntos } from './adjuntos-texto.js';
import type { NoteAttachment } from './NoteCard.js';

interface Props {
  locale: Locale;
  notebook: Notebook;
  notes: Note[];
}

export function PublicNotebook({ locale, notebook, notes }: Props): JSX.Element {
  const t = useT(locale);
  const [pidiendoClave, setPidiendoClave] = useState(false);
  const [notasAbiertas, setNotasAbiertas] = useState<Note[] | null>(null);
  const generacionRef = useRef(0);

  const tieneCifrado = Boolean(
    notebook.crypto && (notebook.encrypted || notes.some((n) => Boolean(n.content_cipher))),
  );
  const bloqueado = notasAbiertas === null;

  const bloquear = () => {
    generacionRef.current += 1;
    setPidiendoClave(false);
    setNotasAbiertas(null);
  };

  const previoRef = useRef({ id: notebook.id, check: notebook.crypto?.check });

  useEffect(() => {
    if (
      previoRef.current.id === notebook.id &&
      previoRef.current.check === notebook.crypto?.check
    ) {
      return;
    }
    previoRef.current = { id: notebook.id, check: notebook.crypto?.check };
    generacionRef.current += 1;
    setPidiendoClave(false);
    setNotasAbiertas(null);
  }, [notebook.id, notebook.crypto?.check]);

  useEffect(() => {
    if (typeof window === 'undefined') return undefined;
    const alOcultar = () => {
      generacionRef.current += 1;
      setNotasAbiertas(null);
    };
    window.addEventListener('pagehide', alOcultar);
    return () => window.removeEventListener('pagehide', alOcultar);
  }, []);

  const desbloquear = async (key: CryptoKey) => {
    const gen = ++generacionRef.current;
    const abiertas = await Promise.all(
      notes.map(async (n): Promise<Note> => {
        if (!n.content_cipher) return n;
        try {
          const { claro } = await abrirContenidoNota(key, n, true);
          const limpia: Note = {
            ...n,
            title: claro.title,
            content: claro.content,
            data: claro.data ?? {},
          };
          delete limpia.content_cipher;
          return limpia;
        } catch {
          return n;
        }
      }),
    );
    if (generacionRef.current !== gen) return;
    setNotasAbiertas(abiertas);
    setPidiendoClave(false);
  };

  return (
    <main class="mx-auto grid max-w-3xl gap-4 px-4 py-8">
      <header class="flex flex-wrap items-start justify-between gap-3">
        <div class="grid min-w-0 gap-1">
          <h1 class="text-text flex items-center gap-2 text-2xl font-semibold">
            {notebook.emoji ? <span aria-hidden="true">{notebook.emoji}</span> : null}
            <span class="break-words">{notebook.title}</span>
          </h1>
          <p class="sytue-meta">{t('public.readOnly')}</p>
        </div>

        {tieneCifrado ? (
          <Button
            size="sm"
            variant="ghost"
            onClick={bloqueado ? () => setPidiendoClave(true) : bloquear}
            leadingIcon={<Icon name="lock" size={16} />}
          >
            {bloqueado ? t('crypto.unlock') : t('crypto.lockNow')}
          </Button>
        ) : null}
      </header>

      <IndiceDeNotas t={t} notes={notasAbiertas ?? notes} />
      <NotasSoloLectura t={t} notes={notasAbiertas ?? notes} />

      {pidiendoClave && notebook.crypto ? (
        <PassphraseDialog
          t={t}
          modo="abrir"
          params={notebook.crypto}
          onClose={() => setPidiendoClave(false)}
          onKey={(key, _params, _destino, bytes) => {
            bytes.fill(0); // de un cuaderno publicado no se recuerda nada
            void desbloquear(key);
          }}
        />
      ) : null}
    </main>
  );
}

/** Con cuántas notas con título merece la pena un índice. */
const MINIMO_DEL_INDICE = 4;

/**
 * El índice del cuaderno publicado: un ancla por nota con título. En uno cifrado los
 * títulos no están hasta abrirlo, y solo viven en memoria, así que sale entonces.
 */
function IndiceDeNotas({ t, notes }: { t: T; notes: Note[] }): JSX.Element | null {
  const [abierto, setAbierto] = useState(false);
  const conTitulo = notes.filter((n) => n.title?.trim());
  if (conTitulo.length < MINIMO_DEL_INDICE) return null;
  return (
    <nav
      aria-label={t('note.outline')}
      class="border-border bg-bg-subtle rounded-lg border px-4 py-3"
    >
      <h2 class="text-text text-sm font-semibold max-md:hidden">{t('note.outline')}</h2>
      {/* Plegado de entrada en el teléfono: allí taparía la primera nota. */}
      <button
        type="button"
        aria-expanded={abierto}
        aria-controls="indice-notas"
        onClick={() => setAbierto((v) => !v)}
        class="sytue-focus-ring text-text flex w-full items-center justify-between gap-2 rounded-sm text-left text-sm font-semibold md:hidden pointer-coarse:min-h-[max(44px,2.75rem)]"
      >
        {t('note.outline')}
        <Icon name={abierto ? 'chevronUp' : 'chevronDown'} size={16} class="shrink-0" />
      </button>
      <ul id="indice-notas" class={cx('mt-1.5 gap-x-6 sm:columns-2', !abierto && 'max-md:hidden')}>
        {conTitulo.map((n) => (
          <li key={n.id} class="break-inside-avoid">
            <a
              href={`#nota-${n.id}`}
              class="sytue-focus-ring text-text-muted hover:text-text flex items-center rounded-sm py-0.5 text-sm hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
            >
              <span class="min-w-0 break-words">{n.title}</span>
            </a>
          </li>
        ))}
      </ul>
    </nav>
  );
}

/**
 * Las notas como LECTURA, sin manejadores. Lo comparten la página pública y la
 * vista previa de un `.onex` antes de importarlo: es el mismo «enséñame el
 * cuaderno sin dejarme tocarlo».
 *
 * SOLO `text` Y `todo` SE PINTAN COMO HTML. Son los dos tipos cuyo contenido el
 * servicio sanea al guardarlo (allowlist en services/notes/internal/domain/html.go)
 * y al previsualizarlo; el resto de tipos lleva texto plano, y texto plano que se
 * inyecta como HTML es la definición de un agujero. Antes se inyectaba todo.
 */
export function NotasSoloLectura({ t, notes }: { t: T; notes: Note[] }): JSX.Element {
  if (notes.length === 0) {
    return <p class="text-text-muted text-base">{t('empty.noNotes.title')}</p>;
  }
  // Los enlaces a notas de ESTA página se vuelven anclajes: así el cuaderno
  // publicado se lee como un wiki, sin sesión y sin salir de la página.
  const enPagina = new Set(notes.map((n) => n.id));
  return (
    <ul class="grid gap-3">
      {notes.map((n) => (
        <li
          key={n.id}
          id={`nota-${n.id}`}
          class="bg-surface border-border scroll-mt-4 rounded-lg border p-4 shadow-sm"
        >
          {n.title ? <h2 class="text-text mb-1 text-base font-medium">{n.title}</h2> : null}
          <NotaLeida t={t} n={n} enPagina={enPagina} />
        </li>
      ))}
    </ul>
  );
}

/** El cuerpo de UNA nota, solo para leer. También lo abre la papelera. */
export function NotaLeida({
  t,
  n,
  enPagina,
}: {
  t: T;
  n: Note;
  /** Las notas de esta misma página: un enlace a una de ellas es un ancla. */
  enPagina: ReadonlySet<string>;
}): JSX.Element | null {
  if (n.content_cipher)
    // Una nota cifrada se DICE, no se omite: quien mira tiene que ver que
    // ahí hay algo que no puede leer sin su clave.
    return (
      <p class="text-text-subtle inline-flex items-center gap-1 text-base">
        <Icon name="lock" size={16} /> {t('crypto.locked')}
      </p>
    );
  if (n.kind === 'text' || n.kind === 'todo')
    return (
      <CuerpoLeido
        html={enlacesAAnclas(conAnclas(n.content ?? ''), enPagina)}
        adjuntos={adjuntosDe(n)}
      />
    );
  const texto = textoDeNota(n.content ?? '');
  return texto ? <p class="text-text-muted text-base break-words">{texto}</p> : null;
}

/**
 * El texto de una nota con sus imágenes y ficheros (`adjunto:ID`) pintados con los datos
 * que la nota trae en `data.attachments`, como en la app (adjuntos-texto.ts): sin esto,
 * quien abría el enlace veía la imagen rota.
 */
function CuerpoLeido({
  html,
  adjuntos,
}: {
  html: string;
  adjuntos: readonly NoteAttachment[];
}): JSX.Element {
  const ref = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => pintarAdjuntos(ref.current, adjuntos, true), [html, adjuntos]);
  return (
    <div
      ref={ref}
      class="sytue-prose text-text text-base leading-relaxed break-words"
      // eslint-disable-next-line react/no-danger
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
