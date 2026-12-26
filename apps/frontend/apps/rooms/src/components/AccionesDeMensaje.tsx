/**
 * AccionesDeMensaje — piezas de interacción con un mensaje que comparten el
 * histórico del canal (`MessageView`) y el panel de hilo (`ThreadPanel`): las
 * reacciones rápidas de la barra flotante, la fila de chips de reacción, las
 * entradas del menú «…» y la caja de edición inline.
 *
 * Viven aparte para que una respuesta de hilo se maneje EXACTAMENTE igual que un
 * mensaje del canal (mismo menú, mismas etiquetas accesibles, mismo orden): antes el
 * hilo solo pintaba el cuerpo y no se podía reaccionar, editar ni borrar desde él.
 * Cada vista sigue siendo dueña de su estado (qué se edita, qué se confirma borrar);
 * aquí solo está lo que se pinta y qué entrada llama a qué.
 */
import type { JSX } from 'preact';
import { useEffect, useRef } from 'preact/hooks';
import { Button, Icon, cx } from '@sytue/ui';
import { useToastConSesion } from '../lib/toastConSesion.js';
import type { Locale } from '@sytue/i18n';
import { messageLink, type ChatMessage } from '../client/chatApi.js';
import { appUrl, orgActual } from '@sytue/config';
import type { T } from '../i18n/index.js';
import { copyToClipboard } from '../lib/clipboard.js';
import { DIANA_DE_ENLACE, DIANA_DE_LA_TIRA } from '../lib/dianas.js';
import { reactedByLabel } from '../lib/reactions.js';
import {
  PinGlyph,
  BookmarkGlyph,
  CopyGlyph,
  LinkGlyph,
  UnreadGlyph,
  ForwardGlyph,
  EditGlyph,
  TrashGlyph,
  ThreadsGlyph,
  SeenGlyph,
  NoteGlyph,
} from './glyphs.js';
import type { MenuEntry } from './MessageMenu.js';
import { EmojiToken } from './MessageBody.js';
import { EmojiPickerButton } from './EmojiPicker.js';
import { CLAVE_RECIENTES, rapidas, SIN_RECIENTES } from '../lib/emojiRecientes.js';
import { cuerpoPlegado } from '../lib/plegar.js';
import { useLocal } from '../lib/local.js';

/**
 * La barra de acciones de un mensaje tiene DOS sitios, según con qué se abra.
 *
 * Con el puntero o el teclado flota en la esquina de arriba de la fila (cada vista le
 * pone su posición). Con el dedo no: flotando tapaba el nombre y la hora del propio
 * mensaje —o el de encima— con unos botones de 28 px. Ahí va EN LÍNEA, bajo el
 * mensaje: una tira sin caja, con dianas de 44 px (`data-suelo-tactil`), que empuja
 * lo de debajo en vez de taparlo. La fila que la lleva necesita `flex-wrap` (la tira
 * es `basis-full` y cae a su renglón).
 */
export const BARRA_FLOTANTE =
  'sytue-popover-surface border-border-strong/80 bg-surface-raised pointer-events-none absolute z-10 flex items-center gap-0.5 rounded-lg marco:rounded-full marco:px-1 border p-0.5 opacity-0 shadow-[var(--shadow-md)] transition-opacity duration-150 group-hover:pointer-events-auto group-hover:opacity-100 focus-within:pointer-events-auto focus-within:opacity-100';
/**
 * Sin hueco entre botones y desde el borde de la fila, no desde el texto: siete dianas
 * de 44 son 308 px, y sangradas bajo el texto la última caía a un segundo renglón en
 * un teléfono de 390.
 */
export const BARRA_EN_LINEA = 'order-last flex basis-full flex-wrap items-center pt-1';

/** Copia un texto al portapapeles y avisa con un toast del resultado. */
export function useCopiarConAviso(t: T): (texto: string, okTitle: string) => void {
  const toast = useToastConSesion();
  return (texto, okTitle) => {
    void copyToClipboard(texto).then((ok) =>
      toast.notify(
        ok
          ? { tone: 'success', title: okTitle }
          : { tone: 'danger', title: t('message.copyFailed') },
      ),
    );
  };
}

/** Qué sabe la vista del mensaje y qué acciones ofrece. Una acción ausente no sale
 *  en el menú: el hilo, p. ej., no ofrece «Marcar como no leído» (el no leído es
 *  del canal, no de una respuesta). */
export interface ContextoDelMenu {
  t: T;
  copiar: (texto: string, okTitle: string) => void;
  pinned?: boolean | undefined;
  saved?: boolean | undefined;
  following?: boolean | undefined;
  blocked?: boolean | undefined;
  onTogglePin?: ((m: ChatMessage, pinned: boolean) => void) | undefined;
  onToggleSave?: ((m: ChatMessage, saved: boolean) => void) | undefined;
  onToggleFollow?: ((m: ChatMessage, following: boolean) => void) | undefined;
  onForward?: ((m: ChatMessage) => void) | undefined;
  onMarkUnread?: ((m: ChatMessage) => void) | undefined;
  /** Abre «Visto por» (solo se ofrece en los mensajes propios). */
  onReaders?: ((m: ChatMessage) => void) | undefined;
  /** Abre la edición inline del mensaje propio. */
  onEdit?: ((m: ChatMessage) => void) | undefined;
  /** Lleva el mensaje citado a la caja del canal. */
  onQuote?: ((m: ChatMessage) => void) | undefined;
  /** Pide un aviso para este mensaje, o quita el que tiene (`recordado`). */
  recordado?: boolean | undefined;
  onRemind?: ((m: ChatMessage, recordado: boolean) => void) | undefined;
  /** Empieza a seleccionar mensajes por este. */
  onSelectMany?: ((m: ChatMessage) => void) | undefined;
  /** Pide el borrado del mensaje propio. */
  onDelete?: ((m: ChatMessage) => void) | undefined;
  onReport?: ((m: ChatMessage) => void) | undefined;
  onToggleBlock?: ((m: ChatMessage, blocked: boolean) => void) | undefined;
}

/** Construye las entradas del menú «…» de un mensaje (según estado y permisos). */
export function entradasDelMenu(m: ChatMessage, c: ContextoDelMenu): MenuEntry[] {
  const { t } = c;
  const items: MenuEntry[] = [];
  if (c.onTogglePin) {
    const pinned = c.pinned ?? false;
    const onTogglePin = c.onTogglePin;
    items.push({
      key: 'pin',
      label: pinned ? t('message.unpin') : t('message.pin'),
      icon: <PinGlyph size={16} />,
      onSelect: () => onTogglePin(m, pinned),
    });
  }
  if (c.onToggleSave) {
    const saved = c.saved ?? false;
    const onToggleSave = c.onToggleSave;
    items.push({
      key: 'save',
      label: saved ? t('message.unsave') : t('action.save'),
      icon: <BookmarkGlyph size={16} />,
      onSelect: () => onToggleSave(m, saved),
    });
  }
  // «Seguir mensaje» (paridad Mattermost): solo en mensajes RAÍZ — el servicio
  // rechaza seguir una respuesta (exige parent_id IS NULL).
  if (c.onToggleFollow && !m.parentId) {
    const following = c.following ?? false;
    const onToggleFollow = c.onToggleFollow;
    items.push({
      key: 'follow',
      label: following ? t('thread.unfollowShort') : t('message.follow'),
      icon: <ThreadsGlyph size={16} />,
      onSelect: () => onToggleFollow(m, following),
    });
  }
  if (c.onQuote) {
    const onQuote = c.onQuote;
    items.push({
      key: 'quote',
      label: t('message.quote'),
      icon: <Icon name="quote" size={16} />,
      onSelect: () => onQuote(m),
    });
  }
  if (c.onRemind) {
    const recordado = c.recordado ?? false;
    const onRemind = c.onRemind;
    items.push({
      key: 'remind',
      label: recordado ? t('remind.cancel') : t('remind.action'),
      icon: <Icon name="clock" size={16} />,
      onSelect: () => onRemind(m, recordado),
    });
  }
  items.push({
    key: 'copy',
    label: t('message.copyText'),
    icon: <CopyGlyph size={16} />,
    onSelect: () => c.copiar(m.body, t('message.copied')),
  });
  items.push({
    key: 'link',
    label: t('message.copyLink'),
    icon: <LinkGlyph size={16} />,
    onSelect: () => c.copiar(messageLink(m.channelId, m.id), t('message.linkCopied')),
  });
  // «Guardar en Notes»: abre Sytue Notepads con una nota nueva ya vinculada a este
  // mensaje. NO se copia el texto al otro lado — se guarda la REFERENCIA, así
  // que quien abra la nota sigue pasando por el permiso del canal.
  //
  // El host sale de `appDomains` (@sytue/config), que ya lo deriva del emisor
  // OIDC del entorno: es lo mismo que hace el conmutador de aplicaciones, y
  // ahorra bajar una URL más por props hasta aquí. La organización (ADR 0056)
  // es la de la URL vista (`orgActual`): la referencia apunta al mensaje de
  // ESTA organización, y en el navegador el evento siempre la tiene a mano.
  items.push({
    key: 'to-notes',
    label: t('message.saveToNotes'),
    icon: <NoteGlyph size={16} />,
    onSelect: () => {
      const rotulo = m.body.trim().slice(0, 120);
      window.open(
        `${appUrl('notes', '', orgActual('/rooms'))}/?link=room_message:${encodeURIComponent(m.id)}&label=${encodeURIComponent(rotulo)}`,
        '_blank',
        'noopener,noreferrer',
      );
    },
  });
  if (c.onForward) {
    const onForward = c.onForward;
    items.push({
      key: 'forward',
      label: t('message.forward'),
      icon: <ForwardGlyph size={16} />,
      onSelect: () => onForward(m),
    });
  }
  if (c.onMarkUnread) {
    const onMarkUnread = c.onMarkUnread;
    items.push({
      key: 'unread',
      label: t('message.markUnread'),
      icon: <UnreadGlyph size={16} />,
      onSelect: () => onMarkUnread(m),
    });
  }
  if (c.onSelectMany) {
    const onSelectMany = c.onSelectMany;
    items.push({
      key: 'select',
      label: t('select.action'),
      icon: <Icon name="check" size={16} />,
      onSelect: () => onSelectMany(m),
    });
  }
  // «Visto por» solo en los PROPIOS: saber quién ha leído lo que escribió otro
  // no ayuda a nadie a trabajar y sí convierte el chat en un panel de control
  // sobre los compañeros.
  if (m.mine && c.onReaders) {
    const onReaders = c.onReaders;
    items.push({
      key: 'readers',
      label: t('message.readersTitle'),
      icon: <SeenGlyph size={16} />,
      onSelect: () => onReaders(m),
    });
  }
  if (m.mine && (c.onEdit || c.onDelete)) {
    items.push('separator');
    if (c.onEdit) {
      const onEdit = c.onEdit;
      items.push({
        key: 'edit',
        label: t('action.edit'),
        icon: <EditGlyph size={16} />,
        onSelect: () => onEdit(m),
      });
    }
    if (c.onDelete) {
      const onDelete = c.onDelete;
      items.push({
        key: 'delete',
        label: t('action.delete'),
        icon: <TrashGlyph size={16} />,
        danger: true,
        onSelect: () => onDelete(m),
      });
    }
  }
  // Denunciar y bloquear: solo sobre lo AJENO y de una persona (un bot no se
  // bloquea: se quita la integración).
  if (!m.mine && !m.isBot && (c.onReport || c.onToggleBlock)) {
    const blocked = c.blocked ?? false;
    items.push('separator');
    if (c.onReport) {
      const onReport = c.onReport;
      items.push({
        key: 'report',
        label: t('report.message'),
        icon: <Icon name="warning" size={16} />,
        danger: true,
        onSelect: () => onReport(m),
      });
    }
    if (c.onToggleBlock) {
      const onToggleBlock = c.onToggleBlock;
      items.push({
        key: 'block',
        label: t(blocked ? 'block.unblock' : 'block.block', { name: m.author.name }),
        danger: !blocked,
        onSelect: () => onToggleBlock(m, blocked),
      });
    }
  }
  return items;
}

/** Clases de los botones de la barra flotante de acciones (28 px, glifo centrado). */
export const BOTON_DE_BARRA =
  'flex h-7 w-7 items-center justify-center rounded text-text-muted transition-colors duration-150 hover:bg-bg-subtle hover:text-text sytue-focus-ring';

/** Los cuatro últimos emoji usados + selector completo, para la barra flotante. */
export function ReaccionesRapidas({
  m,
  onReact,
  t,
}: {
  m: ChatMessage;
  onReact: (messageId: string, emoji: string) => void;
  t: T;
}): JSX.Element {
  const [recientes] = useLocal(CLAVE_RECIENTES, SIN_RECIENTES);
  return (
    <>
      {rapidas(recientes).map((emoji) => (
        <button
          key={emoji}
          type="button"
          aria-label={t('reaction.with', { emoji })}
          onClick={() => onReact(m.id, emoji)}
          class="hover:bg-bg-subtle flex h-7 w-7 items-center justify-center rounded text-sm transition-colors duration-150"
        >
          {emoji}
        </button>
      ))}
      {/* Selector de emoji completo: reaccionar con cualquiera, no solo el set rápido. */}
      <EmojiPickerButton
        onPick={(glyph) => onReact(m.id, glyph)}
        t={t}
        label={t('reaction.withAny')}
        title={t('reaction.react')}
        size={16}
        triggerClass={BOTON_DE_BARRA}
      />
    </>
  );
}

/** Chips de reacción de un mensaje + «+» para añadir otra. Sin contenedor: la vista
 *  decide con qué más comparten fila (indicador de hilo, «Siguiendo»…). */
export function FilaDeReacciones({
  m,
  onReact,
  memberNames,
  locale,
  t,
}: {
  m: ChatMessage;
  onReact?: ((messageId: string, emoji: string) => void) | undefined;
  memberNames?: Record<string, string> | undefined;
  locale: Locale;
  t: T;
}): JSX.Element {
  return (
    <>
      {(m.reactions ?? []).map((r) => {
        // «Quién reaccionó»: nombres de los reactores (tooltip nativo + etiqueta
        // accesible). Sin `subs` del servicio cae al emoji + conteo de siempre.
        const who = reactedByLabel(locale, t, r.emoji, r.subs, memberNames);
        return (
          <button
            key={r.emoji}
            type="button"
            aria-pressed={r.mine ? 'true' : 'false'}
            aria-label={t(r.mine ? 'reaction.removeMine' : 'reaction.add', {
              what: who ?? `${r.emoji} ${r.count}`,
            })}
            {...(who ? { title: who } : {})}
            onClick={() => onReact?.(m.id, r.emoji)}
            class={cx(
              'rounded-control sytue-focus-ring inline-flex items-center gap-1 border px-2 py-0.5 text-xs font-medium tabular-nums transition-colors duration-150 pointer-coarse:px-2.5',
              DIANA_DE_LA_TIRA,
              r.mine
                ? // Texto coloreado con el rol -text (AA sobre su tinte, §1.6);
                  // el hover del borde tambien remapea bien en oscuro.
                  'border-primary bg-selected text-primary-text hover:border-primary-text'
                : 'border-border bg-surface text-text-muted hover:border-border-strong hover:bg-bg-subtle',
            )}
          >
            <span aria-hidden="true">
              <EmojiToken token={r.emoji} />
            </span>
            <span>{r.count}</span>
          </button>
        );
      })}
      {/* «+» al final de las reacciones: añadir otra con cualquier emoji. */}
      {onReact && (m.reactions?.length ?? 0) > 0 ? (
        <EmojiPickerButton
          onPick={(glyph) => onReact(m.id, glyph)}
          t={t}
          label={t('reaction.addOne')}
          title={t('reaction.addOne')}
          triggerClass={cx(
            'inline-flex h-6 items-center justify-center rounded-control border border-border bg-surface px-2 text-text-muted transition-colors duration-150 hover:border-border-strong hover:bg-bg-subtle pointer-coarse:min-w-[max(44px,2.75rem)] sytue-focus-ring',
            DIANA_DE_LA_TIRA,
          )}
        >
          <span class="text-sm leading-none font-semibold" aria-hidden="true">
            +
          </span>
        </EmojiPickerButton>
      ) : null}
    </>
  );
}

/** Caja de edición inline de un mensaje propio: Intro guarda, Mayús+Intro salta de
 *  línea y Esc cancela, como en el compositor. */
export function CajaDeEdicion({
  valor,
  onInput,
  onGuardar,
  onCancelar,
  cajaRef,
  t,
}: {
  valor: string;
  onInput: (valor: string) => void;
  onGuardar: () => void;
  onCancelar: () => void;
  /** Ref de la caja: quien la monta decide cuándo y cómo enfocarla. */
  cajaRef?: ((el: HTMLTextAreaElement | null) => void) | undefined;
  t: T;
}): JSX.Element {
  return (
    <div class="mt-0.5">
      <textarea
        {...(cajaRef ? { ref: cajaRef } : {})}
        aria-label={t('message.edit')}
        value={valor}
        autofocus
        rows={Math.min(6, valor.split('\n').length)}
        onInput={(e) => onInput((e.target as HTMLTextAreaElement).value)}
        onKeyDown={(e) => {
          if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            onGuardar();
          } else if (e.key === 'Escape') {
            e.preventDefault();
            onCancelar();
          }
        }}
        class="border-border bg-surface text-text sytue-focus-ring w-full resize-none rounded-md border px-2.5 py-1.5 text-base outline-none"
      />
      <div class="mt-1 flex items-center gap-2">
        <Button size="sm" onClick={onGuardar}>
          {t('action.save')}
        </Button>
        <Button size="sm" variant="secondary" onClick={onCancelar}>
          {t('action.cancel')}
        </Button>
        <span class="sytue-meta">{t('message.editHint')}</span>
      </div>
    </div>
  );
}

/**
 * El cuerpo de un mensaje con lo largo plegado y su «Ver más» debajo. Quién está
 * desplegado lo sabe la vista: en el histórico la fila se desmonta al salir de la pantalla
 * y se volvería a plegar sola.
 */
export function CuerpoPlegable({
  cuerpo,
  desplegado,
  onAlternar,
  pinta,
  t,
}: {
  cuerpo: string;
  desplegado: boolean;
  onAlternar: () => void;
  /** Pinta el texto que toque (el `<p>` con sus marcas es de cada vista). */
  pinta: (texto: string) => JSX.Element;
  t: T;
}): JSX.Element {
  const corto = cuerpoPlegado(cuerpo);
  return (
    <>
      {pinta(corto === null || desplegado ? cuerpo : corto)}
      {corto === null ? null : (
        <button
          type="button"
          aria-expanded={desplegado}
          onClick={(e) => {
            // Con el dedo, el toque no despliega además la barra del mensaje.
            e.stopPropagation();
            onAlternar();
          }}
          class="text-primary-text sytue-focus-ring mt-0.5 rounded-sm text-sm font-medium hover:underline pointer-coarse:min-h-[max(44px,2.75rem)]"
        >
          {t(desplegado ? 'message.showLess' : 'message.showMore')}
        </button>
      )}
    </>
  );
}

/**
 * Lo que ocupa el sitio de un mensaje mientras corre el plazo para deshacer su borrado
 * (`lib/borradoPendiente.ts`). Dice que SE VA A borrar: todavía existe.
 */
export function BorradoEnEspera({ onDeshacer, t }: { onDeshacer: () => void; t: T }): JSX.Element {
  const ref = useRef<HTMLButtonElement>(null);
  // El menú desde el que se borró se ha ido con la barra del mensaje: sin esto el foco
  // caería al <body> y deshacer con el teclado sería ir a buscarlo.
  useEffect(() => {
    if (!document.activeElement || document.activeElement === document.body) {
      ref.current?.focus({ preventScroll: true });
    }
  }, []);
  return (
    <p class="text-text-muted flex flex-wrap items-center gap-x-2 text-sm italic" role="status">
      {t('message.deleting')}
      <button
        ref={ref}
        type="button"
        onClick={(e) => {
          e.stopPropagation();
          onDeshacer();
        }}
        class="text-primary-text sytue-focus-ring rounded-sm font-semibold not-italic hover:underline pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:px-1"
      >
        {t('message.undo')}
      </button>
    </p>
  );
}

/** Aviso de envío fallido con «Reintentar»: icono + texto (nunca solo color), igual
 *  en el canal que en el hilo. */
export function AvisoDeEnvioFallido({
  m,
  onResend,
  t,
}: {
  m: ChatMessage;
  onResend?: ((m: ChatMessage) => void) | undefined;
  t: T;
}): JSX.Element {
  return (
    <p class="text-danger-text mt-0.5 flex items-center gap-1.5 text-xs">
      <Icon name="warning" size={12} />
      <span>{t('message.sendFailed')}</span>
      {onResend ? (
        <button
          type="button"
          class={cx(
            'hover:text-text sytue-focus-ring rounded-sm font-semibold underline underline-offset-2 transition-colors duration-150',
            DIANA_DE_ENLACE,
          )}
          onClick={() => onResend(m)}
        >
          {t('action.retry')}
        </button>
      ) : null}
    </p>
  );
}
