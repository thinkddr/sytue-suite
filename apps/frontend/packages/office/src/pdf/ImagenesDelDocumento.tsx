/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las fotos y los logotipos del documento, para guardarlos sueltos. Salen del dibujo de la
 * página, que ya las lleva dentro: ni una petición de más para la que se está viendo. Fyne:
 * `imagenesdocumento.go`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, Icon, Modal } from '@sytue/ui';
import { zipAlmacenado } from '@sytue/ui/browser/zip';
import type { DocsT } from '../i18n';
import type { FuentePdf } from './fuente';
import { descargarBlob } from '../lib/blob';
import { nombreDePagina } from './imagenes';
import { imagenesDelSvg, type ImagenDePagina } from './visor';

/** Las páginas que se miran y las imágenes que se enseñan: todas a la vez en memoria. */
const TOPE_DE_PAGINAS = 300;
const TOPE_DE_IMAGENES = 200;
/** De cuántas en cuántas se piden, como al dibujar el documento. */
const LOTE = 4;

const comoBlob = (i: ImagenDePagina): Blob =>
  new Blob([Uint8Array.from(atob(i.datos), (c) => c.charCodeAt(0))], { type: `image/${i.tipo}` });

export function ImagenesDelDocumento({
  t,
  fuente,
  clave,
  svgs,
  paginaActual,
  total,
  onAviso,
  onCerrar,
}: {
  t: DocsT;
  fuente: FuentePdf;
  clave: string;
  svgs: Record<number, string>;
  paginaActual: number;
  total: number;
  onAviso: (mensaje: string) => void;
  onCerrar: () => void;
}) {
  const [todas, setTodas] = useState(false);
  const [imagenes, setImagenes] = useState<ImagenDePagina[]>([]);
  /** Por qué página va; 0 si ya ha acabado. */
  const [va, setVa] = useState(0);
  const [fallo, setFallo] = useState(false);
  const dibujadas = useRef(svgs);
  const hasta = Math.min(total, TOPE_DE_PAGINAS);

  useEffect(() => {
    let vivo = true;
    const halladas = new Map<string, ImagenDePagina>();
    const paginas = todas ? Array.from({ length: hasta }, (_, i) => i + 1) : [paginaActual];
    setFallo(false);
    setImagenes([]);
    void (async () => {
      for (let i = 0; i < paginas.length && halladas.size <= TOPE_DE_IMAGENES; i += LOTE) {
        const lote = paginas.slice(i, i + LOTE);
        setVa(lote[0]!);
        const faltan = lote.filter((n) => !dibujadas.current[n]);
        const nuevas =
          faltan.length > 0
            ? (await fuente.render(`${faltan[0]}-${faltan.at(-1)}`, 1, clave)).paginas
            : {};
        if (!vivo) return;
        for (const n of lote) {
          // Un logotipo está en cada página: cuenta una vez.
          for (const img of imagenesDelSvg(dibujadas.current[n] || (nuevas[String(n)] ?? ''))) {
            halladas.set(img.datos, img);
          }
        }
        setImagenes([...halladas.values()].slice(0, TOPE_DE_IMAGENES));
      }
    })()
      .catch(() => {
        if (vivo) setFallo(true);
      })
      .finally(() => {
        if (vivo) setVa(0);
      });
    return () => {
      vivo = false;
    };
  }, [todas, paginaActual, hasta, fuente, clave]);

  const nombre = (i: number) =>
    nombreDePagina(
      t('pdf.images.file'),
      i + 1,
      imagenes.length,
      imagenes[i]!.tipo === 'jpeg' ? 'jpg' : 'png',
    );
  const guardarTodas = async () => {
    const zip = await zipAlmacenado(
      imagenes.map((img, i) => ({ ruta: nombre(i), datos: comoBlob(img) })),
    );
    descargarBlob(zip, `${t('pdf.menu.images')}.zip`);
    onAviso(t('pdf.images.saved', { n: imagenes.length }));
    onCerrar();
  };

  return (
    <Modal
      open
      onClose={onCerrar}
      title={t('pdf.menu.images')}
      size="lg"
      footer={
        <>
          <Button variant="ghost" onClick={onCerrar}>
            {t('pdf.cancel')}
          </Button>
          <Button
            disabled={va > 0 || imagenes.length === 0}
            onClick={() => void guardarTodas().catch(() => setFallo(true))}
          >
            {t('pdf.images.download', { n: imagenes.length })}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-3">
        <div role="group" aria-label={t('pdf.menu.images')} class="flex flex-wrap gap-1.5">
          {([false, true] as const).map((v) => (
            <button
              key={String(v)}
              type="button"
              aria-pressed={todas === v}
              onClick={() => setTodas(v)}
              class={`sytue-focus-ring border-border text-text rounded-control min-h-8 border px-2.5 text-xs pointer-coarse:min-h-[max(44px,2.75rem)] ${
                todas === v ? 'bg-selected' : 'hover:bg-bg-subtle'
              }`}
            >
              {t(v ? 'pdf.images.all' : 'pdf.images.page')}
            </button>
          ))}
        </div>
        <p class="text-text-muted text-xs" role="status">
          {fallo ? (
            <span class="text-danger-text">{t('pdf.error.render')}</span>
          ) : va > 0 ? (
            t('pdf.images.searching', { n: va, total: todas ? hasta : total })
          ) : imagenes.length === 0 ? (
            t('pdf.images.none')
          ) : imagenes.length === TOPE_DE_IMAGENES || (todas && total > hasta) ? (
            t('pdf.images.limit', { n: imagenes.length })
          ) : (
            t('pdf.images.note')
          )}
        </p>
        <ul class="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-2">
          {imagenes.map((img, i) => (
            <li key={img.datos}>
              <button
                type="button"
                title={t('pdf.images.one', { n: i + 1 })}
                aria-label={t('pdf.images.one', { n: i + 1 })}
                onClick={() => descargarBlob(comoBlob(img), nombre(i))}
                class="sytue-focus-ring border-border hover:bg-bg-subtle relative grid aspect-square w-full place-items-center overflow-hidden rounded-md border p-1"
              >
                <img
                  src={`data:image/${img.tipo};base64,${img.datos}`}
                  alt=""
                  class="max-h-full max-w-full object-contain"
                />
                <span class="bg-surface text-text absolute right-1 bottom-1 rounded p-0.5">
                  <Icon name="download" size={14} />
                </span>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </Modal>
  );
}
