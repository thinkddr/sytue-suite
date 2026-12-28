// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// marcados son los trozos de la fila con el fondo de lo buscado.
func marcados(t *testing.T, f *FilaContacto) []string {
	t.Helper()
	var out []string
	var textos []*canvas.Text
	objs := test.WidgetRenderer(f).Objects()
	for _, o := range objs {
		if x, es := o.(*canvas.Text); es && x.Visible() {
			textos = append(textos, x)
		}
	}
	for i, o := range objs {
		m, es := o.(*canvas.Rectangle)
		if !es || m.FillColor != colorResalte(tema.Claro) {
			continue
		}
		for _, x := range textos {
			// La línea en la que cae, y las letras que cubre.
			if c := m.Position().Y + m.Size().Height/2; c < x.Position().Y || c > x.Position().Y+x.MinSize().Height {
				continue
			}
			e, p := tema.TextoBase, ui.Medio
			if x.TextSize != e.Tam {
				e, p = tema.TextoSM, ui.Normal
			}
			letras := []rune(x.Text)
			for a := range letras {
				for b := a + 1; b <= len(letras); b++ {
					ini, fin := x.Position().X+ui.Medir(string(letras[:a]), e, p).Width, m.Position().X+m.Size().Width
					if cerca(ini, m.Position().X) && cerca(ini+ui.Medir(string(letras[a:b]), e, p).Width, fin) {
						out = append(out, string(letras[a:b]))
					}
				}
			}
		}
		if i > 4 {
			t.Errorf("el fondo de lo buscado va en el puesto %d, encima del texto", i)
		}
	}
	return out
}

func cerca(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }

// TestLaListaMarcaLoBuscado: donde sale lo escrito en el buscador —en el nombre o en el
// correo, sin mirar tildes— lleva el fondo de `Resaltado`. Los operadores acotan y no se
// marcan, y una fila reciclada no arrastra las marcas de la de antes.
//
// VISTO EN ROJO (2026-12-27): la lista se quedaba sin decir por qué salía cada uno.
func TestLaListaMarcaLoBuscado(t *testing.T) {
	test.NewTempApp(t)
	p := pantallaDeMuestra(t)
	f := NuevaFilaContacto()
	f.Resize(fyne.NewSize(anchoPanel-1, altoFila))
	hector := p.Contactos[1]
	for q, quiero := range map[string]string{
		"hector":                   "Héctor hector",
		"feijoo":                   "Feijóo",
		"lamas -has:phone org:sol": "Lamas lamas",
		"has:email":                "",
		`org:"sol lamas norte"`:    "",
		"":                         "",
	} {
		p.Busqueda = q
		p.rellenarFila(f, hector)
		got := marcados(t, f)
		if junto := strings.Join(got, " "); junto != quiero {
			t.Errorf("buscando %q se marca %q y quiero %q", q, junto, quiero)
		}
	}
	p.Busqueda = "hector"
	p.rellenarFila(f, hector)
	p.ponerCabecera(f, "H")
	if got := marcados(t, f); len(got) > 0 {
		t.Errorf("la cabecera de la letra hereda las marcas %q", got)
	}
	// Lo que se queda tras los puntos suspensivos no se ve, y su fondo tampoco.
	p.Busqueda = "aldebaran"
	largo := api.Contact{ID: "x", FormattedName: "María de los Desamparados Fernández de Aldebarán"}
	p.rellenarFila(f, largo)
	if got := marcados(t, f); len(got) > 0 {
		t.Errorf("se marca %q donde ya no hay texto", got)
	}
}

// TestElContactoCortadoSeLeeAlPasar: un nombre o un correo que no cabe sale entero al
// dejar el ratón encima, y se quita al salir, al abrirlo o si la rueda pone otro ahí. El
// que ya se lee, y con el dedo, nada.
//
// VISTO EN ROJO (2026-12-27): había que abrir la ficha para leerlo.
func TestElContactoCortadoSeLeeAlPasar(t *testing.T) {
	test.NewTempApp(t)
	p := pantallaDeMuestra(t)
	f := NuevaFilaContacto()
	w := test.NewWindow(f)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(anchoPanel-1, altoFila))
	largo := api.Contact{
		ID: "x", FormattedName: "María de los Desamparados Fernández de Aldebarán",
		Emails: []api.ContactEmail{{Email: "maria@ejemplo.test"}},
	}
	encima := func() bool {
		f.MouseOut()
		f.pista.Abrir() // con otra recién cerrada sale al instante, sin esperar los 300 ms
		f.pista.Cerrar()
		f.MouseIn(&desktop.MouseEvent{})
		return f.pista.Abierta()
	}
	p.rellenarFila(f, p.Contactos[1])
	if encima() {
		t.Error("un nombre que ya se lee entero no necesita pista")
	}
	p.rellenarFila(f, largo)
	if !encima() || f.pista.Rotulo != largo.FormattedName+" — maria@ejemplo.test" {
		t.Errorf("al pasar por un nombre cortado (%v, a %v) dice %q", f.cortado, f.Size(), f.pista.Rotulo)
	}
	p.rellenarFila(f, p.Contactos[0])
	if f.pista.Abierta() {
		t.Error("la pista se queda sobre otro contacto al rodar la lista")
	}
	p.rellenarFila(f, largo)
	encima()
	f.Tapped(&fyne.PointEvent{Position: fyne.NewPos(120, 20)})
	if f.pista.Abierta() {
		t.Error("la pista sigue ahí tras abrir la ficha")
	}
	restaurar := ui.TactilDePrueba(true)
	defer restaurar()
	if encima() {
		t.Error("con el dedo no hay nada que pasar por encima")
	}
}

// TestLosBotonesDeIconoDicenQueSon: los de la etiqueta y la libreta, el «…» de la lista y
// el de la ficha llevan su nombre al pasar, y «Copiar» dice qué copia (`title`).
//
// VISTO EN ROJO (2026-12-27): eran un dibujo sin nombre para quien no usa lector.
func TestLosBotonesDeIconoDicenQueSon(t *testing.T) {
	test.NewTempApp(t)
	p := pantallaDeMuestra(t)
	p.EtiquetaActiva, p.AlDestacar = "g1", func(api.Contact) {}
	hay := func(o fyne.CanvasObject, rotulo string) bool {
		esta := false
		recorrer(o, func(x fyne.CanvasObject) {
			if y, es := x.(*ui.Pista); es && y.Rotulo == rotulo {
				esta = true
			}
		})
		return esta
	}
	lista := p.lista()
	for _, clave := range []string{"label.actions", "book.actions"} {
		if !hay(lista, p.t(clave, nil)) {
			t.Errorf("la cabecera de la lista no dice %q al pasar", p.t(clave, nil))
		}
	}
	if !hay(p.botonMasLista(), p.t("list.moreActions", nil)) {
		t.Error("el «…» de la lista no dice qué es")
	}
	p.ImportOcupado, p.Importando = true, "Importando 3 de 20"
	if hay(p.botonMasLista(), p.t("list.moreActions", nil)) {
		t.Error("importando, el botón ya se lee: la pista sobra")
	}
	c := p.Contactos[0]
	p.Seleccionado = &c
	ficha := p.ficha()
	for _, rotulo := range []string{p.t("detail.moreActions", nil), p.t("detail.copyEmail", nil)} {
		if !hay(ficha, rotulo) {
			t.Errorf("la ficha no dice %q al pasar", rotulo)
		}
	}
	c.Emails, c.Phones = nil, []api.ContactPhone{{Phone: "600 11 22 33"}}
	if quiero := p.t("detail.copyValue", i18n.Vars{"value": "600 11 22 33"}); !hay(p.barraAccionesRapidas(c, tema.Claro), quiero) {
		t.Errorf("sin correo, «Copiar» no dice %q", quiero)
	}
}

// TestDestacadosCuentaLaLibretaEntera: el número del menú es el de los que salen al
// pulsarlo, no el de los que deja el buscador.
//
// VISTO EN ROJO (2026-12-27): al escribir en el buscador el número bajaba con la lista.
func TestDestacadosCuentaLaLibretaEntera(t *testing.T) {
	a := appDePrueba(t, &servicioFalso{
		contactos: []api.Contact{persona("ana", "Ana"), persona("luis", "Luis")}, favoritos: []string{"u-ana", "u-luis"},
	})
	a.Cargar()
	a.Pantalla.AlBuscar("ana")
	if n := len(a.Pantalla.Contactos); n != 1 {
		t.Fatalf("buscando «ana» quedan %d", n)
	}
	if n := a.Pantalla.contarDestacados(); n != 2 {
		t.Errorf("«Destacados» cuenta %d y hay 2", n)
	}
}
