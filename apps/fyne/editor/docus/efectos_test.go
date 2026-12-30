// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// TestEfectosDeTextoEnElFolio: una muestra pone lo suyo en la palabra del cursor en un solo paso, un
// efecto suelto cambia el que había y «Sin efectos» no deja rastro.
func TestEfectosDeTextoEnElFolio(t *testing.T) {
	const antes = `<p>uno <b>dos</b> tres</p>`
	f := folioCon(t, antes)
	f.anc, f.cur, f.conCursor = punto{0, 5}, punto{0, 5}, true
	f.Mandar(editor.EfectoTexto, "blue-shadow")
	con := f.Serializar()
	for _, x := range []string{"color: #2563EB;", "text-shadow: 2px 2px 0 #94A3B8;", "dos"} {
		if !strings.Contains(con, x) {
			t.Errorf("falta %q: %s", x, con)
		}
	}
	est := f.edicion(0).Formato(4, 7)
	if est.Sombra != (efectos.Sombra{X: 2, Y: 2, Color: "94A3B8"}) || est.Sombra.EsResplandor() {
		t.Errorf("la sombra leída es %+v", est.Sombra)
	}
	f.deshacer()
	if got := f.Serializar(); got != antes {
		t.Errorf("un paso de deshacer lo quita entero: %s", got)
	}
	f.Mandar(editor.EfectoTexto, "blue-shadow")
	f.Mandar(editor.EfectoTexto, "glow:#2563EB")
	if est := f.edicion(0).Formato(4, 7); !est.Sombra.EsResplandor() || est.Sombra.Color != "2563EB" {
		t.Errorf("el resplandor cambia la sombra que había: %+v", est.Sombra)
	}
	f.Mandar(editor.EfectoTexto, "inventado")
	f.Mandar(editor.EfectoTexto, "none")
	if got := f.Serializar(); got != antes {
		t.Errorf("«Sin efectos» deja rastro: %s", got)
	}
}

// TestQuitarElEfectoDeUnaPalabra: una letra blanca con contorno, sin él, no se queda en blanco.
func TestQuitarElEfectoDeUnaPalabra(t *testing.T) {
	f := folioCon(t, `<p><span style="color: #ffffff; -webkit-text-stroke: 2px #0a0a0a">uno dos</span></p>`)
	f.anc, f.cur, f.conCursor = punto{0, 4}, punto{0, 7}, true
	f.Mandar(editor.EfectoTexto, "none")
	uno, dos := f.edicion(0).Formato(0, 3), f.edicion(0).Formato(4, 7)
	if uno.Contorno != (efectos.Contorno{Px: 2, Color: "0A0A0A"}) || uno.Color != rico.Papel {
		t.Errorf("«uno» conserva lo suyo: %+v %v", uno.Contorno, uno.Color)
	}
	if dos.Contorno != (efectos.Contorno{}) || dos.Color != rico.Tinta {
		t.Errorf("«dos» queda en tinta y sin contorno: %+v %v\n%s", dos.Contorno, dos.Color, f.Serializar())
	}
}

// TestLasCapasDeUnEfecto: van DEBAJO de la letra, el contorno se separa la mitad de su grosor y lo
// que no lleva efectos no pinta ni una copia.
func TestLasCapasDeUnEfecto(t *testing.T) {
	test.NewTempApp(t)
	pintado := func(estilo string) (out []*canvas.Text) {
		for _, o := range PintarCaja(`<p><span style="`+estilo+`">Aro</span></p>`, Caja{Ancho: 200, Alto: 60, Escala: 1}, fyne.NewPos(0, 0)) {
			if x, ok := o.(*canvas.Text); ok {
				out = append(out, x)
			}
		}
		return out
	}
	if n := len(pintado("color:#2563EB")); n != 1 {
		t.Errorf("sin efectos sale una vez y salen %d", n)
	}
	con := pintado("color:#ffffff;-webkit-text-stroke:2px #dc2626;text-shadow:2px 2px 3px #94a3b8")
	if len(con) != 1+8+17 {
		t.Fatalf("una letra, ocho copias de contorno y diecisiete de sombra; salen %d", len(con))
	}
	letra := con[len(con)-1]
	if letra.Color != rico.Papel {
		t.Errorf("la letra va encima de todo: %v", letra.Color)
	}
	if borde := con[len(con)-9]; borde.Position().X-letra.Position().X != 1 {
		t.Errorf("el contorno de 2px asoma 1: %v contra %v", borde.Position(), letra.Position())
	}
}

// TestElPanelDeEfectos: marca la muestra puesta y la pone con su orden, sin cerrarse.
func TestElPanelDeEfectos(t *testing.T) {
	f := folioCon(t, `<p>uno</p>`)
	f.anc, f.cur, f.conCursor = punto{0, 0}, punto{0, 3}, true
	c := &editor.Contexto{Tipo: editor.Documento, Zoom: 100, Lienzo: f}
	o := cuerpoEfectos(c, f, nil)
	test.NewTempWindow(t, o)
	muestras := func() (out []*muestraDeEfecto) {
		for _, x := range test.LaidOutObjects(o) {
			if m, ok := x.(*muestraDeEfecto); ok {
				out = append(out, m)
			}
		}
		return out
	}
	ms := muestras()
	if len(ms) != len(efectos.Muestras)+len(efectos.Rayas) {
		t.Fatalf("salen %d muestras", len(ms))
	}
	if got := ms[5].Nombre; !strings.HasPrefix(got, "format.effect.outline, format.effect.shadow, ") {
		t.Errorf("la muestra se dice por lo que lleva: %q", got)
	}
	test.Tap(ms[5])
	if !strings.Contains(f.Serializar(), "-webkit-text-stroke: 2px #DC2626") {
		t.Errorf("la muestra no se pone: %s", f.Serializar())
	}
	if !muestras()[5].puesta {
		t.Error("la que está puesta se marca")
	}
	ondulada := func() *muestraDeEfecto { return muestras()[len(ms)-1] }
	test.Tap(ondulada())
	if !ondulada().puesta || ondulada().Nombre != "pdf.tool.squiggle" || !strings.Contains(f.Serializar(), "text-decoration-style: wavy") {
		t.Errorf("la raya ondulada no se pone: %s", f.Serializar())
	}
}

// TestLasRayasEnElFolio: la raya de un trozo se cambia sin tocar la de lo demás, el tachado doble se pone
// y se quita, y la brocha se los lleva.
func TestLasRayasEnElFolio(t *testing.T) {
	f := folioCon(t, `<p>uno <u>dos</u> tres</p>`)
	elegir := func(d, h int) { f.anc, f.cur, f.conCursor = punto{0, d}, punto{0, h}, true }
	pasos := []struct {
		orden         editor.Comando
		valor, quiero string
	}{
		{editor.EstiloSubrayado, "wavy", `<p>uno <u style="text-decoration-style: wavy;">do</u><u>s</u> tres</p>`},
		{editor.EstiloSubrayado, "color:#dc2626", `<p>uno <u style="text-decoration-style: wavy; text-decoration-color: #DC2626;">do</u><u>s</u> tres</p>`},
		{editor.EstiloSubrayado, "inventada", `<p>uno <u style="text-decoration-style: wavy; text-decoration-color: #DC2626;">do</u><u>s</u> tres</p>`},
		{editor.EstiloSubrayado, "color:", `<p>uno <u style="text-decoration-style: wavy;">do</u><u>s</u> tres</p>`},
		{editor.Subrayado, "", `<p>uno do<u>s</u> tres</p>`},
		{editor.TachadoDoble, "", `<p>uno <s style="text-decoration-style: double;">do</s><u>s</u> tres</p>`},
		{editor.TachadoDoble, "", `<p>uno do<u>s</u> tres</p>`},
		{editor.EstiloSubrayado, "thick", `<p>uno <u style="text-decoration-thickness: 0.15em;">do</u><u>s</u> tres</p>`},
	}
	for _, p := range pasos {
		elegir(4, 6)
		f.Mandar(p.orden, p.valor)
		if f.Serializar() != p.quiero {
			t.Fatalf("%s %s:\n sale %s\n quiero %s", p.orden, p.valor, f.Serializar(), p.quiero)
		}
	}
	f.alternarBrocha()
	elegir(0, 3)
	f.pintarBrocha()
	if got := f.edicion(0).Formato(0, 3); !got.Subrayado || got.Raya.Clase != efectos.RayaGruesa {
		t.Errorf("la brocha lleva la raya: %+v\n%s", got.Raya, f.Serializar())
	}
}

// TestElBordeDeUnTramo: el de un .docx o un .odt importado se pinta de una pieza alrededor de todo el
// tramo, y al escribir en él se queda.
func TestElBordeDeUnTramo(t *testing.T) {
	const html = `<p>uno <span style="border:2px solid #0000ff">dos <strong>y</strong> tres</span> fin</p>`
	f := folioCon(t, html)
	c := f.cajas[0]
	objs := rodearTramos(nil, c, c.lineas[0], 0, 0, 0, 1)
	if len(objs) != 1 {
		t.Fatalf("son %d recuadros y tiene que ser uno", len(objs))
	}
	r := objs[0].(*canvas.Rectangle)
	uno, fin := medidor.ancho("uno ", c.b.Tramos[0].Estilo), c.lineas[0].piezas[len(c.lineas[0].piezas)-1]
	if x, tope := r.Position().X, c.izq+c.lineas[0].x0; r.StrokeWidth != 2 || x < tope+uno-3 || x > tope+uno || x+r.Size().Width > tope+fin.x+fin.ancho {
		t.Errorf("grosor %v, de %v a %v", r.StrokeWidth, x, x+r.Size().Width)
	}
	if !f.Editable() || f.Serializar() != html {
		t.Errorf("no se conserva: %s", f.Serializar())
	}
	capturaFolio(t, f, "BORDE_TRAMO_PNG")
}

// TestComoSePintaCadaRaya: la doble son dos, la gruesa, una del doble de alto, y las que no son un
// rectángulo, una trama con huecos del color de la raya.
func TestComoSePintaCadaRaya(t *testing.T) {
	test.NewTempApp(t)
	pintado := func(estilo string) (planas []*canvas.Rectangle, tramas []*canvas.Raster) {
		for _, o := range PintarCaja(`<p><u style="`+estilo+`">Aro</u></p>`, Caja{Ancho: 200, Alto: 60, Escala: 2}, fyne.NewPos(0, 0)) {
			switch x := o.(type) {
			case *canvas.Rectangle:
				planas = append(planas, x)
			case *canvas.Raster:
				tramas = append(tramas, x)
			}
		}
		return planas, tramas
	}
	una, _ := pintado("")
	dos, _ := pintado("text-decoration-style: double")
	gruesa, _ := pintado("text-decoration-thickness: 3px; text-decoration-color: #DC2626")
	if len(una) != 1 || len(dos) != 2 || len(gruesa) != 1 || gruesa[0].Size().Height != 2*una[0].Size().Height {
		t.Fatalf("simple %d, doble %d, gruesa %d", len(una), len(dos), len(gruesa))
	}
	if c, _ := rico.ColorEscrito("#DC2626"); gruesa[0].FillColor != c {
		t.Errorf("la raya va de su color: %v", gruesa[0].FillColor)
	}
	for _, clase := range []string{"dotted", "dashed", "wavy"} {
		planas, tramas := pintado("text-decoration-style: " + clase)
		if len(planas) != 0 || len(tramas) != 1 {
			t.Fatalf("%s: %d y %d", clase, len(planas), len(tramas))
		}
		img := tramas[0].Generator(120, int(4*tramas[0].Size().Height))
		lleno, vacio := 0, 0
		for x := range 120 {
			for y := range img.Bounds().Dy() {
				if _, _, _, a := img.At(x, y).RGBA(); a == 0 {
					vacio++
				} else if a == 0xffff {
					lleno++
				}
			}
		}
		if lleno == 0 || vacio == 0 {
			t.Errorf("%s: %d puntos llenos y %d vacíos", clase, lleno, vacio)
		}
	}
}
