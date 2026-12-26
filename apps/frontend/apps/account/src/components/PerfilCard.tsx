/*
 * Perfil — los siete campos que edita su dueño, más el @usuario y el correo, que aquí solo
 * se copian, y la tarjeta de contacto que sale de todo ello.
 *
 * El correo no se toca aquí a propósito: cambiarlo exige verificar la dirección
 * nueva, y ese flujo vive en Sytue ID. Lo que sí se puede es pedir otra vez el enlace que
 * verifica el de ahora (`VerificarCorreo`).
 *
 * El idioma sí, y no es cosmético: es el que usa Sytue ID para escribirle a esta
 * persona, y la cookie que fija el BFF al guardarlo vale para toda la suite.
 *
 * Guarda contra `PATCH /api/v1/me` mandando SOLO lo que ha cambiado, que es lo
 * que hace que dos pestañas abiertas no se pisen campos que ninguna ha tocado. Con cambios
 * sin guardar se dice, se pueden descartar y el navegador pregunta antes de salir.
 */
import type { JSX } from 'preact';
import { useEffect, useState } from 'preact/hooks';
import {
  AvatarPicker,
  Button,
  Card,
  CopyField,
  FieldGroup,
  FieldHint,
  Input,
  Select,
  useAvisoAlSalir,
  withBase,
  type ImageErrorCode,
} from '@sytue/ui';
import { LOCALES, LOCALE_NAMES } from '@sytue/i18n';
import type { AccountMessageKey, T } from '../i18n/index.js';
import { primeraLectura } from '../lib/primeraLectura.js';
import { useRecurso } from '../lib/recurso.js';
import type { Yo } from '../lib/yo.js';
import { EncuadreAvatar } from './EncuadreAvatar.js';
import { TarjetaContacto } from './TarjetaContacto.js';
import { VerificarCorreo } from './VerificarCorreo.js';

/** Código de fallo de imagen -> clave de catálogo (mismo mapa que Contactos). */
const PHOTO_ERROR_KEY: Record<ImageErrorCode, AccountMessageKey> = {
  format: 'photo.errorFormat',
  process: 'photo.errorProcess',
  tooLarge: 'photo.errorTooLarge',
  read: 'photo.errorRead',
};

/** La foto la sirve `/auth/avatar`, la misma ruta que pinta la barra de la suite. */
function avatarUrl(version: string): string {
  return withBase(import.meta.env.BASE_URL, `/auth/avatar?v=${encodeURIComponent(version)}`);
}

interface Props {
  t: T;
  nombreInicial: string;
  email: string;
  /** Raíz pública de Sytue ID, para el perfil de configuración de Apple. */
  idBaseUrl: string;
}

/** Los campos de texto, en el orden en que se pintan. */
const CAMPOS = [
  { clave: 'name', etiqueta: 'profile.name', pista: 'profile.name.hint', max: 120 },
  { clave: 'given_name', etiqueta: 'profile.given_name', max: 120 },
  { clave: 'family_name', etiqueta: 'profile.family_name', max: 120 },
  { clave: 'title', etiqueta: 'profile.job_title', max: 120 },
  { clave: 'department', etiqueta: 'profile.department', max: 120 },
  { clave: 'location', etiqueta: 'profile.location', max: 120 },
] as const;

type Clave = (typeof CAMPOS)[number]['clave'] | 'locale';
type Ficha = Record<Clave, string>;
type Estado = 'quieto' | 'guardando' | 'guardado' | 'error';

const VACIA: Ficha = {
  name: '',
  given_name: '',
  family_name: '',
  title: '',
  department: '',
  location: '',
  locale: 'en',
};

export function PerfilCard({ t, nombreInicial, email, idBaseUrl }: Props): JSX.Element {
  // El nombre viene del servidor para que la tarjeta no parpadee al hidratar; el
  // resto llega con la primera lectura, que es lo único que hay que esperar.
  const [ficha, setFicha] = useState<Ficha>({ ...VACIA, name: nombreInicial });
  const [original, setOriginal] = useState<Ficha | null>(null);
  const [estado, setEstado] = useState<Estado>('quieto');
  // El @usuario (ADR 0040) es de solo lectura: en una cuenta personal ES su
  // dirección, y cambiarlo sería cambiar el correo.
  const [usuario, setUsuario] = useState('');
  const [hasAvatar, setHasAvatar] = useState(false);
  const [avatarVersion, setAvatarVersion] = useState('');
  const [avatarBusy, setAvatarBusy] = useState(false);
  // Lo que dice el selector de foto al fallar, ya traducido; o «quitar», si no se quitó.
  const [falloFoto, setFalloFoto] = useState('');
  const yo = useRecurso<Yo>('/api/me');
  // Lo guardado: lo que leyó `/me` o, si no llegó, lo que vino del servidor.
  const guardada = original ?? { ...VACIA, name: nombreInicial };
  const sucio = (Object.keys(ficha) as Clave[]).some((c) => ficha[c] !== guardada[c]);
  useAvisoAlSalir(sucio);

  // `nombreInicial` en las dependencias: es una prop y el efecto la usa de
  // respaldo si el servicio no devuelve nombre. En la práctica no cambia —la
  // pinta el SSR una vez—, pero declararlo cuesta una palabra y evita razonar
  // sobre si algún día cambiará.
  useEffect(() => {
    void (async () => {
      try {
        const res = await primeraLectura('/api/me');
        if (!res.ok) return;
        const d = (await res.json()) as Partial<Record<Clave | 'username', string>> & {
          has_avatar?: boolean;
          avatar_version?: string;
        };
        setUsuario(d.username ?? '');
        setHasAvatar(Boolean(d.has_avatar));
        setAvatarVersion(d.avatar_version ?? '');
        const leida: Ficha = {
          name: d.name ?? nombreInicial,
          given_name: d.given_name ?? '',
          family_name: d.family_name ?? '',
          title: d.title ?? '',
          department: d.department ?? '',
          location: d.location ?? '',
          locale: d.locale ?? 'en',
        };
        setFicha(leida);
        setOriginal(leida);
      } catch {
        /* la tarjeta sigue editable con lo que vino del servidor */
      }
    })();
  }, [nombreInicial]);

  function editar(clave: Clave, valor: string): void {
    setFicha((f) => ({ ...f, [clave]: valor }));
    if (estado !== 'quieto') setEstado('quieto');
  }

  async function pickAvatar(dataUri: string): Promise<void> {
    setAvatarBusy(true);
    setFalloFoto('');
    try {
      const res = await fetch('/api/avatar', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ photo: dataUri }),
      });
      if (!res.ok) throw new Error(String(res.status));
      setHasAvatar(true);
      setAvatarVersion(String(Date.now()));
    } finally {
      setAvatarBusy(false);
    }
  }

  async function removeAvatar(): Promise<void> {
    setAvatarBusy(true);
    setFalloFoto('');
    try {
      const res = await fetch('/api/avatar', { method: 'DELETE' });
      if (!res.ok) throw new Error(String(res.status));
      setHasAvatar(false);
    } catch {
      setFalloFoto('quitar');
    } finally {
      setAvatarBusy(false);
    }
  }

  async function guardar(e: Event): Promise<void> {
    e.preventDefault();
    setEstado('guardando');
    // Solo lo que ha cambiado. Mandar la ficha entera convierte cada guardado en
    // una escritura de siete columnas y pisa lo que otra pestaña acabe de tocar. Y si
    // `/me` no llegó, los campos que se ven vacíos no se mandan: borrarían los de verdad.
    const parche: Partial<Ficha> = {};
    for (const clave of Object.keys(ficha) as Clave[]) {
      if (ficha[clave] !== guardada[clave]) parche[clave] = ficha[clave];
    }
    if (Object.keys(parche).length === 0) {
      setEstado('guardado');
      return;
    }
    try {
      const res = await fetch('/api/me', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(parche),
      });
      if (!res.ok) throw new Error(String(res.status));
      setOriginal({ ...ficha });
      setEstado('guardado');
    } catch {
      setEstado('error');
    }
  }

  return (
    // `#perfil`: a donde lleva «Pon una foto de perfil» desde la portada.
    <Card id="perfil">
      <div class="flex flex-col gap-4 p-4 sm:p-5">
        <h2 class="text-lg font-semibold">{t('profile.title')}</h2>

        <AvatarPicker
          name={ficha.name.trim() || nombreInicial}
          src={hasAvatar ? avatarUrl(avatarVersion) : undefined}
          hasPhoto={hasAvatar}
          busy={avatarBusy}
          onPick={pickAvatar}
          onRemove={removeAvatar}
          onError={setFalloFoto}
          labels={{
            change: t('profile.avatarChange'),
            add: t('profile.avatarAdd'),
            presets: t('profile.avatarPresets'),
            upload: t('profile.avatarUpload'),
            remove: t('profile.avatarRemove'),
            error: (code) => t(PHOTO_ERROR_KEY[code]),
          }}
          encuadrar={(foto) => <EncuadreAvatar t={t} {...foto} />}
        />
        {falloFoto ? (
          <p role="alert" class="text-danger-text text-sm">
            {falloFoto === 'quitar' ? t('profile.failed') : falloFoto}
          </p>
        ) : null}

        <form onSubmit={(e) => void guardar(e)} class="flex flex-col gap-4">
          {CAMPOS.map((campo) => (
            <FieldGroup
              key={campo.clave}
              label={t(campo.etiqueta)}
              htmlFor={`perfil-${campo.clave}`}
              {...('pista' in campo ? { help: t(campo.pista) } : {})}
              required={campo.clave === 'name'}
            >
              <Input
                id={`perfil-${campo.clave}`}
                value={ficha[campo.clave]}
                onInput={(e: Event) => editar(campo.clave, (e.target as HTMLInputElement).value)}
                maxLength={campo.max}
                required={campo.clave === 'name'}
              />
            </FieldGroup>
          ))}

          <FieldGroup
            label={t('profile.locale')}
            htmlFor="perfil-locale"
            help={t('profile.locale.hint')}
          >
            <Select
              id="perfil-locale"
              value={ficha.locale}
              onChange={(e: Event) => editar('locale', (e.target as HTMLSelectElement).value)}
            >
              {LOCALES.map((codigo) => (
                <option key={codigo} value={codigo}>
                  {LOCALE_NAMES[codigo]}
                </option>
              ))}
            </Select>
          </FieldGroup>

          <div class="flex flex-wrap items-center gap-3">
            <Button type="submit" disabled={estado === 'guardando' || !ficha.name.trim()}>
              {estado === 'guardando' ? t('profile.saving') : t('profile.save')}
            </Button>
            {sucio && estado !== 'guardando' ? (
              <Button
                variant="ghost"
                onClick={() => {
                  setFicha(guardada);
                  setEstado('quieto');
                  // Este botón se va: el foco, al primer campo y no al principio de la página.
                  document.getElementById('perfil-name')?.focus();
                }}
              >
                {t('profile.discard')}
              </Button>
            ) : null}
            {/* `role="status"` (región viva educada, que está siempre en la
              página) y no un toast: el resultado de guardar es la única
              información nueva de la tarjeta, y un lector de pantalla debe
              anunciarla sin que haya que ir a buscarla. */}
            <span role="status" class="text-sm">
              {estado === 'guardado' && <span class="text-success-text">{t('profile.saved')}</span>}
              {estado === 'error' && <span class="text-danger-text">{t('profile.failed')}</span>}
              {estado === 'quieto' && sucio && (
                <span class="text-warning-text">{t('profile.unsaved')}</span>
              )}
            </span>
          </div>
        </form>

        <hr class="border-border" />

        {/* `CopyField` y no un campo de solo lectura: son para llevárselos a otro sitio, y
            un `<input>` que no se deja escribir parece roto. */}
        <div id="perfil-email" class="flex flex-col gap-1">
          <CopyField label={t('profile.email')} value={email} mono={false} labelWidth="stacked" />
          <VerificarCorreo t={t} verificado={yo.valor?.email_verified} releer={yo.releer} />
        </div>

        {usuario ? (
          <div id="perfil-username" class="flex flex-col gap-1">
            <CopyField
              label={t('profile.username')}
              value={`@${usuario}`}
              mono={false}
              labelWidth="stacked"
            />
            <FieldHint>{t('profile.username.hint')}</FieldHint>
          </div>
        ) : null}

        <TarjetaContacto
          t={t}
          movil={yo.valor?.phone ?? ''}
          tarjeta={{
            nombre: guardada.name,
            dePila: guardada.given_name,
            apellidos: guardada.family_name,
            puesto: guardada.title,
            correo: email,
          }}
        />

        {/* EL PERFIL DE APPLE ES UN ENLACE, no un proxy.
            Lo sirve Sytue ID exigiendo su COOKIE de sesión, no un bearer, así que
            el BFF no puede pedirlo en nombre de nadie. Pero quien está en esta
            pantalla tiene sesión SSO en el IdP por definición —entró por él—, y
            en una navegación top-level la cookie `SameSite=Lax` viaja: el enlace
            descarga. Proxyarlo habría obligado a duplicar el generador del plist
            o a inventar un endpoint con bearer para un fichero que ya existe. */}
        <a
          id="perfil-apple"
          href={`${idBaseUrl}/account/apple.mobileconfig`}
          // `min-h-[24px]`: el enlace medía 16 de alto, que es lo que ocupa su
          // línea de texto, y por debajo del mínimo de WCAG 2.5.8 (AA). La
          // excepción de ese criterio es para enlaces DENTRO de una frase; este
          // va suelto, con su propia línea, así que cuenta como control. En px y no
          // `min-h-6`: eso es 1,5 rem, que bajan de 24 px con una base de letra menor.
          class="text-primary inline-flex min-h-[24px] items-center self-start text-sm font-medium underline"
        >
          {t('profile.apple')}
        </a>
        <p class="text-text-muted -mt-2 text-xs">{t('profile.apple.hint')}</p>
      </div>
    </Card>
  );
}

export default PerfilCard;
