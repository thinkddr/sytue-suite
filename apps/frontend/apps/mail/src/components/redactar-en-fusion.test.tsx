/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con el buzón en la bóveda, enviar y guardar en Borradores escriben en ella, y una
 * fusión de la organización cierra esas escrituras hasta que acaba (503
 * `private_storage_admission_closed` → `PqVaultError('merging')`). No es un fallo del
 * correo: el redactor lo dice como la puerta de la bóveda, sin rojo, y no se cierra,
 * así que lo escrito sigue en pantalla para enviarlo cuando acabe. La excepción es el
 * correo que llegó a prepararse (`SEND_AFTER_MERGE`): ya está pedido y sale solo, así
 * que se cierra como tras enviar.
 *
 * Y lo que el envío por la bóveda deja a medias por otras causas: preparado y sin
 * confirmar (puede que ya haya salido), rechazado tal cual por un servidor, cancelado
 * mientras tanto, o un guardado o un envío en curso al pulsar Escape. Ejecutar:
 * `bun test`.
 */
import { GlobalRegistrator } from '@happy-dom/global-registrator';
import { afterEach, expect, spyOn, test } from 'bun:test';
import { render } from 'preact';
import { act } from 'preact/test-utils';

if (typeof document === 'undefined') GlobalRegistrator.register({ url: 'https://sytue.test/mail' });
else
  (window as unknown as { happyDOM?: { setURL: (url: string) => void } }).happyDOM?.setURL(
    'https://sytue.test/mail',
  );
process.env.BASE_URL ??= '/mail/';

const { I18nProvider } = await import('@sytue/i18n/preact');
const { catalogs } = await import('@sytue/i18n');
const { ToastProvider } = await import('@sytue/ui');
const { ComposeModal } = await import('./ComposeModal.js');
const { CorreoEnBovedaContext, EnvioCancelado, PrivateMailApiContext } =
  await import('../client/privateMailApi.js');
const { PqVaultError } = await import('@sytue/offline/vault');
const { es } = await import('../i18n/messages/es.js');
const { LocalComposeDraftStore } = await import('../client/local-draft.js');
const { MailHttpError, SEND_AFTER_MERGE, SEND_CANCELED, SEND_REJECTED, SEND_UNCONFIRMED } =
  await import('../client/mailApi.js');
/** Lo que dice el API cuando se preparó y la fusión solo no dejó confirmarlo. */
const pedido = () => new MailHttpError(202, SEND_AFTER_MERGE);
type PrivateMailApi = NonNullable<Parameters<typeof PrivateMailApiContext.Provider>[0]['value']>;

const FUSION = catalogs.es['vault.releaseMerging'];

const espías: { mockRestore: () => void }[] = [];
/**
 * Donde se pintó cada redactor. Hay que desmontarlos uno a uno: `render(null,
 * document.body)` no desmonta lo pintado en un hijo, y el redactor de una prueba seguía
 * vivo en la siguiente, con su salvaguarda en el dispositivo escribiendo en el hueco
 * espiado de otra.
 */
const pintados: HTMLElement[] = [];
afterEach(() => {
  for (const host of pintados.splice(0)) render(null, host);
  render(null, document.body);
  document.body.innerHTML = '';
  for (const e of espías.splice(0)) e.mockRestore();
});

/**
 * La copia cifrada del dispositivo, que en happy-dom no hay (sin IndexedDB): un único
 * hueco por persona, como el de verdad, para ver qué hace el redactor cuando SÍ hay
 * dónde guardar. Devuelve lo que se escribió en él.
 */
function conCopiaLocal(): { escrito: () => unknown } {
  let hueco: unknown = null;
  espías.push(
    spyOn(LocalComposeDraftStore.prototype, 'read').mockImplementation(async () => null),
    spyOn(LocalComposeDraftStore.prototype, 'write').mockImplementation(async (d) => {
      hueco = d;
    }),
    spyOn(LocalComposeDraftStore.prototype, 'delete').mockImplementation(async () => {
      hueco = null;
    }),
  );
  return { escrito: () => hueco };
}

async function hasta(listo: () => boolean): Promise<void> {
  for (let i = 0; i < 200 && !listo(); i++)
    await act(async () => {
      await new Promise((r) => setTimeout(r, 5));
    });
  if (!listo()) throw new Error('la condición no se cumplió a tiempo');
}

async function redactar(
  enviar: () => Error = () => new PqVaultError('merging'),
  guardar: () => Error = () => new PqVaultError('merging'),
  /** Si se da, es el `sendEmail` del API (en vez de fallar siempre con `enviar`). */
  enviarCon?: (input: unknown, intent?: { operation: string }) => Promise<unknown>,
  /** Lo demás del API que cambie la prueba (cancelar, guardar…). */
  resto: Partial<Record<keyof PrivateMailApi, unknown>> = {},
  /** Lo demás del redactor que cambie la prueba (un borrador reabierto…). */
  props: Partial<Parameters<typeof ComposeModal>[0]> = {},
): Promise<{ cerrado: () => boolean; pedidas: string[]; cerrar: () => Promise<void> }> {
  let cerrado = false;
  const pedidas: string[] = [];
  const fusion =
    (que: string, error: () => Error = () => new PqVaultError('merging')) =>
    () => {
      pedidas.push(que);
      return Promise.reject(error());
    };
  const api = {
    sendEmail: enviarCon ?? fusion('send', enviar),
    saveDraft: fusion('draft', guardar),
    deleteDraft: fusion('delete'),
    cancelScheduled: fusion('cancel'),
    forgetSend: () => {},
    ...resto,
  } as unknown as PrivateMailApi;
  const host = document.createElement('div');
  document.body.appendChild(host);
  pintados.push(host);
  // Como lo monta MailApp: cerrar no lo desmonta, lo vuelve a pintar con `open` en falso.
  const pintar = (abierto: boolean) =>
    render(
      <I18nProvider locale="es">
        <ToastProvider>
          <CorreoEnBovedaContext.Provider value>
            <PrivateMailApiContext.Provider value={api}>
              <ComposeModal
                locale="es"
                open={abierto}
                ownerId="ana"
                initial={{ to: 'luis@example.com', subject: 'Presupuesto', body: 'Qué tal' }}
                draftMailboxId="drafts"
                onClose={() => (cerrado = true)}
                {...props}
              />
            </PrivateMailApiContext.Provider>
          </CorreoEnBovedaContext.Provider>
        </ToastProvider>
      </I18nProvider>,
      host,
    );
  await act(async () => pintar(true));
  await hasta(() => botón(es['compose.send']) !== undefined);
  return { cerrado: () => cerrado, pedidas, cerrar: () => act(async () => pintar(false)) };
}

function botón(etiqueta: string): HTMLButtonElement | undefined {
  return [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.getAttribute('aria-label') === etiqueta || b.textContent?.trim() === etiqueta,
  );
}

/** Un rechazo del núcleo como lo da el puerto: `crypto_rejected` y su motivo aparte. */
function rechazo(motivo: string): Error {
  const e = new Error('crypto_rejected');
  Object.defineProperty(e, 'coreReason', { value: motivo });
  return e;
}

const avisos = (tono: string): string[] =>
  [...document.querySelectorAll(`[data-toast="${tono}"]`)].map((x) => x.textContent ?? '');

// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando el texto de la puerta; en pantalla, un aviso `danger` «No se pudo
// enviar el correo».
test('enviar durante una fusión se avisa como la puerta, sin rojo, y no cierra el redactor', async () => {
  const r = await redactar();
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('info').some((x) => x.includes(FUSION)));
  expect(r.pedidas).toEqual(['send']);
  expect(avisos('danger')).toEqual([]);
  expect(r.cerrado()).toBe(false);
  expect(document.querySelector<HTMLInputElement>('#compose-subject')?.value).toBe('Presupuesto');
});

// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando el texto de la puerta; en pantalla, un aviso `danger` «No se pudo
// guardar el borrador».
test('guardar el borrador durante una fusión se avisa como la puerta, sin rojo', async () => {
  const r = await redactar();
  await act(async () => botón(es['compose.saveDraft'])?.click());
  await hasta(() => avisos('info').some((x) => x.includes(FUSION)));
  expect(r.pedidas).toEqual(['draft']);
  expect(avisos('danger')).toEqual([]);
  // Aquí no hay dónde guardarlo en el dispositivo (sin IndexedDB): no se cierra.
  expect(r.cerrado()).toBe(false);
});

// Con la copia del dispositivo disponible, «Guardar borrador» durante una fusión NO
// cierra: esa copia es un único hueco por persona que pisa el siguiente redactor y
// borra el siguiente guardado en Borradores, y lo escrito se perdía sin que nadie lo
// dijera. Se queda en pantalla, con el aviso de la puerta.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toBe
// (expected)» con el redactor cerrado (`true`).
test('con copia local, guardar el borrador durante una fusión no cierra el redactor', async () => {
  const copia = conCopiaLocal();
  const r = await redactar();
  await act(async () => botón(es['compose.saveDraft'])?.click());
  await hasta(() => avisos('info').some((x) => x.includes(FUSION)));
  expect(r.pedidas).toEqual(['draft']);
  expect(avisos('danger')).toEqual([]);
  expect(r.cerrado()).toBe(false);
  expect(document.querySelector<HTMLInputElement>('#compose-subject')?.value).toBe('Presupuesto');
  // La copia contra un cierre forzado se sigue haciendo, como siempre.
  expect(copia.escrito()).toMatchObject({ subject: 'Presupuesto' });
});

// Escape (o clic fuera) durante una fusión tampoco cierra: no hay Borradores donde
// dejarlo, y la X, que pregunta, es la forma de irse sin guardar.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toBe
// (expected)» con el redactor cerrado (`true`).
test('cerrar con Escape durante una fusión no cierra el redactor', async () => {
  conCopiaLocal();
  const r = await redactar();
  await act(async () => {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });
  await hasta(() => avisos('info').some((x) => x.includes(FUSION)));
  expect(r.pedidas).toEqual(['draft']);
  expect(avisos('danger')).toEqual([]);
  expect(r.cerrado()).toBe(false);
});

// Sin almacén local (en happy-dom no hay IndexedDB) y con otro fallo al guardar en
// Borradores, Escape tampoco cierra: lo escrito no queda en ningún sitio, y se dice en
// rojo. Antes solo la fusión lo dejaba abierto, y un 500 al guardar lo cerraba igual.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando el aviso en rojo; el redactor se había cerrado sin decir nada.
test('sin almacén local, otro fallo al guardar no cierra con Escape y se dice en rojo', async () => {
  const r = await redactar(undefined, () => new Error('500'));
  await act(async () => {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });
  await hasta(() => avisos('danger').some((x) => x.includes(es['compose.draftFailed'])));
  expect(r.pedidas).toEqual(['draft']);
  expect(r.cerrado()).toBe(false);
  expect(document.querySelector<HTMLInputElement>('#compose-subject')?.value).toBe('Presupuesto');
});

// Si el correo quedó preparado y la fusión solo no dejó confirmarlo, ya está pedido y
// sale solo cuando acaba (`SEND_AFTER_MERGE`): el redactor se cierra como tras enviar,
// sin copia en el dispositivo, y no dice «inténtalo cuando termine». Antes seguía
// abierto con ese texto, y cada pulsación era otro correo que también salía.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió
// a tiempo» esperando el aviso de que saldrá.
test('enviar con el correo ya pedido durante una fusión cierra y dice que saldrá', async () => {
  const copia = conCopiaLocal();
  const r = await redactar(pedido);
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('info').some((x) => x.includes(es['compose.sendAfterMerge'])));
  expect(r.pedidas).toEqual(['send']);
  expect(avisos('danger')).toEqual([]);
  expect(document.body.textContent).not.toContain(FUSION);
  expect(r.cerrado()).toBe(true);
  expect(copia.escrito()).toBeNull();
});

// Programar, igual: preparado para esa hora, queda programado cuando acaba la fusión.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió
// a tiempo» esperando el aviso de que quedará programado.
test('programar con el envío ya pedido durante una fusión cierra y dice que quedará programado', async () => {
  conCopiaLocal();
  const r = await redactar(pedido);
  await act(async () => botón(es['compose.schedule'])?.click());
  const campo = document.querySelector<HTMLInputElement>('#compose-schedule-at')!;
  const mañana = new Date(Date.now() + 86_400_000);
  const local = new Date(mañana.getTime() - mañana.getTimezoneOffset() * 60_000)
    .toISOString()
    .slice(0, 16);
  await act(async () => {
    campo.value = local;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  const programar = [...document.querySelectorAll<HTMLButtonElement>('button')].filter(
    (b) => b.textContent?.trim() === es['compose.schedule'],
  );
  await act(async () => programar.at(-1)?.click());
  await hasta(() => avisos('info').some((x) => x.includes(es['compose.scheduleAfterMerge'])));
  expect(r.pedidas).toEqual(['send']);
  expect(avisos('danger')).toEqual([]);
  expect(r.cerrado()).toBe(true);
});

/** Una promesa que la prueba resuelve o rechaza cuando quiere. */
function diferido<T>(): {
  promesa: Promise<T>;
  resolver: (v: T) => void;
  rechazar: (e: unknown) => void;
} {
  let resolver!: (v: T) => void;
  let rechazar!: (e: unknown) => void;
  const promesa = new Promise<T>((ok, ko) => {
    resolver = ok;
    rechazar = ko;
  });
  return { promesa, resolver, rechazar };
}

const campos = () => document.querySelector<HTMLElement>('[data-compose-campos]');
const asunto = () => document.querySelector<HTMLInputElement>('#compose-subject')!;
async function escribirAsunto(texto: string): Promise<void> {
  await act(async () => {
    asunto().value = texto;
    asunto().dispatchEvent(new Event('input', { bubbles: true }));
  });
}
async function escape(): Promise<void> {
  await act(async () => {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  });
}
/** El botón de confirmar del diálogo de descartar (la papelera se llama igual). */
const confirmarDescartar = () =>
  [...document.querySelectorAll<HTMLButtonElement>('button')]
    .filter((b) => b.textContent?.trim() === es['compose.discardConfirm'])
    .at(-1);

// Preparado y sin confirmar por otra cosa que una fusión (`SEND_UNCONFIRMED`): puede que
// ya haya salido, y se dice así, en ámbar, también en el propio redactor. Lo escrito ya
// no se puede tocar (`inert`): lo preparado no cambia, y lo corregido se perdía al
// confirmar, con «Correo enviado» y el borrador corregido borrado. Escape no lo cierra
// (dejaría un borrador de lo que está saliendo), y «Reintentar» vuelve a confirmar con
// la MISMA operación, que no lo manda dos veces.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toBe
// (expected)» con los campos sin `inert` (`false`) tras el aviso de que puede que ya
// haya salido.
test('enviado sin confirmar: lo dice como es, no deja tocar lo escrito y reintenta lo mismo', async () => {
  const intentos: (string | undefined)[] = [];
  const r = await redactar(undefined, undefined, (_input, intent) => {
    intentos.push(intent?.operation);
    return intentos.length === 1
      ? Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED))
      : Promise.resolve({ ok: true, id: intent?.operation, releaseAt: '0001-01-01T00:00:00Z' });
  });
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').some((x) => x.includes(es['compose.sendUnconfirmedBody'])));
  expect(avisos('warning').join()).toContain(es['compose.sendUnconfirmed']);
  expect(avisos('danger')).toEqual([]);
  expect(r.cerrado()).toBe(false);
  expect(campos()?.hasAttribute('inert')).toBe(true);
  expect(document.querySelector('[data-compose-preparado]')?.textContent).toContain(
    es['compose.sendUnconfirmedBody'],
  );

  await escape();
  expect(r.cerrado()).toBe(false);
  expect(r.pedidas).toEqual([]);

  await act(async () => botón(es['common.retry'])?.click());
  await hasta(() => r.cerrado());
  expect(intentos).toHaveLength(2);
  expect(intentos[0]).toBeString();
  expect(intentos[1]).toBe(intentos[0]);
  expect(avisos('success').some((x) => x.includes(es['compose.sent']))).toBe(true);
});

// «Guardar borrador» con algo preparado sin confirmar tampoco guarda ni cierra: dejaría
// en Borradores una copia de lo que puede que ya haya salido. Repite el aviso.
//
// VISTO EN ROJO (2026-12-14), quitando a mano esa guarda de `handleSaveClick`: «la
// condición no se cumplió a tiempo» esperando el segundo aviso.
test('guardar el borrador con algo preparado sin confirmar repite el aviso y no guarda', async () => {
  const r = await redactar(undefined, undefined, () =>
    Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED)),
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  await act(async () => botón(es['compose.saveDraft'])?.click());
  await hasta(() => avisos('warning').length === 2);
  expect(r.pedidas).toEqual([]);
  expect(r.cerrado()).toBe(false);
});

// Programado y sin confirmar se dice con su texto: puede que ya esté programado, y
// volver a intentarlo no lo programa dos veces.
//
// VISTO EN ROJO (2026-12-14), diciendo siempre el texto de enviar en
// `avisarSinConfirmar`: «la condición no se cumplió a tiempo» esperando el de programar.
test('programar sin confirmar lo dice con el texto de programar', async () => {
  await redactar(undefined, undefined, () =>
    Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED)),
  );
  await act(async () => botón(es['compose.schedule'])?.click());
  const campo = document.querySelector<HTMLInputElement>('#compose-schedule-at')!;
  const mañana = new Date(Date.now() + 86_400_000);
  const local = new Date(mañana.getTime() - mañana.getTimezoneOffset() * 60_000)
    .toISOString()
    .slice(0, 16);
  await act(async () => {
    campo.value = local;
    campo.dispatchEvent(new Event('input', { bubbles: true }));
  });
  const programar = [...document.querySelectorAll<HTMLButtonElement>('button')].filter(
    (b) => b.textContent?.trim() === es['compose.schedule'],
  );
  await act(async () => programar.at(-1)?.click());
  await hasta(() =>
    avisos('warning').some((x) => x.includes(es['compose.scheduleUnconfirmedBody'])),
  );
  expect(avisos('warning').join()).not.toContain(es['compose.sendUnconfirmedBody']);
});

// Un servidor que lo rechaza tal cual (el «De» que ya no vale) no es «sin confirmar»:
// se cancela lo preparado, y solo entonces se dice en rojo que no salió, con el porqué,
// y se deja corregir. Lo corregido sale con OTRA operación: la de antes, con otro
// contenido, el núcleo la rechazaría.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con ninguna cancelación (`[]`) donde se esperaba la de la operación.
test('rechazado tal cual: lo cancela, lo dice en rojo con el porqué y deja corregir', async () => {
  const intentos: (string | undefined)[] = [];
  const cancelados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      intentos.push(intent?.operation);
      return intentos.length === 1
        ? Promise.reject(new MailHttpError(403, SEND_REJECTED))
        : Promise.resolve({ ok: true, id: intent?.operation, releaseAt: '0001-01-01T00:00:00Z' });
    },
    {
      cancelScheduled: (id: string) => {
        cancelados.push(id);
        return Promise.resolve({ canceled: true });
      },
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').some((x) => x.includes(es['compose.sendForbidden'])));
  expect(cancelados).toEqual([intentos[0]!]);
  expect(avisos('danger').join()).toContain(es['compose.sendFailed']);
  expect(avisos('warning')).toEqual([]);
  expect(campos()?.hasAttribute('inert')).toBe(false);

  await escribirAsunto('Presupuesto corregido');
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => r.cerrado());
  expect(intentos).toHaveLength(2);
  expect(intentos[1]).not.toBe(intentos[0]);
});

// Si no se puede cancelar, no se sabe si salió: se dice como lo que no se pudo
// confirmar, y lo escrito no se toca.
//
// VISTO EN ROJO (2026-12-14), diciéndolo en rojo aunque la cancelación fallara:
// «la condición no se cumplió a tiempo» esperando el aviso de que puede que ya haya
// salido.
test('rechazado y sin poder cancelarlo: se dice sin confirmar', async () => {
  const r = await redactar(
    undefined,
    undefined,
    () => Promise.reject(new MailHttpError(403, SEND_REJECTED)),
    { cancelScheduled: () => Promise.reject(new Error('crypto_rejected')) },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').some((x) => x.includes(es['compose.sendUnconfirmedBody'])));
  expect(avisos('danger')).toEqual([]);
  expect(campos()?.hasAttribute('inert')).toBe(true);
  expect(r.cerrado()).toBe(false);
});

// Cancelado mientras tanto (desde «Programados» u otro dispositivo): al reintentar, el
// núcleo da el recibo cancelado. No salió: decir «Correo enviado» y quitar el borrador
// era falso. Se dice, y lo escrito vuelve a poderse tocar.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando el aviso de «Envío cancelado».
test('cancelado mientras tanto: lo dice y no se cierra como enviado', async () => {
  let n = 0;
  const r = await redactar(undefined, undefined, () =>
    Promise.reject(
      new MailHttpError(++n === 1 ? 202 : 409, n === 1 ? SEND_UNCONFIRMED : SEND_CANCELED),
    ),
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  await act(async () => botón(es['common.retry'])?.click());
  await hasta(() => avisos('info').some((x) => x.includes(es['scheduled.canceled'])));
  expect(avisos('success')).toEqual([]);
  expect(r.cerrado()).toBe(false);
  expect(campos()?.hasAttribute('inert')).toBe(false);
});

// Descartar (la X) con algo preparado sin confirmar lo cancela antes de cerrar: cerrar
// sin más lo dejaba saliendo por su cuenta aunque la persona lo quisiera tirar.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con ninguna cancelación (`[]`).
test('descartar con algo preparado sin confirmar lo cancela antes de cerrar', async () => {
  const cancelados: string[] = [];
  let operacion: string | undefined;
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      operacion = intent?.operation;
      return Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED));
    },
    {
      cancelScheduled: (id: string) => {
        cancelados.push(id);
        return Promise.resolve({ canceled: true });
      },
      deleteDraft: () => Promise.resolve(),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  await act(async () => botón(catalogs.es['ui.close'])?.click());
  await hasta(() => confirmarDescartar() !== undefined);
  await act(async () => confirmarDescartar()?.click());
  await hasta(() => r.cerrado());
  expect(cancelados).toEqual([operacion!]);
  expect(avisos('success').join()).toContain(es['scheduled.canceled']);
});

// Tras un fallo al preparar que no es la fusión, reintentar SIN cambiar nada usa la
// misma operación (el núcleo pudo dejarla escrita, y solo se completa con lo mismo); si
// se corrige algo, es otra, y la de antes se suelta.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).not.toBe
// (expected)» con la misma operación tras corregir el asunto.
//
// La de antes, antes de soltarla, se cancela (ver «respuesta perdida al preparar»): aquí
// el núcleo no la conoce (`no_encontrado`), así que nunca llegó a prepararse y se sigue.
// VISTO EN ROJO (2026-12-14), sin seguir ante `no_encontrado`: «la condición no se
// cumplió a tiempo» esperando el tercer aviso.
test('reintentar tras un fallo usa la misma operación, y otra si se corrigió', async () => {
  const intentos: (string | undefined)[] = [];
  const soltados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      intentos.push(intent?.operation);
      return Promise.reject(new Error('crypto_rejected'));
    },
    {
      forgetSend: (intent: { operation: string }) => soltados.push(intent.operation),
      cancelScheduled: () => Promise.reject(rechazo('mail.no_encontrado')),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 2);
  expect(intentos[1]).toBe(intentos[0]);

  await escribirAsunto('Presupuesto corregido');
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 3);
  expect(intentos[2]).not.toBe(intentos[0]);
  expect(soltados).toEqual([intentos[0]!]);
  expect(r.cerrado()).toBe(false);
});

// Lo que el API guarda de un envío que no salió (lo compuesto, que con adjuntos pesa) es
// para reintentarlo con lo mismo. Cerrado el redactor ya no se va a reintentar: se suelta
// al cerrar, y no al volver a abrirlo, que puede no pasar.
//
// VISTO EN ROJO (2026-12-14), sin soltarlo al cerrar: «expect(received).toEqual(expected)»
// con `[]` donde se esperaba la operación.
//
// Con un fallo del API (`MailHttpError`), que dice lo que pasó: uno sin código al preparar
// es dudoso, y cerrar lo cancela antes (ver «cerrar con un intento dudoso…»).
test('cerrar el redactor suelta lo que el API guardaba de un envío que no salió', async () => {
  const intentos: string[] = [];
  const soltados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      intentos.push(intent!.operation);
      return Promise.reject(new MailHttpError(500));
    },
    {
      forgetSend: (intent: { operation: string }) => soltados.push(intent.operation),
      saveDraft: () => Promise.resolve({ id: 'b1' }),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await escape();
  await hasta(() => r.cerrado());
  expect(soltados).toEqual([]);
  await r.cerrar();
  expect(soltados).toEqual([intentos[0]!]);
});

// Escape con un guardado en curso esperaba a nada: cerraba enseguida, y si ese guardado
// fallaba (sin almacén local) lo escrito se perdía sin decirlo. Ahora espera a que
// acabe, guarda lo de ahora y, si no quedó en ningún sitio, no cierra y lo dice.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toBe
// (expected)» con el redactor cerrado (`true`) nada más pulsar Escape.
test('Escape con un guardado en curso espera a saber si guardó', async () => {
  const guardados: ReturnType<typeof diferido<{ id: string }>>[] = [];
  const r = await redactar(undefined, undefined, undefined, {
    saveDraft: () => {
      const d = diferido<{ id: string }>();
      guardados.push(d);
      return d.promesa;
    },
  });
  await act(async () => botón(es['compose.saveDraft'])?.click());
  expect(guardados).toHaveLength(1);
  await escape();
  expect(r.cerrado()).toBe(false);
  await act(async () => guardados[0]!.rechazar(new Error('500')));
  await hasta(() => guardados.length === 2);
  await act(async () => guardados[1]!.rechazar(new Error('500')));
  await hasta(
    () => avisos('danger').filter((x) => x.includes(es['compose.draftFailed'])).length === 2,
  );
  expect(r.cerrado()).toBe(false);
  expect(asunto().value).toBe('Presupuesto');
});

// Escape en pleno envío tampoco cierra: si el envío falla después, lo escrito tiene que
// seguir en pantalla.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toBe
// (expected)» con el redactor cerrado (`true`) nada más pulsar Escape.
test('Escape en pleno envío no cierra', async () => {
  const envio = diferido<unknown>();
  const r = await redactar(undefined, undefined, () => envio.promesa);
  await act(async () => botón(es['compose.send'])?.click());
  await escape();
  expect(r.cerrado()).toBe(false);
  await act(async () => envio.rechazar(new Error('crypto_rejected')));
  await hasta(() => avisos('danger').some((x) => x.includes(es['compose.sendFailed'])));
  expect(r.cerrado()).toBe(false);
  expect(asunto().value).toBe('Presupuesto');
});

// Se perdió la respuesta de preparar (`outbound.prepare` falló sin decir si llegó a
// quedar en el diario) y se corrigió el texto: el redactor usaba otra operación y el
// núcleo enviaba también la vieja por su cuenta (`RunOutbound`): salían dos. Ahora,
// antes de pedir la corregida, cancela la de antes; el mensaje que el núcleo devuelve a
// Borradores pasa a ser el borrador de este redactor, que se quita al enviarse.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior y sin cancelar lo dudoso:
// «expect(received).toEqual(expected)» con `["enviar 1", "enviar 2"]`, sin «cancelar 1».
//
// La copia devuelta es la versión de ANTES de corregir; lo corregido está en pantalla y
// se guarda en ella antes de seguir, o hasta la siguiente tecla solo quedaba la vieja.
// VISTO EN ROJO (2026-12-14), adoptándola sin guardar: «expect(received).toEqual
// (expected)» sin «guardar en la devuelta: Presupuesto corregido».
test('respuesta perdida al preparar y corregido: cancela la de antes antes de enviar la corregida', async () => {
  const pasos: string[] = [];
  const ops: string[] = [];
  const quitados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      ops.push(intent!.operation);
      pasos.push(`enviar ${ops.length}`);
      return ops.length === 1
        ? Promise.reject(new Error('crypto_rejected'))
        : Promise.resolve({ ok: true, id: intent?.operation, releaseAt: '0001-01-01T00:00:00Z' });
    },
    {
      cancelScheduled: (id: string) => {
        pasos.push(id === ops[0] ? 'cancelar 1' : `cancelar ${id}`);
        return Promise.resolve({ canceled: true, draftId: `outgoing_${id}` });
      },
      saveDraft: (input: { id?: string; subject: string }) => {
        pasos.push(
          input.id === `outgoing_${ops[0]}`
            ? `guardar en la devuelta: ${input.subject}`
            : `guardar en ${input.id}`,
        );
        return Promise.resolve({ id: input.id ?? 'nuevo' });
      },
      deleteDraft: (id: string) => {
        quitados.push(id);
        return Promise.resolve();
      },
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await escribirAsunto('Presupuesto corregido');
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => r.cerrado());
  expect(pasos).toEqual([
    'enviar 1',
    'cancelar 1',
    'guardar en la devuelta: Presupuesto corregido',
    'enviar 2',
  ]);
  expect(ops[1]).not.toBe(ops[0]);
  expect(quitados).toEqual([`outgoing_${ops[0]}`]);
});

// Si la de antes ya salió (el núcleo dice `demasiado_tarde`), la corregida no se envía
// sola: se dice que la anterior puede haber salido, y enviar otra vez es decidir que
// salgan las dos (otra operación, sin volver a cancelar).
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior y sin cancelar lo dudoso: «la
// condición no se cumplió a tiempo» esperando el aviso de que la versión anterior puede
// haber salido.
test('respuesta perdida y la de antes ya salió: no envía la corregida sin decirlo', async () => {
  const ops: string[] = [];
  const cancelados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      ops.push(intent!.operation);
      return ops.length === 1
        ? Promise.reject(new Error('crypto_rejected'))
        : Promise.resolve({ ok: true, id: intent?.operation, releaseAt: '0001-01-01T00:00:00Z' });
    },
    {
      cancelScheduled: (id: string) => {
        cancelados.push(id);
        return Promise.reject(rechazo('mail.demasiado_tarde'));
      },
      deleteDraft: () => Promise.resolve(),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await escribirAsunto('Presupuesto corregido');
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').some((x) => x.includes(es['compose.previousSentBody'])));
  expect(avisos('warning').join()).toContain(es['compose.previousSent']);
  expect(ops).toHaveLength(1);
  expect(r.cerrado()).toBe(false);

  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => r.cerrado());
  expect(ops).toHaveLength(2);
  expect(ops[1]).not.toBe(ops[0]);
  expect(cancelados).toEqual([ops[0]!]);
});

// Rechazado tal cual y cancelado, el núcleo devuelve el mensaje entero a Borradores
// (`outgoing_<operación>`), y el redactor tenía además el suyo: quedaban dos copias. Ahora
// adopta la devuelta y quita la suya; al enviar la corregida, se quita la adoptada.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con `[]` donde se esperaba `["b1"]`: el borrador del redactor se quedaba
// junto a la copia devuelta.
//
// La copia devuelta es lo que se compuso para ENVIAR, y eso no lleva la CCO (eml.Componer
// solo escribe `Bcc` en un borrador): adoptarla y quitar la suya sin más dejaba en
// Borradores el mensaje sin la copia oculta, y reenviarlo no llegaba a esas direcciones.
// Lo de la pantalla se guarda en la devuelta, y solo entonces se quita la suya.
// VISTO EN ROJO (2026-12-14), adoptándola sin guardar: «expect(received).toEqual
// (expected)» con `["quitar b1"]` donde se esperaba guardar antes en la devuelta con la
// CCO.
test('rechazado y cancelado: adopta la copia que volvió a Borradores', async () => {
  const ops: string[] = [];
  const pasos: string[] = [];
  const quitados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      ops.push(intent!.operation);
      return ops.length === 1
        ? Promise.reject(new MailHttpError(403, SEND_REJECTED))
        : Promise.resolve({ ok: true, id: intent?.operation, releaseAt: '0001-01-01T00:00:00Z' });
    },
    {
      cancelScheduled: (id: string) =>
        Promise.resolve({ canceled: true, draftId: `outgoing_${id}` }),
      saveDraft: (input: { id?: string; bcc?: { email: string }[] }) => {
        const cco = (input.bcc ?? []).map((d) => d.email).join();
        pasos.push(
          input.id === `outgoing_${ops[0]}` ? `guardar en la devuelta, CCO ${cco}` : 'guardar',
        );
        return Promise.resolve({ id: input.id ?? 'nuevo' });
      },
      deleteDraft: (id: string) => {
        pasos.push(`quitar ${id}`);
        quitados.push(id);
        return Promise.resolve();
      },
    },
    {
      draftId: 'b1',
      initial: {
        to: 'luis@example.com',
        bcc: 'oculta@example.com',
        subject: 'Presupuesto',
        body: 'Qué tal',
      },
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').some((x) => x.includes(es['compose.sendForbidden'])));
  expect(pasos).toEqual(['guardar en la devuelta, CCO oculta@example.com', 'quitar b1']);
  await escribirAsunto('Presupuesto corregido');
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => r.cerrado());
  expect(quitados).toEqual(['b1', `outgoing_${ops[0]}`]);
});

// Si no se puede guardar en la copia devuelta (un 500, la fusión), la suya se queda y
// sigue siendo el borrador del redactor: es la que tiene lo de la pantalla. Quedan las
// dos, como antes de adoptar (en la duda no se borra).
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con `["b1"]` donde se esperaba `[]`: quitaba la suya sin guardar nada.
test('si no se puede guardar en la copia devuelta, el borrador del redactor se queda', async () => {
  const guardados: (string | undefined)[] = [];
  const quitados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    () => Promise.reject(new MailHttpError(403, SEND_REJECTED)),
    {
      cancelScheduled: (id: string) =>
        Promise.resolve({ canceled: true, draftId: `outgoing_${id}` }),
      saveDraft: (input: { id?: string }) => {
        guardados.push(input.id);
        return guardados.length === 1
          ? Promise.reject(new Error('HTTP 500'))
          : Promise.resolve({ id: input.id ?? 'nuevo' });
      },
      deleteDraft: (id: string) => {
        quitados.push(id);
        return Promise.resolve();
      },
    },
    { draftId: 'b1' },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').some((x) => x.includes(es['compose.sendForbidden'])));
  expect(quitados).toEqual([]);
  await escape();
  await hasta(() => r.cerrado());
  expect(guardados[0]).toStartWith('outgoing_');
  expect(guardados.slice(1)).toEqual(['b1']);
  expect(quitados).toEqual([]);
});

// Cancelado mientras tanto (desde «Programados» u otro dispositivo), lo mismo: el
// borrador al que volvió es el de este redactor, y lo que se guarde después va ahí.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con `[undefined]` donde se esperaba guardar sobre `outgoing_op`.
test('cancelado mientras tanto: lo que se guarde después va a la copia devuelta', async () => {
  let n = 0;
  const guardados: (string | undefined)[] = [];
  const r = await redactar(
    undefined,
    undefined,
    () =>
      Promise.reject(
        ++n === 1 ? new MailHttpError(202, SEND_UNCONFIRMED) : new EnvioCancelado('outgoing_op'),
      ),
    {
      saveDraft: (input: { id?: string }) => {
        guardados.push(input.id);
        return Promise.resolve({ id: input.id ?? 'nuevo' });
      },
      deleteDraft: () => Promise.resolve(),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  await act(async () => botón(es['common.retry'])?.click());
  await hasta(() => avisos('info').some((x) => x.includes(es['scheduled.canceled'])));
  await escape();
  await hasta(() => r.cerrado());
  // El primero, al adoptarla (lo de la pantalla, que la devuelta puede no tener); el
  // segundo, al cerrar.
  expect(guardados).toEqual(['outgoing_op', 'outgoing_op']);
});

// Descartar con algo preparado que no se puede cancelar (el núcleo no lo acepta, el
// relevo contesta un 5xx): antes el redactor se quedaba abierto para siempre, con
// «Reintentar» y la X, y solo recargar lo liberaba. Ahora se cierra conservando el
// mensaje en Borradores y diciendo que el envío no está confirmado. No se tira nada.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando a que se cerrara.
test('descartar sin poder cancelar: cierra conservando el borrador y dice que no está confirmado', async () => {
  const guardados: unknown[] = [];
  const quitados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    () => Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED)),
    {
      cancelScheduled: () => Promise.reject(rechazo('mail.registro_correo')),
      saveDraft: (input: unknown) => {
        guardados.push(input);
        return Promise.resolve({ id: 'b1' });
      },
      deleteDraft: (id: string) => {
        quitados.push(id);
        return Promise.resolve();
      },
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  await act(async () => botón(catalogs.es['ui.close'])?.click());
  await hasta(() => confirmarDescartar() !== undefined);
  await act(async () => confirmarDescartar()?.click());
  await hasta(() => r.cerrado());
  expect(guardados).toHaveLength(1);
  expect(quitados).toEqual([]);
  expect(avisos('warning').join()).toContain(es['compose.unconfirmedKeptDraft']);
  expect(avisos('danger')).toEqual([]);
});

// Lo mismo con la papelera, y si cancelar dice que ya empezó a salir: se cierra sin
// guardar otra copia y se dice que ya no se puede cancelar. Se tira como cualquier
// descarte: también la copia del dispositivo, que si no rellenaba el siguiente
// «Redactar» con el correo que acababa de salir, como si no se hubiera enviado. Y el
// aviso no afirma que haya salido: `demasiado_tarde` también es un recibo dudoso
// (`uncertain`) o en curso, que puede no haber llegado.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando a que se cerrara. Y sobre el de la primera vuelta, que cerraba sin
// tirarla: «expect(received).toBeNull()» con la copia del dispositivo todavía escrita.
test('la papelera con lo que ya salió cierra sin guardar otra copia', async () => {
  const copia = conCopiaLocal();
  let guardados = 0;
  const r = await redactar(
    undefined,
    undefined,
    () => Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED)),
    {
      cancelScheduled: () => Promise.reject(rechazo('mail.demasiado_tarde')),
      saveDraft: () => {
        guardados++;
        return Promise.resolve({ id: 'b1' });
      },
    },
  );
  await hasta(() => copia.escrito() !== null);
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  const papelera = [...document.querySelectorAll<HTMLButtonElement>('button')].find(
    (b) => b.getAttribute('aria-label') === es['compose.discard'],
  );
  await act(async () => papelera?.click());
  // La papelera pregunta lo mismo que la X.
  await hasta(() => confirmarDescartar() !== undefined);
  await act(async () => confirmarDescartar()?.click());
  await hasta(() => r.cerrado());
  expect(guardados).toBe(0);
  expect(copia.escrito()).toBeNull();
  expect(avisos('warning').join()).toContain(es['compose.cancelTooLate']);
  expect(avisos('warning').join()).not.toContain(es['error.undoSendGone']);
});

// Con la X y «Descartar», igual, y además se quita el borrador del redactor: lo pidió
// tirar, y el mensaje está en el núcleo (Programados o Enviados), así que no se pierde.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor de la primera vuelta: «expect(received)
// .toEqual(expected)» con `[]` donde se esperaba `["b1"]`.
test('descartar lo que ya salió quita el borrador y la copia del dispositivo', async () => {
  const copia = conCopiaLocal();
  const quitados: string[] = [];
  const r = await redactar(
    undefined,
    undefined,
    () => Promise.reject(new MailHttpError(202, SEND_UNCONFIRMED)),
    {
      cancelScheduled: () => Promise.reject(rechazo('mail.demasiado_tarde')),
      deleteDraft: (id: string) => {
        quitados.push(id);
        return Promise.resolve();
      },
    },
    { draftId: 'b1' },
  );
  await hasta(() => copia.escrito() !== null);
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').length === 1);
  await act(async () => botón(catalogs.es['ui.close'])?.click());
  await hasta(() => confirmarDescartar() !== undefined);
  await act(async () => confirmarDescartar()?.click());
  await hasta(() => r.cerrado());
  expect(quitados).toEqual(['b1']);
  expect(copia.escrito()).toBeNull();
  expect(avisos('warning').join()).toContain(es['compose.cancelTooLate']);
});

// Un intento dudoso (preparar falló sin decir si llegó a quedar en el diario) puede estar
// preparado entero, y entonces `RunOutbound` lo envía por su cuenta. Descartarlo solo
// tiraba el borrador: salía un correo que la persona había tirado y creía no enviado.
// Ahora se cancela antes, como lo preparado.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con ninguna cancelación (`[]`).
test('descartar con un intento dudoso lo cancela antes de cerrar', async () => {
  const cancelados: string[] = [];
  const quitados: string[] = [];
  let operacion: string | undefined;
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      operacion = intent?.operation;
      return Promise.reject(new Error('crypto_rejected'));
    },
    {
      cancelScheduled: (id: string) => {
        cancelados.push(id);
        return Promise.resolve({ canceled: true, draftId: `outgoing_${id}` });
      },
      saveDraft: (input: { id?: string }) => Promise.resolve({ id: input.id ?? 'nuevo' }),
      deleteDraft: (id: string) => {
        quitados.push(id);
        return Promise.resolve();
      },
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await act(async () => botón(catalogs.es['ui.close'])?.click());
  await hasta(() => confirmarDescartar() !== undefined);
  await act(async () => confirmarDescartar()?.click());
  await hasta(() => r.cerrado());
  expect(cancelados).toEqual([operacion!]);
  expect(quitados).toEqual([`outgoing_${operacion}`]);
});

// Lo mismo al cerrar con Escape (o «Guardar borrador»): se guardaba el borrador y la
// versión dudosa salía sola, y reenviar el borrador la mandaba dos veces. Se cancela, y lo
// de la pantalla queda en la copia que el núcleo devuelve a Borradores. Si ya no se puede
// cancelar, se cierra igual guardándolo y se dice que puede que salga o haya salido.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «expect(received).toEqual
// (expected)» con ninguna cancelación (`[]`).
test('cerrar con un intento dudoso lo cancela y guarda lo escrito en la copia devuelta', async () => {
  const cancelados: string[] = [];
  const guardados: (string | undefined)[] = [];
  let operacion: string | undefined;
  let yaSalio = false;
  const r = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      operacion = intent?.operation;
      return Promise.reject(new Error('crypto_rejected'));
    },
    {
      cancelScheduled: (id: string) => {
        cancelados.push(id);
        return yaSalio
          ? Promise.reject(rechazo('mail.demasiado_tarde'))
          : Promise.resolve({ canceled: true, draftId: `outgoing_${id}` });
      },
      saveDraft: (input: { id?: string }) => {
        guardados.push(input.id);
        return Promise.resolve({ id: input.id ?? 'nuevo' });
      },
      deleteDraft: () => Promise.resolve(),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await escape();
  await hasta(() => r.cerrado());
  expect(cancelados).toEqual([operacion!]);
  expect(guardados.length).toBeGreaterThan(0);
  expect(guardados.every((id) => id === `outgoing_${operacion}`)).toBe(true);
  expect(avisos('warning')).toEqual([]);

  // Otra vez, y ahora ya no se puede cancelar: se guarda, se cierra y se dice.
  render(null, document.body);
  document.body.innerHTML = '';
  yaSalio = true;
  cancelados.length = 0;
  const otro = await redactar(
    undefined,
    undefined,
    (_input, intent) => {
      operacion = intent?.operation;
      return Promise.reject(new Error('crypto_rejected'));
    },
    {
      cancelScheduled: (id: string) => {
        cancelados.push(id);
        return Promise.reject(rechazo('mail.demasiado_tarde'));
      },
      saveDraft: () => Promise.resolve({ id: 'b2' }),
      deleteDraft: () => Promise.resolve(),
    },
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('danger').length === 1);
  await escape();
  await hasta(() => otro.cerrado());
  expect(cancelados).toEqual([operacion!]);
  expect(avisos('warning').join()).toContain(es['compose.unconfirmedKeptDraft']);
});

// Salió, pero no a todas las direcciones: antes «Correo enviado» en verde, y nadie sabía
// que a parte de ellas no había llegado. Ahora se dice en ámbar, con cuáles rechazó el
// servidor de destino y de cuáles no consta la entrega.
//
// VISTO EN ROJO (2026-12-14), sobre el redactor anterior: «la condición no se cumplió a
// tiempo» esperando el aviso de entrega parcial.
test('entrega parcial: se dice en ámbar con las direcciones que fallaron', async () => {
  const r = await redactar(undefined, undefined, (_input, intent) =>
    Promise.resolve({
      ok: true,
      id: intent?.operation,
      releaseAt: '0001-01-01T00:00:00Z',
      parcial: {
        rechazados: ['marta@example.com'],
        sinConfirmar: ['sol@example.com'],
        algunaSalio: true,
      },
    }),
  );
  await act(async () => botón(es['compose.send'])?.click());
  await hasta(() => avisos('warning').some((x) => x.includes(es['compose.sentPartial'])));
  const aviso = avisos('warning').join();
  expect(aviso).toContain('marta@example.com');
  expect(aviso).toContain('sol@example.com');
  expect(avisos('success')).toEqual([]);
  expect(r.cerrado()).toBe(true);
});
