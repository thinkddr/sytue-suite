/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los datos de varios formularios a una hoja de cálculo, y los de una hoja a un PDF relleno
 * por fila. Lo que sale se descarga: no se guarda en Drive. Fyne: `hojasdedatos.go`.
 */
import type { ComponentChildren } from 'preact';
import { useState } from 'preact/hooks';
import { Checkbox, confirmarEnEditor } from '@sytue/ui';
import { documentLocale } from '@sytue/i18n';
import type { DocsT } from '../i18n';
import { leerBase64 } from '../lib/base64';
import { invalidaFirmas } from './api';
import { CAMPO, DialogoDePaginas, Etiquetado, FicherosDelEquipo } from './camposDeDialogo';
import { useDocumentos } from './documentosDeTanda';
import { ERRORES, mensajeDeError } from './errores';
import { useFuentePdf } from './fuente';
import type { DatosDeFormularios, HojaMirada, InformeDeDatos, PeticionDeDatos } from './hojas';
import { descargarBlob } from '../lib/blob';

interface Comunes {
  t: DocsT;
  path: string;
  clave: string;
  onCerrar: () => void;
}

/** Lo que hay que contar de lo que no entró, una frase por línea. */
export function loQueNoEntro(informe: InformeDeDatos, t: DocsT): string[] {
  const { omitidos, rechazados, sobrantes, mas } = informe;
  return [
    ...omitidos.map((o) => `${o.nombre}: ${t(ERRORES[o.motivo] ?? 'pdf.error.unreadable')}`),
    ...rechazados.map((r) => {
      const motivo =
        r.motivo === 'opcion'
          ? t('pdf.data.reason.option')
          : r.motivo === 'largo'
            ? t('pdf.data.reason.long')
            : r.aviso || t('pdf.fields.invalid.format');
      return `${t('pdf.data.rows', { rows: r.filas })} · ${r.campo}: ${motivo}`;
    }),
    ...(sobrantes.length > 0 ? [t('pdf.data.unused', { columns: sobrantes.join(', ') })] : []),
    ...(mas > 0 ? [t('pdf.data.more', { n: mas })] : []),
  ];
}

/** Pedir y contar: lo que tarda, lo que falla y lo que no entró. */
function usePeticion(p: Comunes) {
  const fuente = useFuentePdf(p.path);
  const [trabajando, setTrabajando] = useState(false);
  const [fallo, setFallo] = useState('');
  const [informe, setInforme] = useState<InformeDeDatos | null>(null);
  const pedir = async (peticion: PeticionDeDatos): Promise<DatosDeFormularios | null> => {
    const campos: Record<string, string> = { ...peticion.campos, idioma: documentLocale() };
    setTrabajando(true);
    setFallo('');
    setInforme(null);
    try {
      return await fuente.hojaDeDatos({ ...peticion, campos }, p.clave || undefined);
    } catch (e) {
      const firmado = invalidaFirmas(e) && campos.invalidar_firmas === undefined;
      if (!firmado) setFallo(mensajeDeError(e, p.t, 'pdf.error.apply'));
      else if (
        await confirmarEnEditor({
          mensaje: p.t('pdf.signatures.invalidate.confirm'),
          confirmLabel: p.t('pdf.signatures.invalidate.apply'),
          tone: 'danger',
        })
      )
        return await pedir({ ...peticion, campos: { ...campos, invalidar_firmas: '1' } });
      return null;
    } finally {
      setTrabajando(false);
    }
  };
  return { trabajando, fallo, informe, setInforme, pedir };
}

export function ReunirDatos(p: Comunes) {
  const { t } = p;
  const { trabajando, fallo, informe, setInforme, pedir } = usePeticion(p);
  const documentos = useDocumentos(t, p.path);
  const [formato, setFormato] = useState('csv');
  const { rutas, ficheros } = documentos;
  const reunir = async () => {
    const campos = {
      op: 'reunir',
      formato,
      fichero: t('file.menu'),
      firmado: t('pdf.fields.signed'),
    };
    const r = await pedir({ campos, rutas, ficheros });
    if (!r) return;
    setInforme(r.informe);
    if (r.informe.documentos > 0) descargarBlob(r.datos, `${t('pdf.data.gather.file')}.${formato}`);
  };
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.data.gather')}
      apagado={trabajando || !documentos.hay}
      fallo={fallo}
      aplicar={t(trabajando ? 'pdf.working' : 'pdf.menu.download')}
      onEnviar={() => void reunir()}
      onCerrar={p.onCerrar}
    >
      <p class="text-text-muted text-xs">{t('pdf.data.gather.help')}</p>
      {documentos.campos}
      <Etiquetado rotulo={t('pivot.format')}>
        <select value={formato} onChange={(e) => setFormato(e.currentTarget.value)} class={CAMPO}>
          <option value="csv">CSV</option>
          <option value="xlsx">Excel (.xlsx)</option>
        </select>
      </Etiquetado>
      {informe && (
        <Informe t={t} informe={informe}>
          {t('pdf.data.gathered', { docs: informe.documentos, fields: informe.campos })}
        </Informe>
      )}
    </DialogoDePaginas>
  );
}

export function RepartirDatos(p: Comunes) {
  const { t } = p;
  const { trabajando, fallo, informe, setInforme, pedir } = usePeticion(p);
  const [hoja, setHoja] = useState<{ nombre: string; datos: string; trae: HojaMirada }>();
  const [columna, setColumna] = useState('');
  const [unir, setUnir] = useState(false);

  const elegir = async (f: File | undefined) => {
    if (!f) return;
    setHoja(undefined);
    setColumna('');
    const datos = await leerBase64(f).catch(() => '');
    const r = await pedir({ campos: { op: 'mirar-hoja' }, hoja: datos });
    if (r) setHoja({ nombre: f.name, datos, trae: JSON.parse(await r.datos.text()) as HojaMirada });
  };
  const repartir = async () => {
    if (!hoja) return;
    const campos = { op: 'repartir', columna, unir: unir ? '1' : '' };
    const r = await pedir({ campos, hoja: hoja.datos });
    if (!r) return;
    setInforme(r.informe);
    const base = (p.path.split('/').pop() ?? '').replace(/\.pdf$/i, '');
    descargarBlob(r.datos, `${base} - ${t('pdf.suffix.form')}.${unir ? 'pdf' : 'zip'}`);
  };
  const sobran = hoja?.trae.sobrantes ?? [];
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.data.fill')}
      apagado={trabajando || !hoja}
      fallo={fallo}
      aplicar={t(trabajando ? 'pdf.working' : 'pdf.menu.download')}
      onEnviar={() => void repartir()}
      onCerrar={p.onCerrar}
    >
      <p class="text-text-muted text-xs">{t('pdf.data.fill.help')}</p>
      <FicherosDelEquipo
        rotulo={t('pdf.data.fill.pick')}
        elegido={hoja?.nombre ?? ''}
        tipos=".csv,.tsv,.txt,text/csv,text/tab-separated-values"
        onElegir={([f]) => void elegir(f)}
      />
      {hoja && (
        <>
          <p class="text-xs" role="status">
            {t('pdf.data.fill.sheet', {
              rows: hoja.trae.filas,
              n: hoja.trae.columnas.length - sobran.length,
            })}
            {sobran.length > 0 && ` ${t('pdf.data.unused', { columns: sobran.join(', ') })}`}
          </p>
          <Etiquetado rotulo={t('pdf.data.fill.name')}>
            <select
              value={columna}
              disabled={unir}
              onChange={(e) => setColumna(e.currentTarget.value)}
              class={CAMPO}
            >
              <option value="">{t('pdf.data.fill.number')}</option>
              {hoja.trae.columnas
                .filter((c) => c !== '')
                .map((c) => (
                  <option key={c} value={c}>
                    {c}
                  </option>
                ))}
            </select>
          </Etiquetado>
          <label class="flex items-center gap-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)]">
            <Checkbox
              checked={unir}
              onChange={(e) => setUnir((e.target as HTMLInputElement).checked)}
            />
            {t('pdf.data.fill.join')}
          </label>
        </>
      )}
      {informe && (
        <Informe t={t} informe={informe}>
          {t('pdf.data.filled', { docs: informe.documentos })}
        </Informe>
      )}
    </DialogoDePaginas>
  );
}

function Informe(p: { t: DocsT; informe: InformeDeDatos; children: ComponentChildren }) {
  const lineas = loQueNoEntro(p.informe, p.t);
  return (
    <div role="status" class="border-border flex flex-col gap-1 border-t pt-3 text-xs">
      <p class="font-medium">{p.children}</p>
      {lineas.length > 0 && (
        // Con el teclado también se desplaza.
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-tabindex
        <ul class="sytue-focus-ring max-h-40 overflow-auto rounded" tabIndex={0}>
          {lineas.map((l) => (
            <li key={l} class="text-text-muted py-0.5 [overflow-wrap:anywhere]">
              {l}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
