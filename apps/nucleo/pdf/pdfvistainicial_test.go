// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// conCatalogo son tres hojas de 9 por 9 —los objetos 3, 4 y 5— con eso en el catálogo.
func conCatalogo(t *testing.T, resto string) *PDFDoc {
	t.Helper()
	return conRotulos(t, "<< >> "+resto, 3)
}

func TestLeerLaVistaInicial(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		catalogo string
		quiero   VistaInicial
	}{
		{"", VistaInicial{}},
		{"/PageLayout /TwoColumnRight /PageMode /UseThumbs", VistaInicial{Disposicion: "dos-portada-continua", Panel: "miniaturas"}},
		{"/PageLayout /Raro /PageMode /Raro", VistaInicial{}},
		{"/PageMode /FullScreen /ViewerPreferences << /DisplayDocTitle true >>", VistaInicial{Panel: "completa", Titulo: true}},
		{"/ViewerPreferences << /DisplayDocTitle false >>", VistaInicial{}},
		{"/OpenAction [4 0 R /Fit]", VistaInicial{Pagina: 1, Zoom: "pagina"}},
		{"/OpenAction [4 0 R /FitB]", VistaInicial{Pagina: 1, Zoom: "pagina"}},
		{"/OpenAction << /S /GoTo /D [5 0 R /FitH 3] >>", VistaInicial{Pagina: 2, Zoom: "ancho"}},
		{"/OpenAction [5 0 R /FitBH 3]", VistaInicial{Pagina: 2, Zoom: "ancho"}},
		{"/OpenAction [3 0 R /XYZ null null 1.25]", VistaInicial{Zoom: "125"}},
		{"/OpenAction [3 0 R /XYZ null null 900]", VistaInicial{Zoom: "6400"}},
		{"/OpenAction [3 0 R /XYZ null null 0.01]", VistaInicial{Zoom: "8"}},
		{"/OpenAction [5 0 R /XYZ 0 0 0]", VistaInicial{Pagina: 2}},
		{"/OpenAction [5 0 R /FitV 0]", VistaInicial{Pagina: 2}},
		{"/OpenAction [5 0 R]", VistaInicial{Pagina: 2}},
		{"/OpenAction (fin) /Dests << /fin [5 0 R /Fit] >>", VistaInicial{Pagina: 2, Zoom: "pagina"}},
		{"/OpenAction << /S /JavaScript /JS (app.alert) /D [4 0 R /Fit] >>", VistaInicial{OtraAccion: true}},
		{"/OpenAction << /S /Launch /F (a.exe) >>", VistaInicial{OtraAccion: true}},
		{"/OpenAction << /S /GoTo /D [4 0 R /Fit] /Next << /S /JavaScript /JS (x) >> >>", VistaInicial{Pagina: 1, Zoom: "pagina", OtraAccion: true}},
		{"/OpenAction [99 0 R /Fit]", VistaInicial{}},
	} {
		if hay := conCatalogo(t, c.catalogo).VistaInicial(); hay != c.quiero {
			t.Errorf("%s da %+v", c.catalogo, hay)
		}
	}
}

func TestCambiarLaVistaInicial(t *testing.T) {
	t.Parallel()
	const guion = "/OpenAction << /JS (x) /S /JavaScript >>"
	for _, c := range []struct {
		antes  string
		pide   VistaInicial
		quiero VistaInicial
		dice   string // del catálogo que se escribe
	}{
		{"", VistaInicial{Pagina: 1, Zoom: "pagina"}, VistaInicial{Pagina: 1, Zoom: "pagina"}, "/OpenAction [4 0 R /Fit]"},
		{"", VistaInicial{Pagina: 1, Zoom: "ancho"}, VistaInicial{Pagina: 1, Zoom: "ancho"}, "/OpenAction [4 0 R /FitH 9]"},
		{"", VistaInicial{Zoom: "150"}, VistaInicial{Zoom: "150"}, "/OpenAction [3 0 R /XYZ null 9 1.5]"},
		{"", VistaInicial{Pagina: 2}, VistaInicial{Pagina: 2}, "/OpenAction [5 0 R /XYZ null 9 null]"},
		{"/OpenAction [4 0 R /Fit]", VistaInicial{}, VistaInicial{}, ""},
		{
			"/PageMode /UseOC /PageLayout /OneColumn",
			VistaInicial{Panel: "ninguno", Disposicion: "dos"},
			VistaInicial{Panel: "ninguno", Disposicion: "dos"},
			"/PageLayout /TwoPageLeft /PageMode /UseNone",
		},
		{"/PageMode /UseOC /PageLayout /OneColumn", VistaInicial{}, VistaInicial{}, ""},
		{"/ViewerPreferences << /HideMenubar true >>", VistaInicial{Titulo: true}, VistaInicial{Titulo: true}, "/ViewerPreferences << /DisplayDocTitle true /HideMenubar true >>"},
		{"/ViewerPreferences << /HideMenubar true /DisplayDocTitle true >>", VistaInicial{}, VistaInicial{}, "/ViewerPreferences << /HideMenubar true >>"},
		{"/ViewerPreferences << /DisplayDocTitle true >>", VistaInicial{}, VistaInicial{}, ""},
		// Lo que hacía al abrirse se queda, salvo que se pida dónde.
		{guion, VistaInicial{Panel: "capas", OtraAccion: true}, VistaInicial{Panel: "capas", OtraAccion: true}, guion},
		{guion, VistaInicial{Pagina: 1, OtraAccion: true}, VistaInicial{Pagina: 1}, "/OpenAction [4 0 R /XYZ null 9 null]"},
	} {
		d := conCatalogo(t, c.antes)
		out, err := CambiarVistaInicialPDF(d, c.pide)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(out), string(d.buf)) {
			t.Fatal("se anexa, y se ha reescrito")
		}
		otra := reabrir(t, out)
		if hay := otra.VistaInicial(); hay != c.quiero {
			t.Errorf("%s con %+v da %+v", c.antes, c.pide, hay)
		}
		escrito := string(out[len(d.buf):])
		if !strings.Contains(escrito, c.dice) {
			t.Errorf("%s con %+v escribe %s", c.antes, c.pide, escrito)
		}
		if c.dice == "" && strings.Contains(escrito, "/OpenAction") || strings.Contains(escrito, "/ViewerPreferences") != strings.Contains(c.dice, "/ViewerPreferences") {
			t.Errorf("%s con %+v deja de más: %s", c.antes, c.pide, escrito)
		}
	}
	for _, malo := range []VistaInicial{{Pagina: 3}, {Pagina: -1}, {Zoom: "7"}, {Zoom: "6401"}, {Zoom: "mucho"}, {Disposicion: "tres"}, {Panel: "firmas"}} {
		if _, err := CambiarVistaInicialPDF(conCatalogo(t, ""), malo); !esDeEntrada(err) {
			t.Errorf("%+v da %v", malo, err)
		}
	}
}

func esDeEntrada(err error) bool {
	_, ok := errors.AsType[*InputError](err)
	return ok
}

// Por la operación, en el resumen, y preguntando antes en uno firmado o certificado.
func TestOperacionDeLaVistaInicial(t *testing.T) {
	t.Parallel()
	d := conCatalogo(t, "")
	if v, hay := Summary(d, 0)["apertura"]; hay {
		t.Errorf("sin vista inicial dice %v", v)
	}
	entrada := func(v string) EditOperationInput {
		return EditOperationInput{Fields: map[string]string{"op": "apertura", "apertura": v}}
	}
	res, err := ApplyEditOperation(d, entrada(`{"pagina":1,"zoom":"100","disposicion":"una","panel":"adjuntos","titulo":true}`))
	if err != nil {
		t.Fatal(err)
	}
	crudo, _ := json.Marshal(Summary(reabrir(t, res.Data), 0)["apertura"])
	if string(crudo) != `{"pagina":1,"zoom":"100","disposicion":"una","panel":"adjuntos","titulo":true}` {
		t.Errorf("el resumen dice %s", crudo)
	}
	for _, malo := range []string{"", "[]", `{"pagina":1,"guion":"x"}`, `{"pagina":9}`} {
		if _, err := ApplyEditOperation(d, entrada(malo)); err == nil {
			t.Errorf("%q no falla", malo)
		}
	}
	if !slices.Contains(EditOperationFields(), "apertura") {
		t.Error("el servicio no lee «apertura»")
	}

	certificado, err := os.ReadFile(filepath.Join("testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	firmado := reabrir(t, firmadoConFormulario(t))
	if _, err := ApplyEditOperation(firmado, entrada(`{"panel":"capas"}`)); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("uno firmado no pregunta: %v", err)
	}
	if _, err := CambiarVistaInicialPDF(reabrir(t, certificado), VistaInicial{Panel: "capas"}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("uno certificado no pregunta: %v", err)
	}
	firmado.PermitirInvalidarFirmas()
	if res, err := ApplyEditOperation(firmado, entrada(`{"panel":"capas"}`)); err != nil || reabrir(t, res.Data).VistaInicial().Panel != "capas" {
		t.Errorf("dicho que sí: %v", err)
	}
}
