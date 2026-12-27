/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Diálogo «Desde una plantilla»: elige una de las ocho plantillas del motor
 * (`pdfplantillas.go`), tamaño, orientación, páginas y título opcional, y crea el
 * PDF en `/PDF` (en el servidor o en la bóveda local) para abrirlo en el estudio.
 */
import { useState } from 'preact/hooks';
import { Button, Modal, Spinner, cx } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import { CAMPO, Casilla, Etiquetado } from './camposDeDialogo';
import {
  etiquetasDePlantilla,
  MAX_PAGINAS_PLANTILLA,
  PLANTILLAS_PDF,
  TAMANOS_PLANTILLA,
  type OpcionesPlantillaPdf,
  type TamanoPlantillaPdf,
  type TipoPlantillaPdf,
} from './crear';

function MiniaturaPlantilla({ tipo }: { tipo: TipoPlantillaPdf }) {
  return (
    <svg
      viewBox="0 0 36 46"
      class="border-border bg-surface h-12 w-9 shrink-0 rounded border"
      aria-hidden="true"
    >
      {tipo === 'rayado' && (
        <>
          <line
            x1="6"
            y1="10"
            x2="30"
            y2="10"
            stroke="currentColor"
            stroke-opacity="0.45"
            stroke-width="1"
          />
          {[16, 22, 28, 34, 40].map((y) => (
            <line
              key={y}
              x1="6"
              y1={y}
              x2="30"
              y2={y}
              stroke="currentColor"
              stroke-opacity="0.25"
              stroke-width="0.8"
            />
          ))}
          <line
            x1="11"
            y1="6"
            x2="11"
            y2="42"
            stroke="var(--color-danger)"
            stroke-opacity="0.4"
            stroke-width="0.8"
          />
        </>
      )}
      {tipo === 'cuadricula' && (
        <>
          {[10, 16, 22, 28].map((x) => (
            <line
              key={x}
              x1={x}
              y1="6"
              x2={x}
              y2="40"
              stroke="currentColor"
              stroke-opacity="0.25"
              stroke-width="0.6"
            />
          ))}
          {[10, 16, 22, 28, 34].map((y) => (
            <line
              key={y}
              x1="6"
              y1={y}
              x2="30"
              y2={y}
              stroke="currentColor"
              stroke-opacity="0.25"
              stroke-width="0.6"
            />
          ))}
          <rect
            x="6"
            y="6"
            width="24"
            height="34"
            fill="none"
            stroke="currentColor"
            stroke-opacity="0.4"
            stroke-width="0.8"
          />
        </>
      )}
      {tipo === 'puntos' && (
        <>
          {[10, 16, 22, 28, 34].flatMap((y) =>
            [9, 15, 21, 27].map((x) => (
              <circle
                key={`${x}-${y}`}
                cx={x}
                cy={y}
                r="0.9"
                fill="currentColor"
                fill-opacity="0.4"
              />
            )),
          )}
        </>
      )}
      {tipo === 'factura' && (
        <>
          <rect x="5" y="5" width="26" height="3" fill="var(--color-accent)" fill-opacity="0.65" />
          <rect x="5" y="11" width="12" height="2.5" fill="currentColor" fill-opacity="0.5" />
          <rect
            x="5"
            y="19"
            width="26"
            height="14"
            fill="none"
            stroke="currentColor"
            stroke-opacity="0.35"
            stroke-width="0.8"
          />
          <line
            x1="5"
            y1="24"
            x2="31"
            y2="24"
            stroke="currentColor"
            stroke-opacity="0.25"
            stroke-width="0.7"
          />
          <line
            x1="5"
            y1="29"
            x2="31"
            y2="29"
            stroke="currentColor"
            stroke-opacity="0.25"
            stroke-width="0.7"
          />
          <rect x="19" y="36" width="12" height="3" fill="currentColor" fill-opacity="0.4" />
        </>
      )}
      {tipo === 'acta' && (
        <>
          <rect x="5" y="6" width="18" height="3" fill="currentColor" fill-opacity="0.55" />
          <rect x="5" y="12" width="26" height="4" fill="currentColor" fill-opacity="0.12" />
          <line
            x1="5"
            y1="21"
            x2="22"
            y2="21"
            stroke="currentColor"
            stroke-opacity="0.45"
            stroke-width="1.2"
          />
          <line
            x1="5"
            y1="26"
            x2="31"
            y2="26"
            stroke="currentColor"
            stroke-opacity="0.25"
            stroke-width="0.8"
          />
          <line
            x1="5"
            y1="31"
            x2="28"
            y2="31"
            stroke="currentColor"
            stroke-opacity="0.25"
            stroke-width="0.8"
          />
          <rect
            x="5"
            y="35"
            width="26"
            height="6"
            fill="none"
            stroke="currentColor"
            stroke-opacity="0.3"
            stroke-width="0.7"
          />
        </>
      )}
      {tipo === 'carta' && (
        <>
          <line
            x1="5"
            y1="8"
            x2="15"
            y2="8"
            stroke="currentColor"
            stroke-opacity="0.45"
            stroke-width="1"
          />
          <line
            x1="22"
            y1="8"
            x2="31"
            y2="8"
            stroke="currentColor"
            stroke-opacity="0.3"
            stroke-width="0.8"
          />
          <line
            x1="5"
            y1="15"
            x2="18"
            y2="15"
            stroke="currentColor"
            stroke-opacity="0.4"
            stroke-width="1"
          />
          {[21, 25, 29, 33].map((y) => (
            <line
              key={y}
              x1="5"
              y1={y}
              x2="31"
              y2={y}
              stroke="currentColor"
              stroke-opacity="0.25"
              stroke-width="0.8"
            />
          ))}
          <line
            x1="5"
            y1="39"
            x2="16"
            y2="39"
            stroke="currentColor"
            stroke-opacity="0.45"
            stroke-width="0.9"
          />
        </>
      )}
      {tipo === 'informe' && (
        <>
          <rect x="5" y="5" width="26" height="7" fill="var(--color-accent)" fill-opacity="0.2" />
          <rect x="7" y="7.5" width="16" height="2" fill="var(--color-accent)" fill-opacity="0.7" />
          {[17, 26, 35].map((y) => (
            <g key={y}>
              <line
                x1="5"
                y1={y}
                x2="19"
                y2={y}
                stroke="currentColor"
                stroke-opacity="0.55"
                stroke-width="1.2"
              />
              <line
                x1="5"
                y1={y + 4}
                x2="31"
                y2={y + 4}
                stroke="currentColor"
                stroke-opacity="0.25"
                stroke-width="0.8"
              />
            </g>
          ))}
        </>
      )}
    </svg>
  );
}

const ROTULO_TAMANO: Record<TamanoPlantillaPdf, (t: DocsT) => string> = {
  a4: () => 'A4',
  carta: (t) => t('layout.size.letter'),
  a5: () => 'A5',
  a3: () => 'A3',
};

const CLAVE_TIPO = (id: TipoPlantillaPdf): DocsKey => `pdf.template.kind.${id}`;

export function PlantillaPdf({
  t,
  locale,
  onCrear,
  onCerrar,
}: {
  t: DocsT;
  locale: Locale;
  onCrear: (opciones: OpcionesPlantillaPdf, nombre: string) => Promise<void>;
  onCerrar: () => void;
}) {
  const [plantilla, setPlantilla] = useState<TipoPlantillaPdf>('blanco');
  const [tamano, setTamano] = useState<TamanoPlantillaPdf>('a4');
  const [horizontal, setHorizontal] = useState(false);
  const [paginas, setPaginas] = useState(1);
  const [titulo, setTitulo] = useState('');
  const [creando, setCreando] = useState(false);
  const [fallo, setFallo] = useState(false);

  const enviar = async (e: Event) => {
    e.preventDefault();
    if (creando) return;
    setCreando(true);
    setFallo(false);
    const nPaginas = Math.max(1, Math.min(MAX_PAGINAS_PLANTILLA, Math.trunc(paginas) || 1));
    const tituloLimpio = titulo.trim();
    const etiquetas = etiquetasDePlantilla(plantilla, locale, t);
    const opciones: OpcionesPlantillaPdf = {
      plantilla,
      tamano,
      horizontal,
      paginas: nPaginas,
      ...(tituloLimpio ? { titulo: tituloLimpio } : {}),
      ...(etiquetas ? { etiquetas } : {}),
    };
    const nombre = `${tituloLimpio || t(CLAVE_TIPO(plantilla))}.pdf`;
    try {
      await onCrear(opciones, nombre);
    } catch {
      setFallo(true);
      setCreando(false);
    }
  };

  return (
    <Modal
      open
      size="lg"
      onClose={creando ? () => undefined : onCerrar}
      title={t('pdf.template.title')}
      footer={
        <>
          <Button variant="ghost" disabled={creando} onClick={onCerrar}>
            {t('pdf.cancel')}
          </Button>
          <Button type="submit" form="pdf-plantilla-form" disabled={creando} aria-busy={creando}>
            {creando ? (
              <span class="inline-flex items-center gap-2">
                <Spinner size={14} />
                {t('pdf.template.creating')}
              </span>
            ) : (
              t('pdf.template.create')
            )}
          </Button>
        </>
      }
    >
      <form id="pdf-plantilla-form" class="flex flex-col gap-4" onSubmit={(e) => void enviar(e)}>
        <fieldset class="flex flex-col gap-2">
          <legend class="text-text-muted mb-1 text-xs">{t('pdf.template.pick')}</legend>
          <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
            {PLANTILLAS_PDF.map((id) => {
              const activa = plantilla === id;
              return (
                <button
                  key={id}
                  type="button"
                  aria-pressed={activa}
                  disabled={creando}
                  onClick={() => setPlantilla(id)}
                  class={cx(
                    'sytue-focus-ring flex flex-col items-center gap-2 rounded-lg border p-3 text-center text-xs transition-colors',
                    activa
                      ? 'border-accent bg-selected text-text font-medium'
                      : 'border-border bg-surface text-text-muted hover:border-border-strong hover:text-text',
                  )}
                >
                  <MiniaturaPlantilla tipo={id} />
                  <span class="line-clamp-2">{t(CLAVE_TIPO(id))}</span>
                </button>
              );
            })}
          </div>
        </fieldset>

        <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <Etiquetado rotulo={t('pdf.template.size')}>
            <select
              value={tamano}
              disabled={creando}
              onChange={(e) => setTamano(e.currentTarget.value as TamanoPlantillaPdf)}
              class={CAMPO}
            >
              {TAMANOS_PLANTILLA.map((s) => (
                <option key={s} value={s}>
                  {ROTULO_TAMANO[s](t)}
                </option>
              ))}
            </select>
          </Etiquetado>

          <Etiquetado rotulo={t('pdf.template.pages')}>
            <input
              type="number"
              min={1}
              max={MAX_PAGINAS_PLANTILLA}
              step={1}
              required
              disabled={creando}
              value={paginas}
              onInput={(e) => {
                const n = Number(e.currentTarget.value);
                if (Number.isFinite(n)) setPaginas(n);
              }}
              class={CAMPO}
            />
          </Etiquetado>
        </div>

        <Casilla rotulo={t('pdf.template.landscape')} valor={horizontal} onValor={setHorizontal} />

        <Etiquetado rotulo={t('pdf.template.docTitle')}>
          <input
            type="text"
            maxLength={120}
            disabled={creando}
            value={titulo}
            onInput={(e) => setTitulo(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>

        {fallo && (
          <p role="alert" class="text-danger-text text-xs">
            {t('pdf.template.failed')}
          </p>
        )}
      </form>
    </Modal>
  );
}
