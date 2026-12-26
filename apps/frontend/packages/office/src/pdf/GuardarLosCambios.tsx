/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Una copia del segundo documento con cada cambio puesto como un comentario, para mandársela a
 * quien no tiene los dos delante.
 */
import { Button, confirmarEnEditor } from '@sytue/ui';
import { useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { r as enlace } from '../lib/rutas';
import { invalidaFirmas } from './api';
import { MARCAS } from './comparado';
import { avisosDelCambio, mensajeDeError } from './errores';
import type { Comparador } from './fuente';

const rotulos = (t: DocsT) =>
  JSON.stringify({
    texto: t('pdf.dialog.comparar.modo.texto'),
    imagen: t('drawing.node.image'),
    campo: t('common.field'),
    comentario: t('pdf.kind.Text'),
    dibujo: t('pdf.compare.drawings'),
    ...Object.fromEntries(Object.entries(MARCAS).map(([hace, { clave }]) => [hace, t(clave)])),
  });

export function GuardarLosCambios({
  con,
  alReves,
  conEnlace,
  t,
}: {
  con: Comparador;
  alReves: boolean;
  /** Lo guardado se puede abrir por su ruta. */
  conEnlace: boolean;
  t: DocsT;
}) {
  const [guardando, setGuardando] = useState(false);
  const [guardada, setGuardada] = useState<{ ruta: string; dice: string } | null>(null);
  const [fallo, setFallo] = useState('');

  const guardar = async (firmados = false): Promise<void> => {
    setGuardando(true);
    setGuardada(null);
    setFallo('');
    try {
      const r = await con.comentado({
        alReves,
        firmados,
        rotulos: rotulos(t),
        sufijo: t('pdf.suffix.compared'),
      });
      const name = r.path.slice(r.path.lastIndexOf('/') + 1);
      const dice = [...avisosDelCambio(r, t), t('pdf.saved.copy', { name })].join(' · ');
      setGuardada({ ruta: r.path, dice });
    } catch (e) {
      if (firmados || !invalidaFirmas(e)) return setFallo(mensajeDeError(e, t, 'pdf.error.apply'));
      const seguir = await confirmarEnEditor({
        mensaje: t('pdf.signatures.invalidate.confirm'),
        confirmLabel: t('pdf.signatures.invalidate.apply'),
        tone: 'danger',
      });
      if (seguir) return guardar(true);
    } finally {
      setGuardando(false);
    }
  };

  return (
    <div class="border-border flex flex-col gap-2 border-t p-2 text-xs">
      <div role="status" class="[overflow-wrap:anywhere] empty:hidden">
        {guardando && t('pdf.working')}
        {guardada && (
          <>
            {guardada.dice}{' '}
            {conEnlace && (
              <a
                class="sytue-focus-ring rounded-sm font-medium underline"
                href={enlace(`/pdf?path=${encodeURIComponent(guardada.ruta)}`)}
              >
                {t('pdf.saved.open')}
              </a>
            )}
          </>
        )}
      </div>
      {fallo !== '' && (
        <p role="alert" class="text-danger-text">
          {fallo}
        </p>
      )}
      <Button
        variant="secondary"
        size="sm"
        multilinea
        loading={guardando}
        onClick={() => void guardar()}
      >
        {t('pdf.compare.saveCopy')}
      </Button>
    </div>
  );
}
