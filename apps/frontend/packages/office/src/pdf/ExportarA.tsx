/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Exportar a…»: el documento, o unas páginas, en Word, RTF, Excel, PowerPoint, HTML, texto
 * o imágenes. Se descarga: no se guarda en Drive. También es el último paso de una acción (`Acciones.tsx`), y
 * ahí lo que sale se guarda como las demás copias.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { ErrorPDF, type OpcionesDeExportar, type Pagina } from './api';
import {
  CAMPO,
  CampoDePaginas,
  Casilla,
  DialogoDePaginas,
  Etiquetado,
  useAplicarYCerrar,
  usePaso,
} from './camposDeDialogo';
import {
  CALIDAD_DE_SIEMPRE,
  CALIDADES,
  esImagen,
  exportarEnImagenes,
  FORMATOS_DE_IMAGEN,
  PPP_DE_SIEMPRE,
  resolucionDeSalida,
  RESOLUCIONES,
} from './enImagenes';
import { mensajeDeError } from './errores';
import type { FuentePdf } from './fuente';
import type { Aplicar } from './Paneles';
import { descargarBlob } from '../lib/blob';
import { paginasPedidas } from './visor';

type Formato = OpcionesDeExportar['formato'];
type Hojas = NonNullable<OpcionesDeExportar['hojas']>;

type EnColor = NonNullable<OpcionesDeExportar['color']>;

const FORMATOS: readonly Formato[] = [
  'docx',
  'rtf',
  'xlsx',
  'pptx',
  'html',
  'txt',
  ...FORMATOS_DE_IMAGEN,
];

export const nombreDeFormato = (formato: Formato, t: DocsT): string =>
  ({
    docx: 'Word (.docx)',
    rtf: 'RTF (.rtf)',
    xlsx: 'Excel (.xlsx)',
    pptx: 'PowerPoint (.pptx)',
    html: t('pdf.export.format.html'),
    txt: t('pdf.export.format.txt'),
    png: 'PNG (.png)',
    jpg: 'JPEG (.jpg)',
    tiff: 'TIFF (.tiff)',
  })[formato];

/** Por qué no se ha podido. */
export const falloAlExportar = (e: unknown, { solo_tablas }: OpcionesDeExportar, t: DocsT) =>
  solo_tablas && e instanceof ErrorPDF && e.codigo === 'pdf_export_empty'
    ? t('pdf.export.noTables')
    : mensajeDeError(e, t, 'doc.msg.exportFailed');

export function ExportarA({
  t,
  fuente,
  clave,
  nombre,
  hojas,
  formato,
  onAviso,
  onCerrar,
}: {
  t: DocsT;
  fuente: FuentePdf;
  clave: string;
  /** El del documento, sin «.pdf». */
  nombre: string;
  /** Todas las páginas. */
  hojas: readonly Pagina[];
  /** Con el que se abre. */
  formato?: Formato | undefined;
  onAviso: (mensaje: string) => void;
  onCerrar: () => void;
}) {
  const [paginas, setPaginas] = useState('');
  const [trabajando, setTrabajando] = useState(false);
  /** Las páginas ya hechas, si van en imágenes. */
  const [hechas, setHechas] = useState(0);
  const [fallo, setFallo] = useState('');
  const total = hojas.length;
  const elegidas = [...new Set(paginasPedidas(paginas, total, hojas))].map((n) => hojas[n - 1]!);
  const [opciones, campos] = useOpciones(
    t,
    <CampoDePaginas {...{ t, total, hojas }} valor={paginas} onValor={setPaginas} />,
    { formato },
    elegidas,
  );
  // Cerrado a medias, ya no se quiere.
  const abierto = useRef(true);
  useEffect(() => () => void (abierto.current = false), []);

  const pedir = (cuales: string, o: OpcionesDeExportar) =>
    fuente.exportar(
      cuales,
      { ...o, nombres: { ...o.nombres, documento: nombre } },
      clave || undefined,
    );
  const enSuFormato = async () => ({
    fichero: await pedir(paginas.trim(), opciones),
    name: `${nombre}.${opciones.formato}`,
  });
  const exportar = async () => {
    setTrabajando(true);
    setFallo('');
    try {
      const hecho = esImagen(opciones.formato)
        ? await exportarEnImagenes({
            pedir,
            hojas: elegidas,
            opciones,
            nombre,
            total,
            onVa: setHechas,
            sigue: () => abierto.current,
          })
        : await enSuFormato();
      if (!hecho || !abierto.current) return;
      const { fichero, name } = hecho;
      descargarBlob(fichero, name);
      onAviso(t('pdf.export.done', { name }));
      onCerrar();
    } catch (e) {
      setFallo(falloAlExportar(e, opciones, t));
    } finally {
      setTrabajando(false);
    }
  };

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.export.title')}
      aplicar={t(trabajando ? 'pdf.working' : 'pdf.export.run')}
      apagado={trabajando}
      fallo={fallo}
      onEnviar={() => void exportar()}
      onCerrar={onCerrar}
    >
      {campos}
      {trabajando && hechas > 0 && (
        <p role="status" class="text-text-muted text-xs">
          {t('pdf.split.progress', { n: hechas, total: elegidas.length })}
        </p>
      )}
    </DialogoDePaginas>
  );
}

/** Exportarlo como paso de una acción: elige cómo, y sale el documento entero. */
export function PasoDeExportar({
  t,
  onAplicar,
  onCerrar,
}: {
  t: DocsT;
  onAplicar: Aplicar;
  onCerrar: () => void;
}) {
  const paso = usePaso();
  const [opciones, campos] = useOpciones(t, null, paso?.datos as OpcionesDeExportar | undefined);
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.export.title')}
      apagado={false}
      fallo={fallo}
      onEnviar={() => void aplicar({ op: 'exportar', datos: opciones })}
      onCerrar={onCerrar}
    >
      {paso?.guardar && <p class="text-text-muted text-xs">{t('pdf.actions.step.note')}</p>}
      {campos}
    </DialogoDePaginas>
  );
}

/**
 * Lo elegido —solo lo de ese formato— y con qué se elige; `paginas` va tras el formato, y las
 * `elegidas` son las que dice, si se sabe.
 */
function useOpciones(
  t: DocsT,
  paginas: JSX.Element | null,
  de: { [K in keyof OpcionesDeExportar]?: OpcionesDeExportar[K] | undefined } = {},
  elegidas: readonly Pagina[] = [],
): [OpcionesDeExportar, JSX.Element] {
  const [formato, setFormato] = useState<Formato>(de.formato ?? 'docx');
  const [comoLaHoja, setComoLaHoja] = useState(de.como_la_hoja ?? false);
  const [hojas, setHojas] = useState<Hojas>(de.hojas ?? 'tabla');
  const [soloTablas, setSoloTablas] = useState(de.solo_tablas ?? false);
  const [sinImagenes, setSinImagenes] = useState(de.sin_imagenes ?? false);
  const [ppp, setPpp] = useState(de.ppp ?? PPP_DE_SIEMPRE);
  const [color, setColor] = useState<EnColor>(de.color ?? '');
  const [calidad, setCalidad] = useState(de.calidad ?? CALIDAD_DE_SIEMPRE);
  const [una, setUna] = useState(de.una ?? false);
  const [entrelazado, setEntrelazado] = useState(de.entrelazado ?? false);
  const nota = useId();
  const enImagen = esImagen(formato);
  const enUna = enImagen && formato !== 'tiff' && una;
  const sale = enImagen ? resolucionDeSalida(elegidas, ppp, enUna) : ppp;
  const deWord = formato === 'docx' || formato === 'rtf';
  const conImagenes = !enImagen && formato !== 'xlsx' && formato !== 'txt';
  const opciones: OpcionesDeExportar = {
    formato,
    ...(deWord ? { como_la_hoja: comoLaHoja } : {}),
    ...(formato === 'xlsx'
      ? {
          hojas,
          solo_tablas: soloTablas,
          nombres: {
            tabla: t('caption.table'),
            pagina: t('pdf.page.n', { n: '{n}' }),
            texto: t('pdf.field.kind.text'),
          },
        }
      : {}),
    ...(conImagenes ? { sin_imagenes: sinImagenes } : {}),
    ...(enImagen ? { ppp, color } : {}),
    ...(formato === 'jpg' ? { calidad } : {}),
    ...(enUna ? { una } : {}),
    ...(formato === 'png' && entrelazado ? { entrelazado } : {}),
  };
  return [
    opciones,
    <>
      <Etiquetado rotulo={t('pdf.export.format')}>
        <select
          value={formato}
          onChange={(e) => setFormato(e.currentTarget.value as Formato)}
          class={CAMPO}
        >
          {FORMATOS.map((f) => (
            <option key={f} value={f}>
              {nombreDeFormato(f, t)}
            </option>
          ))}
        </select>
      </Etiquetado>
      {paginas}
      {deWord && (
        <>
          <Etiquetado rotulo={t('pdf.export.layout')}>
            <select
              value={comoLaHoja ? 'page' : 'flow'}
              onChange={(e) => setComoLaHoja(e.currentTarget.value === 'page')}
              aria-describedby={nota}
              class={CAMPO}
            >
              <option value="flow">{t('pdf.export.layout.flow')}</option>
              <option value="page">{t('pdf.export.layout.page')}</option>
            </select>
          </Etiquetado>
          <p id={nota} class="text-text-muted text-xs">
            {t(comoLaHoja ? 'pdf.export.layout.page.note' : 'pdf.export.layout.flow.note')}
          </p>
        </>
      )}
      {formato === 'xlsx' && (
        <>
          <Etiquetado rotulo={t('pdf.export.sheets')}>
            <select
              value={hojas}
              onChange={(e) => setHojas(e.currentTarget.value as Hojas)}
              class={CAMPO}
            >
              <option value="tabla">{t('pdf.export.sheets.table')}</option>
              <option value="pagina">{t('pdf.export.sheets.page')}</option>
              <option value="una">{t('pdf.export.sheets.one')}</option>
            </select>
          </Etiquetado>
          <Casilla valor={soloTablas} onValor={setSoloTablas} rotulo={t('pdf.export.tablesOnly')} />
        </>
      )}
      {conImagenes && (
        <Casilla valor={sinImagenes} onValor={setSinImagenes} rotulo={t('pdf.export.noImages')} />
      )}
      {enImagen && (
        <>
          <Etiquetado rotulo={t('pdf.optimize.resolution')}>
            <select
              value={ppp}
              onChange={(e) => setPpp(Number(e.currentTarget.value))}
              aria-describedby={sale < ppp ? nota : undefined}
              class={CAMPO}
            >
              {RESOLUCIONES.map((n) => (
                <option key={n} value={n}>
                  {t('pdf.press.dpi', { n })}
                </option>
              ))}
            </select>
          </Etiquetado>
          {sale < ppp && (
            <p id={nota} class="text-text-muted text-xs">
              {t('pdf.export.lowered', { dpi: t('pdf.press.dpi', { n: Math.floor(sale) }) })}
            </p>
          )}
          <Etiquetado rotulo={t('filtro.color')}>
            <select
              value={color}
              onChange={(e) => setColor(e.currentTarget.value as EnColor)}
              class={CAMPO}
            >
              <option value="">{t('pdf.export.color.all')}</option>
              <option value="gris">{t('pdf.tools.gray')}</option>
              <option value="bn">{t('pdf.export.color.bw')}</option>
            </select>
          </Etiquetado>
          {formato === 'jpg' && (
            <Etiquetado rotulo={t('pdf.optimize.quality')}>
              <select
                value={calidad}
                onChange={(e) => setCalidad(Number(e.currentTarget.value))}
                class={CAMPO}
              >
                {CALIDADES.map(([n, clave]) => (
                  <option key={n} value={n}>
                    {t(clave)}
                  </option>
                ))}
              </select>
            </Etiquetado>
          )}
          {formato === 'png' && (
            <Casilla
              valor={entrelazado}
              onValor={setEntrelazado}
              rotulo={t('pdf.export.interlaced')}
            />
          )}
          {formato !== 'tiff' && (
            <Casilla valor={una} onValor={setUna} rotulo={t('pdf.export.oneImage')} />
          )}
        </>
      )}
    </>,
  ];
}
