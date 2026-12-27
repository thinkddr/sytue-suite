/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Imprimir páginas…»: cuáles (por rango o por marcadores), si van con los comentarios, como
 * imagen, con marcas de corte y sangrado y/o simulación de sobreimpresión. Fyne:
 * `imprimirpaginas.go`.
 */
import { useState } from 'preact/hooks';
import { Checkbox } from '@sytue/ui';
import type { DocsT } from '../i18n';
import type { Marcador, Pagina } from './api';
import {
  CAMPO,
  CampoDePaginas,
  CampoDeQueSeImprime,
  Casilla,
  DialogoDePaginas,
  Etiquetado,
} from './camposDeDialogo';
import { descargarBlob } from './imagenes';
import { paginasPedidas, type QueSeImprime } from './visor';

/** Opciones de imprenta / selección por marcadores que prepara el motor (`op: 'imprimir'`). */
export interface OpcionesDeImprimir {
  /** Dibuja marcas de corte y sangrado (`marcas: '1'`). */
  marcas?: boolean;
  /** Sangrado en milímetros (0..50), enviado junto a `marcas`. */
  sangrado?: number;
  /** Simula la sobreimpresión CMYK / tintas planas (`sobreimpresion: '1'`). */
  sobreimpresion?: boolean;
  /** Índices 0-based en preorden de `contenido.indice` (mutuamente excluyente con `paginas`). */
  marcadores?: number[];
}

export function necesitaPdfParaImprimir(o?: OpcionesDeImprimir): boolean {
  return Boolean(o && (o.marcas || o.sobreimpresion || (o.marcadores && o.marcadores.length > 0)));
}

/**
 * Envía al diálogo de impresión un PDF ya preparado por el motor (marcas, sobreimpresión o
 * selección por marcadores). Si el navegador bloquea imprimir un iframe con PDF, lo descarga
 * para que la persona pueda imprimirlo sin perder lo preparado.
 */
export function imprimirPdfBlob(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob);
  const marco = document.createElement('iframe');
  marco.style.cssText = 'position:fixed;width:0;height:0;border:0;visibility:hidden';
  marco.setAttribute('aria-hidden', 'true');
  marco.dataset.impresionPdf = '1';
  let limpio = false;
  const limpiar = () => {
    if (limpio) return;
    limpio = true;
    marco.remove();
    URL.revokeObjectURL(url);
  };
  marco.onload = () => {
    try {
      const w = marco.contentWindow;
      if (w && typeof w.print === 'function') {
        w.addEventListener?.('afterprint', limpiar, { once: true });
        w.focus?.();
        w.print();
        setTimeout(limpiar, 60_000);
        return;
      }
    } catch {
      // Caer a descarga si el visor integrado impide `print()`.
    }
    limpiar();
    descargarBlob(blob, `${nombre}.pdf`);
  };
  marco.onerror = () => {
    limpiar();
    descargarBlob(blob, `${nombre}.pdf`);
  };
  try {
    document.body.appendChild(marco);
    marco.src = url;
  } catch {
    limpiar();
    descargarBlob(blob, `${nombre}.pdf`);
  }
}

export function ImprimirPaginas({
  t,
  hojas,
  actual,
  indice,
  onImprimir,
  onCerrar,
}: {
  t: DocsT;
  hojas: readonly Pagina[];
  /** La que se mira, que es la que se propone. */
  actual: number;
  /** Marcadores del documento en preorden, si tiene índice. */
  indice?: readonly Marcador[] | null | undefined;
  onImprimir: (
    paginas: number[] | undefined,
    ver: QueSeImprime,
    comoImagen: boolean,
    opciones?: OpcionesDeImprimir,
  ) => void;
  onCerrar: () => void;
}) {
  const marcadores = indice ?? [];
  const hayIndice = marcadores.length > 0;
  const [paginas, setPaginas] = useState(String(actual));
  const [porMarcadores, setPorMarcadores] = useState(false);
  const [elegidos, setElegidos] = useState<ReadonlySet<number>>(() => new Set());
  const [ver, setVer] = useState<QueSeImprime>('');
  const [comoImagen, setComoImagen] = useState(false);
  const [marcas, setMarcas] = useState(false);
  const [sangrado, setSangrado] = useState('3');
  const [sobreimpresion, setSobreimpresion] = useState(false);

  const alternarMarcador = (idx: number, puesto: boolean) =>
    setElegidos((antes) => {
      const siguiente = new Set(antes);
      if (puesto) siguiente.add(idx);
      else siguiente.delete(idx);
      return siguiente;
    });

  const sinMarcadores = porMarcadores && elegidos.size === 0;
  const sangradoNum = Number(sangrado.trim().replace(',', '.'));
  const sangradoInvalido =
    marcas &&
    sangrado.trim() !== '' &&
    (!Number.isFinite(sangradoNum) || sangradoNum < 0 || sangradoNum > 50);

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.print.some')}
      aplicar={t('pdf.menu.print')}
      apagado={sinMarcadores || sangradoInvalido}
      onEnviar={() => {
        const opciones: OpcionesDeImprimir = {};
        if (marcas) {
          opciones.marcas = true;
          if (sangrado.trim() !== '' && Number.isFinite(sangradoNum)) {
            opciones.sangrado = Math.min(50, Math.max(0, sangradoNum));
          }
        }
        if (sobreimpresion) opciones.sobreimpresion = true;
        if (porMarcadores) {
          opciones.marcadores = [...elegidos].sort((a, b) => a - b);
        }
        onCerrar();
        onImprimir(
          porMarcadores
            ? undefined
            : paginas.trim() === ''
              ? undefined
              : (paginasPedidas(paginas, hojas.length, hojas) ?? undefined),
          ver,
          comoImagen,
          necesitaPdfParaImprimir(opciones) ? opciones : undefined,
        );
      }}
      onCerrar={onCerrar}
    >
      {!porMarcadores && (
        <CampoDePaginas
          t={t}
          total={hojas.length}
          hojas={hojas}
          valor={paginas}
          onValor={setPaginas}
        />
      )}
      {hayIndice && (
        <Casilla
          valor={porMarcadores}
          onValor={setPorMarcadores}
          rotulo={t('pdf.print.byBookmarks')}
        />
      )}
      {porMarcadores && hayIndice && (
        <div class="flex flex-col gap-1.5">
          <p class="text-text-subtle text-2xs">{t('pdf.print.bookmarksHint')}</p>
          <ul
            data-imprimir-marcadores
            class="border-border bg-surface max-h-44 overflow-y-auto rounded-md border p-1.5"
          >
            {marcadores.map((m, idx) => (
              <li key={idx} style={{ paddingLeft: `${Math.min(m.nivel, 6) * 14}px` }}>
                <label class="text-text hover:bg-bg-subtle flex min-h-[28px] cursor-pointer items-center gap-2 rounded px-1.5 py-0.5 text-xs">
                  <Checkbox
                    checked={elegidos.has(idx)}
                    onChange={(e) => alternarMarcador(idx, e.currentTarget.checked)}
                  />
                  <span class="min-w-0 flex-1 truncate">{m.titulo}</span>
                  {m.pagina >= 0 && (
                    <span class="text-text-subtle shrink-0 tabular-nums">{m.pagina + 1}</span>
                  )}
                </label>
              </li>
            ))}
          </ul>
        </div>
      )}
      <CampoDeQueSeImprime t={t} valor={ver} onValor={setVer} />
      <div>
        <Casilla valor={comoImagen} onValor={setComoImagen} rotulo={t('pdf.print.asImage')} />
        <p class="text-text-subtle text-2xs mt-1">{t('pdf.print.asImage.note')}</p>
      </div>
      <Casilla valor={marcas} onValor={setMarcas} rotulo={t('pdf.print.marks')} />
      {marcas && (
        <Etiquetado rotulo={t('pdf.print.bleed')}>
          <input
            type="number"
            min={0}
            max={50}
            step="any"
            value={sangrado}
            onInput={(e) => setSangrado(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>
      )}
      <Casilla
        valor={sobreimpresion}
        onValor={setSobreimpresion}
        rotulo={t('pdf.print.overprint')}
      />
    </DialogoDePaginas>
  );
}
