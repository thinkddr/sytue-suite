/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Panel «Accesibilidad»: lo que alguien con lector de pantalla o con baja visión se
 * encontraría mal en este documento, y un clic para ir a cada sitio. Lo busca
 * `accesibilidad.ts` (los mismos casos que la app nativa); aquí se rehace al abrir, al
 * guardarse y al cambiar el contenido por debajo, como el esquema.
 */
import type { JSX } from 'preact';
import { useCallback, useEffect, useState } from 'preact/hooks';
import { Hallazgo as HallazgoDeLista } from '../../components/Hallazgo';
import { revisarAccesibilidad, type Hallazgo, type TipoDeHallazgo } from '../accesibilidad';
import { getEditorRoot } from '../canvas/exec';
import { irAlElemento } from '../canvas/vista';
import type { DocsKey } from '../../i18n';
import type { EditorContext } from '../types';

const ROTULO: Record<TipoDeHallazgo, { titulo: DocsKey; ayuda: DocsKey }> = {
  sinAlternativa: { titulo: 'accessibility.alt', ayuda: 'accessibility.alt.help' },
  saltoDeNivel: { titulo: 'accessibility.level', ayuda: 'accessibility.level.help' },
  tituloVacio: { titulo: 'accessibility.emptyHeading', ayuda: 'accessibility.emptyHeading.help' },
  tablaSinCabecera: { titulo: 'accessibility.table', ayuda: 'accessibility.table.help' },
  enlaceSinTexto: { titulo: 'accessibility.link', ayuda: 'accessibility.link.help' },
  contraste: { titulo: 'accessibility.contrast', ayuda: 'accessibility.contrast.help' },
};

export function AccesibilidadPanel({ ctx }: { ctx: EditorContext }): JSX.Element {
  const { t } = ctx;
  const [hallazgos, setHallazgos] = useState<Hallazgo[] | null>(null);
  const revisar = useCallback((): void => {
    const root = getEditorRoot();
    setHallazgos(root ? revisarAccesibilidad(root) : []);
  }, []);

  // El margen es para que el folio registre su raíz cuando los dos montan a la vez.
  useEffect(() => {
    const espera = window.setTimeout(revisar, 0);
    return () => window.clearTimeout(espera);
  }, [ctx.contentEpoch, ctx.save, revisar]);

  if (hallazgos === null) return <></>;
  if (hallazgos.length === 0) {
    return (
      <p class="text-text-muted m-0 p-3 text-sm" role="status">
        {t('accessibility.ok')}
      </p>
    );
  }
  const tipos = (Object.keys(ROTULO) as TipoDeHallazgo[]).filter((tipo) =>
    hallazgos.some((h) => h.tipo === tipo),
  );
  return (
    <div class="flex flex-col gap-3 py-3">
      <p class="text-text-muted m-0 px-3 text-sm" role="status">
        {t('accessibility.count', { count: hallazgos.length })}
      </p>
      {tipos.map((tipo) => (
        <section key={tipo} aria-label={t(ROTULO[tipo].titulo)}>
          <h3 class="text-text m-0 px-3 text-sm font-semibold">{t(ROTULO[tipo].titulo)}</h3>
          <p class="text-text-muted m-0 px-3 pb-1 text-xs">{t(ROTULO[tipo].ayuda)}</p>
          <ul class="m-0 flex list-none flex-col p-0 px-1">
            {hallazgos
              .filter((h) => h.tipo === tipo)
              .map((h, i) => (
                <HallazgoDeLista
                  key={i}
                  onIr={() => {
                    const root = getEditorRoot();
                    // El folio pudo cambiar por debajo: se revisa otra vez en lugar de
                    // saltar a un nodo que ya no está.
                    if (root?.contains(h.el)) irAlElemento(root, h.el);
                    else revisar();
                  }}
                >
                  {h.texto || t('pdf.comments.goto')}
                </HallazgoDeLista>
              ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
