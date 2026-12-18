// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bytes"
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/mime"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// Los avisos están en los 26 idiomas de la suite, con las mismas claves en todos y
// los mismos huecos: un idioma sin una clave sale en inglés sin que nadie lo vea, y
// uno sin {direcciones} deja a quien lee sin saber qué direcciones esperan a la
// bóveda.
//
// VISTO EN ROJO (2026-12-14), borrando a mano "plazo.fin" de las traducciones al
// alemán: de: falta "plazo.fin". Y quitando {direcciones} de la del italiano:
// it: "retraso.boveda" lleva los huecos [] y el castellano [{direcciones}].
func TestLosAvisosEstanEnTodosLosIdiomas(t *testing.T) {
	t.Parallel()
	for _, f := range textosDelAviso.Faltan() {
		t.Error(f)
	}
	hueco := regexp.MustCompile(`\{[a-z_]+\}`)
	huecos := func(s string) []string {
		h := hueco.FindAllString(s, -1)
		slices.Sort(h)
		return h
	}
	for clave, base := range textosDelAviso.Base {
		quiero := huecos(base[0])
		if got := huecos(base[1]); !slices.Equal(got, quiero) {
			t.Errorf("en: %q lleva los huecos %v y el castellano %v", clave, got, quiero)
		}
		for idioma, textos := range traduccionesDelAviso {
			if got := huecos(textos[clave]); !slices.Equal(got, quiero) {
				t.Errorf("%s: %q lleva los huecos %v y el castellano %v", idioma, clave, got, quiero)
			}
		}
	}
}

// Ningún aviso llama a nadie «destinatario» (CONVENTIONS §13.1): es un masculino
// para una persona. Se dice «la dirección», «quien lo iba a recibir».
//
// VISTO EN ROJO (2026-12-14), devolviendo a mano la etiqueta «Destinatarios» en vez
// de «Direcciones»: "etiqueta.direcciones" dice «Destinatarios».
func TestLosAvisosNoDicenDestinatario(t *testing.T) {
	t.Parallel()
	for clave, base := range textosDelAviso.Base {
		if strings.Contains(strings.ToLower(base[0]), "destinatari") {
			t.Errorf("%q dice «%s»", clave, base[0])
		}
		if strings.Contains(strings.ToLower(base[1]), "recipient") {
			t.Errorf("%q (en) dice «%s»", clave, base[1])
		}
	}
}

// El aviso sale en el idioma de la cuenta: el asunto, el texto, las etiquetas y las
// fechas. Lo que no sale es lo que leen los programas (message/delivery-status), que
// RFC 3464 quiere igual en todos.
//
// VISTO EN ROJO (2026-12-14), con lengua() devolviendo siempre el castellano a mano:
// el asunto del aviso en alemán es «No se ha podido entregar: Acta».
func TestElAvisoSaleEnElIdiomaDeLaCuenta(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	it := domain.OutboundMessage{
		From: "ana@acme.sytue.eu", Recipients: []string{"bea@example.test"},
		Subject: "Acta", CreatedAt: encolado, Attempts: 3,
	}
	raw := buildBounceNotice(it, aviso{causa: avisoRechazo, motivo: "550 5.1.1 unknown recipient", respuestas: conLaMismaRespuesta(it.Recipients, rechazo550), idioma: "de"}, "mx.sytue.eu", encolado.Add(time.Hour))
	parsed, err := mime.Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.Envelope.Subject; got != "Zustellung nicht möglich: Acta" {
		t.Errorf("el asunto del aviso en alemán es %q", got)
	}
	texto := enUnaLinea(textoParaLaPersona(raw))
	for _, quiero := range []string{
		"Ihre Nachricht ist nicht an ihrem Ziel angekommen: Der Zielserver hat sie abgelehnt",
		"Betreff: Acta",
		"Adressen: bea@example.test",
		"Gesendet: 7. Dezember 2026 um 05:00 (UTC)",
		"Grund: 550 5.1.1 unknown recipient",
	} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso en alemán no dice %q:\n%s", quiero, texto)
		}
	}
	if d := informe(t, raw)[1]; d["Action"] != "failed" || d["Status"] != "5.1.1" {
		t.Errorf("la parte para los programas cambia con el idioma: %v", d)
	}
}

// Un idioma que no es de la suite, o ninguno, da el castellano, que es en el que
// salían todos; y una variante regional, el de su idioma.
//
// VISTO EN ROJO (2026-12-14), devolviendo a mano el inglés (i18n.Default) cuando no
// se sabe: idiomaDelAviso("") = "en"; quiero "es".
func TestElIdiomaDelAvisoSinSaberloEsElCastellano(t *testing.T) {
	t.Parallel()
	for guardado, quiero := range map[string]i18n.Locale{
		"": "es", "xx": "es", "zh-CN": "es", "de": "de", "pt-BR": "pt", "nb_NO.UTF-8": "nb", "FR": "fr",
	} {
		if got := idiomaDelAviso(guardado); got != quiero {
			t.Errorf("idiomaDelAviso(%q) = %q; quiero %q", guardado, got, quiero)
		}
	}
}

// El envío apunta el idioma del token en la cuenta solo si es de la suite y cambia:
// un envío normal no escribe nada, y un token sin idioma no borra el que había.
//
// VISTO EN ROJO (2026-12-14), devolviendo a mano cambia = true siempre que el token
// trae un idioma de la suite: idiomaQueGuardar("de", "de") escribe.
func TestElEnvioSoloApuntaElIdiomaSiCambia(t *testing.T) {
	t.Parallel()
	casos := []struct {
		token, guardado string
		quiero          string
		escribe         bool
	}{
		{"de", "", "de", true},
		{"de-AT", "es", "de", true},
		{"de", "de", "", false},
		{"pt-BR", "pt", "", false},
		{"", "it", "", false},
		{"klingon", "it", "", false},
	}
	for _, c := range casos {
		got, escribe := idiomaQueGuardar(c.token, c.guardado)
		if escribe != c.escribe || (escribe && got != c.quiero) {
			t.Errorf("idiomaQueGuardar(%q, %q) = %q, %v; quiero %q, %v", c.token, c.guardado, got, escribe, c.quiero, c.escribe)
		}
	}
}

// Ninguna línea del texto para la persona pasa de anchoDelAviso, en ningún idioma y
// por ningún motivo, salvo una palabra sola que no cabe (una dirección larga). Los
// textos van sin saltos y los parte envolver, porque cada idioma ocupa lo suyo.
//
// VISTO EN ROJO (2026-12-14), con envolver sin partir nunca a mano: en, sin smtp:
// línea de 93 caracteres («Your message did not reach its destination: it could
// not be sent, and it will not be retried.»).
func TestNingunaLineaDelAvisoSePasaDeAncho(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	it := domain.OutboundMessage{
		From:       "ana@acme.sytue.eu",
		Recipients: []string{"bea@example.test", "carl@example.test", "dora.de.la.fuente@example.test"},
		Subject:    "Un asunto bastante largo para ver que la etiqueta no se come la línea entera",
		CreatedAt:  encolado, Attempts: 12, LastError: "SMTP error 450: Mailbox temporarily unavailable, try again later",
	}
	motivo := "451 4.7.1 Greylisted, please try again later; the destination keeps putting it off for a long while"
	hermanas := []domain.OutboundMessage{
		{Recipients: []string{"eva@otro.example.test"}, Attempts: 14, LastError: "dial tcp: lookup mx.otro.example.test: no such host, and then some more text"},
	}
	causas := map[string]aviso{
		"retraso":  {causa: avisoRetraso, motivo: motivo, hasta: encolado.Add(PlazoDeReintentos), boveda: it.Recipients},
		"agrupado": {causa: avisoRetraso, motivo: motivo, hasta: encolado.Add(PlazoDeReintentos), otras: hermanas},
		"plazo":    {causa: avisoPlazo, motivo: motivo},
		"destino":  {causa: avisoBovedaDestino, motivo: motivo},
		"origen":   {causa: avisoBovedaRemitente, motivo: motivo},
		"veneno":   {causa: avisoEnvenenado, motivo: motivo, recuperaciones: 3},
		"rechazo":  {causa: avisoRechazo, motivo: motivo, respuestas: conLaMismaRespuesta(it.Recipients, rechazo550)},
		"sin smtp": {causa: avisoRechazo, motivo: motivo},
	}
	for _, idioma := range i18n.Locales {
		for nombre, a := range causas {
			a.idioma = idioma
			_, cuerpo := textoDelAviso(it, a, it.Subject)
			for linea := range strings.SplitSeq(strings.TrimSuffix(cuerpo, "\r\n"), "\r\n") {
				if strings.HasPrefix(strings.TrimSpace(linea), ":") || strings.HasPrefix(strings.TrimSpace(linea), ";") {
					t.Errorf("%s, %s: una línea empieza por «%s»: %q", idioma, nombre, strings.TrimSpace(linea)[:1], linea)
				}
				if utf8.RuneCountInString(linea) <= anchoDelAviso {
					continue
				}
				if palabras := strings.Split(strings.TrimSpace(linea), " "); len(palabras) > 1 && !soloEtiquetaYUnaPalabra(linea) {
					t.Errorf("%s, %s: línea de %d caracteres: %q", idioma, nombre, utf8.RuneCountInString(linea), linea)
				}
			}
		}
	}
}

// soloEtiquetaYUnaPalabra: la línea es una etiqueta del bloque de datos y un valor
// de una sola palabra, que va entero aunque no quepa.
func soloEtiquetaYUnaPalabra(linea string) bool {
	etiqueta, valor, ok := strings.Cut(linea, ":")
	return ok && !strings.Contains(strings.TrimSpace(valor), " ") && etiqueta != ""
}

// En francés no se parte en el espacio de no separación (U+00A0) de delante de los
// dos puntos: dejaría «:» solo al principio de una línea. strings.Fields lo toma por
// un espacio cualquiera; envolver parte solo por el espacio ASCII.
//
// VISTO EN ROJO (2026-12-14), partiendo a mano con strings.Fields: la segunda
// línea empieza por «:».
func TestEnvolverNoParteEnElEspacioDeNoSeparacion(t *testing.T) {
	t.Parallel()
	texto := strings.Repeat("x", anchoDelAviso-1) + "\u00a0: suite"
	for linea := range strings.SplitSeq(envolver(texto, 0, ""), "\r\n") {
		if strings.HasPrefix(linea, ":") {
			t.Fatalf("una línea empieza por «:»: %q", envolver(texto, 0, ""))
		}
	}
}

// idiomasGuardados recuerda lo que recordarIdioma escribe en cada cuenta.
type idiomasGuardados map[uuid.UUID]string

func (g idiomasGuardados) GuardarIdioma(_ context.Context, cuenta uuid.UUID, idioma string) error {
	g[cuenta] = idioma
	return nil
}

// El envío apunta en la cuenta el idioma del token de quien envía solo si es la
// persona dueña de la cuenta: enviando como un buzón compartido, el aviso llega a
// la Entrada del buzón, y el idioma de quien lo usa no es el suyo. Sin claims en
// el contexto no se apunta nada: así llega la respuesta automática que encola el MX
// (Outbound.SubmitAuto), sin nadie delante. Y un envío con el idioma que ya está
// guardado no escribe.
//
// VISTO EN ROJO (2026-12-14), quitando a mano la comprobación del sub: el buzón
// compartido se queda con «fr», el idioma de quien lo usa. E invirtiéndola: la
// cuenta de Ana no se queda con «de».
func TestElEnvioApuntaElIdiomaSoloEnLaCuentaDeQuienEnvia(t *testing.T) {
	t.Parallel()
	ana := store.ResolvedAddress{AccountID: uuid.New(), Subject: "sub-ana", Locale: "es"}
	soporte := store.ResolvedAddress{AccountID: uuid.New(), Subject: "sub-soporte"}
	conToken := func(sub, idioma string) context.Context {
		return authn.Into(context.Background(), authn.Claims{Subject: sub, Locale: idioma})
	}
	casos := []struct {
		porque string
		ctx    context.Context
		cuenta store.ResolvedAddress
		quiero string // "" = no escribe
	}{
		{"Ana envía desde su cuenta con su token en alemán", conToken("sub-ana", "de-AT"), ana, "de"},
		{"Bea envía como el buzón compartido de soporte", conToken("sub-bea", "fr"), soporte, ""},
		{"Ana envía por SMTP, sin claims", context.Background(), ana, ""},
		{"Ana envía con el idioma que ya tenía", conToken("sub-ana", "es"), ana, ""},
		{"Ana envía con un token sin idioma", conToken("sub-ana", ""), ana, ""},
		{"un token sin sub", conToken("", "de"), store.ResolvedAddress{AccountID: uuid.New()}, ""},
	}
	for _, c := range casos {
		g := idiomasGuardados{}
		if err := recordarIdioma(c.ctx, g, c.cuenta); err != nil {
			t.Fatalf("%s: %v", c.porque, err)
		}
		got, escribe := g[c.cuenta.AccountID]
		if c.quiero == "" && escribe {
			t.Errorf("%s: la cuenta se queda con %q; no tenía que escribir nada", c.porque, got)
		}
		if c.quiero != "" && got != c.quiero {
			t.Errorf("%s: la cuenta se queda con %q; quiero %q", c.porque, got, c.quiero)
		}
	}
}
