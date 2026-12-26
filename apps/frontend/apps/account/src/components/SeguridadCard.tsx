/*
 * Seguridad: contraseña y verificación en dos pasos.
 *
 * Las dos operaciones tienen una consecuencia que hay que CONTAR antes de que
 * ocurra, no después:
 *
 *   - Cambiar la contraseña cierra todas las sesiones, incluida esta. La
 *     pantalla lo dice y, al terminar, manda a entrar de nuevo en vez de quedarse
 *     mostrando datos que ya no se pueden refrescar.
 *   - Los códigos de recuperación se enseñan UNA vez. Solo se guarda su hash, así
 *     que cerrar esto sin copiarlos es perderlos: se pueden copiar o bajar en un
 *     `.txt` (CodigosRecuperacion) y no se cierran sin marcar «Los he guardado».
 *
 * Activarla es un asistente con orden (DosPasosWizard); desactivarla, un botón y un
 * diálogo que pide la prueba de identidad, en vez de un formulario siempre a la vista.
 *
 * Y dos más que se confirman ANTES, porque no tienen vuelta atrás: quitar una
 * passkey (ya no se entra con ella) y pedir códigos nuevos (los anteriores dejan
 * de valer en el acto, también los que estén impresos en un cajón).
 *
 * El segundo paso es lo que la cuenta tiene (D25): la aplicación de autenticación o
 * cualquier passkey. Quitar la aplicación con passkeys no lo apaga, y el diálogo lo
 * dice; con el segundo paso solo por passkeys, se apaga quitándolas, y la tarjeta lo
 * explica y avisa al quitar la última. Sytue ID no deja quedarse sin nada con lo que
 * entrar —sin contraseña, sin SSO y sin passkey— (`passkey_only_way_in`), ni apagarlo a
 * quien su organización se lo exige (`mfa_required_by_org`): el login le denegaría la
 * entrada sin forma de volver a darlo de alta. Con esa política (`mfa_required_by_org`
 * de /me) la tarjeta no ofrece apagarlo ni explica cómo; dice por qué.
 *
 * Quitar la última passkey avisa además de los datos cifrados: si era ella la que los
 * abría, dejan de abrirse donde no estén ya abiertos (su sobre se va, ADR 0084).
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import type { Locale } from '@sytue/i18n';
import {
  Button,
  Card,
  ConfirmDialog,
  FieldGroup,
  FieldHint,
  InlineHelp,
  Input,
  useConfirm,
} from '@sytue/ui';
import type { T } from '../i18n/index.js';
import { useRecurso } from '../lib/recurso.js';
import type { Yo } from '../lib/yo.js';
import {
  altaPasskey,
  soportaPasskeys,
  type AvisoPasskey,
  type CodigosDelAlta,
  type FalloPasskey,
} from '../lib/passkeys.js';
import { pideVolverAEntrar, sesionCaida } from '@sytue/auth';
import { motivoDelServicio, type TextosDelServicio } from '../lib/motivo.js';
import { AL_APAGAR, AL_PEDIR_CODIGOS, AL_QUITAR_PASSKEY } from '../lib/textosDeSeguridad.js';
import { sobreDeContrasena } from '../lib/desbloqueo.js';
import { leerPolitica } from '../lib/requisitosPassword.js';
import { CampoContrasena } from './CampoContrasena.js';
import { CodigosRecuperacion } from './CodigosRecuperacion.js';
import { DosPasosWizard } from './DosPasosWizard.js';
import { FilaPasskey, type Passkey } from './FilaPasskey.js';
import { LISTA, SUBTITULO } from './filas.js';
import { ContrasenaCambiada, FormContrasena } from './FormContrasena.js';
import { VolverAEntrar } from '@sytue/shell';

type Estado = 'quieto' | 'enviando' | 'error';

/** Con estos o menos códigos de recuperación, se avisa de que conviene pedir otros. */
const POCOS_CODIGOS = 3;

export function SeguridadCard({
  t,
  locale = 'en',
  mfaRequired = false,
  sobreDeSeguridad = sobreDeContrasena,
}: {
  t: T;
  /** Para las fechas de las passkeys. */
  locale?: Locale;
  mfaRequired?: boolean;
  /** El sobre del desbloqueo para la contraseña nueva (ADR 0085); el puente de Sytue ID. */
  sobreDeSeguridad?: typeof sobreDeContrasena;
}): JSX.Element {
  const yo = useRecurso<Yo>('/api/me');
  const datos = yo.error ? null : yo.valor;
  const siSeSabe = (v: boolean | undefined): boolean | null => (typeof v === 'boolean' ? v : null);
  const mfa = datos ? Boolean(datos.mfa_enabled) : null;
  // Si la aplicación de autenticación (TOTP) está activa (`totp_enabled` de /me). Con
  // el segundo paso solo por passkey es `false`: no hay TOTP que desactivar ni códigos
  // que pedir, y se ofrece configurarla. `null`, un Sytue ID que aún no lo dice.
  const totp = siSeSabe(datos?.totp_enabled);
  // Si la cuenta tiene contraseña (`has_password` de /me). Sin ella la última passkey
  // es la única forma de entrar y no se quita; con ella, quitarla apaga el segundo
  // paso si no hay aplicación. `null`, un Sytue ID que aún no lo dice: entonces no se
  // promete nada de lo que pasará.
  const conContrasena = siSeSabe(datos?.has_password);
  // Si alguna organización le exige el segundo paso al entrar (`mfa_required_by_org`
  // de /me): entonces no se puede apagar, y no se ofrece. `null`, un Sytue ID que aún
  // no lo dice: se ofrece como antes y, si se niega, lo dice su código.
  const exigido = siSeSabe(datos?.mfa_required_by_org);
  // Cuántos códigos de recuperación quedan. Sin el dato (un Sytue ID de antes, o que no
  // ha podido contarlos) no se dice nada: ni un cero ni una alarma.
  const quedan = datos?.recovery_codes_left;
  // Lo que `/me` ya dijo de la cuenta no se olvida porque una relectura falle.
  const cuenta = yo.valor?.email ?? '';
  // La sesión se ha caído (D25): no es «no se ha podido», es volver a entrar.
  const [sinSesion, setSinSesion] = useState(false);
  const [error, setError] = useState('');
  const [cerrada, setCerrada] = useState(false);

  // Segundo factor. El alta va en su asistente (DosPasosWizard), que lleva su
  // propio estado: aquí solo se sabe si está abierto.
  const [asistente, setAsistente] = useState(false);
  const [respaldo, setRespaldo] = useState<string[] | null>(null);
  const [respaldoGuardado, setRespaldoGuardado] = useState(false);
  // D4: los códigos de `respaldo` son los de la primera passkey de una cuenta SSO, y
  // aquí está a dónde habría seguido el alta (el sobre de la passkey en Sytue ID). Se
  // sigue al cerrarlos, no antes: irse con ellos en pantalla era perderlos.
  const [altaConCodigos, setAltaConCodigos] = useState<CodigosDelAlta | null>(null);
  const [estadoMfa, setEstadoMfa] = useState<Estado>('quieto');
  // Desactivar: un diálogo con la prueba de identidad, no un formulario siempre a
  // la vista que invitaba a rellenarlo sin querer.
  const [apagando, setApagando] = useState(false);
  const [codigo, setCodigo] = useState('');
  const [pwdApagar, setPwdApagar] = useState('');
  const [errorApagar, setErrorApagar] = useState('');
  const [aLlave, setALlave] = useState(false);
  // Sacar códigos nuevos pide haberse identificado hace poco (`mfa_reauth`), como
  // las llaves de abajo: con una sesión vieja, el aviso con el botón de volver a entrar.
  const [volverAEntrarMfa, setVolverAEntrarMfa] = useState(false);

  // Passkeys
  const passkeys = useRecurso<Passkey[]>('/api/passkeys', 'credentials');
  // Si no llegan, una lista vacía: el alta se puede hacer igual.
  const llaves = passkeys.valor ?? (passkeys.error ? [] : null);
  const [nombreLlave, setNombreLlave] = useState('');
  const [altaEnCurso, setAltaEnCurso] = useState(false);
  // Dar de alta o quitar una llave pide haberse identificado hace poco: con una
  // sesión vieja eso no es «no se ha podido», es «vuelve a entrar» con un botón.
  const [volverAEntrar, setVolverAEntrar] = useState(false);
  // D4: la última passkey añadida no da PRF. Sirve para entrar, pero no abrirá los
  // datos cifrados: se dice junto al alta hasta el siguiente intento.
  const [sinPrf, setSinPrf] = useState(false);
  // El soporte se resuelve tras hidratar: en el servidor no hay `navigator`, y
  // pintar el botón para luego quitarlo es peor que enseñarlo un instante tarde.
  const [hayWebAuthn, setHayWebAuthn] = useState(false);
  const { confirmar, dialogo } = useConfirm();
  // La página resuelve `?mfa=required` en SSR. El aviso ya aparece en el HTML,
  // incluso mientras /api/me carga o si falla, sin esperar a la hidratación.

  const cargar = yo.releer;
  const cargarLlaves = passkeys.releer;

  useEffect(() => setHayWebAuthn(soportaPasskeys()), []);
  useEffect(() => {
    if (yo.sinSesion) setSinSesion(true);
  }, [yo.sinSesion]);

  // «Añadir una llave de acceso» desde el final del asistente: el campo existe
  // cuando el asistente ya se ha desmontado, así que el foco va tras el render.
  const nombreLlaveRef = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (!aLlave || asistente) return;
    nombreLlaveRef.current?.focus();
    setALlave(false);
  }, [aLlave, asistente]);

  /**
   * Por qué falló, en el idioma de la tarjeta; `null` (sin red) dice el genérico. Si
   * la sesión se ha caído no hay motivo que decir: lo dice el aviso de volver a entrar,
   * arriba, y devuelve "".
   */
  async function motivo(res: Response | null, textos?: TextosDelServicio): Promise<string> {
    if (res && (await sesionCaida(res))) {
      setSinSesion(true);
      return '';
    }
    return motivoDelServicio(res, t, textos);
  }

  // Si quedan passkeys: entonces desactivar la aplicación no apaga el segundo paso.
  const conLlaves = (llaves?.length ?? 0) > 0;
  function abrirApagar(): void {
    setCodigo('');
    setPwdApagar('');
    setErrorApagar('');
    setApagando(true);
  }

  async function apagar(): Promise<void> {
    setEstadoMfa('enviando');
    setErrorApagar('');
    setSinSesion(false);
    let res: Response | null;
    try {
      res = await fetch('/api/mfa/disable', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ code: codigo, password: pwdApagar }),
      });
    } catch {
      res = null;
    }
    if (!res?.ok) {
      const m = await motivo(res, AL_APAGAR);
      // Sin sesión no hay nada que corregir en el diálogo: se cierra, y el aviso de
      // volver a entrar queda a la vista.
      if (!m) {
        setApagando(false);
        setEstadoMfa('quieto');
        return;
      }
      // El error se dice DENTRO del diálogo, que sigue abierto con lo escrito.
      setErrorApagar(m);
      setEstadoMfa('error');
      return;
    }
    setCodigo('');
    setPwdApagar('');
    setApagando(false);
    setEstadoMfa('quieto');
    await cargar();
  }

  async function anadirLlave(e: Event): Promise<void> {
    e.preventDefault();
    setAltaEnCurso(true);
    setError('');
    setSinSesion(false);
    setVolverAEntrar(false);
    setSinPrf(false);
    const resultado = await altaPasskey(nombreLlave.trim());
    setAltaEnCurso(false);
    // D4: la primera passkey de una cuenta SSO trae sus códigos; se enseñan con el
    // mismo bloque que los del TOTP y el aviso que traigan se trata como siempre.
    let fallo: FalloPasskey | AvisoPasskey | null;
    if (resultado !== null && typeof resultado === 'object') {
      fallo = resultado.aviso;
      setRespaldoGuardado(false);
      setRespaldo(resultado.codigos);
      setAltaConCodigos(resultado);
    } else {
      fallo = resultado;
    }
    // Cancelar el diálogo del sistema NO es un error del que informar: quien lo
    // ha cerrado sabe lo que ha hecho, y decírselo suena a que algo se ha roto.
    // Sin PRF el alta salió bien: no es un error, es un aviso.
    if (fallo === 'sin_prf') setSinPrf(true);
    else if (fallo === 'reautenticar') setVolverAEntrar(true);
    else if (fallo === 'sesion') setSinSesion(true);
    else if (fallo && fallo !== 'cancelado') setError(t(`security.passkeys.${fallo}`));
    if (!fallo || fallo === 'sin_prf') setNombreLlave('');
    // Registrar una passkey enciende el segundo paso: `/me` lo dice.
    await Promise.all([cargarLlaves(), cargar()]);
  }

  /** Cierra los códigos y, si eran los de una passkey nueva con PRF, sigue a su sobre. */
  function cerrarCodigos(): void {
    const destino = altaConCodigos?.destino;
    setRespaldo(null);
    setAltaConCodigos(null);
    if (destino) window.location.assign(destino);
  }

  async function quitarLlave(k: Passkey): Promise<void> {
    const name = k.name || t('security.passkeys.unnamed');
    const ultima = llaves?.length === 1;
    // La última sin aplicación de autenticación apaga el segundo paso. Si la
    // organización lo exige, Sytue ID no la deja quitar: se dice ya, sin preguntar
    // primero algo que luego se va a negar.
    if (ultima && mfa === true && totp === false && exigido === true) {
      setError(t('security.mfa.required_by_org'));
      return;
    }
    // Con contraseña, que lo apaga se dice ANTES. Sin contraseña, o entra por el SSO
    // de su organización o Sytue ID no la deja quitar, y lo dice su negativa.
    const apagaElSegundoPaso = ultima && mfa === true && totp === false && conContrasena === true;
    const aviso = t(
      apagaElSegundoPaso
        ? 'security.passkeys.remove_last_confirm'
        : 'security.passkeys.remove_confirm',
      { name },
    );
    // La última se lleva su sobre de la clave de los datos cifrados (ADR 0084): si era
    // lo que los abría, se dice antes, en cualquier cuenta. Y también la que Sytue ID
    // dice que es lo último que la abre (`last_unlock_way`), aunque queden otras: tras
    // «olvidé mi contraseña» el sobre de contraseña ya no cuenta, y otra passkey sin
    // sobre no abre nada. Las dos, y no solo la segunda: Sytue ID no tiene marcados
    // todos los sobres viejos (de los de antes de marcarlos, solo los que no dejan duda).
    const abreLosDatos = ultima || k.last_unlock_way === true;
    const ok = await confirmar({
      mensaje: abreLosDatos ? `${aviso} ${t('security.passkeys.last_unlocks')}` : aviso,
      confirmLabel: t('security.passkeys.remove'),
      tone: 'danger',
    });
    if (!ok) return;
    setError('');
    setSinSesion(false);
    setVolverAEntrar(false);
    setSinPrf(false);
    try {
      const res = await fetch(`/api/passkeys/${k.id}`, { method: 'DELETE' });
      // El servicio rechaza la última si la cuenta no tiene contraseña: sería quedarse
      // sin forma de entrar. El texto dice cómo salir del paso, no solo que no se pudo.
      if (await pideVolverAEntrar(res)) setVolverAEntrar(true);
      else if (!res.ok) setError(await motivo(res, AL_QUITAR_PASSKEY));
    } catch {
      // Sin red el `fetch` rechaza: callar dejaría creer que la llave se ha quitado.
      setError(await motivo(null));
    }
    // Quitar la última puede apagar el segundo paso: se relee `/me` con las llaves.
    await Promise.all([cargarLlaves(), cargar()]);
  }

  async function regenerar(): Promise<void> {
    const ok = await confirmar({
      mensaje: t('security.codes.regenerate_confirm'),
      confirmLabel: t('security.mfa.new_codes'),
      tone: 'danger',
    });
    if (!ok) return;
    setEstadoMfa('enviando');
    setError('');
    setSinSesion(false);
    setVolverAEntrarMfa(false);
    // Sin red el `fetch` rechaza: sin este `try` el estado se quedaba en
    // «enviando», los botones deshabilitados y la tarjeta callada.
    let res: Response;
    try {
      res = await fetch('/api/mfa/recovery-codes', { method: 'POST' });
    } catch {
      setError(await motivo(null));
      setEstadoMfa('error');
      return;
    }
    if (await pideVolverAEntrar(res)) {
      setVolverAEntrarMfa(true);
      setEstadoMfa('quieto');
      return;
    }
    if (!res.ok) {
      setError(await motivo(res, AL_PEDIR_CODIGOS));
      setEstadoMfa('error');
      return;
    }
    const datos = (await res.json()) as { recovery_codes?: string[] };
    setRespaldoGuardado(false);
    setRespaldo(datos.recovery_codes ?? []);
    setAltaConCodigos(null);
    setEstadoMfa('quieto');
    // Vuelve a haber los que tocan: que la tarjeta no siga diciendo que quedan dos.
    void cargar();
  }

  if (cerrada) {
    return (
      <Card id="seguridad">
        <div class="flex flex-col gap-4 p-4 sm:p-5">
          <h2 class="text-lg font-semibold">{t('security.title')}</h2>
          <ContrasenaCambiada t={t} />
        </div>
      </Card>
    );
  }

  return (
    <Card id="seguridad">
      <div class="flex flex-col gap-5 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('security.title')}</h2>
        {sinSesion ? (
          <VolverAEntrar motivo={t('security.session_expired')} reautenticar={false} />
        ) : (
          (error || yo.error) && (
            <p role="alert" class="text-danger-text text-sm">
              {error || t('security.failed')}
            </p>
          )
        )}

        {/* --- Contraseña --- */}
        <div class="flex flex-col gap-4">
          <h3 class={SUBTITULO}>{t('security.password.title')}</h3>
          {/* Sin contraseña (entra con su organización o con una clave de acceso) no hay
              ninguna actual que escribir y Sytue ID rechazaría siempre el cambio: se dice y
              no se ofrece. */}
          {yo.valor?.has_password === false ? (
            <p class="text-text-muted text-sm">{t('password.unset')}</p>
          ) : (
            <>
              <p class="text-text-muted text-xs">{t('security.password.warning')}</p>
              <FormContrasena
                t={t}
                politica={yo.valor ? leerPolitica(yo.valor) : null}
                sujeto={yo.valor?.id ?? ''}
                sobreDeSeguridad={sobreDeSeguridad}
                onCambiada={() => setCerrada(true)}
                onSinSesion={() => setSinSesion(true)}
              />
            </>
          )}
        </div>

        <hr class="border-border" />

        {/* --- Verificación en dos pasos --- */}
        <div class="flex flex-col gap-4">
          <h3 id="dos-pasos" class={SUBTITULO}>
            {t('security.mfa.title')}
          </h3>

          {mfa === null && <p class="text-text-muted text-sm">{t('common.loading')}</p>}

          {mfaRequired && mfa !== true && (
            // La organización lo exige: bloquea, así que se anuncia como alerta.
            <InlineHelp tone="warning" live="alert">
              {t('security.mfa.required')}
            </InlineHelp>
          )}

          {mfa === false && !asistente && (
            <>
              <p class="text-text-muted text-xs">{t('security.mfa.off')}</p>
              <div>
                <Button onClick={() => setAsistente(true)}>{t('security.mfa.enable')}</Button>
              </div>
            </>
          )}

          {asistente && (
            <DosPasosWizard
              t={t}
              cuenta={cuenta}
              hayWebAuthn={hayWebAuthn}
              onActivada={() => void cargar()}
              onCerrar={(llave) => {
                setAsistente(false);
                setALlave(llave);
              }}
            />
          )}

          {/* El segundo paso solo por passkey (registrar una lo enciende): ni código al
              entrar, ni TOTP que desactivar, ni códigos de recuperación, que solo
              existen con la aplicación. Se puede configurarla, y se apaga quitando las
              passkeys: con contraseña la última se quita y lo apaga (D25). Sin
              contraseña no se dice, porque la última no se puede quitar. */}
          {mfa === true && totp === false && !asistente && (
            <>
              <p class="text-success-text text-xs">{t('security.mfa.on_passkeys')}</p>
              {exigido === true ? (
                <p class="text-text-muted text-xs">{t('security.mfa.required_by_org')}</p>
              ) : (
                conContrasena === true && (
                  <p class="text-text-muted text-xs">{t('security.mfa.passkeys_off_hint')}</p>
                )
              )}
              <div>
                <Button onClick={() => setAsistente(true)}>{t('security.mfa.enable')}</Button>
              </div>
            </>
          )}

          {mfa === true && totp !== false && !asistente && (
            <>
              <p class="text-success-text text-xs">{t('security.mfa.on')}</p>
              <div class="flex flex-wrap gap-2">
                <Button
                  variant="ghost"
                  onClick={() => void regenerar()}
                  disabled={estadoMfa === 'enviando'}
                >
                  {t('security.mfa.new_codes')}
                </Button>
                {/* Sin passkeys, desactivar la aplicación apaga el segundo paso: con la
                    organización exigiéndolo no se ofrece, y se dice por qué. */}
                {!(exigido === true && !conLlaves) && (
                  <Button variant="ghost" onClick={abrirApagar} disabled={estadoMfa === 'enviando'}>
                    {t('security.mfa.disable')}
                  </Button>
                )}
              </div>
              {exigido === true && !conLlaves && (
                <p class="text-text-muted text-xs">{t('security.mfa.required_by_org')}</p>
              )}
              {volverAEntrarMfa && <VolverAEntrar motivo={t('security.mfa.reautenticar')} />}
            </>
          )}

          {/* También con el segundo paso solo por passkeys: la primera de una cuenta sin
              contraseña trae códigos (D4). Ahí no se pueden pedir otros, así que sin
              ninguno no hay nada que decir, y con pocos no se manda a pedirlos. */}
          {mfa === true &&
            !respaldo &&
            quedan !== undefined &&
            (quedan > 0 || totp === true) &&
            (quedan <= POCOS_CODIGOS && totp === true ? (
              <InlineHelp tone="warning" live="off">
                <span id="codigos-que-quedan">{t('security.codes.left', { count: quedan })}</span>{' '}
                {t('security.codes.low')}
              </InlineHelp>
            ) : (
              <p id="codigos-que-quedan" class="text-text-muted text-xs">
                {t('security.codes.left', { count: quedan })}
              </p>
            ))}

          {respaldo && (
            <div class="border-border flex flex-col gap-3 rounded border p-3">
              <p class="text-sm font-medium">{t('security.codes.title')}</p>
              <p class="text-text-muted text-xs">{t('security.codes.once')}</p>
              {/* Los de la primera passkey de una cuenta SSO dicen para qué sirven y
                  para qué no: no abren los datos cifrados. */}
              {altaConCodigos && (
                <p class="text-text-muted text-xs">{t('security.passkeys.codes')}</p>
              )}
              <CodigosRecuperacion
                t={t}
                codigos={respaldo}
                cuenta={cuenta}
                guardados={respaldoGuardado}
                onGuardados={setRespaldoGuardado}
              />
              <div>
                <Button disabled={!respaldoGuardado} onClick={cerrarCodigos}>
                  {altaConCodigos?.destino
                    ? t('security.passkeys.codes.continue')
                    : t('security.mfa.close')}
                </Button>
              </div>
            </div>
          )}

          {/* Las passkeys, aquí y no en una tarjeta aparte: son el otro factor
              con el que se cumple la verificación de arriba, y separarlas las
              alejaría de aquello para lo que sirven. El ALTA no está: WebAuthn
              exige un diálogo del navegador y va en su propia tanda. */}
          {llaves !== null && (
            <div class="flex flex-col gap-2">
              <h3 id="claves-de-acceso" class={SUBTITULO}>
                {t('security.passkeys.title')}
              </h3>
              <p class="text-text-muted text-xs">{t('security.passkeys.hint')}</p>
              {volverAEntrar && <VolverAEntrar motivo={t('security.passkeys.reautenticar')} />}
              {sinPrf && (
                <InlineHelp tone="warning" live="alert">
                  {t('security.passkeys.sin_prf')}
                </InlineHelp>
              )}
              <ul class={LISTA}>
                {llaves.map((k) => (
                  <FilaPasskey
                    key={k.id}
                    t={t}
                    locale={locale}
                    llave={k}
                    onQuitar={(x) => void quitarLlave(x)}
                    onRenombrada={() => void cargarLlaves()}
                  />
                ))}
              </ul>

              {hayWebAuthn ? (
                <form onSubmit={(e) => void anadirLlave(e)} class="mt-2 flex flex-col gap-3">
                  <FieldGroup
                    label={t('security.passkeys.name')}
                    htmlFor="pk-nombre"
                    help={t('security.passkeys.name.hint')}
                  >
                    <Input
                      ref={nombreLlaveRef}
                      id="pk-nombre"
                      value={nombreLlave}
                      onInput={(e: Event) => setNombreLlave((e.target as HTMLInputElement).value)}
                      maxLength={60}
                    />
                  </FieldGroup>
                  <div>
                    <Button type="submit" disabled={altaEnCurso}>
                      {altaEnCurso ? t('security.passkeys.adding') : t('security.passkeys.add')}
                    </Button>
                  </div>
                </form>
              ) : (
                <p class="text-text-muted text-xs">{t('security.passkeys.no_soportado')}</p>
              )}
            </div>
          )}
        </div>
      </div>
      {dialogo}
      <ConfirmDialog
        open={apagando}
        onClose={() => setApagando(false)}
        onConfirm={() => void apagar()}
        // Con passkeys, desactivar quita la aplicación y el segundo paso sigue: el
        // diálogo no puede prometer que «volverá a bastar tu contraseña» (D25).
        title={t(conLlaves ? 'security.mfa.disable_app_title' : 'security.mfa.disable_title')}
        confirmLabel={t('security.mfa.disable')}
        tone="danger"
        busy={estadoMfa === 'enviando'}
        confirmDisabled={!codigo.trim() && !pwdApagar}
      >
        <div class="flex flex-col gap-3">
          <p class="text-text text-sm leading-relaxed">
            {t(
              conLlaves ? 'security.mfa.disable_warning_passkeys' : 'security.mfa.disable_warning',
            )}
          </p>
          <p class="text-text-muted text-sm">{t('security.mfa.disable_hint')}</p>
          <FieldGroup label={t('security.mfa.code_or_password')} htmlFor="mfa-prueba">
            <Input
              id="mfa-prueba"
              inputMode="numeric"
              autocomplete="one-time-code"
              value={codigo}
              onInput={(e: Event) => setCodigo((e.target as HTMLInputElement).value)}
            />
          </FieldGroup>
          <CampoContrasena
            t={t}
            id="mfa-pwd"
            etiqueta={t('security.password.current')}
            valor={pwdApagar}
            onValor={setPwdApagar}
          />
          {errorApagar && <FieldHint tone="danger">{errorApagar}</FieldHint>}
        </div>
      </ConfirmDialog>
    </Card>
  );
}

export default SeguridadCard;
