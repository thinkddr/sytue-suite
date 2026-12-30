// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazado

import (
	"reflect"
	"strings"
	"testing"
)

type unos = map[string]string

func TestLoQueDiceUnCodigo(t *testing.T) {
	for _, c := range []struct {
		tipo   string
		campos unos
		texto  string
		malos  string
	}{
		{QRTexto, unos{"texto": " tal cual "}, " tal cual ", ""},
		{QRTexto, unos{}, "", "texto"},
		{QREnlace, unos{"enlace": " sytue.eu/a?b=1 "}, "https://sytue.eu/a?b=1", ""},
		{QREnlace, unos{"enlace": "ftp://sitio/f.zip"}, "ftp://sitio/f.zip", ""},
		{QREnlace, unos{"enlace": "http://dos palabras"}, "", "enlace"},
		{QREnlace, unos{"enlace": "https://"}, "", "enlace"},
		{QREnlace, unos{}, "", "enlace"},
		{QRTelefono, unos{"telefono": "+34 (91) 555-12.34"}, "tel:+34915551234", ""},
		{QRTelefono, unos{"telefono": "12"}, "", "telefono"},
		{QRTelefono, unos{"telefono": "91 llámame"}, "", "telefono"},
		{QRTelefono, unos{"telefono": "+34+91555"}, "", "telefono"},
		{QRSMS, unos{"telefono": "600 11 22 33", "mensaje": "hola:\nqué tal"}, "SMSTO:600112233:hola:\nqué tal", ""},
		{QRCorreo, unos{"correo": "a@b.eu", "asunto": "Hola + tú", "mensaje": "a&b"}, "mailto:a@b.eu?subject=Hola%20%2B%20t%C3%BA&body=a%26b", ""},
		{QRCorreo, unos{"correo": "a@b.eu", "mensaje": "x"}, "mailto:a@b.eu?body=x", ""},
		{QRCorreo, unos{"correo": "Ana <a@b.eu>"}, "", "correo"},
		{QRWhatsApp, unos{"telefono": "+34 600 112 233", "mensaje": "¿Quedamos?"}, "https://wa.me/34600112233?text=%C2%BFQuedamos%3F", ""},
		{QRFaceTime, unos{"quien": "a@b.eu"}, "facetime:a@b.eu", ""},
		{QRFaceTime, unos{"quien": "+34 600112233", "solovoz": Si}, "facetime-audio:+34600112233", ""},
		{QRFaceTime, unos{"quien": "nadie"}, "", "quien"},
		{QRSitio, unos{"latitud": "40,4168", "longitud": "-3.7038"}, "geo:40.4168,-3.7038", ""},
		{QRSitio, unos{"latitud": "40.4168", "longitud": "-3.7038", "altitud": "667"}, "geo:40.4168,-3.7038,667", ""},
		{QRSitio, unos{"latitud": "91", "longitud": "x"}, "", "latitud longitud"},
		{QRWifi, unos{"red": `Mi;"red"`, "seguridad": conWPA, "clave": `a:b\c,dé12`}, `WIFI:T:WPA;S:Mi\;\"red\";P:a\:b\\c\,dé12;;`, ""},
		{QRWifi, unos{"red": "Libre", "seguridad": SinClave, "oculta": Si}, "WIFI:T:nopass;S:Libre;H:true;;", ""},
		{QRWifi, unos{"seguridad": conWPA, "clave": "corta"}, "", "red clave"},
		{QRWifi, unos{"red": "r", "seguridad": conWEP}, "", "clave"},
		{QRWifi, unos{"red": "r"}, "", "seguridad"},
		{
			QRContacto,
			unos{"nombre": "Ana; María", "apellidos": "Ruiz", "movil": "600 112 233", "correo": "a@b.eu", "web": "b.eu", "ciudad": "Cádiz", "pais": "España", "nota": "uno\ndos"},
			"BEGIN:VCARD\nVERSION:3.0\nN:Ruiz;Ana\\; María;;;\nFN:Ana\\; María Ruiz\nTEL;TYPE=CELL:600112233\nEMAIL:a@b.eu\nURL:https://b.eu\nADR:;;;Cádiz;;;España\nNOTE:uno\\ndos\nEND:VCARD", "",
		},
		{QRContacto, unos{"empresa": "Sytue"}, "BEGIN:VCARD\nVERSION:3.0\nN:;;;;\nFN:Sytue\nORG:Sytue\nEND:VCARD", ""},
		{QRContacto, unos{"correo": "nada"}, "", "nombre correo"},
		{"otro", unos{"x": "y"}, "", "texto"},
	} {
		d := DatosQR{c.tipo, c.campos}
		texto, malos := d.Escrito()
		if texto != c.texto || strings.Join(malos, " ") != c.malos {
			t.Errorf("%s %v: sale %q, mal %v", c.tipo, c.campos, texto, malos)
		}
		if c.texto == "" {
			continue
		}
		// Se vuelve a leer lo mismo, y del mismo tipo.
		leido := LeerQR(texto)
		if otra, _ := leido.Escrito(); otra != texto || leido.Tipo != c.tipo {
			t.Errorf("%q se lee %v", texto, leido)
		}
	}
}

func TestLoQueNoSeEntiendeEsUnTexto(t *testing.T) {
	for _, s := range []string{
		"hola", "tel:nadie", "WIFI:S:a;X:otra;;", "WIFI:", "geo:1", "geo:1,2,3,4", "mailto:a@b.eu?cc=otro@b.eu", "https://wa.me/x", "BEGIN:VCARD\nVERSION:4.0\nEND:VCARD",
		"SMSTO:", "facetime:",
	} {
		d := LeerQR(s)
		if s == "https://wa.me/x" { // no es de nadie, pero es un enlace
			if d.Tipo != QREnlace {
				t.Errorf("%q se lee %v", s, d)
			}
			continue
		}
		if !reflect.DeepEqual(d, DatosQR{QRTexto, unos{"texto": s}}) {
			t.Errorf("%q se lee %v", s, d)
		}
	}
	if d := LeerQR(`WIFI:T:WPA;S:a\;b;P:12345678;H:true;;`); d.Campos["red"] != "a;b" || d.Campos["oculta"] != Si {
		t.Errorf("sale %v", d)
	}
}

func TestLoQueCabeEnUnCodigo(t *testing.T) {
	largo := strings.Repeat("a", 2900)
	if CabeEnQR("", 0) || !CabeEnQR(largo, 0) || CabeEnQR(largo, 3) || CabeEnQR(largo+largo, 0) {
		t.Error("no mide lo que cabe")
	}
}
