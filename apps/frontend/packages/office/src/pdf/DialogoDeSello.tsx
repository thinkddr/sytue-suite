/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué sello se pone: uno de los de siempre, uno propio o el que se escriba, con la fecha, la
 * hora y el nombre si se quiere. Lo que va entre corchetes se pregunta cada vez que se pone.
 * O una imagen: el cuño de la oficina, una rúbrica. El texto va dentro del PDF, así que sale en
 * el idioma de quien sella; los propios se quedan en este dispositivo. Fyne: `sellos.go`.
 */
import { useRef, useState } from 'preact/hooks';
import { Button, Icon, Modal, reducirImagen } from '@sytue/ui';
import { formatDate, formatTime, type Locale } from '@sytue/i18n';
import type { DocsKey, DocsT } from '../i18n';
import { guardar, leer } from '../editor/recuerdos';
import {
  guardarSello,
  huecosDeSello,
  IMAGEN_DE_SELLO,
  LARGO_DE_SELLO,
  mismoSello,
  renglonesDeSello,
  sellosGuardados,
  textoDeSello,
  type SelloPropio,
  type SelloPuesto,
} from './visor';
import { CAMPO, Casilla } from './camposDeDialogo';
import { TIPOS_DE_IMAGEN } from './objetosDePagina';

/** Los de cualquier oficina. Con palabras del catálogo: los que trae el motor son para
 *  leer los ajenos, y están en inglés. */
export const SELLOS_LISTOS: readonly DocsKey[] = [
  'pdf.stamp.default',
  'pdf.stamp.draft',
  'pdf.stamp.confidential',
  'pdf.stamp.paid',
];

export function DialogoDeSello({
  t,
  locale,
  autor,
  onSello,
}: {
  t: DocsT;
  locale: Locale;
  autor: string;
  /** El sello, o `null` si no se pone ninguno. */
  onSello: (sello: SelloPuesto | null) => void;
}) {
  const [propios, setPropios] = useState(() => sellosGuardados(leer('pdfSellos')));
  const [sello, setSello] = useState<SelloPropio>(() => ({ texto: t('pdf.stamp.default') }));
  const [datos, setDatos] = useState<ReadonlyMap<string, string>>(() => new Map());
  const [recordar, setRecordar] = useState(false);
  const [ahora] = useState(() => new Date());
  const area = useRef<HTMLTextAreaElement>(null);
  const formulario = useRef<HTMLFormElement>(null);
  const fichero = useRef<HTMLInputElement>(null);
  const [fallo, setFallo] = useState(false);

  const { imagen, ...conLetras } = sello;
  const huecos = imagen ? [] : huecosDeSello(sello.texto);
  const completo = textoDeSello(
    sello.texto,
    datos,
    sello.nombre ? autor : '',
    sello.fecha ? formatDate(locale, ahora) : '',
    sello.hora ? formatTime(locale, ahora) : '',
  );
  const falta = sello.texto.trim() === '' || huecos.some((h) => (datos.get(h) ?? '').trim() === '');
  const cambiarPropios = (lista: SelloPropio[]) => {
    setPropios(lista);
    guardar('pdfSellos', lista.length > 0 ? lista : null);
  };
  const listos = SELLOS_LISTOS.map((k) => t(k));
  const elegir = (s: SelloPropio) => {
    setSello(s);
    setFallo(false);
    // Con algo que contestar, se va derecho a ello.
    if (huecosDeSello(s.texto).length > 0)
      requestAnimationFrame(() =>
        formulario.current?.querySelector<HTMLElement>('input[data-hueco]')?.focus(),
      );
  };
  /** Una imagen, con el nombre de su fichero: es lo que se lee en la lista de comentarios. */
  const usarImagen = async (f: File) => {
    const reducida = await reducirImagen(f, IMAGEN_DE_SELLO).catch(() => null);
    setFallo(!reducida);
    if (!reducida) return;
    setSello({
      texto: renglonesDeSello(f.name.replace(/\.[^.]*$/, '')) || t('pdf.tool.stamp'),
      imagen: reducida.dataUrl,
    });
  };
  /** Un hueco nuevo donde está el cursor, con su nombre elegido para escribir otro. */
  const preguntar = () => {
    const a = area.current;
    if (!a) return;
    const [desde, hasta] = [a.selectionStart, a.selectionEnd];
    const nombre = a.value.slice(desde, hasta).trim() || t('pdf.stamp.fieldName');
    a.setRangeText(`[${nombre}]`, desde, hasta, 'end');
    setSello({ ...sello, texto: a.value });
    a.focus();
    a.setSelectionRange(desde + 1, desde + 1 + nombre.length);
  };

  return (
    <Modal
      open
      onClose={() => onSello(null)}
      title={t('pdf.tool.stamp')}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={() => onSello(null)}>
            {t('pdf.cancel')}
          </Button>
          <Button type="submit" form="pdf-sello" disabled={falta}>
            {t('pdf.stamp.place')}
          </Button>
        </>
      }
    >
      <form
        id="pdf-sello"
        ref={formulario}
        class="flex flex-col gap-3 text-sm"
        onSubmit={(e) => {
          e.preventDefault();
          if (falta) return;
          if (recordar) cambiarPropios(guardarSello(propios, sello));
          onSello(imagen ? { imagen, texto: sello.texto.trim() } : { texto: completo });
        }}
      >
        <div role="group" aria-label={t('pdf.tool.stamp')} class="flex flex-wrap gap-1.5">
          {[
            ...listos.map((texto): SelloPropio => ({ ...conLetras, texto })),
            ...propios.filter((s) => s.imagen || !listos.includes(s.texto)),
          ].map((s) => (
            <span
              key={`${s.imagen ? 'i' : ''}${s.texto}`}
              class="border-border flex max-w-full items-center rounded-md border"
            >
              <button
                type="button"
                aria-pressed={mismoSello(sello, s)}
                onClick={() => elegir(s)}
                class={`sytue-focus-ring text-text min-h-8 min-w-0 truncate rounded-md px-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)] ${
                  mismoSello(sello, s) ? 'bg-selected' : 'hover:bg-bg-subtle'
                }`}
              >
                {s.imagen && (
                  <img
                    src={s.imagen}
                    alt=""
                    class="me-1.5 inline-block h-5 max-w-10 object-contain"
                  />
                )}
                {s.texto}
              </button>
              {(s.imagen || !listos.includes(s.texto)) && (
                <button
                  type="button"
                  title={t('pdf.stamp.forget', { name: s.texto })}
                  aria-label={t('pdf.stamp.forget', { name: s.texto })}
                  onClick={() => cambiarPropios(propios.filter((x) => !mismoSello(x, s)))}
                  class="sytue-focus-ring text-text-muted hover:text-text grid h-8 w-8 shrink-0 place-items-center rounded-md pointer-coarse:h-[max(44px,2.75rem)] pointer-coarse:w-[max(44px,2.75rem)]"
                >
                  <Icon name="close" size={14} />
                </button>
              )}
            </span>
          ))}
        </div>
        <div class="flex flex-col items-start gap-1">
          <Button variant="secondary" size="sm" onClick={() => fichero.current?.click()}>
            {t('pdf.stamp.useImage')}
          </Button>
          <input
            ref={fichero}
            type="file"
            accept={TIPOS_DE_IMAGEN}
            hidden
            tabIndex={-1}
            onChange={(e) => {
              const f = e.currentTarget.files?.[0];
              e.currentTarget.value = ''; // volver a elegir el MISMO fichero
              if (f) void usarImagen(f);
            }}
          />
          {fallo && (
            <p class="text-danger-text text-xs" role="alert">
              {t('watermark.image.readError')}
            </p>
          )}
        </div>
        {imagen ? (
          <label class="text-text-muted flex flex-col gap-1 text-xs">
            {t('common.name')}
            <input
              required
              maxLength={LARGO_DE_SELLO}
              value={sello.texto}
              onInput={(e) => setSello({ ...sello, texto: e.currentTarget.value })}
              class={CAMPO}
            />
          </label>
        ) : (
          <>
            <label class="text-text-muted flex flex-col gap-1 text-xs">
              {t('pdf.dialog.capas.text')}
              <textarea
                required
                ref={area}
                rows={2}
                maxLength={LARGO_DE_SELLO}
                value={sello.texto}
                onInput={(e) => setSello({ ...sello, texto: e.currentTarget.value })}
                class={CAMPO}
              />
            </label>
            <div class="flex flex-col items-start gap-1">
              <Button variant="secondary" size="sm" onClick={preguntar}>
                {t('pdf.stamp.addField')}
              </Button>
              <p class="text-text-muted text-xs">{t('pdf.stamp.fieldHint')}</p>
            </div>
            {huecos.map((h) => (
              <label key={h} class="text-text-muted flex flex-col gap-1 text-xs">
                {h}
                <input
                  required
                  data-hueco
                  maxLength={LARGO_DE_SELLO}
                  value={datos.get(h) ?? ''}
                  onInput={(e) => setDatos(new Map(datos).set(h, e.currentTarget.value))}
                  class={CAMPO}
                />
              </label>
            ))}
            {(
              [
                ['fecha', 'pdf.stamp.withDate'],
                ['hora', 'pdf.stamp.withTime'],
                ['nombre', 'pdf.stamp.withName'],
              ] as const
            ).map(([que, clave]) => (
              <Casilla
                key={clave}
                rotulo={t(clave)}
                valor={sello[que] ?? false}
                onValor={(v) => setSello({ ...sello, [que]: v })}
              />
            ))}
          </>
        )}
        <Casilla rotulo={t('pdf.stamp.remember')} valor={recordar} onValor={setRecordar} />
        {imagen ? (
          <img
            src={imagen}
            alt=""
            class="border-border max-h-40 max-w-full self-center rounded-md border object-contain"
          />
        ) : (
          <p class="text-text border-danger-text/40 rounded-md border-2 px-2 py-1.5 text-center text-xs font-semibold break-words whitespace-pre-line first-line:text-sm">
            {completo}
          </p>
        )}
      </form>
    </Modal>
  );
}
