/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * seo — utilidades de SEO del sitio público de Sytue One: origen canónico, URLs
 * absolutas, alternos hreflang y datos estructurados JSON-LD (schema.org:
 * Organization, WebSite, SoftwareApplication, BreadcrumbList, FAQPage).
 * docs/CONVENTIONS.md §0.8, docs/operations.md
 *
 * El mapa de idiomas NO vive aquí. Los 26 locales de producto y su etiqueta
 * BCP-47 los fija @sytue/i18n (`LOCALES`, `intlTag`), que es lo que usan también
 * las otras diez apps; duplicarlo aquí solo garantizaba que un día divergieran.
 * Para `<html lang>` y formatos Intl se sigue usando `intlTag(locale)` (`en-GB`,
 * `es-ES`…); para `hreflang` se emite el código de idioma ISO 639-1 (`en`, `es`,
 * `de`, `fr`…) porque cada versión sirve a todos los hablantes de esa lengua en
 * Europa y fuera de ella sin redirigirlos al `x-default`.
 */
import { LOCALES, DEFAULT_LOCALE, intlTag, type Locale } from '@sytue/i18n';
import { localePath, type T } from '../i18n';
import { CURRENCY, SEAT_PRICE_CENTS } from './pricing';
import { PUBLIC_REPO_URL } from './repo';

/** Origen canónico de producción (contrato §1: sytue.eu / www.sytue.eu). */
export const SITE_ORIGIN = 'https://sytue.eu';

/** Imagen social por defecto (OpenGraph/Twitter). PNG 1200x630 en /public. */
export const DEFAULT_OG_IMAGE = '/og/sytue-one.png';

/** Plataformas reales en las que funciona Sytue One (web + escritorio + móvil). */
export const SUITE_OPERATING_SYSTEMS = 'Web, Windows, macOS, Linux, iOS, Android';

/** URL absoluta canónica a partir de una ruta (sin barra final salvo raíz). */
export function absoluteUrl(path: string): string {
  if (/^https?:\/\//.test(path)) return path;
  const p = path.startsWith('/') ? path : `/${path}`;
  const normalized = p !== '/' ? p.replace(/\/$/, '') : '/';
  return `${SITE_ORIGIN}${normalized}`;
}

/**
 * Código `hreflang` para un idioma (ISO 639-1 sin región: `es`, `en`, `de`…).
 * Coincide exactamente con `HREFLANG` en `astro.config.mjs` para que el `<head>`
 * y `sitemap-0.xml` declaren los mismos alternos recíprocos.
 */
export function hreflangCode(locale: Locale): string {
  return locale;
}

/** Enlace alterno hreflang. */
export interface AlternateLink {
  hreflang: string;
  href: string;
}

/**
 * Alternos hreflang de una página, a partir de su ruta BASE (la del inglés, sin
 * prefijo: '/', '/office', '/downloads', '/product/mail').
 *
 * `locales` es la lista de idiomas en los que esa página EXISTE de verdad, y es
 * obligatoria por diseño: un `hreflang` hacia una traducción que no existe manda
 * al rastreador a un 404 y le enseña a desconfiar del resto.
 *
 * `x-default` apunta al inglés, y solo si el inglés está entre los alternos.
 */
export function hreflangAlternates(path: string, locales: readonly Locale[]): AlternateLink[] {
  const alternates: AlternateLink[] = locales.map((locale) => ({
    hreflang: hreflangCode(locale),
    href: absoluteUrl(localePath(locale, path)),
  }));
  if (locales.includes(DEFAULT_LOCALE)) {
    alternates.push({
      hreflang: 'x-default',
      href: absoluteUrl(localePath(DEFAULT_LOCALE, path)),
    });
  }
  return alternates;
}

/** Idiomas del sitio en ISO 639-1, para `inLanguage` / `knowsLanguage` de JSON-LD. */
const SITE_LANGUAGES: string[] = LOCALES.map(hreflangCode);

/**
 * Datos estructurados JSON-LD de la organización (schema.org/Organization).
 * Se emite en la portada y en la página pilar de ofimática. Identidad legal real
 * en Madrid (España, UE), logo, contacto y `sameAs` al repo cuando esté activo.
 */
export function organizationJsonLd(t: T): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'Organization',
    // @id estable entre idiomas: es LA MISMA entidad, no una por traducción.
    '@id': `${SITE_ORIGIN}/#organization`,
    name: 'Sytue',
    legalName: 'Sytue Projects, S.L.',
    url: SITE_ORIGIN,
    logo: {
      '@type': 'ImageObject',
      url: absoluteUrl('/og/logo.png'),
    },
    email: 'soporte@sytue.eu',
    description: t('seo.org.description'),
    slogan: t('seo.org.slogan'),
    address: {
      '@type': 'PostalAddress',
      streetAddress: 'Calle Atenas, 10',
      postalCode: '28822',
      addressLocality: 'Coslada',
      addressRegion: 'Madrid',
      addressCountry: 'ES',
    },
    areaServed: {
      '@type': 'AdministrativeArea',
      name: 'European Union',
    },
    knowsLanguage: SITE_LANGUAGES,
    contactPoint: [
      {
        '@type': 'ContactPoint',
        contactType: 'sales',
        email: 'ventas@sytue.eu',
        areaServed: 'EU',
        availableLanguage: SITE_LANGUAGES,
      },
      {
        '@type': 'ContactPoint',
        contactType: 'customer support',
        email: 'soporte@sytue.eu',
        areaServed: 'EU',
        availableLanguage: SITE_LANGUAGES,
      },
    ],
    ...(PUBLIC_REPO_URL ? { sameAs: [PUBLIC_REPO_URL] } : {}),
  };
}

/**
 * Datos estructurados del sitio (schema.org/WebSite): ancla la marca y el nombre
 * alternativo en el idioma de la página actual.
 */
export function webSiteJsonLd(locale: Locale, t: T): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'WebSite',
    '@id': `${SITE_ORIGIN}/#website`,
    url: absoluteUrl(localePath(locale, '/')),
    name: 'Sytue One',
    alternateName: t('seo.website.alternateName'),
    description: t('meta.home.description'),
    inLanguage: intlTag(locale),
    publisher: { '@id': `${SITE_ORIGIN}/#organization` },
  };
}

/**
 * El precio de los planes de pago de la suite, en UN SOLO SITIO.
 *
 * Las cifras salen de `pricing.ts`, el espejo comprobado de commerce en Go: el
 * JSON-LD declara lo que se anuncia y se cobra en `PricingPlans.astro`.
 */
export const PRECIO_SUITE = {
  importe: SEAT_PRICE_CENTS.pro / 100,
  enterprise: SEAT_PRICE_CENTS.enterprise / 100,
  moneda: CURRENCY,
} as const;

/**
 * Las ofertas reales de la suite en schema.org (Gratis personal + Pro + Enterprise).
 *
 * Cada `Offer` incluye `price` y `priceCurrency` en el nivel superior —como pide
 * Google Rich Results para `SoftwareApplication`— y, en los planes de pago por
 * usuario y mes, añade `UnitPriceSpecification` con `unitText: 'user'`,
 * `referenceQuantity` en meses (`MON`) y `valueAddedTaxIncluded: false` para que
 * ningún agregador confunda el precio por usuario con el de toda la organización.
 */
export function ofertasSuite(t: T): Record<string, unknown>[] {
  return [
    {
      '@type': 'Offer',
      name: t('home.pricing.personal.title'),
      price: '0',
      priceCurrency: PRECIO_SUITE.moneda,
      availability: 'https://schema.org/InStock',
      description: `${t('home.pricing.personal.freeStorage')}. ${t('home.pricing.personal.freeBody')}`,
    },
    {
      '@type': 'Offer',
      name: t('home.pricing.pro.title'),
      price: PRECIO_SUITE.importe.toFixed(2),
      priceCurrency: PRECIO_SUITE.moneda,
      availability: 'https://schema.org/InStock',
      description: `${t('home.pricing.pro.storage')}. ${t('seo.offer.description')}`,
      priceSpecification: {
        '@type': 'UnitPriceSpecification',
        price: PRECIO_SUITE.importe.toFixed(2),
        priceCurrency: PRECIO_SUITE.moneda,
        unitText: 'user',
        valueAddedTaxIncluded: false,
        referenceQuantity: {
          '@type': 'QuantitativeValue',
          value: 1,
          unitCode: 'MON',
        },
      },
    },
    {
      '@type': 'Offer',
      name: t('home.pricing.enterprise.title'),
      price: PRECIO_SUITE.enterprise.toFixed(2),
      priceCurrency: PRECIO_SUITE.moneda,
      availability: 'https://schema.org/InStock',
      description: `${t('home.pricing.enterprise.storage')}. ${t('home.pricing.enterprise.support')}`,
      priceSpecification: {
        '@type': 'UnitPriceSpecification',
        price: PRECIO_SUITE.enterprise.toFixed(2),
        priceCurrency: PRECIO_SUITE.moneda,
        unitText: 'user',
        valueAddedTaxIncluded: false,
        referenceQuantity: {
          '@type': 'QuantitativeValue',
          value: 1,
          unitCode: 'MON',
        },
      },
    },
  ];
}

/**
 * Datos estructurados del producto (schema.org/SoftwareApplication): Sytue One
 * como suite ofimática y de productividad europea alojada 100 % en la UE.
 */
export function softwareApplicationJsonLd(locale: Locale, t: T): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    '@id': `${SITE_ORIGIN}/#software`,
    name: 'Sytue One',
    alternateName: t('seo.office.appName'),
    applicationCategory: 'BusinessApplication',
    applicationSubCategory: 'OfficeSuite',
    operatingSystem: SUITE_OPERATING_SYSTEMS,
    url: absoluteUrl(localePath(locale, '/')),
    downloadUrl: absoluteUrl(localePath(locale, '/downloads')),
    description: t('seo.software.description'),
    keywords: t('seo.software.keywords'),
    inLanguage: SITE_LANGUAGES,
    provider: { '@id': `${SITE_ORIGIN}/#organization` },
    offers: ofertasSuite(t),
    featureList: [
      t('seo.software.f1'),
      t('seo.software.f2'),
      t('seo.software.f3'),
      t('seo.software.f4'),
    ],
  };
}

/**
 * Datos estructurados específicos de la página pilar `/office` (`OfficeSuite`):
 * refuerza la relación entre Sytue One y la suite ofimática europea (Docus,
 * Calcus, Diapos, CertiPDF + correo, nube y colaboración).
 */
export function officeApplicationJsonLd(locale: Locale, t: T): Record<string, unknown> {
  const pageUrl = absoluteUrl(localePath(locale, '/office'));
  return {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    '@id': `${pageUrl}#office`,
    name: t('seo.office.appName'),
    applicationCategory: 'BusinessApplication',
    applicationSubCategory: 'OfficeSuite',
    operatingSystem: SUITE_OPERATING_SYSTEMS,
    url: pageUrl,
    downloadUrl: absoluteUrl(localePath(locale, '/downloads')),
    description: t('meta.office.description'),
    keywords: t('seo.software.keywords'),
    inLanguage: intlTag(locale),
    isPartOf: { '@id': `${SITE_ORIGIN}/#software` },
    provider: { '@id': `${SITE_ORIGIN}/#organization` },
    offers: ofertasSuite(t),
    featureList: [
      t('office.apps.docs.summary'),
      t('office.apps.sheets.summary'),
      t('office.apps.slides.summary'),
      t('office.apps.pdf.summary'),
      t('seo.software.f2'),
      t('seo.software.f4'),
    ],
  };
}

export interface BreadcrumbItem {
  name: string;
  url: string;
}

/** Datos estructurados de migas de pan (schema.org/BreadcrumbList). */
export function breadcrumbJsonLd(items: readonly BreadcrumbItem[]): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'BreadcrumbList',
    itemListElement: items.map((item, idx) => ({
      '@type': 'ListItem',
      position: idx + 1,
      name: item.name,
      item: absoluteUrl(item.url),
    })),
  };
}

export interface FaqItem {
  question: string;
  answer: string;
}

/** Datos estructurados de preguntas frecuentes (schema.org/FAQPage). */
export function faqPageJsonLd(items: readonly FaqItem[]): Record<string, unknown> {
  return {
    '@context': 'https://schema.org',
    '@type': 'FAQPage',
    mainEntity: items.map((item) => ({
      '@type': 'Question',
      name: item.question,
      acceptedAnswer: {
        '@type': 'Answer',
        text: item.answer,
      },
    })),
  };
}

/**
 * Compone una meta description de ficha de producto entre ~110 y 158 caracteres:
 * el reclamo suelto ronda los 50 caracteres y se quedaba corto para el fragmento
 * de Google. Añade puntos reales de la ficha sin cortar palabras por la mitad.
 */
export function productMetaDescription(
  nombre: string,
  tagline: string,
  points: readonly string[],
): string {
  const MAX = 158;
  const base = `${nombre}: ${tagline}`;
  let out = base;
  for (const point of points) {
    const candidate = `${out} ${point}`;
    if (candidate.length <= MAX) {
      out = candidate;
    } else if (out === base && base.length < 115) {
      const cut = candidate.slice(0, MAX - 1);
      const lastSpace = cut.lastIndexOf(' ');
      out = `${lastSpace > base.length ? cut.slice(0, lastSpace) : cut}…`;
      break;
    } else {
      break;
    }
  }
  return out.length <= MAX ? out : `${out.slice(0, MAX - 1).trimEnd()}…`;
}
