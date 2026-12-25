/**
 * AvatarPicker — avatar con control de foto: predefinidos (iniciales sobre un
 * color de marca) o subir un archivo propio (PNG/JPEG/WebP/GIF), más «quitar»
 * si ya hay foto. Compartido por Contactos (foto de un contacto) y Mi cuenta
 * (avatar propio de Sytue ID): mismo widget, cada app decide qué hacer con el
 * data URI resultante (su propio endpoint de subida).
 *
 * Con `encuadrar`, la foto subida no se entrega hasta que lo que pinte la app diga qué
 * parte se queda (lo usa Mi cuenta). Sin él, se recorta al centro como siempre.
 *
 * No sube nada por su cuenta: entrega el data URI ya recortado/validado en el
 * navegador (onPick) y deja la llamada de red, el toast y el «busy» a quien lo
 * usa, que es quien conoce su propia API.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import { Avatar } from './Avatar.js';
import type { AvatarSize } from './Avatar.js';
import { Dropdown } from './Dropdown.js';
import { Icon } from './Icon.js';
import {
  comprobarFoto,
  fileToAvatarDataUri,
  presetAvatarDataUri,
  ImageError,
  PRESET_AVATAR_COLORS,
  type Encuadre,
  type ImageErrorCode,
} from '../lib/avatarImage.js';

export interface AvatarPickerLabels {
  /** Etiqueta accesible cuando ya hay foto («Cambiar foto»). */
  change: string;
  /** Etiqueta accesible cuando no hay foto todavía («Añadir foto»). */
  add: string;
  /** Título de la sección de colores predefinidos. */
  presets: string;
  /** Acción «Subir foto…». */
  upload: string;
  /** Acción «Quitar foto». */
  remove: string;
  /** Traduce el código de error del navegador a un texto. */
  error: (code: ImageErrorCode) => string;
}

/** La foto elegida, que espera a que se diga con qué encuadre se entrega. */
export interface FotoPorEncuadrar {
  file: File;
  busy: boolean;
  onUsar: (encuadre: Encuadre) => void;
  onCancelar: () => void;
  /** La foto no se ha podido abrir. */
  onFallo: () => void;
}

export interface AvatarPickerProps {
  /** Nombre para iniciales, aria-label y avatares predefinidos. */
  name: string;
  src?: string | undefined;
  hasPhoto: boolean;
  size?: AvatarSize;
  /** Deshabilita toda interacción mientras la app sube/quita la foto. */
  busy?: boolean;
  labels: AvatarPickerLabels;
  onPick: (dataUri: string) => void | Promise<void>;
  onRemove?: (() => void | Promise<void>) | undefined;
  onError?: ((message: string) => void) | undefined;
  /** Si va, pinta el diálogo donde se encuadra la foto subida antes de entregarla. */
  encuadrar?: ((foto: FotoPorEncuadrar) => JSX.Element) | undefined;
}

/**
 * El lado del botón de la cámara: `h-7` en el avatar de 64 y el `h-6` de 24 (el mínimo
 * de WCAG 2.5.8; con el dedo el blanco sigue siendo de 44) en los menores. Con
 * `-right-2 -bottom-2` los dos quedan por debajo de la tinta de las iniciales; el de 28
 * a `-right-1` tapaba el pie de la segunda en el de 64 de la ficha de Contacts. Es
 * `ladoBotonCamara` de Fyne (`ui/selectoravatar.go`).
 */
function ladoCamara(size: AvatarSize): string {
  return size === 'xl' ? 'h-7 w-7' : 'h-6 w-6';
}

export function AvatarPicker({
  name,
  src,
  hasPhoto,
  size = 'xl',
  busy,
  labels,
  onPick,
  onRemove,
  onError,
  encuadrar,
}: AvatarPickerProps): JSX.Element {
  const fileRef = useRef<HTMLInputElement>(null);
  const [working, setWorking] = useState(false);
  // La foto elegida que se está encuadrando; `null`, ninguna.
  const [porEncuadrar, setPorEncuadrar] = useState<File | null>(null);
  const isBusy = Boolean(busy) || working;

  async function fromFile(input: HTMLInputElement, close: () => void): Promise<void> {
    const file = input.files?.[0];
    input.value = ''; // permite re-subir el mismo fichero
    if (!file) return;
    if (encuadrar) {
      close();
      try {
        // El tipo se mira ANTES de abrir el diálogo: encuadrar un PDF no llevaría a nada.
        comprobarFoto(file);
        setPorEncuadrar(file);
      } catch (err) {
        fallo(err);
      }
      return;
    }
    await entregar(file, close);
  }

  function fallo(err: unknown): void {
    onError?.(err instanceof ImageError ? labels.error(err.code) : labels.error('process'));
  }

  async function entregar(file: File, close: () => void, encuadre?: Encuadre): Promise<void> {
    setWorking(true);
    try {
      const dataUri = await fileToAvatarDataUri(file, encuadre);
      close();
      await onPick(dataUri);
    } catch (err) {
      fallo(err);
    } finally {
      setWorking(false);
    }
  }

  async function fromPreset(colorVar: string, close: () => void): Promise<void> {
    setWorking(true);
    try {
      const dataUri = presetAvatarDataUri(name, colorVar);
      close();
      await onPick(dataUri);
    } catch {
      onError?.(labels.error('process'));
    } finally {
      setWorking(false);
    }
  }

  return (
    <div class="relative inline-flex">
      <Avatar name={name} size={size} src={src} />
      <Dropdown
        label={hasPhoto ? labels.change : labels.add}
        align="start"
        trigger={(props) => (
          <button
            type="button"
            disabled={isBusy}
            aria-label={hasPhoto ? labels.change : labels.add}
            class={`border-surface bg-surface text-text-muted hover:text-text sytue-focus-ring rounded-control absolute -right-2 -bottom-2 grid place-items-center border-2 shadow-[var(--shadow-xs)] transition-colors duration-150 disabled:pointer-events-none disabled:opacity-50 pointer-coarse:after:absolute pointer-coarse:after:-inset-2 pointer-coarse:after:content-[''] ${ladoCamara(size)}`}
            {...props}
          >
            <Icon name="camera" size={14} />
          </button>
        )}
      >
        {(close) => (
          <div class="flex w-56 flex-col gap-2 p-2.5 max-md:w-full">
            <p class="text-text-muted px-0.5 text-xs font-medium">{labels.presets}</p>
            <div class="grid grid-cols-6 gap-1.5 max-md:flex">
              {PRESET_AVATAR_COLORS.map((color) => (
                <button
                  key={color}
                  type="button"
                  disabled={isBusy}
                  aria-label={labels.presets}
                  onClick={() => void fromPreset(color, close)}
                  class="sytue-focus-ring h-7 w-7 rounded-full ring-1 ring-[var(--sytue-border)] ring-inset disabled:opacity-50 max-md:h-11 max-md:w-11"
                  style={{ backgroundColor: color }}
                />
              ))}
            </div>
            <hr class="border-border my-0.5" />
            <button
              type="button"
              disabled={isBusy}
              onClick={() => fileRef.current?.click()}
              class="hover:bg-bg-subtle sytue-focus-ring rounded-control px-2 py-1.5 text-left text-sm disabled:opacity-50 pointer-coarse:min-h-[max(44px,2.75rem)]"
            >
              {labels.upload}
            </button>
            {hasPhoto && onRemove ? (
              <button
                type="button"
                disabled={isBusy}
                onClick={() => {
                  close();
                  void onRemove();
                }}
                class="hover:bg-danger-bg sytue-focus-ring text-danger-text rounded-control px-2 py-1.5 text-left text-sm disabled:opacity-50 pointer-coarse:min-h-[max(44px,2.75rem)]"
              >
                {labels.remove}
              </button>
            ) : null}
            <input
              ref={fileRef}
              type="file"
              accept="image/jpeg,image/png,image/webp,image/gif"
              class="hidden"
              aria-hidden="true"
              tabindex={-1}
              onChange={(e) => void fromFile(e.currentTarget, close)}
            />
          </div>
        )}
      </Dropdown>
      {porEncuadrar
        ? encuadrar?.({
            file: porEncuadrar,
            busy: isBusy,
            // Se cierra pase lo que pase: el fallo lo dice quien lo usa, y el diálogo
            // encima lo taparía.
            onUsar: (encuadre) =>
              void entregar(porEncuadrar, () => {}, encuadre).then(() => setPorEncuadrar(null)),
            onCancelar: () => setPorEncuadrar(null),
            onFallo: () => {
              setPorEncuadrar(null);
              onError?.(labels.error('read'));
            },
          })
        : null}
    </div>
  );
}

export default AvatarPicker;
