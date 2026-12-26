// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"reflect"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func hayZona(p *Pantalla, nombre string) bool {
	return slices.ContainsFunc(p.hojas, func(h *Hoja) bool {
		return slices.ContainsFunc(h.campos, func(z *campoHoja) bool { return z.x.Nombre == nombre })
	})
}

func tapasDe(p *Pantalla) (n int) {
	for _, h := range p.hojas {
		n += len(h.tapas)
	}
	return n
}

// Un botón oculta campos y otro los enseña: se ve al momento, se guarda como lo escrito y, ya
// guardado, no queda nada pendiente.
func TestUnBotonOcultaYEnsenaCampos(t *testing.T) {
	p, w, caja, listo := conHerramientaDeCampos(t)
	guardar := func(hacer func()) {
		t.Helper()
		antes := p.Contenido
		hacer()
		esperarQue(t, listo, "volver a leerlo", func() bool { return p.Contenido != antes || p.Error != "" })
		if p.Error != "" {
			t.Fatal(p.Error)
		}
		elegir(p, Mano)
		esperarQue(t, listo, "verse sus campos", func() bool { return hayZona(p, "borrar") && hayZona(p, "lomo") })
	}
	poner := func(d *dialogoCampo) { guardar(func() { p.cambiarCampos(d.cuales, loQueSeManda(t, d), nil) }) }

	d := dialogoDe(t, p, "borrar")
	elegirEn(t, d, "Al pulsarlo", "Mostrar u ocultar campos")
	if !d.a.botonAplicar.Inerte {
		t.Error("deja guardar un botón que no oculta ninguno")
	}
	marcar := func(lista int, nombre string) {
		t.Helper()
		var suyas []*casillaNativa
		todos(d.a.cuerpo, func(o fyne.CanvasObject) {
			if x, ok := o.(*casillaNativa); ok && x.rotulo == nombre {
				suyas = append(suyas, x)
			}
		})
		if len(suyas) != 2 {
			t.Fatalf("%q está en %d listas", nombre, len(suyas))
		}
		suyas[lista].AlCambiar(true)
	}
	marcar(0, "nombre")
	marcar(1, "nombre") // se quita de la otra
	marcar(1, "acepto")
	if a := d.accion(); len(a.Muestra) > 0 || !reflect.DeepEqual(a.Oculta, []string{"nombre", "acepto"}) || d.a.botonAplicar.Inerte {
		t.Fatalf("elegidos %+v", a)
	}
	poner(d)

	boton := zona(t, p, "borrar", 0)
	nombre, borde := zona(t, p, "nombre", 0), color.NRGBA{R: 102, G: 102, B: 102, A: 255}
	p.sinResaltar = true
	p.repintarCampos()
	p.asomar(boton)
	if tintaDe(w, nombre, borde) == 0 {
		t.Fatal("no se ve antes de ocultarlo")
	}
	w.Canvas().Focus(boton)
	boton.pulsar()
	if hayZona(p, "nombre") || hayZona(p, "acepto") || !hayZona(p, "nif") || tapasDe(p) != 3 {
		t.Errorf("tras ocultarlos quedan %d tapas; nombre: %v", tapasDe(p), hayZona(p, "nombre"))
	}
	tapa, blanco := p.hojas[0].tapas[0].Rectangle, color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if tintaDe(w, tapa, borde) != 0 || tintaDe(w, tapa, blanco) == 0 {
		t.Error("sigue viéndose, o no se ve el papel")
	}
	p.ponerPapel(papelNoche)
	if tintaDe(w, tapa, blanco) != 0 {
		t.Error("de noche la tapa sigue blanca")
	}
	p.ponerPapel(papelBlanco)
	if enFoco(p) != "borrar" || !p.HayRespuestas() || caja.guardados.Load() != 1 {
		t.Errorf("el foco va a %q, con cambios: %v", enFoco(p), p.HayRespuestas())
	}
	p.panel.respuestas().descartar()
	if p.HayRespuestas() || !hayZona(p, "nombre") || tapasDe(p) != 0 {
		t.Error("descartar no lo deja como estaba")
	}
	p.panel.respuestas().ocultar(nil, []string{"nombre"})
	p.panel.respuestas().ocultar([]string{"nombre"}, nil)
	if p.HayRespuestas() || !hayZona(p, "nombre") {
		t.Error("ocultarlo y volver a enseñarlo no lo deja como estaba")
	}
	zona(t, p, "borrar", 0).pulsar()
	guardar(func() { p.guardarRespuestas() })
	x := campoLeido(t, p, "nombre")
	if len(x.Sitios) != 0 || len(x.Ocultos) != 2 || p.HayRespuestas() || hayZona(p, "nombre") || tapasDe(p) != 0 {
		t.Fatalf("guardado queda %+v; con cambios: %v, %d tapas", x, p.HayRespuestas(), tapasDe(p))
	}

	// Y al revés: lo que enseña se dibuja aquí, y se puede rellenar, antes de guardarlo.
	p.panel.respuestas().ocultar([]string{"nombre", "acepto"}, nil)
	nombre = zona(t, p, "nombre", 1)
	if !nombre.nuevo || nombre.Disabled() || tapasDe(p) != 0 {
		t.Errorf("no se enseña: %+v", nombre)
	}
	p.asomar(nombre)
	nombre.r.poner(nombre.x, "WWWW")
	if tintaDe(w, nombre, color.NRGBA{R: 204, A: 255}) < 20 {
		t.Error("no se ve lo que tiene")
	}
	guardar(func() { p.guardarRespuestas() })
	if x := campoLeido(t, p, "nombre"); len(x.Sitios) != 2 || len(x.Ocultos) != 0 || x.Valor != "WWWW" || p.HayRespuestas() {
		t.Errorf("al volver a enseñarlo queda %+v", x)
	}

	p.panel.respuestas().ocultar(nil, []string{"acepto"})
	guardar(func() {
		p.guardarRespuestas()
		p.panel.respuestas().ocultar(nil, []string{"nif"})
	})
	if hayZona(p, "acepto") || hayZona(p, "nif") || !p.HayRespuestas() {
		t.Error("lo que se oculta mientras se guarda no sigue por guardar")
	}
}

// Lo que se oculta o se enseña mientras se guarda queda por guardar.
func TestOcultarMientrasSeGuarda(t *testing.T) {
	p, _, caja, listo := abrirElFormulario(t)
	antes := p.Contenido
	r := p.panel.respuestas()
	r.ocultar(nil, []string{"nombre", "nif"})
	p.atajos[fyne.KeyS]()
	r.ocultar([]string{"nombre"}, []string{"precio"})
	esperarQue(t, listo, "guardar y volver a leer", func() bool {
		return caja.guardados.Load() == 1 && p.Contenido != antes && !p.Trabajando
	})
	nuevas := p.panel.respuestas()
	if quiero := map[string]bool{"nombre": false, "precio": true}; !reflect.DeepEqual(nuevas.ocultos, quiero) {
		t.Errorf("queda por guardar %v", nuevas.ocultos)
	}
	// Un botón de antes que aún está a mano manda en lo de ahora.
	r.ocultar(nil, []string{"notas"})
	if !nuevas.ocultos["notas"] {
		t.Error("lo que se oculta desde lo de antes se pierde")
	}
}

// Lo que enseña un botón se ve entero aunque en ese campo no se pueda hacer nada.
func TestLoRecienEnsenadoSeDibuja(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	p.sinResaltar = true
	rotulo := "WWW"
	verde := color.NRGBA{G: 160, A: 255}
	sitio := func(y float64) []SitioDeCampo {
		return []SitioDeCampo{{Rect: Rect{300, y, 380, y + 20}, Orden: int(900 + y), Color: "#00a000", Tamano: 12, Valor: "si", Marcado: true, Rotulo: &rotulo}}
	}
	for i, x := range []Campo{
		{Tipo: "boton"},
		{Tipo: "texto", SoloLectura: true, Valor: "WWW"},
		{Tipo: "casilla", Valor: "si"},
	} {
		x.Nombre, x.Ocultos = "nuevo", sitio(float64(100+30*i))
		p.Contenido.Campos = append(p.Contenido.Campos, x)
		p.panel.rell = nuevoRelleno(p.Contenido.Campos)
		p.rehacerCampos()
		if hayZona(p, "nuevo") {
			t.Fatalf("%s: se ve sin que nadie lo enseñe", x.Tipo)
		}
		p.panel.rell.alOcultar = p.rehacerCampos
		p.panel.rell.ocultar([]string{"nuevo"}, nil)
		z := zona(t, p, "nuevo", 0)
		p.asomar(z)
		if n := tintaDe(w, z, verde); n < 10 {
			t.Errorf("%s: %d píxeles de su color", x.Tipo, n)
		}
		if z.Disabled() != (x.Tipo != "casilla") {
			t.Errorf("%s: apagado %v", x.Tipo, z.Disabled())
		}
		p.Contenido.Campos = p.Contenido.Campos[:len(p.Contenido.Campos)-1]
	}
}

func TestLasAccionesConNombreDeUnBoton(t *testing.T) {
	p, _, _, _ := abrirElFormulario(t)
	for _, c := range []struct {
		hace string
		en   int
	}{{"siguiente", 2}, {"anterior", 1}, {"ultima", p.Contenido.Total}, {"primera", 1}} {
		p.hacerAccion(Campo{Tipo: "boton"}, motor.AccionDeBoton{Hace: c.hace})
		if p.PaginaActual != c.en {
			t.Errorf("%s va a la %d, no a la %d", c.hace, p.PaginaActual, c.en)
		}
	}
	claves := make([]string, 0, len(accionesDeBoton))
	for _, a := range accionesDeBoton {
		claves = append(claves, a.valor)
	}
	if quiero := []string{"", "restablecer", "pagina", "web", "ocultar", "imagen", "siguiente", "anterior", "primera", "ultima", "imprimir", "otra"}; !slices.Equal(claves, quiero) {
		t.Errorf("se ofrecen %q", claves)
	}
	oculta := &motor.AccionDeBoton{Hace: "otra", Oculta: []string{"nif"}}
	if !seOfrece(Campo{Tipo: "boton"}, SitioDeCampo{Accion: oculta}) {
		t.Error("no se ofrece uno que además de otra cosa oculta un campo")
	}
	x := Campo{Tipo: "boton", Restablece: &Restablecimiento{}}
	test.Tap(zona(t, p, "borrar", 0))
	p.panel.respuestas().descartar()
	p.hacerAccion(x, *oculta)
	if r := p.panel.respuestas(); !r.ocultos["nif"] || len(r.cambios()) == 0 {
		t.Errorf("de las dos cosas hace %v y %v", r.ocultos, r.cambios())
	}
}
