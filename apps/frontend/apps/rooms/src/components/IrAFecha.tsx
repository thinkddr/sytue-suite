/* SPDX-License-Identifier: Apache-2.0 */
/** «Ir a una fecha»: pide el día y lleva al primer mensaje de ese día (`lib/irAFecha.ts`). */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Input, Modal } from '@sytue/ui';
import { limitesDelDia } from '../lib/irAFecha.js';
import type { T } from '../i18n/index.js';

export function IrAFecha({
  onClose,
  onIr,
  t,
}: {
  onClose: () => void;
  /** Busca y salta; `false` si el canal no tiene mensajes. */
  onIr: (dia: { inicio: number; fin: number }) => Promise<boolean>;
  t: T;
}): JSX.Element {
  const [dia, setDia] = useState('');
  const [buscando, setBuscando] = useState(false);
  const [aviso, setAviso] = useState<string | null>(null);
  const [hoy] = useState(() => new Date());
  const formRef = useRef<HTMLFormElement>(null);
  useEffect(() => formRef.current?.querySelector('input')?.focus(), []);
  const limites = limitesDelDia(dia);

  async function ir(): Promise<void> {
    if (!limites || buscando) return;
    setBuscando(true);
    setAviso(null);
    try {
      if (await onIr(limites)) onClose();
      else setAviso(t('goDate.none'));
    } catch {
      setAviso(t('error.loadFailed'));
    } finally {
      setBuscando(false);
    }
  }

  const dos = (n: number): string => String(n).padStart(2, '0');
  return (
    <Modal open onClose={onClose} title={t('goDate.action')} size="sm">
      <form
        ref={formRef}
        class="flex flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault();
          void ir();
        }}
      >
        <Input
          type="date"
          aria-label={t('goDate.action')}
          value={dia}
          max={`${hoy.getFullYear()}-${dos(hoy.getMonth() + 1)}-${dos(hoy.getDate())}`}
          onInput={(e) => {
            setDia(e.currentTarget.value);
            setAviso(null);
          }}
        />
        <p class="text-text-muted text-xs">{t('goDate.help')}</p>
        {aviso ? (
          <p role="alert" class="text-danger-text text-sm">
            {aviso}
          </p>
        ) : null}
        <div class="flex justify-end">
          <Button type="submit" variant="primary" disabled={!limites} loading={buscando}>
            {t('message.goTo')}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
