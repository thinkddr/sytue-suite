/**
 * Las descripciones de la lanzadera del Hub (`app.<clave>.description`) dicen qué hay
 * dentro de cada app. Mail, Calendar y Contacts repetían su propio nombre («Calendar /
 * Calendar», «Contacts / Contacts» en inglés y en francés) o solo lo traducían, mientras
 * las demás listaban lo que llevan («Notes, notebooks and ideas»). Ahora las tres son
 * listas de lo que guardan, en los 26 idiomas.
 */
import { expect, test } from 'bun:test';
import { LOCALES } from './locale.js';
import { catalogs } from './messages/index.js';

const NOMBRES = { mail: 'Mail', calendar: 'Calendar', contacts: 'Contacts' } as const;

test('Mail, Calendar y Contacts no se describen con su nombre, sino con lo que llevan', () => {
  for (const locale of LOCALES) {
    for (const [clave, nombre] of Object.entries(NOMBRES)) {
      const d = catalogs[locale]?.[`app.${clave}.description` as never] as unknown as string;
      expect(typeof d).toBe('string');
      expect(d.toLowerCase()).not.toBe(nombre.toLowerCase());
      // Una lista, como las de las demás («Notes, notebooks and ideas»).
      if (!d.includes(',')) throw new Error(`${locale}: «${d}» no dice qué hay en ${nombre}`);
    }
  }
});
