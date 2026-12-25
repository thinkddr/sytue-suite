/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El pie del editor: palabras, caracteres y lectura de la nota o, con algo seleccionado, de
 * la selección. En voz baja y con altura fija (no mueve nada al aparecer), y sin anunciarse:
 * cambiaría con cada tecla.
 *
 * El recuento de palabras abre el objetivo de la nota, si se puede cambiar. Con objetivo dice
 * cuánto se lleva; al alcanzarlo se anuncia una sola vez en lo que dure la edición.
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, FieldGroup, Icon, Input, Modal, cx } from '@sytue/ui';
import type { T } from '../i18n/index.js';
import type { Estadisticas } from '../client/extracto.js';

const OBJETIVO_MAXIMO = 100_000;

/** Lo escrito como objetivo: un número, `null` si se quita, o `undefined` si no vale. */
export function objetivoEscrito(texto: string): number | null | undefined {
  const s = texto.trim();
  if (s === '') return null;
  if (!/^\d{1,6}$/.test(s) || Number(s) > OBJETIVO_MAXIMO) return undefined;
  return Number(s) || null;
}

export function PieDelEditor({
  t,
  cuentas,
  seleccion,
  objetivo,
  onObjetivo,
}: {
  t: T;
  cuentas: Estadisticas;
  seleccion: Estadisticas | null;
  objetivo?: number;
  onObjetivo?: (palabras: number | null) => void;
}): JSX.Element {
  const [abierto, setAbierto] = useState(false);
  const alcanzado = objetivo !== undefined && cuentas.palabras >= objetivo;
  // Una nota que ya venía con el objetivo cumplido no tiene nada nuevo que decir.
  const dicho = useRef(alcanzado);
  const [anuncio, setAnuncio] = useState('');
  useEffect(() => {
    if (!alcanzado || dicho.current) return;
    dicho.current = true;
    setAnuncio(t('note.wordGoalReached'));
  }, [alcanzado, t]);

  const vistas = seleccion ?? cuentas;
  const conObjetivo = objetivo !== undefined && !seleccion;
  const palabras = conObjetivo
    ? t('note.wordGoalProgress', { count: cuentas.palabras, goal: objetivo })
    : t('editor.words', { count: vistas.palabras });
  return (
    <div class="relative shrink-0">
      <div class="text-text-subtle flex h-6 items-center justify-end gap-3 px-3 text-xs tabular-nums select-none">
        {onObjetivo ? (
          <button
            type="button"
            title={t('note.wordGoal')}
            onClick={() => setAbierto(true)}
            class={cx(
              'hover:text-text sytue-focus-ring relative inline-flex items-center gap-1 rounded-sm px-1',
              // Con el dedo se toca en 44 de alto, sin que el pie crezca a la vista.
              "pointer-coarse:before:absolute pointer-coarse:before:inset-x-0 pointer-coarse:before:-inset-y-3.5 pointer-coarse:before:content-['']",
              conObjetivo && alcanzado && 'text-success-text',
            )}
          >
            {conObjetivo && alcanzado ? <Icon name="check" size={14} /> : null}
            {palabras}
            <span class="sr-only">, {t('note.wordGoal')}</span>
          </button>
        ) : (
          <span>{palabras}</span>
        )}
        <span class="max-sm:hidden">{t('editor.chars', { count: vistas.caracteres })}</span>
        <span>
          {t('editor.readingTime', {
            minutes: vistas.palabras ? Math.max(1, vistas.minutos) : 0,
          })}
        </span>
      </div>
      {conObjetivo ? (
        <span
          aria-hidden="true"
          class="bg-bg-subtle absolute inset-x-3 bottom-0 h-0.5 rounded-full"
        >
          <span
            class={cx('block h-full rounded-full', alcanzado ? 'bg-success' : 'bg-primary')}
            style={{ width: `${Math.min(100, (cuentas.palabras / objetivo) * 100)}%` }}
          />
        </span>
      ) : null}
      <span role="status" class="sr-only">
        {anuncio}
      </span>
      {abierto && onObjetivo ? (
        <DialogoDeObjetivo
          t={t}
          {...(objetivo ? { objetivo } : {})}
          onGuardar={onObjetivo}
          onClose={() => setAbierto(false)}
        />
      ) : null}
    </div>
  );
}

const FORMULARIO = 'notes-objetivo';

function DialogoDeObjetivo({
  t,
  objetivo,
  onGuardar,
  onClose,
}: {
  t: T;
  objetivo?: number;
  onGuardar: (palabras: number | null) => void;
  onClose: () => void;
}): JSX.Element {
  const [texto, setTexto] = useState(objetivo ? String(objetivo) : '');
  const valor = objetivoEscrito(texto);
  const guardar = (v: number | null) => {
    if (v !== (objetivo ?? null)) onGuardar(v);
    onClose();
  };
  return (
    <Modal
      open
      size="sm"
      title={t('note.wordGoal')}
      onClose={onClose}
      footer={
        <>
          {objetivo ? (
            <Button variant="ghost" class="mr-auto" onClick={() => guardar(null)}>
              {t('note.wordGoalRemove')}
            </Button>
          ) : null}
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form={FORMULARIO} disabled={valor === undefined}>
            {t('common.save')}
          </Button>
        </>
      }
    >
      <form
        id={FORMULARIO}
        onSubmit={(e) => {
          e.preventDefault();
          if (valor !== undefined) guardar(valor);
        }}
      >
        <FieldGroup label={t('note.wordGoal')} htmlFor="notes-objetivo-palabras">
          <Input
            id="notes-objetivo-palabras"
            value={texto}
            inputMode="numeric"
            autoComplete="off"
            maxLength={6}
            invalid={valor === undefined}
            onInput={(e) => setTexto((e.target as HTMLInputElement).value)}
          />
        </FieldGroup>
      </form>
    </Modal>
  );
}
