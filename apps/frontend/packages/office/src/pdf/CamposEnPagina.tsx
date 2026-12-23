/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Rellenar el formulario sobre la propia página, como en Acrobat y en Foxit: se pulsa la
 * casilla del NIF y se escribe en ella. Son controles de verdad puestos encima del dibujo,
 * así que el tabulador, el lector de pantalla y el teclado del móvil funcionan solos.
 *
 * Lo que no se ha tocado se ve como lo dibuja el documento: su control es transparente. En
 * cuanto se escribe en él, tapa el dibujo de antes hasta que se guarda.
 */
import { cx } from '@sytue/ui';
import type { ComponentChildren, CSSProperties } from 'preact';
import { useEffect, useId, useRef, useState } from 'preact/hooks';
import type { docsT } from '../i18n';
import { rectEnSVG, type Campo, type Pagina, type SitioDeCampo } from './api';
import { elegidasDeLista } from './campos';
import { quedaMarcado, useDelRelleno, type Relleno } from './relleno';
import { enPapel } from './visor';
import { useVista } from './vista';

/** Un campo en uno de sus sitios. */
export interface CampoEnSitio {
  campo: Campo;
  sitio: SitioDeCampo;
}

export const sitioDe = ({ campo, sitio }: CampoEnSitio): number =>
  campo.sitios?.indexOf(sitio) ?? 0;

/** Los de cada página (desde 0), en el orden del tabulador. */
export function camposPorPagina(campos: readonly Campo[]): Map<number, CampoEnSitio[]> {
  const out = new Map<number, CampoEnSitio[]>();
  for (const campo of campos)
    for (const sitio of campo.sitios ?? []) {
      const suyos = out.get(sitio.pagina);
      if (suyos) suyos.push({ campo, sitio });
      else out.set(sitio.pagina, [{ campo, sitio }]);
    }
  for (const suyos of out.values()) suyos.sort((a, b) => a.sitio.orden - b.sitio.orden);
  return out;
}

const MARCAS: Record<NonNullable<SitioDeCampo['marca']>, string> = {
  uve: '✔',
  circulo: '●',
  aspa: '✘',
  rombo: '◆',
  cuadrado: '■',
  estrella: '★',
};

/** La letra de un campo de tamaño automático: la que cabe, como la elige el motor al guardar. */
export function letraQueCabe(ancho: number, alto: number, texto: string, renglones: boolean) {
  if (renglones) return 12;
  const porAlto = (alto - 2) / 1.2;
  // Medio cuadratín por letra es lo que ocupa de media una letra de palo seco.
  const porAncho = texto === '' ? porAlto : (ancho - 4) / (texto.length * 0.52);
  return Math.max(4, Math.min(porAlto, porAncho, 40));
}

interface Props {
  pagina: Pagina;
  zoom: number;
  campos: readonly CampoEnSitio[];
  relleno: Relleno;
  /** Pintar de color lo que se puede rellenar, para encontrarlo de un vistazo. */
  resaltar: boolean;
  /** Mientras se guarda, o si el documento no se deja rellenar. */
  apagado: boolean;
  /** El sitio (`SitioDeCampo.orden`) que tiene que coger el foco en cuanto esté. */
  enfocar: number | null;
  onEnfocado: () => void;
  onFirmar?: ((c: Campo) => void) | undefined;
  /** Ir a una página, desde 1. */
  onIrA: (pagina: number) => void;
  /** Por qué no vale lo escrito en un campo, o vacío. */
  problema: (c: Campo) => string;
  t: ReturnType<typeof docsT>;
}

/** El fondo de un campo de casillas mientras se escribe, con sus divisiones. */
const fondoDeCasillas = (casilla: number, ancho: number, fondo: string): CSSProperties => ({
  backgroundColor: 'transparent',
  backgroundImage: `repeating-linear-gradient(to right, transparent 0 ${casilla - 1}px, rgb(0 0 0 / 0.3) ${casilla - 1}px ${casilla}px), linear-gradient(${fondo}, ${fondo})`,
  backgroundSize: `${ancho}px 100%`,
  backgroundRepeat: 'no-repeat',
});

export function CamposEnPagina(p: Props) {
  // La misma página puede estar en dos ventanas.
  const grupo = useId();
  return (
    <div class="contents" data-campos-en-pagina onFocusOut={p.relleno.dejar}>
      {p.campos.map(({ campo, sitio }) => (
        <EnSuSitio key={sitio.orden} {...p} grupo={grupo} campo={campo} sitio={sitio} />
      ))}
    </div>
  );
}

function EnSuSitio(p: Props & CampoEnSitio & { grupo: string }) {
  const { campo: c, sitio: s, pagina, zoom, relleno, t } = p;
  const [dentro, setDentro] = useState(false);
  const caja = useRef<HTMLDivElement>(null);
  const alEntrar = useRef('');

  const { enfocar, onEnfocado } = p;
  useEffect(() => {
    if (enfocar !== s.orden) return;
    caja.current?.querySelector<HTMLElement>('input,select,textarea,button')?.focus();
    onEnfocado();
  }, [enfocar, onEnfocado, s.orden]);

  const { x, y, ancho, alto } = rectEnSVG(pagina, s.rect);
  // La página gira con el reloj y el campo, contra él.
  const giro = (((pagina.rotacion - (s.giro ?? 0)) % 360) + 360) % 360;
  const deLado = giro % 180 !== 0;
  const w = deLado ? alto : ancho;
  const h = deLado ? ancho : alto;

  // Tapa el dibujo del documento, que va teñido como el papel.
  const modo = useVista()?.modo ?? 'normal';
  const fondo = enPapel(s.fondo ?? '#ffffff', modo);
  const tinta = enPapel(s.color ?? '#000000', modo);

  const etiqueta = c.etiqueta || s.rotulo || c.nombre;
  const valor = useDelRelleno(relleno, () => relleno.valor(c));
  const visible = useDelRelleno(relleno, () => relleno.visible(c));
  const marcable = c.tipo === 'casilla' || c.tipo === 'opcion';
  const problema = useDelRelleno(relleno, () => p.problema(c));
  const cambiado = marcable
    ? relleno.cambiado(c) && quedaMarcado(c, s, valor) !== (s.marcado ?? false)
    : relleno.cambiado(c);
  // Sin tocar se ve el dibujo del documento, que es el bueno.
  const tapa = cambiado || (dentro && !marcable && c.tipo !== 'firma' && c.tipo !== 'boton');
  const idAyuda = `${p.grupo}-${s.orden}-ayuda`;
  const comun = {
    disabled: p.apagado,
    title: etiqueta,
    'aria-label': etiqueta,
    'aria-required': c.obligatorio || undefined,
    'aria-invalid': problema !== '' || undefined,
    'aria-describedby': problema ? idAyuda : undefined,
    'data-campo': c.nombre,
    'data-orden': s.orden,
    class: cx(
      'sytue-focus-ring absolute inset-0 m-0 h-full w-full appearance-none rounded-[1px] p-0 disabled:cursor-default',
      problema && 'outline-danger-text outline outline-1',
      !tapa && p.resaltar && 'bg-accent/15',
      !tapa && !p.resaltar && 'hover:bg-accent/10 bg-transparent',
    ),
  };
  const texto = dentro ? valor : visible;
  const renglones = c.varias_lineas === true;
  const letra = (s.tamano || letraQueCabe(w, h, texto, renglones)) * zoom;
  const estilo: CSSProperties = {
    // El borde del campo es del dibujo: se deja ver.
    border: `${zoom}px solid transparent`,
    backgroundClip: 'padding-box',
    fontFamily: 'Arial, Helvetica, sans-serif',
    fontSize: `${letra}px`,
    lineHeight: 1.15,
    textAlign: (['left', 'center', 'right'] as const)[c.alineacion ?? 0] ?? 'left',
    color: tapa ? tinta : 'transparent',
    ...(tapa ? { backgroundColor: fondo } : {}),
  };
  const teclas = (e: KeyboardEvent) => {
    if (e.key !== 'Escape' || relleno.valor(c) === alEntrar.current) return;
    // Escape deshace lo escrito en este campo, antes que cerrar nada.
    e.stopPropagation();
    e.preventDefault();
    relleno.poner(c, alEntrar.current);
  };

  let control: ComponentChildren = null;
  if (c.tipo === 'boton') {
    if (c.solo_lectura) return null; // apagado: no contesta al pulsarlo
    const { hace, url = '', destino } = s.accion ?? { hace: '', destino: 0 };
    const { disabled: _, ...siempre } = comun; // ir a un sitio no cambia nada
    if (hace === 'web')
      control = (
        <a
          {...siempre}
          href={url}
          target="_blank"
          // La página abierta no puede tocar esta: el documento es de cualquiera.
          rel="noopener noreferrer nofollow"
          title={url}
          aria-label={`${etiqueta}: ${t('pdf.link.external', { url })}`}
        />
      );
    else if (hace === 'pagina')
      control = <button {...siempre} type="button" onClick={() => p.onIrA(destino + 1)} />;
    else if (hace !== '' && c.restablece)
      control = (
        <button {...comun} type="button" onClick={() => relleno.restablecer(c.restablece)} />
      );
  } else if (c.tipo === 'firma') {
    const { onFirmar } = p;
    if (onFirmar && c.firma && !c.firma.firmado && !c.solo_lectura)
      control = (
        <button
          {...comun}
          type="button"
          aria-label={`${etiqueta}: ${t('pdf.fields.signHere')}`}
          class={cx(comun.class, 'text-accent-text overflow-hidden')}
          style={{ fontSize: `${Math.min(12, h * 0.6) * zoom}px` }}
          onClick={() => onFirmar(c)}
        >
          {p.resaltar && t('pdf.fields.signHere')}
        </button>
      );
  } else if (c.codigo) {
    // El de ahora no es ya el de los datos escritos: se dibuja otra vez al guardar.
    if (cambiado)
      control = <div class="absolute inset-0 opacity-80" style={{ backgroundColor: fondo }} />;
    else if (c.codigo.aviso === 'no-cabe')
      control = (
        <p class="text-danger-text text-2xs absolute inset-0 overflow-auto p-1" role="note">
          {t('pdf.code.tooBig')}
        </p>
      );
  } else if (c.solo_lectura || c.calculado) {
    // No se escribe en él, pero un total que cambia se ve cambiar.
    if (cambiado)
      control = (
        <output
          data-campo={c.nombre}
          title={etiqueta}
          class="absolute inset-0 flex items-center overflow-hidden whitespace-pre"
          style={{
            ...estilo,
            justifyContent: ['flex-start', 'center', 'flex-end'][c.alineacion ?? 0],
          }}
        >
          {texto}
        </output>
      );
  } else if (marcable) {
    const marcado = cambiado ? !s.marcado : (s.marcado ?? false);
    const lado = Math.min(w, h);
    control = (
      <>
        {cambiado && (
          <span
            aria-hidden="true"
            data-marca
            class="pointer-events-none absolute inset-0 m-auto grid place-items-center leading-none"
            style={{
              width: `${(1 - 3 / w) * 100}%`,
              height: `${(1 - 3 / h) * 100}%`,
              borderRadius: s.marca === 'circulo' ? '50%' : undefined,
              backgroundColor: fondo,
              color: tinta,
              fontSize: `${lado * 0.75 * zoom}px`,
            }}
          >
            {marcado ? MARCAS[s.marca ?? 'uve'] : ''}
          </span>
        )}
        <input
          {...comun}
          type={c.tipo === 'casilla' ? 'checkbox' : 'radio'}
          // Cada página es un grupo: el navegador solo deja uno marcado por grupo, y una
          // opción puede estar repetida en otra hoja.
          name={`${p.grupo}-${c.nombre}`}
          value={s.valor}
          checked={marcado}
          class={cx(comun.class, 'cursor-pointer')}
          onChange={(e) => {
            const si = (e.target as HTMLInputElement).checked;
            relleno.poner(c, si ? (s.valor ?? 'si') : '');
          }}
        />
      </>
    );
  } else if (c.tipo === 'lista' || (c.tipo === 'desplegable' && !c.editable)) {
    const elegidas = c.multiple ? elegidasDeLista(valor) : [valor];
    control = (
      <select
        {...comun}
        multiple={c.multiple}
        size={c.tipo === 'lista' ? 2 : undefined}
        value={c.multiple ? undefined : valor}
        style={estilo}
        onChange={(e) =>
          relleno.poner(
            c,
            [...(e.target as HTMLSelectElement).selectedOptions].map((o) => o.value).join('\n'),
          )
        }
      >
        {/* Sin nada elegido, en el papel no se lee nada. */}
        {c.tipo === 'desplegable' && (
          <option value="">{dentro ? t('pdf.fields.choose') : ''}</option>
        )}
        {(c.opciones ?? []).map((o) => {
          const elegida = elegidas.includes(o);
          return (
            <option
              key={o}
              value={o}
              selected={elegida}
              // Las de un desplegable se abren aparte, con los colores de la pantalla. Las de
              // una lista son parte del campo: se ven o no con él, y la elegida en el azul con
              // el que se dibuja al guardar.
              style={
                c.tipo === 'lista'
                  ? {
                      backgroundColor: tapa && elegida ? enPapel('#003371', modo) : 'transparent',
                      color: tapa && elegida ? enPapel('#ffffff', modo) : 'inherit',
                    }
                  : undefined
              }
            >
              {o}
            </option>
          );
        })}
      </select>
    );
  } else {
    const escribir = {
      ...comun,
      value: texto,
      placeholder: dentro ? c.formato?.ejemplo : undefined,
      maxLength: c.max_longitud || undefined,
      // Lo decide el navegador, salvo en lo que no son palabras o si el formulario no quiere.
      spellcheck: c.sin_corrector || c.formato || c.peine ? false : undefined,
      onInput: (e: Event) => relleno.poner(c, (e.target as HTMLInputElement).value),
      onKeyDown: teclas,
    };
    const lista = c.tipo === 'desplegable' ? `${p.grupo}-${s.orden}-opciones` : undefined;
    // Se reparten el campo sin su borde, como en el dibujo.
    const util = (w - 2) * zoom;
    const casillas = c.peine && c.max_longitud ? util / c.max_longitud : 0;
    control = renglones ? (
      <textarea {...escribir} class={cx(comun.class, 'resize-none')} style={estilo} />
    ) : (
      <>
        <input
          {...escribir}
          {...(lista ? { list: lista } : c.contrasena ? { type: 'password' } : { type: 'text' })}
          autoComplete="off"
          style={
            casillas > 0
              ? {
                  ...estilo,
                  // Cada letra en medio de su casilla; lo que sobra tras la última se corta.
                  fontFamily: 'Courier New, monospace',
                  letterSpacing: `calc(${casillas}px - 1ch)`,
                  paddingLeft: `calc((${casillas}px - 1ch) / 2)`,
                  width: `calc(100% + ${casillas}px)`,
                  textAlign: 'left',
                  // El control sobresale una casilla: el fondo, no.
                  ...(tapa ? fondoDeCasillas(casillas, util, fondo) : {}),
                }
              : estilo
          }
        />
        {lista && (
          <datalist id={lista}>
            {(c.opciones ?? []).map((o) => (
              <option key={o} value={o} />
            ))}
          </datalist>
        )}
      </>
    );
  }
  if (control === null) return null;

  return (
    <div
      ref={caja}
      class="absolute"
      style={{
        left: `${((x + ancho / 2) / pagina.ancho) * 100}%`,
        top: `${((y + alto / 2) / pagina.alto) * 100}%`,
        width: `${w * zoom}px`,
        height: `${h * zoom}px`,
        transform: `translate(-50%, -50%) rotate(${giro}deg)`,
        zIndex: problema ? 3 : dentro ? 2 : 1,
      }}
      onFocusIn={() => {
        alEntrar.current = relleno.valor(c);
        setDentro(true);
      }}
      onFocusOut={() => setDentro(false)}
    >
      {/* `clip` y no `hidden`: lo que solo está oculto se desplaza para enseñar el cursor. */}
      <div class={cx('absolute inset-0', c.peine && 'overflow-clip')}>{control}</div>
      {problema && (
        <p
          id={idAyuda}
          role="alert"
          class="bg-surface text-danger-text border-danger-text pointer-events-none absolute bottom-full left-0 mb-1 w-max max-w-64 rounded border px-2 py-1 text-xs shadow"
        >
          {problema}
        </p>
      )}
    </div>
  );
}
