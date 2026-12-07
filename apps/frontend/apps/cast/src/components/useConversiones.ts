/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * useConversiones — las conversiones de un vídeo mientras alguien las mira: el menú
 * «Descargar» de Ver y la sección «Conversiones» de Gestionar. Pide la lista al
 * abrirse, la vuelve a pedir cada 4 s mientras haya alguna en cola o en marcha (y
 * nadie la pide con la pestaña de fondo: `useSondeo`), y convierte y borra.
 *
 * UNA LECTURA QUE LLEGA TARDE NO PISA UNA ESCRITURA. Pedir una conversión la pinta
 * ya «Convirtiendo…»; un sondeo que salió antes de pedirla y vuelve después traería
 * la lista sin ella y apagaría el sondeo. Cada escritura sube `version`, y la
 * lectura que salió con otra se tira.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { formatBytes, useSondeo, useToast } from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import type { T } from '../i18n/index.js';
import {
  borrarConversion,
  conversiones as pedirConversiones,
  convertir as pedirConversion,
} from '../client/castApi.js';
import {
  avisoDeFallo,
  cambios,
  conItem,
  enCurso,
  motivoDeConversion,
  noSeOfrece,
  sinItem,
  textoDeEstado,
} from '../lib/conversiones.js';
import type { Conversiones, FormatoDeSalida } from '../lib/tipos.js';
import { useEnLinea } from './Estados.js';

/** Cada cuánto se vuelve a preguntar mientras hay alguna en marcha. */
export const CADENCIA_MS = 4_000;

export interface EstadoDeConversiones {
  datos: Conversiones | null;
  /** `oculto`: no se ofrece (sin permiso, no listo, bóveda); `error`: se puede reintentar. */
  fallo: 'oculto' | 'error' | null;
  /** Lo último que ha cambiado, para la región viva. */
  anuncio: string;
  /** Los formatos con una petición en vuelo. */
  ocupados: ReadonlySet<string>;
  cargar: () => void;
  convertir: (f: FormatoDeSalida) => Promise<boolean>;
  borrar: (formato: string) => Promise<boolean>;
}

const nombreDe = (c: Conversiones, formato: string): string =>
  c.formats.find((f) => f.format === formato)?.name ?? formato.toUpperCase();

export function useConversiones(
  t: T,
  locale: Locale,
  videoId: string,
  activo: boolean,
): EstadoDeConversiones {
  const toast = useToast();
  const enLinea = useEnLinea();
  const [datos, setDatos] = useState<Conversiones | null>(null);
  const [fallo, setFallo] = useState<'oculto' | 'error' | null>(null);
  const [anuncio, setAnuncio] = useState('');
  const [ocupados, setOcupados] = useState<ReadonlySet<string>>(new Set());
  const version = useRef(0);
  // Lo último leído, para comparar con lo que trae el sondeo sin depender del render.
  const ultimo = useRef<Conversiones | null>(null);
  useEffect(() => {
    ultimo.current = datos;
  }, [datos]);

  const cargar = (): void => {
    const v = version.current;
    pedirConversiones(videoId)
      .then((c) => {
        if (v !== version.current) return;
        const antes = ultimo.current;
        const cambiadas = antes ? cambios(antes.items, c.items) : [];
        if (cambiadas.length)
          setAnuncio(
            cambiadas.map((i) => `${nombreDe(c, i.format)}: ${textoDeEstado(t, i)}`).join('. '),
          );
        ultimo.current = c;
        setDatos(c);
        setFallo(null);
      })
      .catch((e: unknown) => {
        if (v !== version.current) return;
        // Un sondeo que falla con la lista ya pintada no la quita: el siguiente lo arregla.
        if (ultimo.current && !noSeOfrece(e)) return;
        setFallo(noSeOfrece(e) ? 'oculto' : 'error');
      });
  };

  useEffect(() => {
    if (!activo) return;
    setAnuncio('');
    cargar();
    // Al abrirse (otra vez) y al cambiar de vídeo; no en cada render.
    // oxlint-disable-next-line react-hooks/exhaustive-deps
  }, [activo, videoId]);

  useSondeo(cargar, CADENCIA_MS, activo && enLinea && enCurso(datos));

  const marcar = (formato: string, si: boolean): void =>
    setOcupados((s) => {
      const n = new Set(s);
      if (si) n.add(formato);
      else n.delete(formato);
      return n;
    });

  const convertir = async (f: FormatoDeSalida): Promise<boolean> => {
    const previo = ultimo.current?.items.find((i) => i.format === f.format) ?? null;
    version.current++;
    marcar(f.format, true);
    // Se pinta ya «Convirtiendo…»: el servicio contesta en seguida, pero el botón no
    // debe poder pulsarse dos veces.
    setDatos(
      (d) =>
        d &&
        conItem(d, {
          format: f.format,
          status: 'pending',
          bytes: 0,
          failure: '',
          updated_at: new Date().toISOString(),
        }),
    );
    setAnuncio(`${f.name}: ${t('convert.converting')}`);
    try {
      const item = await pedirConversion(videoId, f.format);
      version.current++;
      setDatos((d) => d && conItem(d, item));
      return true;
    } catch (e) {
      version.current++;
      const motivo = motivoDeConversion(e);
      setDatos((d) => {
        if (!d) return d;
        const vuelta = previo ? conItem(d, previo) : sinItem(d, f.format);
        return motivo === 'sinSonido' ? { ...vuelta, has_audio: false } : vuelta;
      });
      if (motivo === 'boveda') setFallo('oculto');
      setAnuncio('');
      toast.notify({ tone: 'danger', ...avisoDeFallo(t, e, (n) => formatBytes(locale, n)) });
      return false;
    } finally {
      marcar(f.format, false);
    }
  };

  const borrar = async (formato: string): Promise<boolean> => {
    version.current++;
    marcar(formato, true);
    try {
      await borrarConversion(videoId, formato);
      version.current++;
      setDatos((d) => d && sinItem(d, formato));
      toast.notify({ tone: 'success', title: t('convert.deleted') });
      return true;
    } catch {
      // 409 si justo se ha puesto en marcha: la lista dice cómo va.
      version.current++;
      toast.notify({ tone: 'danger', title: t('manage.saveError') });
      cargar();
      return false;
    } finally {
      marcar(formato, false);
    }
  };

  return { datos, fallo, anuncio, ocupados, cargar, convertir, borrar };
}
