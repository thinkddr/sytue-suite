/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
/**
 * MailSettings — la página de AJUSTES de Sytue Mail (design.md §8.4).
 *
 * Antes eran ocho entradas sueltas en una sección plegada del lateral, cada una
 * abriendo su diálogo sin decir antes qué cambiaba: se leían como carpetas y
 * «Certificado de firma del correo» no explicaba para qué servía hasta pulsarlo.
 * Aquí van agrupadas por TEMA en `SettingsShell` + `SettingsSection`, cada una con
 * una frase llana de qué hace y, cuando se sabe sin abrirla, su ESTADO (la firma
 * está puesta o no; la autorespuesta responde ahora, está programada o apagada).
 *
 * Los editores siguen siendo los diálogos de siempre (firma, reglas, alias…): ya
 * están guiados con `FieldHint`/`InlineHelp`, y «Reglas» también se abre desde un
 * mensaje («Crear regla»). Lo que cambia es la puerta: una página que se puede
 * recorrer y que dice qué hay detrás de cada botón.
 *
 * Las claves de `AjusteMail` son las mismas que las de Fyne (`menu.go`), para que
 * las dos superficies hablen del mismo ajuste con el mismo nombre.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import { Badge, Button, Icon, Select, SettingsSection, SettingsShell } from '@sytue/ui';
import { formatPercent, type Locale } from '@sytue/i18n';
import {
  AUTO_ADVANCE_OPTIONS,
  SWIPE_OPTIONS,
  UNDO_SEND_OPTIONS,
  type AutoAdvance,
  type ReadingPrefs,
  type SwipeAction,
  type UndoSendSeconds,
  type Vacation,
} from '../client/mailApi.js';
import { useCorreoEnBoveda, usePrivateMailApi } from '../client/privateMailApi.js';
import {
  TAMANOS_TEXTO,
  type CopiaParaMi,
  type Densidad,
  type MarcarLeido,
  type RespuestaPorDefecto,
  type TamanoTexto,
} from '../client/enElDispositivo.js';
import type { MailMessageKey, T } from '../i18n/index.js';
import { estadoVacaciones, type Status } from './VacationModal.js';

export type AjusteMail =
  | 'signature'
  | 'templates'
  | 'undo-send'
  | 'vacation'
  | 'aliases'
  | 'shared'
  | 'rules'
  | 'largest'
  | 'smime-anchor'
  | 'smime-identity'
  | 'mail-clients';

/**
 * Filas que se ajustan en la propia página (un selector, una lista), sin diálogo
 * que abrir: no pasan por `onOpen`.
 */
type AjusteEnLinea =
  | 'reply'
  | 'self-copy'
  | 'density'
  | 'text-size'
  | 'mark-read'
  | 'auto-advance'
  | 'swipe-right'
  | 'swipe-left'
  | 'trusted-senders'
  | 'important-senders';

/** Cómo se lee y se responde, elegido en este dispositivo. */
export interface LecturaDelDispositivo {
  marcarLeido: MarcarLeido;
  tamanoTexto: TamanoTexto;
  respuesta: RespuestaPorDefecto;
  copiaParaMi: CopiaParaMi;
}

const ROTULO_MARCAR = {
  abrir: 'settings.markReadNow',
  espera: 'settings.markReadDelay',
  mano: 'settings.markReadManual',
} as const satisfies Record<MarcarLeido, MailMessageKey>;
const ROTULO_RESPUESTA = {
  una: 'reader.reply',
  todos: 'reader.replyAll',
} as const satisfies Record<RespuestaPorDefecto, MailMessageKey>;
const ROTULO_COPIA = {
  no: 'settings.selfCopyOff',
  cc: 'compose.cc',
  cco: 'compose.bcc',
} as const satisfies Record<CopiaParaMi, MailMessageKey>;

/** El rótulo de cada opción de auto-avance y de gesto. */
const ROTULO_AVANCE = {
  older: 'settings.autoAdvanceOlder',
  newer: 'settings.autoAdvanceNewer',
  list: 'settings.autoAdvanceList',
} as const satisfies Record<AutoAdvance, MailMessageKey>;
const ROTULO_GESTO = {
  archive: 'settings.swipeArchive',
  trash: 'settings.swipeTrash',
  read: 'settings.swipeRead',
  none: 'settings.swipeNone',
} as const satisfies Record<SwipeAction, MailMessageKey>;

interface Props {
  t: T;
  locale: Locale;
  /** La firma guardada: basta para decir si está puesta sin abrir el editor. */
  signature: string;
  /**
   * Cambia cada vez que se cierra un editor: la página vuelve a leer lo que enseña
   * (la autorespuesta), y no se queda diciendo «apagada» justo después de encenderla.
   */
  version: number;
  /** La ventana de deshacer (de la cuenta o, con la bóveda, del dispositivo); null mientras no se ha leído. */
  undoSend: UndoSendSeconds | null;
  /** Se elige aquí mismo, sin diálogo: es un valor de cuatro, no un formulario. */
  onUndoSendChange: (seconds: UndoSendSeconds) => void;
  /** Lectura (auto-avance y gestos), como la ventana de deshacer; null mientras no se ha leído. */
  lectura?: ReadingPrefs | null;
  onLecturaChange?: (cambio: Partial<ReadingPrefs>) => void;
  /** Remitentes cuyas imágenes se enseñan sin preguntar; null mientras no se ha leído. */
  confiados?: readonly string[] | null;
  onDejarDeConfiar?: (direccion: string) => void;
  /** Lo apretada que va la lista, en este dispositivo. */
  densidad?: Densidad;
  onDensidadChange?: (densidad: Densidad) => void;
  /** Lo demás que se elige en este dispositivo. Sin ello, esas filas no salen. */
  dispositivo?: LecturaDelDispositivo;
  onDispositivoChange?: (cambio: Partial<LecturaDelDispositivo>) => void;
  /** Remitentes importantes, en este dispositivo. */
  importantes?: readonly string[];
  onQuitarImportante?: (direccion: string) => void;
  onOpen: (ajuste: AjusteMail) => void;
}

/** Una fila de una sección: qué es, para qué sirve, su estado y su acción. */
interface Fila {
  ajuste: AjusteMail | AjusteEnLinea;
  titulo: MailMessageKey;
  descripcion: MailMessageKey;
  /** Sin acción, la fila lleva su `control` en el sitio del botón. */
  accion?: MailMessageKey;
  control?: JSX.Element;
  /** Lo que va debajo, a todo el ancho (la lista de remitentes de confianza). */
  extra?: JSX.Element;
  estado?: Status | null;
}

export function MailSettings({
  t,
  locale,
  signature,
  version,
  undoSend,
  onUndoSendChange,
  lectura = null,
  onLecturaChange,
  confiados = null,
  onDejarDeConfiar,
  densidad = 'comoda',
  onDensidadChange,
  dispositivo,
  onDispositivoChange,
  importantes = [],
  onQuitarImportante,
  onOpen,
}: Props): JSX.Element {
  // Se guarda la configuración y no la frase: la frase depende del idioma y del día,
  // y se escribe al pintar.
  const [vacacion, setVacacion] = useState<Vacation | null>(null);
  // La de la bóveda con el buzón en la bóveda: la del servidor contesta «congelado» y la
  // fila se quedaba siempre sin su distintivo.
  const { getVacation } = usePrivateMailApi();
  // Con el buzón en la bóveda, un cliente IMAP lee el buzón del SERVIDOR, al que ya no
  // llega nada: «Clientes de correo» no se ofrece (como en la app de Fyne).
  const enBoveda = useCorreoEnBoveda();
  // Y «Deshacer el envío» y «Lectura» se guardan en este dispositivo, no en la cuenta
  // (`ajustesDelDispositivo.ts`): en otro equipo se eligen otra vez, y esas filas lo
  // dicen. Sin la bóveda son de la cuenta y no llevan nada.
  const enEsteDispositivo: Status | null = enBoveda
    ? { tone: 'neutral', label: t('settings.onThisDevice'), detail: '' }
    : null;

  useEffect(() => {
    let vivo = true;
    // Si no se puede leer, la fila se queda sin distintivo: no se inventa un
    // «apagada» que podría ser falso. El diálogo ya dice el error al abrirlo.
    getVacation()
      .then((v) => vivo && setVacacion(v))
      .catch(() => vivo && setVacacion(null));
    return () => {
      vivo = false;
    };
  }, [version, getVacation]);
  const vacaciones = vacacion ? estadoVacaciones(t, locale, vacacion) : null;

  const firma: Status = signature.trim()
    ? { tone: 'success', label: t('settings.signatureOn'), detail: '' }
    : { tone: 'neutral', label: t('settings.signatureOff'), detail: '' };

  // Un selector de la sección de lectura. Sin el valor guardado se queda
  // deshabilitado, como el de deshacer: enseñar el de por defecto y que al tocarlo
  // pisara el de la cuenta sería peor que esperar.
  function selectorLectura<K extends keyof ReadingPrefs>(
    clave: K,
    titulo: MailMessageKey,
    opciones: readonly ReadingPrefs[K][],
    rotulo: Record<ReadingPrefs[K], MailMessageKey>,
  ): JSX.Element {
    return (
      // `w-auto min-w-56`: mide su opción más larga y no baja de 14rem. Con `w-56` fijo,
      // «Abrir la siguiente (más antigua)» se cortaba en «…» con la fila medio vacía.
      <Select
        size="md"
        class="w-auto max-w-full min-w-56"
        aria-label={t(titulo)}
        value={lectura ? lectura[clave] : ''}
        disabled={!lectura || !onLecturaChange}
        onChange={(e: Event) =>
          onLecturaChange?.({
            [clave]: (e.currentTarget as HTMLSelectElement).value,
          })
        }
      >
        {lectura ? null : <option value="" />}
        {opciones.map((o) => (
          <option key={o} value={o}>
            {t(rotulo[o])}
          </option>
        ))}
      </Select>
    );
  }

  // De este dispositivo siempre, también sin la bóveda.
  const aqui: Status = { tone: 'neutral', label: t('settings.onThisDevice'), detail: '' };

  function selectorDelDispositivo<K extends keyof LecturaDelDispositivo>(
    clave: K,
    titulo: MailMessageKey,
    opciones: readonly LecturaDelDispositivo[K][],
    rotulo: (o: LecturaDelDispositivo[K]) => string,
  ): JSX.Element {
    return (
      <Select
        size="md"
        class="w-auto max-w-full min-w-56"
        aria-label={t(titulo)}
        value={String(dispositivo?.[clave])}
        disabled={!onDispositivoChange}
        onChange={(e: Event) => {
          const { value } = e.currentTarget as HTMLSelectElement;
          onDispositivoChange?.({ [clave]: opciones.find((o) => String(o) === value) });
        }}
      >
        {opciones.map((o) => (
          <option key={String(o)} value={String(o)}>
            {rotulo(o)}
          </option>
        ))}
      </Select>
    );
  }

  /** Direcciones con su «Quitar»: las de confianza y las importantes. */
  const listaDeDirecciones = (
    direcciones: readonly string[],
    vacia: MailMessageKey,
    quitarA: 'settings.trustedSendersRemoveFor' | 'vip.removeNamed',
    quitar: ((direccion: string) => void) | undefined,
  ): JSX.Element =>
    direcciones.length === 0 ? (
      <p class="text-text-subtle text-sm">{t(vacia)}</p>
    ) : (
      <ul class="border-border divide-border divide-y rounded-md border">
        {direcciones.map((direccion) => (
          <li key={direccion} class="flex items-center gap-3 py-1 pr-1 pl-3">
            <span class="text-text min-w-0 flex-1 truncate text-sm" title={direccion}>
              {direccion}
            </span>
            <Button
              size="sm"
              variant="ghost"
              class="shrink-0"
              aria-label={t(quitarA, { address: direccion })}
              disabled={!quitar}
              onClick={() => quitar?.(direccion)}
            >
              {t('settings.trustedSendersRemove')}
            </Button>
          </li>
        ))}
      </ul>
    );

  const secciones: { titulo: MailMessageKey; descripcion?: MailMessageKey; filas: Fila[] }[] = [
    {
      titulo: 'settings.writingTitle',
      filas: [
        {
          ajuste: 'signature',
          titulo: 'nav.signature',
          descripcion: 'settings.signatureDescription',
          accion: 'settings.edit',
          estado: firma,
        },
        {
          ajuste: 'templates',
          titulo: 'settings.templatesTitle',
          descripcion: 'settings.templatesDescription',
          accion: 'settings.manage',
        },
        {
          ajuste: 'vacation',
          titulo: 'nav.vacation',
          descripcion: 'settings.vacationDescription',
          accion: 'settings.edit',
          estado: vacaciones,
        },
        {
          ajuste: 'undo-send',
          titulo: 'settings.undoSendTitle',
          descripcion: 'settings.undoSendDescription',
          estado: enEsteDispositivo,
          // Sin el valor guardado el selector se queda deshabilitado en vez de enseñar
          // un 10 que quizá no es el de la cuenta (y que, al tocarlo, lo pisaría).
          control: (
            <Select
              size="md"
              class="w-28"
              aria-label={t('settings.undoSendTitle')}
              value={undoSend === null ? '' : String(undoSend)}
              disabled={undoSend === null}
              onChange={(e: Event) =>
                onUndoSendChange(
                  Number((e.currentTarget as HTMLSelectElement).value) as UndoSendSeconds,
                )
              }
            >
              {undoSend === null ? <option value="" /> : null}
              {UNDO_SEND_OPTIONS.map((s) => (
                <option key={s} value={String(s)}>
                  {t('settings.undoSendOption', { count: s })}
                </option>
              ))}
            </Select>
          ),
        },
        ...(dispositivo
          ? ([
              {
                ajuste: 'reply',
                titulo: 'settings.replyTitle',
                descripcion: 'settings.replyDescription',
                estado: aqui,
                control: selectorDelDispositivo(
                  'respuesta',
                  'settings.replyTitle',
                  ['una', 'todos'],
                  (o) => t(ROTULO_RESPUESTA[o]),
                ),
              },
              {
                ajuste: 'self-copy',
                titulo: 'settings.selfCopyTitle',
                descripcion: 'settings.selfCopyDescription',
                estado: aqui,
                control: selectorDelDispositivo(
                  'copiaParaMi',
                  'settings.selfCopyTitle',
                  ['no', 'cc', 'cco'],
                  (o) => t(ROTULO_COPIA[o]),
                ),
              },
            ] satisfies Fila[])
          : []),
      ],
    },
    {
      titulo: 'settings.readingTitle',
      filas: [
        {
          ajuste: 'density',
          titulo: 'settings.densityTitle',
          descripcion: 'settings.densityDescription',
          // Depende de su pantalla.
          estado: aqui,
          control: (
            <Select
              size="md"
              class="w-auto max-w-full min-w-56"
              aria-label={t('settings.densityTitle')}
              value={densidad}
              disabled={!onDensidadChange}
              onChange={(e: Event) =>
                onDensidadChange?.((e.currentTarget as HTMLSelectElement).value as Densidad)
              }
            >
              <option value="comoda">{t('settings.densityComfortable')}</option>
              <option value="compacta">{t('settings.densityCompact')}</option>
            </Select>
          ),
        },
        ...(dispositivo
          ? ([
              {
                ajuste: 'text-size',
                titulo: 'settings.textSizeTitle',
                descripcion: 'settings.textSizeDescription',
                estado: aqui,
                control: selectorDelDispositivo(
                  'tamanoTexto',
                  'settings.textSizeTitle',
                  TAMANOS_TEXTO,
                  (o) => formatPercent(locale, o / 100),
                ),
              },
              {
                ajuste: 'mark-read',
                titulo: 'settings.markReadTitle',
                descripcion: 'settings.markReadDescription',
                estado: aqui,
                control: selectorDelDispositivo(
                  'marcarLeido',
                  'settings.markReadTitle',
                  ['abrir', 'espera', 'mano'],
                  (o) => t(ROTULO_MARCAR[o]),
                ),
              },
            ] satisfies Fila[])
          : []),
        {
          ajuste: 'auto-advance',
          titulo: 'settings.autoAdvanceTitle',
          descripcion: 'settings.autoAdvanceDescription',
          estado: enEsteDispositivo,
          control: selectorLectura(
            'autoAdvance',
            'settings.autoAdvanceTitle',
            AUTO_ADVANCE_OPTIONS,
            ROTULO_AVANCE,
          ),
        },
        {
          ajuste: 'swipe-right',
          titulo: 'settings.swipeRightTitle',
          descripcion: 'settings.swipeDescription',
          estado: enEsteDispositivo,
          control: selectorLectura(
            'swipeRight',
            'settings.swipeRightTitle',
            SWIPE_OPTIONS,
            ROTULO_GESTO,
          ),
        },
        {
          ajuste: 'swipe-left',
          titulo: 'settings.swipeLeftTitle',
          descripcion: 'settings.swipeDescription',
          estado: enEsteDispositivo,
          control: selectorLectura(
            'swipeLeft',
            'settings.swipeLeftTitle',
            SWIPE_OPTIONS,
            ROTULO_GESTO,
          ),
        },
        {
          ajuste: 'trusted-senders',
          titulo: 'settings.trustedSendersTitle',
          descripcion: 'settings.trustedSendersDescription',
          extra: (
            <div class="mt-2">
              {confiados === null
                ? null
                : listaDeDirecciones(
                    confiados,
                    'settings.trustedSendersEmpty',
                    'settings.trustedSendersRemoveFor',
                    onDejarDeConfiar,
                  )}
            </div>
          ),
        },
        ...(onQuitarImportante
          ? ([
              {
                ajuste: 'important-senders',
                titulo: 'vip.title',
                descripcion: 'vip.description',
                estado: aqui,
                extra: (
                  <div class="mt-2">
                    {listaDeDirecciones(
                      importantes,
                      'vip.empty',
                      'vip.removeNamed',
                      onQuitarImportante,
                    )}
                  </div>
                ),
              },
            ] satisfies Fila[])
          : []),
      ],
    },
    {
      titulo: 'settings.addressesTitle',
      filas: [
        {
          ajuste: 'aliases',
          titulo: 'nav.aliases',
          descripcion: 'settings.aliasesDescription',
          accion: 'settings.manage',
        },
        {
          ajuste: 'shared',
          titulo: 'nav.sharedAndDelegation',
          descripcion: 'settings.sharedDescription',
          accion: 'settings.manage',
        },
      ],
    },
    {
      titulo: 'settings.sortingTitle',
      filas: [
        {
          ajuste: 'rules',
          titulo: 'nav.rules',
          descripcion: 'settings.rulesDescription',
          accion: 'settings.manage',
        },
        {
          ajuste: 'largest',
          titulo: 'largest.title',
          descripcion: 'largest.body',
          accion: 'scheduled.skippedView',
        },
      ],
    },
    {
      titulo: 'settings.securityTitle',
      descripcion: 'settings.securityDescription',
      filas: [
        {
          ajuste: 'smime-anchor',
          titulo: 'nav.smimeAnchor',
          descripcion: 'settings.anchorDescription',
          accion: 'settings.download',
        },
        {
          ajuste: 'smime-identity',
          titulo: 'nav.smimeIdentity',
          descripcion: 'settings.identityDescription',
          accion: 'settings.install',
        },
      ],
    },
    {
      titulo: 'settings.clientsTitle',
      filas: [
        {
          ajuste: 'mail-clients',
          titulo: 'nav.mailClients',
          descripcion: 'settings.mailClientsDescription',
          accion: 'settings.openId',
        },
      ],
    },
  ];
  const visibles = enBoveda
    ? secciones.filter((s) => s.titulo !== 'settings.clientsTitle')
    : secciones;

  return (
    // `level={2}`: el h1 de la ventana es el de la Sytue Shell; dentro del cuerpo
    // de Mail un segundo h1 rompería el árbol de encabezados.
    <SettingsShell
      level={2}
      title={t('settings.title')}
      description={t('settings.description')}
      // El hueco del «+» de Redactar, que flota encima: lo último de los ajustes se
      // puede bajar por encima de él.
      class="sytue-reserva-flotante h-full overflow-y-auto"
    >
      {visibles.map((s) => (
        <SettingsSection
          key={s.titulo}
          title={t(s.titulo)}
          {...(s.descripcion ? { description: t(s.descripcion) } : {})}
        >
          <ul class="divide-border -my-2 flex flex-col divide-y">
            {s.filas.map((f) => (
              <li
                key={f.ajuste}
                data-ajuste={f.ajuste}
                class="flex flex-wrap items-center gap-x-4 gap-y-2 py-3"
              >
                <div class="min-w-0 flex-1 basis-64">
                  <p class="text-text flex flex-wrap items-center gap-2 text-sm font-semibold">
                    {t(f.titulo)}
                    {f.estado ? <Badge tone={f.estado.tone}>{f.estado.label}</Badge> : null}
                  </p>
                  <p class="text-text-muted mt-0.5 text-sm leading-snug">{t(f.descripcion)}</p>
                  {/* El detalle solo cuando dice algo que la descripción no: «responde
                      hasta el 14 de marzo», «empieza el 2 de agosto». Apagada, la
                      etiqueta ya lo dice todo. */}
                  {f.estado?.detail && f.estado.tone !== 'neutral' ? (
                    <p class="text-text mt-0.5 text-sm leading-snug">{f.estado.detail}</p>
                  ) : null}
                </div>
                {f.extra ? (
                  <div class="basis-full">{f.extra}</div>
                ) : f.control ? (
                  <div class="max-w-full shrink-0">{f.control}</div>
                ) : f.accion ? (
                  <Button
                    size="sm"
                    variant="secondary"
                    class="shrink-0"
                    // El rótulo solo («Gestionar») se repite en varias filas: el nombre
                    // accesible dice QUÉ se gestiona, como lo diría quien lo ve al lado.
                    aria-label={`${t(f.accion)}: ${t(f.titulo)}`}
                    {...(f.ajuste === 'mail-clients'
                      ? { trailingIcon: <Icon name="arrowUpRight" size={14} /> }
                      : {})}
                    onClick={() => onOpen(f.ajuste as AjusteMail)}
                  >
                    {t(f.accion)}
                  </Button>
                ) : null}
              </li>
            ))}
          </ul>
        </SettingsSection>
      ))}
    </SettingsShell>
  );
}
