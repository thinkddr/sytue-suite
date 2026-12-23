/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los dos diálogos del lector que preguntan antes de hacer algo: darse de baja de una
 * lista y avisar si no responden.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, ConfirmDialog, FieldGroup, Modal, Select } from '@sytue/ui';
import { DIAS_SEGUIMIENTO } from '../client/enElDispositivo.js';
import type { T } from '../i18n/index.js';

/** Cómo se da de baja uno de esta lista, según el propio mensaje. */
export interface Baja {
  url?: string;
  mailto?: string;
  subject?: string;
}

/** La máquina de la página de baja, para decir adónde se va antes de ir. */
export function maquinaDeBaja(baja: Baja): string {
  try {
    const u = new URL(baja.url ?? '');
    return u.protocol === 'https:' ? u.hostname : '';
  } catch {
    return '';
  }
}

/**
 * «¿Darte de baja de esta lista?». Se enseña a quién se va a avisar y nada sale hasta que
 * se confirma: con una página, se abre en el navegador (nunca se pide desde aquí, tampoco
 * la baja «en un clic»: sería decirle a quien manda correo basura que la dirección existe);
 * con una dirección, se le escribe.
 */
export function DialogoBaja({
  t,
  baja,
  desde,
  ocupado,
  onEscribir,
  onClose,
}: {
  t: T;
  /** null = cerrado. */
  baja: Baja | null;
  /** La dirección con la que se escribiría. */
  desde: string;
  ocupado: boolean;
  onEscribir: (baja: Baja) => void;
  onClose: () => void;
}): JSX.Element {
  const maquina = baja ? maquinaDeBaja(baja) : '';
  return (
    <ConfirmDialog
      open={baja !== null}
      onClose={onClose}
      title={t('reader.unsubscribeTitle')}
      confirmLabel={maquina ? t('reader.unsubscribeOpen') : t('reader.unsubscribeSend')}
      cancelLabel={t('common.cancel')}
      busy={ocupado}
      onConfirm={() => {
        if (!baja) return;
        if (maquina) {
          window.open(baja.url, '_blank', 'noopener,noreferrer');
          onClose();
        } else onEscribir(baja);
      }}
    >
      <p class="[overflow-wrap:anywhere]">
        {maquina
          ? t('reader.unsubscribeWebBody', { domain: maquina })
          : t('reader.unsubscribeMailBody', { address: baja?.mailto ?? '', from: desde })}
      </p>
    </ConfirmDialog>
  );
}

/** «Avisar si no responden»: en cuántos días. Solo avisa aquí; no envía nada. */
export function DialogoSeguimiento({
  t,
  open,
  dias,
  onGuardar,
  onClose,
}: {
  t: T;
  open: boolean;
  /** El plazo que ya tiene; null si aún no se sigue. */
  dias: number | null;
  /** null = quitar el aviso. */
  onGuardar: (dias: number | null) => void;
  onClose: () => void;
}): JSX.Element {
  const [plazo, setPlazo] = useState<number>(DIAS_SEGUIMIENTO[0]);
  useEffect(() => {
    if (open) setPlazo(dias ?? DIAS_SEGUIMIENTO[0]);
  }, [open, dias]);
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('followUp.action')}
      size="sm"
      footer={
        <>
          {dias === null ? (
            <Button variant="ghost" onClick={onClose}>
              {t('common.cancel')}
            </Button>
          ) : (
            <Button variant="ghost" onClick={() => onGuardar(null)}>
              {t('followUp.remove')}
            </Button>
          )}
          <Button variant="primary" onClick={() => onGuardar(plazo)}>
            {t('common.save')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        <p class="text-text-muted text-sm">{t('followUp.body')}</p>
        <FieldGroup label={t('followUp.daysLabel')} htmlFor="seguimiento-dias">
          <Select
            id="seguimiento-dias"
            value={String(plazo)}
            onChange={(e) => setPlazo(Number(e.currentTarget.value))}
          >
            {DIAS_SEGUIMIENTO.map((d) => (
              <option key={d} value={String(d)}>
                {t('followUp.days', { count: d })}
              </option>
            ))}
          </Select>
        </FieldGroup>
      </div>
    </Modal>
  );
}
