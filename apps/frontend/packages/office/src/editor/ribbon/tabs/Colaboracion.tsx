/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pestaña «Colaboración» del ribbon (BLUEPRINT.md §6.3 + encargo B5):
 * comentarios (nuevo sobre la selección, o sobre la celda activa en una hoja, + mostrar/ocultar panel), control de
 * cambios (marca la edición con autoría —<ins>/<del> data-track— en el HTML del
 * folio; solo kind document), versiones (guardar + historial) y compartir
 * (mismo diálogo que la cabecera: copiar enlace + toast).
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import { useConfirm, usePrompt, useToast } from '@sytue/ui';
import {
  getEditorRoot,
  removeCommentMark,
  resolveTrackedChanges,
  wrapSelectionForComment,
} from '../../canvas/exec';
import { quitarTabulaciones } from '../../canvas/tabulaciones';
import { autoformatoActivo, fijarAutoformato } from '../../canvas/autoformato';
import { withTrackFlag } from '../../trackchanges';
import { ShareDialog } from '../../dialogs/ShareDialog';
import { EditorIcon } from '../../icons';
import type { EditorContext } from '../../types';
import { MenuHistorial } from '../../HistorialVersiones';
import { RibbonButton, RibbonGroup, RibbonSeparator } from '../primitives';
import { RibbonPopover } from '../emergente';
import { AutocorreccionCuerpo } from '../docus/cuerpos';
import { ProtegerSeccionCuerpo } from '../docus/ProtegerSeccion';
import { readSheetCellAnchor } from '../../sheets/mando';

/** Receta de foco visible del blueprint (§0.6): nunca outline:none sin reemplazo. */
// El anillo canónico vive en `@sytue/ui/styles.css` (.sytue-focus-ring): una sola
// definición para toda la suite, en vez de la copia que cada fichero perdía a su manera.
const FOCUS_RING = 'sytue-focus-ring';

/** Botón-icono 28×28 con la misma receta que las primitivas (§5); aquí en local
 *  porque el disparador del diálogo necesita aria-haspopup/aria-expanded, que
 *  RibbonButton no expone (semántica de diálogo, no de toggle). */
const ICON_BTN =
  'inline-flex h-7 w-7 items-center justify-center rounded-sm text-text-muted ' +
  'hover:bg-bg-subtle hover:text-text ' +
  FOCUS_RING;

/** Botón compacto con texto (disparador del historial), a juego con RibbonSelect. */
const CHIP_BTN =
  'inline-flex h-7 cursor-pointer items-center gap-1 rounded-sm border border-border bg-surface px-2 text-xs text-text hover:bg-bg-subtle ' +
  // Abierto (el menú de Historial, el panel de Actividad) se dice como en los botones de la
  // cinta: relleno `selected`. Sin esto, con el panel abierto el botón no cambiaba nada.
  'aria-expanded:bg-selected aria-pressed:bg-selected ' +
  'disabled:pointer-events-none disabled:opacity-40 ' +
  FOCUS_RING;

/** «Actividad»: abre el panel de auditoría del documento (solo el propietario). */
function ActividadBoton({ ctx }: { ctx: EditorContext }): JSX.Element {
  const abierto = ctx.ui.panel === 'actividad';
  return (
    <button
      type="button"
      class={CHIP_BTN}
      title={ctx.t('audit.history')}
      aria-pressed={abierto}
      disabled={ctx.connection === 'offline'}
      onClick={() => ctx.setUi({ panel: abierto ? null : 'actividad' })}
    >
      {ctx.t('audit.history')}
    </button>
  );
}

export function ColaboracionTab({ ctx }: { ctx: EditorContext }): JSX.Element {
  // Comentarios y versiones pedían su dato con el diálogo del navegador.
  const { confirmar, dialogo: dialogoConfirmar } = useConfirm();
  const { preguntar, dialogo: dialogoPreguntar } = usePrompt();
  const toast = useToast();
  const t = ctx.t;
  const offline = ctx.connection === 'offline';
  const comentariosVisibles = ctx.ui.panel === 'comentarios';
  // Preferencia de quien escribe (por navegador), no del documento: no pasa por el modelo.
  const [autoformato, setAutoformato] = useState(autoformatoActivo);

  /** Comentario anclado a la selección: se envuelve lo seleccionado en un
   *  `<mark data-comment-id>` (resaltado sutil que persiste en el HTML del folio)
   *  ANTES del prompt —que colapsa la selección— y el ancla `{ mark, text }` viaja
   *  en el comentario. Sin selección → comentario de documento (ancla null). */
  const nuevoComentario = async (): Promise<void> => {
    // En una hoja el comentario va pegado a la celda activa (`sheets/anclaCelda.ts`), como en
    // Excel y Sheets: la rejilla lo marca con su triángulo y sigue a la celda si se insertan
    // filas o columnas. Sin hoja montada (no debería pasar) queda suelto.
    if (ctx.kind === 'spreadsheet') {
      const celda = readSheetCellAnchor();
      const body = await preguntar({ mensaje: t('comments.newPrompt') });
      if (body === null || !body.trim()) return;
      void ctx
        .addComment(body.trim(), celda)
        .then(() => toast.notify({ tone: 'success', title: t('comments.added') }))
        .catch(() => toast.notify({ tone: 'danger', title: t('comments.addError') }));
      ctx.setUi({ panel: 'comentarios' });
      return;
    }
    const markId = crypto.randomUUID().replace(/-/g, '').slice(0, 12);
    const cita = wrapSelectionForComment(markId); // null si no hay selección de texto
    const body = await preguntar({ mensaje: t('comments.newPrompt') });
    if (body === null || !body.trim()) {
      if (cita !== null) removeCommentMark(markId); // cancelar: deshacer el marcado
      return;
    }
    const anchor = cita !== null ? { mark: markId, text: cita } : null;
    void ctx
      .addComment(body.trim(), anchor)
      .then(() => toast.notify({ tone: 'success', title: t('comments.added') }))
      .catch(() => {
        if (cita !== null) removeCommentMark(markId); // backend falló: sin ancla huérfana
        toast.notify({ tone: 'danger', title: t('comments.addError') });
      });
    // Abrir el panel para ver el hilo recién creado.
    ctx.setUi({ panel: 'comentarios' });
  };

  /** Conmuta el control de cambios y PERSISTE el modo en el HTML del folio (la
   *  sentinela al frente del contenido, que ES el modelo): así reabrir el doc lo
   *  restaura, aunque no se llegue a teclear tras conmutar. */
  const conmutarControlCambios = (): void => {
    const on = !ctx.ui.track;
    ctx.setUi({ track: on });
    const root = getEditorRoot();
    if (root) ctx.onContentInput(withTrackFlag(quitarTabulaciones(root.innerHTML), on));
  };

  /** Consolida (aceptar) o descarta (rechazar) TODAS las marcas rastreadas. Pide
   *  confirmación: es masivo y no entra en el deshacer nativo (swap de innerHTML). */
  const resolverCambios = async (accept: boolean): Promise<void> => {
    const ok = await confirmar({
      mensaje: t(accept ? 'review.acceptAll.confirm' : 'review.rejectAll.confirm'),
      confirmLabel: t(accept ? 'review.acceptAll' : 'review.rejectAll'),
      ...(accept ? {} : { tone: 'danger' as const }),
    });
    if (!ok) return;
    if (resolveTrackedChanges(accept))
      toast.notify({
        tone: 'success',
        title: t(accept ? 'review.accepted' : 'review.rejected'),
      });
    else toast.notify({ tone: 'info', title: t('review.nothing') });
  };

  const guardarVersion = async (): Promise<void> => {
    // Mismo flujo que el menú Archivo (§6.3): etiqueta OPCIONAL —por eso
    // `permitirVacio`—; cancelar aborta.
    const label = await preguntar({ mensaje: t('versions.labelPrompt'), permitirVacio: true });
    if (label === null) return;
    void ctx
      .createVersion(label || undefined)
      .then(() => toast.notify({ tone: 'success', title: t('versions.saved') }))
      .catch(() => toast.notify({ tone: 'danger', title: t('versions.saveError') }));
  };

  const accesibilidad = (
    <RibbonButton
      commandId="accessibilityCheck"
      icon="accessibility"
      active={ctx.ui.panel === 'accesibilidad'}
      onAction={() =>
        ctx.setUi({ panel: ctx.ui.panel === 'accesibilidad' ? null : 'accesibilidad' })
      }
    />
  );

  return (
    <>
      <RibbonGroup label={t('group.comments')}>
        <RibbonButton
          commandId="commentNew"
          icon="commentAdd"
          disabled={offline}
          onAction={() => void nuevoComentario()}
        />
        <RibbonButton
          commandId="commentsPanel"
          icon="commentList"
          label={t(comentariosVisibles ? 'comments.hide' : 'comments.show')}
          active={comentariosVisibles}
          onAction={() => ctx.setUi({ panel: comentariosVisibles ? null : 'comentarios' })}
        />
      </RibbonGroup>

      <RibbonSeparator />

      {/* Control de cambios: solo el folio (kind document) rastrea la edición. Al
          activarlo, lo tecleado/pegado se marca como <ins> y lo borrado como <del>
          con autoría; las marcas viven en el HTML y persisten con el autosave. */}
      {ctx.kind === 'document' && (
        <>
          <RibbonGroup label={t('group.review')}>
            <RibbonButton
              commandId="trackChanges"
              icon="trackChanges"
              active={ctx.ui.track}
              onAction={conmutarControlCambios}
            />
            {/* Autoformato Markdown al escribir («# » título, «- » viñetas, «[ ] » casillas,
             **negrita**…): encendido por defecto, como en Google Docs. */}
            <RibbonButton
              commandId="markdownAutoformat"
              icon="markdown"
              active={autoformato}
              onAction={() => {
                fijarAutoformato(!autoformato);
                setAutoformato(!autoformato);
              }}
            />
            <RibbonPopover
              commandId="autocorrect"
              icon="autocorrect"
              label={t('autocorrect.title')}
              clase="w-80 max-w-[calc(100vw-16px)]"
              render={() => <AutocorreccionCuerpo ctx={ctx} />}
            />
            <RibbonPopover
              commandId="sectionProtect"
              icon="lock"
              label={t('section.protect')}
              clase="w-80 max-w-[calc(100vw-16px)]"
              render={({ close }) => <ProtegerSeccionCuerpo ctx={ctx} close={close} />}
            />
            {accesibilidad}
            <RibbonButton
              commandId="readAloud"
              icon="volume"
              active={ctx.ui.leyendo === true}
              disabled={ctx.stats.words === 0}
              onAction={() => ctx.setUi({ leyendo: !ctx.ui.leyendo })}
            />
            {/* Abre el panel de revisión (aceptar/rechazar cambio a cambio + navegar). */}
            <RibbonButton
              commandId="reviewPanel"
              icon="panelRight"
              label={t(ctx.ui.panel === 'revision' ? 'review.panelHide' : 'review.panel')}
              active={ctx.ui.panel === 'revision'}
              onAction={() => ctx.setUi({ panel: ctx.ui.panel === 'revision' ? null : 'revision' })}
            />
            <RibbonButton
              commandId="compareDocuments"
              icon="compare"
              disabled={offline || ctx.soloLectura}
              onAction={() => ctx.setUi({ comparar: true })}
            />
            <RibbonButton
              commandId="acceptAllChanges"
              icon="check"
              onAction={() => void resolverCambios(true)}
            />
            <RibbonButton
              commandId="rejectAllChanges"
              icon="close"
              onAction={() => void resolverCambios(false)}
            />
          </RibbonGroup>

          <RibbonSeparator />
        </>
      )}

      {ctx.kind === 'presentation' && (
        <>
          <RibbonGroup label={t('group.review')}>{accesibilidad}</RibbonGroup>
          <RibbonSeparator />
        </>
      )}

      <RibbonGroup label={t('group.versions')}>
        <RibbonButton
          commandId="versionSave"
          icon="history"
          disabled={offline}
          onAction={() => void guardarVersion()}
        />
        {/* El desplegable es el mismo que abre el chip de guardado de la cabecera. */}
        <MenuHistorial
          ctx={ctx}
          trigger={(trigger) => (
            <button
              type="button"
              class={CHIP_BTN}
              title={t('versions.history')}
              {...trigger}
              disabled={offline}
            >
              {t('versions.historyShort')}
              <EditorIcon name="chevronDown" size="sm" />
            </button>
          )}
        />
        {ctx.esPropietario && <ActividadBoton ctx={ctx} />}
      </RibbonGroup>

      <RibbonSeparator />

      <RibbonGroup label={t('group.share')}>
        {/* Mismo popover que la cabecera (§6.1.6); aquí el disparador es el icono del ribbon. */}
        <ShareDialog
          ctx={ctx}
          align="start"
          trigger={(trigger) => (
            <button
              type="button"
              class={ICON_BTN}
              aria-label={t('share.action')}
              title={t('share.action')}
              {...trigger}
              disabled={offline}
            >
              <EditorIcon name="share" />
            </button>
          )}
        />
      </RibbonGroup>
      {dialogoConfirmar}
      {dialogoPreguntar}
    </>
  );
}
