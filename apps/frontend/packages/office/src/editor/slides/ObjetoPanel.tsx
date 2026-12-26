/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel inferior «Formato del objeto»: lo que tiene cada clase de caja —trazo, volteo,
 * opacidad, sombra, texto, recorte, enlace—. Enseña lo de la caja principal y lo que se
 * cambia va a toda la selección. Las reglas de cada valor están en estilo.ts; aquí solo se
 * pinta y se avisa.
 */
import type { ComponentChildren, JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import { Checkbox } from '@sytue/ui';
import { useT } from '../context';
import { EditorIcon } from '../icons';
import type { ImageCrop } from '../images';
import type { SlideBox, SlideConnector, SlideDash } from '../types';
import type { DocsKey } from '../../i18n';
import {
  GROSORES,
  MARGENES,
  TRAZOS,
  enlaceEscrito,
  grosorDe,
  grosorDeSerie,
  margenDe,
  opacidadDe,
  recorteDe,
  seVoltea,
  trazoDe,
  verticalDe,
} from './estilo';
import { FIELD } from './TemaPanel';

const BTN =
  'border-border text-text hover:bg-bg-subtle aria-pressed:bg-selected inline-flex h-6 min-h-[24px] items-center gap-1 rounded-sm border px-2 text-xs pointer-coarse:min-h-[max(44px,2.75rem)] sytue-focus-ring';
const ROTULO = 'text-text-muted flex items-center gap-1 text-xs';
const CAMPO = `${FIELD} pointer-coarse:min-h-[max(44px,2.75rem)]`;

const TRAZO_KEY: Record<SlideDash, DocsKey> = {
  dash: 'border.style.dashed',
  dot: 'border.style.dotted',
  dashDot: 'slides.line.dashDot',
};
const LADOS: { k: keyof ImageCrop; key: DocsKey; flecha: string }[] = [
  { k: 't', key: 'image.crop.top', flecha: '↑' },
  { k: 'r', key: 'image.crop.right', flecha: '→' },
  { k: 'b', key: 'image.crop.bottom', flecha: '↓' },
  { k: 'l', key: 'image.crop.left', flecha: '←' },
];

/** Un cambio de aspecto: las claves con `undefined` se quitan. */
export type CambioDeAspecto = {
  [K in 'strokeWidth' | 'dash' | 'valign' | 'pad' | 'opacity' | 'shadow' | 'link']?:
    SlideBox[K] | undefined;
};

export function ObjetoPanel(props: {
  /** La caja principal de la selección, o el conector. */
  box: SlideBox | null;
  conn: SlideConnector | null;
  /** En el patrón no: sus cajas no se pulsan al presentar. */
  conEnlace: boolean;
  onChange: (c: CambioDeAspecto) => void;
  onFlip: (eje: 'h' | 'v') => void;
  onCrop: (crop: ImageCrop) => void;
  /** Un fichero para poner en lugar de la imagen (lo reduce y lo comprueba el lienzo). */
  onReplace: (file: File) => void;
}): JSX.Element {
  const t = useT();
  const { box, conn, onChange } = props;
  const forma = box?.kind === 'shape';
  const texto = box !== null && (box.kind === undefined || box.kind === 'text');
  const imagen = box?.kind === 'image';
  const trazo = conn ?? (forma ? box : null);
  return (
    <div
      role="group"
      aria-label={t('slides.object.format')}
      class="border-border bg-surface flex max-h-52 shrink-0 flex-wrap items-center gap-x-4 gap-y-1.5 overflow-auto border-t px-3 py-1.5"
    >
      <span class="text-text text-xs font-semibold">{t('slides.object.format')}</span>
      {!box && !conn && <p class="sytue-meta m-0">{t('slides.object.pick')}</p>}
      {trazo && (
        <Trazo
          grosor={grosorDe(trazo.strokeWidth, forma ? grosorDeSerie(box.shape) : 2)}
          serie={forma ? grosorDeSerie(box.shape) : 2}
          dash={trazoDe(trazo.dash)}
          onChange={onChange}
        />
      )}
      {texto && (
        <>
          <Campo label={t('sheet.valign')}>
            <select
              class={CAMPO}
              value={verticalDe(box.valign) ?? 'top'}
              onChange={(e) => onChange({ valign: verticalDe(e.currentTarget.value) })}
            >
              <option value="top">{t('sheet.valign.top')}</option>
              <option value="middle">{t('sheet.valign.middle')}</option>
              <option value="bottom">{t('sheet.valign.bottom')}</option>
            </select>
          </Campo>
          <Campo label={t('slides.text.margin')}>
            <Opciones
              valor={margenDe(box)}
              valores={MARGENES}
              rotulo={(v) => (v === undefined ? t('layout.margins.normal') : `${v} px`)}
              onChange={(pad) => onChange({ pad })}
            />
          </Campo>
        </>
      )}
      {imagen && (
        <>
          <Reemplazar onFile={props.onReplace} />
          <Recorte crop={recorteDe(box)} onCrop={props.onCrop} />
        </>
      )}
      {box && seVoltea(box) && (
        <span class="flex items-center gap-1">
          {(['h', 'v'] as const).map((eje) => (
            <button
              key={eje}
              type="button"
              class={BTN}
              aria-label={t(eje === 'h' ? 'slides.flip.h' : 'slides.flip.v')}
              title={t(eje === 'h' ? 'slides.flip.h' : 'slides.flip.v')}
              aria-pressed={(eje === 'h' ? box.flipH : box.flipV) === true}
              onClick={() => props.onFlip(eje)}
            >
              <EditorIcon name={eje === 'h' ? 'flipH' : 'flipV'} size="md" />
            </button>
          ))}
        </span>
      )}
      {box && (
        <>
          <Opacidad
            valor={opacidadDe(box)}
            onChange={(opacity) => onChange({ opacity: opacity < 1 ? opacity : undefined })}
          />
          <label class={ROTULO}>
            <Checkbox
              checked={box.shadow === true}
              onChange={(e) => onChange({ shadow: e.currentTarget.checked ? true : undefined })}
            />
            {t('slides.shadow')}
          </label>
          {props.conEnlace && (
            <Enlace
              key={box.id}
              valor={box.link ?? ''}
              onChange={(link) => onChange({ link: link === '' ? undefined : link })}
            />
          )}
        </>
      )}
    </div>
  );
}

function Campo({ label, children }: { label: string; children: ComponentChildren }): JSX.Element {
  return (
    // oxlint-disable-next-line jsx-a11y/label-has-associated-control -- el control va dentro
    <label class={ROTULO}>
      {label}
      {children}
    </label>
  );
}

/** Una lista de medidas; la que lleva la caja, si no es de la lista, se añade. */
function Opciones(props: {
  valor: number | undefined;
  valores: readonly (number | undefined)[];
  rotulo: (v: number | undefined) => string;
  onChange: (v: number | undefined) => void;
}): JSX.Element {
  const { valor, valores } = props;
  const todos = valores.includes(valor) ? valores : [valor, ...valores];
  return (
    <select
      class={CAMPO}
      value={String(valor ?? '')}
      onChange={(e) =>
        props.onChange(e.currentTarget.value === '' ? undefined : Number(e.currentTarget.value))
      }
    >
      {todos.map((v) => (
        <option key={String(v)} value={String(v ?? '')}>
          {props.rotulo(v)}
        </option>
      ))}
    </select>
  );
}

function Trazo(props: {
  grosor: number;
  serie: number;
  dash: SlideDash | undefined;
  onChange: (c: CambioDeAspecto) => void;
}): JSX.Element {
  const t = useT();
  return (
    <>
      <Campo label={t('border.width')}>
        <Opciones
          valor={props.grosor}
          valores={GROSORES}
          rotulo={(v) => `${v} px`}
          onChange={(v) => props.onChange({ strokeWidth: v === props.serie ? undefined : v })}
        />
      </Campo>
      <Campo label={t('slides.line.dash')}>
        <select
          class={CAMPO}
          value={props.dash ?? ''}
          onChange={(e) => props.onChange({ dash: trazoDe(e.currentTarget.value) })}
        >
          <option value="">{t('border.style.solid')}</option>
          {TRAZOS.map((d) => (
            <option key={d} value={d}>
              {t(TRAZO_KEY[d])}
            </option>
          ))}
        </select>
      </Campo>
    </>
  );
}

function Opacidad(props: { valor: number; onChange: (v: number) => void }): JSX.Element {
  const t = useT();
  const pct = Math.round(props.valor * 100);
  return (
    <Campo label={t('watermark.opacity')}>
      <input
        type="range"
        min="0"
        max="100"
        step="5"
        value={pct}
        class="sytue-focus-ring w-24"
        aria-valuetext={`${pct} %`}
        onInput={(e) => props.onChange(Number(e.currentTarget.value) / 100)}
      />
      <span class="w-9 tabular-nums">{pct} %</span>
    </Campo>
  );
}

function Reemplazar({ onFile }: { onFile: (f: File) => void }): JSX.Element {
  const t = useT();
  const ref = useRef<HTMLInputElement>(null);
  return (
    <>
      <button type="button" class={BTN} onClick={() => ref.current?.click()}>
        <EditorIcon name="replaceImage" size="md" /> {t('slides.image.replace')}
      </button>
      <input
        ref={ref}
        type="file"
        accept="image/*"
        class="hidden"
        aria-hidden="true"
        tabIndex={-1}
        onChange={(e) => {
          const f = e.currentTarget.files?.[0];
          e.currentTarget.value = ''; // volver a elegir el mismo fichero también cuenta
          if (f) onFile(f);
        }}
      />
    </>
  );
}

function Recorte(props: {
  crop: ImageCrop | undefined;
  onCrop: (c: ImageCrop) => void;
}): JSX.Element {
  const t = useT();
  const crop = props.crop ?? { t: 0, r: 0, b: 0, l: 0 };
  return (
    <span class={ROTULO}>
      <EditorIcon name="crop" size="md" />
      {t('image.crop.percent')}
      {LADOS.map(({ k, key, flecha }) => (
        <span key={k} class="flex items-center gap-0.5" title={t(key)}>
          <span aria-hidden="true">{flecha}</span>
          <input
            type="number"
            min="0"
            max="90"
            class={`${CAMPO} w-12`}
            aria-label={t(key)}
            value={Math.round(crop[k] * 1000) / 10}
            onChange={(e) => {
              const n = Number(e.currentTarget.value);
              if (Number.isFinite(n)) props.onCrop({ ...crop, [k]: n / 100 });
            }}
          />
        </span>
      ))}
      <button
        type="button"
        class={BTN}
        disabled={props.crop === undefined}
        onClick={() => props.onCrop({ t: 0, r: 0, b: 0, l: 0 })}
      >
        {t('image.crop.reset')}
      </button>
    </span>
  );
}

function Enlace(props: { valor: string; onChange: (v: string) => void }): JSX.Element {
  const t = useT();
  const [mal, setMal] = useState(false);
  const guardar = (el: HTMLInputElement): void => {
    const escrito = el.value.trim();
    if (escrito === props.valor) return setMal(false);
    const href = escrito === '' ? '' : enlaceEscrito(escrito);
    setMal(href === undefined);
    if (href === undefined) return;
    el.value = href;
    props.onChange(href);
  };
  return (
    <Campo label={t('slides.webLink')}>
      <input
        type="text"
        inputMode="url"
        class={`${CAMPO} w-52`}
        value={props.valor}
        maxLength={2000}
        spellcheck={false}
        placeholder={t('insert.link.urlExample')}
        aria-invalid={mal}
        aria-describedby={mal ? 'diapos-enlace-mal' : undefined}
        onChange={(e) => guardar(e.currentTarget)}
        onKeyDown={(e) => {
          if (e.key === 'Enter') guardar(e.currentTarget);
        }}
      />
      {mal && (
        <span id="diapos-enlace-mal" role="alert" class="text-danger-text">
          {t('slides.webLink.invalid')}
        </span>
      )}
    </Campo>
  );
}
