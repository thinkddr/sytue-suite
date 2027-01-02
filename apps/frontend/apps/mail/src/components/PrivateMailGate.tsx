/* SPDX-License-Identifier: Apache-2.0 */
import type { ComponentChildren, JSX } from 'preact';
import { useEffect, useMemo, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import { prefijoDeApp } from '@sytue/config/tokens';
import { MatrixBrowserAuth } from '@sytue/offline/matrix/auth';
import { MatrixSecurityError, type SuiteMatrix } from '@sytue/offline/matrix';
import { useUltimo } from '@sytue/ui';
import {
  PqVaultGate,
  MatrixSourceGate,
  type MatrixGateHost,
  type MatrixSourceGateHost,
} from '@sytue/shell/vault';
import type { PqVault } from '@sytue/offline/vault';
import { prewarmClientCore } from '@sytue/offline/pqc/runtime';
import { PrivateMailClient } from '../client/privateMail.js';
import { aperturasDelTraspaso, createVaultMailGate } from '../client/privateMailVault.js';
import { CorreoEnBovedaContext } from '../client/privateMailApi.js';
import { DriveDeLaBoveda, DriveDeLaBovedaContext } from '../client/driveDeLaBoveda.js';
import {
  almacenDelNavegador,
  almacenDePestana,
  aprenderRetirada,
  destinoCorreo,
  destinoSinConmutador,
  elegirAlmacenCorreoConAutoridad,
  olvidarTraspaso,
  pedirTraspaso,
  quiereSeguirConMatrix,
  seguirConMatrix,
  traspasoPedido,
  type DestinoCorreo,
} from '../client/almacenCorreo.js';
import {
  CorreoSinAcceso,
  CorreoSinComprobar,
  PasarABoveda,
  TraspasoBoveda,
} from './TraspasoBoveda.js';

interface GateProps {
  actor: string;
  tenant?: string | undefined;
  locale: Locale;
  /**
   * El armazón de Mail mientras se pregunta dónde está el correo y mientras la
   * bóveda abre. Recibe la franja «Desbloqueando…» de la puerta cuando la hay. Nada
   * de lo que pinte puede venir del correo: se ve antes de abrirlo.
   */
  skeleton?: ((franja?: JSX.Element) => ComponentChildren) | undefined;
  children: (client: PrivateMailClient) => ComponentChildren;
}

/**
 * La puerta del correo privado. Con `vault` (el conmutador de despliegue
 * `SYTUE_MAIL_BOVEDA`, ADR 0087), quien no tiene correo en Matrix lo abre en la
 * bóveda; a quien lo tiene en Matrix se le ofrece pasarlo a la bóveda (vaciándolo)
 * o seguir por ahora con Matrix. Sin el conmutador, Matrix sin traspaso, salvo
 * quien ya tiene el correo en la bóveda, que la sigue abriendo
 * (`destinoSinConmutador`): apagarlo no puede dejarle sin correo.
 *
 * Si Rooms dice que Matrix está retirada (entrega 5), solo se ofrece pasar a la
 * bóveda, y la duda ya no abre Matrix: enseña «Reintentar». La puerta lo sabe solo
 * por lo que contesta Rooms, nunca por un conmutador propio.
 *
 * La duda nunca ofrece vaciar: sin respuesta de Rooms no se sabe si el correo ya
 * está en la bóveda, y vaciar la tiraría con lo que tenga. Sin nada retirado se
 * abre Matrix tal cual, sin la salida del traspaso; y si Matrix no abre, su sitio lo
 * ocupa «Reintentar», que vuelve a preguntar a Rooms sin recargar la página: la duda
 * pudo ser solo la red, y con el correo ya en la bóveda Matrix no abre nunca (su
 * propio «Reintentar» solo insistía con Matrix). Y el 403 `storage_access_denied` no
 * es una duda: la cuenta no tiene acceso, y se explica. La regla es la misma que la de
 * la app nativa (`apps/fyne/cifrado/correo_boveda.go` y `aplicacion_correo.go`:
 * `correoMatrixDudoso`).
 */
export function PrivateMailGate(props: GateProps & { vault?: boolean | undefined }) {
  const [almacen, setAlmacen] = useState<DestinoCorreo | null>(null);
  const [autoridadCruda, setAutoridadCruda] = useState<Uint8Array<ArrayBuffer> | undefined>(
    undefined,
  );
  const [intento, setIntento] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    setAlmacen(null);
    setAutoridadCruda(undefined);
    void elegirAlmacenCorreoConAutoridad({
      basePath: prefijoDeApp('mail') ?? '',
      actor: props.actor,
      tenant: props.tenant,
      signal: controller.signal,
    })
      .then(({ almacen: elegido, autoridadCruda: cruda }) => {
        if (controller.signal.aborted) return;
        setAutoridadCruda(cruda);
        if (!props.vault) {
          // La duda va a Matrix igual que sin ella, pero con la vuelta a preguntar si
          // Matrix no abre: apagar el conmutador no puede quitar esa salida.
          setAlmacen(elegido === 'dudoso' ? 'dudoso' : destinoSinConmutador(elegido));
          return;
        }
        const pestana = almacenDePestana();
        const destino = destinoCorreo(
          elegido,
          traspasoPedido(pestana, props.actor, props.tenant),
          quiereSeguirConMatrix(pestana, props.actor, props.tenant),
          aprenderRetirada(almacenDelNavegador(), props.actor, props.tenant, elegido),
        );
        if (destino === 'boveda') olvidarTraspaso(pestana, props.actor, props.tenant);
        setAlmacen(destino);
      })
      .catch(() => {});
    return () => controller.abort();
  }, [props.vault, props.actor, props.tenant, intento]);
  if (almacen === 'boveda') return <VaultMailGate {...props} autoridadCruda={autoridadCruda} />;
  if (almacen === 'traspaso') return <VaultMailGate {...props} traspaso />;
  if (almacen === 'pasar')
    return (
      <PasarABoveda
        locale={props.locale}
        onConfirm={() => {
          pedirTraspaso(almacenDePestana(), props.actor, props.tenant);
          setAlmacen('traspaso');
        }}
      />
    );
  if (almacen === 'reintentar')
    return <CorreoSinComprobar locale={props.locale} onRetry={() => setIntento((n) => n + 1)} />;
  if (almacen === 'sinAcceso')
    return <CorreoSinAcceso locale={props.locale} onRetry={() => setIntento((n) => n + 1)} />;
  // La duda sin nada retirado: Matrix como hasta ahora, sin la salida de vaciar. Si
  // Matrix no abre, «Reintentar» vuelve a preguntar a Rooms (y suelta Matrix al
  // desmontarse), en vez de insistir con Matrix.
  if (almacen === 'dudoso')
    return (
      <MatrixMailGate
        {...props}
        onFailed={() => setAlmacen((actual) => (actual === 'dudoso' ? 'reintentar' : actual))}
      />
    );
  if (almacen === 'elegir')
    return (
      <PasarABoveda
        locale={props.locale}
        onConfirm={() => {
          pedirTraspaso(almacenDePestana(), props.actor, props.tenant);
          setAlmacen('traspaso');
        }}
        onKeep={() => {
          seguirConMatrix(almacenDePestana(), props.actor, props.tenant);
          setAlmacen('matrix');
        }}
      />
    );
  if (almacen === 'matrix')
    return (
      <MatrixMailGate
        {...props}
        onTraspaso={
          props.vault
            ? () => {
                pedirTraspaso(almacenDePestana(), props.actor, props.tenant);
                setAlmacen('traspaso');
              }
            : undefined
        }
      />
    );
  // Preguntando a la autoridad: el armazón, no una página en blanco.
  return <>{props.skeleton?.() ?? null}</>;
}

/**
 * La puerta de la bóveda. Con `traspaso` (ADR 0087) abre una bóveda NUEVA y
 * registra su clave con la marca de traspaso; en cuanto el correo abre, la marca
 * de la pestaña se olvida y las siguientes visitas ya eligen la bóveda.
 */
function VaultMailGate({
  actor,
  tenant,
  locale,
  children,
  skeleton,
  traspaso,
  autoridadCruda,
}: GateProps & {
  traspaso?: boolean | undefined;
  autoridadCruda?: Uint8Array<ArrayBuffer> | undefined;
}) {
  // Empieza a bajar y compilar el módulo `mail` en paralelo con `PqVault.open()`, en
  // lugar de esperar a que termine la apertura de la bóveda.
  useEffect(() => prewarmClientCore('mail'), []);
  const gate = useMemo(() => {
    const basePath = prefijoDeApp('mail');
    if (!basePath) throw new MatrixSecurityError('unsupported');
    return createVaultMailGate({
      actor,
      tenant,
      basePath,
      ...(traspaso ? {} : { initialAuthorityRaw: autoridadCruda }),
    });
  }, [actor, tenant, traspaso, autoridadCruda]);
  // El Drive de la bóveda de esta cuenta: uno por cuenta, cerrado al salir o cambiarla.
  const drive = useMemo(() => new DriveDeLaBoveda(actor, tenant), [actor, tenant]);
  useEffect(() => () => void drive.cerrar(), [drive]);
  // Una por cuenta y montaje: otra cuenta empieza su traspaso desde cero.
  const aperturas = useMemo(
    () => (traspaso ? aperturasDelTraspaso() : undefined),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- actor y tenant: una por cuenta.
    [traspaso, actor, tenant],
  );
  const prepare = useMemo(
    () =>
      traspaso
        ? async (vault: PqVault, signal: AbortSignal) => {
            await gate.host.prepare(vault, signal);
            olvidarTraspaso(almacenDePestana(), actor, tenant);
          }
        : gate.host.prepare,
    [gate, traspaso, actor, tenant],
  );
  return (
    <PqVaultGate
      actor={actor}
      tenant={tenant}
      locale={locale}
      product="mail"
      prepare={prepare}
      detach={gate.host.detach}
      close={gate.host.close}
      {...(aperturas ?? {})}
      {...(skeleton ? { skeleton: (franja: JSX.Element) => skeleton(franja) } : {})}
    >
      {(vault) => (
        // Lo que va por el servidor al lado del correo («Clientes de correo») no
        // funciona con el buzón en la bóveda, y la app no lo ofrece
        // (`useCorreoEnBoveda`). Drive sí: va contra el Drive de la bóveda, que se abre
        // solo en cuanto el correo está abierto (`CalentarDrive`); y «Trae tus datos»,
        // que entra por la cola cifrada de la cuenta.
        <CorreoEnBovedaContext.Provider value>
          <DriveDeLaBovedaContext.Provider value={drive}>
            <CalentarDrive drive={drive} />
            {children(gate.current(vault))}
          </DriveDeLaBovedaContext.Provider>
        </CorreoEnBovedaContext.Provider>
      )}
    </PqVaultGate>
  );
}

/**
 * Pide el Drive de la bóveda en segundo plano cuando el correo ya está abierto y el
 * navegador está libre: así «Guardar en Drive» y «Adjuntar de Drive» lo encuentran
 * abierto, sin que la persona desbloquee nada. No pinta nada.
 */
export function CalentarDrive({ drive }: { drive: DriveDeLaBoveda }): null {
  useEffect(() => {
    const ocioso = (
      globalThis as {
        requestIdleCallback?: (cb: () => void, o?: { timeout: number }) => number;
        cancelIdleCallback?: (id: number) => void;
      }
    ).requestIdleCallback;
    if (ocioso) {
      const id = ocioso(() => drive.calentar(), { timeout: 5000 });
      return () =>
        (globalThis as { cancelIdleCallback?: (id: number) => void }).cancelIdleCallback?.(id);
    }
    const id = setTimeout(() => drive.calentar(), 2000);
    return () => clearTimeout(id);
  }, [drive]);
  return null;
}

/** Presenters belong to the captured application, never a mutable global account. */
function MatrixMailGate({
  actor,
  tenant,
  locale,
  children,
  onTraspaso,
  onFailed,
}: {
  actor: string;
  tenant?: string | undefined;
  locale: Locale;
  children: (client: PrivateMailClient) => ComponentChildren;
  /** Solo con el conmutador de la bóveda: la salida para quien no puede abrir. */
  onTraspaso?: (() => void) | undefined;
  /** Matrix se quedó en su fallo (`MatrixGateHost.failed`): solo en la duda. */
  onFailed?: (() => void) | undefined;
}) {
  // La salida se ofrece mientras el correo de Matrix no está abierto: a quien lo
  // abre no se le pone delante un «vaciar».
  const [abierto, setAbierto] = useState(false);
  // El último aviso, sin rehacer la puerta (y su Matrix) en cada pintado.
  const onFailedRef = useUltimo(onFailed);
  const gate = useMemo(() => {
    const basePath = prefijoDeApp('mail');
    if (!basePath) throw new MatrixSecurityError('unsupported');
    const canonical = new MatrixBrowserAuth({
      storageProduct: 'mail',
      identityVersion: 2,
      deviceName: 'Sytue Mail · Web',
    });
    const historical = new MatrixBrowserAuth({
      storageProduct: 'mail',
      identityVersion: 1,
      deviceName: 'Sytue Mail · Web',
    });
    const entries = new Map<
      SuiteMatrix,
      { job: Promise<PrivateMailClient>; value?: PrivateMailClient; detached: boolean }
    >();
    const host: MatrixSourceGateHost = {
      bootstrap: canonical.refreshBootstrap,
      begin: (value) => canonical.begin(value),
      session: canonical,
      failed: () => onFailedRef.current?.(),
      prepare: async (suite, signal, resolveLegacy) => {
        if (
          suite.bootstrap.actor !== actor ||
          (tenant !== undefined && suite.bootstrap.tenant !== tenant) ||
          suite.bootstrap.storage_product !== 'mail' ||
          suite.bootstrap.storage_identity_version !== 2
        )
          throw new MatrixSecurityError('identity');
        signal.throwIfAborted();
        let entry = entries.get(suite);
        if (!entry) {
          const job = suite
            .openMailPrivate({ basePath, resolveLegacy }, signal)
            .then((opened) => new PrivateMailClient(opened));
          entry = { job, detached: false };
          entries.set(suite, entry);
        }
        let value: PrivateMailClient;
        try {
          value = await entry.job;
        } catch (error) {
          if (entries.get(suite) === entry) entries.delete(suite);
          throw error;
        }
        if (entry.detached || entries.get(suite) !== entry || signal.aborted || suite.isClosed) {
          await value.closeAndDrain();
          throw new MatrixSecurityError('device');
        }
        entry.value = value;
        setAbierto(true);
      },
      detach: (suite) => {
        const entry = entries.get(suite);
        if (entry) {
          entry.detached = true;
          entry.value?.detach();
        }
        setAbierto(false);
      },
      close: async (suite) => {
        const entry = entries.get(suite);
        setAbierto(false);
        if (!entry) return;
        entries.delete(suite);
        entry.detached = true;
        entry.value?.detach();
        let value: PrivateMailClient;
        try {
          value = entry.value ?? (await entry.job);
        } catch {
          return;
        }
        await value.closeAndDrain();
      },
    };
    const legacyHost: MatrixGateHost = {
      bootstrap: historical.refreshBootstrap,
      begin: (value) => historical.begin(value),
      session: historical,
    };
    const current = (suite: SuiteMatrix): PrivateMailClient => {
      const entry = entries.get(suite);
      if (!entry?.value || entry.detached || suite.isClosed)
        throw new MatrixSecurityError('device');
      return entry.value;
    };
    return { host, legacyHost, current };
  }, [actor, tenant, onFailedRef]);
  return (
    <>
      <MatrixSourceGate
        actor={actor}
        tenant={tenant}
        locale={locale}
        host={gate.host}
        legacyHost={gate.legacyHost}
      >
        {(suite) => children(gate.current(suite))}
      </MatrixSourceGate>
      {onTraspaso && !abierto ? <TraspasoBoveda locale={locale} onConfirm={onTraspaso} /> : null}
    </>
  );
}
