/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Abrir un PDF que está en el ORDENADOR.
 *
 * El visor solo sabía trabajar con un documento ya guardado en Drive, así que
 * para mirar un fichero recién descargado había que subirlo a mano primero y
 * luego buscarlo. En iLovePDF se arrastra y ya está, y es lo que espera
 * cualquiera que llegue aquí con un fichero en el escritorio.
 *
 * También es lo que hace utilizable la app de escritorio: dentro de la webview
 * de Wails, un `<input type="file">` abre el diálogo de ficheros del SISTEMA, así
 * que el menú «Archivo → Abrir…» solo tiene que pulsar este botón.
 */
import { useEffect, useRef, useState } from 'preact/hooks';
import { enCampoDeTexto, haySuperposicionAbierta } from '@sytue/ui';
import type { ConsumerPrivateDrive } from '@sytue/offline/vault/drive';
import { docsT } from '../i18n';
import { abrirRepositorioCifrado } from '../editor/state/driveCifrado';
import type { AbrirDrive, CrearMotor } from './EstudioBoveda';
import {
  guardarCopiadoEnBoveda,
  subirPdfABoveda,
  tieneCabeceraPdf,
} from './dispositivo/editarEnBoveda';
import { MAX_PDF_LOCAL } from './dispositivo/firmarEnBoveda';
import { motorDelNavegador } from './dispositivo/motorPdf';
import {
  enElPortapapeles,
  enLoPegado,
  falloDeLoCopiado,
  guardarLoCopiado,
  nadaCopiado,
  type Copiado,
} from './portapapeles';
// Alias: en este fichero `r` ya nombra la respuesta de cada fetch.
import { r as ruta } from '../lib/rutas';
import type { Locale } from '@sytue/i18n';

/** Datos para abrir, escanear y pegar directamente en la bóveda sin pasar por el servidor. */
export interface BovedaAlAbrir {
  actor: string;
  tenant?: string | undefined;
  abrirDrive?: AbrirDrive | undefined;
  crearMotor?: CrearMotor | undefined;
}

export function AbrirPdf({
  locale,
  embebido = false,
  boveda,
  onAbrirRuta,
}: {
  locale: Locale;
  embebido?: boolean;
  boveda?: BovedaAlAbrir | undefined;
  /** Sustituible en pruebas para comprobar el destino sin navegar. */
  onAbrirRuta?: ((url: string) => void) | undefined;
}) {
  const t = docsT(locale);
  const entrada = useRef<HTMLInputElement>(null);
  const camara = useRef<HTMLInputElement>(null);
  const [subiendo, setSubiendo] = useState(false);
  const [error, setError] = useState('');
  const [encima, setEncima] = useState(false);
  // El que ya está hecho, pero con caracteres que no se han podido escribir.
  const [incompleto, setIncompleto] = useState('');

  const alVisor = (path: string): string => ruta(`/pdf?path=${encodeURIComponent(path)}`);
  const ir = (url: string): void => {
    if (onAbrirRuta) {
      setSubiendo(false);
      onAbrirRuta(url);
    } else {
      window.location.href = url;
    }
  };
  const empezar = (): void => {
    setSubiendo(true);
    setError('');
    setIncompleto('');
  };

  const conDrive = async <T,>(hacer: (d: ConsumerPrivateDrive) => Promise<T>): Promise<T> => {
    const vida = new AbortController();
    const d = await (
      boveda!.abrirDrive ??
      ((signal) =>
        abrirRepositorioCifrado({ actor: boveda!.actor, tenant: boveda!.tenant, signal }))
    )(vida.signal);
    try {
      return await hacer(d);
    } finally {
      await d.close().catch(() => undefined);
    }
  };

  const subirEnBoveda = async (f: File): Promise<string> => {
    const datos = new Uint8Array(await f.arrayBuffer());
    try {
      if (datos.byteLength === 0) throw new Error('empty');
      if (datos.byteLength > MAX_PDF_LOCAL) throw new Error('too_large');
      if (!tieneCabeceraPdf(datos)) throw new Error('not_a_pdf');
      return await conDrive((d) =>
        subirPdfABoveda({ repositorio: d.repository, nombre: f.name, datos, signal: d.signal }),
      );
    } finally {
      datos.fill(0);
    }
  };

  const guardarEnBoveda = async (
    copiado: Copiado,
    nombre: string,
  ): Promise<{ path: string; incompleto?: boolean }> => {
    if (copiado.pdf) return { path: await subirEnBoveda(copiado.pdf), incompleto: false };
    if (!copiado.texto && !(copiado.imagenes && copiado.imagenes.length > 0)) {
      throw nadaCopiado();
    }
    return conDrive(async (d) => {
      const motor = await (boveda!.crearMotor ?? motorDelNavegador)(d.signal);
      try {
        return await guardarCopiadoEnBoveda({
          repositorio: d.repository,
          motor,
          copiado,
          nombre,
          signal: d.signal,
        });
      } finally {
        motor.apagar();
      }
    });
  };

  const subirFichero = async (f: File): Promise<string> => {
    if (boveda) return subirEnBoveda(f);
    // Cuerpo CRUDO y nombre en `?name=`: así no dispara el checkOrigin (CSRF) de
    // Astro, que es el mismo patrón del resto de subidas de la suite.
    const r = await fetch(`/api/pdf-abrir?name=${encodeURIComponent(f.name)}`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'content-type': 'application/octet-stream' },
      body: f,
    });
    if (!r.ok) {
      const cuerpo = (await r.json().catch(() => ({}))) as { error?: string };
      throw new Error(cuerpo.error ?? 'fallo');
    }
    const { path } = (await r.json()) as { path: string };
    return path;
  };

  /**
   * Escanear: varias fotos → un PDF de varias páginas.
   *
   * Las fotos se mandan en UNA petición porque un escaneo de diez hojas es UN
   * documento; subirlas de una en una dejaría diez PDF sueltos en Drive. Con la
   * bóveda se convierten aquí con el motor local y el PDF sube cifrado.
   */
  const escanear = (fotos: File[]): void => {
    if (subiendo || fotos.length === 0) return;
    empezar();
    const nombre = t('pdf.open.scanName');
    const hecho = boveda
      ? guardarEnBoveda({ imagenes: fotos }, nombre)
      : guardarLoCopiado({ imagenes: fotos }, nombre);
    void hecho
      .then(({ path }) => {
        ir(alVisor(path));
      })
      .catch(() => {
        setError(t('pdf.open.scanFailed'));
        setSubiendo(false);
      });
  };

  const abrir = (f: File): void => {
    if (subiendo) return;
    empezar();
    void subirFichero(f)
      .then((path) => {
        // Se navega en vez de montar el visor aquí: la ruta ES el estado de esta
        // pantalla, y así recargar o compartir el enlace lleva al mismo sitio.
        ir(alVisor(path));
      })
      .catch((e: Error) => {
        setError(t(e.message === 'not_a_pdf' ? 'pdf.open.notPdf' : 'pdf.open.failed'));
        setSubiendo(false);
      });
  };

  /** Lo copiado: un PDF se abre; de un texto o de unas imágenes se hace uno. */
  const pegar = (leer: () => Promise<Copiado>): void => {
    if (subiendo) return;
    empezar();
    void leer()
      .then(async (copiado) => {
        if (copiado.pdf) {
          try {
            const path = await subirFichero(copiado.pdf);
            ir(alVisor(path));
          } catch (e) {
            setError(
              t((e as Error).message === 'not_a_pdf' ? 'pdf.open.notPdf' : 'pdf.open.failed'),
            );
            setSubiendo(false);
          }
          return;
        }
        const nombre = t('pdf.open.clipboardName');
        const { path, incompleto: faltan } = boveda
          ? await guardarEnBoveda(copiado, nombre)
          : await guardarLoCopiado(copiado, nombre);
        if (!faltan) {
          ir(alVisor(path));
          return;
        }
        setIncompleto(alVisor(path));
        setSubiendo(false);
      })
      .catch((e: Error) => {
        setError(t(falloDeLoCopiado(e)));
        setSubiendo(false);
      });
  };

  // Ctrl+V en la portada, si no se está escribiendo en otra parte.
  const alPegar = useRef(pegar);
  alPegar.current = pegar;
  useEffect(() => {
    const oir = (e: ClipboardEvent): void => {
      if (!e.clipboardData || enCampoDeTexto(e.target) || haySuperposicionAbierta()) return;
      // Lo pegado hay que leerlo ya: después del evento se vacía.
      const copiado = enLoPegado(e.clipboardData);
      e.preventDefault();
      alPegar.current(() => Promise.resolve(copiado));
    };
    document.addEventListener('paste', oir);
    return () => document.removeEventListener('paste', oir);
  }, []);

  const caja = (
    <div
      onDragOver={(e) => {
        e.preventDefault();
        setEncima(true);
      }}
      onDragLeave={() => setEncima(false)}
      onDrop={(e) => {
        e.preventDefault();
        setEncima(false);
        const f = e.dataTransfer?.files?.[0];
        if (f) abrir(f);
      }}
      class={`flex w-full flex-col items-center gap-3 rounded-xl border-2 border-dashed text-center transition-colors ${
        embebido ? 'p-6' : 'max-w-md p-10'
      } ${encima ? 'border-accent bg-selected' : 'border-border bg-surface'}`}
    >
      {/* Embebida en la portada de CertiPDF el título de la vista es «Tus PDF»,
            y esto es una sección. Sola (sin portada) sigue siendo el h1. */}
      {embebido ? (
        <h2 class="text-text text-lg font-semibold">{t('pdf.open.title')}</h2>
      ) : (
        <h1 class="text-text text-lg font-semibold">{t('pdf.open.title')}</h1>
      )}
      <p class="text-text-muted text-sm">{t('pdf.open.drop')}</p>

      <button
        type="button"
        disabled={subiendo}
        onClick={() => entrada.current?.click()}
        class="bg-primary sytue-focus-ring rounded-control px-4 py-2 text-sm font-medium text-[var(--sytue-on-primary)] hover:bg-[var(--sytue-primary-hover)] disabled:opacity-40"
      >
        {subiendo ? t('pdf.open.opening') : t('pdf.open.pick')}
      </button>
      <input
        ref={entrada}
        type="file"
        accept="application/pdf,.pdf"
        hidden
        tabIndex={-1}
        onChange={(e) => {
          const f = (e.target as HTMLInputElement).files?.[0];
          (e.target as HTMLInputElement).value = ''; // volver a elegir el MISMO fichero
          if (f) abrir(f);
        }}
      />

      {/* Escanear con la cámara. `capture` la abre directamente en el móvil;
            en un ordenador el mismo control ofrece elegir imágenes, que es el
            caso de las fotos ya hechas. */}
      <button
        type="button"
        disabled={subiendo}
        onClick={() => camara.current?.click()}
        class="border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control border px-4 py-2 text-sm font-medium disabled:opacity-40"
      >
        {t('pdf.open.scan')}
      </button>
      <input
        ref={camara}
        type="file"
        accept="image/*"
        capture="environment"
        multiple
        hidden
        tabIndex={-1}
        onChange={(e) => {
          const el = e.target as HTMLInputElement;
          const fotos = Array.from(el.files ?? []);
          el.value = '';
          escanear(fotos);
        }}
      />
      <button
        type="button"
        disabled={subiendo}
        onClick={() => pegar(enElPortapapeles)}
        class="border-border text-text hover:bg-bg-subtle sytue-focus-ring rounded-control border px-4 py-2 text-sm font-medium disabled:opacity-40"
      >
        {t('pdf.open.clipboard')}
      </button>

      {incompleto !== '' && (
        <p class="text-text text-xs" role="status">
          {t('pdf.open.clipboardLetters')}{' '}
          <a
            class="sytue-focus-ring rounded underline pointer-coarse:inline-block pointer-coarse:py-3"
            href={incompleto}
          >
            {t('pdf.versions.open')}
          </a>
        </p>
      )}
      {error !== '' && (
        <p class="text-danger-text text-xs" role="alert">
          {error}
        </p>
      )}
      {/* Dónde acaba el fichero, dicho antes y no después: se guarda en Drive,
            y quien lo abre tiene derecho a saberlo sin tener que descubrirlo. */}
      <p class="text-text-subtle text-2xs">{t('pdf.open.savedIn')}</p>
    </div>
  );
  return embebido ? caja : <div class="flex h-full items-center justify-center p-6">{caja}</div>;
}
