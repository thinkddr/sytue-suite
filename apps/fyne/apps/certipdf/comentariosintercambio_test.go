// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElPanelDeComentariosLlevaYTrae: con comentarios se pueden llevar y traer; sin ellos,
// solo traer.
func TestElPanelDeComentariosLlevaYTrae(t *testing.T) {
	botones := func(c *Contenido) (out []string) {
		p, w := pantallaConDocumento(t, c, PanelComentarios)
		defer w.Close()
		_ = p
		todos(w.Content(), func(o fyne.CanvasObject) {
			if a, ok := o.(*Accion); ok && (a.Texto == "Exportar comentarios" || a.Texto == "Importar comentarios") {
				out = append(out, a.Texto)
			}
		})
		return out
	}
	con := documentoDePrueba()
	if got := botones(con); len(got) != 2 {
		t.Errorf("con comentarios hay %v", got)
	}
	sin := documentoDePrueba()
	sin.Anotaciones = nil
	if got := botones(sin); len(got) != 1 || got[0] != "Importar comentarios" {
		t.Errorf("sin comentarios hay %v", got)
	}
}

func TestTraerComentariosDiceCuantos(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	aviso := func(cabecera string) string {
		h := http.Header{}
		h.Set("X-Sytue-Comentarios", cabecera)
		return p.avisoDe("", api.PDFAplicado{Cabecera: h}, "")
	}
	if got := aviso(`{"nuevos":2,"actualizados":1,"iguales":4,"omitidos":0}`); got != "Comentarios: 2 nuevos, 1 actualizados y 4 que ya estaban." {
		t.Errorf("dice %q", got)
	}
	if got := aviso(`{"nuevos":0,"actualizados":0,"iguales":0,"omitidos":3}`); got != "Comentarios: 0 nuevos, 0 actualizados y 0 que ya estaban. · Sin traer: 3." {
		t.Errorf("dice %q", got)
	}
}

// El motor avisa de que otro lector puede seguir enseñando las propiedades de antes, y se dice.
func TestUnXMPQueNoSeCambiaSeDice(t *testing.T) {
	p := NuevaPantalla(traductorES(t))
	h := http.Header{}
	if got := p.avisoDe("", api.PDFAplicado{Cabecera: h}, "Guardado"); got != "Guardado" {
		t.Errorf("sin aviso dice %q", got)
	}
	h.Set("X-Sytue-Metadatos-Xmp", "1")
	if got := p.avisoDe("", api.PDFAplicado{Cabecera: h}, "Guardado"); !strings.HasPrefix(got, "Otros lectores pueden seguir enseñando") {
		t.Errorf("con aviso dice %q", got)
	}
}

// Pasar a grises es una copia, y las páginas donde queda color se dicen.
func TestPasarAGrisesDiceDondeQuedaColor(t *testing.T) {
	const rojo = "1 0 0 rg 0 0 9 9 re f"
	pdf := "%PDF-1.7\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n2 0 obj << /Type /Pages /Kids [3 0 R] /Count 1 >> endobj\n" +
		"3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 90 90] /Contents 4 0 R /Annots [<< /Type /Annot /Subtype /3D /Rect [0 0 9 9] >>] >> endobj\n" +
		"4 0 obj << /Length " + strconv.Itoa(len(rojo)) + " >> stream\n" + rojo + "\nendstream endobj\ntrailer << /Root 1 0 R >>\n%%EOF"
	p, _, _ := abrirDeVerdad(t, []byte(pdf))
	accionesDe(objetosDe(abrirElDeVista(t, p, DialogoHerramientas).cuerpo))["Pasar a grises"][0].AlPulsar()
	hasta(t, func() bool { return !p.Trabajando && p.Copia != "" })
	if p.Copia != "/Nóminas/Contrato (en grises).pdf" || !strings.HasPrefix(p.Aviso, "En estas páginas queda algo en color que no se ha podido convertir: 1 ·") {
		t.Errorf("en %q, y dice %q", p.Copia, p.Aviso)
	}
}

func TestElFicheroDeComentariosSeLlamaComoElDocumento(t *testing.T) {
	t.Parallel()
	for ruta, quiero := range map[string]string{"/PDF/contrato.PDF": "contrato.fdf", "acta": "acta.fdf", "/a/.pdf": ".pdf.fdf"} {
		if got := ficheroDeComentarios(ruta); got != quiero {
			t.Errorf("%s → %s; quería %s", ruta, got, quiero)
		}
	}
}
