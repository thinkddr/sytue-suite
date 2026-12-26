/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * TagsModal — el editor de etiquetas CON ESTADO.
 *
 * Una etiqueta aquí no es una palabra suelta: es un eje («Prioridad») con estados
 * excluyentes («Alta», «Media», «Baja»). Marcar uno sustituye al anterior de la
 * MISMA etiqueta, que es lo que la distingue de una lista de palabras y lo que
 * permite filtrar por «prioridad alta» sin que nadie pueda estar en dos a la vez.
 *
 * Cada estado puede llevar un atajo de un carácter: con una nota seleccionada,
 * pulsarlo aplica el estado. Es lo que hace que etiquetar cincuenta notas sea
 * rápido en vez de cincuenta veces tres clics.
 */
import type { JSX } from 'preact';
import { useState } from 'preact/hooks';
import {
  Button,
  EmptyState,
  Icon,
  Input,
  Modal,
  SelectorDeColor,
  useConfirm,
  useToast,
} from '@sytue/ui';
import { PALETA_DE_USUARIO, claveDeColorDeUsuario, colorDeUsuario } from '@sytue/config';
import { useI18n } from '@sytue/i18n/preact';
import type { Tag, TagState } from '@sytue/api-clients';
import type { T } from '../i18n/index.js';

interface Props {
  t: T;
  tags: Tag[];
  onClose: () => void;
  onSave: (input: { name: string; states: TagState[] }, id?: string) => Promise<void>;
  onDelete: (id: string) => Promise<void>;
}

/**
 * Los tonos que estrena cada estado nuevo, por turno: de la paleta de colores de usuario
 * (la misma de cuadernos, calendarios y etiquetas de Mail), saltando de matiz para que
 * dos estados seguidos no salgan casi iguales. El primero es el de un estado nuevo.
 */
const COLORES = ['red', 'brass', 'green', 'cyan', 'blue', 'plum', 'slate'].map(
  (id) => PALETA_DE_USUARIO.find((c) => c.id === id)!.valor,
);

/** Una etiqueta vacía, para empezar. Nace con un estado: una etiqueta sin
 *  estados no se puede aplicar a nada, así que no tiene sentido guardarla. */
const NUEVA = (): { name: string; states: TagState[] } => ({
  name: '',
  states: [{ name: '', color: COLORES[0]!, emoji: '', shortcut: '' }],
});

const ID_NOMBRE = 'etiqueta-nombre';
const ID_ESTADO = 'etiqueta-estado';

/** Lo que falta por rellenar, bajo su campo. */
function Falta({ id, texto }: { id: string; texto: string }): JSX.Element {
  return (
    <p id={id} class="text-danger-text flex items-start gap-1 text-xs" role="alert">
      <Icon name="danger" size={16} class="mt-[calc((1lh-16px)/2)]" />
      {texto}
    </p>
  );
}

export function TagsModal({ t, tags, onClose, onSave, onDelete }: Props): JSX.Element {
  const { confirmar, dialogo } = useConfirm();
  // El nombre de cada tono es del catálogo común: lo comparten todas las apps.
  const tc = useI18n().t;
  const [editando, setEditando] = useState<{
    id?: string;
    name: string;
    states: TagState[];
  } | null>(null);
  const [guardando, setGuardando] = useState(false);
  const [eliminando, setEliminando] = useState<string | null>(null);
  // Qué falta por rellenar; se quita al escribir en su campo.
  const [falta, setFalta] = useState<'nombre' | 'estado' | null>(null);
  const toast = useToast();

  const editar = (e: typeof editando) => {
    setFalta(null);
    setEditando(e);
  };

  const guardar = async () => {
    if (!editando || guardando) return;
    const states = editando.states.filter((s) => s.name.trim() !== '');
    const que = editando.name.trim() === '' ? 'nombre' : states.length === 0 ? 'estado' : null;
    setFalta(que);
    if (que) {
      document.getElementById(que === 'nombre' ? ID_NOMBRE : ID_ESTADO)?.focus();
      return;
    }
    setGuardando(true);
    try {
      await onSave({ name: editando.name.trim(), states }, editando.id);
      setEditando(null);
    } catch {
      // Lo escrito sigue en el formulario: se vuelve a guardar sin rehacerlo.
      toast.notify({ tone: 'danger', title: t('tags.saveFailed') });
    } finally {
      setGuardando(false);
    }
  };

  const eliminar = async (id: string) => {
    setEliminando(id);
    try {
      await onDelete(id);
    } catch {
      toast.notify({ tone: 'danger', title: t('tags.deleteFailed') });
    } finally {
      setEliminando(null);
    }
  };

  const cambiarEstado = (i: number, patch: Partial<TagState>) =>
    setEditando((prev) =>
      prev
        ? { ...prev, states: prev.states.map((s, j) => (j === i ? { ...s, ...patch } : s)) }
        : prev,
    );

  return (
    <Modal
      open
      onClose={onClose}
      title={t('tags.title')}
      // Al editar, «Cancelar» y «Guardar» en el pie del diálogo y no al final del cuerpo.
      footer={
        editando ? (
          <>
            <Button variant="ghost" onClick={() => editar(null)}>
              {t('common.cancel')}
            </Button>
            <Button loading={guardando} onClick={() => void guardar()}>
              {t('common.save')}
            </Button>
          </>
        ) : undefined
      }
    >
      {dialogo}
      {editando ? (
        <div class="grid gap-3">
          <div class="grid gap-1.5">
            <Input
              id={ID_NOMBRE}
              value={editando.name}
              aria-label={t('tags.name')}
              placeholder={t('tags.name')}
              autofocus
              invalid={falta === 'nombre'}
              {...(falta === 'nombre' ? { 'aria-describedby': `${ID_NOMBRE}-error` } : {})}
              onInput={(e) => {
                setFalta((f) => (f === 'nombre' ? null : f));
                setEditando({ ...editando, name: (e.target as HTMLInputElement).value });
              }}
            />
            {falta === 'nombre' ? (
              <Falta id={`${ID_NOMBRE}-error`} texto={t('tags.nameNeeded')} />
            ) : null}
          </div>

          <div class="grid gap-2">
            <p class="text-text text-base font-medium">{t('tags.states')}</p>
            {editando.states.map((s, i) => (
              // El índice como clave es correcto aquí: la lista se reordena solo
              // añadiendo o quitando al final, y los estados nuevos no tienen id.
              // eslint-disable-next-line react/no-array-index-key
              // Los colores bajan a su línea: en una, el nombre del estado se quedaba
              // en 26 px en el teléfono, y con los doce tonos de la paleta de usuario,
              // también en el diálogo de escritorio.
              <div key={i} class="flex flex-wrap items-center gap-1.5">
                <Input
                  value={s.emoji ?? ''}
                  maxLength={4}
                  aria-label={t('notebook.emoji')}
                  class="w-14 text-center"
                  onInput={(e) => cambiarEstado(i, { emoji: (e.target as HTMLInputElement).value })}
                />
                <Input
                  {...(i === 0 ? { id: ID_ESTADO } : {})}
                  value={s.name}
                  aria-label={t('tags.stateName')}
                  placeholder={t('tags.stateName')}
                  class="flex-1"
                  invalid={i === 0 && falta === 'estado'}
                  {...(i === 0 && falta === 'estado'
                    ? { 'aria-describedby': `${ID_ESTADO}-error` }
                    : {})}
                  onInput={(e) => {
                    setFalta((f) => (f === 'estado' ? null : f));
                    cambiarEstado(i, { name: (e.target as HTMLInputElement).value });
                  }}
                />
                <Input
                  value={s.shortcut ?? ''}
                  maxLength={1}
                  aria-label={t('tags.shortcut')}
                  class="w-12 text-center"
                  onInput={(e) =>
                    cambiarEstado(i, { shortcut: (e.target as HTMLInputElement).value })
                  }
                />
                <SelectorDeColor
                  colores={PALETA_DE_USUARIO.map(({ id, valor }) => ({
                    valor,
                    nombre: tc(claveDeColorDeUsuario(id)),
                  }))}
                  // Un estado con un color de antes se marca con su tono más cercano.
                  valor={colorDeUsuario(s.color) ?? ''}
                  onChange={(color) => cambiarEstado(i, { color })}
                  aria-label={t('notebook.color')}
                  tamano="sm"
                  class="order-last shrink-0 basis-full pl-[3.875rem]"
                />
                {editando.states.length > 1 ? (
                  <button
                    type="button"
                    aria-label={t('common.delete')}
                    onClick={() =>
                      setEditando({
                        ...editando,
                        states: editando.states.filter((_, j) => j !== i),
                      })
                    }
                    class="sytue-focus-ring hover:bg-bg-subtle grid shrink-0 place-items-center rounded p-1 pointer-coarse:min-h-[max(44px,2.75rem)] pointer-coarse:min-w-[max(44px,2.75rem)]"
                  >
                    <Icon name="close" size={16} />
                  </button>
                ) : null}
              </div>
            ))}
            {falta === 'estado' ? (
              <Falta id={`${ID_ESTADO}-error`} texto={t('tags.stateNeeded')} />
            ) : null}
            <p class="sytue-meta">{t('tags.shortcutHint')}</p>
            <Button
              size="sm"
              variant="secondary"
              onClick={() =>
                setEditando({
                  ...editando,
                  states: [
                    ...editando.states,
                    {
                      name: '',
                      color: COLORES[editando.states.length % COLORES.length]!,
                      emoji: '',
                      shortcut: '',
                    },
                  ],
                })
              }
            >
              {t('tags.addState')}
            </Button>
          </div>
        </div>
      ) : (
        <div class="grid gap-2">
          {tags.length === 0 ? (
            <EmptyState compact icon="tag" title={t('tags.none')} />
          ) : (
            <ul class="grid gap-1">
              {tags.map((tag) => (
                <li
                  key={tag.id}
                  // En el teléfono, los estados bajan a su línea, a todo el ancho: la
                  // fila pedía 415 y «Eliminar» se salía del panel.
                  class="border-border flex items-center gap-2 rounded-md border px-2.5 py-2 max-md:flex-wrap"
                >
                  <span class="text-text min-w-0 flex-1 truncate text-base font-medium">
                    {tag.name}
                  </span>
                  <span class="flex flex-wrap gap-1 max-md:order-last max-md:basis-full">
                    {tag.states.map((s) => (
                      <span
                        key={s.id}
                        class="rounded-sm px-2 py-0.5 text-sm text-[var(--sytue-on-primary)]"
                        style={{ background: colorDeUsuario(s.color) ?? s.color }}
                      >
                        {s.emoji ? `${s.emoji} ` : ''}
                        {s.name}
                      </span>
                    ))}
                  </span>
                  <Button
                    size="xs"
                    variant="ghost"
                    onClick={() => editar({ id: tag.id, name: tag.name, states: tag.states })}
                  >
                    {t('notebook.rename')}
                  </Button>
                  <Button
                    size="xs"
                    variant="ghost"
                    loading={eliminando === tag.id}
                    onClick={() =>
                      void confirmar({
                        titulo: t('tags.delete'),
                        mensaje: t('tags.deleteConfirm', { name: tag.name }),
                        confirmLabel: t('common.delete'),
                        tone: 'danger',
                      }).then((ok) => {
                        if (ok) void eliminar(tag.id);
                      })
                    }
                  >
                    {t('common.delete')}
                  </Button>
                </li>
              ))}
            </ul>
          )}
          <Button variant="secondary" onClick={() => editar(NUEVA())}>
            {t('tags.new')}
          </Button>
        </div>
      )}
    </Modal>
  );
}
