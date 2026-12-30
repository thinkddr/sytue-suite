/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ecuación» de Docus y de Diapos: escribirla en LaTeX, o con las plantillas y los símbolos, viendo cómo queda. Con
 * el cursor en una, la cambia. El gemelo de Fyne es `dialogoEcuacion` (docus/ecuaciones.go).
 */
import type { JSX } from 'preact';
import { useEffect, useRef, useState } from 'preact/hooks';
import {
  Button,
  FieldGroup,
  Modal,
  SegmentedControl,
  Select,
  Textarea,
  describedBy,
} from '@sytue/ui';
import type { DocsKey } from '../../i18n';
import { ecuacionDelCursor, latexDe, ponerEcuacion, vaAparte } from '../canvas/ecuaciones';
import { getEditorRoot, rangoVivo } from '../canvas/exec';
import {
  HUECO,
  MAX_LATEX,
  PALETAS,
  PLANTILLAS,
  ecuacionHtml,
  insertarPieza,
  limpiar,
  loRaro,
  mathml,
  type Escritura,
  type Paleta,
} from '../ecuaciones';
import { dispatchSlidesMobileAction, getSlidesSelection } from '../slides/mando';
import type { EditorContext } from '../types';

const NOMBRES: Readonly<Record<string, DocsKey>> = {
  fraction: 'eq.fraction',
  superscript: 'format.superscript',
  subscript: 'format.subscript',
  scripts: 'eq.scripts',
  root: 'eq.root',
  nthRoot: 'eq.nthRoot',
  sum: 'eq.sum',
  product: 'eq.product',
  integral: 'eq.integral',
  limit: 'eq.limit',
  parentheses: 'sheet.mask.parens',
  binomial: 'eq.binomial',
  matrix: 'drawing.diagram.matriz',
  cases: 'eq.cases',
  vector: 'eq.vector',
  overline: 'eq.overline',
  text: 'watermark.text',
};
const PALETA: Readonly<Record<Paleta, DocsKey>> = {
  griego: 'chars.group.griego',
  operadores: 'eq.operators',
  relaciones: 'eq.relations',
  flechas: 'chars.group.flechas',
  simbolos: 'chars.group.simbolos',
};

const TECLA =
  'sytue-focus-ring flex h-9 min-w-9 items-center justify-center rounded-sm border-0 bg-transparent px-1.5 text-base hover:bg-bg-subtle';

/** El MathML de una ecuación: lo escapa todo `mathml`. */
const Pintada = ({ latex, aparte }: { latex: string; aparte: boolean }): JSX.Element => (
  <span dangerouslySetInnerHTML={{ __html: mathml(latex, aparte) }} />
);

/** ¿Hay un cursor donde ponerla? En Diapos, el de la caja elegida, aunque el foco ya esté en la cinta;
 *  sin él, la ecuación va sola en una caja nueva, como en PowerPoint. */
function hayCursor(kind: EditorContext['kind']): boolean {
  if (kind !== 'presentation') return true;
  const raiz = getEditorRoot();
  return (
    !!raiz?.isConnected &&
    raiz.dataset['slidebox'] === getSlidesSelection().box &&
    rangoVivo() !== null
  );
}

export function EcuacionDialog({
  ctx,
  onClose,
}: {
  ctx: EditorContext;
  onClose: () => void;
}): JSX.Element {
  const t = ctx.t;
  const [enCursor] = useState(() => hayCursor(ctx.kind));
  const [vieja] = useState(() => (enCursor ? ecuacionDelCursor() : null));
  const [latex, setLatex] = useState(vieja ? latexDe(vieja) : '');
  const [aparte, setAparte] = useState(vieja ? vaAparte(vieja) : !enCursor);
  const [paleta, setPaleta] = useState<Paleta>('griego');
  const campo = useRef<HTMLTextAreaElement>(null);
  const elegir = useRef<Escritura | null>(null);
  const raro = loRaro(latex);

  // Lo elegido se repone cuando el campo ya tiene su texto nuevo.
  useEffect(() => {
    const e = elegir.current;
    if (!e || !campo.current) return;
    elegir.current = null;
    campo.current.focus();
    campo.current.setSelectionRange(e.ini, e.fin);
  });

  const poner = (pieza: string): void => {
    const c = campo.current;
    if (!c) return;
    const e = insertarPieza({ texto: latex, ini: c.selectionStart, fin: c.selectionEnd }, pieza);
    if (e.texto.length > MAX_LATEX) return;
    elegir.current = e;
    setLatex(e.texto);
  };
  const guardar = (): void => {
    if (!latex.trim()) return;
    onClose();
    if (enCursor) ponerEcuacion(vieja, latex, aparte);
    else dispatchSlidesMobileAction('ecuacion', ecuacionHtml(limpiar(latex), aparte));
  };

  return (
    <Modal
      open
      onClose={onClose}
      title={t('insert.equation')}
      size="lg"
      footer={
        <>
          {vieja && (
            <Button
              variant="ghost"
              class="mr-auto"
              onClick={() => {
                onClose();
                ponerEcuacion(vieja, '', false);
              }}
            >
              {t('tile.delete')}
            </Button>
          )}
          <Button variant="ghost" onClick={onClose}>
            {t('action.cancel')}
          </Button>
          <Button disabled={!latex.trim()} onClick={guardar}>
            {t(vieja ? 'action.save' : 'action.insert')}
          </Button>
        </>
      }
    >
      <form
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          guardar();
        }}
      >
        <FieldGroup
          htmlFor="sytue-ecuacion"
          label={t('eq.latex')}
          help={t('eq.hint')}
          {...(raro && { error: t('eq.unknown', { what: raro }) })}
        >
          <Textarea
            ref={campo}
            id="sytue-ecuacion"
            data-autofocus
            rows={2}
            class="font-mono"
            autocomplete="off"
            autocapitalize="off"
            spellcheck={false}
            maxLength={MAX_LATEX}
            invalid={raro !== ''}
            aria-describedby={describedBy('sytue-ecuacion', t('eq.hint'), raro)}
            value={latex}
            onInput={(e) => setLatex(e.currentTarget.value)}
            onKeyDown={(e) => {
              if (e.isComposing || e.shiftKey || e.altKey) return;
              if (e.key !== 'Enter' && e.key !== 'Tab') return;
              // Los dos llevan al siguiente hueco; sin más huecos, Intro guarda y Tabulador sale.
              const hueco = latex.indexOf(HUECO, e.currentTarget.selectionEnd);
              if (hueco < 0 && e.key === 'Tab') return;
              e.preventDefault();
              if (hueco < 0) guardar();
              else e.currentTarget.setSelectionRange(hueco, hueco + HUECO.length);
            }}
          />
        </FieldGroup>
        <div class="flex flex-col gap-1.5">
          <span class="text-sm font-semibold">{t('sheet.preview')}</span>
          {/* El papel es blanco también en el tema oscuro. */}
          <div
            class="border-border flex min-h-20 items-center justify-center overflow-x-auto rounded-sm border px-3 py-2 text-xl"
            style={{ backgroundColor: '#ffffff', color: '#0a0a0a' }}
            data-vista-previa
          >
            <Pintada latex={latex || HUECO} aparte={aparte} />
          </div>
        </div>
        <SegmentedControl<'linea' | 'aparte'>
          aria-label={t('pdf.dialog.firmar.posicion')}
          valor={aparte ? 'aparte' : 'linea'}
          onChange={(v) => setAparte(v === 'aparte')}
          opciones={[
            { valor: 'linea', rotulo: t('eq.inline') },
            { valor: 'aparte', rotulo: t('eq.block') },
          ]}
        />
        <section aria-label={t('list.templates.heading')}>
          <h3 class="sytue-label m-0 mb-0.5">{t('list.templates.heading')}</h3>
          <div class="flex flex-wrap">
            {PLANTILLAS.map(([id, pieza]) => (
              <button
                key={id}
                type="button"
                class={TECLA}
                aria-label={t(NOMBRES[id]!)}
                title={t(NOMBRES[id]!)}
                onClick={() => poner(pieza)}
              >
                <span aria-hidden="true">
                  <Pintada latex={pieza} aparte={false} />
                </span>
              </button>
            ))}
          </div>
        </section>
        <section aria-label={t(PALETA[paleta])}>
          <Select
            size="sm"
            class="mb-1 w-48"
            aria-label={t('insert.symbol')}
            value={paleta}
            onChange={(e) => setPaleta(e.currentTarget.value as Paleta)}
          >
            {(Object.keys(PALETAS) as Paleta[]).map((p) => (
              <option key={p} value={p}>
                {t(PALETA[p])}
              </option>
            ))}
          </Select>
          <div class="flex flex-wrap">
            {PALETAS[paleta].map(([orden, c]) => (
              <button
                key={orden}
                type="button"
                class={TECLA}
                aria-label={`${c} \\${orden}`}
                title={`\\${orden}`}
                onClick={() => poner(`\\${orden} `)}
              >
                {c}
              </button>
            ))}
          </div>
        </section>
      </form>
    </Modal>
  );
}
