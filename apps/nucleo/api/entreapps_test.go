// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"net/url"
	"reflect"
	"testing"
)

// Un `mailto:` llega de cualquier web: abre el redactor con lo que se ve y nada más. El «+»
// es un «+», las cabeceras no distinguen mayúsculas y un asunto no trae saltos de línea.
//
// VISTO EN ROJO (24-12-2026) con u.Query(): el «+» sale como espacio y se pierde lo que sigue
// a un «;».
func TestLeerMailto(t *testing.T) {
	for enlace, quiero := range map[string]Redactar{
		"mailto:ana@ejemplo.eu":                                            {Para: "ana@ejemplo.eu"},
		"MAILTO:ana@ejemplo.eu,luis@ejemplo.eu?TO=eva@ejemplo.eu":          {Para: "ana@ejemplo.eu, luis@ejemplo.eu, eva@ejemplo.eu"},
		"mailto:ana+lista@ejemplo.eu?subject=1+1;2&cc=luis%2Bx@ejemplo.eu": {Para: "ana+lista@ejemplo.eu", Cc: "luis+x@ejemplo.eu", Asunto: "1+1;2"},
		"mailto:?subject=Qu%C3%A9%0D%0ABcc:%20x@y.eu&body=Uno%0D%0ADos%0A": {Asunto: "Qué Bcc: x@y.eu", Cuerpo: "Uno\nDos\n"},
		"mailto:%22Ana%22%20%3Cana@ejemplo.eu%3E?body=100%25":              {Para: "ana@ejemplo.eu", Cuerpo: "100%"},
		"mailto:?attach=/etc/passwd&attachment=file:///x&bcc=espia@x.eu":   {},
		"mailto:no-es-una-direccion?subject=%zz":                           {},
	} {
		u, err := url.Parse(enlace)
		if err != nil {
			t.Fatal(err)
		}
		if r, ok := LeerMailto(u); !ok || !reflect.DeepEqual(r, quiero) {
			t.Errorf("%s:\n%+v %v, quiero\n%+v", enlace, r, ok, quiero)
		}
	}
	for _, no := range []string{"sytue-mail:/?action=compose", "https://ejemplo.eu/mailto:a@b.eu"} {
		u, _ := url.Parse(no)
		if _, ok := LeerMailto(u); ok {
			t.Errorf("%s no es un enlace de correo", no)
		}
	}
	if _, ok := LeerMailto(nil); ok {
		t.Error("nada es un enlace de correo")
	}
}
