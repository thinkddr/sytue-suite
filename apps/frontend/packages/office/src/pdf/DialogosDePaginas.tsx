/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dos diálogos que cambian qué página va en qué hoja: «Dividir» deja un fichero por trozo,
 * y «Recomponer» intercala dos escaneos, parte las páginas —las dobles, o en una cuadrícula—,
 * pone varias por hoja o una en varias.
 * Los dos dejan copia. Fyne: `recomponer.go`.
 */
import { useEffect, useState } from 'preact/hooks';
import { InlineHelp, confirmarEnEditor } from '@sytue/ui';
import type { DocsKey, DocsT } from '../i18n';
import {
  tramosDelIndice,
  type Contenido,
  type DivisionPedida,
  type DivisionPropuesta,
} from './api';
import {
  CAMPO,
  CampoDePaginas,
  CampoDeQueSeImprime,
  Casilla,
  DialogoDePaginas,
  Etiquetado,
  useAplicarYCerrar,
} from './camposDeDialogo';
import { mensajeDeError } from './errores';
import type { FuentePdf } from './fuente';
import { camposDelPoster, OpcionesDePoster, POSTER } from './OpcionesDePoster';
import type { Aplicar } from './Paneles';
import {
  comoRangos,
  PAGINAS_POR_HOJA,
  paginasEscritas,
  rango,
  sufijoDeTrozo,
  TOPE_DE_TROZOS,
  trozosCada,
  trozosEscritos,
  type QueSeImprime,
} from './visor';

interface Comunes {
  t: DocsT;
  contenido: Contenido;
  onAplicar: Aplicar;
  onCerrar: () => void;
  trabajando: boolean;
}

type ModoDividir = 'cada' | 'tamano' | 'blancas' | 'capitulos' | 'escritos';

/** Un megabyte, como los cuenta `formatBytes`. */
const MB = 1024 * 1024;
/** Lo menos que puede pedirse por fichero: por debajo no cabe ni una página vacía. */
const MINIMO = 0.01;
/** Lo que se espera a que se acabe de escribir el tamaño. */
const ESPERA = 600;

const NADA: { de: string; fallo: string; propuesta?: DivisionPropuesta } = { de: '', fallo: '' };

/** En qué ficheros quedaría, que lo dice el motor; nada mientras se calcula. */
function useDivision(fuente: FuentePdf, clave: string, t: DocsT, pedida: DivisionPedida | null) {
  const de = pedida ? JSON.stringify(pedida) : '';
  const [hay, setHay] = useState(NADA);
  useEffect(() => {
    if (de === '') return;
    let vivo = true;
    const division = JSON.parse(de) as DivisionPedida;
    const reloj = setTimeout(
      () =>
        void fuente.proponerDivision(division, clave || undefined).then(
          (propuesta) => vivo && setHay({ de, fallo: '', propuesta }),
          (e: unknown) => vivo && setHay({ de, fallo: mensajeDeError(e, t, 'pdf.error.open') }),
        ),
      division.por === 'tamano' ? ESPERA : 0,
    );
    return () => {
      vivo = false;
      clearTimeout(reloj);
    };
  }, [de, fuente, clave, t]);
  return hay.de === de ? hay : NADA;
}

export function Dividir({
  t,
  fuente,
  clave,
  contenido,
  onAplicar,
  onCerrar,
  onHecho,
  trabajando,
}: Comunes & {
  fuente: FuentePdf;
  clave: string;
  /** El resumen: cada trozo pone su aviso y, al final, solo se vería el último. */
  onHecho: (mensaje: string) => void;
}) {
  const { total } = contenido;
  const capitulos = tramosDelIndice(contenido.indice ?? [], total);
  const conCapitulos = capitulos.length > 1;
  const [modo, setModo] = useState<ModoDividir>(conCapitulos ? 'capitulos' : 'cada');
  const [cada, setCada] = useState('10');
  const [escritos, setEscritos] = useState('');
  const [megas, setMegas] = useState('10');
  /** Cuál se está guardando; 0 si ninguno. */
  const [van, setVan] = useState(0);
  const [fallidos, setFallidos] = useState<string[]>([]);

  const conParte = (paginas: string[] | null) =>
    paginas?.map((p) => ({ paginas: p, titulo: t('pdf.suffix.part') })) ?? null;
  const maximo = Number(megas) >= MINIMO ? Math.round(Number(megas) * MB) : 0;
  const pedida: DivisionPedida | null =
    modo === 'blancas'
      ? { por: 'blancas' }
      : modo === 'tamano' && maximo > 0
        ? { por: 'tamano', maximo }
        : null;
  const { propuesta, fallo } = useDivision(fuente, clave, t, pedida);
  /** Las páginas en blanco, que no van en ningún fichero. */
  const blancas = comoRangos((propuesta?.blancas ?? []).map((i) => i + 1));
  const partes = (propuesta?.partes ?? []).map((x) => ({
    paginas: rango(x.desde + 1, x.hasta + 1),
    grande: modo === 'tamano' && (x.bytes ?? 0) > maximo,
  }));
  const grandes = partes.filter((x) => x.grande).map((x) => x.paginas);
  /** Lo propuesto no vale: son demasiados, o no hay por dónde dividir. */
  const noVale = !propuesta
    ? ''
    : propuesta.hay_mas
      ? t('pdf.split.tooMany', { max: TOPE_DE_TROZOS })
      : modo === 'blancas' && blancas === ''
        ? t('pdf.split.noBlank')
        : '';
  const trozos =
    modo === 'cada'
      ? conParte(trozosCada(Number(cada), total))
      : modo === 'escritos'
        ? conParte(trozosEscritos(escritos, total))
        : modo === 'capitulos'
          ? capitulos.length <= TOPE_DE_TROZOS
            ? capitulos.map((c) => ({ paginas: c.rango, titulo: c.titulo }))
            : null
          : noVale === '' && partes.length > 0
            ? conParte(partes.map((x) => x.paginas))
            : null;

  const dividir = async () => {
    if (!trozos) return;
    const firmado = (contenido.firmas?.length ?? 0) > 0;
    // Una vez para todos, y no una por trozo. El original no se toca.
    if (
      firmado &&
      !(await confirmarEnEditor({
        mensaje: t('pdf.signatures.invalidate.confirm'),
        confirmLabel: t('pdf.signatures.invalidate.apply'),
        tone: 'danger',
      }))
    )
      return;
    setFallidos([]);
    const mal: string[] = [];
    for (const [i, trozo] of trozos.entries()) {
      setVan(i + 1);
      const hecho = await onAplicar(
        {
          op: 'paginas',
          campos: {
            op: 'extraer',
            paginas: trozo.paginas,
            ...(firmado ? { invalidar_firmas: '1' } : {}),
          },
          sufijo: sufijoDeTrozo(i + 1, trozos.length, trozo.titulo),
        },
        '',
      );
      if (!hecho) mal.push(trozo.paginas);
    }
    setVan(0);
    setFallidos(mal);
    if (mal.length < trozos.length) onHecho(t('pdf.split.done', { n: trozos.length - mal.length }));
    if (mal.length === 0) onCerrar();
  };

  const modos: [ModoDividir, DocsKey][] = [
    ['cada', 'pdf.split.every'],
    ['tamano', 'pdf.split.size'],
    ['blancas', 'pdf.split.blank'],
    ...(conCapitulos ? [['capitulos', 'pdf.split.chapters'] as [ModoDividir, DocsKey]] : []),
    ['escritos', 'pdf.split.ranges'],
  ];
  const cuenta =
    van > 0 && trozos
      ? t('pdf.split.progress', { n: van, total: trozos.length })
      : trozos
        ? t('pdf.split.count', { n: trozos.length })
        : modo === 'tamano' || modo === 'blancas'
          ? noVale || (pedida && !propuesta && !fallo ? t('pdf.working') : '')
          : modo === 'escritos' && escritos.trim() === ''
            ? ''
            : t('pdf.split.invalid', { total, max: TOPE_DE_TROZOS });
  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.menu.split')}
      apagado={trabajando || van > 0 || trozos === null}
      onEnviar={() => void dividir()}
      onCerrar={onCerrar}
      fallo={fallidos.length > 0 ? t('pdf.split.failed', { pages: fallidos.join(' · ') }) : fallo}
    >
      <Etiquetado rotulo={t('pdf.split.how')}>
        <select
          value={modo}
          onChange={(e) => setModo(e.currentTarget.value as ModoDividir)}
          class={CAMPO}
        >
          {modos.map(([id, clave]) => (
            <option key={id} value={id}>
              {t(clave)}
            </option>
          ))}
        </select>
      </Etiquetado>
      {modo === 'cada' && (
        <Etiquetado rotulo={t('pdf.split.pagesPerFile')}>
          <input
            type="number"
            required
            min={1}
            max={total}
            value={cada}
            onInput={(e) => setCada(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>
      )}
      {modo === 'tamano' && (
        <Etiquetado rotulo={t('pdf.split.maxSize')}>
          <input
            type="number"
            required
            min={MINIMO}
            step="any"
            value={megas}
            onInput={(e) => setMegas(e.currentTarget.value)}
            class={CAMPO}
          />
        </Etiquetado>
      )}
      {modo === 'escritos' && (
        <Etiquetado rotulo={t('pdf.dialog.organizar.pages')}>
          <input
            required
            value={escritos}
            onInput={(e) => setEscritos(e.currentTarget.value)}
            placeholder="1-3, 4-10, 11"
            class={CAMPO}
          />
          <span class="text-text-subtle text-2xs">{t('pdf.split.rangesHint')}</span>
        </Etiquetado>
      )}
      <p class="text-text-muted min-h-4 text-xs" role="status">
        {cuenta}
      </p>
      {grandes.length > 0 && (
        <InlineHelp tone="warning">{t('pdf.split.over', { pages: grandes.join(', ') })}</InlineHelp>
      )}
      {modo === 'blancas' && blancas !== '' && (
        <p class="text-text-muted text-xs">
          {t('pdf.split.skipped', { pages: blancas.replaceAll(',', ', ') })}
        </p>
      )}
      <p class="text-text-subtle text-2xs">{t('pdf.dialog.copyNote')}</p>
    </DialogoDePaginas>
  );
}

type OpDeRecomponer = 'intercalar' | 'partir' | 'cuadricula' | 'varias' | 'folleto' | 'poster';

/** En cuántas columnas, y en cuántas filas, se puede partir una página (`pdfdisposicion.go`). */
const TROZOS_POR_LADO = 10;

const RECOMPONER: Record<OpDeRecomponer, { rotulo: DocsKey; nota?: DocsKey; sufijo: DocsKey }> = {
  intercalar: {
    rotulo: 'pdf.recompose.interleave',
    nota: 'pdf.recompose.interleave.note',
    sufijo: 'pdf.suffix.interleaved',
  },
  partir: {
    rotulo: 'pdf.recompose.split',
    nota: 'pdf.recompose.split.note',
    sufijo: 'pdf.suffix.halved',
  },
  cuadricula: {
    rotulo: 'pdf.recompose.grid',
    nota: 'pdf.recompose.grid.note',
    sufijo: 'pdf.suffix.halved',
  },
  varias: { rotulo: 'pdf.recompose.sheets', sufijo: 'pdf.suffix.sheets' },
  folleto: {
    rotulo: 'pdf.recompose.booklet',
    nota: 'pdf.recompose.booklet.note',
    sufijo: 'pdf.suffix.booklet',
  },
  poster: {
    rotulo: 'pdf.recompose.poster',
    nota: 'pdf.recompose.poster.note',
    sufijo: 'pdf.suffix.poster',
  },
};

export function Recomponer({
  t,
  nombre,
  contenido,
  onAplicar,
  onCerrar,
  trabajando,
}: Comunes & {
  /** El del documento, sin «.pdf»: va en el rótulo del póster. */
  nombre: string;
}) {
  const [op, setOp] = useState<OpDeRecomponer>('intercalar');
  const [ruta, setRuta] = useState('');
  const [invertir, setInvertir] = useState(false);
  const [corte, setCorte] = useState(50);
  const [derecha, setDerecha] = useState(false);
  const [columnas, setColumnas] = useState('2');
  const [filas, setFilas] = useState('2');
  const [porHoja, setPorHoja] = useState('2');
  const [paginas, setPaginas] = useState('');
  const [poster, setPoster] = useState(POSTER);
  const [ver, setVer] = useState<QueSeImprime>('');
  const { fallo, aplicar } = useAplicarYCerrar(t, onAplicar, onCerrar);
  const de = RECOMPONER[op];
  const enHojas = op === 'varias' || op === 'folleto' || op === 'poster';
  // De las que no se enseñan (un documento larguísimo) no se sabe: decide el motor.
  const sinApaisadas =
    op === 'partir' &&
    paginas.trim() === '' &&
    contenido.total === contenido.paginas.length &&
    contenido.paginas.every((p) => p.ancho <= p.alto);

  const elegidas = paginasEscritas(paginas.trim() || `1-${contenido.total}`, contenido.total);
  const ampliadas = contenido.paginas.filter((p) => elegidas?.includes(p.numero));

  const enviar = () => {
    const suyas: Record<string, string> = paginas.trim() === '' ? {} : { paginas };
    const enPapel = { ...suyas, ...(ver ? { anotaciones: ver } : {}) };
    const campos: Record<OpDeRecomponer, Record<string, string>> = {
      intercalar: { op: 'intercalar', ...(invertir ? { invertir: '1' } : {}) },
      partir: {
        op: 'partir',
        corte: String(corte),
        ...(derecha ? { derecha: '1' } : {}),
        ...suyas,
      },
      cuadricula: {
        op: 'partir',
        columnas,
        filas,
        ...(derecha ? { derecha: '1' } : {}),
        ...suyas,
      },
      varias: { op: 'varias', porhoja: porHoja, ...enPapel },
      folleto: { op: 'varias', folleto: '1', ...enPapel },
      poster: { op: 'poster', ...camposDelPoster(poster, t, nombre), ...enPapel },
    };
    void aplicar({
      op: 'paginas',
      campos: campos[op],
      ...(op === 'intercalar' ? { rutas: [ruta.trim()] } : {}),
      sufijo: t(de.sufijo),
    });
  };

  return (
    <DialogoDePaginas
      t={t}
      titulo={t('pdf.menu.recompose')}
      apagado={
        trabajando || sinApaisadas || (op === 'cuadricula' && Number(columnas) * Number(filas) < 2)
      }
      fallo={fallo}
      onEnviar={enviar}
      onCerrar={onCerrar}
    >
      <Etiquetado rotulo={t('pdf.recompose.what')}>
        <select
          value={op}
          onChange={(e) => setOp(e.currentTarget.value as OpDeRecomponer)}
          class={CAMPO}
        >
          {(Object.keys(RECOMPONER) as OpDeRecomponer[]).map((o) => (
            <option key={o} value={o}>
              {t(RECOMPONER[o].rotulo)}
            </option>
          ))}
        </select>
      </Etiquetado>
      {de.nota && <p class="text-text-muted text-xs">{t(de.nota)}</p>}
      {op === 'intercalar' && (
        <>
          <Etiquetado rotulo={t('pdf.recompose.backs')}>
            <input
              required
              value={ruta}
              onInput={(e) => setRuta(e.currentTarget.value)}
              placeholder="/Documentos/reversos.pdf"
              class={`${CAMPO} font-mono`}
            />
          </Etiquetado>
          <Casilla valor={invertir} onValor={setInvertir} rotulo={t('pdf.recompose.reverse')} />
        </>
      )}
      {op === 'partir' && (
        <>
          <Etiquetado rotulo={t('pdf.recompose.cut', { n: corte })}>
            <input
              type="range"
              min={10}
              max={90}
              value={corte}
              onInput={(e) => setCorte(Number(e.currentTarget.value))}
              class="sytue-focus-ring accent-primary w-full"
            />
          </Etiquetado>
          <Casilla valor={derecha} onValor={setDerecha} rotulo={t('pdf.recompose.rightFirst')} />
        </>
      )}
      {op === 'cuadricula' && (
        <>
          <div class="grid grid-cols-2 gap-3">
            {(
              [
                ['pdf.recompose.columns', columnas, setColumnas],
                ['pdf.recompose.rows', filas, setFilas],
              ] as const
            ).map(([rotulo, valor, poner]) => (
              <Etiquetado key={rotulo} rotulo={t(rotulo)}>
                <input
                  type="number"
                  required
                  min={1}
                  max={TROZOS_POR_LADO}
                  value={valor}
                  onInput={(e) => poner(e.currentTarget.value)}
                  class={CAMPO}
                />
              </Etiquetado>
            ))}
          </div>
          <Casilla valor={derecha} onValor={setDerecha} rotulo={t('pdf.recompose.fromRight')} />
        </>
      )}
      {op === 'varias' && (
        <Etiquetado rotulo={t('pdf.recompose.perSheet')}>
          <select value={porHoja} onChange={(e) => setPorHoja(e.currentTarget.value)} class={CAMPO}>
            {PAGINAS_POR_HOJA.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </Etiquetado>
      )}
      {op === 'poster' && (
        <OpcionesDePoster
          t={t}
          poster={poster}
          onPoster={setPoster}
          paginas={ampliadas.length === elegidas?.length ? ampliadas : null}
        />
      )}
      {op !== 'intercalar' && (
        <CampoDePaginas
          t={t}
          total={contenido.total}
          valor={paginas}
          onValor={setPaginas}
          vacio={
            op === 'partir'
              ? t(sinApaisadas ? 'pdf.recompose.split.none' : 'pdf.recompose.split.pages')
              : undefined
          }
        />
      )}
      {enHojas && (
        <>
          <CampoDeQueSeImprime t={t} valor={ver} onValor={setVer} />
          <InlineHelp tone="warning">{t('pdf.recompose.flattens')}</InlineHelp>
        </>
      )}
      <p class="text-text-subtle text-2xs">{t('pdf.dialog.copyNote')}</p>
    </DialogoDePaginas>
  );
}
