/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Buscar en varios PDF a la vez. A cada documento se le pide lo mismo que pide el buscador en
 * el abierto, y lo que contesta va saliendo por documentos. El que no se puede leer se dice,
 * que no es lo mismo que no encontrar nada en él. Fyne: `buscarenvarios.go`.
 */
import { useEffect, useMemo, useRef, useState } from 'preact/hooks';
import { Badge, Button, enTandas, Icon, Modal, ProgressBar, VirtualList } from '@sytue/ui';
import type { DocsT } from '../i18n';
import {
  abrirEnPestana,
  peticionDe,
  seBusca,
  type DocumentoBuscado,
  type TandaBuscada,
} from './busqueda';
import { CAMPO, Casilla, DialogoDePaginas, Etiquetado } from './camposDeDialogo';
import { subirPdf } from './crear';
import { carpetaDe, nombreDe, turnosDe, useDocumentos, type Turno } from './documentosDeTanda';
import { ERRORES, mensajeDeError } from './errores';
import { useFuentePdf } from './fuente';
import {
  alcanceDeIndice,
  borrarIndice,
  guardarIndice,
  IndiceDeTexto,
  leerIndice,
  trozosDeCoincidencia,
  type OpcionesBusquedaIndice,
} from './indiceDeTexto';
import { MAX_RESULTADOS, OpcionesDeBusqueda, TextoDeHallazgo } from './ResaltarHallazgos';
import type { VistaPdf } from './vista';

const claveDeTurno = (x: Turno): string => (x.fichero ? `file:${x.fichero.name}` : x.ruta);
const huellaDeTurno = (x: Turno): string =>
  x.fichero ? `${x.fichero.size}:${x.fichero.lastModified}` : `drive:${x.ruta}`;

export function BuscarEnVarios(p: {
  t: DocsT;
  path: string;
  clave: string;
  vista: VistaPdf;
  onCerrar: () => void;
}) {
  const { t, vista } = p;
  const fuente = useFuentePdf(p.path);
  const { enVarios } = vista;
  const puedeIndexar = typeof fuente.textoPorPagina === 'function';
  // Lo de la última vez, mientras en el buscador no se haya escrito otra cosa.
  const [anterior] = useState(() => {
    const [ya, escrita] = [enVarios.current, vista.busqueda];
    return ya && (!seBusca(escrita) || igual(ya.busqueda, escrita)) ? ya : null;
  });
  const [busqueda, setBusqueda] = useState({
    ...(anterior?.busqueda ?? vista.busqueda),
    cual: undefined,
  });
  const documentos = useDocumentos(t, anterior?.escritas ?? carpetaDe(p.path));
  const [tanda, setTanda] = useState<TandaBuscada | null>(anterior);
  const [fallo, setFallo] = useState('');
  const [usarIndice, setUsarIndice] = useState(true);
  const [indiceDocs, setIndiceDocs] = useState(0);
  const [indexando, setIndexando] = useState<{ done: number; total: number } | null>(null);
  const parar = useRef(false);
  useEffect(() => () => void (parar.current = true), []);

  const alcance = useMemo(
    () => alcanceDeIndice(documentos.escritas, fuente.local),
    [documentos.escritas, fuente.local],
  );
  const persistirIndice = !fuente.local;

  useEffect(() => {
    if (!puedeIndexar) return;
    let vivo = true;
    void leerIndice(alcance, persistirIndice).then((idx) => {
      if (vivo) setIndiceDocs(idx.totalDocumentos);
    });
    return () => {
      vivo = false;
    };
  }, [alcance, persistirIndice, puedeIndexar]);

  /**
   * Actualiza el índice de texto completo para `turnos`: con `forzar` reindexa todos;
   * si no, omite los que ya están vigentes por `(ruta, huella)`.
   */
  const sincronizarIndice = async (
    turnos: readonly Turno[],
    forzar: boolean,
    conRuta: boolean,
  ): Promise<{
    indice: IndiceDeTexto;
    errores: Map<string, string>;
    quedan: number;
  }> => {
    const indice = forzar ? new IndiceDeTexto() : await leerIndice(alcance, persistirIndice);
    const presentes = new Set(turnos.map(claveDeTurno));
    const purgados = forzar ? 0 : indice.purgarAusentes(presentes);
    const pendientes = turnos.filter(
      (x) => forzar || !indice.estaVigente(claveDeTurno(x), huellaDeTurno(x)),
    );
    const errores = new Map<string, string>();
    let hechos = 0;
    if (pendientes.length > 0) {
      setIndexando({ done: 0, total: pendientes.length });
      await enTandas(
        pendientes,
        async (x) => {
          if (parar.current) return;
          const claveDoc = claveDeTurno(x);
          const nombreVisible = conRuta && !x.fichero ? x.ruta : nombreDe(x.ruta);
          try {
            const r = await fuente.textoPorPagina!(
              x,
              x.ruta === p.path && !x.fichero ? p.clave || undefined : undefined,
            );
            indice.indexarPaginas(claveDoc, nombreVisible, huellaDeTurno(x), r.paginas ?? []);
          } catch (e) {
            errores.set(claveDoc, mensajeDeError(e, t, 'pdf.search.failed'));
          }
          hechos++;
          setIndexando({ done: hechos, total: pendientes.length });
        },
        fuente.local ? 1 : 2,
      );
      setIndexando(null);
    }
    if (forzar || purgados > 0 || hechos > 0) {
      await guardarIndice(alcance, indice, persistirIndice);
    }
    setIndiceDocs(indice.totalDocumentos);
    return { indice, errores, quedan: pendientes.length - hechos };
  };

  const reconstruirIndice = async () => {
    if (!puedeIndexar || indexando) return;
    setFallo('');
    parar.current = false;
    const { turnos, mal } = await turnosDe({
      t,
      fuente,
      path: p.path,
      rutas: documentos.rutas,
      ficheros: documentos.ficheros,
    }).catch((e: unknown) => ({
      turnos: [],
      omitidos: [],
      mal: mensajeDeError(e, t, 'pdf.search.failed'),
    }));
    if (mal) return setFallo(mal);
    const conRuta = new Set(turnos.map((x) => carpetaDe(x.ruta))).size > 1;
    await sincronizarIndice(turnos, true, conRuta);
  };

  const vaciarIndice = async () => {
    if (!puedeIndexar || indexando) return;
    setFallo('');
    await borrarIndice(alcance, persistirIndice);
    setIndiceDocs(0);
  };

  const buscar = async () => {
    setFallo('');
    parar.current = false;
    const conIndice = usarIndice && !busqueda.comentarios && !busqueda.marcadores && puedeIndexar;
    const base = { busqueda, escritas: documentos.escritas };
    setTanda({
      ...base,
      documentos: [],
      total: 0,
      van: 0,
      ...(conIndice ? { desdeIndice: true } : {}),
    });
    const { turnos, omitidos, mal } = await turnosDe({
      t,
      fuente,
      path: p.path,
      rutas: documentos.rutas,
      ficheros: documentos.ficheros,
    }).catch((e: unknown) => ({
      turnos: [],
      omitidos: [],
      mal: mensajeDeError(e, t, 'pdf.search.failed'),
    }));
    if (mal) {
      setTanda(null);
      return setFallo(mal);
    }
    // Dos «acta.pdf» de dos carpetas se distinguen por su ruta.
    const conRuta = new Set(turnos.map((x) => carpetaDe(x.ruta))).size > 1;
    const vacio = { hallazgos: [], total: 0 };
    const sinAbrir = omitidos.map((o) => ({
      ...vacio,
      nombre: o.nombre,
      mal: t(ERRORES[o.motivo] ?? 'pdf.error.unreadable'),
    }));

    if (conIndice) {
      const { indice, errores, quedan } = await sincronizarIndice(turnos, false, conRuta);
      const op: OpcionesBusquedaIndice = {
        distinguirMayusculas: busqueda.exacta,
        palabraCompleta: busqueda.entera,
      };
      const encontrados = new Map(
        indice.buscar(busqueda.texto, op).map((r) => [r.ruta, r] as const),
      );
      const hechos: DocumentoBuscado[] = turnos.map((x) => {
        const claveDoc = claveDeTurno(x);
        const nombreVisible = conRuta && !x.fichero ? x.ruta : nombreDe(x.ruta);
        const err = errores.get(claveDoc);
        if (err) {
          return { ...vacio, nombre: nombreVisible, documento: x.fichero ?? x.ruta, mal: err };
        }
        const r = encontrados.get(claveDoc);
        const docIdx = indice.documentoDe(claveDoc);
        if (!r || !docIdx) {
          return { ...vacio, nombre: nombreVisible, documento: x.fichero ?? x.ruta };
        }
        const hallazgos = r.coincidencias.slice(0, MAX_RESULTADOS).map((c) => {
          const trozos = trozosDeCoincidencia(docIdx.textos[c.pagina] ?? '', busqueda.texto, op);
          return {
            pagina: c.pagina,
            antes: trozos.antes,
            texto: trozos.texto,
            despues: trozos.despues,
          };
        });
        return {
          nombre: nombreVisible,
          documento: x.fichero ?? x.ruta,
          hallazgos,
          total: r.total,
        };
      });
      const ahora: TandaBuscada = {
        ...base,
        documentos: [...hechos, ...sinAbrir],
        total: turnos.length,
        van: turnos.length - quedan,
        quedan,
        desdeIndice: true,
      };
      setTanda(ahora);
      enVarios.current = ahora;
      return;
    }

    const pide = peticionDe(busqueda);
    const enUno = async ({ ruta, fichero }: Turno): Promise<Partial<DocumentoBuscado>> => {
      try {
        const r = await (ruta === p.path && !fichero
          ? fuente.buscarZonas(pide, p.clave || undefined)
          : fuente.buscarEnOtro({ ruta, ...(fichero ? { fichero } : {}) }, pide));
        const lista = r.coincidencias ?? [];
        return {
          // Las zonas no se enseñan aquí, y son lo que más ocupa.
          hallazgos: lista.slice(0, MAX_RESULTADOS).map((h) => ({ ...h, zonas: undefined })),
          total: lista.length,
          hayMas: r.hay_mas,
          sinTexto: r.sin_texto?.length ?? 0,
        };
      } catch (e) {
        return { mal: mensajeDeError(e, t, 'pdf.search.failed') };
      }
    };
    const hechos: DocumentoBuscado[] = [];
    let van = 0;
    const poner = (fin?: { quedan: number }) => {
      const lista = [...hechos.filter(Boolean), ...sinAbrir];
      const ahora = { ...base, documentos: lista, total: turnos.length, van, ...fin };
      setTanda(ahora);
      if (fin) enVarios.current = ahora;
    };
    poner();
    await enTandas(
      [...turnos.entries()],
      async ([i, x]) => {
        if (parar.current) return;
        hechos[i] = {
          ...vacio,
          nombre: conRuta && !x.fichero ? x.ruta : nombreDe(x.ruta),
          documento: x.fichero ?? x.ruta,
          ...(await enUno(x)),
        };
        van++;
        poner();
      },
      // En el dispositivo el motor es uno, y cada documento está entero en memoria.
      fuente.local ? 1 : 2,
    );
    poner({ quedan: turnos.length - van });
  };

  const abrir = (d: DocumentoBuscado, cual: number) => {
    const doc = d.documento!;
    setFallo('');
    const h = d.hallazgos[cual];
    const destino = tanda!.desdeIndice
      ? { ...tanda!.busqueda, cual, ...(h && h.pagina >= 0 ? { pagina: h.pagina } : {}) }
      : { ...tanda!.busqueda, cual };
    abrirEnPestana(doc, destino, async () =>
      typeof doc === 'string' ? doc : subirPdf(doc.name, doc),
    ).catch(() => setFallo(t('pdf.open.failed')));
  };

  if (tanda)
    return (
      <Encontrado
        t={t}
        tanda={tanda}
        indexando={indexando}
        fallo={fallo}
        local={fuente.local}
        onAbrir={abrir}
        onParar={() => (parar.current = true)}
        onVolver={() => setTanda(null)}
        onCerrar={p.onCerrar}
      />
    );
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.many.title')}
      apagado={!seBusca(busqueda) || !documentos.hay || indexando !== null}
      fallo={fallo}
      aplicar={t('pdf.redactSearch.find')}
      onEnviar={() => void buscar()}
      onCerrar={p.onCerrar}
    >
      <Etiquetado rotulo={t('pdf.redactSearch.find')}>
        <input
          type="search"
          autocomplete="off"
          value={busqueda.texto}
          onInput={(e) => setBusqueda({ ...busqueda, texto: e.currentTarget.value })}
          class={CAMPO}
        />
      </Etiquetado>
      <OpcionesDeBusqueda
        t={t}
        busqueda={busqueda}
        onBusqueda={(b) => setBusqueda({ ...b, cual: undefined })}
      />
      {puedeIndexar && (
        <div class="border-border bg-bg-subtle/50 flex flex-col gap-2 rounded-md border p-2.5">
          <Casilla rotulo={t('pdf.index.use')} valor={usarIndice} onValor={setUsarIndice} />
          {usarIndice && (
            <div class="flex flex-wrap items-center gap-2">
              <Badge tone="neutral" data-indice-estado>
                {indexando
                  ? t('pdf.index.building', indexando)
                  : indiceDocs > 0
                    ? t('pdf.index.status', { n: indiceDocs })
                    : t('pdf.index.empty')}
              </Badge>
              <div class="ml-auto flex items-center gap-1.5">
                <Button
                  type="button"
                  variant="secondary"
                  size="sm"
                  disabled={!documentos.hay || indexando !== null}
                  onClick={() => void reconstruirIndice()}
                >
                  {t('pdf.index.rebuild')}
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  disabled={indiceDocs === 0 || indexando !== null}
                  onClick={() => void vaciarIndice()}
                >
                  {t('pdf.index.clear')}
                </Button>
              </div>
            </div>
          )}
        </div>
      )}
      {documentos.campos}
    </DialogoDePaginas>
  );
}

const igual = (a: TandaBuscada['busqueda'], b: TandaBuscada['busqueda']): boolean =>
  JSON.stringify(peticionDe(a)) === JSON.stringify(peticionDe(b));

/** Una fila es un hallazgo o, sin él, el documento que encabeza los suyos. */
interface Fila {
  doc: DocumentoBuscado;
  cual?: number;
}

const incompleto = (d: DocumentoBuscado): boolean => Boolean(d.mal || d.sinTexto);

function Encontrado(p: {
  t: DocsT;
  tanda: TandaBuscada;
  indexando: { done: number; total: number } | null;
  fallo: string;
  local: boolean;
  onAbrir: (d: DocumentoBuscado, cual: number) => void;
  onParar: () => void;
  onVolver: () => void;
  onCerrar: () => void;
}) {
  const { t, tanda, indexando } = p;
  const { documentos, total, van, quedan, desdeIndice } = tanda;
  const [parando, setParando] = useState(false);
  const [enfocada, setEnfocada] = useState(-1);
  const enMarcha = quedan === undefined;
  const parar = () => {
    setParando(true);
    p.onParar();
  };
  const con = documentos.filter((d) => d.total > 0);
  const sinLeer = documentos.filter(incompleto).length;
  const filas = useMemo(
    () =>
      [
        ...documentos.filter((d) => d.total > 0),
        ...documentos.filter((d) => d.total === 0 && incompleto(d)),
      ].flatMap((doc): Fila[] => [{ doc }, ...doc.hallazgos.map((_, cual) => ({ doc, cual }))]),
    [documentos],
  );
  const claves = useMemo(() => {
    const de = new Map(documentos.map((d, i) => [d, i]));
    return (i: number) => `${de.get(filas[i]!.doc)}:${filas[i]!.cual ?? ''}`;
  }, [filas, documentos]);
  const encabeza = useMemo(() => (i: number) => filas[i]?.cual === undefined, [filas]);
  return (
    <Modal
      open
      size="lg"
      // Cerrar a medias es parar: lo encontrado no se pierde.
      onClose={enMarcha ? parar : p.onCerrar}
      title={`${t('pdf.many.title')}: «${tanda.busqueda.texto.trim()}»`}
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
        {enMarcha && (
          <>
            <p class="tabular-nums">
              {indexando
                ? t('pdf.index.building', indexando)
                : total === 0
                  ? t('pdf.working')
                  : t('find.position', { index: van, total })}
            </p>
            <ProgressBar
              label={t('pdf.many.title')}
              value={
                indexando ? indexando.done / indexando.total : total === 0 ? undefined : van / total
              }
            />
          </>
        )}
        <div role="status" class="flex flex-col gap-1">
          {!enMarcha && (
            <>
              <div class="flex flex-wrap items-center gap-2">
                <p class="font-medium">
                  {t('pdf.many.done', {
                    n: con.reduce((n, d) => n + d.total, 0),
                    docs: con.length,
                    total: van,
                  })}
                </p>
                {desdeIndice && (
                  <Badge tone="neutral" data-desde-indice>
                    {t('pdf.index.fromCache')}
                  </Badge>
                )}
              </div>
              {sinLeer > 0 && <p>{t('pdf.many.unread', { n: sinLeer })}</p>}
              {quedan > 0 && <p>{t('pdf.actions.stopped', { n: quedan })}</p>}
            </>
          )}
        </div>
        {p.fallo && (
          <p class="text-danger-text text-xs" role="alert">
            {p.fallo}
          </p>
        )}
        {filas.length > 0 && (
          <VirtualList
            items={filas}
            aria-label={t('pdf.many.title')}
            estimateSize={56}
            getItemKey={claves}
            isSeparator={encabeza}
            keepMounted={enfocada}
            class="border-border max-h-[50dvh] rounded-md border px-2 pb-2"
            renderItem={({ doc, cual }, i) =>
              cual === undefined ? (
                <Cabecera t={t} doc={doc} local={p.local} />
              ) : (
                <Hallado
                  t={t}
                  hallazgo={doc.hallazgos[cual]!}
                  onFocus={() => setEnfocada(i)}
                  onAbrir={seAbre(doc, p.local) ? () => p.onAbrir(doc, cual) : undefined}
                />
              )
            }
          />
        )}
      </div>
    </Modal>
  );
}

/** Los del equipo se abren dejando una copia en Drive; en la bóveda, eso se hace desde Drive. */
const seAbre = (d: DocumentoBuscado, local: boolean): boolean =>
  !(local && d.documento instanceof File);

function Cabecera({ t, doc, local }: { t: DocsT; doc: DocumentoBuscado; local: boolean }) {
  const notas = [
    doc.mal,
    doc.sinTexto && t('pdf.redactSearch.scanned', { n: doc.sinTexto }),
    doc.hayMas && t('pdf.search.more'),
    doc.hallazgos.length < doc.total &&
      t('pdf.comments.showing', { n: String(doc.hallazgos.length), total: String(doc.total) }),
    doc.total > 0 &&
      doc.documento instanceof File &&
      t(local ? 'pdf.many.device' : 'pdf.attachments.openHint'),
  ].filter((x): x is string => Boolean(x));
  return (
    <div class="flex gap-2 pt-3 pb-1 [overflow-wrap:anywhere]">
      {incompleto(doc) && (
        <Icon name="warning" size={16} class="text-warning-text mt-0.5 shrink-0" />
      )}
      <div class="min-w-0">
        <p class="text-text text-sm font-medium">
          {doc.nombre}
          {doc.total > 0 && <span class="text-text-muted font-normal"> · {doc.total}</span>}
        </p>
        {notas.map((x) => (
          <p key={x} class="text-text-muted text-xs">
            {x}
          </p>
        ))}
      </div>
    </div>
  );
}

function Hallado(p: {
  t: DocsT;
  hallazgo: DocumentoBuscado['hallazgos'][number];
  onFocus: () => void;
  onAbrir: (() => void) | undefined;
}) {
  const { t, hallazgo: h } = p;
  const texto = (
    <TextoDeHallazgo
      hallazgo={h}
      donde={[
        h.pagina >= 0 && t('pdf.page.n', { n: h.pagina + 1 }),
        h.marcador !== undefined && t('pdf.panel.outline'),
        h.comentario !== undefined && t('pdf.panel.comments'),
      ]}
    />
  );
  return p.onAbrir ? (
    <button
      type="button"
      onClick={p.onAbrir}
      onFocus={p.onFocus}
      class="sytue-focus-ring-inner hover:bg-bg-subtle w-full rounded-md p-1.5 text-left"
    >
      {texto}
    </button>
  ) : (
    <div class="p-1.5">{texto}</div>
  );
}
