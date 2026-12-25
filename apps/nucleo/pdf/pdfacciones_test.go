// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func (a AccionDelDocumento) String() string {
	s := fmt.Sprintf("%s %s:%s:%d", a.Tipo, a.Donde, a.Evento, a.Pagina)
	if a.Nombre != "" {
		s += " «" + a.Nombre + "»"
	}
	if a.Adonde != "" {
		s += " →" + a.Adonde
	}
	if a.Codigo != "" {
		s += " {" + a.Codigo + "}"
	}
	if a.Rect != nil {
		s += fmt.Sprint(*a.Rect)
	}
	if a.Sola {
		s += " sola"
	}
	if a.Entendida {
		s += " entendida"
	}
	if len(a.Hace) > 0 {
		s += " " + strings.Join(a.Hace, "+")
	}
	return s
}

// accionesDe son las de un documento, una por línea.
func accionesDe(d *PDFDoc) string {
	acciones := d.AccionesPDF().Acciones
	out := make([]string, 0, len(acciones))
	for _, a := range acciones {
		out = append(out, a.String())
	}
	return strings.Join(out, "\n")
}

func sinSangria(s string) string {
	var out []string
	for l := range strings.Lines(s) {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

const unGuion = "<< /S /JavaScript /JS (%s) >>"

func guion(codigo string) string { return fmt.Sprintf(unGuion, codigo) }

func TestLasAccionesDelDocumento(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		caso, catalogo, pagina string
		objs                   []string
		quiere                 string
		saltos                 int
	}{
		{caso: "ninguna"},
		{caso: "abrir en un sitio no es una acción", catalogo: "/OpenAction [4 0 R /Fit]"},
		{caso: "un salto se cuenta", catalogo: "/OpenAction << /S /GoTo /D [4 0 R /Fit] >>", saltos: 1},
		{
			caso:     "las del documento, y lo que lanzan detrás",
			catalogo: "/OpenAction << /S /JavaScript /JS (uno) /Next [<< /S /Launch /F (a.exe) /Next << /S /Named /N /Print >> >> << /S /Named /N /NextPage >>] >> /AA << /WP " + guion("dos") + " /ZZ " + guion("tres") + " /WC " + guion("cuatro") + " >> /Names << /JavaScript << /Kids [<< /Names [(b) " + guion("cinco") + "] >> << /Names [(a) 6 0 R] >>] >> >>",
			objs:     []string{guion("seis")},
			quiere: `JavaScript documento:abrir:-1 {uno} sola
				Launch documento:abrir:-1 →a.exe sola programa
				Named documento:abrir:-1 →Print sola imprime
				JavaScript documento:antes-de-cerrar:-1 {cuatro} sola
				JavaScript documento:antes-de-imprimir:-1 {dos} sola
				JavaScript documento:otro:-1 {tres}
				JavaScript documento:abrir:-1 «b» {cinco} sola
				JavaScript documento:abrir:-1 «a» {seis} sola`,
			saltos: 1,
		},
		{
			caso:   "las de una página y sus comentarios",
			pagina: "/AA << /O " + guion("al abrir") + " /C " + guion("al cerrar") + " >> /Annots [6 0 R << /Type /Annot /Subtype /Screen /Rect [1 2 3 4] /AA << /PV << /S /Rendition /R << /N (corto) >> /JS (con guion) >> >> >> << /Subtype /Movie /Rect [1 2 3 4] /A << /Rate 2 >> /AA << /E " + guion("pelicula") + " >> >>]",
			objs:   []string{"<< /Type /Annot /Subtype /Link /Rect [10 40 30 20] /A << /S /URI /URI (http://sitio.example/é) >> /PA << /S /URI /URI (http://antes.example) >> >>"},
			quiere: `JavaScript pagina:cerrar-pagina:0 {al cerrar} sola
				JavaScript pagina:abrir-pagina:0 {al abrir} sola
				URI enlace:pulsar:0 →http://sitio.example/é[10 20 30 40] fuera
				URI enlace:pulsar:0 →http://antes.example[10 20 30 40] fuera
				Rendition comentario:ver-pagina:0 →corto {con guion}[1 2 3 4] sola
				JavaScript comentario:entrar:0 {pelicula}[1 2 3 4]`,
		},
		{
			caso:     "las de los campos, en su widget y en su campo",
			catalogo: "/AcroForm << /Fields [6 0 R 9 0 R] >>",
			pagina:   "/Annots [7 0 R 8 0 R]",
			objs: []string{
				`<< /T (grupo) /FT /Tx /Kids [7 0 R 8 0 R] /AA << /C ` + guion(`AFSimple_Calculate\("SUM", new Array\("a","b"\)\);`) + ` >> >>`,
				"<< /Parent 6 0 R /Subtype /Widget /Rect [0 0 9 9] /T (uno) /AA << /K " + guion(`AFNumber_Keystroke\(2,0,0,0,"",true\);`) + " /F " + guion(`AFNumber_Format\(2,0,0,0,"",true\);`) + " /V " + guion("raro()") + " /Fo " + guion("foco") + " >> >>",
				"<< /Parent 6 0 R /Subtype /Widget /Rect [20 0 29 9] /A << /S /SubmitForm /F << /FS /URL /F (http://envia.example) >> >> >>",
				"<< /T (suelto) /FT /Btn /A << /S /ResetForm /Fields [(x) 6 0 R (x)] >> >>",
			},
			quiere: `JavaScript campo:mostrar:0 «grupo.uno» {AFNumber_Format(2,0,0,0,"",true);}[0 0 9 9] entendida
				JavaScript campo:foco:0 «grupo.uno» {foco}[0 0 9 9]
				JavaScript campo:escribir:0 «grupo.uno» {AFNumber_Keystroke(2,0,0,0,"",true);}[0 0 9 9] entendida
				JavaScript campo:validar:0 «grupo.uno» {raro()}[0 0 9 9]
				SubmitForm campo:pulsar:0 «grupo» →http://envia.example[20 0 29 9] fuera
				JavaScript campo:calcular:0 «grupo» {AFSimple_Calculate("SUM", new Array("a","b"));}[0 0 9 9] entendida
				ResetForm campo:pulsar:-1 «suelto» →x, grupo cambia`,
		},
		{
			caso:     "las de los marcadores, aunque el índice dé vueltas",
			catalogo: "/Outlines << /First 6 0 R >>",
			objs: []string{
				"<< /Title (Uno) /A << /S /GoToR /F (otro.pdf) /D [0 /Fit] >> /First 7 0 R /Next 8 0 R >>",
				"<< /Title (Dentro) /A << /S /GoTo /D [4 0 R] >> /Next 6 0 R >>",
				"<< /Title (Dos) /A " + guion("marcador") + " /Next 6 0 R >>",
			},
			quiere: `GoToR marcador:pulsar:-1 «Uno» →otro.pdf ficheros
				JavaScript marcador:pulsar:-1 «Dos» {marcador}`,
			saltos: 1,
		},
		{
			caso:     "las raras",
			catalogo: "/OpenAction << /S /Launch /F << /UF (abre.doc) >> /Win << /F (cmd.exe) /P (/c calc) >> /Unix (sh) /Next [<< /S /Hide /T [6 0 R (b)] >> << /S /SetOCGState /State [/OFF 7 0 R /ON 7 0 R] >> << /S /ImportData /F (datos.fdf) >> << /S /GoToE /T << /N (dentro.pdf) >> >> << /S /Thread /D 0 >> << /S /Thread /F (hilo.pdf) >> << /S /Movie /T (peli) >> << /S /RichMediaExecute /CMD << /C (tocar) >> >> << /S /Trans /Trans << /S /Fade >> >> << /S /Sound >> << /S /Named /N /SaveAs >> << /S /Inventada >> << /Sin 1 >>] >>",
			objs:     []string{"<< /T (a) /FT /Btn >>", "<< /Type /OCG /Name (Planos) >>"},
			quiere: `Launch documento:abrir:-1 →abre.doc, cmd.exe /c calc, sh sola programa
				Hide documento:abrir:-1 →a, b sola cambia
				SetOCGState documento:abrir:-1 →Planos sola cambia
				ImportData documento:abrir:-1 →datos.fdf sola ficheros
				GoToE documento:abrir:-1 →dentro.pdf sola ficheros
				Thread documento:abrir:-1 →hilo.pdf sola ficheros
				Movie documento:abrir:-1 →peli sola
				RichMediaExecute documento:abrir:-1 →tocar sola
				Trans documento:abrir:-1 →Fade sola
				Sound documento:abrir:-1 sola
				Named documento:abrir:-1 →SaveAs sola programa
				Inventada documento:abrir:-1 sola
				documento:abrir:-1 sola`,
			saltos: 1,
		},
		{
			caso:     "lo que se leería al revés",
			catalogo: "/OpenAction << /S /URI /URI (http://a.example/\u202egpj.exe) /Next << /S /Launch /F <FEFF0061202E006700700067002E006500780065> >> >>",
			quiere:   "URI documento:abrir:-1 →http://a.example/\\u202egpj.exe sola fuera\nLaunch documento:abrir:-1 →a\\u202egpg.exe sola programa",
		},
		{
			caso: "la que se llama a sí misma", catalogo: "/OpenAction 6 0 R",
			objs:   []string{"<< /S /JavaScript /JS (a) /Next [7 0 R 7 0 R] >>", "<< /S /JavaScript /JS (b) /Next 6 0 R >>"},
			quiere: "JavaScript documento:abrir:-1 {a} sola\nJavaScript documento:abrir:-1 {b} sola\nJavaScript documento:abrir:-1 {b} sola",
		},
		{
			caso:   "el guion de una escena 3D",
			pagina: "/Annots [<< /Subtype /3D /Rect [0 0 9 9] /3DD 6 0 R >> << /Subtype /3D /Rect [0 0 9 9] /3DD << /Type /3DRef /3DD 6 0 R >> >>]",
			objs:   []string{flujoPDF("/Type /3D /Subtype /U3D /OnInstantiate 7 0 R", []byte("u3d")), flujoPDF("", []byte("a = '\xf1';"))},
			quiere: "JavaScript comentario:activar:0 {a = 'ñ';}[0 0 9 9]",
		},
		{
			caso:   "una escena 3D que se nombra desde otra parte, y una sin guion",
			pagina: "/Annots [<< /Subtype /3D /Rect [0 0 9 9] /3DD << /Type /3DRef /3DD 6 0 R >> >> << /Subtype /3D /Rect [0 0 9 9] /3DD 7 0 R >> << /Subtype /3D /Rect [0 0 9 9] >>]",
			objs:   []string{flujoPDF("/Type /3D /Subtype /U3D /OnInstantiate 8 0 R", []byte("u3d")), flujoPDF("/Type /3D /Subtype /U3D", []byte("u3d")), flujoPDF("", []byte("gira()"))},
			quiere: "JavaScript comentario:activar:0 {gira()}[0 0 9 9]",
		},
		{
			caso:     "un fichero con nombre de los de antes, y uno que no lo tiene",
			catalogo: "/OpenAction << /S /GoToR /F << /DOS (VIEJO.PDF) /Mac (otro) >> /Next [[" + guion("dentro de otra lista") + "] << /S /GoToR /F << /Type /Filespec >> >> << /S /Launch /Mac << /P (-x) >> >> << /S /Hide /T (solo) >> << /S /URI /URI <FEFF0068> >>] >>",
			quiere: `GoToR documento:abrir:-1 →VIEJO.PDF sola ficheros
				GoToR documento:abrir:-1 sola
				Launch documento:abrir:-1 →-x sola programa
				Hide documento:abrir:-1 →solo sola cambia
				URI documento:abrir:-1 →h sola fuera`,
		},
		{
			caso:     "los campos que no están en ninguna página, aunque den vueltas",
			catalogo: "/AcroForm << /Fields [6 0 R] >>",
			objs: []string{
				"<< /T (a) /Kids [7 0 R 6 0 R] /A " + guion("de a") + " >>",
				"<< /T (b) /Kids [6 0 R] /Parent 6 0 R /A " + guion("de b") + " >>",
			},
			quiere: `JavaScript campo:pulsar:-1 «a» {de a}
				JavaScript campo:pulsar:-1 «a.b» {de b}`,
		},
	} {
		d := conDestinos(t, c.catalogo, c.pagina, c.objs...)
		if sale, quiere := sinSangria(accionesDe(d)), sinSangria(c.quiere); sale != quiere {
			t.Errorf("%s: sale\n%s\ny se esperaba\n%s", c.caso, sale, quiere)
		}
		if l := d.AccionesPDF(); l.Saltos != c.saltos || l.Total != len(l.Acciones) {
			t.Errorf("%s: %d saltos y %d de %d", c.caso, l.Saltos, len(l.Acciones), l.Total)
		}
	}
}

func TestLoQueHaceUnGuion(t *testing.T) {
	t.Parallel()
	for codigo, quiere := range map[string]string{
		`app.launchURL("http://a");`:                   "fuera",
		`this.mailDoc(true);`:                          "fuera",
		`Net . HTTP.request({});`:                      "fuera",
		`var neto = "Net total";`:                      "",
		`this.exportDataObject({cName:"a",nLaunch:2})`: "ficheros",
		`this.exportAsFDF()`:                           "ficheros",
		`app.execMenuItem("Print");`:                   "programa",
		`this.getField("a").value = 3;`:                "cambia",
		`f.value += 3;`:                                "cambia",
		`event.value = event.value * 2;`:               "",
		`if (f.value == 3) {}`:                         "",
		`if (f.display == 3) {}`:                       "",
		`f.display = display.hidden;`:                  "cambia",
		`this.print({bUI:false});`:                     "imprime",
		`app.alert("hola");`:                           "avisa",
		`eval(unescape("%61"));`:                       "escondido",
		`setTimeOut ("x", 10); "\x61\x62"`:             "escondido",
		`app.alert(1); this.submitForm("http://a");`:   "fuera+avisa",
	} {
		a := AccionDelDocumento{Tipo: "JavaScript"}
		if sale := strings.Join(loQuePide(a, codigo), "+"); sale != quiere {
			t.Errorf("%s: sale %q y se esperaba %q", codigo, sale, quiere)
		}
	}
}

func TestQueGuionesSeEntienden(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		evento, codigo string
		quiere         bool
	}{
		{"calcular", `event.value = this.getField("a").value * 2;`, true},
		{"calcular", `app.alert(1); event.value = 1;`, false},
		{"calcular", "", false},
		{"mostrar", `AFDate_FormatEx("dd/mm/yyyy");`, true},
		{"mostrar", `event.value = event.value + " €";`, true},
		{"mostrar", `AFInventada_Format(1);`, false},
		{"escribir", `AFDate_KeystrokeEx("dd/mm/yyyy");`, true},
		{"escribir", `if (event.willCommit && event.value == "x") event.rc = false;`, true},
		{"escribir", `app.launchURL("a")`, false},
		{"validar", `AFRange_Validate(true, 1, true, 5);`, true},
		{"validar", `if (event.value > 3) event.rc = false;`, true},
		{"validar", "", false},
		{"pulsar", `event.value = 1;`, false},
	} {
		if sale := guionEntendido(c.evento, c.codigo); sale != c.quiere {
			t.Errorf("%s %q: %v", c.evento, c.codigo, sale)
		}
	}
}

func TestElGuionComoSeLee(t *testing.T) {
	t.Parallel()
	if sale := guionParaLeer("a\r\nb\rc\td\x00\x1be\u202ef\u200bg\u2066h\ufeff  \n"); sale != "a\nb\nc\tde\\u202ef\\u200bg\\u2066h\\ufeff" {
		t.Errorf("%q", sale)
	}
	for r := rune(0x20); r < 0x2100; r++ {
		oculto := r >= 0x200b && r <= 0x200f || r >= 0x2028 && r <= 0x202e || r >= 0x2060 && r <= 0x2069
		quiere := "a" + string(r) + "b"
		if r == 0x7f {
			quiere = "ab"
		} else if oculto {
			quiere = fmt.Sprintf(`a\u%04xb`, r)
		}
		if sale := guionParaLeer("a" + string(r) + "b"); sale != quiere {
			t.Errorf("U+%04X: %q", r, sale)
		}
	}
	if sale := adondeParaLeer(strings.Repeat("ñ", maxLetrasDeAdonde+1)); sale != strings.Repeat("ñ", maxLetrasDeAdonde)+"…" {
		t.Errorf("una dirección larga: %d letras", len([]rune(sale)))
	}
	// Cada guion y todos juntos tienen un tope, y lo que no cabe se dice.
	largo := strings.Repeat("x", maxLetrasDeGuion+5)
	objs := make([]string, 0, 60)
	refs := make([]string, 0, 60)
	for i := range 60 {
		objs = append(objs, guion(largo))
		refs = append(refs, fmt.Sprintf("%d 0 R", 6+i))
	}
	l := conDestinos(t, "/OpenAction << /S /JavaScript /JS (corto) /Next ["+strings.Join(refs, " ")+"] >>", "", objs...).AccionesPDF().Acciones
	letras := 0
	for i, a := range l {
		letras += len(a.Codigo)
		if a.Recortado != (i > 0) || len(a.Codigo) > maxLetrasDeGuion {
			t.Fatalf("la %d lleva %d letras y recortado=%v", i, len(a.Codigo), a.Recortado)
		}
	}
	if len(l) != 61 || letras != maxLetrasDeGuiones || l[60].Codigo != "" {
		t.Errorf("%d acciones y %d letras", len(l), letras)
	}
}

// Un documento hecho a mala idea trae las que quiera: se cuentan todas y se listan las que caben.
func TestLasAccionesTienenTope(t *testing.T) {
	t.Parallel()
	muchas := strings.Repeat(guion("x")+" ", maxCadenaDeAcciones+1)
	d := conDestinos(t, "/OpenAction << /S /Named /N /Print /Next ["+muchas+"] >>", "")
	if n := d.AccionesPDF().Total; n != maxCadenaDeAcciones {
		t.Errorf("de una cadena se leen %d", n)
	}
	honda := make([]string, 0, maxCadenaDeAcciones+5)
	for i := range maxCadenaDeAcciones + 5 {
		honda = append(honda, fmt.Sprintf("<< /S /JavaScript /JS (x) /Next %d 0 R >>", 7+i))
	}
	if n := conDestinos(t, "/OpenAction 6 0 R", "", honda...).AccionesPDF().Total; n != maxCadenaDeAcciones {
		t.Errorf("de una cadena honda se leen %d", n)
	}
	anots := strings.Repeat("<< /Subtype /Link /Rect [0 0 9 9] /A "+guion("x")+" >> ", maxAcciones+3)
	if l := conDestinos(t, "", "/Annots ["+anots+"]").AccionesPDF(); l.Total != maxAcciones+3 || len(l.Acciones) != maxAcciones {
		t.Errorf("se cuentan %d y se listan %d", l.Total, len(l.Acciones))
	}
}

// --- Quitar -------------------------------------------------------------------------

func idsDe(d *PDFDoc, si func(AccionDelDocumento) bool) []string {
	var out []string
	for _, a := range d.AccionesPDF().Acciones {
		if si(a) {
			out = append(out, a.ID)
		}
	}
	return out
}

func conCodigo(codigos ...string) func(AccionDelDocumento) bool {
	return func(a AccionDelDocumento) bool { return slices.Contains(codigos, a.Codigo) }
}

func TestQuitarAcciones(t *testing.T) {
	t.Parallel()
	d := conDestinos(t,
		"/OpenAction << /S /JavaScript /JS (uno) /Next [<< /S /JavaScript /JS (dos) /Next << /S /JavaScript /JS (tres) >> >> << /S /JavaScript /JS (cuatro) >>] >> /AA << /WP "+guion("imprimir")+" /WC "+guion("cerrar")+" >> /Names << /JavaScript << /Names [(a) "+guion("nombre a")+" (b) "+guion("nombre b")+"] >> /Dests << /Names [(d) [4 0 R /Fit]] >> >> /AcroForm << /Fields [6 0 R 7 0 R] /CO [6 0 R 7 0 R] >> /Outlines << /First 8 0 R /Last 8 0 R >>",
		"/AA << /O "+guion("al ver")+" >> /Annots [6 0 R 7 0 R 9 0 R]",
		"<< /T (a) /FT /Tx /Subtype /Widget /Rect [0 0 9 9] /AA << /C "+guion("suma a")+" /F "+guion("formato a")+" >> >>",
		"<< /T (b) /FT /Tx /Subtype /Widget /Rect [20 0 29 9] /AA << /C "+guion("suma b")+" >> >>",
		"<< /Title (Marcador) /A "+guion("marcador")+" >>",
		"<< /Subtype /Link /Rect [40 0 49 9] /A << /S /URI /URI (http://a.example) >> >>",
	)
	todas := accionesDe(d)
	for _, c := range []struct {
		caso   string
		cambio CambioDeAcciones
		// fuera son los códigos que ya no pueden estar en el fichero, y sinClaves, lo que tampoco.
		fuera, sinClaves []string
	}{
		{"la primera de la cadena", CambioDeAcciones{IDs: idsDe(d, conCodigo("uno"))}, []string{"uno"}, nil},
		{"las de en medio", CambioDeAcciones{IDs: idsDe(d, conCodigo("dos", "tres"))}, []string{"dos", "tres"}, nil},
		{"las últimas", CambioDeAcciones{IDs: idsDe(d, conCodigo("tres", "cuatro"))}, []string{"tres", "cuatro"}, nil},
		{"la cadena entera", CambioDeAcciones{IDs: idsDe(d, conCodigo("uno", "dos", "tres", "cuatro"))}, []string{"uno", "dos", "tres", "cuatro"}, []string{"/OpenAction"}},
		{"una del catálogo", CambioDeAcciones{IDs: idsDe(d, conCodigo("cerrar"))}, []string{"cerrar"}, []string{"/WC"}},
		{"las del catálogo", CambioDeAcciones{IDs: idsDe(d, conCodigo("cerrar", "imprimir"))}, []string{"cerrar", "imprimir"}, []string{"/WC", "/WP"}},
		{"un guion con nombre", CambioDeAcciones{IDs: idsDe(d, conCodigo("nombre a"))}, []string{"nombre a"}, nil},
		{"la de la página", CambioDeAcciones{IDs: idsDe(d, conCodigo("al ver"))}, []string{"al ver"}, nil},
		{"un cálculo", CambioDeAcciones{IDs: idsDe(d, conCodigo("suma a"))}, []string{"suma a"}, nil},
		{"el marcador", CambioDeAcciones{IDs: idsDe(d, conCodigo("marcador"))}, []string{"marcador"}, nil},
		{"por su tipo", CambioDeAcciones{Tipos: []string{"URI"}}, []string{"http"}, []string{"/URI"}},
		{"todos los guiones", CambioDeAcciones{Tipos: []string{"JavaScript"}}, []string{"uno", "dos", "tres", "cuatro", "imprimir", "cerrar", "nombre", "al ver", "suma", "formato", "marcador"}, []string{"/JavaScript", "/AA", "/OpenAction", "/CO"}},
		{"todo", CambioDeAcciones{Tipos: []string{"*"}}, nil, []string{"/JavaScript", "/AA", "/OpenAction", "/CO", "/URI", "/S "}},
	} {
		out, err := QuitarAccionesPDF(d, c.cambio)
		if err != nil {
			t.Errorf("%s: %v", c.caso, err)
			continue
		}
		nuevo := reabrir(t, out)
		var quedan []string
		for l := range strings.Lines(todas) {
			l = strings.TrimSpace(l)
			sobra := slices.Contains(c.cambio.Tipos, "*")
			for _, f := range c.fuera {
				sobra = sobra || strings.Contains(l, f)
			}
			if !sobra {
				quedan = append(quedan, l)
			}
		}
		if sale := accionesDe(nuevo); sale != strings.Join(quedan, "\n") {
			t.Errorf("%s: quedan\n%s\ny se esperaba\n%s", c.caso, sale, strings.Join(quedan, "\n"))
		}
		for _, k := range c.sinClaves {
			if bytes.Contains(out, []byte(k)) {
				t.Errorf("%s: sigue habiendo %s", c.caso, k)
			}
		}
		if n := len(nuevo.IndiceDelDocumento()); n != 1 {
			t.Errorf("%s: quedan %d marcadores", c.caso, n)
		}
		if listados(nuevo) != "d:1:-:pagina" {
			t.Errorf("%s: los destinos son %s", c.caso, listados(nuevo))
		}
		if len(nuevo.CamposDelFormulario()) != 2 {
			t.Errorf("%s: se pierden campos", c.caso)
		}
	}
}

// Quitar el cálculo de un campo lo saca del orden de cálculo, y a ningún otro.
func TestQuitarUnCalculoLoSacaDelOrden(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, "/AcroForm << /Fields [6 0 R 7 0 R] /CO [7 0 R 6 0 R] >>", "/Annots [6 0 R 7 0 R]",
		"<< /T (a) /FT /Tx /Subtype /Widget /Rect [0 0 9 9] /AA << /C "+guion("suma a")+" /V "+guion("valida a")+" >> >>",
		"<< /T (b) /FT /Tx /Subtype /Widget /Rect [20 0 29 9] /AA << /C "+guion("suma b")+" >> >>")
	for codigo, quiere := range map[string]string{"suma a": "b", "suma b": "a", "valida a": "b a"} {
		out, err := QuitarAccionesPDF(d, CambioDeAcciones{IDs: idsDe(d, conCodigo(codigo))})
		if err != nil {
			t.Fatal(err)
		}
		nuevo := reabrir(t, out)
		orden, _ := nuevo.resolver(nuevo.formulario()["CO"]).(pdfArray)
		var quedan []string
		for _, o := range orden {
			campo, _ := nuevo.resolver(o).(pdfDict)
			quedan = append(quedan, textoDeObjeto(nuevo, campo["T"]))
		}
		if strings.Join(quedan, " ") != quiere {
			t.Errorf("sin «%s» el orden es %v", codigo, quedan)
		}
	}
}

func TestQuitarAccionesQueNoPuede(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, "/OpenAction "+guion("uno"), "")
	otro := conDestinos(t, "/OpenAction "+guion("dos"), "")
	id := d.AccionesPDF().Acciones[0].ID
	for _, c := range []struct {
		caso   string
		doc    *PDFDoc
		cambio CambioDeAcciones
		quiere error
	}{
		{"en el sitio ya hay otra", otro, CambioDeAcciones{IDs: []string{id}}, ErrAccionesCambiadas},
		{"una de dos no está", d, CambioDeAcciones{IDs: []string{id, "abrir-0"}}, ErrAccionesCambiadas},
		{"ninguna de ese tipo", d, CambioDeAcciones{Tipos: []string{"Launch"}}, errSinAcciones},
	} {
		if _, err := QuitarAccionesPDF(c.doc, c.cambio); !errors.Is(err, c.quiere) {
			t.Errorf("%s: %v", c.caso, err)
		}
	}
	if _, err := QuitarAccionesPDF(d, CambioDeAcciones{}); err == nil || errors.Is(err, errSinAcciones) {
		t.Errorf("sin decir cuáles: %v", err)
	}
	// Los saltos no se van con «todas», pero sí si se piden.
	saltos := conDestinos(t, "/OpenAction << /S /GoTo /D [4 0 R /Fit] >>", "")
	if _, err := QuitarAccionesPDF(saltos, CambioDeAcciones{Tipos: []string{"*", "GoTo"}}); !errors.Is(err, errSinAcciones) {
		t.Errorf("un salto: %v", err)
	}
}

func TestQuitarAccionesDeUnFirmadoPregunta(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, "/OpenAction "+guion("uno")+" /AcroForm << /Fields [6 0 R] /SigFlags 3 >>", "/Annots [6 0 R]",
		"<< /T (firma) /FT /Sig /Subtype /Widget /Rect [0 0 9 9] /V << /Type /Sig /ByteRange [0 1 2 3] /Contents <00> >> >>")
	entrada := func(op, cambio string) EditOperationInput {
		return EditOperationInput{Fields: map[string]string{"op": op, "cambio": cambio}}
	}
	lista, err := ApplyEditOperation(d, entrada("acciones", ""))
	if err != nil || !strings.Contains(string(lista.Data), `"codigo":"uno"`) || !strings.HasSuffix(string(lista.Data), `"total":1,"saltos":0}`) {
		t.Fatalf("%s %v", lista.Data, err)
	}
	quitar := entrada("quitar-acciones", `{"tipos":["*"]}`)
	if _, err := ApplyEditOperation(d, quitar); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("no pregunta: %v", err)
	}
	if _, err := QuitarAccionesPDF(d, CambioDeAcciones{Tipos: []string{"*"}}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("no pregunta: %v", err)
	}
	d.PermitirInvalidarFirmas()
	out, err := ApplyEditOperation(d, quitar)
	if err != nil {
		t.Fatal(err)
	}
	if n := reabrir(t, out.Data).AccionesPDF().Total; n != 0 {
		t.Errorf("quedan %d", n)
	}
	if _, err := ApplyEditOperation(d, entrada("quitar-acciones", "{")); err == nil {
		t.Error("un cambio mal escrito, y no se queja")
	}
}

const plantillaConGuiones = `<template xmlns="http://www.xfa.org/schema/xfa-template/3.3/"><subform name="form1">` +
	`<variables><script name="util" contentType="application/x-javascript">function f() {}</script></variables>` +
	`<field name="total"><calculate><script>sum(a)</script></calculate><validate nullTest="error"><script contentType="application/x-javascript">app.alert(1)</script></validate></field>` +
	`<field name="boton"><event activity="click" name="e"><submit target="http://envia&#x200b;.example" format="xml"/></event><event activity="raro"><script contentType="application/x-javascript">raro</script></event><event activity="enter"><script/></event></field>` +
	`</subform></template>`

func TestLosGuionesDeUnaPlantillaXFA(t *testing.T) {
	t.Parallel()
	quiere := sinSangria(`JavaScript xfa:abrir:-1 «form1» {function f() {}} sola
		FormCalc xfa:calcular:-1 «form1.total» {sum(a)}
		JavaScript xfa:validar:-1 «form1.total» {app.alert(1)} avisa
		SubmitForm xfa:pulsar:-1 «form1.boton» →http://envia\u200b.example fuera
		JavaScript xfa:otro:-1 «form1.boton» {raro}`)
	for _, c := range []struct{ caso, xfa, flujo string }{
		{"por paquetes", "[(template) 6 0 R]", plantillaConGuiones},
		{"en uno", "6 0 R", `<xdp:xdp xmlns:xdp="http://ns.adobe.com/xdp/">` + plantillaConGuiones + `</xdp:xdp>`},
	} {
		d := conDestinos(t, "/AcroForm << /Fields [] /XFA "+c.xfa+" >>", "", flujoPDF("", []byte(c.flujo)))
		if sale := accionesDe(d); sale != quiere {
			t.Errorf("%s: sale\n%s", c.caso, sale)
		}
		out, err := QuitarAccionesPDF(d, CambioDeAcciones{Tipos: []string{"JavaScript"}})
		if err != nil {
			t.Fatal(err)
		}
		nuevo := reabrir(t, out)
		if sale := accionesDe(nuevo); strings.Contains(sale, "JavaScript") || strings.Count(sale, "\n") != 1 {
			t.Errorf("%s: quedan\n%s", c.caso, sale)
		}
		p, ok := nuevo.paquetesXFA()
		if !ok {
			t.Fatalf("%s: se pierde la plantilla", c.caso)
		}
		var b bytes.Buffer
		p.plantilla.escribir(&b)
		// Lo que se queda sin nada que hacer se va; la comprobación de que no esté vacío, no.
		if s := b.String(); strings.Contains(s, `activity="raro"`) || !strings.Contains(s, `nullTest="error"`) || !strings.Contains(s, "<calculate>") {
			t.Errorf("%s: %s", c.caso, s)
		}
	}
}

// Se quita la que se dice y no otra igual, ni la del sitio de al lado.
func TestQuitarUnaDeVariasIguales(t *testing.T) {
	t.Parallel()
	igual := guion("igual")
	d := conDestinos(t,
		"/OpenAction << /S /JavaScript /JS (igual) /Next [<< /S /JavaScript /JS (igual) /Next "+guion("otra")+" >> << /S /URI /URI (igual) >>] >> /AcroForm << /Fields [6 0 R 7 0 R] >> /Outlines << /First 8 0 R /Last 9 0 R >>",
		"/AA << /O "+igual+" /C "+igual+" >>",
		"<< /T (a) /FT /Btn /A "+igual+" >>", "<< /T (b) /FT /Btn /A "+igual+" >>",
		"<< /Title (Uno) /A "+igual+" /Next 9 0 R >>", "<< /Title (Dos) /A "+igual+" /Prev 8 0 R >>")
	todas := d.AccionesPDF().Acciones
	if len(todas) != 10 {
		t.Fatalf("hay %d acciones", len(todas))
	}
	for i, a := range todas {
		out, err := QuitarAccionesPDF(d, CambioDeAcciones{IDs: []string{a.ID}})
		if err != nil {
			t.Fatal(err)
		}
		quiere := make([]string, 0, len(todas))
		for j, b := range todas {
			if j != i {
				quiere = append(quiere, b.String())
			}
		}
		if sale := accionesDe(reabrir(t, out)); sale != strings.Join(quiere, "\n") {
			t.Errorf("sin %s (%s) quedan\n%s", a.ID, a, sale)
		}
	}
}

// Una plantilla XFA comprimida se escribe en claro, y se quita de ella un guion por su nombre.
func TestQuitarUnGuionDeUnaPlantillaComprimida(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, "/OpenAction "+guion("uno")+" /AcroForm << /Fields [] /XFA [(template) 6 0 R] >>", "",
		flujoPDF("/Filter [/FlateDecode] /DecodeParms [null]", comprimirFlate([]byte(plantillaConGuiones))))
	for _, codigo := range []string{"raro", "sum(a)", "app.alert(1)"} {
		out, err := QuitarAccionesPDF(d, CambioDeAcciones{IDs: idsDe(d, conCodigo(codigo))})
		if err != nil {
			t.Fatalf("%s: %v", codigo, err)
		}
		antes, sale := accionesDe(d), accionesDe(reabrir(t, out))
		if strings.Contains(sale, "{"+codigo+"}") || strings.Count(sale, "\n") != strings.Count(antes, "\n")-1 {
			t.Errorf("sin %s quedan\n%s", codigo, sale)
		}
	}
}
