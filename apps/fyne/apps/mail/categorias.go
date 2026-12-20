// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// CategoriaBandeja son las categorías de la bandeja de entrada al estilo de Proton Mail
// (paridad con `apps/frontend/apps/mail/src/components/categorias.ts`).
type CategoriaBandeja string

// Las cuatro categorías de la bandeja de entrada, en el orden de la franja móvil.
const (
	CategoriaPrincipal   CategoriaBandeja = "principal"
	CategoriaSocial      CategoriaBandeja = "social"
	CategoriaPromociones CategoriaBandeja = "promociones"
	CategoriaBoletines   CategoriaBandeja = "boletines"
)

// CategoriasBandeja es el orden visible de las píldoras de categoría.
var CategoriasBandeja = []CategoriaBandeja{
	CategoriaPrincipal,
	CategoriaSocial,
	CategoriaPromociones,
	CategoriaBoletines,
}

var claveCategoria = map[CategoriaBandeja]string{
	CategoriaPrincipal:   "category.primary",
	CategoriaSocial:      "category.social",
	CategoriaPromociones: "category.promotions",
	CategoriaBoletines:   "category.newsletters",
}

var dominiosSociales = strings.Fields(
	"facebookmail.com facebook.com instagram.com linkedin.com " +
		"x.com twitter.com tiktok.com redditmail.com reddit.com " +
		"discord.com discordapp.com twitch.tv pinterest.com " +
		"snapchat.com threads.net bsky.app strava.com " +
		"goodreads.com nextdoor.com meetup.com quora.com tumblr.com",
)

var dominiosBoletines = strings.Fields(
	"substack.com beehiiv.com buttondown.email buttondown.com " +
		"ghost.io revue.email convertkit.com kit.com " +
		"medium.com mailchimp.com",
)

var localesBoletines = map[string]bool{
	"newsletter": true, "newsletters": true, "boletin": true, "boletines": true,
	"digest": true, "weekly": true, "daily": true, "editorial": true,
	"edition": true, "news": true, "noticias": true, "dispatch": true,
}

var localesPromociones = map[string]bool{
	"promo": true, "promos": true, "promocion": true, "promociones": true,
	"promotions": true, "oferta": true, "ofertas": true, "offer": true,
	"offers": true, "deals": true, "marketing": true, "sales": true,
	"rebajas": true, "shop": true, "tienda": true, "campaigns": true,
	"discounts": true, "descuentos": true, "cupones": true, "store": true,
}

var pistasPrincipal = []string{
	"receipt", "recibo", "factura", "invoice", "reembolso", "refund",
	"entregado", "en reparto", "verification", "verificacion",
	"codigo de seguridad", "codigo de verificacion", "security alert",
	"alerta de seguridad", "personal access token", "order #",
	"order receipt", "pedido", "delivered", "password reset",
	"restablecer contrasena", "inicio de sesion", "sign-in",
	"two-factor", "2fa",
}

var pistasBoletines = []string{
	"newsletter", "boletin", "resumen semanal", "resumen diario",
	"weekly digest", "daily digest", "issue #", "edicion #",
}

var pistasPromociones = []string{
	"% off", "% de descuento", "% dto", "% descuento",
	"black friday", "cyber monday", "flash sale", "venta flash",
	"cupon", "coupon", "codigo promocional", "promo code",
	"envio gratis", "free shipping", "ultimas horas",
	"oferta especial", "special offer", "rebajas",
	"save up to", "ahorra hasta", "descuento exclusivo", "exclusive offer",
}

var pistasPromoTexto = []string{
	"black friday", "cyber monday", "codigo promocional", "promo code",
}

func dividirCorreoCategoria(correo string) (local, dominio string) {
	limpio := strings.ToLower(strings.TrimSpace(correo))
	at := strings.LastIndexByte(limpio, '@')
	if at <= 0 || at == len(limpio)-1 {
		return limpio, ""
	}
	return limpio[:at], limpio[at+1:]
}

func coincideDominioSocial(dominio string) bool {
	if dominio == "" {
		return false
	}
	if strings.HasPrefix(dominio, "mastodon.") || strings.Contains(dominio, ".mastodon.") {
		return true
	}
	return coincideDominioLista(dominio, dominiosSociales)
}

func coincideDominioLista(dominio string, lista []string) bool {
	if dominio == "" {
		return false
	}
	for _, d := range lista {
		if dominio == d || strings.HasSuffix(dominio, "."+d) {
			return true
		}
	}
	return false
}

func contieneAlgunaPista(texto string, pistas []string) bool {
	for _, p := range pistas {
		if strings.Contains(texto, p) {
			return true
		}
	}
	return false
}

// ClasificarMensaje asigna una categoría de bandeja de entrada a un mensaje.
// Es el espejo exacto de `clasificarMensaje` en `categorias.ts`.
func ClasificarMensaje(de, nombreDe, asunto, extracto string) CategoriaBandeja {
	local, dominio := dividirCorreoCategoria(de)
	asuntoNorm := buscar.Plegar(asunto)
	extractoNorm := buscar.Plegar(extracto)
	texto := asuntoNorm + " " + extractoNorm + " " + buscar.Plegar(nombreDe)

	if contieneAlgunaPista(asuntoNorm, pistasPrincipal) {
		return CategoriaPrincipal
	}
	switch local {
	case "security", "facturacion", "billing", "receipts":
		return CategoriaPrincipal
	}

	if coincideDominioSocial(dominio) {
		return CategoriaSocial
	}
	if coincideDominioLista(dominio, dominiosBoletines) ||
		localesBoletines[local] ||
		contieneAlgunaPista(asuntoNorm, pistasBoletines) {
		return CategoriaBoletines
	}
	if localesPromociones[local] ||
		contieneAlgunaPista(asuntoNorm, pistasPromociones) ||
		contieneAlgunaPista(texto, pistasPromoTexto) {
		return CategoriaPromociones
	}
	return CategoriaPrincipal
}

// CategoriaDeConversacion clasifica la conversación por su mensaje más reciente.
func CategoriaDeConversacion(c Conversacion) CategoriaBandeja {
	var de, nombre string
	if len(c.Ultimo.De) > 0 {
		de, nombre = c.Ultimo.De[0].Correo, c.Ultimo.De[0].Nombre
	}
	return ClasificarMensaje(de, nombre, c.Ultimo.Asunto, c.Ultimo.Extracto)
}

// FiltrarPorCategoria deja ver solo las conversaciones de la categoría elegida,
// conservando la abierta bajo el cursor. Con categoría vacía devuelve todas.
func FiltrarPorCategoria(cs []Conversacion, cat CategoriaBandeja, abierta string) []Conversacion {
	if cat == "" {
		return cs
	}
	out := make([]Conversacion, 0, len(cs))
	for _, c := range cs {
		if (abierta != "" && c.HiloID == abierta) || CategoriaDeConversacion(c) == cat {
			out = append(out, c)
		}
	}
	return out
}

// NoLeidosPorCategoria cuenta cuántas conversaciones sin leer hay en cada categoría.
func NoLeidosPorCategoria(cs []Conversacion) map[CategoriaBandeja]int {
	out := map[CategoriaBandeja]int{
		CategoriaPrincipal:   0,
		CategoriaSocial:      0,
		CategoriaPromociones: 0,
		CategoriaBoletines:   0,
	}
	for _, c := range cs {
		if c.SinLeer {
			out[CategoriaDeConversacion(c)]++
		}
	}
	return out
}

// FormatoContadorNoLeidos formatea el recuento de la píldora flotante «No leídos».
func FormatoContadorNoLeidos(n int) string {
	if n <= 0 {
		return "0"
	}
	if n > 99 {
		return "99+"
	}
	return strconv.Itoa(n)
}
