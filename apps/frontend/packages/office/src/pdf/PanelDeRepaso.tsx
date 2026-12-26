/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El panel «Repasar el texto reconocido»: de una palabra dudosa a la siguiente, con el trozo de
 * la página donde está y un campo para decir lo que pone. Lo que se dice se guarda junto, tras
 * un respiro o al salir: guardar es volver a subir el escaneo entero, y deja una versión.
 */
import { Button, cx, Icon, IconButton, Spinner, useUltimo } from '@sytue/ui';
import { useEffect, useId, useMemo, useRef, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import { api, ErrorPDF, type Contenido } from './api';
import type { Zona } from './censurarBusqueda';
import { mensajeDeError } from './errores';
import { svgComoURL } from './imagenes';
import {
  alReleer,
  alrededorDe,
  correcciones,
  decir,
  palabrasDe,
  siguienteSinMirar,
  sinGuardar,
  sinMirar,
  yaGuardadas,
  type Palabra,
} from './repaso';
import { useNombreDePagina } from './rotulos';
import { TrozoDePagina } from './TrozoDePagina';

type T = ReturnType<typeof docsT>;

export interface RepasoEnPantalla {
  /** Guarda y da el documento como queda, o `null`. Si es que no a perder las firmas, sin fallo. */
  aplicar: (
    cuerpo: Record<string, unknown>,
    mensaje: string,
    alFallar: (e: unknown) => void,
  ) => Promise<Contenido | null>;
  /** Con el panel puesto, cómo se guarda lo dicho antes de hacer otra cosa. */
  guardar: { current: (() => Promise<boolean>) | null };
  onPendiente: (hay: boolean) => void;
  onDibujar: (pagina: number) => void;
  /** Enseña la palabra en su página. */
  onVer: (pagina: number, rect: Zona) => void;
}

interface Props extends RepasoEnPantalla {
  path: string;
  clave: string;
  contenido: Contenido;
  svgs: Record<number, string>;
  paginaActual: number;
  respiro?: number;
  t: T;
}

/** Sin decir nada en este rato, se guarda lo dicho. */
const RESPIRO = 8000;
/** Lo que admite el motor de una vez. */
const DE_UNA_VEZ = 5000;
/** Lo ancho por lo alto del trozo que se enseña. */
const FORMA = 2.4;

interface Estado {
  lista: readonly Palabra[];
  /** La que se mira; ninguna, si no queda. */
  elegida: string | null;
  siguiente: number;
  leyendo: boolean;
  fallo: string;
}

function useRepaso({
  path,
  clave,
  contenido,
  aplicar,
  guardar,
  onPendiente,
  paginaActual,
  respiro = RESPIRO,
  t,
}: Props) {
  const [estado, setEstado] = useState<Estado>({
    lista: [],
    elegida: null,
    siguiente: -1,
    leyendo: true,
    fallo: '',
  });
  const ahora = useRef(estado);
  const poner = (mas: Partial<Estado>) => {
    ahora.current = { ...ahora.current, ...mas };
    setEstado(ahora.current);
  };
  /** Lo tecleado en el campo y todavía sin decir. */
  const [escrito, setEscrito] = useState<{ id: string; texto: string } | null>(null);
  const tecleado = useUltimo(escrito);

  const cual = (id: string | null) => ahora.current.lista.findIndex((p) => p.id === id);
  const lectura = useRef(0);
  /** Lee las dudosas de todo el documento, o las que no cupieron, de esa página en adelante. */
  const leer = async (desde = 0): Promise<void> => {
    const esta = ++lectura.current;
    poner({ leyendo: true, fallo: '' });
    try {
      const paginas = desde > 0 ? `${desde + 1}-${contenido.total}` : '';
      const leido = await api.repasar(path, paginas, clave || undefined);
      if (esta !== lectura.current) return;
      const { lista: antes, elegida } = ahora.current;
      const nuevas = palabrasDe(leido);
      const lista = desde > 0 ? [...antes, ...nuevas] : alReleer(antes, nuevas);
      const era = antes.find((p) => p.id === elegida);
      const misma =
        era &&
        lista.find(
          (p) => sinMirar(p) && p.rect.join() === era.rect.join() && p.pagina === era.pagina,
        );
      const pagina = era?.pagina ?? (desde || paginaActual - 1);
      const cerca = lista.findIndex((p) => p.pagina >= pagina);
      poner({
        lista,
        siguiente: leido.siguiente,
        elegida: (misma ?? siguienteSinMirar(lista, cerca))?.id ?? null,
        leyendo: false,
      });
    } catch (e) {
      if (esta === lectura.current)
        poner({ leyendo: false, fallo: mensajeDeError(e, t, 'pdf.error.open') });
    }
  };

  const decirDe = (p: Palabra, dicho: string) =>
    poner({ lista: ahora.current.lista.map((x) => (x.id === p.id ? decir(x, dicho) : x)) });
  /** Lo tecleado en la que se deja, sin haber dicho nada, también vale. */
  const recoger = () => {
    const x = tecleado.current;
    const p = x && ahora.current.lista.find((y) => y.id === x.id);
    const texto = x?.texto.trim();
    if (p && texto && texto !== (p.dicho || p.texto)) decirDe(p, texto);
    if (x) setEscrito(null);
  };

  const visto = useRef<Contenido | null>(null);
  const cola = useRef<Promise<unknown>>(Promise.resolve());
  const enCola = <R,>(hacer: () => Promise<R>): Promise<R> => {
    const este = cola.current.then(hacer);
    cola.current = este.catch(() => undefined);
    return este;
  };
  const mandar = async (): Promise<boolean> => {
    const cambios = correcciones(ahora.current.lista).slice(0, DE_UNA_VEZ);
    if (cambios.length === 0) return true;
    let fallo: { e: unknown } | undefined;
    const queda = await aplicar(
      { op: 'corregir-texto', datos: cambios },
      t('pdf.ocr.review.saved'),
      (e) => {
        fallo = { e };
      },
    );
    if (queda) {
      visto.current = queda;
      const i = cual(ahora.current.elegida);
      const lista = yaGuardadas(ahora.current.lista, cambios);
      const sigue = lista.some((p) => p.id === ahora.current.elegida);
      poner({
        lista,
        ...(sigue ? {} : { elegida: siguienteSinMirar(lista, i)?.id ?? null }),
      });
    } else if (!fallo) {
      // Ha dicho que no a perder las firmas: se queda lo del documento.
      poner({
        lista: ahora.current.lista.map((p) => (sinGuardar(p) ? { ...p, dicho: undefined } : p)),
      });
    } else if (fallo.e instanceof ErrorPDF && fallo.e.codigo === 'pdf_ocr_changed') await leer();
    return queda !== null;
  };

  const ultimo = useUltimo({ leer, mandar, recoger, onPendiente });
  // El documento es otro, si no lo ha dejado así lo que se acaba de guardar.
  useEffect(() => {
    void enCola(async () => {
      if (visto.current === contenido) return;
      visto.current = contenido;
      await ultimo.current.leer();
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- solo cuando cambia el documento
  }, [contenido]);

  const { lista, siguiente, leyendo, fallo, elegida } = estado;
  const porMirar = lista.filter(sinMirar).length;
  const porGuardar = lista.some(sinGuardar);
  useEffect(() => {
    if (!porGuardar) return;
    const reloj = setTimeout(
      () => void enCola(() => ultimo.current.mandar()),
      porMirar === 0 ? 0 : respiro,
    );
    return () => clearTimeout(reloj);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- cada vez que se dice algo
  }, [lista]);
  useEffect(() => {
    if (!leyendo && !fallo && porMirar === 0 && siguiente >= 0) void ultimo.current.leer(siguiente);
  }, [leyendo, fallo, porMirar, siguiente, ultimo]);

  const avisar = (hay: boolean) => ultimo.current.onPendiente(hay);
  useEffect(() => {
    const todo = () => {
      ultimo.current.recoger();
      return enCola(() => ultimo.current.mandar());
    };
    guardar.current = todo;
    return () => {
      guardar.current = null;
      void todo();
      avisar(false);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al ponerlo y al quitarlo
  }, []);

  const palabra = lista.find((p) => p.id === elegida);
  const dice = palabra?.dicho ?? palabra?.texto ?? '';
  const texto = escrito && escrito.id === elegida ? escrito.texto : dice;
  const pendiente = porGuardar || texto !== dice;
  useEffect(() => ultimo.current.onPendiente(pendiente), [pendiente, ultimo]);
  return {
    ...estado,
    palabra,
    porMirar,
    texto,
    escribir: (texto: string) => elegida !== null && setEscrito({ id: elegida, texto }),
    releer: () => void enCola(() => leer()),
    /** Lo que pone la palabra, y a la siguiente. */
    decir: (dicho: string) => {
      if (!palabra) return;
      setEscrito(null);
      decirDe(palabra, dicho);
      poner({ elegida: siguienteSinMirar(ahora.current.lista, cual(elegida) + 1)?.id ?? null });
    },
    /** Las que quedan de su página están bien. */
    darPorBuena: () => {
      if (!palabra) return;
      recoger();
      const { lista: todas } = ahora.current;
      const buenas = todas.map((p) =>
        p.pagina === palabra.pagina && sinMirar(p) ? decir(p, p.texto) : p,
      );
      poner({ lista: buenas, elegida: siguienteSinMirar(buenas, cual(elegida))?.id ?? null });
    },
    /** La de antes o la de después, se haya mirado o no. */
    hay: (paso: -1 | 1) =>
      elegida === null ? paso < 0 && lista.length > 0 : lista[cual(elegida) + paso] !== undefined,
    ir: (paso: -1 | 1) => {
      recoger();
      const a = lista[elegida === null ? lista.length - 1 : cual(elegida) + paso];
      if (a) poner({ elegida: a.id });
    },
  };
}

export function PanelDeRepaso(p: Props) {
  const { t, contenido, svgs, onVer } = p;
  const r = useRepaso(p);
  const { palabra } = r;
  const nombre = useNombreDePagina();
  const id = useId();
  const panel = useRef<HTMLDivElement>(null);
  const campo = useRef<HTMLInputElement>(null);

  const pagina = palabra && contenido.paginas[palabra.pagina];
  const siguiente = siguienteSinMirar(r.lista, r.lista.findIndex((x) => x.id === r.elegida) + 1);
  const svg = pagina && svgs[pagina.numero];
  // Al guardar se vuelve a dibujar la página, que en lo que se ve es la misma.
  const ultima = useRef<{ numero: number; url: string } | null>(null);
  const dibujo = useMemo(() => {
    if (pagina && svg) ultima.current = { numero: pagina.numero, url: svgComoURL(svg) };
    return ultima.current?.numero === pagina?.numero ? ultima.current?.url : undefined;
  }, [pagina, svg]);
  const pedir = useUltimo(p.onDibujar);
  const faltan = [pagina?.numero, siguiente && siguiente.pagina + 1]
    .filter((n) => n !== undefined && svgs[n] === undefined)
    .join();
  useEffect(() => {
    if (faltan) for (const n of faltan.split(',')) pedir.current(Number(n));
  }, [faltan, pedir]);

  // Con otra palabra, lo escrito encima la sustituye; y al acabar, el teclado sigue aquí.
  const hayPalabra = palabra !== undefined;
  useEffect(() => {
    const el = document.activeElement;
    if (el === campo.current) campo.current?.select();
    else if (!hayPalabra && el === document.body && r.lista.length > 0) panel.current?.focus();
    // eslint-disable-next-line react-hooks/exhaustive-deps -- al cambiar de palabra
  }, [r.elegida, hayPalabra]);
  // Al abrirlo se empieza a escribir. Con el dedo no: el teclado taparía lo que se mira.
  const empezado = useRef(false);
  useEffect(() => {
    if (!hayPalabra || empezado.current) return;
    empezado.current = true;
    const conTeclado = window.matchMedia('(pointer: fine)').matches;
    (conTeclado ? campo : panel).current?.focus();
  }, [hayPalabra]);

  const limpio = r.texto.trim();
  const trozo = palabra && pagina && alrededorDe(pagina, palabra.rect, FORMA);
  const quedan = `${r.porMirar}${r.siguiente >= 0 ? '+' : ''}`;
  return (
    <div
      ref={panel}
      tabIndex={-1}
      class="flex flex-col gap-3 outline-none"
      aria-label={t('pdf.ocr.review')}
      role="group"
      aria-busy={r.leyendo}
    >
      {r.fallo !== '' ? (
        <div role="alert" class="text-danger-text flex flex-col items-start gap-2 text-xs">
          {r.fallo}
          <Button size="xs" variant="secondary" onClick={r.releer}>
            {t('pdf.retry')}
          </Button>
        </div>
      ) : (
        <p role="status" class="text-text flex items-center gap-2 text-xs">
          {r.leyendo && <Spinner size={14} />}
          {palabra
            ? `${t('pdf.page.n', { n: nombre(palabra.pagina + 1) })} · ${t('pdf.ocr.review.left', { n: quedan })}`
            : t(r.leyendo ? 'pdf.ai.working' : 'pdf.ocr.review.none')}
        </p>
      )}
      {palabra && pagina && trozo && (
        <form
          class="flex flex-col gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            if (limpio !== '') r.decir(limpio);
          }}
        >
          <button
            type="button"
            title={t('pdf.view.reflow.onPage')}
            aria-label={t('pdf.view.reflow.onPage')}
            onClick={() => onVer(pagina.numero, palabra.rect)}
            class="sytue-focus-ring border-border relative block w-full cursor-zoom-in overflow-hidden rounded border bg-white"
            style={{ aspectRatio: String(FORMA) }}
          >
            {dibujo && <TrozoDePagina pagina={pagina} zona={trozo.zona} dibujo={dibujo} />}
            <span
              class="border-accent absolute rounded-[2px] border-2"
              style={{
                left: `calc(${((trozo.palabra.x - trozo.zona.x) / trozo.zona.ancho) * 100}% - 4px)`,
                top: `calc(${((trozo.palabra.y - trozo.zona.y) / trozo.zona.alto) * 100}% - 4px)`,
                width: `calc(${(trozo.palabra.ancho / trozo.zona.ancho) * 100}% + 8px)`,
                height: `calc(${(trozo.palabra.alto / trozo.zona.alto) * 100}% + 8px)`,
              }}
            />
          </button>
          <div>
            <label for={id} class="text-text-muted text-xs">
              {t('pdf.ocr.review.word')}
            </label>
            <input
              ref={campo}
              id={id}
              type="text"
              autoComplete="off"
              autocapitalize="off"
              spellcheck={false}
              maxLength={200}
              value={r.texto}
              onInput={(e) => r.escribir(e.currentTarget.value)}
              onKeyDown={(e) => {
                const paso = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0;
                if (paso === 0) return;
                e.preventDefault();
                if (r.hay(paso)) r.ir(paso);
              }}
              class="border-border bg-surface text-text sytue-focus-ring w-full rounded border px-2 py-1.5 text-sm pointer-coarse:min-h-[max(44px,2.75rem)]"
            />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <Button size="xs" type="submit" disabled={limpio === ''}>
              {t(limpio === palabra.texto ? 'pdf.ocr.review.right' : 'pdf.dialog.capas.change')}
            </Button>
            <Button
              size="xs"
              variant="secondary"
              aria-pressed={palabra.dicho === ''}
              class={cx(palabra.dicho === '' && 'bg-selected')}
              onClick={() => r.decir('')}
            >
              {t('pdf.ocr.review.notText')}
            </Button>
            <Button
              size="xs"
              variant="secondary"
              class="col-span-2 min-w-0"
              onClick={r.darPorBuena}
            >
              {t('pdf.ocr.review.page')}
            </Button>
          </div>
        </form>
      )}
      {r.lista.length > 0 && (
        <div class="flex justify-center gap-2">
          <IconButton
            size="sm"
            label={t('nav.previous')}
            disabled={!r.hay(-1)}
            onClick={() => r.ir(-1)}
          >
            <Icon name="chevronLeft" size={14} />
          </IconButton>
          <IconButton
            size="sm"
            label={t('nav.nextItem')}
            disabled={!r.hay(1)}
            onClick={() => r.ir(1)}
          >
            <Icon name="chevronRight" size={14} />
          </IconButton>
        </div>
      )}
      <p class="text-text-muted text-xs">{t('pdf.ocr.review.help')}</p>
    </div>
  );
}
