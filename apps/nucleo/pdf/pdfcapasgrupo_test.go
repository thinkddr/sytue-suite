// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

// Lo que se pone como capa sale en la lista con su nombre, y apagado no se ve.
func TestPonerAlgoComoCapa(t *testing.T) {
	t.Parallel()
	foto := pngDeDos(t, 80, 40)
	otro := pdfConCapas(t)
	for _, c := range []struct {
		que, op, config string
		campos          map[string]string
		fichero         []byte
		queda, elemento string
	}{
		{"un texto, sin capas", "marca-agua", "", map[string]string{"texto": "BORRADOR"}, nil, "Mía", "FG"},
		{"una imagen detrás", "fondo", "", nil, foto, "Mía", "BG"},
		{"un encabezado", "encabezado", "", map[string]string{"texto": "arriba"}, nil, "Mía", "HF"},
		{"un pie", "pie", "", map[string]string{"texto": "pie"}, nil, "Mía", "HF"},
		{"con capas en orden", "fondo", "/Order [7 0 R 5 0 R 6 0 R] /OFF [5 0 R]", nil, foto, "Azul Rojo- Verde Mía", "BG"},
		{"con capas sin orden", "fondo", "/OFF [6 0 R]", nil, foto, "Rojo Verde- Azul Mía", "BG"},
		{"con todas apagadas de base", "fondo", "/Order [5 0 R 6 0 R 7 0 R] /BaseState /OFF /ON [6 0 R]", nil, foto, "Rojo- Verde Azul- Mía", "BG"},
	} {
		d := hojaVacia(t, 90)
		if c.config != "" {
			d = reabrir(t, tresCapas(t, c.config, "/OC /R BDC 0 0 1 1 re f EMC", lasTres, ""))
		}
		campos := map[string]string{"capa": " Mía "}
		for k, v := range c.campos {
			campos[k] = v
		}
		p := conCapa(t, d, c.op, campos, c.fichero...)
		if n := nombresDeCapas(p); n != c.queda {
			t.Errorf("%s: capas %s", c.que, n)
			continue
		}
		capas := p.CapasDelDocumento()
		mia := capas[len(capas)-1].ID
		grupo, _ := p.resolver(pdfRef{Num: mia}).(pdfDict)
		if s := string(serializarObjetoPDF(grupo["Usage"])); !strings.Contains(s, "/Subtype /"+c.elemento) {
			t.Errorf("%s: su uso es %s", c.que, s)
		}
		// Lo que no está en /Order no sale en el panel de otros lectores.
		props, _ := p.resolver(p.catalogo()["OCProperties"]).(pdfDict)
		def, _ := p.resolver(props["D"]).(pdfDict)
		if orden, _ := p.resolver(def["Order"]).(pdfArray); len(orden) != len(capas) || numDeRef(orden[len(orden)-1]) != mia {
			t.Errorf("%s: /Order es %v", c.que, orden)
		}
		var otras []int
		for _, x := range capas {
			if x.Visible && x.ID != mia {
				otras = append(otras, x.ID)
			}
		}
		apagada, err := CambiarCapasPDF(p, otras)
		sePintaIgual(t, c.que+", apagada", pintada(t, d, 0), pintada(t, releido(t, apagada, err), 0))
		if pixelesDistintos(pintada(t, d, 0), pintada(t, p, 0)) == 0 {
			t.Errorf("%s: encendida no se ve", c.que)
		}
		// Quitarla la quita también de la lista.
		sin := sinCapas(t, p, func(CapaPuesta) bool { return true })
		if n := nombresDeCapas(sin); n != strings.TrimSuffix(strings.TrimSuffix(c.queda, "Mía"), " ") {
			t.Errorf("%s, quitada: capas %s", c.que, n)
		}
		sePintaIgual(t, c.que+", quitada", pintada(t, d, 0), pintada(t, sin, 0))
	}
	// Una página que trae sus propias capas: la suya va detrás de ellas.
	d := conCapa(t, reabrir(t, tresCapas(t, "", "", lasTres, "")), "fondo", map[string]string{"capa": "Mía"}, otro...)
	if capas := d.CapasDelDocumento(); len(capas) != 3+len(reabrir(t, otro).CapasDelDocumento())+1 || capas[len(capas)-1].Nombre != "Mía" {
		t.Errorf("con las de otro PDF: %s", nombresDeCapas(d))
	}
}

// Con el nombre de una que ya está, va a ella; y al cambiar lo puesto, la suya cambia de nombre
// sin moverse ni encenderse.
func TestCambiarLaCapaDeLoPuesto(t *testing.T) {
	t.Parallel()
	cambiar := func(d *PDFDoc, campos map[string]string) *PDFDoc {
		t.Helper()
		puestas := d.CapasPuestas()
		if len(puestas) != 1 {
			t.Fatalf("puestas: %+v", puestas)
		}
		todos := map[string]string{"sustituye": puestas[0].ID}
		for k, v := range puestas[0].Campos {
			todos[k] = v
		}
		for k, v := range campos {
			todos[k] = v
		}
		return conCapa(t, d, puestas[0].Clase, todos)
	}
	d := conCapa(t, reabrir(t, tresCapas(t, "", "", lasTres, "")), "marca-agua", map[string]string{"texto": "BORRADOR", "capa": "Verde"})
	if n := nombresDeCapas(d); n != "Rojo Verde Azul" {
		t.Fatalf("en una que ya estaba: %s", n)
	}
	if n := nombresDeCapas(sinCapas(t, d, func(CapaPuesta) bool { return true })); n != "Rojo Verde Azul" {
		t.Errorf("al quitarla se ha llevado una capa que no era suya: %s", n)
	}
	if n := nombresDeCapas(cambiar(d, map[string]string{"capa": "Otra"})); n != "Rojo Verde Azul Otra" {
		t.Errorf("a la del autor le ha cambiado el nombre: %s", n)
	}

	// De dos que se llaman igual, se queda en la que estaba.
	d = conCapa(t, reabrir(t, tresCapas(t, "", "", lasTres, "")), "marca-agua", map[string]string{"texto": "BORRADOR", "capa": "Azul"})
	capas := d.CapasDelDocumento()
	datos, err := RenombrarCapaPDF(d, capas[2].ID, "Verde")
	d = cambiar(releido(t, datos, err), map[string]string{"texto": "COPIA"})
	capas = d.CapasDelDocumento()
	datos, err = CambiarCapasPDF(d, []int{capas[0].ID, capas[1].ID})
	sePintaIgual(t, "con la tercera apagada", pintada(t, reabrir(t, tresCapas(t, "", "", lasTres, "")), 0), pintada(t, releido(t, datos, err), 0))

	// La propia, primera y apagada.
	d = conCapa(t, reabrir(t, tresCapas(t, "", "", lasTres, "")), "marca-agua", map[string]string{"texto": "BORRADOR", "capa": "Mía"})
	mia := d.CapasDelDocumento()[3].ID
	datos, err = MoverCapaPDF(d, mia, -3)
	d = releido(t, datos, err)
	capas = d.CapasDelDocumento()
	otras := []int{capas[1].ID, capas[2].ID, capas[3].ID}
	datos, err = CambiarCapasPDF(d, otras)
	d = releido(t, datos, err)
	if n := nombresDeCapas(d); n != "Mía- Rojo Verde Azul" {
		t.Fatalf("capas: %s", n)
	}
	for _, c := range []struct {
		campos map[string]string
		queda  string
	}{
		{map[string]string{"texto": "COPIA"}, "Mía- Rojo Verde Azul"},
		{map[string]string{"capa": "Nueva"}, "Nueva- Rojo Verde Azul"},
		{map[string]string{"capa": "Rojo"}, "Rojo Verde Azul"},
		{map[string]string{"capa": ""}, "Rojo Verde Azul"},
	} {
		s := cambiar(d, c.campos)
		if n := nombresDeCapas(s); n != c.queda {
			t.Errorf("%v: capas %s, quería %s", c.campos, n, c.queda)
		}
		if cual := s.CapasPuestas(); len(cual) != 1 {
			t.Errorf("%v: puestas %+v", c.campos, cual)
		} else if quiere, dicho := c.campos["capa"]; dicho && cual[0].Campos["capa"] != quiere {
			t.Errorf("%v: dice estar en %q", c.campos, cual[0].Campos["capa"])
		}
	}
	// Lo que dice el diálogo es lo que hay: el nombre puesto en el panel, y nada si se aplanó.
	datos, err = RenombrarCapaPDF(d, d.CapasDelDocumento()[0].ID, "Del panel")
	if c := releido(t, datos, err).CapasPuestas(); len(c) != 1 || c[0].Campos["capa"] != "Del panel" {
		t.Errorf("tras cambiarle el nombre: %+v", c)
	}
	datos, err = CambiarCapasPDF(d, append(slices.Clone(otras), d.CapasDelDocumento()[0].ID))
	datos, err = AplanarCapasPDF(releido(t, datos, err))
	if c := releido(t, datos, err).CapasPuestas(); len(c) != 1 || c[0].Campos["capa"] != "" {
		t.Errorf("aplanada: %+v", c)
	}
}

func TestLoQueNoValeComoCapa(t *testing.T) {
	t.Parallel()
	campos := map[string]string{"texto": "x", "capa": strings.Repeat("ñ", MaxLayerName+1)}
	if _, err := ApplyLayerOperation("marca-agua", hojaVacia(t, 0), campos, nil); err == nil {
		t.Error("admite un nombre larguísimo")
	} else if _, mala := errors.AsType[*InputError](err); !mala {
		t.Error(err)
	}
	campos["capa"] = strings.Repeat("ñ", MaxLayerName)
	if n := nombresDeCapas(conCapa(t, hojaVacia(t, 0), "marca-agua", campos)); n != campos["capa"] {
		t.Errorf("queda %q", n)
	}
	// PDF/A-1 no admite capas; de la 2 en adelante, con nombre en la configuración.
	for parte, quiere := range map[string]string{"1": "", "2": "2b"} {
		d := conCapa(t, pdfADePrueba(t, parte, "B", 3, false), "fondo", map[string]string{"opacidad": "100", "texto": "x", "capa": "Mía"})
		if got := d.DeclaraPDFA(); got != quiere {
			t.Errorf("PDF/A-%s: declara %q", parte, got)
		}
		def, _ := d.resolver(d.capas()["D"]).(pdfDict)
		if def["Name"] == nil {
			t.Error("la configuración no tiene nombre")
		}
		if bytes.Contains(d.buf, []byte("/PageElement")) == (len(d.capas()) == 0) {
			t.Error("sin su uso no se sabría quitar")
		}
	}
}
