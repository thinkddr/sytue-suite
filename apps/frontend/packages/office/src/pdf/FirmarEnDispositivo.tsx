/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Firmar en este dispositivo» en la portada de CertiPDF, para quien tiene su Drive en
 * la bóveda (ADR 0086). El servidor no puede leer esos PDF, así que la lista, el
 * descifrado, la firma y el cifrado de vuelta ocurren aquí (`dispositivo/`).
 *
 * La bóveda NO se abre sola: abrirla puede pedir volver a entrar en Sytue ID, y eso no
 * se hace al cargar una portada. Se abre al pulsar, se queda abierta mientras se ve
 * esta sección y se suelta al salir.
 *
 * Y se dice por qué «Pedir firma» no está: pedirla a otra persona u organización
 * necesita que el servicio lea el PDF, que es justo lo que la bóveda impide.
 *
 * El diálogo de firmar (`DialogoFirmar`) es el mismo aquí y en el estudio de un PDF de
 * la bóveda (`EstudioBoveda.tsx`): firma invisible por defecto o un recuadro visible
 * (página, posición y rúbrica opcional, la misma apariencia que el servidor), y sello
 * de tiempo si el despliegue tiene autoridad; si no la tiene, lo dice ANTES de firmar.
 *
 * Como el diálogo del servidor, puede CERTIFICAR el documento («bloquear después de
 * firmar», /DocMDP) y ofrece la rúbrica GUARDADA en la cuenta («Recordar mi firma»,
 * `/api/pdf-rubrica`): leerla y guardarla solo mueve los trazos de la persona, nunca
 * nada del PDF. Y en el estudio firma también un PDF protegido con contraseña: el motor
 * del dispositivo lo reescribe sin ella (como el servidor, que firma reescribiendo) y
 * lo dice antes; si ya llevaba firmas, pregunta antes de invalidarlas.
 */
import type { JSX } from 'preact';
import { useEffect, useId, useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  DialogosDelEditor,
  EmptyState,
  FieldGroup,
  FieldHint,
  InlineHelp,
  Input,
  Modal,
  SegmentedControl,
  Spinner,
  confirmarEnEditor,
  cuandoAppLista,
  cx,
} from '@sytue/ui';
import { formatDate, type Locale } from '@sytue/i18n';
import type { ConsumerPrivateDrive } from '@sytue/offline/vault/drive';
import { FranjaDelDiarioDeDrive, textosDelDiario } from '@sytue/shell/vault';
import type { DocsKey, docsT } from '../i18n';
import { abrirRepositorioCifrado, urlDeDesbloqueo } from '@sytue/shell/drive-boveda';
import { r } from '../lib/rutas';
import { motorDelNavegador } from './dispositivo/motorPdf';
import { cabeEnWinAnsi, type DibujarRecuadro } from './dispositivo/pades';
import { leerPkcs12 } from './dispositivo/pkcs12';
import {
  firmarEnBoveda,
  motivoFirmaLocal,
  pdfsDeBoveda,
  type FirmadoEnBoveda,
  type MotivoFirmaLocal,
  type PdfDeBoveda,
} from './dispositivo/firmarEnBoveda';
import { pedirSelloAlServidor, selloDisponible, type SelloDisponible } from './dispositivo/sello';
import { POSICIONES_FIRMA, type PosicionFirma } from './firmaPosicion';
import { LienzoDeFirma } from './LienzoDeFirma';
import { CampoDePaginas } from './camposDeDialogo';
import { paginasPedidas, TOPE_DE_PAGINAS } from './visor';
import { rubrica, type Pagina } from './api';

/** La frase de cada motivo por el que no se pudo firmar. */
export const MENSAJE_FIRMA_LOCAL: Record<MotivoFirmaLocal, DocsKey | 'vault.releaseMerging'> = {
  contrasena: 'pdf.device.error.password',
  certificado: 'pdf.error.certificate',
  cifrado: 'pdf.device.error.encrypted',
  bloqueado: 'pdf.device.error.locked',
  ilegible: 'pdf.device.error.unreadable',
  pagina: 'pdf.device.error.page',
  ninguna: 'pdf.error.pagesNone',
  certificarFirmado: 'pdf.error.certifySigned',
  invalidaFirmas: 'pdf.signatures.invalidate.confirm',
  entrar: 'pdf.device.error.signin',
  pendiente: 'pdf.device.error.pending',
  // La de la puerta de la bóveda, del catálogo común: no es un fallo de la firma.
  fusion: 'vault.releaseMerging',
  fallo: 'pdf.device.error.failed',
};

type T = ReturnType<typeof docsT>;

/**
 * Lo que se dice cuando no se pudo abrir el Drive de la bóveda o firmar en él. Con
 * una fusión de la organización en curso no es un fallo (la bóveda no admite
 * escrituras hasta que acabe): se dice sin tono de error y lo elegido sigue en
 * pantalla para firmar cuando acabe.
 */
export interface AvisoDeFirma {
  readonly texto: string;
  readonly fusion: boolean;
  /** Etiqueta de «Iniciar sesión en Sytue ID» cuando falta la clave (`signin`). */
  readonly entrar?: string | undefined;
}

export function avisoDeFirma(t: T, error: unknown): AvisoDeFirma {
  const motivo = motivoFirmaLocal(error);
  return {
    texto: t(MENSAJE_FIRMA_LOCAL[motivo]),
    fusion: motivo === 'fusion',
    ...(motivo === 'entrar' ? { entrar: t('matrix.signIn') } : {}),
  };
}

export function FalloDeFirma({
  aviso,
  class: cls = '',
  navegar = (url: string) => window.location.assign(url),
}: {
  aviso: AvisoDeFirma | null;
  class?: string;
  /** Sustituible en pruebas para comprobar la URL de vuelta con `clavePuente`. */
  navegar?: (url: string) => void;
}): JSX.Element | null {
  if (!aviso) return null;
  return aviso.fusion ? (
    <FieldHint tone="neutral" class={cls}>
      <span role="status">{aviso.texto}</span>
    </FieldHint>
  ) : (
    <FieldHint tone="danger" class={cls}>
      <span class="flex flex-wrap items-center gap-2">
        <span role="alert">{aviso.texto}</span>
        {aviso.entrar && (
          <Button size="sm" variant="secondary" onClick={() => navegar(urlDeDesbloqueo())}>
            {aviso.entrar}
          </Button>
        )}
      </span>
    </FieldHint>
  );
}

/** Lo que se dice al terminar: con sello, sin él porque falló, o sin autoridad. */
export function mensajeFirmado(
  t: T,
  f: Pick<FirmadoEnBoveda, 'nombre' | 'sello' | 'selloFallido'>,
): string {
  if (f.sello) return t('pdf.device.signedStamped', { name: f.nombre });
  if (f.selloFallido) return t('pdf.device.signedNoStamp', { name: f.nombre });
  return t('pdf.device.signed', { name: f.nombre });
}

/** La ruta del estudio para un PDF de la bóveda (`/pdf?path=`). */
export const rutaDelEstudio = (ruta: string) => r(`/pdf?path=${encodeURIComponent(ruta)}`);

type Apariencia = 'invisible' | 'visible';

/** Aquí no se sabe cómo es cada página: las apaisadas se miran al firmar. */
const SIN_HOJAS: Pagina[] = [];

/**
 * Un PDF protegido con contraseña que el estudio tiene abierto: cómo reescribirlo sin
 * ella con el motor del dispositivo y si ya lleva firmas (que reescribir invalida).
 */
export interface PdfProtegido {
  desproteger: () => Promise<Uint8Array<ArrayBuffer>>;
  firmado: boolean;
}

/**
 * Sin el estudio abierto el motor no está cargado, y son unos cuantos megas: solo se
 * pide si el nombre no se puede escribir sin él («Νίκος», «Łukasz»).
 */
function dibujanteAlVuelo(signal: AbortSignal): DibujarRecuadro {
  return async (recuadro) => {
    if (cabeEnWinAnsi(recuadro.nombre)) return [];
    const motor = await motorDelNavegador(signal);
    try {
      return await motor.firma(recuadro);
    } finally {
      motor.apagar();
    }
  };
}

/** El diálogo de firmar un PDF de la bóveda con un `.p12`. */
export function DialogoFirmar({
  t,
  pdf,
  drive,
  paginas,
  protegido,
  dibujar,
  onCerrar,
  onFirmado,
}: {
  t: T;
  pdf: PdfDeBoveda;
  drive: Pick<ConsumerPrivateDrive, 'repository' | 'signal'>;
  /** Cuántas páginas tiene, si se sabe (el estudio lo sabe; la portada no). */
  paginas?: number | undefined;
  /** Con contraseña y abierto en el estudio: se firma reescrito sin ella. */
  protegido?: PdfProtegido | undefined;
  /** El motor del estudio, que dibuja el recuadro; la portada no lo tiene cargado. */
  dibujar?: DibujarRecuadro | undefined;
  onCerrar: () => void;
  onFirmado: (firmado: FirmadoEnBoveda) => void;
}) {
  const id = useId();
  const [p12, setP12] = useState<Uint8Array<ArrayBuffer> | null>(null);
  const [clave, setClave] = useState('');
  const [motivo, setMotivo] = useState('');
  const [lugar, setLugar] = useState('');
  const [apariencia, setApariencia] = useState<Apariencia>('invisible');
  const [pagina, setPagina] = useState('1');
  const [varias, setVarias] = useState(false);
  const [cuales, setCuales] = useState('');
  const [posicion, setPosicion] = useState<PosicionFirma>(POSICIONES_FIRMA[0]!);
  const [trazos, setTrazos] = useState<[number, number][][]>([]);
  const [certificar, setCertificar] = useState(false);
  // «Recordar mi firma», como el diálogo del servidor: la guardada se pone sola en el
  // lienzo y la casilla sale marcada; desmarcarla y firmar la olvida.
  const [recordar, setRecordar] = useState(false);
  const [guardada, setGuardada] = useState(false);
  const [sello, setSello] = useState<SelloDisponible | null>(null);
  const [firmando, setFirmando] = useState(false);
  const [error, setError] = useState<AvisoDeFirma | null>(null);

  useEffect(() => {
    let vivo = true;
    void rubrica.leer().then((r) => {
      if (!vivo || !r) return;
      setGuardada(true);
      setRecordar(true);
      setTrazos((actuales) => (actuales.length === 0 ? r : actuales));
    });
    return () => {
      vivo = false;
    };
  }, []);

  // Si habrá sello se dice ANTES de firmar, no al terminar.
  useEffect(() => {
    const vida = new AbortController();
    void selloDisponible(vida.signal).then((s) => {
      if (!vida.signal.aborted) setSello(s);
    });
    return () => vida.abort();
  }, []);

  // El `.p12` no se queda en memoria al cerrar.
  useEffect(
    () => () => {
      p12?.fill(0);
    },
    [p12],
  );

  const enVarias = apariencia === 'visible' && varias;
  const total = paginas ?? TOPE_DE_PAGINAS;
  const conPaginas = !enVarias || Boolean(paginasPedidas(cuales, total)?.length);

  const preguntar = () =>
    confirmarEnEditor({
      mensaje: t('pdf.signatures.invalidate.confirm'),
      confirmLabel: t('pdf.signatures.invalidate.apply'),
      tone: 'danger',
    });

  const firmar = async (invalidarFirmas = false) => {
    if (!p12 || firmando) return;
    // Reescribir un PDF protegido que ya lleva firmas las invalida: se pregunta antes,
    // como el estudio del servidor, y solo con un sí se sigue.
    if (protegido?.firmado && !invalidarFirmas && !(await preguntar())) return;
    setFirmando(true);
    setError(null);
    try {
      const identidad = await leerPkcs12(p12.slice(), clave);
      const original = protegido ? await protegido.desproteger() : undefined;
      const hecho = await firmarEnBoveda({
        repositorio: drive.repository,
        id: pdf.id,
        identidad,
        original,
        opciones: {
          motivo,
          lugar,
          certificar,
          invalidarFirmas: invalidarFirmas || protegido?.firmado === true,
          sello: sello?.disponible ? pedirSelloAlServidor() : undefined,
          dibujar: dibujar ?? dibujanteAlVuelo(drive.signal),
        },
        visible:
          apariencia === 'visible'
            ? {
                pagina: Math.max(1, Math.trunc(Number(pagina)) || 1),
                paginas: varias ? cuales : undefined,
                posicion,
                trazos,
              }
            : undefined,
        sufijo: t('pdf.suffix.signed'),
        signal: drive.signal,
      });
      setClave('');
      // Mejor esfuerzo y sin esperar, como en el servidor: recordar la rúbrica no puede
      // retrasar ni impedir la firma. Solo se toca con una firma visible dibujada.
      if (apariencia === 'visible') {
        if (recordar && trazos.length > 0) void rubrica.guardar(trazos);
        else if (!recordar && guardada) void rubrica.olvidar();
      }
      onFirmado(hecho);
    } catch (e) {
      setFirmando(false);
      // Repetir el dibujo en otras páginas cambia lo que ya se firmó: se pregunta, y se repite.
      if (motivoFirmaLocal(e) === 'invalidaFirmas') {
        if (await preguntar()) await firmar(true);
      } else setError(avisoDeFirma(t, e));
    }
  };

  return (
    <Modal
      open
      onClose={() => !firmando && onCerrar()}
      title={t('pdf.dialog.firmar.title')}
      footer={
        <>
          <Button variant="secondary" onClick={onCerrar} disabled={firmando}>
            {t('pdf.cancel')}
          </Button>
          <Button
            onClick={() => void firmar()}
            disabled={!p12 || !sello || !conPaginas}
            loading={firmando}
          >
            {t('pdf.device.sign')}
          </Button>
        </>
      }
    >
      {/* El `Modal` cuelga del `body`, fuera de la zona táctil del visor. */}
      <div data-suelo-tactil class="flex flex-col gap-3">
        <p class="text-text min-w-0 truncate text-sm font-medium" title={pdf.ruta}>
          {pdf.nombre}
        </p>
        <FieldGroup
          label={t('pdf.dialog.firmar.p12')}
          htmlFor={`${id}-p12`}
          help={t('pdf.dialog.firmar.p12Help')}
        >
          <input
            id={`${id}-p12`}
            type="file"
            accept=".p12,.pfx"
            class="sytue-focus-ring text-xs"
            onChange={(e) => {
              const f = (e.target as HTMLInputElement).files?.[0];
              if (!f) return setP12(null);
              void f.arrayBuffer().then((b) => setP12(new Uint8Array(b)));
            }}
          />
        </FieldGroup>
        <FieldGroup label={t('pdf.dialog.firmar.p12Clave')} htmlFor={`${id}-clave`}>
          <Input
            id={`${id}-clave`}
            type="password"
            autocomplete="off"
            value={clave}
            onInput={(e) => setClave(e.currentTarget.value)}
          />
        </FieldGroup>
        <FieldGroup label={t('pdf.dialog.firmar.reason')} htmlFor={`${id}-motivo`}>
          <Input
            id={`${id}-motivo`}
            value={motivo}
            onInput={(e) => setMotivo(e.currentTarget.value)}
          />
        </FieldGroup>
        <FieldGroup label={t('pdf.dialog.firmar.place')} htmlFor={`${id}-lugar`}>
          <Input
            id={`${id}-lugar`}
            value={lugar}
            onInput={(e) => setLugar(e.currentTarget.value)}
          />
        </FieldGroup>
        <div class="flex flex-col gap-1.5">
          <span id={`${id}-apariencia`} class="text-text text-sm font-medium">
            {t('pdf.device.appearance')}
          </span>
          <SegmentedControl
            size="sm"
            etiquetadoPor={`${id}-apariencia`}
            valor={apariencia}
            onChange={setApariencia}
            opciones={[
              { valor: 'invisible', rotulo: t('pdf.device.appearance.invisible') },
              { valor: 'visible', rotulo: t('pdf.device.appearance.visible') },
            ]}
          />
        </div>
        {apariencia === 'visible' && (
          <div class="flex flex-col gap-3" data-firma-visible>
            <label class="text-text flex items-center gap-1.5 text-xs">
              <Checkbox
                checked={varias}
                onChange={(e) => setVarias((e.target as HTMLInputElement).checked)}
                data-varias-paginas
              />
              {t('pdf.dialog.firmar.somePages')}
            </label>
            {varias && (
              <div class="flex flex-col gap-1">
                <CampoDePaginas
                  t={t}
                  total={total}
                  hojas={SIN_HOJAS}
                  valor={cuales}
                  onValor={setCuales}
                />
                <FieldHint>{t('pdf.dialog.firmar.somePagesCert')}</FieldHint>
              </div>
            )}
            <div
              class={cx('grid grid-cols-1 gap-3', !varias && 'sm:grid-cols-[8rem_minmax(0,1fr)]')}
            >
              {!varias && (
                <FieldGroup label={t('pdf.dialog.firmar.page')} htmlFor={`${id}-pagina`}>
                  <Input
                    id={`${id}-pagina`}
                    type="number"
                    inputMode="numeric"
                    min={1}
                    max={paginas}
                    value={pagina}
                    onInput={(e) => setPagina(e.currentTarget.value)}
                  />
                </FieldGroup>
              )}
              <FieldGroup label={t('pdf.dialog.firmar.posicion')} htmlFor={`${id}-posicion`}>
                <select
                  id={`${id}-posicion`}
                  value={posicion}
                  onChange={(e) => setPosicion(e.currentTarget.value as PosicionFirma)}
                  class="border-border bg-surface text-text sytue-focus-ring w-full rounded-md border px-2 py-1.5 text-sm"
                >
                  {POSICIONES_FIRMA.map((p) => (
                    <option key={p} value={p}>
                      {t(`pdf.dialog.firmar.posicion.${p}`)}
                    </option>
                  ))}
                </select>
              </FieldGroup>
            </div>
            <LienzoDeFirma
              trazos={trazos}
              onCambio={setTrazos}
              etiqueta={t('pdf.dialog.firmar.dibuja')}
            />
            <div class="flex flex-wrap items-center justify-between gap-2">
              <FieldHint>{t('pdf.dialog.firmar.dibuja')}</FieldHint>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => setTrazos([])}
                disabled={trazos.length === 0}
              >
                {t('pdf.dialog.firmar.limpiar')}
              </Button>
            </div>
            <label class="text-text flex flex-col gap-0.5 text-xs">
              <span class="flex items-center gap-1.5">
                <Checkbox
                  checked={recordar}
                  onChange={(e) => setRecordar((e.target as HTMLInputElement).checked)}
                  data-recordar-firma
                />
                {t('pdf.dialog.firmar.recordar')}
              </span>
              <span class="text-text-subtle text-2xs ml-5 text-pretty">
                {t(
                  guardada
                    ? 'pdf.dialog.firmar.recordar.guardada'
                    : 'pdf.dialog.firmar.recordar.help',
                )}
              </span>
            </label>
          </div>
        )}
        <label class="text-text flex flex-col gap-0.5 text-xs">
          <span class="flex items-center gap-1.5">
            <Checkbox
              checked={certificar}
              onChange={(e) => setCertificar((e.target as HTMLInputElement).checked)}
              data-certificar
            />
            {t('pdf.dialog.firmar.lock')}
          </span>
          <span class="text-text-subtle text-2xs ml-5 text-pretty">
            {t('pdf.dialog.firmar.lockHelp')}
          </span>
        </label>
        {protegido && (
          <FieldHint tone="warning">
            <span data-firma-protegido>{t('pdf.device.protectedNote')}</span>
          </FieldHint>
        )}
        {sello && (
          <FieldHint tone={sello.disponible ? 'info' : 'warning'}>
            <span data-sello={sello.disponible ? 'si' : 'no'}>
              {sello.disponible
                ? t('pdf.device.stamp.on', { authority: sello.autoridad })
                : t('pdf.device.stamp.off')}
            </span>
          </FieldHint>
        )}
        <FalloDeFirma aviso={error} class="min-w-0" />
      </div>
    </Modal>
  );
}

export function FirmarEnDispositivo({
  t,
  locale,
  actor,
  tenant,
}: {
  t: T;
  locale: Locale;
  actor: string;
  tenant: string | undefined;
}) {
  const [drive, setDrive] = useState<ConsumerPrivateDrive | null>(null);
  const [lista, setLista] = useState<PdfDeBoveda[] | null>(null);
  const [abriendo, setAbriendo] = useState(false);
  const [error, setError] = useState<AvisoDeFirma | null>(null);
  const [hecho, setHecho] = useState('');
  const [elegido, setElegido] = useState<PdfDeBoveda | null>(null);
  // La vida de la sección: al salir se corta lo que aún esté abriendo.
  const [vida] = useState(() => new AbortController());
  useEffect(() => () => vida.abort(), [vida]);
  useEffect(
    () => () => {
      void drive?.close().catch(() => {});
    },
    [drive],
  );

  const cargar = async (d: ConsumerPrivateDrive) => {
    setLista(null);
    setLista(await pdfsDeBoveda(d.repository, d.signal));
  };

  /** `sola`: al cargar la portada; si no puede, queda el botón y no se dice nada. */
  const abrir = async (sola = false) => {
    if (abriendo) return;
    setAbriendo(true);
    setError(null);
    try {
      const d = await abrirRepositorioCifrado({ actor, tenant, signal: vida.signal });
      if (vida.signal.aborted) {
        await d.close();
        return;
      }
      setDrive(d);
      await cargar(d);
    } catch (e) {
      if (!sola && !vida.signal.aborted) setError(avisoDeFirma(t, e));
    } finally {
      setAbriendo(false);
    }
  };
  // Se abre sola cuando la portada ya está en pantalla, sin competir con ella (ADR 0105).
  useEffect(() => {
    void cuandoAppLista(vida.signal).then(() => {
      if (!vida.signal.aborted) void abrir(true);
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- una vez, al cargar.
  }, []);

  return (
    <section aria-labelledby="pdf-device-heading" class="mb-10 flex shrink-0 flex-col gap-3">
      <h2 id="pdf-device-heading" class="sytue-overline text-text-subtle">
        {t('pdf.device.title')}
      </h2>
      <p class="text-text-muted max-w-2xl text-sm text-pretty">{t('pdf.device.help')}</p>
      <InlineHelp tone="info" class="max-w-2xl">
        {t('pdf.device.requests')}
      </InlineHelp>
      {hecho && (
        <FieldHint tone="success">
          <span role="status">{hecho}</span>
        </FieldHint>
      )}
      <FalloDeFirma aviso={error} />
      {/* Abrir el Drive de la bóveda reanuda su diario en este dispositivo: lo que dejó
          sin subir se dice como en Drive, y lo que «Reintentar» publique sale en la lista. */}
      <FranjaDelDiarioDeDrive
        diario={drive?.diario}
        textos={textosDelDiario(locale)}
        alReanudar={() => {
          if (drive) void cargar(drive).catch(() => {});
        }}
      />
      {!drive ? (
        <div>
          <Button variant="secondary" onClick={() => void abrir()} loading={abriendo}>
            {t('pdf.device.open')}
          </Button>
        </div>
      ) : lista === null ? (
        <p class="text-text-muted flex items-center gap-2 text-sm" aria-busy="true">
          <Spinner size={16} />
          {t('list.loading')}
        </p>
      ) : lista.length === 0 ? (
        <EmptyState
          compact
          title={t('pdf.device.empty.title')}
          description={t('pdf.device.empty.description')}
        />
      ) : (
        <ul class="flex flex-col gap-2" data-pdf-boveda>
          {lista.map((p) => (
            <li
              key={p.id}
              class="border-border bg-surface flex items-center justify-between gap-3 rounded-lg border px-3 py-2 text-sm"
            >
              {/* El nombre abre el PDF en el estudio, descifrado en memoria: verlo y firmarlo. */}
              <a
                href={rutaDelEstudio(p.ruta)}
                class="sytue-focus-ring flex min-w-0 flex-col rounded"
                aria-label={`${t('pdf.device.view')}: ${p.nombre}`}
              >
                <span class="text-text truncate font-medium hover:underline" title={p.ruta}>
                  {p.nombre.replace(/\.pdf$/i, '')}
                </span>
                <span class="text-text-muted truncate text-xs">
                  {p.ruta}
                  {p.modificado ? ` · ${formatDate(locale, p.modificado)}` : ''}
                </span>
              </a>
              <Button
                size="sm"
                onClick={() => {
                  setHecho('');
                  setElegido(p);
                }}
              >
                {t('pdf.device.sign')}
              </Button>
            </li>
          ))}
        </ul>
      )}
      <DialogosDelEditor />
      {elegido && drive && (
        <DialogoFirmar
          t={t}
          pdf={elegido}
          drive={drive}
          onCerrar={() => setElegido(null)}
          onFirmado={(f) => {
            setElegido(null);
            setHecho(mensajeFirmado(t, f));
            void cargar(drive).catch(() => {});
          }}
        />
      )}
    </section>
  );
}
