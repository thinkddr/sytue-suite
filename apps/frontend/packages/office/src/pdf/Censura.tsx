/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Censurar va en DOS pasos —marcar y aplicar—: lo que se borra no vuelve, así que primero se ve
 * lo marcado sobre el documento, como quedará, y solo después se destruye. Entre medias las
 * marcas se pueden guardar en el propio PDF, que las lleva a quien tenga que repasarlas o
 * aplicarlas. Aquí están las zonas, su franja y cómo se ven sobre la página. Fyne: `censura.go`.
 */
import { confirmarEnEditor } from '@sytue/ui';
import type { JSX } from 'preact';
import { useCallback, useEffect, useRef, useState } from 'preact/hooks';
import type { DocsT } from '../i18n';
import { rectEnSVG, type Contenido, type EncimaDeCensura, type Pagina } from './api';
import { LLANO } from './Articulos';
import {
  alDia,
  conAspecto,
  guardarAjustes,
  leerAjustes,
  mismasMarcas,
  normal,
  reordenarMarcas,
} from './aspectoDeCensura';
import { anadirMarcas, type MarcaCensura } from './censurarBusqueda';
import { DialogoDeAspecto, ZonaCensurada } from './DialogoDeAspecto';
import type { FuentePdf } from './fuente';
import type { Aplicar } from './Paneles';

export interface EnCensura {
  zonas: readonly MarcaCensura[];
  /** Lo marcado no es lo que lleva el documento. */
  porGuardar: boolean;
  /** Con el aspecto elegido. */
  marcar: (nuevas: readonly MarcaCensura[]) => void;
  /** Actualiza los números de página de las zonas al reordenar, borrar o insertar páginas. */
  reordenar: (orden: readonly number[]) => void;
  quitarTodas: () => void;
  /** Se olvida todo, también lo que lleva el documento. */
  soltar: () => void;
  guardar: () => Promise<void>;
  censurar: () => Promise<void>;
  /** El aspecto de una zona o, sin ella, el de las nuevas. */
  abrir: (cual?: number) => void;
  dialogo: JSX.Element | null;
}

interface Marcas {
  zonas: readonly MarcaCensura[];
  /** Las del documento; nulo, sin leer. */
  leidas: readonly MarcaCensura[] | null;
}
const NINGUNA: Marcas = { zonas: [], leidas: null };

const conLoLeido = (m: Marcas, ahora: readonly MarcaCensura[]): Marcas => ({
  zonas: alDia(m.zonas, m.leidas ?? [], ahora),
  leidas: ahora,
});

export function useCensura({
  t,
  fuente,
  clave,
  contenido,
  conHerramienta,
  onAplicar,
  onFallo,
  onHecha,
}: {
  t: DocsT;
  fuente: FuentePdf;
  clave: string;
  contenido: Contenido | null;
  conHerramienta: boolean;
  onAplicar: Aplicar;
  onFallo: (e: unknown) => void;
  /** Ya está censurado, en su copia. */
  onHecha: () => void;
}): EnCensura {
  const [marcas, setMarcas] = useState(NINGUNA);
  const { zonas, leidas } = marcas;
  const [ajustes, setAjustes] = useState(leerAjustes);
  const [abierto, setAbierto] = useState<number | 'nuevas' | null>(null);
  const fallo = useRef(onFallo);
  fallo.current = onFallo;

  const anotaciones = contenido?.anotaciones;
  const leer = useCallback(
    async (): Promise<readonly MarcaCensura[]> =>
      anotaciones?.some((a) => a.tipo === 'Redact')
        ? (await fuente.censuraPendiente(clave || undefined)).marcas
        : [],
    [anotaciones, fuente, clave],
  );
  // Las que lleva el documento se leen cuando se va a censurar, y otra vez con cada versión.
  const enUso = contenido !== null && (conHerramienta || zonas.length > 0 || leidas !== null);
  useEffect(() => {
    if (!enUso) return undefined;
    let vale = true;
    leer().then(
      (ahora) => vale && setMarcas((m) => conLoLeido(m, ahora)),
      (e: unknown) => vale && fallo.current(e),
    );
    return () => {
      vale = false;
    };
  }, [enUso, leer]);

  const soltar = useCallback(() => setMarcas(NINGUNA), []);
  const reordenar = useCallback((orden: readonly number[]) => {
    setMarcas((m) => ({
      zonas: reordenarMarcas(m.zonas, orden),
      leidas: m.leidas ? reordenarMarcas(m.leidas, orden) : null,
    }));
    setAbierto((a) => (typeof a === 'number' ? null : a));
  }, []);

  const guardar = async () => {
    let suyas = marcas;
    if (leidas === null) {
      // Lo que se manda sustituye a lo que hay: sin saberlo, se borraría lo que marcó otro.
      try {
        suyas = conLoLeido(marcas, await leer());
      } catch (e) {
        return fallo.current(e);
      }
      setMarcas(suyas);
    }
    const datos = suyas.zonas.map(({ indice, pagina, rect, encima }) => ({
      ...(indice !== undefined && { indice }),
      pagina,
      rect,
      ...(encima && { encima }),
    }));
    await onAplicar({ op: 'guardar-censura', datos }, t('pdf.saved.redactMarks'));
  };

  const censurar = async () => {
    if (zonas.length === 0) return;
    const ok = await confirmarEnEditor({
      mensaje: t('pdf.redact.confirm'),
      confirmLabel: t('pdf.redact.apply'),
      tone: 'danger',
    });
    if (!ok) return;
    const datos = zonas.map(({ pagina, rect: [x1, y1, x2, y2], encima }) => ({
      pagina,
      x1,
      y1,
      x2,
      y2,
      ...(encima && { encima }),
    }));
    // Las marcas solo se sueltan si el servidor las aplicó: borrarlas tras un fallo obligaría a
    // volver a marcarlo todo sin haber conseguido nada.
    if (!(await onAplicar({ op: 'redactar', datos, sufijo: t('pdf.suffix.redacted') }, ''))) return;
    soltar();
    onHecha();
  };

  const cambiarAjustes = (a: typeof ajustes) => {
    setAjustes(a);
    guardarAjustes(a);
  };
  const vestir = (encima: EncimaDeCensura, estas: (i: number) => boolean) =>
    setMarcas((m) => ({
      ...m,
      zonas: m.zonas.map((z, i) => (estas(i) ? conAspecto(z, encima) : z)),
    }));
  const cerrar = () => setAbierto(null);
  const zona = typeof abierto === 'number' ? zonas[abierto] : undefined;
  const pagina = contenido?.paginas[zona?.pagina ?? -1];

  return {
    zonas,
    porGuardar: leidas === null ? zonas.length > 0 : !mismasMarcas(zonas, leidas),
    marcar: (nuevas) =>
      setMarcas((m) => ({
        ...m,
        zonas: anadirMarcas(
          m.zonas,
          nuevas.map((z) => conAspecto(z, ajustes.encima)),
        ),
      })),
    quitarTodas: () => setMarcas((m) => ({ ...m, zonas: [] })),
    reordenar,
    soltar,
    guardar,
    censurar,
    abrir: (cual) => setAbierto(cual ?? 'nuevas'),
    dialogo:
      abierto === 'nuevas' ? (
        <DialogoDeAspecto
          t={t}
          encima={ajustes.encima}
          codigos={ajustes.codigos}
          marcadas={zonas.length}
          onCodigos={(codigos) => cambiarAjustes({ ...ajustes, codigos })}
          onAplicar={(encima, todas) => {
            cambiarAjustes({ ...ajustes, encima });
            if (todas) vestir(encima, () => true);
            cerrar();
          }}
          onCerrar={cerrar}
        />
      ) : zona && pagina ? (
        <DialogoDeAspecto
          t={t}
          titulo={t('pdf.redact.zone', { n: String((abierto as number) + 1) })}
          zona={rectEnSVG(pagina, zona.rect)}
          encima={normal(zona.encima)}
          codigos={ajustes.codigos}
          onCodigos={(codigos) => cambiarAjustes({ ...ajustes, codigos })}
          onAplicar={(encima) => {
            vestir(encima, (i) => i === abierto);
            cerrar();
          }}
          onQuitar={() => {
            setMarcas((m) => ({ ...m, zonas: m.zonas.filter((z) => z !== zona) }));
            cerrar();
          }}
          onCerrar={cerrar}
        />
      ) : null,
  };
}

/* ---- La franja ------------------------------------------------------------------- */

export function FranjaDeCensura({
  t,
  censura,
  conHerramienta,
  trabajando,
}: {
  t: DocsT;
  censura: EnCensura;
  conHerramienta: boolean;
  trabajando: boolean;
}) {
  const { zonas, porGuardar } = censura;
  const cuantas = zonas.length;
  const aspecto = useRef<HTMLButtonElement>(null);
  // Con la última zona se va el botón que la ha quitado.
  const habia = useRef(cuantas);
  useEffect(() => {
    if (cuantas < habia.current && document.activeElement === document.body)
      aspecto.current?.focus({ preventScroll: true });
    habia.current = cuantas;
  }, [cuantas]);

  if (!conHerramienta && cuantas === 0 && !porGuardar) return null;
  const boton = (rotulo: string, hacer: () => void, resto?: JSX.IntrinsicElements['button']) => (
    <button type="button" class={`${LLANO} aria-disabled:opacity-40`} onClick={hacer} {...resto}>
      {rotulo}
    </button>
  );
  return (
    <div
      role="group"
      aria-label={t('pdf.tool.redact')}
      class="sytue-no-print bg-warning-bg text-warning-text flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-4 py-2 text-sm"
    >
      <span role="status" class="flex min-w-0 flex-1 basis-64 flex-col">
        <span>
          {cuantas > 0
            ? t('pdf.redact.pending', { count: cuantas })
            : t(porGuardar ? 'pdf.redact.removed' : 'pdf.redact.hint')}
        </span>
        {porGuardar && cuantas > 0 && (
          <span id="pdf-censura-guardar" class="text-xs">
            {t('pdf.redact.saveHint')}
          </span>
        )}
      </span>
      <span class="flex flex-wrap items-center gap-x-1.5 gap-y-1">
        {cuantas > 0 && boton(t('pdf.redact.clear'), censura.quitarTodas)}
        {boton(t('pdf.redact.aspect'), () => censura.abrir(), { ref: aspecto })}
        {porGuardar &&
          boton(
            t('pdf.redact.save'),
            () => {
              if (!trabajando) void censura.guardar();
            },
            {
              'aria-disabled': trabajando || undefined,
              ...(cuantas > 0 && { 'aria-describedby': 'pdf-censura-guardar' }),
            },
          )}
        {cuantas > 0 && (
          <button
            type="button"
            aria-disabled={trabajando || undefined}
            class="bg-danger-bg text-danger-text border-danger-text/30 sytue-focus-ring rounded-control border px-3 py-1 text-xs font-medium aria-disabled:opacity-40 pointer-coarse:min-h-[max(44px,2.75rem)]"
            onClick={() => {
              if (!trabajando) void censura.censurar();
            }}
          >
            {t('pdf.redact.apply')}
          </button>
        )}
      </span>
    </div>
  );
}

/* ---- Sobre la página --------------------------------------------------------------- */

/** Lo que alcanza un dedo alrededor de donde toca, en píxeles. */
const DEDO = 22;

/** La zona de esa página en un punto suyo; con el dedo, la más cercana. */
export function zonaEn(
  zonas: readonly MarcaCensura[],
  pagina: Pagina,
  [x, y]: readonly [number, number],
  margen: number,
): number {
  let [cual, cerca] = [-1, margen];
  zonas.forEach((z, i) => {
    if (z.pagina !== pagina.numero - 1) return;
    const c = rectEnSVG(pagina, z.rect);
    const lejos = Math.hypot(
      Math.max(c.x - x, 0, x - c.x - c.ancho),
      Math.max(c.y - y, 0, y - c.y - c.alto),
    );
    // Entre las que se pisan, la de encima.
    if (lejos <= cerca) [cual, cerca] = [i, lejos];
  });
  return cual;
}

export const margenDe = (puntero: string, zoom: number): number =>
  puntero === 'mouse' ? 0 : DEDO / zoom;

export function ZonasDeCensura({
  t,
  censura: { zonas, abrir },
  pagina,
  conRaton,
}: {
  t: DocsT;
  censura: EnCensura;
  pagina: Pagina;
  /** Con la herramienta de censurar no: se marca encima, y el toque lo mira la capa que dibuja. */
  conRaton: boolean;
}) {
  // Aisladas, para que lo que un dedo alcanza de una quede debajo de las demás.
  return (
    <div class="pointer-events-none absolute inset-0 isolate z-10">
      {zonas.map((z, i) => {
        if (z.pagina !== pagina.numero - 1) return null;
        const c = rectEnSVG(pagina, z.rect);
        const texto = z.encima?.texto;
        return (
          <button
            key={i}
            type="button"
            data-zona-de-censura
            aria-haspopup="dialog"
            aria-label={`${t('pdf.redact.zone', { n: String(i + 1) })}${texto ? `: ${texto}` : ''}`}
            onClick={() => abrir(i)}
            style={{
              left: `${(c.x / pagina.ancho) * 100}%`,
              top: `${(c.y / pagina.alto) * 100}%`,
              width: `${(c.ancho / pagina.ancho) * 100}%`,
              height: `${(c.alto / pagina.alto) * 100}%`,
            }}
            class={`sytue-focus-ring absolute cursor-pointer pointer-coarse:before:absolute pointer-coarse:before:top-1/2 pointer-coarse:before:left-1/2 pointer-coarse:before:z-[-1] pointer-coarse:before:h-full pointer-coarse:before:min-h-[44px] pointer-coarse:before:w-full pointer-coarse:before:min-w-[44px] pointer-coarse:before:-translate-x-1/2 pointer-coarse:before:-translate-y-1/2 pointer-coarse:before:content-[''] ${
              conRaton ? 'pointer-events-auto' : ''
            }`}
          >
            <ZonaCensurada encima={z.encima} ancho={c.ancho} alto={c.alto} pendiente />
          </button>
        );
      })}
    </div>
  );
}
