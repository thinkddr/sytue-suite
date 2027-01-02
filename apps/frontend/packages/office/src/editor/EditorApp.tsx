/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EditorApp — isla raíz del editor Sytue Docs (BLUEPRINT.md §2/§4.4, dueño A1).
 * Compone la capa de datos (useDocument), el estado local de interfaz (ui,
 * pageSetup, fmt, stats) y las zonas: cabecera, ribbon, franja izquierda,
 * lienzo según kind (folio/hoja/diapositivas), panel de ajustes y barra de
 * estado. Construye el EditorContext (contrato §2) y lo pasa por props a cada
 * zona (y por EditorCtx.Provider para piezas profundas).
 *
 * Lo que depende del tipo (el lienzo, los cuerpos de la cinta, sus atajos y su franja)
 * llega aparte, del editor de ese tipo (`./tipos`): cada documento baja solo el suyo.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import {
  Button,
  DialogosDelEditor,
  EmptyState,
  ShortcutsModal,
  ToastProvider,
  marcarAppLista,
} from '@sytue/ui';
import { fetchSession } from '@sytue/auth/client';
import { FranjaPeticion } from '@sytue/shell';
import { driveFolderUrl } from '@sytue/config';
import type { DocKind } from '@sytue/api-clients';
import type { Locale } from '@sytue/i18n';
import { docsT } from '../i18n';
import { r } from '../lib/rutas';
import './editor.css';
// El acabado de las superficies va SIEMPRE detrás del cromo: es la única fuente del lienzo y
// de la sombra del papel, y sin esta línea solo llegaba con el trozo perezoso de cada lienzo.
import './canvas/superficies.css';
import { EMPTY_FORMAT } from './types';
import type { EditorContext, EditorStats, EditorUi, FormatState, PageSetup } from './types';
import { EditorCtx, EditorI18nCtx } from './context';
import { useDocument } from './state/useDocument';
import { exec, getFormatState, setTrackAuthor } from './canvas/exec';
import { EditorLayout } from './layout/EditorLayout';
import { EditorHeader } from './layout/EditorHeader';
import { ImprimirDialog } from './layout/ImprimirDialog';
import { StatusBar } from './layout/StatusBar';
import { LeftRail } from './layout/LeftRail';
import { MobileEditorChrome } from './mobile/MobileEditorChrome';
import { SettingsPanel } from './panels/SettingsPanel';
import { Ribbon } from './ribbon/Ribbon';
import { useEditorDe } from './tipos';
import { useAtajosDelEditor } from './atajos';
import { gruposDeAtajos } from './atajosAyuda';
import { LecturaDeDocus } from './LecturaDeDocus';
import { CompararDialog } from './dialogs/CompararDialog';
import { EcuacionDialog } from './dialogs/EcuacionDialog';
import { PapeleriaDialog } from './dialogs/PapeleriaDialog';
import { EstilosDialog } from './dialogs/EstilosDialog';
import { fijarPersona } from './recuerdos';
import { anclaDeLaActiva } from './slides/mando';

/** Throttle del reflejo de formato bajo el cursor (§4.4: 100 ms). */
const FMT_THROTTLE_MS = 100;

export interface EditorAppProps {
  documentId: string;
  /** Ámbito local: evita mezclar la caché offline entre cuentas del dispositivo. */
  userId: string;
  /** Organización de la sesión: con ella se sabe si su Drive está en la bóveda. */
  tenant?: string | undefined;
  /** Idioma negociado en el servidor (middleware). La isla NO lo detecta por su
   *  cuenta: así el editor y el `<html lang>` no pueden discrepar (§13.1). */
  locale: Locale;
  /** ¿Hay servicio de IA detrás del BFF (SYTUE_AI_URL)? Lo decide el SERVIDOR: sin
   *  él, `/api/ai` responde 503 y la puerta no se pinta. Un botón que siempre
   *  falla es peor que no tenerlo. */
  aiEnabled: boolean;
  /** Carpeta de Drive de la que vino el documento para volver a ella al salir. */
  volverA?: string | undefined;
  /**
   * El tipo del documento, si el servidor lo sabe (`entrarEnDocumento`): su editor se
   * empieza a bajar a la vez que el documento. Sin él, al llegar el documento.
   */
  kind?: DocKind | undefined;
}

export function EditorApp({
  documentId,
  userId,
  tenant,
  locale,
  aiEnabled,
  volverA,
  kind,
}: EditorAppProps): JSX.Element {
  // useDocument usa useToast: el proveedor debe envolver al hook (§4.4).
  return (
    <ToastProvider>
      <EditorShell
        documentId={documentId}
        userId={userId}
        tenant={tenant}
        locale={locale}
        aiEnabled={aiEnabled}
        volverA={volverA}
        kind={kind}
      />
      {/* Una sola vez, aquí: deja los diálogos disponibles para el lienzo de hojas
          y diapositivas y para el ribbon, que hacen su trabajo en funciones
          imperativas y no tienen árbol donde montar uno. */}
      <DialogosDelEditor />
    </ToastProvider>
  );
}

/** Igualdad campo a campo de FormatState (todo escalares): evita re-render por tick. */
function sameFmt(a: FormatState, b: FormatState): boolean {
  return (
    a.bold === b.bold &&
    a.italic === b.italic &&
    a.underline === b.underline &&
    a.strike === b.strike &&
    a.font === b.font &&
    a.size === b.size &&
    a.align === b.align &&
    a.bullet === b.bullet &&
    a.number === b.number &&
    a.checklist === b.checklist &&
    a.heading === b.heading &&
    a.styles === b.styles &&
    a.textStyle === b.textStyle &&
    a.link === b.link &&
    a.inTable === b.inTable &&
    a.section === b.section &&
    a.textBox === b.textBox &&
    a.imageSelected === b.imageSelected &&
    a.canUndo === b.canUndo &&
    a.canRedo === b.canRedo
  );
}

function EditorShell({
  documentId,
  userId,
  tenant,
  locale,
  aiEnabled,
  volverA,
  kind,
}: EditorAppProps): JSX.Element {
  // Antes que nada: lo que se recuerda en el dispositivo es de quien ha entrado.
  fijarPersona(userId);
  const data = useDocument(documentId, userId, tenant);
  const t = docsT(locale);
  // El editor del tipo: con el `kind` de la página, se pide ya, a la vez que el documento.
  const tipo = useEditorDe(data.doc?.kind ?? kind ?? null);

  const [ui, setUiState] = useState<EditorUi>({
    panel: null,
    settingsOpen: false,
    ruler: true,
    zoom: 100,
    formFill: false,
    track: false,
    mobileView: true,
    mobileReadMode: false,
    mobileSheet: null,
  });
  const [pageSetup, setPageSetupState] = useState<PageSetup>({ margin: 96, landscape: false });
  const [fmt, setFmt] = useState<FormatState>(EMPTY_FORMAT);
  const [canvasStats, setCanvasStats] = useState({ pages: 1, page: 1 });

  const setUi = useCallback((patch: Partial<EditorUi>): void => {
    setUiState((prev) => ({ ...prev, ...patch }));
  }, []);

  const setPageSetup = useCallback((patch: Partial<PageSetup>): void => {
    setPageSetupState((prev) => ({ ...prev, ...patch }));
  }, []);

  /** Los lienzos informan pages/page (words lo pone useDocument, §2). */
  const reportStats = useCallback((patch: Partial<EditorStats>): void => {
    setCanvasStats((prev) => {
      const next = { pages: patch.pages ?? prev.pages, page: patch.page ?? prev.page };
      return next.pages === prev.pages && next.page === prev.page ? prev : next;
    });
  }, []);

  const refreshFmt = useCallback((): void => {
    const next = getFormatState();
    setFmt((prev) => (sameFmt(prev, next) ? prev : next));
  }, []);

  /** exec de canvas/exec.ts + reflejo inmediato en el ribbon (un toggle con el
   *  caret colapsado no dispara selectionchange). */
  // LA BARRERA, y va aquí porque `exec` es el único punto por el que pasan los
  // comandos de las cintas, los atajos y los menús contextuales. Apagar solo el
  // `contentEditable` del lienzo dejaba escribir por esas tres vías.
  const execCommand = useCallback<EditorContext['exec']>(
    (command, value) => {
      if (data.soloLectura) return;
      exec(command, value);
      refreshFmt();
    },
    [refreshFmt, data.soloLectura],
  );

  /* Reflejo de formato: selectionchange (throttle 100 ms) + input del lienzo
   * (canUndo/canRedo cambian al teclear sin mover la selección). */
  useEffect(() => {
    let timer: number | null = null;
    const onChange = (): void => {
      if (timer !== null) return;
      timer = window.setTimeout(() => {
        timer = null;
        refreshFmt();
      }, FMT_THROTTLE_MS);
    };
    document.addEventListener('selectionchange', onChange);
    document.addEventListener('input', onChange, true);
    return () => {
      document.removeEventListener('selectionchange', onChange);
      document.removeEventListener('input', onChange, true);
      if (timer !== null) window.clearTimeout(timer);
    };
  }, [refreshFmt]);

  /* Ctrl/⌘ S, F, P y los del zoom, en window (atajos.ts). */
  useAtajosDelEditor(
    data.saveNow,
    setUiState,
    data.doc?.kind === 'presentation' && data.connection !== 'offline',
  );

  /* Autoría de las marcas de control de cambios: nombre + id (sub) de la sesión.
   * Best-effort (si falla, exec usa una reserva); no bloquea el arranque. */
  useEffect(() => {
    let alive = true;
    void fetchSession().then((user) => {
      if (alive && user) setTrackAuthor({ name: user.name, id: user.id });
    });
    return () => {
      alive = false;
    };
  }, []);

  // `sytue:app-ready`: el documento ya está pintado en su lienzo (o el motivo de que no).
  const pintado =
    data.status === 'error' || tipo.fallo || (data.doc !== null && tipo.editor !== null);
  useEffect(() => {
    if (pintado) marcarAppLista();
  }, [pintado]);

  if (
    data.status === 'loading' ||
    (data.status === 'ready' && data.doc === null) ||
    (data.status !== 'error' && data.doc && !tipo.editor && !tipo.fallo)
  ) {
    // Esqueleto del cromo (cabecera · pestañas · ribbon · rail · folio · estado):
    // se percibe más rápido que un spinner y no salta al montar la UI real (§4.4).
    // La clase sytue-editor aporta los tokens de métrica y el lienzo oscuro en dark.
    const block = 'rounded-sm bg-bg-subtle';
    return (
      <div
        class="sytue-editor bg-surface text-text flex h-full min-h-0 w-full flex-col"
        role="status"
        aria-busy="true"
      >
        <span class="sr-only">{t('editor.opening')}</span>
        <div class="flex h-full min-h-0 animate-pulse flex-col" aria-hidden="true">
          <div class="border-border flex h-[var(--editor-header-h)] shrink-0 items-center gap-2 border-b px-3">
            <div class={`${block} h-6 w-6`} />
            <div class={`${block} h-4 w-40`} />
            <div class="ml-auto flex gap-2">
              <div class={`${block} h-6 w-16`} />
              <div class={`${block} h-6 w-6`} />
            </div>
          </div>
          <div class="border-border flex h-[var(--editor-tabs-h)] shrink-0 items-center gap-3 border-b px-3">
            {[48, 64, 56, 72, 60].map((w, i) => (
              <div key={i} class={`${block} h-3`} style={{ width: `${w}px` }} />
            ))}
          </div>
          <div class="border-border flex h-[var(--editor-groups-h)] shrink-0 items-center gap-2 border-b px-3">
            {[120, 96, 140, 88].map((w, i) => (
              <div key={i} class={`${block} h-10`} style={{ width: `${w}px` }} />
            ))}
          </div>
          <div class="flex min-h-0 flex-1">
            <div class="border-border flex w-[var(--editor-rail-w)] shrink-0 flex-col items-center gap-1 border-r py-2">
              {[0, 1, 2].map((i) => (
                <div key={i} class={`${block} h-8 w-8`} />
              ))}
            </div>
            <div
              class="min-h-0 flex-1 overflow-hidden"
              style={{ background: 'var(--editor-canvas-bg)' }}
            >
              <div
                class="mx-auto mt-8 w-[min(70%,720px)] rounded-sm p-12"
                style={{
                  background: 'var(--editor-page-bg)',
                  boxShadow: 'var(--editor-page-shadow)',
                }}
              >
                <div class={`${block} mb-6 h-6 w-1/2`} />
                {Array.from({ length: 8 }, (_, i) => (
                  <div
                    key={i}
                    class={`${block} mb-3 h-3`}
                    style={{ width: `${90 - (i % 3) * 15}%` }}
                  />
                ))}
              </div>
            </div>
          </div>
          <div class="border-border h-[var(--editor-status-h)] shrink-0 border-t" />
        </div>
      </div>
    );
  }

  const editor = tipo.editor;
  if (data.status === 'error' || data.doc === null || !editor) {
    return (
      <div class="bg-surface flex h-full w-full items-center justify-center">
        <EmptyState
          title={t('editor.error.title')}
          description={t('editor.error.description')}
          tone="error"
          action={
            <div class="flex flex-wrap items-center justify-center gap-2">
              <Button size="sm" onClick={() => window.location.reload()}>
                {t('editor.error.retry')}
              </Button>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => (window.location.href = volverA ? driveFolderUrl(volverA) : r('/'))}
              >
                {volverA ? t('pdf.backToDrive') : t('editor.error.back')}
              </Button>
            </div>
          }
        />
      </div>
    );
  }

  const ctx: EditorContext = {
    doc: data.doc,
    kind: data.doc.kind,
    locale,
    t,
    aiEnabled,
    title: data.title,
    setTitle: data.setTitle,
    save: data.save,
    connection: data.connection,
    content: data.content,
    contentEpoch: data.contentEpoch,
    onContentInput: data.onContentInput,
    fmt,
    exec: execCommand,
    ui,
    setUi,
    pageSetup,
    setPageSetup,
    stats: { words: data.words, pages: canvasStats.pages, page: canvasStats.page },
    reportStats,
    peers: data.peers,
    peerCursors: data.peerCursors,
    sendCursor: data.sendCursor,
    comments: data.comments,
    addComment: (body, anchor) =>
      data.addComment(
        body,
        anchor ?? (data.doc?.kind === 'presentation' ? anclaDeLaActiva(t) : null),
      ),
    importComments: data.importComments,
    resolveComment: data.resolveComment,
    removeComment: data.removeComment,
    saveNow: data.saveNow,
    versions: data.versions,
    loadVersions: data.loadVersions,
    createVersion: data.createVersion,
    restoreVersion: data.restoreVersion,
    applyTheme: data.applyTheme,
    previewTheme: data.previewTheme,
    exportAs: data.exportAs,
    print: data.print,
    makeCopy: data.makeCopy,
    sourceRef: data.sourceRef,
    cursorDots: data.cursorDots,
    soloLectura: data.soloLectura,
    esPropietario: data.role === 'owner',
    savingToDrive: data.savingToDrive,
    saveToDrive: data.saveToDrive,
    prepareDrive: data.prepareDrive,
    driveCifrado: data.driveCifrado,
    volverA,
  };

  const { Lienzo, Franja } = editor;

  return (
    // El proveedor de idioma envuelve al del editor: las piezas profundas de las
    // cintas leen la `t` del contexto y sin esto caerían al inglés por defecto
    // aunque el servidor hubiera negociado otra lengua.
    <EditorI18nCtx.Provider value={t}>
      <EditorCtx.Provider value={ctx}>
        <EditorLayout
          kind={ctx.kind}
          aviso={
            data.status === 'ready' && data.doc ? (
              <>
                <FranjaPeticion
                  endpoint={`/api/edit-requests?id=${encodeURIComponent(data.doc.id)}`}
                  soloLectura={data.soloLectura}
                  puedeConceder={data.role === 'owner'}
                  pedida={data.edicionPedida}
                  mensaje={t('editor.readOnly')}
                  locale={locale}
                />
                {/* Con permiso, una hoja protegida es un bloqueo propio: «Editar». */}
                {!data.soloLectura && Franja ? <Franja locale={locale} /> : null}
                {ui.leyendo && <LecturaDeDocus ctx={ctx} />}
              </>
            ) : undefined
          }
          header={<EditorHeader ctx={ctx} />}
          ribbon={<Ribbon ctx={ctx} cuerpos={editor.cuerpos} />}
          rail={<LeftRail ctx={ctx} />}
          main={<Lienzo ctx={ctx} />}
          settings={<SettingsPanel ctx={ctx} />}
          status={<StatusBar ctx={ctx} />}
          mobileChrome={
            <MobileEditorChrome ctx={ctx} panelOpen={ui.panel !== null || ui.settingsOpen} />
          }
          panelOpen={ui.panel !== null || ui.settingsOpen}
        />
        {ui.comparar && <CompararDialog ctx={ctx} onClose={() => setUi({ comparar: false })} />}
        {ui.estilos && <EstilosDialog ctx={ctx} onClose={() => setUi({ estilos: false })} />}
        {ui.ecuacion && <EcuacionDialog ctx={ctx} onClose={() => setUi({ ecuacion: false })} />}
        {ui.papeleria && <PapeleriaDialog ctx={ctx} onClose={() => setUi({ papeleria: false })} />}
        {/* La hoja de atajos (Ctrl+/ y Vista): sale del registro, así que se arma solo
         * al abrirla. Escape la cierra y el Modal devuelve el foco a quien lo tenía. */}
        <ShortcutsModal
          open={ui.atajos === true}
          onClose={() => setUi({ atajos: false })}
          title={t('view.shortcuts')}
          groups={ui.atajos ? gruposDeAtajos(ctx.kind, t, editor.atajos(t)) : []}
        />
        {ui.imprimir ? <ImprimirDialog ctx={ctx} /> : null}
      </EditorCtx.Provider>
    </EditorI18nCtx.Provider>
  );
}
