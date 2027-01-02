/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Pruebas unitarias de las utilidades SEO del sitio público (`seo.ts`):
 * alternos hreflang ISO 639-1, entidad Organization europea real, ofertas
 * coherentes con `pricing.ts`, JSON-LD de la página pilar `/office`,
 * migas de pan, FAQPage y composición de meta descriptions de producto.
 */
import { describe, expect, test } from 'bun:test';
import { LOCALES } from '@sytue/i18n';
import { useT } from '../i18n';
import { PUBLIC_REPO_URL } from './repo';
import {
  SITE_ORIGIN,
  SUITE_OPERATING_SYSTEMS,
  absoluteUrl,
  breadcrumbJsonLd,
  faqPageJsonLd,
  hreflangAlternates,
  hreflangCode,
  officeApplicationJsonLd,
  ofertasSuite,
  organizationJsonLd,
  productMetaDescription,
  softwareApplicationJsonLd,
  webSiteJsonLd,
} from './seo';

describe('hreflang y URLs canónicas', () => {
  test('emite códigos de idioma ISO 639-1 sin región y x-default hacia inglés', () => {
    const alts = hreflangAlternates('/office', LOCALES);
    expect(alts.length).toBe(LOCALES.length + 1);
    expect(alts.find((a) => a.hreflang === 'es')).toEqual({
      hreflang: 'es',
      href: `${SITE_ORIGIN}/es/office`,
    });
    expect(alts.find((a) => a.hreflang === 'en')).toEqual({
      hreflang: 'en',
      href: `${SITE_ORIGIN}/office`,
    });
    expect(alts.find((a) => a.hreflang === 'x-default')).toEqual({
      hreflang: 'x-default',
      href: `${SITE_ORIGIN}/office`,
    });
    // Sin códigos con región que dejen fuera Austria, Bélgica o Latinoamérica.
    expect(alts.some((a) => a.hreflang.includes('-') && a.hreflang !== 'x-default')).toBe(false);
  });

  test('hreflangCode coincide con cada código de idioma de producto', () => {
    for (const locale of LOCALES) expect(hreflangCode(locale)).toBe(locale);
  });

  test('absoluteUrl normaliza barras finales salvo la raíz', () => {
    expect(absoluteUrl('/')).toBe(`${SITE_ORIGIN}/`);
    expect(absoluteUrl('/es/office/')).toBe(`${SITE_ORIGIN}/es/office`);
    expect(absoluteUrl('https://sytue.eu/es')).toBe('https://sytue.eu/es');
  });
});

describe('datos estructurados JSON-LD', () => {
  test('Organization declara Sytue Projects, S.L., dirección en Madrid y sin enlaces muertos', () => {
    const org = organizationJsonLd(useT('es'));
    expect(org['@type']).toBe('Organization');
    expect(org.legalName).toBe('Sytue Projects, S.L.');
    expect(org.email).toBe('soporte@sytue.eu');
    if (PUBLIC_REPO_URL) {
      expect(org.sameAs).toEqual([PUBLIC_REPO_URL]);
    } else {
      expect(org.sameAs).toBeUndefined();
    }
    expect(JSON.stringify(org)).not.toContain('github.com/sytue');
    expect((org.address as Record<string, unknown>).addressCountry).toBe('ES');
  });

  test('WebSite y SoftwareApplication en español reflejan URL localizada, plataformas y las tres ofertas', () => {
    const t = useT('es');
    const site = webSiteJsonLd('es', t);
    expect(site.url).toBe(`${SITE_ORIGIN}/es`);
    expect(site.inLanguage).toBe('es-ES');
    expect(String(site.alternateName).toLowerCase()).toContain('office europeo');

    const app = softwareApplicationJsonLd('es', t);
    expect(app.url).toBe(`${SITE_ORIGIN}/es`);
    expect(app.downloadUrl).toBe(`${SITE_ORIGIN}/es/downloads`);
    expect(app.operatingSystem).toBe(SUITE_OPERATING_SYSTEMS);
    expect(app.applicationSubCategory).toBe('OfficeSuite');
    expect(String(app.keywords).toLowerCase()).toContain('office europeo');

    const offers = ofertasSuite(t);
    expect(offers.map((o) => o.price)).toEqual(['0', '5.00', '25.00']);
    for (const offer of offers) expect(offer.priceCurrency).toBe('EUR');
  });

  test('officeApplicationJsonLd ancla la página pilar `/es/office`', () => {
    const t = useT('es');
    const office = officeApplicationJsonLd('es', t);
    expect(office.url).toBe(`${SITE_ORIGIN}/es/office`);
    expect(office.applicationSubCategory).toBe('OfficeSuite');
    expect(String(office.name).toLowerCase()).toContain('office europeo');
  });

  test('breadcrumbJsonLd y faqPageJsonLd generan listas válidas de schema.org', () => {
    const bc = breadcrumbJsonLd([
      { name: 'Sytue One', url: '/es' },
      { name: 'Office europeo', url: '/es/office' },
    ]);
    const items = bc.itemListElement as Record<string, unknown>[];
    expect(items).toHaveLength(2);
    expect(items[0]?.position).toBe(1);
    expect(items[1]?.item).toBe(`${SITE_ORIGIN}/es/office`);

    const faq = faqPageJsonLd([{ question: '¿Qué es?', answer: 'Un office europeo.' }]);
    const entities = faq.mainEntity as Record<string, unknown>[];
    expect(faq['@type']).toBe('FAQPage');
    expect(entities).toHaveLength(1);
    expect(entities[0]?.name).toBe('¿Qué es?');
  });
});

describe('productMetaDescription', () => {
  test('enriquece reclamos cortos y respeta el límite de fragmento de Google', () => {
    const desc = productMetaDescription('Sytue Docus', 'Documentos en tiempo real.', [
      'Escribe a varias manos, con presencia y cambios al instante.',
      'Exporta a ODT, DOCX y PDF; abre ficheros de Word desde Drive.',
    ]);
    expect(desc.startsWith('Sytue Docus: ')).toBe(true);
    expect(desc.length).toBeGreaterThan(80);
    expect(desc.length).toBeLessThanOrEqual(158);
  });
});
