// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/codigos"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que dice un código QR
//
// La receta guarda solo el texto. Aquí se escribe a partir de unos campos —una red wifi, un contacto—, y de
// un texto se sacan los suyos, para poder cambiarlos.

// DatosQR es lo que rellena quien hace un código: de qué es y sus campos.
type DatosQR struct {
	Tipo   string            `json:"tipo"`
	Campos map[string]string `json:"campos"`
}

// De qué puede ser un código. Todo lo que no se entiende es un texto.
const (
	QRTexto    = "texto"
	QREnlace   = "enlace"
	QRTelefono = "telefono"
	QRSMS      = "sms"
	QRCorreo   = "correo"
	QRWhatsApp = "whatsapp"
	QRFaceTime = "facetime"
	QRSitio    = "sitio"
	QRWifi     = "wifi"
	QRContacto = "contacto"
)

// Las que admite una red wifi.
const (
	SinClave = "nopass"
	conWEP   = "WEP"
	conWPA   = "WPA"
)

// Si es lo que vale un campo de sí o no, cuando es que sí.
const Si = "1"

// Escrito es el texto del código, y los campos que no valen. Con alguno, no hay texto.
func (d DatosQR) Escrito() (texto string, malos []string) {
	escribe := escritores[d.Tipo]
	if escribe == nil {
		return "", []string{QRTexto}
	}
	c := campos{d.Campos, nil}
	texto = escribe(&c)
	if len(c.malos) > 0 {
		return "", c.malos
	}
	return texto, nil
}

// LeerQR son los campos de un texto. Escribirlos da el mismo texto, letra por letra: si no, es que lleva algo
// que se perdería, y se queda en texto.
func LeerQR(texto string) DatosQR {
	for _, tipo := range []string{QRWhatsApp, QREnlace, QRTelefono, QRSMS, QRCorreo, QRFaceTime, QRSitio, QRWifi, QRContacto} {
		c := lectores[tipo](texto)
		if c == nil {
			continue
		}
		d := DatosQR{tipo, c}
		if otra, malos := d.Escrito(); malos == nil && otra == texto {
			return d
		}
	}
	return DatosQR{QRTexto, map[string]string{"texto": texto}}
}

// CabeEnQR dice si un texto entra en un código con esa corrección.
func CabeEnQR(texto string, nivel int) bool {
	if texto == "" || len(texto) > model.MaxTextoQR {
		return false
	}
	_, err := codigos.QR(texto, nivel)
	return err == nil
}

type campos struct {
	c     map[string]string
	malos []string
}

func (c *campos) de(n string) string { return strings.TrimSpace(c.c[n]) }

func (c *campos) mal(n string) { c.malos = append(c.malos, n) }

// que es un campo que tiene que valer; vacío, solo si es `opcional`.
func (c *campos) que(n string, opcional bool, vale func(string) (string, bool)) string {
	v := c.de(n)
	if v == "" && opcional {
		return ""
	}
	sale, si := vale(v)
	if !si {
		c.mal(n)
	}
	return sale
}

func (c *campos) telefono(n string, opcional bool) string { return c.que(n, opcional, telefono) }

var escritores = map[string]func(*campos) string{
	QRTexto: func(c *campos) string {
		if c.c["texto"] == "" {
			c.mal("texto")
		}
		return c.c["texto"]
	},
	QREnlace:   func(c *campos) string { return c.que("enlace", false, enlace) },
	QRTelefono: func(c *campos) string { return "tel:" + c.telefono("telefono", false) },
	QRSMS: func(c *campos) string {
		return "SMSTO:" + c.telefono("telefono", false) + ":" + c.c["mensaje"]
	},
	QRCorreo: func(c *campos) string {
		s := "mailto:" + c.que("correo", false, correo)
		return s + conConsulta("subject", c.c["asunto"], "body", c.c["mensaje"])
	},
	QRWhatsApp: func(c *campos) string {
		return deWhatsApp + strings.TrimPrefix(c.telefono("telefono", false), "+") + conConsulta("text", c.c["mensaje"])
	},
	QRFaceTime: func(c *campos) string {
		como := "facetime:"
		if c.de("solovoz") == Si {
			como = "facetime-audio:"
		}
		return como + c.que("quien", false, func(s string) (string, bool) {
			if strings.Contains(s, "@") {
				return correo(s)
			}
			return telefono(s)
		})
	},
	QRSitio:    escribirSitio,
	QRWifi:     escribirWifi,
	QRContacto: escribirContacto,
}

const deWhatsApp = "https://wa.me/"

// conConsulta son los parámetros de una dirección que llevan algo.
func conConsulta(pares ...string) string {
	s, junta := "", "?"
	for i := 0; i < len(pares); i += 2 {
		if pares[i+1] != "" {
			// Un espacio como `+` se lee así, con su signo, en un correo.
			s += junta + pares[i] + "=" + strings.ReplaceAll(url.QueryEscape(pares[i+1]), "+", "%20")
			junta = "&"
		}
	}
	return s
}

func enlace(s string) (string, bool) {
	if s != "" && !strings.Contains(s, ":") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	return s, err == nil && u.Scheme != "" && (u.Host != "" || u.Opaque != "") && !strings.ContainsFunc(s, unicode.IsSpace)
}

// telefono le quita a un número lo que se pone para leerlo mejor.
func telefono(s string) (string, bool) {
	cifras := 0
	sale := strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9':
			cifras++
			return r
		case strings.ContainsRune(" -.()/\u00a0", r):
			return -1
		}
		return r
	}, s)
	return sale, cifras >= 3 && cifras <= 15 && strings.Trim(strings.TrimPrefix(sale, "+"), "0123456789*#") == ""
}

func correo(s string) (string, bool) {
	a, err := mail.ParseAddress(s)
	return s, err == nil && a.Address == s
}

func escribirSitio(c *campos) string {
	numero := func(n string, tope float64, opcional bool) string {
		return c.que(n, opcional, func(s string) (string, bool) {
			s = strings.Replace(s, ",", ".", 1)
			v, err := strconv.ParseFloat(s, 64)
			return strconv.FormatFloat(v, 'f', -1, 64), err == nil && v >= -tope && v <= tope
		})
	}
	s := "geo:" + numero("latitud", 90, false) + "," + numero("longitud", 180, false)
	if alto := numero("altitud", 1e5, true); alto != "" {
		s += "," + alto
	}
	return s
}

var deWifi = strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`)

func escribirWifi(c *campos) string {
	red, como, clave := c.c["red"], c.de("seguridad"), c.c["clave"]
	if red == "" || len(red) > 32 {
		c.mal("red")
	}
	s := "WIFI:T:" + como + ";S:" + deWifi.Replace(red) + ";"
	switch como {
	case SinClave:
	case conWPA, conWEP:
		if clave == "" || como == conWPA && (len(clave) < 8 || len(clave) > 64) {
			c.mal("clave")
		}
		s += "P:" + deWifi.Replace(clave) + ";"
	default:
		c.mal("seguridad")
	}
	if c.de("oculta") == Si {
		s += "H:true;"
	}
	return s + ";"
}

var deContacto = strings.NewReplacer(`\`, `\\`, "\r\n", `\n`, "\n", `\n`, `;`, `\;`, `,`, `\,`)

func escribirContacto(c *campos) string {
	en := func(n string) string { return deContacto.Replace(c.de(n)) }
	nombre, apellidos := en("nombre"), en("apellidos")
	entero := strings.TrimSpace(nombre + " " + apellidos)
	if entero == "" {
		entero = en("empresa")
	}
	if entero == "" {
		c.mal("nombre")
	}
	s := "BEGIN:VCARD\nVERSION:3.0\nN:" + apellidos + ";" + nombre + ";;;\nFN:" + entero + "\n"
	poner := func(que, v string) {
		if v != "" {
			s += que + ":" + v + "\n"
		}
	}
	poner("ORG", en("empresa"))
	poner("TITLE", en("cargo"))
	poner("TEL;TYPE=CELL", c.telefono("movil", true))
	poner("TEL;TYPE=WORK,VOICE", c.telefono("telefono", true))
	poner("EMAIL", c.que("correo", true, correo))
	poner("URL", c.que("web", true, enlace))
	suya := []string{en("calle"), en("ciudad"), en("region"), en("postal"), en("pais")}
	if slices.ContainsFunc(suya, func(v string) bool { return v != "" }) {
		poner("ADR", ";;"+strings.Join(suya, ";"))
	}
	poner("NOTE", en("nota"))
	return s + "END:VCARD"
}

// lectores sacan los campos de un texto; nil si no es de los suyos.
var lectores = map[string]func(string) map[string]string{
	QREnlace: func(s string) map[string]string {
		if u, err := url.Parse(s); err != nil || u.Host == "" {
			return nil
		}
		return map[string]string{"enlace": s}
	},
	QRTelefono: detras("tel:", func(s string) map[string]string { return map[string]string{"telefono": s} }),
	QRSMS: detras("SMSTO:", func(s string) map[string]string {
		n, mensaje, _ := strings.Cut(s, ":")
		return map[string]string{"telefono": n, "mensaje": mensaje}
	}),
	QRCorreo: detras("mailto:", func(s string) map[string]string {
		a, consulta, _ := strings.Cut(s, "?")
		q, _ := url.ParseQuery(consulta)
		return map[string]string{"correo": a, "asunto": q.Get("subject"), "mensaje": q.Get("body")}
	}),
	QRWhatsApp: detras(deWhatsApp, func(s string) map[string]string {
		n, consulta, _ := strings.Cut(s, "?")
		q, _ := url.ParseQuery(consulta)
		return map[string]string{"telefono": "+" + n, "mensaje": q.Get("text")}
	}),
	QRFaceTime: func(s string) map[string]string {
		if n, si := strings.CutPrefix(s, "facetime-audio:"); si {
			return map[string]string{"quien": n, "solovoz": Si}
		}
		return detras("facetime:", func(n string) map[string]string { return map[string]string{"quien": n} })(s)
	},
	QRSitio: detras("geo:", func(s string) map[string]string {
		n := append(strings.Split(s, ","), "", "")
		return map[string]string{"latitud": n[0], "longitud": n[1], "altitud": n[2]}
	}),
	QRWifi:     detras("WIFI:", leerWifi),
	QRContacto: leerContacto,
}

func detras(prefijo string, leer func(string) map[string]string) func(string) map[string]string {
	return func(s string) map[string]string {
		resto, si := strings.CutPrefix(s, prefijo)
		if !si {
			return nil
		}
		return leer(resto)
	}
}

// partir separa por donde diga `en`, menos donde lleva una barra delante, y quita esas barras.
func partir(s string, en rune) []string {
	trozos, va, escapa := []string{}, strings.Builder{}, false
	for _, r := range s {
		switch {
		case escapa:
			if r == 'n' && en == ';' {
				r = '\n'
			}
			va.WriteRune(r)
			escapa = false
		case r == '\\':
			escapa = true
		case r == en:
			trozos = append(trozos, va.String())
			va.Reset()
		default:
			va.WriteRune(r)
		}
	}
	return append(trozos, va.String())
}

func leerWifi(s string) map[string]string {
	c := map[string]string{}
	claves := map[string]string{"T": "seguridad", "S": "red", "P": "clave", "H": "oculta"}
	for s != "" && s != ";" {
		n, resto, _ := strings.Cut(s, ":")
		fin, escapa := len(resto), false
		for i, r := range resto {
			if r == ';' && !escapa {
				fin = i
				break
			}
			escapa = r == '\\' && !escapa
		}
		v := strings.Join(partir(resto[:fin], 0), "")
		if n == "H" {
			v = Si
		}
		c[claves[n]] = v
		s = resto[min(len(resto), fin+1):]
	}
	return c
}

func leerContacto(s string) map[string]string {
	if !strings.HasPrefix(s, "BEGIN:VCARD\n") {
		return nil
	}
	c := map[string]string{}
	uno := map[string]string{
		"ORG": "empresa", "TITLE": "cargo", "TEL;TYPE=CELL": "movil", "TEL;TYPE=WORK,VOICE": "telefono",
		"EMAIL": "correo", "URL": "web", "NOTE": "nota",
	}
	for _, linea := range strings.Split(s, "\n") {
		que, v, _ := strings.Cut(linea, ":")
		partes := append(partir(v, ';'), "", "", "", "", "", "", "")
		switch que {
		case "N":
			c["apellidos"], c["nombre"] = partes[0], partes[1]
		case "ADR":
			c["calle"], c["ciudad"], c["region"], c["postal"], c["pais"] = partes[2], partes[3], partes[4], partes[5], partes[6]
		default:
			if n := uno[que]; n != "" {
				c[n] = partes[0]
			}
		}
	}
	return c
}
