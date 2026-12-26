// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"regexp"
	"strings"
)

// De quién es un dominio. Lo preguntan el servicio (de qué web sale el logo de un
// remitente, `services/mail/internal/logo`) y la app nativa (si un enlace o un
// destinatario son «de la misma casa»). La web decide lo mismo en
// `apps/frontend/apps/mail/src/lib/dominioRemitente.ts`: los tres recorren los casos de
// `services/mail/internal/logo/testdata/dominios.json`.

// buzonesPersonales: detrás de `ana@gmail.com` hay una PERSONA, no Google. Poner el
// logo de Gmail en su fila sería mentir sobre quién escribe.
var buzonesPersonales = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "outlook.com": true, "outlook.es": true,
	"hotmail.com": true, "hotmail.es": true, "live.com": true, "msn.com": true,
	"yahoo.com": true, "yahoo.es": true, "ymail.com": true, "icloud.com": true,
	"me.com": true, "mac.com": true, "aol.com": true, "proton.me": true,
	"protonmail.com": true, "pm.me": true, "gmx.com": true, "gmx.es": true,
	"gmx.de": true, "gmx.net": true, "web.de": true, "mail.com": true, "zoho.com": true,
	"yandex.com": true, "yandex.ru": true, "mail.ru": true, "tutanota.com": true,
	"tuta.io": true, "telefonica.net": true, "sytue.eu": true,
}

// sufijosDobles son los sufijos públicos de dos niveles más comunes. No es la Public
// Suffix List entera: si uno raro se cuela, no hay logo y salen las iniciales.
var sufijosDobles = map[string]bool{
	"co.uk": true, "org.uk": true, "ac.uk": true, "gov.uk": true, "com.es": true,
	"org.es": true, "gob.es": true, "edu.es": true, "nom.es": true, "com.mx": true,
	"com.ar": true, "com.br": true, "com.co": true, "com.pe": true, "com.au": true,
	"co.nz": true, "co.jp": true, "co.za": true, "com.tr": true, "com.cn": true,
	"co.in": true,
}

var etiquetaDominio = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// BuzonPersonal dice si en ese dominio cualquiera tiene un buzón gratuito.
func BuzonPersonal(dominio string) bool { return buzonesPersonales[dominio] }

// DominioRegistrable normaliza un host a su parte registrable (`corp.vodafone.es` →
// `vodafone.es`), o "" si no es un dominio público válido. Los subdominios de envío
// casi nunca tienen web; la marca vive en el registrable.
func DominioRegistrable(raw string) string {
	host := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if host == "" || len(host) > 253 {
		return ""
	}
	partes := strings.Split(host, ".")
	if len(partes) < 2 {
		return ""
	}
	for _, p := range partes {
		if !etiquetaDominio.MatchString(p) {
			return ""
		}
	}
	// Un TLD numérico es una IP escrita como dominio.
	if strings.Trim(partes[len(partes)-1], "0123456789") == "" {
		return ""
	}
	n := 2
	if sufijosDobles[strings.Join(partes[len(partes)-2:], ".")] {
		n = 3
	}
	if len(partes) < n {
		return ""
	}
	return strings.Join(partes[len(partes)-n:], ".")
}
