/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los ficheros que «Organizar» junta con el abierto: una ruta de Drive por línea, en su orden, y
 * lo que se pegue, que es una línea más con su nombre. Al combinar, cada uno entra con un marcador
 * que lleva a su primera página. Fyne: `otrosficheros.go`.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { Button, enCampoDeTexto, InlineHelp } from '@sytue/ui';
import type { DocsT } from '../i18n';
import { leerBase64 } from '../lib/base64';
import { CAMPO, Etiquetado } from './camposDeDialogo';
import { useFuentePdf } from './fuente';
import { enElPortapapeles, enLoPegado, falloDeLoCopiado, type Copiado } from './portapapeles';

export interface Otros {
  /** Lo escrito: un fichero por línea. */
  texto: string;
  /** Los PDF de lo que se ha pegado, por el nombre de su línea. */
  pegados: ReadonlyMap<string, Blob>;
  /** El marcador que se ha escrito para cada línea; el del abierto, en la vacía. */
  marcadores: ReadonlyMap<string, string>;
}

export const SIN_OTROS: Otros = { texto: '', pegados: new Map(), marcadores: new Map() };

const lineasDe = (o: Otros): string[] =>
  o.texto
    .split('\n')
    .map((l) => l.trim())
    .filter((l) => l !== '');

const nombreDe = (ruta: string): string => ruta.slice(ruta.lastIndexOf('/') + 1);

/** Las `rutas` de `pdf-aplicar`: cada línea, o el PDF que se pegó con ese nombre. */
export const rutasDe = (o: Otros): Promise<(string | { pdf: string })[]> =>
  Promise.all(
    lineasDe(o).map(async (l) => {
      const pegado = o.pegados.get(l);
      return pegado ? { pdf: await leerBase64(pegado) } : l;
    }),
  );

/** El marcador del abierto y el de cada línea; si no se ha escrito otro, el nombre del fichero. */
export const marcadoresDe = (o: Otros, path: string): string[] =>
  ['', ...lineasDe(o)].map(
    (l) => o.marcadores.get(l) ?? nombreDe(l || path).replace(/\.[^.]+$/, ''),
  );

export function OtrosFicheros({
  t,
  path,
  rotulo,
  combinar,
  otros,
  onOtros,
}: {
  t: DocsT;
  path: string;
  rotulo: string;
  /** Van enteros detrás del abierto, cada uno con su marcador. */
  combinar: boolean;
  otros: Otros;
  onOtros: (f: (o: Otros) => Otros) => void;
}) {
  const fuente = useFuentePdf(path);
  const [aviso, setAviso] = useState<{ mal: boolean; texto: string }>();
  const haciendo = useRef(false);
  const lineas = lineasDe(otros);

  const pegar = async (leer: Copiado | Promise<Copiado>): Promise<void> => {
    if (haciendo.current) return;
    haciendo.current = true;
    setAviso(undefined);
    try {
      const copiado = await leer;
      const { pdf, incompleto } = await fuente.hacerPdf(copiado);
      const nombre = copiado.pdf?.name || t('pdf.open.clipboardName');
      onOtros((o) => {
        const hay = lineasDe(o);
        let linea = nombre;
        for (let n = 2; hay.includes(linea); n++) linea = `${nombre} ${n}`;
        return {
          ...o,
          texto: [...hay, linea].join('\n'),
          pegados: new Map(o.pegados).set(linea, pdf),
        };
      });
      if (incompleto) setAviso({ mal: false, texto: t('pdf.open.clipboardLetters') });
    } catch (e) {
      setAviso({ mal: true, texto: t(falloDeLoCopiado(e)) });
    } finally {
      haciendo.current = false;
    }
  };

  // Ctrl+V en cualquier parte del diálogo. Un texto, donde se esté escribiendo, es de ese campo.
  const alPegar = useRef(pegar);
  alPegar.current = pegar;
  useEffect(() => {
    const oir = (e: ClipboardEvent): void => {
      if (!e.clipboardData) return;
      const copiado = enLoPegado(e.clipboardData);
      if (enCampoDeTexto(e.target) && !copiado.pdf && !copiado.imagenes?.length) return;
      e.preventDefault();
      void alPegar.current(copiado);
    };
    document.addEventListener('paste', oir);
    return () => document.removeEventListener('paste', oir);
  }, []);

  return (
    <>
      <div class="flex flex-col items-start gap-2">
        <Etiquetado rotulo={rotulo} class="w-full">
          <textarea
            required
            rows={3}
            value={otros.texto}
            onInput={(e) => {
              const texto = e.currentTarget.value;
              onOtros((o) => ({ ...o, texto }));
            }}
            placeholder={'/Documentos/anexo-1.pdf\n/Fotos/recibo.jpg'}
            class="border-border bg-surface text-text sytue-focus-ring rounded-md border px-2 py-1.5 font-mono text-sm"
          />
          {combinar && (
            <span class="text-text-subtle text-2xs">
              {t('pdf.dialog.organizar.othersHint', { n: lineas.length })}
            </span>
          )}
        </Etiquetado>
        <Button variant="secondary" size="sm" onClick={() => void pegar(enElPortapapeles())}>
          {t('pdf.open.clipboard')}
        </Button>
        {aviso && <InlineHelp tone={aviso.mal ? 'danger' : 'neutral'}>{aviso.texto}</InlineHelp>}
      </div>
      {combinar && lineas.length > 0 && (
        <fieldset class="flex flex-col gap-2">
          <legend class="text-text-muted text-xs">{t('pdf.combine.bookmarks')}</legend>
          <span class="text-text-subtle text-2xs">{t('pdf.combine.bookmarksHint')}</span>
          {marcadoresDe(otros, path).map((marcador, i) => {
            const linea = i === 0 ? '' : lineas[i - 1]!;
            return (
              <Etiquetado key={i} rotulo={nombreDe(linea || path)}>
                <input
                  value={marcador}
                  placeholder={t('pdf.combine.noBookmark')}
                  onInput={(e) => {
                    const nuevo = e.currentTarget.value;
                    onOtros((o) => ({ ...o, marcadores: new Map(o.marcadores).set(linea, nuevo) }));
                  }}
                  class={CAMPO}
                />
              </Etiquetado>
            );
          })}
        </fieldset>
      )}
    </>
  );
}
