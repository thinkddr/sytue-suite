// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// contratoLargo son las páginas de uno con texto que no se repite de una a otra.
func contratoLargo(n int, cambia func(pagina int, texto string) string) []byte {
	paginas := make([]string, n)
	for i := range paginas {
		var b strings.Builder
		for r := range 12 {
			fmt.Fprintf(&b, "Punto %d de la parte %d con lo suyo %d\n", r+1, i+1, (i+1)*100+r)
		}
		paginas[i] = b.String()
		if cambia != nil {
			paginas[i] = cambia(i+1, paginas[i])
		}
	}
	return hojas(paginas...)
}

// variosCambios es una vista con cambios en las páginas 1, 5 y 9 de diez.
func variosCambios(t *testing.T) (*vistaComparada, *driveDePrueba, fyne.Window) {
	t.Helper()
	return dosPuestos(t, contratoLargo(10, nil), contratoLargo(10, func(p int, s string) string {
		if p%4 != 1 {
			return s
		}
		return strings.Replace(s, fmt.Sprintf("con lo suyo %d", p*100+6), "con lo NUEVO "+fmt.Sprint(p), 1)
	}))
}

// conResultado es la vista de dos iguales con eso puesto como lo que ha dicho el motor.
func conResultado(t *testing.T, p *Pantalla, paginas int, r motor.ComparacionLado) *vistaComparada {
	t.Helper()
	if r.Filas == nil {
		for i := range paginas {
			r.Filas = append(r.Filas, motor.FilaComparada{A: i + 1, B: i + 1})
		}
	}
	x := &comparador{abierto: p.doc}
	x.turno.ruta = "/Nóminas/Otro.pdf"
	fyne.DoAndWait(func() {
		doc, _ := p.doc.paraElMotor()
		x.otro = doc
		otro := *p.Contenido
		p.ponerComparada(nuevaVistaComparada(p, x, &otro, r))
	})
	quieta(t, p.comparada)
	return p.comparada
}

func deTexto(antes, ahora string, a, b motor.SitioDelCambio) motor.CambioComparado {
	return motor.CambioComparado{Tipo: "texto", Hace: seCambia, A: alLadoDe(antes, a), B: alLadoDe(ahora, b)}
}

// loQueSeLee es todo el texto que hay a la vista, y los nombres para quien no la ve.
func loQueSeLee(v *vistaComparada) string {
	var out []string
	todos(v.raiz, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Parrafo:
			out = append(out, x.Texto)
		case *ui.Rotulo:
			out = append(out, x.Texto)
		case *Accion:
			out = append(out, x.Texto, x.Nombre)
		case *filaDeCambio:
			for _, l := range x.letras {
				out = append(out, l.texto)
			}
			out = append(out, x.AccessibilityLabel())
		case *marcaComparada:
			out = append(out, x.AccessibilityLabel())
		}
	})
	return strings.Join(out, "\n")
}

func filasPuestas(v *vistaComparada) (out []int) {
	for i := range v.paginas.filas {
		out = append(out, i)
	}
	slices.Sort(out)
	return out
}

func teclea(p *Pantalla, k fyne.KeyName) { fyne.DoAndWait(func() { p.Tecla(&fyne.KeyEvent{Name: k}) }) }

// elegidaSeVe dice si lo que está marcado como elegido se ve en la ventana.
func elegidaSeVe(v *vistaComparada) bool { return v.paginas.elegidaALaVista() != nil }

func conMayusculas(t *testing.T, si *bool) {
	t.Helper()
	antes := mayusculas
	mayusculas = func() bool { return *si }
	t.Cleanup(func() { mayusculas = antes })
}

// ---- Las páginas ----

func TestDeDosDeCienPaginasSoloSeDibujanLasQueSeVen(t *testing.T) {
	v, _, _ := dosPuestos(t, contratoLargo(100, nil), contratoLargo(100, nil))
	g := v.paginas
	if got := filasPuestas(v); len(got) > 4 || got[0] != 0 {
		t.Errorf("hay %v", got)
	}
	fyne.DoAndWait(func() { g.irA(fyne.NewPos(0, g.medidas.cimas[70])) })
	quieta(t, v)
	got := filasPuestas(v)
	if len(got) > 5 || !slices.Contains(got, 70) || slices.Contains(got, 0) {
		t.Errorf("en la 71 hay %v", got)
	}
	for i, d := range g.dibujos {
		if len(d.hechos) != len(got) || d.hechos[71] == nil || d.hechos[71].img == nil {
			t.Errorf("del %d guarda %d dibujos", i, len(d.hechos))
		}
	}
	// Las dos de una fila están a la misma altura, y sus dibujos son de su documento.
	par := g.filas[70]
	if len(par) != 2 || par[0].recorte.Position().Y != par[1].recorte.Position().Y || par[0].hoja.imagen == nil || par[0].hoja.imagen == par[1].hoja.imagen {
		t.Error("no van a la par")
	}
}

func TestUnaPaginaDeMasDejaUnHuecoQueLoDice(t *testing.T) {
	v, _, _ := dosPuestos(t, contratoLargo(3, nil), conUnaEnMedio(3))
	if got := parejasDe(v.k.Filas); got != "1-1 0-2 2-3 3-4" {
		t.Fatalf("filas %q", got)
	}
	if got := enFrases(v); !slices.Equal(got, []string{"Página añadida"}) {
		t.Errorf("cambia %q", got)
	}
	fila := v.paginas.filas[1]
	if fila[0].hoja != nil || fila[0].dice.Texto != "No está en este documento" || fila[1].hoja == nil {
		t.Error("no hay hueco, o no lo dice")
	}
	lee := loQueSeLee(v)
	for _, x := range []string{"Página 3", "Página añadida", "Cambio 1 de 1", "Página añadida. Página 2"} {
		if !strings.Contains(lee, x) {
			t.Errorf("no se lee %q", x)
		}
	}
	// Está elegida y no tiene marcas: se va a ella.
	if y := v.paginas.desplazar.Offset.Y; y != v.paginas.medidas.cimas[1] {
		t.Errorf("está en %g; la página empieza en %g", y, v.paginas.medidas.cimas[1])
	}
	fyne.DoAndWait(v.intercambiar)
	if got := enFrases(v); !slices.Equal(got, []string{"Página quitada"}) || v.paginas.filas[1][1].hoja != nil {
		t.Errorf("al revés, %q", got)
	}
}

// conUnaEnMedio es contratoLargo con una en blanco detrás de la primera.
func conUnaEnMedio(n int) []byte {
	var out []string
	contratoLargo(n, func(p int, s string) string {
		out = append(out, s)
		if p == 1 {
			out = append(out, "")
		}
		return s
	})
	return hojas(out...)
}

func TestLasMarcasSeDistinguenSinElColor(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, contratoLargo(1, nil))
	r := motor.ComparacionLado{Cambios: []motor.CambioComparado{
		deTexto("a", "b", enSitio(1), enSitio(1)),
		{Tipo: "texto", Hace: seQuita, A: alLadoDe("c", enSitio(1, [4]float64{10, 600, 60, 612})), B: alLadoDe("", enSitio(1, [4]float64{30, 600, 30, 612}))},
		{Tipo: "imagen", Hace: seQuita, A: alLadoDe("", enSitio(1, [4]float64{10, 500, 60, 560}))},
		{Tipo: "texto", Hace: seMueve, A: alLadoDe("d", enSitio(1, [4]float64{10, 400, 60, 412})), B: alLadoDe("d", enSitio(1, [4]float64{10, 300, 60, 312}))},
	}}
	v := conResultado(t, p, 1, r)
	izq, der := v.paginas.filas[0][0], v.paginas.filas[0][1]
	if len(izq.marcas) != 4 || len(der.marcas) != 3 {
		t.Fatalf("hay %d y %d marcas", len(izq.marcas), len(der.marcas))
	}
	pinta := func(m *marcaComparada) *marcaRenderer { return test.WidgetRenderer(m).(*marcaRenderer) }
	// De texto, una raya: debajo, o por en medio si se quita. Lo demás, un recuadro, cruzado si se quita.
	escala := v.paginas.medidas.escalas[0]
	if r := pinta(izq.marcas[0]); len(r.lados) != 1 || r.lados[0].Position().Y != izq.marcas[0].Size().Height || r.cruza != nil {
		t.Error("lo cambiado no va subrayado")
	}
	if r := pinta(izq.marcas[1]); r.lados[0].Position().Y != izq.marcas[1].Size().Height/2-1 {
		t.Error("lo quitado no va tachado")
	}
	if r := pinta(izq.marcas[2]); len(r.lados) != 4 || r.cruza == nil {
		t.Error("la imagen quitada no va cruzada")
	}
	// Donde un lado no dice nada, una raya que se puede atinar.
	raya := der.marcas[1]
	if !raya.raya() || raya.Size().Width < 10 || len(pinta(raya).lados) != 0 {
		t.Errorf("la raya mide %v", raya.Size())
	}
	if m := izq.marcas[0]; math.Abs(float64(m.Position().X-10*escala)) > 0.01 || math.Abs(float64(m.Size().Width-50*escala)) > 0.01 ||
		math.Abs(float64(m.Position().Y-float32(p.Contenido.Paginas[0].Alto-712)*escala)) > 0.01 {
		t.Errorf("está en %v y mide %v", m.Position(), m.Size())
	}
	// La raya: seguida, a trazos y de puntos.
	continua := func(hace string) (llenos int) {
		img := trazoDeMarca(pinta(izq.marcas[0]).aro.StrokeColor.(color.NRGBA), hace).Generator(40, 2)
		for x := range 40 {
			if _, _, _, a := img.At(x, 0).RGBA(); a > 0 {
				llenos++
			}
		}
		return llenos
	}
	if a, b, c := continua(seAnade), continua(seCambia), continua(seMueve); a != 40 || b != 24 || c != 20 {
		t.Errorf("de 40 píxeles pinta %d, %d y %d", a, b, c)
	}
	// Solo la elegida lleva marco, y va encima de las otras.
	if !izq.marcas[0].elegida || pinta(izq.marcas[0]).aro.Hidden || !pinta(izq.marcas[1]).aro.Hidden {
		t.Error("no se ve cuál es la elegida")
	}
	if objs := izq.dentro.Objects; objs[len(objs)-2] != fyne.CanvasObject(izq.marcas[0]) {
		t.Error("otra tapa a la elegida")
	}
	fyne.DoAndWait(func() { der.marcas[2].Tapped(nil) })
	if v.actual != 3 || pinta(izq.marcas[3]).aro.Hidden || !pinta(izq.marcas[0]).aro.Hidden {
		t.Error("pulsar en la página no elige")
	}
}

func TestLoQueNoSeDibujaSeDiceYSeReintenta(t *testing.T) {
	for _, l := range losDosLados {
		t.Run([]string{"alReves", "comoEstan"}[l], func(t *testing.T) { seReintenta(t, l) })
	}
}

// seReintenta lo mira en el otro documento, que está en ese lado.
func seReintenta(t *testing.T, l ladoComparado) {
	v, _, _ := dosPuestos(t, contratoLargo(1, nil), contratoLargo(1, nil))
	if l == elPrimero {
		fyne.DoAndWait(v.intercambiar)
		quieta(t, v)
	}
	d := v.paginas.dibujos[1]
	var veces atomic.Int32
	bien := d.pedir
	d.pedir = func(ctx context.Context, desde, hasta int, escala float64) (map[int]image.Image, error) {
		if veces.Add(1) == 1 {
			return nil, errors.New("no hay red")
		}
		return bien(ctx, desde, hasta, escala)
	}
	fyne.DoAndWait(func() { clear(d.hechos); v.paginas.repintar(); v.paginas.dibujar(); v.paginas.dibujar() })
	quieta(t, v)
	c := v.paginas.filas[0][l]
	if c.otraVez.Hidden || c.hoja.imagen != nil || veces.Load() != 1 {
		t.Fatalf("no lo dice, o lo pide sin fin: %d veces", veces.Load())
	}
	fyne.DoAndWait(c.otraVez.AlPulsar)
	quieta(t, v)
	if !c.otraVez.Hidden || c.hoja.imagen == nil {
		t.Error("al reintentar no sale")
	}
	// A otro tamaño, mientras llega se ve el que había; y si no llega, también.
	d.pedir = func(context.Context, int, int, float64) (map[int]image.Image, error) {
		return nil, errors.New("no hay red")
	}
	fyne.DoAndWait(func() { v.aumentar(true) })
	quieta(t, v)
	if c := v.paginas.filas[0][l]; c.hoja.imagen == nil || !c.otraVez.Hidden {
		t.Error("al ampliar se queda en blanco")
	}
}

// ---- Ir de uno a otro ----

func TestDeUnCambioAOtroConLosBotonesYConF3(t *testing.T) {
	v, _, _ := variosCambios(t)
	p := v.p
	if len(v.k.cambios) != 3 || v.actual != 0 || !elegidaSeVe(v) || v.cuenta.Texto != "Cambio 1 de 3" {
		t.Fatalf("empieza en %d de %d: %q", v.actual, len(v.k.cambios), v.cuenta.Texto)
	}
	fyne.DoAndWait(func() { v.siguiente.AlPulsar() })
	if v.actual != 1 || !elegidaSeVe(v) || v.cuenta.Texto != "Cambio 2 de 3" {
		t.Errorf("Siguiente: %d, %q", v.actual, v.cuenta.Texto)
	}
	con := false
	conMayusculas(t, &con)
	teclea(p, fyne.KeyF3)
	teclea(p, fyne.KeyF3)
	if v.actual != 0 || !elegidaSeVe(v) {
		t.Errorf("F3 no da la vuelta: %d", v.actual)
	}
	con = true
	teclea(p, fyne.KeyF3)
	if v.actual != 2 || !elegidaSeVe(v) {
		t.Errorf("con Mayúsculas no va atrás: %d", v.actual)
	}
	fyne.DoAndWait(func() { v.anterior.AlPulsar() })
	if v.actual != 1 {
		t.Errorf("Anterior: %d", v.actual)
	}
	// Los dos se mueven juntos, y si ya se ve no se mueve nada.
	antes := v.paginas.desplazar.Offset
	fyne.DoAndWait(func() { v.ir(1, nil) })
	if v.paginas.desplazar.Offset != antes {
		t.Error("se mueve aunque ya se ve")
	}
	if !strings.Contains(v.lista.AccessibilityLabel(), "Cambio 2 de 3. Cambiado: ") {
		t.Errorf("la lista dice %q", v.lista.AccessibilityLabel())
	}
}

func TestLaListaSeRecorreConLasFlechas(t *testing.T) {
	v, _, w := variosCambios(t)
	l, c := v.lista, w.Canvas()
	paradas := 0
	todos(v.raiz, func(o fyne.CanvasObject) {
		if _, ok := o.(fyne.Focusable); ok {
			if _, suya := o.(*filaDeCambio); suya {
				t.Error("cada fila es una parada del tabulador")
			}
			if o == fyne.CanvasObject(l) {
				paradas++
			}
		}
	})
	if paradas != 1 {
		t.Fatalf("la lista es %d paradas", paradas)
	}
	fyne.DoAndWait(func() { c.Focus(l) })
	pulsa := func(k fyne.KeyName) { fyne.DoAndWait(func() { c.Focused().TypedKey(&fyne.KeyEvent{Name: k}) }) }
	for _, x := range []struct {
		tecla  fyne.KeyName
		quiero int
	}{{fyne.KeyDown, 1}, {fyne.KeyEnd, 2}, {fyne.KeyDown, 2}, {fyne.KeyUp, 1}, {fyne.KeyHome, 0}, {fyne.KeyUp, 0}} {
		pulsa(x.tecla)
		if v.actual != x.quiero || !elegidaSeVe(v) || c.Focused() != fyne.Focusable(l) {
			t.Errorf("%s: %d; quiero %d", x.tecla, v.actual, x.quiero)
		}
	}
	if r := test.WidgetRenderer(l.filas[0]).(*filaDeCambioRenderer); r.aro.Objetos()[0].Visible() != true || r.fondo.Hidden {
		t.Error("con el foco no se ve dónde se está")
	}
	fyne.DoAndWait(func() { l.filas[1].Tapped(nil) })
	if v.actual != 1 || !elegidaSeVe(v) {
		t.Error("pulsar en la lista no lleva")
	}
	// Las teclas que no gasta son de la vista.
	pulsa(fyne.KeyEscape)
	if v.p.comparada != nil {
		t.Error("Escape con la lista enfocada no cierra")
	}
}

func TestLoMovidoTieneAntesYAhora(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, contratoLargo(9, nil))
	movido := motor.CambioComparado{Tipo: "texto", Hace: seMueve, A: alLadoDe("x", enSitio(2)), B: alLadoDe("x", enSitio(8))}
	v := conResultado(t, p, 9, motor.ComparacionLado{Cambios: []motor.CambioComparado{movido, deTexto("a", "b", enSitio(1), enSitio(1))}})
	antes, ahora := deVista(v, "Antes: página 2"), deVista(v, "Ahora: página 8")
	if antes == nil || ahora == nil {
		t.Fatal("no se puede ir a donde estaba")
	}
	if got := v.paginas.medidas.puntoEn(v.paginas.desplazar.Offset.Y + 300).fila; got != 7 {
		t.Errorf("se empieza en la fila %d; lo de ahora está en la 7", got)
	}
	fyne.DoAndWait(antes.AlPulsar)
	if got := v.paginas.medidas.puntoEn(v.paginas.desplazar.Offset.Y + 300).fila; got != 1 {
		t.Errorf("Antes lleva a la fila %d", got)
	}
	fyne.DoAndWait(func() { v.mover(1) })
	if deVista(v, "Antes: página 2") != nil {
		t.Error("el que no se mira tiene botones")
	}
}

func TestConMilesDeCambiosSoloExistenLosQueSeVen(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, contratoLargo(2, nil))
	r := motor.ComparacionLado{HayMas: true}
	for i := range 2000 {
		r.Cambios = append(r.Cambios, deTexto(fmt.Sprintf("uno %d", i), "dos", enSitio(1), enSitio(1)))
	}
	v := conResultado(t, p, 2, r)
	if n := len(v.lista.filas); n == 0 || n > 40 {
		t.Errorf("hay %d filas", n)
	}
	fyne.DoAndWait(func() { v.mover(-1) })
	if v.actual != 1999 || v.lista.filas[1999] == nil || v.lista.filas[0] != nil {
		t.Error("no llega al último")
	}
	if y, alto := v.lista.filas[1999].Position().Y-v.lista.desplazar.Offset.Y, v.lista.desplazar.Size().Height; y < 0 || y+v.lista.filas[1999].Size().Height > alto {
		t.Errorf("el que se mira está en %g de %g", y, alto)
	}
}

// Una página dañada puede faltar en la lista de su documento.
func TestUnaPaginaQueFaltaEnLaListaNoLoTira(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, contratoLargo(1, nil))
	v := conResultado(t, p, 2, motor.ComparacionLado{Cambios: []motor.CambioComparado{deTexto("a", "b", enSitio(1), enSitio(1))}})
	if x := v.pagina(elPrimero, 2); x.Numero != 2 || len(v.paginas.filas[1]) != 2 {
		t.Errorf("la que falta es %+v", x)
	}
	quieta(t, v)
}

func TestLoMovidoSeDiceUnaVez(t *testing.T) {
	t.Parallel()
	x := cambioVisto{CambioComparado: motor.CambioComparado{Tipo: "texto", Hace: seMueve, A: alLadoDe("igual"), B: alLadoDe("igual")}}
	if out := x.tramos(nil); len(out) != 1 || out[0].token != "info-text" || out[0].tachado {
		t.Errorf("dice %+v", out)
	}
}

func TestLasLetrasDeLaListaSeRepartenYSeCortan(t *testing.T) {
	var m medidorDeLetras
	largo := strings.Repeat("palabra ", 60)
	puestas, lineas := m.repartir([]trozoDicho{{texto: "Importe:", fuerte: true}, {texto: largo, tachado: true}}, 300, 3)
	if lineas != 3 || !strings.HasSuffix(puestas[len(puestas)-1].texto, "…") || puestas[0].texto != "Importe:" || puestas[1].linea != 0 {
		t.Errorf("%d líneas, %+v", lineas, puestas)
	}
	for _, x := range puestas {
		if fin := x.x + m.ancho(x.texto, x.fuerte); fin > 300 {
			t.Errorf("%q llega a %g", x.texto, fin)
		}
	}
	if _, todas := m.repartir([]trozoDicho{{texto: largo}}, 300, 0); todas < 6 {
		t.Errorf("entero son %d líneas", todas)
	}
	// La que no cabe en una línea se parte, y no se pierde nada.
	sinEspacios := strings.Repeat("https://", 30)
	puestas, _ = m.repartir([]trozoDicho{{texto: sinEspacios}}, 200, 0)
	var junto strings.Builder
	for _, x := range puestas {
		junto.WriteString(x.texto)
	}
	if junto.String() != sinEspacios || len(puestas) < 3 {
		t.Errorf("en %d trozos: %q", len(puestas), junto.String())
	}
}

// ---- Qué se ve ----

func TestLosFiltrosQuitanDeLaListaDeLaPaginaYDeLaCuenta(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, contratoLargo(1, nil))
	imagen := motor.CambioComparado{Tipo: "imagen", Hace: seAnade, B: alLadoDe("", enSitio(1))}
	v := conResultado(t, p, 1, motor.ComparacionLado{Cambios: []motor.CambioComparado{
		deTexto("a", "b", enSitio(1), enSitio(1)), imagen, deTexto("c", "d", enSitio(1), enSitio(1)),
	}})
	filtro := func(rotulo string) *Accion {
		t.Helper()
		x := deVista(v, rotulo)
		if x == nil {
			t.Fatalf("no está el filtro %q", rotulo)
		}
		return x
	}
	if n := filtro("Texto 2").Nombre; !strings.Contains(n, "Texto. ") || !strings.Contains(n, "2 de 2") {
		t.Errorf("se llama %q", n)
	}
	fyne.DoAndWait(filtro("Texto 2").AlPulsar)
	if v.actual != 1 || v.cuenta.Texto != "Cambio 1 de 1" || len(v.lista.cuales) != 1 || len(v.paginas.filas[0][0].marcas) != 0 || len(v.paginas.filas[0][1].marcas) != 1 {
		t.Errorf("sin texto: en el %d, %q, %d en la lista", v.actual, v.cuenta.Texto, len(v.lista.cuales))
	}
	if x := filtro("Texto 2"); !x.Tachado || !strings.Contains(x.Nombre, "0 de 2") {
		t.Errorf("no se ve que está quitado: %q", x.Nombre)
	}
	fyne.DoAndWait(filtro("Imágenes 1").AlPulsar)
	if v.actual != -1 || v.cuenta.Texto != "Ningún cambio" || !v.siguiente.Inerte || !strings.Contains(loQueSeLee(v), "Ningún cambio") {
		t.Errorf("sin nada: %d, %q", v.actual, v.cuenta.Texto)
	}
	teclea(p, fyne.KeyF3)
	fyne.DoAndWait(filtro("Texto 2").AlPulsar)
	if v.actual != 0 || v.siguiente.Inerte || v.cuenta.Texto != "Cambio 1 de 2" {
		t.Errorf("al volver a verlo: %d, %q", v.actual, v.cuenta.Texto)
	}
	fyne.DoAndWait(func() { v.mover(1) })
	if v.actual != 2 {
		t.Errorf("no se salta lo que no se ve: %d", v.actual)
	}
	fyne.DoAndWait(func() { v.mover(1); filtro("Imágenes 1").AlPulsar() })
	if v.actual != 0 || len(v.lista.cuales) != 3 {
		t.Errorf("enseñar otra clase cambia de sitio: %d", v.actual)
	}
	// De una sola clase no hay qué filtrar.
	v = conResultado(t, p, 1, motor.ComparacionLado{Cambios: []motor.CambioComparado{imagen}})
	if deVista(v, "Imágenes 1") != nil {
		t.Error("con una sola clase sale el filtro")
	}
}

// Ni en la lista, ni en la página, ni para quien no la ve.
func TestElValorDeUnCampoDeContrasenaNoSeEnsena(t *testing.T) {
	con := func(clave string) []byte {
		doc, err := motor.LeerPDF(hojas("Alta"))
		if err != nil {
			t.Fatal(err)
		}
		out, err := motor.AnadirCamposPDF(doc, []motor.CampoNuevo{
			{Tipo: motor.CampoTexto, Nombre: "clave", Rect: [4]float64{50, 600, 250, 620}, Valor: clave, Contrasena: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	v, d, _ := dosPuestos(t, con("secreta-1"), con("secreta-2"))
	if got := enFrases(v); !slices.Equal(got, []string{"Cambiado · Campo: clave"}) {
		t.Errorf("cambia %q", got)
	}
	if lee := loQueSeLee(v); strings.Contains(lee, "secreta") {
		t.Errorf("se lee el valor:\n%s", lee)
	}
	guardada(t, v)
	doc := docDe(t, d)
	for _, a := range doc.AnotacionesDelDocumento() {
		if strings.Contains(a.Texto, "secreta") {
			t.Errorf("el comentario lo dice: %q", a.Texto)
		}
	}
}

func docDe(t *testing.T, d *driveDePrueba) *motor.PDFDoc {
	t.Helper()
	_, doc := d.ultimo(t)
	return doc
}

func TestQueSeAvisa(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, contratoLargo(2, nil))
	claves := map[string]string{
		"iguales": "Los dos documentos son iguales.", "dicen lo mismo": p.t("pdf.dialog.comparar.same"),
		"maqueta": "Páginas en las que solo se ha comparado", "a medias": "1", "más": "Hay más cambios", "escaneos": "Páginas sin texto que comparar: 2",
	}
	claves["a medias"] = strings.Split(p.t("pdf.dialog.comparar.visual.truncado"), "{n}")[0]
	uno := []motor.CambioComparado{deTexto("a", "b", enSitio(1), enSitio(1))}
	for _, x := range []struct {
		r      motor.ComparacionLado
		quiero []string
	}{
		{motor.ComparacionLado{Iguales: true}, []string{"iguales"}},
		{motor.ComparacionLado{SinDibujos: 2}, []string{"dicen lo mismo", "maqueta"}},
		{motor.ComparacionLado{Leidas: 1}, []string{"a medias"}},
		{motor.ComparacionLado{Cambios: uno, HayMas: true}, []string{"más"}},
		{motor.ComparacionLado{Iguales: true, SinTextoA: []int{2}, SinTextoB: []int{2}}, []string{"escaneos"}},
	} {
		lee := loQueSeLee(conResultado(t, p, 2, x.r))
		var hay []string
		for _, k := range []string{"iguales", "dicen lo mismo", "maqueta", "a medias", "más", "escaneos"} {
			if strings.Contains(lee, claves[k]) {
				hay = append(hay, k)
			}
		}
		if !slices.Equal(hay, x.quiero) {
			t.Errorf("avisa de %q; quiero %q", hay, x.quiero)
		}
	}
}

func TestSiSeLlamanIgualSeDiceDondeEstanYSeCambianDeSitio(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, hojas(contratoDeAntes))
	d.meterEn("pdf", "Contrato.pdf", hojas(contratoDeAhora))
	x := &comparador{abierto: p.doc}
	x.turno.ruta = "/PDF/Contrato.pdf"
	v := comparado(t, p, x)
	if got := v.seLlaman(); got != [2]string{"/Nóminas/Contrato.pdf", "/PDF/Contrato.pdf"} {
		t.Errorf("se llaman %q", got)
	}
	antes := [2]image.Image{v.paginas.filas[0][0].hoja.imagen, v.paginas.filas[0][1].hoja.imagen}
	fyne.DoAndWait(func() { v.intercambia.AlPulsar() })
	if got := v.seLlaman(); got != [2]string{"/PDF/Contrato.pdf", "/Nóminas/Contrato.pdf"} || enFrases(v)[0] != "Cambiado: 1300 → 1200" {
		t.Errorf("al revés: %q, %q", got, enFrases(v))
	}
	// Los dibujos son los que había, cada uno en su nuevo sitio.
	if ahora := v.paginas.filas[0]; ahora[0].hoja.imagen != antes[1] || ahora[1].hoja.imagen != antes[0] || v.paginas.dibujos[0].enVuelo {
		t.Error("los vuelve a pedir")
	}
}

// ---- El tamaño ----

func TestAlAmpliarElCambioNoSeMueveDeDondeSeVe(t *testing.T) {
	v, _, _ := variosCambios(t)
	p := v.p
	fyne.DoAndWait(func() { v.mover(1) })
	antes := *v.paginas.elegidaALaVista()
	columna := v.paginas.columna()
	fyne.DoAndWait(func() { p.atajos[fyne.KeyPlus]() })
	if v.aumento != 1.25 || v.paginas.ancho() != columna*1.25 || !strings.Contains(v.porCiento.Texto, "125") {
		t.Errorf("Ctrl y más: %g, %q", v.aumento, v.porCiento.Texto)
	}
	if ahora := v.paginas.elegidaALaVista(); ahora == nil || math.Abs(float64(ahora.Y-antes.Y)) > 0.6 || math.Abs(float64(ahora.X-antes.X)) > 0.6 {
		t.Errorf("estaba en %v y ha pasado a %v", antes, ahora)
	}
	// Las dos hojas se corren lo mismo, y las columnas se quedan.
	fyne.DoAndWait(func() { v.paginas.irA(v.paginas.desplazar.Offset.AddXY(40, 0)) })
	fila := v.paginas.filas[4]
	if a, b := fila[0].dentro.Position().X, fila[1].dentro.Position().X; a != b || a >= 0 {
		t.Errorf("se corren %g y %g", a, b)
	}
	if x := fila[1].recorte.Position().X - v.paginas.desplazar.Offset.X; x != 2*margenComparado+columna {
		t.Errorf("la segunda columna está en %g", x)
	}
	for range 20 {
		fyne.DoAndWait(func() { p.atajos[fyne.KeyMinus]() })
	}
	if v.aumento != 0.5 || !v.alejar.Inerte {
		t.Errorf("no para en el menor: %g", v.aumento)
	}
	fyne.DoAndWait(func() { v.porCiento.AlPulsar() })
	if v.aumento != 1 || v.alejar.Inerte {
		t.Errorf("no vuelve al ancho: %g", v.aumento)
	}
	quieta(t, v)
}

func TestLaRuedaSueltaDesplazaALosDos(t *testing.T) {
	v, _, _ := variosCambios(t)
	fyne.DoAndWait(func() { v.paginas.suelo.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(0, -300)}) })
	if y := v.paginas.desplazar.Offset.Y; y == 0 || v.aumento != 1 {
		t.Errorf("está en %g a %g", y, v.aumento)
	}
	antes := v.paginas.desplazar.Offset.Y
	teclea(v.p, fyne.KeyPageDown)
	if y := v.paginas.desplazar.Offset.Y; y <= antes {
		t.Error("Av Pág no baja")
	}
	teclea(v.p, fyne.KeyEnd)
	if g := v.paginas; math.Abs(float64(g.desplazar.Offset.Y-(g.suelo.MinSize().Height-g.caja.Height))) > 1 {
		t.Errorf("Fin deja en %g", g.desplazar.Offset.Y)
	}
	teclea(v.p, fyne.KeyHome)
	if y := v.paginas.desplazar.Offset.Y; y != 0 {
		t.Errorf("Inicio deja en %g", y)
	}
}

// ---- Las teclas y lo que hay debajo ----

func TestLasTeclasNoLleganAlDocumentoDeDebajo(t *testing.T) {
	v, _, w := variosCambios(t)
	p := v.p
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	p.Atajos(c)
	zoom, pagina, panel := p.Zoom, p.PaginaActual, p.panel.on
	for _, s := range []fyne.Shortcut{
		&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault},
		&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift},
		&desktop.CustomShortcut{KeyName: fyne.KeyG, Modifier: fyne.KeyModifierShortcutDefault},
		&desktop.CustomShortcut{KeyName: fyne.KeyEnd, Modifier: fyne.KeyModifierShortcutDefault},
		&desktop.CustomShortcut{KeyName: fyne.KeyMinus, Modifier: fyne.KeyModifierShortcutDefault},
		&desktop.CustomShortcut{KeyName: fyne.KeyLeft, Modifier: fyne.KeyModifierAlt},
	} {
		f := c.atajos[s.ShortcutName()]
		if f == nil {
			t.Fatalf("no está %s", s.ShortcutName())
		}
		fyne.DoAndWait(func() { f(s) })
	}
	teclea(p, fyne.KeyPageDown)
	if p.Zoom != zoom || p.PaginaActual != pagina || p.panel.on != panel || p.dialogo != nil || p.PanelAbierto {
		t.Error("algo ha pasado debajo")
	}
	if v.aumento != 0.75 {
		t.Errorf("Ctrl y menos aleja lo de debajo: %g", v.aumento)
	}
	// Escape vuelve al documento, y ahí los atajos son los de siempre.
	teclea(p, fyne.KeyEscape)
	if p.comparada != nil || !v.cerrada || v.ctx.Err() == nil {
		t.Fatal("Escape no cierra")
	}
	quedan := false
	todos(w.Content(), func(o fyne.CanvasObject) {
		if _, ok := o.(*Hoja); ok {
			quedan = true
		}
	})
	if !quedan {
		t.Error("no se vuelve al documento")
	}
	fyne.DoAndWait(func() { p.atajos[fyne.KeyMinus]() })
	if p.Zoom == zoom {
		t.Error("los atajos no vuelven")
	}
}

func TestAlDejarElDocumentoSeCierra(t *testing.T) {
	v, _, _ := variosCambios(t)
	fyne.DoAndWait(v.p.dejarDocumento)
	if v.p.comparada != nil || !v.cerrada || v.ctx.Err() == nil {
		t.Error("se queda puesta")
	}
}

// ---- Estrecho ----

// Con el documento partido en dos ventanas, al volver siguen las dos y por donde iban.
func TestAlVolverElDocumentoSigueDividido(t *testing.T) {
	p, una, otra, _ := dividida(t, ladoALado)
	a, b := una.desplazar.Offset, otra.desplazar.Offset
	v := conResultado(t, p, 12, motor.ComparacionLado{Cambios: []motor.CambioComparado{deTexto("a", "b", enSitio(1), enSitio(1))}})
	teclea(p, fyne.KeyPageDown)
	fyne.DoAndWait(v.cerrar)
	if len(p.ventanas) != 2 || p.division != ladoALado || una.desplazar.Offset != a || otra.desplazar.Offset != b {
		t.Errorf("quedan %d ventanas, por %v y %v; iban por %v y %v", len(p.ventanas), una.desplazar.Offset, otra.desplazar.Offset, a, b)
	}
}

func TestPorDebajoDelAnchoDeLaListaSeAbreEncima(t *testing.T) {
	v, _, w := variosCambios(t)
	p := v.p
	if v.vistaPaginas.Size().Width != 1280-anchoDeCambios || !hayEn(v, v.lista) || hayEn(v, v.abajo) || hayEn(v, v.abreLista) {
		t.Errorf("a 1280, las páginas miden %g", v.vistaPaginas.Size().Width)
	}
	w.Resize(fyne.NewSize(800, 700))
	hasta(t, func() bool { return v.ancho == 800 && hayEn(v, v.abajo) })
	if ini := filasPuestas(v)[0]; hayEn(v, v.lista) || v.vistaPaginas.Size().Width != 800 || len(v.paginas.filas[ini]) != 2 {
		t.Errorf("a 800, las páginas miden %g y hay %d", v.vistaPaginas.Size().Width, len(v.paginas.filas[ini]))
	}
	if !elegidaSeVe(v) {
		t.Error("al cambiar de ancho se pierde de vista el cambio")
	}
	fyne.DoAndWait(func() { v.abajo.AlPulsar() })
	if !hayEn(v, v.lista) || !hayEn(v, v.vistaPaginas) {
		t.Fatal("no se abre la lista")
	}
	// Escape cierra primero la lista, y elegir uno también.
	teclea(p, fyne.KeyEscape)
	if hayEn(v, v.lista) || p.comparada == nil {
		t.Error("Escape no cierra solo la lista")
	}
	fyne.DoAndWait(func() { v.abreLista.AlPulsar() })
	fyne.DoAndWait(func() { v.lista.filas[1].Tapped(nil) })
	if hayEn(v, v.lista) || v.actual != 1 || !elegidaSeVe(v) {
		t.Error("al elegir uno no se ve la página")
	}
	if !fynePideAtras(p) || p.comparada != nil {
		t.Error("el atrás del teléfono no cierra")
	}
}

func fynePideAtras(p *Pantalla) (si bool) {
	fyne.DoAndWait(func() { si = p.atras() })
	return si
}

func hayEn(v *vistaComparada, x fyne.CanvasObject) (si bool) {
	todos(v.raiz, func(o fyne.CanvasObject) { si = si || o == x })
	return si
}

func TestConUnaColumnaSeVeUnoCadaVez(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, w := abrirDeVerdad(t, contratoLargo(9, nil))
	w.Resize(fyne.NewSize(390, 780))
	quitado := motor.CambioComparado{Tipo: "texto", Hace: seQuita, A: alLadoDe("x", enSitio(6)), B: alLadoDe("", enSitio(6, [4]float64{10, 700, 10, 712}))}
	v := conResultado(t, p, 9, motor.ComparacionLado{Cambios: []motor.CambioComparado{deTexto("a", "b", enSitio(1), enSitio(1)), quitado}})
	if len(v.paginas.filas[0]) != 1 || v.lado != elSegundo || v.cualSeVe.Elegida != 1 || !slices.Equal(v.cualSeVe.Opciones, []string{"Contrato.pdf", "Otro.pdf"}) {
		t.Errorf("se ven %d, el %d", len(v.paginas.filas[0]), v.lado)
	}
	if hayEn(v, v.porCiento) {
		t.Error("los botones del tamaño no caben")
	}
	// Se va al lado donde está lo que se dice.
	fyne.DoAndWait(func() { v.siguiente.AlPulsar() })
	if v.lado != elPrimero || v.cualSeVe.Elegida != 0 || !elegidaSeVe(v) {
		t.Errorf("lo quitado se enseña en el %d", v.lado)
	}
	y := v.paginas.desplazar.Offset.Y
	fyne.DoAndWait(func() { v.cualSeVe.AlElegir(1) })
	if v.lado != elSegundo || v.paginas.filas[5][0].lado != elSegundo || v.paginas.desplazar.Offset.Y != y {
		t.Error("al pasar al otro no se ve lo mismo")
	}
	// Al dedo, todo mide lo que tiene que medir.
	for _, o := range objetosDe(v.raiz) {
		if b, ok := o.(*Accion); ok && b.Visible() && b.Size().Height < 44 {
			t.Errorf("%q mide %g", b.Texto+b.Nombre, b.Size().Height)
		}
		if b, ok := o.(*ui.BotonIcono); ok && b.Visible() && (b.Size().Height < 44 || b.Size().Width < 44) {
			t.Errorf("%q mide %v", b.Rotulo, b.Size())
		}
	}
	quieta(t, v)
	// También sin salir de la página.
	quitado.A = alLadoDe("x", enSitio(1))
	v = conResultado(t, p, 9, motor.ComparacionLado{Cambios: []motor.CambioComparado{deTexto("a", "b", enSitio(1), enSitio(1)), quitado}})
	fyne.DoAndWait(func() { v.siguiente.AlPulsar() })
	if v.paginas.filas[0][0].lado != elPrimero || !elegidaSeVe(v) {
		t.Error("se queda en el que no lo tiene")
	}
	quieta(t, v)
}

// ---- Por su aspecto ----

func TestDeUnEscaneoSePasaACompararPorSuAspecto(t *testing.T) {
	v, _, _ := dosPuestos(t, unEscaneo(t), unEscaneo(t))
	if len(v.k.SinTextoA) != 1 {
		t.Fatalf("el escaneo se lee: %+v", v.k.ComparacionLado)
	}
	if v.visual != nil {
		t.Error("compara por el aspecto sin que se lo pidan")
	}
	enlace := deVista(v, v.p.t("pdf.dialog.comparar.modo.visual"))
	if enlace == nil {
		t.Fatal("no se ofrece")
	}
	fyne.DoAndWait(enlace.AlPulsar)
	quieta(t, v)
	e := v.visual
	if !v.enVisual || v.modo.Elegida != 1 || e.res == nil || !e.res.Iguales || !strings.Contains(loQueSeLee(v), v.p.t("pdf.dialog.comparar.visual.same")) {
		t.Fatalf("no compara: %+v", e.res)
	}
	fyne.DoAndWait(func() { v.modo.AlElegir(0) })
	if v.enVisual || !hayEn(v, v.vistaPaginas) {
		t.Error("no se vuelve")
	}
	antes := e.vuelta
	fyne.DoAndWait(func() { v.modo.AlElegir(1) })
	if e.vuelta != antes {
		t.Error("al volver lo repite")
	}
	fyne.DoAndWait(func() { e.selector.AlElegir(2) })
	quieta(t, v)
	if e.vuelta != antes+1 || e.tolerancia() != 96 {
		t.Error("con otra sensibilidad no se compara otra vez")
	}
	// Lo que llega cuando ya se ha pedido otra cosa no se queda.
	llego := false
	fyne.DoAndWait(func() {
		v.p.trasRed = func() { llego = true }
		e.comparar()
		e.vuelta++
	})
	hasta(t, func() bool { return llego })
	fyne.DoAndWait(func() {
		if e.res != nil || e.fallo {
			t.Error("la respuesta de antes pisa a la nueva")
		}
	})
}

func TestPorSuAspectoCadaPaginaVaConSuPareja(t *testing.T) {
	var paginas []string
	contratoLargo(3, func(p int, s string) string {
		if p == 3 {
			s = strings.Replace(s, "Punto 4", "PUNTO 4", 1)
		}
		if paginas = append(paginas, s); p == 1 {
			paginas = append(paginas, "")
		}
		return s
	})
	v, _, _ := dosPuestos(t, contratoLargo(3, nil), hojas(paginas...))
	fyne.DoAndWait(func() { v.verVisual(true) })
	quieta(t, v)
	e := v.visual
	if e.res == nil || len(e.res.Paginas) != 2 || e.res.Paginas[0].SoloEn != "b" || e.res.Paginas[1].Pagina != 3 || e.res.Paginas[1].PaginaB != 4 {
		t.Fatalf("no va con su pareja: %+v", e.res)
	}
	if got := []string{e.nombre(e.res.Paginas[0]), e.nombre(e.res.Paginas[1])}; !slices.Equal(got, []string{"2", "3 → 4"}) {
		t.Errorf("se llaman %q", got)
	}
	fyne.DoAndWait(func() { e.ir(1) })
	quieta(t, v)
	if x := e.paginas[1]; x == nil || x.img == nil || x.dif.Pagina != 3 || len(x.dif.Regiones) == 0 {
		t.Errorf("no se ve: %+v", x)
	}
	// Al revés, los mismos cambiados de lado.
	fyne.DoAndWait(v.intercambiar)
	quieta(t, v)
	if x := v.visual.res.Paginas; x[0].SoloEn != "a" || v.visual.nombre(x[1]) != "4 → 3" {
		t.Errorf("al revés: %+v", x)
	}
}
