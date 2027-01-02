/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Diálogo «Presentaciones personalizadas»: se elige una (o se crea), se le pone nombre, se le
 * añaden diapositivas, se ordenan y se presenta. Trabaja sobre una copia: «Guardar» y
 * «Presentar» la escriben de una vez, en un solo paso de deshacer. La lógica está en pases.ts.
 */
import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import type { ComponentChildren, JSX } from 'preact';
import { Button, EmptyState, FieldGroup, IconButton, Input, Modal, Select } from '@sytue/ui';
import { EditorIcon } from '../icons';
import { useT } from '../context';
import type { SlidesModel, SlideShow } from '../types';
import { tituloDeDiapositiva } from './cast';
import { indicesDePase, moverEn, nombreLibre, sanitizePases } from './pases';

export function PasesDialog(props: {
  model: SlidesModel;
  soloLectura: boolean;
  /** La miniatura de una diapositiva (0-based). */
  mini: (i: number) => JSX.Element;
  onGuardar: (pases: SlideShow[]) => void;
  /** Presentar uno, ensayarlo o presentarlo con Cast; se guarda antes lo que se haya cambiado. */
  onPresentar: (pase: SlideShow, modo?: 'ensayo' | 'cast') => void;
  onClose: () => void;
}): JSX.Element {
  const t = useT();
  const { model, soloLectura } = props;
  const nuevo = (hay: readonly SlideShow[]): SlideShow => ({
    id: crypto.randomUUID(),
    name: nombreLibre(hay, (n) => t('slides.shows.defaultName', { n })),
    slides: [],
  });
  const [pases, setPases] = useState<SlideShow[]>(() =>
    model.shows?.length ? model.shows : soloLectura ? [] : [nuevo([])],
  );
  const [cual, setCual] = useState(pases[0]?.id ?? '');
  const pase = pases.find((p) => p.id === cual);
  const cambia = (patch: Partial<SlideShow>): void =>
    setPases((ps) => ps.map((p) => (p.id === cual ? { ...p, ...patch } : p)));

  /* El foco sigue a la diapositiva que se mueve; si su botón se apaga por llegar a la punta,
   * pasa al contrario. Al quitar una, a la que ocupa su sitio. */
  const ordenRef = useRef<HTMLOListElement>(null);
  const focoRef = useRef<{ fila: number; acciones: string[] } | null>(null);
  const ordena = (slides: string[], fila: number, ...acciones: string[]): void => {
    focoRef.current = { fila: Math.min(fila, slides.length - 1), acciones };
    cambia({ slides });
  };
  useLayoutEffect(() => {
    const foco = focoRef.current;
    focoRef.current = null;
    const fila = foco && ordenRef.current?.children[foco.fila];
    for (const a of foco?.acciones ?? []) {
      const b = fila?.querySelector<HTMLButtonElement>(`[data-accion="${a}"]:not(:disabled)`);
      if (b) return b.focus();
    }
  }, [pases]);

  // Un pase sin nombre toma el de serie; sin diapositivas, no se guarda.
  const limpios = (): SlideShow[] =>
    sanitizePases(
      pases.map((p) =>
        p.name.trim() === ''
          ? { ...p, name: nombreLibre(pases, (n) => t('slides.shows.defaultName', { n })) }
          : p,
      ),
    );
  const guardar = (): SlideShow[] => {
    const out = limpios();
    if (!soloLectura) props.onGuardar(out);
    return out;
  };
  const presentar = (modo?: 'ensayo' | 'cast'): void => {
    const p = guardar().find((x) => x.id === cual);
    if (p) props.onPresentar(p, modo);
  };
  const suyas = pase ? indicesDePase(model, pase) : [];
  const nombre = (i: number): string =>
    tituloDeDiapositiva(model.slides[i]) || t('slides.number', { n: i + 1 });

  const fila = (i: number, clave: string, acciones: ComponentChildren): JSX.Element => (
    <li key={clave} class="border-border flex items-center gap-2 border-b py-1.5 last:border-b-0">
      <span class="text-text-muted w-6 shrink-0 text-end text-xs tabular-nums">
        {model.slides[i]?.hidden ? <s>{i + 1}</s> : i + 1}
      </span>
      <span aria-hidden="true" class="shrink-0">
        {props.mini(i)}
      </span>
      <span class="min-w-0 flex-1 truncate text-sm" title={nombre(i)}>
        {nombre(i)}
      </span>
      {acciones}
    </li>
  );
  const lista = 'border-border max-h-72 overflow-y-auto rounded-sm border px-2';

  return (
    <Modal
      open
      onClose={props.onClose}
      title={t('slides.shows')}
      size="lg"
      footer={
        <>
          <Button variant="ghost" onClick={props.onClose}>
            {t(soloLectura ? 'action.close' : 'action.cancel')}
          </Button>
          {!soloLectura && (
            <Button
              variant="secondary"
              onClick={() => {
                guardar();
                props.onClose();
              }}
            >
              {t('action.save')}
            </Button>
          )}
          <Button disabled={suyas.length === 0} onClick={() => presentar()}>
            {t('slides.present')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-3">
        <p class="text-text-muted text-sm">{t('slides.shows.intro')}</p>
        <div class="flex flex-wrap items-end gap-2">
          {pases.length > 0 && (
            <div class="min-w-48 flex-1">
              <Select
                aria-label={t('slides.shows')}
                value={cual}
                onChange={(e) => setCual(e.currentTarget.value)}
              >
                {pases.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name.trim() || '—'}
                  </option>
                ))}
              </Select>
            </div>
          )}
          {!soloLectura && (
            <>
              <Button
                variant="secondary"
                onClick={() => {
                  const p = nuevo(pases);
                  setPases([...pases, p]);
                  setCual(p.id);
                }}
              >
                {t('slides.shows.new')}
              </Button>
              <Button
                variant="ghost"
                disabled={!pase}
                onClick={() => {
                  const quedan = pases.filter((p) => p.id !== cual);
                  setPases(quedan);
                  setCual(quedan[0]?.id ?? '');
                }}
              >
                {t('action.removeItem')}
              </Button>
            </>
          )}
        </div>
        {pase && (
          <>
            {!soloLectura && (
              <FieldGroup label={t('common.name')} htmlFor="slides-pase-nombre">
                <Input
                  id="slides-pase-nombre"
                  value={pase.name}
                  maxLength={200}
                  onInput={(e) => cambia({ name: e.currentTarget.value })}
                />
              </FieldGroup>
            )}
            <div class="grid gap-3 md:grid-cols-2">
              {!soloLectura && (
                <section class="flex min-w-0 flex-col gap-1">
                  <h3 class="text-sm font-semibold">{t('slides.present.grid')}</h3>
                  <ul class={lista}>
                    {model.slides.map((s, i) =>
                      fila(
                        i,
                        s.id,
                        <IconButton
                          size="md"
                          label={`${t('action.add')}: ${t('slides.number', { n: i + 1 })}`}
                          onClick={() => cambia({ slides: [...pase.slides, s.id] })}
                        >
                          <EditorIcon name="plus" />
                        </IconButton>,
                      ),
                    )}
                  </ul>
                </section>
              )}
              <section class="flex min-w-0 flex-col gap-1">
                <h3 class="text-sm font-semibold">{t('slides.shows.order')}</h3>
                {suyas.length === 0 ? (
                  <EmptyState compact title={t('slides.shows.empty')} />
                ) : (
                  <ol ref={ordenRef} class={lista}>
                    {suyas.map((i, k) => {
                      const rotulo = t('slides.number', { n: i + 1 });
                      const ids = suyas.map((j) => model.slides[j]!.id);
                      return fila(
                        i,
                        String(k),
                        !soloLectura && (
                          <span class="flex shrink-0">
                            <IconButton
                              size="md"
                              disabled={k === 0}
                              label={`${t('common.moveUp')}: ${rotulo}`}
                              data-accion="subir"
                              onClick={() => ordena(moverEn(ids, k, -1), k - 1, 'subir', 'bajar')}
                            >
                              <EditorIcon name="chevronUp" />
                            </IconButton>
                            <IconButton
                              size="md"
                              disabled={k === suyas.length - 1}
                              label={`${t('common.moveDown')}: ${rotulo}`}
                              data-accion="bajar"
                              onClick={() => ordena(moverEn(ids, k, 1), k + 1, 'bajar', 'subir')}
                            >
                              <EditorIcon name="chevronDown" />
                            </IconButton>
                            <IconButton
                              size="md"
                              label={`${t('action.removeItem')}: ${rotulo}`}
                              data-accion="quitar"
                              onClick={() =>
                                ordena(
                                  ids.filter((_, j) => j !== k),
                                  k,
                                  'quitar',
                                )
                              }
                            >
                              <EditorIcon name="close" />
                            </IconButton>
                          </span>
                        ),
                      );
                    })}
                  </ol>
                )}
              </section>
            </div>
            <div class="flex flex-wrap gap-2">
              <Button
                variant="secondary"
                size="sm"
                disabled={suyas.length === 0}
                leadingIcon={<EditorIcon name="timer" size="sm" />}
                onClick={() => presentar('ensayo')}
              >
                {t('slides.rehearse')}
              </Button>
              <Button
                variant="secondary"
                size="sm"
                disabled={suyas.length === 0}
                leadingIcon={<EditorIcon name="cast" size="sm" />}
                onClick={() => presentar('cast')}
              >
                {t('slides.cast.present')}
              </Button>
            </div>
          </>
        )}
      </div>
    </Modal>
  );
}
