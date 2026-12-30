/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Imprimir la presentación» (Ctrl/⌘+P y el menú Archivo): cuántas diapositivas van en cada página,
 * o cada una con sus notas, si salen también las ocultas (si las hay) y si sale por la impresora o se guarda. En los dos casos es el mismo
 * PDF, que hace el servicio (`ExportPDFDiapos`).
 */
import { useState } from 'preact/hooks';
import type { JSX } from 'preact';
import { Button, Checkbox, FieldGroup, Modal, Select } from '@sytue/ui';
import { getSlidesMeta } from '../slides/mando';
import { REPARTOS_PDF, type EditorContext, type PartePdf, type RepartoPdf } from '../types';

export function ImprimirDialog({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [reparto, setReparto] = useState<RepartoPdf | ''>('');
  const [ocultas, setOcultas] = useState(false);
  const [ocupado, setOcupado] = useState(false);
  const cerrar = (): void => ctx.setUi({ imprimir: false });
  const hacer = async (que: () => Promise<void>): Promise<void> => {
    setOcupado(true);
    await que(); // nunca lanza: el error ya sale en un aviso
    cerrar();
  };
  const apagado = ocupado || ctx.connection === 'offline';
  const parte: PartePdf = {
    ...(reparto && { layout: reparto }),
    ...(ocultas && { hidden: true }),
  };
  const rotulo = (r: RepartoPdf): string =>
    r === 'notas'
      ? t('slides.print.notes')
      : t(r === '3' ? 'slides.print.lines' : 'slides.print.handout', { n: Number(r) });
  return (
    <Modal
      open
      onClose={cerrar}
      title={t('slides.print')}
      footer={
        <>
          <Button variant="ghost" onClick={cerrar}>
            {t('action.cancel')}
          </Button>
          <Button
            variant="secondary"
            disabled={apagado}
            onClick={() => void hacer(() => ctx.exportAs('pdf', false, parte))}
          >
            {t('file.downloadPdf')}
          </Button>
          <Button disabled={apagado} onClick={() => void hacer(() => ctx.print(parte))}>
            {t('shortcut.print')}
          </Button>
        </>
      }
    >
      <FieldGroup label={t('pdf.print.what')} htmlFor="slides-imprimir-reparto">
        <Select
          id="slides-imprimir-reparto"
          value={reparto}
          onChange={(e) => setReparto(e.currentTarget.value as RepartoPdf | '')}
        >
          <option value="">{t('slides.print.full')}</option>
          {REPARTOS_PDF.map((r) => (
            <option key={r} value={r}>
              {rotulo(r)}
            </option>
          ))}
        </Select>
      </FieldGroup>
      {getSlidesMeta().skipsHidden && (
        <label class="text-text mt-3 flex items-center gap-2 text-sm">
          <Checkbox checked={ocultas} onChange={(e) => setOcultas(e.currentTarget.checked)} />
          {t('slides.print.hidden')}
        </label>
      )}
    </Modal>
  );
}
