/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Clasificador determinista de categorías de la bandeja de entrada
 * (Principal, Social, Promociones, Boletines) al estilo de Proton Mail.
 *
 * Misma lógica y mismos vectores compartidos que `apps/fyne/apps/mail/categorias.go`
 * (`apps/fyne/apps/mail/testdata/categorias-bandeja.json`). Conservador por diseño:
 * recibos, facturas, entregas, alertas de seguridad y correo personal permanecen
 * siempre en Principal para no ocultar nunca correo importante.
 */
import { plegar } from '@sytue/i18n';
import type { Conversation } from './utils.js';

export const CATEGORIAS_BANDEJA = ['principal', 'social', 'promociones', 'boletines'] as const;
export type CategoriaBandeja = (typeof CATEGORIAS_BANDEJA)[number];

const DOMINIOS_SOCIALES = [
  'facebookmail.com',
  'facebook.com',
  'instagram.com',
  'linkedin.com',
  'x.com',
  'twitter.com',
  'tiktok.com',
  'redditmail.com',
  'reddit.com',
  'discord.com',
  'discordapp.com',
  'twitch.tv',
  'pinterest.com',
  'snapchat.com',
  'threads.net',
  'bsky.app',
  'strava.com',
  'goodreads.com',
  'nextdoor.com',
  'meetup.com',
  'quora.com',
  'tumblr.com',
];

const DOMINIOS_BOLETINES = [
  'substack.com',
  'beehiiv.com',
  'buttondown.email',
  'buttondown.com',
  'ghost.io',
  'revue.email',
  'convertkit.com',
  'kit.com',
  'medium.com',
  'mailchimp.com',
];

const LOCALES_BOLETINES = new Set([
  'newsletter',
  'newsletters',
  'boletin',
  'boletines',
  'digest',
  'weekly',
  'daily',
  'editorial',
  'edition',
  'news',
  'noticias',
  'dispatch',
]);

const LOCALES_PROMOCIONES = new Set([
  'promo',
  'promos',
  'promocion',
  'promociones',
  'promotions',
  'oferta',
  'ofertas',
  'offer',
  'offers',
  'deals',
  'marketing',
  'sales',
  'rebajas',
  'shop',
  'tienda',
  'campaigns',
  'discounts',
  'descuentos',
  'cupones',
  'store',
]);

const PISTAS_PRINCIPAL = [
  'receipt',
  'recibo',
  'factura',
  'invoice',
  'reembolso',
  'refund',
  'entregado',
  'en reparto',
  'verification',
  'verificacion',
  'codigo de seguridad',
  'codigo de verificacion',
  'security alert',
  'alerta de seguridad',
  'personal access token',
  'order #',
  'order receipt',
  'pedido',
  'delivered',
  'password reset',
  'restablecer contrasena',
  'inicio de sesion',
  'sign-in',
  'two-factor',
  '2fa',
];

const PISTAS_BOLETINES = [
  'newsletter',
  'boletin',
  'resumen semanal',
  'resumen diario',
  'weekly digest',
  'daily digest',
  'issue #',
  'edicion #',
];

const PISTAS_PROMOCIONES = [
  '% off',
  '% de descuento',
  '% dto',
  '% descuento',
  'black friday',
  'cyber monday',
  'flash sale',
  'venta flash',
  'cupon',
  'coupon',
  'codigo promocional',
  'promo code',
  'envio gratis',
  'free shipping',
  'ultimas horas',
  'oferta especial',
  'special offer',
  'rebajas',
  'save up to',
  'ahorra hasta',
  'descuento exclusivo',
  'exclusive offer',
];

function dividirCorreo(correo: string): { local: string; dominio: string } {
  const limpio = correo.trim().toLowerCase();
  const at = limpio.lastIndexOf('@');
  if (at <= 0 || at === limpio.length - 1) return { local: limpio, dominio: '' };
  return { local: limpio.slice(0, at), dominio: limpio.slice(at + 1) };
}

function coincideDominio(dominio: string, lista: readonly string[]): boolean {
  if (!dominio) return false;
  if (dominio.startsWith('mastodon.') || dominio.includes('.mastodon.')) return true;
  return lista.some((d) => dominio === d || dominio.endsWith(`.${d}`));
}

function coincideListaDominios(dominio: string, lista: readonly string[]): boolean {
  if (!dominio) return false;
  return lista.some((d) => dominio === d || dominio.endsWith(`.${d}`));
}

function contieneAlguna(texto: string, pistas: readonly string[]): boolean {
  return pistas.some((p) => texto.includes(p));
}

/** Clasifica un mensaje en su categoría de bandeja. */
export function clasificarMensaje(
  de: string,
  nombreDe: string,
  asunto: string,
  extracto: string,
): CategoriaBandeja {
  const { local, dominio } = dividirCorreo(de);
  const asuntoNorm = plegar(asunto);
  const extractoNorm = plegar(extracto);
  const texto = `${asuntoNorm} ${extractoNorm} ${plegar(nombreDe)}`;

  // Los correos transaccionales, de seguridad o de cuenta nunca salen de Principal.
  if (contieneAlguna(asuntoNorm, PISTAS_PRINCIPAL)) return 'principal';
  if (
    local === 'security' ||
    local === 'facturacion' ||
    local === 'billing' ||
    local === 'receipts'
  ) {
    return 'principal';
  }

  if (coincideDominio(dominio, DOMINIOS_SOCIALES)) return 'social';

  if (
    coincideListaDominios(dominio, DOMINIOS_BOLETINES) ||
    LOCALES_BOLETINES.has(local) ||
    contieneAlguna(asuntoNorm, PISTAS_BOLETINES)
  ) {
    return 'boletines';
  }

  if (
    LOCALES_PROMOCIONES.has(local) ||
    contieneAlguna(asuntoNorm, PISTAS_PROMOCIONES) ||
    contieneAlguna(texto, ['black friday', 'cyber monday', 'codigo promocional', 'promo code'])
  ) {
    return 'promociones';
  }

  return 'principal';
}

/** Categoría de una conversación según su último mensaje. */
export function categoriaDeConversacion(conv: Conversation): CategoriaBandeja {
  const de = conv.latest.from[0];
  return clasificarMensaje(
    de?.email ?? '',
    de?.name ?? '',
    conv.latest.subject,
    conv.latest.preview,
  );
}

/**
 * Filtra conversaciones por categoría de bandeja, conservando la abierta bajo el
 * cursor (como `filtrarConversaciones`).
 */
export function filtrarPorCategoria(
  convs: Conversation[],
  categoria: CategoriaBandeja | null,
  abierta: string | null,
): Conversation[] {
  if (!categoria) return convs;
  return convs.filter((c) => c.threadId === abierta || categoriaDeConversacion(c) === categoria);
}

/** Cuenta cuántas conversaciones sin leer tiene cada categoría de bandeja. */
export function noLeidosPorCategoria(convs: Conversation[]): Record<CategoriaBandeja, number> {
  const out: Record<CategoriaBandeja, number> = {
    principal: 0,
    social: 0,
    promociones: 0,
    boletines: 0,
  };
  for (const c of convs) {
    if (c.unread) out[categoriaDeConversacion(c)] += 1;
  }
  return out;
}

/** Formato compacto del contador del botón flotante «No leídos» (`99+` a partir de 100). */
export function formatoContadorNoLeidos(n: number): string {
  if (n <= 0) return '0';
  return n > 99 ? '99+' : String(n);
}
