/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Acciones por lotes: elegir una, hacerla o cambiarla, y pasar por ella los documentos que se
 * digan. Cada paso se elige en el diálogo de su operación (`PasoContext`). Fyne: `acciones.go`.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  confirmarEnEditor,
  Icon,
  IconButton,
  Modal,
  ProgressBar,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { certificadosEnPEM } from '../lib/certificados';
import { r as enlace } from '../lib/rutas';
import type { DocsKey, DocsT } from '../i18n';
import {
  esElUltimo,
  guardarAcciones,
  leerAcciones,
  nombreDePaso,
  pasoDe,
  pregunta,
  TIPOS,
  tipoDe,
  TOPE_DE_PASOS,
  type Accion,
  type PasoDeAccion,
} from './listaDeAcciones';
import { ErrorPDF, type Contenido, type OpcionesDeExportar } from './api';
import {
  CAMPO,
  Casilla,
  DialogoDePaginas,
  Etiquetado,
  PasoContext,
  useAplicarYCerrar,
  useFocoConLaFila,
  usePaso,
} from './camposDeDialogo';
import { nombreDe, turnosDe, useDocumentos } from './documentosDeTanda';
import type { Numeros, Paso } from './encadenar';
import { avisosDelCambio, mensajeDeError } from './errores';
import { falloAlExportar, PasoDeExportar } from './ExportarA';
import { useFuentePdf } from './fuente';
import { limpiarSufijo } from './dispositivo/aplicarLocal';
import { Dialogos, type Aplicar } from './Paneles';
import { CopiaParaImprenta } from './PanelDeImprenta';

export interface AccionesProps {
  t: DocsT;
  locale?: Locale | undefined;
  path: string;
  clave: string;
  contenido: Contenido;
  svgs: Record<number, string>;
  paginaActual: number;
  /** Lo escrito en el formulario no está en el fichero, que es por donde pasa la acción. */
  sinGuardar: boolean;
  onCerrar: () => void;
}

/** Abre el diálogo de la operación de un paso; `null` si se cancela. */
type Elegir = (paso: Paso, guardar: boolean) => Promise<Paso | null>;

export function Acciones(p: AccionesProps) {
  const { t } = p;
  const { local } = useFuentePdf(p.path);
  const [acciones, setAcciones] = useState(() => leerAcciones(t));
  const [cual, setCual] = useState(0);
  const [cambiando, setCambiando] = useState<{ accion: Accion; en: number } | null>(null);
  const [aviso, setAviso] = useState('');
  const [elegir, dialogo] = useElegirPaso(p);

  const poner = (lista: Accion[], elegida: number) => {
    setAcciones(lista);
    setCual(elegida);
    setAviso(guardarAcciones(lista) ? '' : t('pdf.actions.tooBig'));
  };
  const accion = acciones[cual];
  return (
    <>
      {cambiando ? (
        <CambiarAccion
          t={t}
          accion={cambiando.accion}
          conServidor={!local}
          elegir={elegir}
          onCerrar={() => setCambiando(null)}
          onGuardar={(nueva) => {
            const lista = [...acciones];
            lista[cambiando.en] = nueva;
            poner(lista, cambiando.en);
            setCambiando(null);
          }}
        />
      ) : (
        <EjecutarAccion {...p} accion={accion} elegir={elegir} aviso={aviso}>
          <div class="flex items-end gap-1">
            {accion && (
              <Etiquetado rotulo={t('pdf.actions.which')} class="min-w-0 flex-1">
                <select
                  value={cual}
                  onChange={(e) => setCual(Number(e.currentTarget.value))}
                  class={CAMPO}
                >
                  {acciones.map((a, i) => (
                    <option key={i} value={i}>
                      {a.nombre}
                    </option>
                  ))}
                </select>
              </Etiquetado>
            )}
            {accion && (
              <>
                <Mando
                  icono="pen"
                  rotulo={t('action.edit')}
                  onClick={() => setCambiando({ accion, en: cual })}
                />
                <Mando
                  icono="copies"
                  rotulo={t('slides.layout.duplicate')}
                  onClick={() =>
                    setCambiando({
                      accion: { ...accion, nombre: `${accion.nombre} 2` },
                      en: acciones.length,
                    })
                  }
                />
                <Mando
                  icono="trash"
                  rotulo={t('tile.delete')}
                  onClick={() =>
                    void confirmarEnEditor({
                      mensaje: t('pdf.actions.delete.confirm', { name: accion.nombre }),
                      confirmLabel: t('tile.delete'),
                      tone: 'danger',
                    }).then((si) => {
                      if (si)
                        poner(
                          acciones.filter((a) => a !== accion),
                          Math.max(0, cual - 1),
                        );
                    })
                  }
                />
              </>
            )}
            <Mando
              icono="plus"
              rotulo={t('pdf.actions.new')}
              onClick={() =>
                setCambiando({ accion: { nombre: '', pasos: [] }, en: acciones.length })
              }
            />
          </div>
        </EjecutarAccion>
      )}
      {dialogo}
    </>
  );
}

const Mando = (p: {
  icono: Parameters<typeof Icon>[0]['name'];
  rotulo: string;
  apagado?: boolean;
  onClick: (b: HTMLButtonElement) => void;
}) => (
  <IconButton
    type="button"
    label={p.rotulo}
    disabled={p.apagado}
    onClick={(e) => p.onClick(e.currentTarget)}
  >
    <Icon name={p.icono} size={16} />
  </IconButton>
);

/** El diálogo de siempre de una operación, que en vez de aplicarla devuelve lo elegido. */
function useElegirPaso(p: AccionesProps): [Elegir, JSX.Element | null] {
  const [abierto, setAbierto] = useState<{
    vez: number;
    paso: Paso;
    guardar: boolean;
    responder: (paso: Paso | null) => void;
  } | null>(null);
  const vez = useRef(0);
  const elegido = useRef<Paso | null>(null);

  const elegir: Elegir = (paso, guardar) => {
    if (!tipoDe(paso)?.dialogo) return Promise.resolve(paso);
    elegido.current = null;
    return new Promise((responder) => setAbierto({ vez: ++vez.current, paso, guardar, responder }));
  };
  if (!abierto) return [elegir, null];
  const { paso, guardar } = abierto;
  const enCurso = {
    op: paso.op,
    titulo: nombreDePaso({ ...paso, campos: { op: paso.campos?.op } }, p.t),
    guardar,
    campos: (paso.campos ?? {}) as Record<string, string>,
    datos: paso.datos,
    fichero: paso.fichero,
  };
  const comun = {
    trabajando: false,
    onAplicar: (cuerpo: Record<string, unknown>) => {
      elegido.current = pasoDe(cuerpo, guardar);
      return Promise.resolve(true);
    },
    onCerrar: () => {
      setAbierto(null);
      abierto.responder(elegido.current);
    },
  };
  const dialogo = tipoDe(paso)?.dialogo ?? null;
  const idioma =
    p.locale || (typeof document !== 'undefined' ? document.documentElement.lang : '') || 'es';
  return [
    elegir,
    // Con `key`, un paso no se abre con lo del anterior aunque compartan diálogo.
    <PasoContext.Provider key={abierto.vez} value={enCurso}>
      {dialogo === 'imprenta' ? (
        <CopiaParaImprenta t={p.t} {...comun} />
      ) : dialogo === 'exportar' ? (
        <PasoDeExportar t={p.t} {...comun} />
      ) : dialogo === 'exportar-formulario' ? (
        <PasoDeExportarFormulario t={p.t} idioma={idioma} {...comun} />
      ) : dialogo === 'proteger-certificado' ? (
        <PasoDeProtegerCertificado t={p.t} {...comun} />
      ) : (
        <Dialogos {...p} {...comun} dialogo={dialogo} onRestaurada={() => undefined} />
      )}
    </PasoContext.Provider>,
  ];
}

function CambiarAccion(p: {
  t: DocsT;
  accion: Accion;
  conServidor: boolean;
  elegir: Elegir;
  onGuardar: (a: Accion) => void;
  onCerrar: () => void;
}) {
  const { t } = p;
  const [nombre, setNombre] = useState(p.accion.nombre);
  // Cada paso con su número, para que al moverlo sus botones sigan siendo los suyos.
  const siguiente = useRef(p.accion.pasos.length);
  const [pasos, setPasos] = useState(() => p.accion.pasos.map((paso, id) => ({ id, paso })));
  const [tipo, setTipo] = useState(0);
  const nuevo = useRef<HTMLSelectElement>(null);
  const exporta = esElUltimo(pasos.at(-1)?.paso);

  const cambiar = (id: number, paso: PasoDeAccion) =>
    setPasos((v) => v.map((x) => (x.id === id ? { id, paso } : x)));
  const seMueve = useFocoConLaFila(pasos);
  const mover = (i: number, a: number, b: HTMLButtonElement) => {
    seMueve(b);
    const v = [...pasos];
    [v[i], v[a]] = [v[a]!, v[i]!];
    setPasos(v);
  };
  return (
    <DialogoDePaginas
      t={t}
      titulo={p.accion.nombre || t('pdf.actions.new')}
      apagado={nombre.trim() === '' || pasos.length === 0}
      aplicar={t('action.save')}
      onEnviar={() => p.onGuardar({ nombre: nombre.trim(), pasos: pasos.map((x) => x.paso) })}
      onCerrar={p.onCerrar}
    >
      <Etiquetado rotulo={t('common.name')}>
        <input
          required
          maxLength={60}
          value={nombre}
          onInput={(e) => setNombre(e.currentTarget.value)}
          class={CAMPO}
        />
      </Etiquetado>
      <ol class="flex flex-col gap-2" aria-label={t('pdf.actions.steps')}>
        {pasos.map(({ id, paso }, i) => {
          const rotulo = nombreDePaso(paso, t);
          return (
            <li key={id} class="border-border rounded-md border px-3 py-2">
              <div class="flex items-center gap-1">
                <span class="text-text min-w-0 flex-1 [overflow-wrap:anywhere]">
                  {i + 1}. {rotulo}
                </span>
                <Mando
                  icono="chevronUp"
                  rotulo={`${t('common.moveUp')}: ${rotulo}`}
                  apagado={i === 0 || esElUltimo(paso)}
                  onClick={(b) => mover(i, i - 1, b)}
                />
                <Mando
                  icono="chevronDown"
                  rotulo={`${t('common.moveDown')}: ${rotulo}`}
                  apagado={i >= pasos.length - (exporta ? 2 : 1)}
                  onClick={(b) => mover(i, i + 1, b)}
                />
                {tipoDe(paso)?.dialogo && (
                  <Mando
                    icono="pen"
                    rotulo={`${t('action.edit')}: ${rotulo}`}
                    onClick={() =>
                      void p.elegir(paso, true).then((otro) => {
                        if (otro) cambiar(id, { ...otro, preguntar: paso.preguntar ?? false });
                      })
                    }
                  />
                )}
                <Mando
                  icono="close"
                  rotulo={`${t('action.removeItem')}: ${rotulo}`}
                  onClick={() => {
                    setPasos(pasos.filter((x) => x.id !== id));
                    nuevo.current?.focus();
                  }}
                />
              </div>
              {paso.op === 'proteger' ? (
                <p class="text-text-subtle text-2xs">{t('pdf.actions.password.later')}</p>
              ) : (
                tipoDe(paso)?.dialogo && (
                  <Casilla
                    rotulo={t('pdf.actions.ask')}
                    valor={pregunta(paso)}
                    onValor={(preguntar) => cambiar(id, { ...paso, preguntar })}
                  />
                )
              )}
            </li>
          );
        })}
      </ol>
      <div class="flex items-end gap-2">
        <Etiquetado rotulo={t('pdf.actions.step.new')} class="min-w-0 flex-1">
          <select
            ref={nuevo}
            value={tipo}
            onChange={(e) => setTipo(Number(e.currentTarget.value))}
            class={CAMPO}
          >
            {TIPOS.map(
              (x, i) =>
                (p.conServidor || !x.soloServidor) &&
                !(exporta && esElUltimo(x.paso)) && (
                  <option key={i} value={i}>
                    {t(x.rotulo)}
                  </option>
                ),
            )}
          </select>
        </Etiquetado>
        <Button
          type="button"
          variant="secondary"
          disabled={pasos.length >= TOPE_DE_PASOS}
          onClick={() =>
            void p.elegir(TIPOS[tipo]!.paso, true).then((paso) => {
              if (!paso) return;
              const uno = { id: siguiente.current++, paso };
              setPasos((v) => (exporta ? [...v.slice(0, -1), uno, ...v.slice(-1)] : [...v, uno]));
              if (esElUltimo(paso)) setTipo(0);
            })
          }
        >
          {t('action.add')}
        </Button>
      </div>
    </DialogoDePaginas>
  );
}

interface Resultado {
  nombre: string;
  /** Dónde ha quedado la copia. */
  copia?: string;
  mal?: boolean;
  dice: string[];
}

function EjecutarAccion(
  p: AccionesProps & {
    accion: Accion | undefined;
    elegir: Elegir;
    aviso: string;
    children: JSX.Element;
  },
) {
  const { t, accion } = p;
  const fuente = useFuentePdf(p.path);
  const documentos = useDocumentos(t, p.path);
  const [clave, setClave] = useState(p.clave);
  const [firmados, setFirmados] = useState(false);
  const [fallo, setFallo] = useState('');
  const [marcha, setMarcha] = useState<Marcha | null>(null);
  const parar = useRef(false);

  const { rutas, ficheros } = documentos;
  const ejecutar = async () => {
    if (!accion) return;
    setFallo('');
    if (p.sinGuardar && rutas.length > 0) return setFallo(t('pdf.fill.pending'));
    const pasos: Paso[] = [];
    for (const paso of accion.pasos) {
      const listo = pregunta(paso) ? await p.elegir(paso, false) : paso;
      if (!listo) return;
      pasos.push(listo);
    }
    parar.current = false;
    const resultados: Resultado[] = [];
    let numeros: Numeros = {};
    setMarcha({ total: 0, resultados });
    const { turnos, omitidos, mal } = await turnosDe({
      t,
      fuente,
      path: p.path,
      rutas,
      ficheros,
      sobra: (r) => esDeLaAccion(r, accion.nombre),
    }).catch((e: unknown) => ({
      turnos: [],
      omitidos: [],
      mal: mensajeDeError(e, t, 'pdf.error.apply'),
    }));
    if (mal) {
      setMarcha(null);
      return setFallo(mal);
    }
    for (const { nombre } of omitidos)
      resultados.push({ nombre, mal: true, dice: [t('pdf.error.download')] });
    const total = turnos.length;
    let i = 0;
    for (; i < total && !parar.current; i++) {
      const turno = turnos[i]!;
      const nombre = nombreDe(turno.ruta);
      setMarcha({ total, van: i, nombre, resultados: [...resultados] });
      try {
        const r = await fuente.encadenar({
          ...turno,
          pasos,
          clave,
          sufijo: accion.nombre,
          numeros,
          firmados,
        });
        ({ numeros } = r);
        const dice = avisosDelCambio(r, t);
        resultados.push(
          r.copia
            ? { nombre, copia: r.path, dice }
            : { nombre, dice: [t('pdf.actions.nothing'), ...dice] },
        );
      } catch (e) {
        const paso = e instanceof ErrorPDF && pasos[Number(e.detalles?.paso)];
        const porque =
          paso && paso.op === 'exportar'
            ? falloAlExportar(e, paso.datos as OpcionesDeExportar, t)
            : mensajeDeError(e, t, 'pdf.error.apply');
        const dice = [paso ? `${nombreDePaso(paso, t)}: ${porque}` : porque];
        resultados.push({ nombre, mal: true, dice });
      }
    }
    setMarcha({ total, resultados, quedan: total - i, sigue: Object.values(numeros).at(-1) });
  };

  if (marcha)
    return (
      <InformeDeAccion
        t={t}
        titulo={accion?.nombre ?? ''}
        marcha={marcha}
        conEnlace={!fuente.local}
        onParar={() => (parar.current = true)}
        onVolver={() => setMarcha(null)}
        onCerrar={p.onCerrar}
      />
    );
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.menu.actions')}
      apagado={!accion || !documentos.hay}
      fallo={fallo || p.aviso}
      aplicar={t('scripts.run')}
      onEnviar={() => void ejecutar()}
      onCerrar={p.onCerrar}
    >
      <p class="text-text-muted text-xs">{t('pdf.actions.help')}</p>
      {p.children}
      {accion && (
        <ol class="text-text list-inside list-decimal text-xs" aria-label={t('pdf.actions.steps')}>
          {accion.pasos.map((paso, i) => (
            <li key={i} class="[overflow-wrap:anywhere]">
              {nombreDePaso(paso, t)}
            </li>
          ))}
        </ol>
      )}
      {documentos.campos}
      <Etiquetado rotulo={t('pdf.actions.password')}>
        <input
          type="password"
          autocomplete="off"
          value={clave}
          onInput={(e) => setClave(e.currentTarget.value)}
          class={CAMPO}
        />
      </Etiquetado>
      <Casilla rotulo={t('pdf.actions.signed')} valor={firmados} onValor={setFirmados} />
      <p class="text-text-subtle text-2xs">{t('pdf.actions.copies')}</p>
    </DialogoDePaginas>
  );
}

interface Marcha {
  total: number;
  /** Cuántos van y con cuál se está; sin ellos, aún no ha empezado o ya ha acabado. */
  van?: number;
  nombre?: string;
  resultados: Resultado[];
  /** Al acabar: los que no han llegado a empezar. */
  quedan?: number;
  /** El número por el que sigue una numeración Bates. */
  sigue?: string | undefined;
}

function InformeDeAccion(p: {
  t: DocsT;
  titulo: string;
  marcha: Marcha;
  conEnlace: boolean;
  onParar: () => void;
  onVolver: () => void;
  onCerrar: () => void;
}) {
  const { t } = p;
  const { total, van, nombre = '', resultados, quedan, sigue } = p.marcha;
  const [parando, setParando] = useState(false);
  const enMarcha = quedan === undefined;
  const parar = () => {
    setParando(true);
    p.onParar();
  };
  const mal = resultados.filter((r) => r.mal).length;
  const ok = resultados.filter((r) => r.copia).length;
  return (
    <Modal
      open
      // Cerrar a medias es parar: el informe de lo que ya está hecho no se pierde.
      onClose={enMarcha ? parar : p.onCerrar}
      title={p.titulo}
      footer={
        enMarcha ? (
          <Button variant="ghost" disabled={parando} onClick={parar}>
            {t(parando ? 'pdf.working' : 'pdf.autoscroll.stop')}
          </Button>
        ) : (
          <>
            <Button variant="ghost" onClick={p.onVolver}>
              {t('mobile.back')}
            </Button>
            <Button onClick={p.onCerrar}>{t('pdf.close')}</Button>
          </>
        )
      }
    >
      <div class="flex flex-col gap-3 text-sm">
        <div role="status" class="flex flex-col gap-1">
          {enMarcha ? (
            <p class="[overflow-wrap:anywhere]">
              {van === undefined
                ? t('pdf.working')
                : t('pdf.actions.progress', { n: van + 1, total, name: nombre })}
            </p>
          ) : (
            <>
              <p class="font-medium">
                {t('pdf.actions.done', { ok, same: resultados.length - ok - mal, failed: mal })}
              </p>
              {quedan > 0 && <p>{t('pdf.actions.stopped', { n: quedan })}</p>}
              {sigue && <p>{t('pdf.actions.batesNext', { n: sigue })}</p>}
            </>
          )}
        </div>
        {enMarcha && <ProgressBar label={p.titulo} value={van === undefined ? van : van / total} />}
        <ul class="flex flex-col gap-2 text-xs">
          {resultados.map((r, i) => {
            // Lo exportado ya no lo abre el visor.
            const conEnlace = p.conEnlace && r.copia !== undefined && /\.pdf$/i.test(r.copia);
            return (
              <li key={i} class="flex gap-2 [overflow-wrap:anywhere]">
                <Icon
                  name={r.mal ? 'warning' : 'check'}
                  size={16}
                  class={`shrink-0 ${r.mal ? 'text-warning-text' : 'text-success-text'} ${conEnlace ? 'pointer-coarse:my-3' : ''}`}
                />
                <div class="min-w-0">
                  <p class="text-text">
                    {r.nombre}
                    {r.copia && ' → '}
                    {r.copia && conEnlace ? (
                      <a
                        href={enlace(`/pdf?path=${encodeURIComponent(r.copia)}`)}
                        target="_blank"
                        rel="noreferrer"
                        class="sytue-focus-ring rounded underline pointer-coarse:inline-block pointer-coarse:py-3"
                      >
                        {nombreDe(r.copia)}
                      </a>
                    ) : (
                      r.copia && nombreDe(r.copia)
                    )}
                  </p>
                  {r.dice.map((x) => (
                    <p key={x} class="text-text-muted">
                      {x}
                    </p>
                  ))}
                </div>
              </li>
            );
          })}
        </ul>
      </div>
    </Modal>
  );
}

/** Las copias que ya dejó la acción en una carpeta no pasan por ella otra vez. */
function esDeLaAccion(ruta: string, accion: string): boolean {
  const [, etiqueta] = / \(([^()]*)\)\.pdf$/i.exec(ruta) ?? [];
  const suya = limpiarSufijo(accion);
  return etiqueta !== undefined && (etiqueta === suya || etiqueta.startsWith(`${suya} `));
}

const FORMATOS_FORMULARIO = [
  { id: 'xfdf', nombre: 'XFDF (.xfdf)' },
  { id: 'fdf', nombre: 'FDF (.fdf)' },
  { id: 'json', nombre: 'JSON (.json)' },
  { id: 'csv', nombre: 'CSV (.csv)' },
] as const;

type FormatoFormulario = (typeof FORMATOS_FORMULARIO)[number]['id'];

/** Paso final de lote: exporta los valores del formulario en XFDF, FDF, JSON o CSV. */
function PasoDeExportarFormulario({
  t,
  idioma,
  onAplicar,
  onCerrar,
}: {
  t: DocsT;
  idioma: string;
  onAplicar: Aplicar;
  onCerrar: () => void;
}) {
  const paso = usePaso();
  const inicial = paso?.campos.formato;
  const [formato, setFormato] = useState<FormatoFormulario>(
    FORMATOS_FORMULARIO.some((f) => f.id === inicial) ? (inicial as FormatoFormulario) : 'xfdf',
  );
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.batch.exportForm')}
      apagado={false}
      fallo={fallo}
      onEnviar={() =>
        void aplicar({
          op: 'exportar-formulario',
          campos: { formato, idioma: paso?.campos.idioma || idioma },
        })
      }
      onCerrar={onCerrar}
    >
      {paso?.guardar && <p class="text-text-muted text-xs">{t('pdf.actions.step.note')}</p>}
      <Etiquetado rotulo={t('pdf.batch.exportFormFormat')}>
        <select
          value={formato}
          onChange={(e) => setFormato(e.currentTarget.value as FormatoFormulario)}
          class={CAMPO}
        >
          {FORMATOS_FORMULARIO.map((f) => (
            <option key={f.id} value={f.id}>
              {f.nombre}
            </option>
          ))}
        </select>
      </Etiquetado>
    </DialogoDePaginas>
  );
}

const PERMISOS_CERTIFICADO = [
  'imprimir',
  'imprimir-alta',
  'modificar',
  'copiar',
  'anotar',
  'rellenar',
  'ensamblar',
] as const;

type PermisoCertificado = (typeof PERMISOS_CERTIFICADO)[number];

const rotuloDePermiso = (permiso: PermisoCertificado, t: DocsT): string =>
  permiso === 'imprimir-alta'
    ? `${t('pdf.permission.imprimir')} (${t('pdf.optimize.quality.high')})`
    : t(`pdf.permission.${permiso}` as DocsKey);

/** Paso final de lote: cifra el PDF con uno o varios certificados de destinatario (PEM). */
function PasoDeProtegerCertificado({
  t,
  onAplicar,
  onCerrar,
}: {
  t: DocsT;
  onAplicar: Aplicar;
  onCerrar: () => void;
}) {
  const paso = usePaso();
  const [certificados, setCertificados] = useState(paso?.campos.certificados ?? '');
  const [noEsCertificado, setNoEsCertificado] = useState('');
  const [permitidos, setPermitidos] = useState<string[]>(() =>
    paso?.campos.permisos !== undefined
      ? paso.campos.permisos
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean)
      : [...PERMISOS_CERTIFICADO],
  );
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);

  const cargarFicheros = (ficheros: File[]) => {
    setNoEsCertificado('');
    for (const f of ficheros) {
      void f.arrayBuffer().then((buf) => {
        const pem = certificadosEnPEM(new Uint8Array(buf));
        if (pem === null) {
          setNoEsCertificado(f.name);
          return;
        }
        setCertificados((prev) => {
          const limpio = prev.trim();
          const bloque = pem.trim();
          if (limpio.includes(bloque)) return prev;
          return limpio ? `${limpio}\n${bloque}\n` : `${bloque}\n`;
        });
      });
    }
  };

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.batch.protectCert')}
      apagado={certificados.trim() === ''}
      fallo={fallo}
      onEnviar={() =>
        void aplicar({
          op: 'proteger-certificado',
          campos: {
            certificados: certificados.trim(),
            permisos: permitidos.join(','),
          },
        })
      }
      onCerrar={onCerrar}
    >
      {paso?.guardar && <p class="text-text-muted text-xs">{t('pdf.actions.step.note')}</p>}
      <p class="text-text-muted text-xs">{t('pdf.batch.protectCertHint')}</p>
      <Etiquetado rotulo={t('pdf.batch.protectCertLabel')}>
        <textarea
          rows={5}
          required
          value={certificados}
          onInput={(e) => setCertificados(e.currentTarget.value)}
          placeholder="-----BEGIN CERTIFICATE-----"
          class={`${CAMPO} font-mono text-xs`}
        />
      </Etiquetado>
      <label class="text-text-muted flex flex-col gap-1 text-xs">
        {t('pdf.batch.protectCertPick')}
        <input
          type="file"
          multiple
          accept=".pem,.cer,.crt,.der"
          onChange={(e) => {
            const input = e.currentTarget;
            cargarFicheros(Array.from(input.files ?? []));
            input.value = '';
          }}
          class="sytue-focus-ring text-xs"
        />
      </label>
      {noEsCertificado !== '' && (
        <p role="alert" class="text-danger-text text-2xs">
          {t('pdf.dialog.proteger.notCertificate', { v: noEsCertificado })}
        </p>
      )}
      <fieldset class="flex flex-wrap gap-2">
        <legend class="text-text-muted mb-1 text-xs">{t('pdf.dialog.proteger.allow')}</legend>
        {PERMISOS_CERTIFICADO.map((perm) => (
          <label key={perm} class="text-text flex items-center gap-1.5 text-xs">
            <Checkbox
              checked={permitidos.includes(perm)}
              onChange={(e) =>
                setPermitidos((prev) =>
                  e.currentTarget.checked ? [...prev, perm] : prev.filter((x) => x !== perm),
                )
              }
            />
            {rotuloDePermiso(perm, t)}
          </label>
        ))}
      </fieldset>
      <p class="text-text-subtle text-2xs">{t('pdf.batch.protectCertLast')}</p>
    </DialogoDePaginas>
  );
}
