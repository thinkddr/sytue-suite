/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los diálogos del lector que preguntan antes de hacer algo: darse de baja de una lista,
 * avisar si no responden y recordar la conversación otro día.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Button, ConfirmDialog, FieldGroup, Input, Modal, Select } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { DIAS_SEGUIMIENTO } from '../client/enElDispositivo.js';
import type { T } from '../i18n/index.js';
import {
  ROTULOS,
  esFechaDePosponer,
  fechaCorta,
  opcionesDePosponer,
  valoresDelSelector,
} from './PosponerMenu.js';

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

/**
 * «Recordármelo»: qué día vuelve a verse la conversación. Las mismas fechas que «Posponer»,
 * pero sin mover nada: por eso vale también en el buzón de la bóveda.
 */
export function DialogoRecordatorio({
  t,
  locale,
  open,
  onGuardar,
  onClose,
}: {
  t: T;
  locale: Locale;
  open: boolean;
  onGuardar: (cuando: Date) => void;
  onClose: () => void;
}): JSX.Element {
  const [opciones, setOpciones] = useState<ReturnType<typeof opcionesDePosponer>>([]);
  const [valor, setValor] = useState('');
  const [minimo, setMinimo] = useState('');
  const [invalida, setInvalida] = useState(false);
  useEffect(() => {
    if (!open) return;
    const { minimo: min, inicial } = valoresDelSelector();
    setOpciones(opcionesDePosponer(new Date()));
    setMinimo(min);
    setValor(inicial);
    setInvalida(false);
  }, [open]);
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('remind.action')}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            onClick={() => {
              const cuando = new Date(valor);
              if (esFechaDePosponer(cuando, Date.now())) onGuardar(cuando);
              else setInvalida(true);
            }}
          >
            {t('common.save')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        <p class="text-text-muted text-sm">{t('remind.body')}</p>
        <ul class="flex flex-col gap-1.5">
          {opciones.map(({ opcion, fecha }) => (
            <li key={opcion}>
              <Button variant="secondary" class="w-full" onClick={() => onGuardar(fecha)}>
                <span class="flex flex-1 items-center justify-between gap-4">
                  <span>{t(ROTULOS[opcion])}</span>
                  <span class="text-text-subtle text-sm tabular-nums">
                    {fechaCorta(locale, fecha)}
                  </span>
                </span>
              </Button>
            </li>
          ))}
        </ul>
        <FieldGroup
          label={t('snooze.custom')}
          htmlFor="recordatorio-fecha"
          {...(invalida ? { error: t('snooze.invalid') } : {})}
        >
          <Input
            id="recordatorio-fecha"
            type="datetime-local"
            value={valor}
            min={minimo}
            aria-invalid={invalida}
            onInput={(e) => {
              setValor(e.currentTarget.value);
              setInvalida(false);
            }}
          />
        </FieldGroup>
      </div>
    </Modal>
  );
}
