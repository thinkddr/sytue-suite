/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las otras fotos de una edición: elegirlas de la galería, subirlas, soltarlas o pegarlas en la
 * mesa, y el mando de la que lleva una capa. Al ponerla se copia lo que tiene hecho: editarla
 * después no cambia esta, y el mando ofrece ponerla al día.
 */
import type { JSX, RefObject } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { translate } from '@sytue/i18n';
import {
  Button,
  Icon,
  IconButton,
  Modal,
  Spinner,
  tecladoEnOtraSuperposicion,
  useUltimo,
} from '@sytue/ui';
import {
  SubidaFallida,
  type FotoDeOtra,
  type GaleriaDelEditor,
} from '../client/galeriaDelEditor.js';
import { esImagen } from '../client/subida.js';
import { capaNueva, type Mando } from '../editor/catalogo.js';
import { ajustada } from '../editor/marcoDeImagen.js';
import { estadoDeFoto, otraVez } from '../editor/nucleo.js';
import { conFoto, nombreDeFoto } from '../editor/otras.js';
import type { Punto } from '../editor/pincelada.js';
import { canonica, validaReceta, type Paso, type Receta } from '../editor/receta.js';
import { anyadida, conSuelta } from '../editor/sueltas.js';
import { transformacionDe } from '../editor/transformacion.js';
import type { T } from '../i18n/index.js';
import { textoDeFallo } from '../lib/fallo.js';
import { estiloDeTesela } from '../lib/filas.js';
import type { HistorialVivo } from './useHistorial.js';
import { RejillaParaElegir, useFotosParaElegir } from './RejillaParaElegir.js';
import { useImagenesPegadas } from './Subida.js';
import type { HerramientasVivas } from './useHerramientas.js';

/**
 * Para qué se elige: una capa nueva —clonando de ella no se ve nada hasta que se pinta—, o la
 * elegida, que cambia de foto.
 */
type Para = 'imagen' | 'aplicar' | 'clonar' | 'sustituir';

/** Lo que ocupa en la foto una recién puesta. */
const AL_PONERLA = 0.6;

const porQue = (locale: Locale, e: unknown): string =>
  e instanceof SubidaFallida ? e.message : textoDeFallo(locale, e);

const comoReceta = (pasos: readonly Paso[]): Receta => ({ version: 1, pasos: [...pasos] });

/** Lo que mide una con lo que tiene hecho; de la que no se sabe, un cuadrado. */
function medida(ancho: number, alto: number, edicion: readonly Paso[] = []): Punto {
  const { w, h } = transformacionDe(ancho || 1, alto || 1, comoReceta(edicion));
  return [w, h];
}

/** Lo que mide la de una capa, o `null` si aún no ha llegado. */
export function medidaDe({ foto, edicion }: Paso): Punto | null {
  const estado = foto ? estadoDeFoto(foto) : undefined;
  return typeof estado === 'object' ? medida(...estado, edicion) : null;
}

export function useOtrasFotos({
  t,
  locale,
  h,
  m,
  galeria,
  caja,
  alAvisar,
  alPoner,
}: {
  t: T;
  locale: Locale;
  h: HistorialVivo;
  m: HerramientasVivas;
  galeria: GaleriaDelEditor;
  /** Algo que está en la mesa: lo pegado en otro diálogo no es para ella. */
  caja: RefObject<HTMLElement | null>;
  alAvisar: (mensaje: string) => void;
  /** Hay una capa nueva: que se vean sus mandos. */
  alPoner: () => void;
}) {
  const [para, setPara] = useState<Para | null>(null);
  // Mientras se pregunta por ella se sigue pudiendo editar.
  const ahora = useUltimo({ h, m });

  const poner = async (id: string, como: Para): Promise<void> => {
    const { capa: antes } = ahora.current.m;
    const [hay, anterior] = await Promise.all([
      galeria.una(id),
      // Con el nombre de la que sale, la capa pasa a llamarse como la que entra.
      como === 'sustituir' && antes?.foto && antes.nombre ? galeria.una(antes.foto) : null,
    ]);
    const { h: hist, m: mesa } = ahora.current;
    const { capa, elegida, tx } = mesa;
    if (!hay) {
      alAvisar(t('editor.photoMissing'));
      return;
    }
    if (!tx || (como === 'sustituir' && (elegida === null || !capa))) return;
    const { foto, edicion } = hay;
    const nombre = nombreDeFoto(foto.nombre);
    let nueva: Paso;
    if (como === 'sustituir') {
      const suNombre = anterior && nombreDeFoto(anterior.foto.nombre) === capa!.nombre;
      nueva = { ...capa!, ...(suNombre && nombre ? { nombre } : {}) };
    } else {
      nueva = capaNueva(como === 'clonar' ? 'imagen' : como, nombre ? { nombre } : {});
      if (como !== 'aplicar') {
        const suya = medida(foto.ancho, foto.alto, edicion);
        const parte = como === 'clonar' ? 1 : AL_PONERLA;
        nueva.params = ajustada(nueva.params!, [tx.w, tx.h], suya, parte);
      }
      if (como === 'clonar') nueva.mascara = { tipo: 'pincel', trazos: [] };
    }
    const con = (e: readonly Paso[]) => conFoto(nueva, id, e);
    const cabe = (e: readonly Paso[]) =>
      validaReceta(
        como === 'sustituir'
          ? conSuelta(hist.receta, elegida!, () => con(e))
          : anyadida(hist.receta, con(e), elegida),
      ) === null;
    const suya = [edicion, []].find(cabe);
    if (!suya) {
      alAvisar(t('editor.photoTooMany'));
      return;
    }
    alAvisar(suya === edicion ? '' : t('editor.photoPlain'));
    if (como === 'sustituir') mesa.conCapa(() => con(suya));
    else {
      mesa.usar(como === 'clonar' ? 'pincel' : 'mover', true);
      mesa.estrenar(con(suya));
      alPoner();
    }
  };

  const subir = async (ficheros: readonly File[]) => {
    let hechas = 0;
    try {
      for (const f of ficheros) {
        alAvisar(t('gallery.uploading', { done: hechas, total: ficheros.length }));
        const { id } = await galeria.subir(f);
        await poner(id, 'imagen');
        hechas += 1;
      }
    } catch (e) {
      alAvisar(porQue(locale, e));
    }
  };
  useImagenesPegadas(
    t,
    () =>
      ahora.current.m.fuente === null ||
      tecladoEnOtraSuperposicion(caja.current?.closest<HTMLElement>('[role="dialog"]') ?? null),
    (f) => void subir(f),
  );

  return {
    /** Abre la galería para elegir una. */
    elegir: setPara,
    /** Copia otra vez lo que tiene hecho la que lleva la capa elegida. */
    alDia: (id: string) =>
      void poner(id, 'sustituir').catch((e: unknown) => alAvisar(porQue(locale, e))),
    /** Soltar imágenes en la mesa las sube a la galería y las pone. */
    zona: {
      onDragOver: (e: DragEvent) => e.preventDefault(),
      onDrop: (e: DragEvent) => {
        e.preventDefault();
        const imagenes = Array.from(e.dataTransfer?.files ?? []).filter(esImagen);
        if (imagenes.length > 0 && ahora.current.m.fuente) void subir(imagenes);
      },
    },
    dialogo: para ? (
      <ElegirFoto
        t={t}
        locale={locale}
        galeria={galeria}
        alElegir={(id) => poner(id, para).then(() => setPara(null))}
        alCerrar={() => setPara(null)}
      />
    ) : null,
  };
}
export type OtrasFotosVivas = ReturnType<typeof useOtrasFotos>;

function ElegirFoto({
  t,
  locale,
  galeria,
  alElegir,
  alCerrar,
}: {
  t: T;
  locale: Locale;
  galeria: GaleriaDelEditor;
  alElegir: (id: string) => Promise<void>;
  alCerrar: () => void;
}): JSX.Element {
  const de = useFotosParaElegir<FotoDeOtra>(locale, galeria.buscar);
  // La que se está poniendo, o que se está subiendo una.
  const [ocupada, setOcupada] = useState<string | null>(null);
  const con = async (cual: string, como: () => Promise<void>) => {
    if (ocupada !== null) return;
    setOcupada(cual);
    de.setError(null);
    try {
      await como();
    } catch (e) {
      de.setError({ texto: porQue(locale, e) });
      setOcupada(null);
    }
  };
  return (
    <Modal
      open
      onClose={alCerrar}
      title={t('editor.photoPick')}
      size="lg"
      footer={
        <Button
          variant="secondary"
          leadingIcon={<Icon name="upload" size={16} />}
          loading={ocupada === ''}
          disabled={ocupada !== null}
          onClick={() => {
            const campo = document.createElement('input');
            campo.type = 'file';
            campo.accept = 'image/*';
            campo.onchange = () => {
              const f = campo.files?.[0];
              if (f) void con('', async () => alElegir((await galeria.subir(f)).id));
            };
            campo.click();
          }}
        >
          {t('editor.photoUpload')}
        </Button>
      }
    >
      <RejillaParaElegir t={t} locale={locale} de={de} ocupada={ocupada !== null}>
        {(f) => (
          <li
            key={f.id}
            style={estiloDeTesela({ width: f.ancho, height: f.alto })}
            class="bg-bg-subtle relative rounded-sm"
          >
            <button
              type="button"
              data-foto-tesela={f.id}
              title={f.nombre}
              aria-label={t('gallery.selectTile', { name: f.nombre })}
              aria-disabled={ocupada === null ? undefined : 'true'}
              onClick={() => void con(f.id, () => alElegir(f.id))}
              class="sytue-focus-ring-inset block h-full w-full overflow-hidden rounded-sm"
            >
              <Miniatura url={galeria.miniatura(f.id)} />
            </button>
            {ocupada === f.id ? (
              <span class="bg-bg/60 pointer-events-none absolute inset-0 flex items-center justify-center">
                <Spinner />
              </span>
            ) : null}
          </li>
        )}
      </RejillaParaElegir>
    </Modal>
  );
}

/** Mientras se descifra o si ya no está, un icono en su sitio. */
function Miniatura({ url }: { url: string | undefined }): JSX.Element {
  const [rota, setRota] = useState<string | null>(null);
  return url && url !== rota ? (
    <img
      src={url}
      alt=""
      loading="lazy"
      decoding="async"
      class="h-full w-full object-cover"
      onError={() => setRota(url)}
    />
  ) : (
    <span class="text-text-muted flex h-full w-full items-center justify-center">
      <Icon name="image" size={18} />
    </span>
  );
}

/** La foto que lleva una capa: cuál es, cambiarla y si se ha editado desde que se puso. */
export function MandoDeFoto({
  t,
  locale,
  m,
  capa,
  mando,
  galeria,
  otras,
}: {
  t: T;
  locale: Locale;
  m: HerramientasVivas;
  capa: Paso;
  mando: Mando & { que: 'foto' };
  galeria: GaleriaDelEditor;
  otras: OtrasFotosVivas;
}): JSX.Element {
  const { foto, edicion = [] } = capa;
  const [suya, setSuya] = useState<{
    id: string;
    hay: Awaited<ReturnType<GaleriaDelEditor['una']>>;
  } | null>(null);
  useEffect(() => {
    if (!foto) return;
    let vivo = true;
    // Si no contesta, lo que falta es su nombre: la foto la pide el núcleo.
    galeria.una(foto).then(
      (hay) => vivo && setSuya({ id: foto, hay }),
      () => undefined,
    );
    return () => {
      vivo = false;
    };
  }, [foto, galeria]);

  const hay = suya?.id === foto ? suya?.hay : undefined;
  const estado = foto ? estadoDeFoto(foto) : undefined;
  const mide = medidaDe(capa);
  const enTodo = (llena: boolean) => {
    if (!mide || !m.tx) return;
    const { w, h } = m.tx;
    m.conCapa((p) => ({ ...p, params: ajustada(p.params!, [w, h], mide, 1, llena) }));
  };
  const nombre = hay?.foto.nombre ?? capa.nombre ?? t('editor.photo');
  const deAntes =
    hay && canonica(comoReceta(hay.edicion)) !== canonica(comoReceta(edicion)) ? hay : null;
  return (
    <div role="group" aria-label={t('editor.photo')} class="flex flex-col gap-2 text-sm">
      <div class="flex items-center gap-2">
        {foto ? (
          <>
            <span class="bg-bg-subtle size-10 shrink-0 overflow-hidden rounded-sm">
              <Miniatura key={foto} url={galeria.miniatura(foto)} />
            </span>
            <span class="min-w-0 flex-1 truncate" title={nombre}>
              {nombre}
            </span>
          </>
        ) : (
          <span class="text-text-muted min-w-0 flex-1">{t('editor.photoNone')}</span>
        )}
        <Button variant="secondary" size="sm" onClick={() => otras.elegir('sustituir')}>
          {t(foto ? 'editor.photoReplace' : 'editor.photoPick')}
        </Button>
        {foto && mando.opcional ? (
          <IconButton
            label={t('editor.removeNamed', { name: nombre })}
            size="sm"
            onClick={() => m.conCapa((p) => conFoto(p, null))}
          >
            <Icon name="close" size={16} />
          </IconButton>
        ) : null}
      </div>
      <div
        role="status"
        class="text-text-muted flex flex-wrap items-center gap-2 text-xs empty:hidden"
      >
        {estado === 'falta' || hay === null ? (
          t('editor.photoMissing')
        ) : foto && estado === 'falla' ? (
          <>
            {t('editor.photoFailed')}
            <Button variant="ghost" size="sm" onClick={() => otraVez(foto)}>
              {translate(locale, 'action.retry')}
            </Button>
          </>
        ) : foto && deAntes ? (
          <>
            {t('editor.photoStale')}
            <Button variant="ghost" size="sm" onClick={() => otras.alDia(foto)}>
              {t('editor.photoRefresh')}
            </Button>
          </>
        ) : null}
      </div>
      {capa.tipo === 'imagen' ? (
        <div class="flex gap-1" role="group" aria-label={t('editor.fit')}>
          {[true, false].map((llena) => (
            <Button
              key={String(llena)}
              variant="secondary"
              size="sm"
              class="flex-1"
              disabled={!mide}
              onClick={() => enTodo(llena)}
            >
              {t(llena ? 'editor.fitFill' : 'editor.fitWhole')}
            </Button>
          ))}
        </div>
      ) : null}
    </div>
  );
}
