/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import type { Seccion, Sitio } from '@sytue/pages-render';

const estilo = {
  font: 'body',
  size: [16, 16, 16],
  line_height: 1.4,
  weight: 400,
  letter_spacing: 0,
} as const;
export const columna = {
  direction: 'column',
  gap: 0,
  padding: [0, 0, 0, 0],
  align: 'start',
  justify: 'start',
  wrap: false,
} satisfies Seccion['layout'];

/** Un sitio pequeño que se puede guardar y publicar, para las pruebas del editor. */
export const sitio = (): Sitio => ({
  version: 1,
  languages: { default: 'es', others: ['en'] },
  theme: {
    colors: {
      background: '#ffffff',
      text: '#111111',
      primary: '#165c9c',
      on_primary: '#ffffff',
      muted: '#596473',
      border: '#dddddd',
    },
    fonts: { heading: 'figtree', body: 'figtree' },
    text_styles: Object.fromEntries(
      ['h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'body', 'small', 'label', 'button'].map((k) => [
        k,
        structuredClone(estilo),
      ]),
    ) as unknown as Sitio['theme']['text_styles'],
    radius: { sm: 4, md: 8, lg: 12 },
    container: 960,
  },
  header: null,
  footer: null,
  components: [],
  seo: { site_name: { es: 'Aurora', en: 'Aurora' } },
  pages: [
    {
      id: 'pagina0001',
      slug: { es: '', en: '' },
      title: { es: 'Inicio', en: 'Home' },
      description: { es: 'Taller Aurora', en: 'Aurora workshop' },
      show_header: true,
      show_footer: true,
      sections: [
        {
          id: 'seccion001',
          type: 'section',
          kind: 'hero',
          anchor: 'portada',
          full_bleed: false,
          layout: columna,
          children: [
            {
              id: 'texto00001',
              type: 'text',
              tag: 'p',
              content: {
                es: [{ text: 'Reunión en ' }, { text: 'Aurora', bold: true }, { text: '.' }],
                en: [{ text: 'Meeting at Aurora.' }],
              },
            },
            {
              id: 'imagen0001',
              type: 'image',
              src: { asset: 'foto-1' },
              alt: { es: 'Taller', en: 'Workshop' },
              fit: 'cover',
            },
          ],
        },
      ],
    },
  ],
});
