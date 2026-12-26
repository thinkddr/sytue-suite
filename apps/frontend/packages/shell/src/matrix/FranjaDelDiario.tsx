/* SPDX-License-Identifier: Apache-2.0 */
/**
 * LO QUE EL DIARIO DE DRIVE NO HA SUBIDO TODAVÍA (ADR 0086).
 *
 * Una subida al Drive de la bóveda deja en el diario del dispositivo su intención y el
 * fichero ya cifrado antes de publicar nada, y la termina cualquier reanudación: la de
 * Drive al abrirse y la de las apps que consumen su bóveda (Photos, la ofimática), que
 * también lo reanudan al abrirlo (`openConsumerPrivateDrive`, `diario`). Lo que una
 * reanudación deja sin subir se dice aquí, igual en todas:
 *
 * - lo que paró una fusión de la organización no es un fallo: el texto de la puerta
 *   (`avisoDeFusion`), sin tono de error, con sus nombres, «Reintentar» para cuando
 *   acabe y «Ocultar», que no borra nada;
 * - lo que paró otra cosa, en rojo, con sus nombres, «Reintentar» y «Ocultar».
 *
 * Antes solo Drive tenía esta franja, en su explorador; Photos y la ofimática reanudaban
 * el diario en silencio y nadie sabía qué seguía sin subir. Drive la importa de aquí con
 * sus propios textos y le suma lo que espera con su fichero (`enEspera`); las demás usan
 * los del catálogo común, que dicen que es de Drive. Los textos salen de un idioma o de
 * la `t` de la app (`textosDelDiario`): el editor de la ofimática solo tiene su `t`, que
 * ya traduce las claves comunes.
 *
 * «Ocultar» recuerda con qué se ocultó: si eso cambia (algo más espera, o falla otra
 * cosa aunque se llame igual), vuelve; y vuelve al montar la franja otra vez. Nadie se
 * queda sin saber que algo sigue sin subir.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { translate, type Locale, type Translate } from '@sytue/i18n';
import type { DiarioDeDrive, SubidaPendiente } from '@sytue/offline/vault/drive';
import { Button, cx, type ToastInput } from '@sytue/ui';

/** Lo que hay que decir del diario, ya en nombres. */
export interface LineasDelDiario {
  /** Lo que espera a que acabe la fusión, con sus nombres juntos; vacío si no hay nada. */
  readonly espera: string;
  /**
   * Si hay que decir un fallo en rojo: sus nombres (vacío si ninguna entrada se dejó
   * leer) y la clave con que se recuerda lo ocultado, que cuenta las entradas: con dos
   * del mismo nombre, o sin nombre, que falle una más también se ve.
   */
  readonly fallo: { readonly nombres: string; readonly clave: string } | null;
}

/**
 * Las líneas de la franja para lo que dejó la última reanudación. `enEspera` son los
 * nombres de lo que espera con su fichero fuera del diario (las subidas de Drive que
 * chocaron con la fusión antes de llegar a él): van delante. Una subida está en un solo
 * sitio, así que no se empareja nada.
 */
export function lineasDelDiario(
  diario: { readonly pendientes: readonly SubidaPendiente[]; readonly uploadFailed: boolean },
  enEspera: readonly string[] = [],
): LineasDelDiario {
  const espera = [
    ...enEspera,
    ...diario.pendientes.filter((p) => p.fusion && p.nombre).map((p) => p.nombre),
  ].join(', ');
  const fallidos = diario.pendientes.filter((p) => !p.fusion);
  const nombres = fallidos
    .filter((p) => p.nombre)
    .map((p) => p.nombre)
    .join(', ');
  return {
    espera,
    fallo: diario.uploadFailed ? { nombres, clave: `${fallidos.length}|${nombres}` } : null,
  };
}

/** Los textos de la franja. `espera` pone los nombres de lo que espera en su frase. */
export interface TextosDelDiario {
  /** El de la puerta cuando hay una fusión en curso (`vault.releaseMerging`). */
  readonly fusion: string;
  readonly reintentar: string;
  readonly ocultar: string;
  readonly fallo: string;
  readonly espera: (nombres: string) => string;
}

/**
 * Los textos de los avisos (`avisosDelDiario`): los de la franja y el de lo que no
 * terminó, dicho como subida ANTERIOR, que es lo que es para quien acaba de guardar.
 */
export interface TextosDeLosAvisos extends TextosDelDiario {
  readonly falloAnterior: string;
}

/**
 * Los del catálogo común, para las apps que no son Drive: dicen que es de Drive. Con un
 * idioma o con la `t` de la app, si traduce las claves comunes.
 */
export function textosDelDiario(idioma: Locale | Translate): TextosDeLosAvisos {
  const t: Translate =
    typeof idioma === 'function' ? idioma : (clave, vars) => translate(idioma, clave, vars);
  return {
    fusion: t('vault.releaseMerging'),
    reintentar: t('action.retry'),
    ocultar: t('action.hide'),
    fallo: t('vault.driveUploadFailed'),
    falloAnterior: t('vault.driveEarlierUploadFailed'),
    espera: (nombres) => t('vault.driveUploadsPending', { names: nombres }),
  };
}

/**
 * Lo mismo en avisos, para la app que abre el Drive un momento y lo cierra (guardar un
 * documento): lo que espera a la fusión con el tono de `avisoDeFusion` (sin error), y lo
 * que no terminó, como subida anterior y sin rojo.
 *
 * Sin rojo porque llega justo detrás del aviso del guardado, que pudo salir bien: un
 * «No se pudo subir a Drive.» ahí, y más sin nombre (una entrada que no se deja leer), se
 * leía como que el documento no se había guardado. Y es anterior siempre: la reanudación
 * de abrir corre antes que el guardado, en la misma cola, así que nunca es lo de ahora.
 *
 * `yaDicho` son las líneas de los últimos avisos que se dieron en esa app: lo que no ha
 * cambiado desde entonces no se repite. Los avisos no tienen «Ocultar», y una entrada que
 * no termina nunca se quedaría en el diario (en la duda no se borra) avisando en cada
 * guardado. Lo nuevo, o lo que vuelve tras irse, sí se dice: la misma regla que el
 * «Ocultar» de la franja.
 */
export function avisosDelDiario(
  lineas: LineasDelDiario,
  textos: TextosDeLosAvisos,
  yaDicho?: LineasDelDiario | null,
): ToastInput[] {
  const avisos: ToastInput[] = [];
  if (lineas.espera && lineas.espera !== yaDicho?.espera)
    avisos.push({ tone: 'info', title: textos.fusion, description: textos.espera(lineas.espera) });
  if (lineas.fallo && lineas.fallo.clave !== yaDicho?.fallo?.clave)
    avisos.push({
      tone: 'warning',
      title: textos.falloAnterior,
      ...(lineas.fallo.nombres ? { description: lineas.fallo.nombres } : {}),
    });
  return avisos;
}

export function FranjaDelDiario({
  lineas,
  ocupado,
  esperaDisponible = true,
  alReintentarEspera,
  alReintentarFallo,
  textos,
  class: clase,
}: {
  lineas: LineasDelDiario;
  /** Mientras se sube o se reanuda: los «Reintentar» no hacen nada. */
  ocupado: boolean;
  /**
   * Si el «Reintentar» de lo que espera puede hacer algo ya. En Drive, hasta que abre la
   * carpeta, subir no hace nada: el botón no puede parecer que funciona.
   */
  esperaDisponible?: boolean;
  alReintentarEspera: () => void;
  alReintentarFallo: () => void;
  /** Los de la app, o los del catálogo común (`textosDelDiario`). */
  textos: TextosDelDiario;
  class?: string;
}): JSX.Element | null {
  const [ocultaCon, setOcultaCon] = useState<string | null>(null);
  const [falloOcultoCon, setFalloOcultoCon] = useState<string | null>(null);
  const { espera, fallo } = lineas;
  const conEspera = espera !== '' && ocultaCon !== espera;
  const falloVisible = fallo !== null && falloOcultoCon !== fallo.clave ? fallo : null;
  if (!conEspera && !falloVisible) return null;
  return (
    <>
      {conEspera ? (
        <div class={cx('text-text-muted text-sm', clase)} role="status" data-drive-en-espera>
          <p>
            {textos.fusion}{' '}
            <Button
              variant="ghost"
              disabled={ocupado || !esperaDisponible}
              onClick={alReintentarEspera}
            >
              {textos.reintentar}
            </Button>{' '}
            <Button variant="ghost" onClick={() => setOcultaCon(espera)}>
              {textos.ocultar}
            </Button>
          </p>
          <p class="truncate" title={textos.espera(espera)} data-drive-en-espera-nombres>
            {textos.espera(espera)}
          </p>
        </div>
      ) : null}
      {falloVisible ? (
        <div class={cx('text-danger-text text-sm', clase)} role="alert" data-drive-subida-fallida>
          <p>
            {textos.fallo}{' '}
            <Button variant="ghost" disabled={ocupado} onClick={alReintentarFallo}>
              {textos.reintentar}
            </Button>{' '}
            <Button variant="ghost" onClick={() => setFalloOcultoCon(falloVisible.clave)}>
              {textos.ocultar}
            </Button>
          </p>
          {falloVisible.nombres ? (
            <p class="truncate" title={falloVisible.nombres} data-drive-subida-fallida-nombres>
              {falloVisible.nombres}
            </p>
          ) : null}
        </div>
      ) : null}
    </>
  );
}

const SIN_NADA: LineasDelDiario = { espera: '', fallo: null };

/**
 * El diario de Drive de una app que lo tiene abierto (`ConsumerPrivateDrive.diario`):
 * sus líneas, al día con cada reanudación (el evento `change`), y «Reintentar», que lo
 * reanuda otra vez. Lo que no termine sigue en el diario: aquí no se borra nada.
 */
export function useDiarioDeDrive(diario: DiarioDeDrive | null | undefined): {
  lineas: LineasDelDiario;
  ocupado: boolean;
  reanudar: () => Promise<void>;
} {
  const [, repintar] = useState(0);
  const [ocupado, setOcupado] = useState(false);
  useEffect(() => {
    if (!diario) return;
    const alCambiar = () => repintar((n) => n + 1);
    diario.events.addEventListener('change', alCambiar);
    // La reanudación que se lanzó al abrir puede haber acabado antes de escuchar.
    alCambiar();
    return () => diario.events.removeEventListener('change', alCambiar);
  }, [diario]);
  const reanudar = useCallback(async () => {
    if (!diario) return;
    setOcupado(true);
    try {
      // Lo que no termine queda en `pendientes`, y la franja lo dice: no hay más que hacer.
      await diario.resume().catch(() => {});
    } finally {
      setOcupado(false);
    }
  }, [diario]);
  return { lineas: diario ? lineasDelDiario(diario) : SIN_NADA, ocupado, reanudar };
}

/** La franja de una app que tiene abierto el Drive de la bóveda (Photos, CertiPDF). */
export function FranjaDelDiarioDeDrive({
  diario,
  textos,
  alReanudar,
  class: clase,
}: {
  diario: DiarioDeDrive | null | undefined;
  textos: TextosDelDiario;
  /** Tras cada «Reintentar»: lo publicado ya está en el Drive y la app puede releerlo. */
  alReanudar?: () => void;
  class?: string;
}): JSX.Element | null {
  const { lineas, ocupado, reanudar } = useDiarioDeDrive(diario);
  const reintentar = () => void reanudar().then(() => alReanudar?.());
  return (
    <FranjaDelDiario
      lineas={lineas}
      ocupado={ocupado}
      alReintentarEspera={reintentar}
      alReintentarFallo={reintentar}
      textos={textos}
      {...(clase === undefined ? {} : { class: clase })}
    />
  );
}
