// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// bajarEn baja el botón del ratón en ese punto de la página, como lo entrega Fyne.
func bajarEn(h *Hoja, x, y float64) {
	h.r.tapa.MouseDown(&desktop.MouseEvent{
		PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(x*h.zoom), float32(y*h.zoom))},
		Button:     desktop.MouseButtonPrimary,
	})
}

// contestar escribe en el diálogo abierto y lo acepta.
func contestar(t *testing.T, p *Pantalla, texto string) {
	t.Helper()
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil || c.Overlays().Top() == nil {
		t.Fatal("no se pregunta el texto")
	}
	var objs []fyne.CanvasObject
	todos(c.Overlays().Top(), func(o fyne.CanvasObject) { objs = append(objs, o) })
	campo, ok := primero[*ui.Entrada](objs)
	if !ok {
		t.Fatal("el diálogo no tiene campo")
	}
	campo.PonerTexto(texto)
	botonesDe(objs)[p.t("ui.save")].Tapped(nil)
}

// Un área: cada pulsación es una esquina, la línea sigue al puntero y volver al principio
// la termina. Va con la escala del plano y sin medida: la escribe el motor.
func TestUnAreaSeDibujaPorPuntos(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	p.barra.Escala = "50"
	elegir(p, Area)
	p.barra.ponerTrazo(cambioDeTrazo{Grosor: new(5)})
	h := p.hojas[0]
	if p.franjaDibujo() == nil {
		t.Fatal("no se dice cómo se dibuja")
	}
	bajarEn(h, 100, 100)
	bajarEn(h, 200, 100)
	h.r.tapa.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(150*h.zoom), float32(180*h.zoom))}})
	if g := h.enCurso(); g == nil || len(g.Trazo) != 4 || !casiIgual(g.Trazo[2][1], 180) || g.Trazo[3] != h.puntos[0] {
		t.Fatalf("la línea no sigue al puntero ni se cierra: %+v", g)
	}
	if x, y, w, alto := cajaPrevia(*h.enCurso(), Area, 2); !casiIgual(x, 98) || !casiIgual(y, 98) || !casiIgual(w, 104) || !casiIgual(alto, 84) {
		t.Errorf("lo que se enseña ocupa %v,%v %v×%v", x, y, w, alto)
	}
	// Una esquina en otra página no es de este dibujo.
	otra := NuevaHoja(h.pagina, h.zoom, HojaCargando, "", nil)
	otra.herramienta = Area
	p.pulsarEn(otra, [2]float64{10, 10})
	if p.dibujando != h || len(otra.puntos) != 0 {
		t.Error("el dibujo salta de página")
	}
	bajarEn(h, 200, 200)
	bajarEn(h, 103, 103)
	esperarRed(t, listo)
	a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(a) != 1 || a[0].Tipo != "area" || len(a[0].Puntos) != 3 || a[0].Grosor != 5 || a[0].Escala != 50 || a[0].Etiqueta != "" {
		t.Fatalf("llegó %+v", a)
	}
	if q := a[0].Puntos[2]; !casiIgual(q[0], 200) || !casiIgual(q[1], 842-200) {
		t.Errorf("la tercera esquina es %v", q)
	}
	if p.dibujando != nil || len(h.puntos) != 0 {
		t.Error("lo dibujado se queda en la hoja")
	}
}

// Intro termina, Retroceso quita la última esquina y Escape lo deja sin soltar la
// herramienta; una segunda pulsación en el mismo sitio —el doble clic— también termina.
func TestLasTeclasAlDibujarPorPuntos(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	elegir(p, Polilinea)
	h := p.hojas[0]
	tecla := func(n fyne.KeyName) { p.Tecla(&fyne.KeyEvent{Name: n}) }
	bajarEn(h, 10, 10)
	tecla(fyne.KeyEscape)
	if len(h.puntos) != 0 || p.barra.Herramienta != Polilinea {
		t.Fatalf("Escape deja %d esquinas con la herramienta %d", len(h.puntos), p.barra.Herramienta)
	}
	for _, q := range [][2]float64{{10, 10}, {60, 10}, {60, 60}} {
		bajarEn(h, q[0], q[1])
	}
	tecla(fyne.KeyBackspace)
	if len(h.puntos) != 2 {
		t.Fatalf("Retroceso deja %d esquinas", len(h.puntos))
	}
	tecla(fyne.KeyReturn)
	esperarRed(t, listo)
	if a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate")); len(a) != 1 || a[0].Tipo != "polilinea" || len(a[0].Puntos) != 2 || a[0].Escala != 0 {
		t.Fatalf("llegó %+v", a)
	}
	bajarEn(h, 10, 10)
	bajarEn(h, 11, 10)
	if p.dibujando == nil || len(h.puntos) != 1 {
		t.Error("un doble clic en la primera esquina termina algo que no es una línea")
	}
	bajarEn(h, 90, 10)
	bajarEn(h, 90, 11)
	if p.dibujando != nil {
		t.Error("el doble clic no termina")
	}
}

// Cambiar de herramienta deja lo que se llevara dibujado.
func TestCambiarDeHerramientaDejaElDibujo(t *testing.T) {
	p, _, _, cerrar := abrirParaAnotar(t)
	defer cerrar()
	elegir(p, Nube)
	bajarEn(p.hojas[0], 10, 10)
	elegir(p, Poligono)
	if p.dibujando != nil || len(p.hojas[0].puntos) != 0 {
		t.Error("la esquina de la nube sigue ahí")
	}
	bajarEn(p.hojas[0], 50, 50)
	if n := len(p.hojas[0].puntos); n != 1 {
		t.Errorf("la primera esquina del polígono es la %d.ª", n)
	}
	// Y al llegar otra versión del documento, con hojas nuevas, también.
	p.PonerContenido(p.Contenido)
	if p.dibujando != nil {
		t.Error("queda a medias un dibujo de una hoja que ya no está")
	}
}

// La llamada va de lo que señala a donde se suelta, con su texto.
func TestLaLlamadaPreguntaSuTexto(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	elegir(p, Llamada)
	h := p.hojas[0]
	z := float32(h.zoom)
	h.Arrastrar(fyne.NewPos(200*z, 150*z), fyne.NewDelta(100*z, 50*z))
	h.Soltar()
	contestar(t, p, "Falta la cota")
	esperarRed(t, listo)
	a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(a) != 1 || a[0].Tipo != "llamada" || a[0].Texto != "Falta la cota" || a[0].Tamano != 11 || len(a[0].Puntos) != 2 || !casiIgual(a[0].Puntos[0][0], 100) {
		t.Fatalf("llegó %+v", a)
	}
}

// Insertar apunta al hueco entre letras más cercano, al pie del renglón; reemplazar lleva
// los cuadros de lo seleccionado y lo que va en su lugar.
func TestCorregirElTexto(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	elegir(p, Insertar)
	esperarRed(t, listo) // el texto de la página
	h := p.hojas[0]
	h.r.tapa.clic(fyne.NewPos(float32(148*h.zoom), float32(97*h.zoom)), 0)
	contestar(t, p, "bonito")
	esperarRed(t, listo)
	a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(a) != 1 || a[0].Tipo != "insercion" || a[0].Texto != "bonito" || len(a[0].Puntos) != 1 ||
		!casiIgual(a[0].Puntos[0][0], 150) || !casiIgual(a[0].Puntos[0][1], 842-102.12) {
		t.Fatalf("llegó %+v", a)
	}
	for _, lejos := range [][2]float64{{400, 400}, {150, 70}, {150, 140}, {80, 100}} {
		if q := huecoDeTexto(p.tramos[1], lejos); q != lejos {
			t.Errorf("lejos del texto, en %v, apunta a %v", lejos, q)
		}
	}
	elegir(p, Reemplazar)
	z := float32(h.zoom)
	h.Arrastrar(fyne.NewPos(200*z, 97*z), fyne.NewDelta(50*z, 0))
	h.Soltar()
	contestar(t, p, "mar")
	esperarRed(t, listo)
	a = anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(a) != 1 || a[0].Tipo != "sustitucion" || a[0].Texto != "mar" || len(a[0].Cuadros) != 1 || a[0].Opacidad != 1 {
		t.Fatalf("llegó %+v", a)
	}
}

// Las dos mitades de un reemplazo son un comentario, no uno y su respuesta.
func TestUnReemplazoEsUnComentario(t *testing.T) {
	uno := 1
	anots := []AnotacionLeida{{Tipo: "StrikeOut", Grupo: true, RespuestaA: &uno}, {Tipo: "Caret", Texto: "mar"}}
	if v := hilosVisibles(anots, filtroDeComentarios{}, ""); !slices.Equal(v, []int{1}) || cuantosComentarios(anots) != 1 {
		t.Errorf("salen %v y se cuentan %d", v, cuantosComentarios(anots))
	}
	// Resuelto el comentario, su otra mitad no lo deja entre los que quedan por resolver.
	anots[1].Estado = "Accepted"
	if v := hilosVisibles(anots, filtroDeComentarios{soloAbiertos: true}, ""); len(v) != 0 {
		t.Errorf("siguen por resolver %v", v)
	}
	if claveDeTipo("Caret") != "pdf.kind.Caret" {
		t.Error("una corrección no se nombra")
	}
}

// «Medir» va detrás de las herramientas de «Anotar», con la escala del plano al lado y la
// paleta después, donde la web (medido en Chromium el 2026-12-22) más la goma, que ella no tiene.
func TestMedirLlevaSuEscala(t *testing.T) {
	tv := traductorES(t)
	b := NuevaBarra(func(c string) string { return tv(c, nil) })
	b.activa = PestAnotar
	w := ventanaSinRelleno(b.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, AltoBarra()))
	var objs []fyne.CanvasObject
	todos(w.Content(), func(o fyne.CanvasObject) { objs = append(objs, o) })
	campo, hay := primero[*ui.Entrada](objs)
	paleta, _ := primero[*ui.MuestraColor](objs)
	if !hay || paleta == nil {
		t.Fatal("no está la escala o la paleta")
	}
	a := absoluta(campo)
	// «Vídeo o sonido», medido en la web el 2026-12-23, y «Más medidas», el 24.
	const goma, video, mas = 34, 34, 44
	cerca(t, "la escala x", a.X, 585.547+video+goma+mas)
	cerca(t, "la escala ancho", campo.Size().Width, 56)
	cerca(t, "el centro de la escala", a.Y+campo.Size().Height/2, 70)
	cerca(t, "la paleta", absoluta(paleta).X, 659.547+video+goma+mas)
	campo.PonerTexto("200")
	if b.Escala != "200" {
		t.Errorf("lo escrito no es la escala: %q", b.Escala)
	}
}

func TestLaEscalaEscrita(t *testing.T) {
	for s, quiero := range map[string]float64{"100": 100, "0,5": 0.5, "": 1, "-3": 1, "x": 1, "Inf": 1} {
		if n := escalaEscrita(s); n != quiero {
			t.Errorf("%q es %v", s, n)
		}
	}
}

// Las medidas que se usan menos van en un menú, y el botón enseña la que está puesta.
func TestElMenuDeMedidas(t *testing.T) {
	p, _, _, cerrar := abrirParaAnotar(t)
	defer cerrar()
	p.barra.activa = PestAnotar
	boton := func() *Accion {
		p.barra.bandaDeGrupos()
		for _, g := range p.barra.grupos {
			for _, o := range g.Controles {
				if x, ok := o.(*ui.Pista); ok {
					if a, ok := x.Hijo.(*Accion); ok && a.Despliega {
						return a
					}
				}
			}
		}
		t.Fatal("no está el botón de más medidas")
		return nil
	}
	a := boton()
	if a.Nombre != p.t("pdf.measure.more") || a.Icono != iconos.Angulo || a.Fondo != "" || a.Inerte {
		t.Errorf("sin ninguna puesta: %q con el icono %d y fondo %q", a.Nombre, a.Icono, a.Fondo)
	}
	if m := a.MinSize(); m != fyne.NewSize(42, 32) {
		t.Errorf("mide %v; la web, 42 × 32", m)
	}
	m := p.barra.medidasQueHay()
	if len(m.Elementos) != len(masMedidas) {
		t.Fatalf("el menú tiene %d filas", len(m.Elementos))
	}
	for i, o := range m.Elementos {
		e := o.(*ui.ElementoMenu)
		h, _ := buscarHerramienta(masMedidas[i])
		if e.Texto != p.t(h.clave) || e.Icono != h.icono || e.Marcada {
			t.Errorf("la fila %d es %q", i, e.Texto)
		}
	}
	m.Elementos[4].(*ui.ElementoMenu).Tapped(nil)
	if p.barra.Herramienta != AreaDeCirculo {
		t.Fatalf("queda puesta la herramienta %d", p.barra.Herramienta)
	}
	if a = boton(); a.Nombre != p.t("pdf.tool.circleArea") || a.Icono != iconos.AreaDeCirculo || a.Fondo != "selected" {
		t.Errorf("con el círculo puesto: %q, icono %d, fondo %q", a.Nombre, a.Icono, a.Fondo)
	}
	if e := p.barra.medidasQueHay().Elementos[4].(*ui.ElementoMenu); !e.Marcada {
		t.Error("el menú no marca la puesta")
	}
	p.barra.PuedeAnotar = false
	if !boton().Inerte {
		t.Error("se ofrece medir en un documento que no se deja anotar")
	}
}

// Diámetro, radio y círculo se arrastran de un punto a otro, y mientras se ve el círculo entero.
func TestLoQueSeMideArrastrando(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	p.barra.Escala = "50"
	h := p.hojas[0]
	z := float32(h.zoom)
	for i, c := range []struct {
		h    Herramienta
		tipo string
		caja [4]float64
	}{
		{Diametro, "diametro", [4]float64{98, 98, 104, 104}},
		{Radio, "radio", [4]float64{-2, 48, 204, 204}},
		{AreaDeCirculo, "circulo", [4]float64{-2, 48, 204, 204}},
	} {
		elegir(p, c.h)
		g := Gesto{Desde: [2]float64{100, 150}, Hasta: [2]float64{200, 150}}
		if x, y, w, alto := cajaPrevia(g, c.h, 2); [4]float64{x, y, w, alto} != c.caja {
			t.Errorf("%s: lo que se enseña ocupa %v,%v %v×%v", c.tipo, x, y, w, alto)
		}
		// Con un trazo gordo se distingue lo que se mide, que lo lleva, de lo que ayuda, que va fino.
		const gordo = 10
		x, y, w, alto := cajaPrevia(g, c.h, gordo)
		img := pintarPrevia(g, c.h, color.NRGBA{B: 255, A: 255}, gordo, int(w), int(alto))
		grueso := func(en func(int) (int, int), hasta float64) (n int) {
			for i := range int(hasta) {
				if _, _, _, a := img.At(en(i)).RGBA(); a != 0 {
					n++
				}
			}
			return n
		}
		centro := 100.0
		if c.h == Diametro {
			centro = 150
		}
		borde := grueso(func(i int) (int, int) { return int(centro - x), i }, alto/4)
		linea := grueso(func(i int) (int, int) { return int(centro + 20 - x), int(150-y) - 15 + i }, 30)
		if circulo := c.h == AreaDeCirculo; borde == 0 || linea == 0 || (borde > linea) != circulo {
			t.Errorf("%s: el círculo se ve de %d y la línea de %d", c.tipo, borde, linea)
		}
		h.Arrastrar(fyne.NewPos(200*z, 150*z), fyne.NewDelta(100*z, 0))
		h.Soltar()
		esperarRed(t, listo)
		a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
		if len(a) != 1 || a[0].Tipo != c.tipo || len(a[0].Puntos) != 2 || a[0].Escala != 50 || a[0].Altura != 0 {
			t.Errorf("%d: llegó %+v", i, a)
		}
	}
}

// Un ángulo y un radio por tres puntos acaban con el tercero, sin «Terminar».
func TestLasDeTresPuntosAcabanSolas(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	h := p.hojas[0]
	for hm, ayuda := range map[Herramienta]string{Angulo: "pdf.points.help.angle", RadioDeArco: "pdf.points.help.arc"} {
		elegir(p, hm)
		f := p.franjaDibujo().(*franja)
		if f.texto != p.t(ayuda) || len(f.acciones) != 1 {
			t.Errorf("la franja dice %q con %d mandos", f.texto, len(f.acciones))
		}
		bajarEn(h, 100, 100)
		bajarEn(h, 150, 150)
		if bastan(hm, h.puntos) {
			t.Error("con dos ya basta")
		}
		if hm == RadioDeArco {
			// En línea con los otros dos no hay arco: se espera otro.
			bajarEn(h, 200, 200)
			if len(h.puntos) != 2 || p.dibujando != h {
				t.Fatalf("tres puntos en línea: quedan %v", h.puntos)
			}
			h.seguir(fyne.NewPos(float32(200*h.zoom), float32(100*h.zoom)))
			// Se enseña el arco: pasa por debajo del segundo punto, no por la recta.
			if g := h.enCurso(); len(g.Trazo) != 65 || !casiIgual(g.Trazo[32][0], 150) || !casiIgual(g.Trazo[32][1], 150) || !casiIgual(g.Trazo[64][0], 200) {
				t.Errorf("no se ve el arco: %v", g.Trazo)
			}
		}
		bajarEn(h, 200, 100)
		esperarRed(t, listo)
		a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
		if len(a) != 1 || a[0].Tipo != tipoDeAnotacion[hm] || len(a[0].Puntos) != 3 || a[0].Escala != 1 {
			t.Errorf("llegó %+v", a)
		}
	}
}

func TestElArcoPasaPorSusTresPuntos(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		p     [][2]float64
		medio [2]float64
	}{
		{[][2]float64{{0, 0}, {50, -50}, {100, 0}}, [2]float64{50, -50}},
		{[][2]float64{{0, 0}, {50, 50}, {100, 0}}, [2]float64{50, 50}},
		{[][2]float64{{100, 0}, {50, -50}, {0, 0}}, [2]float64{50, -50}},
		// Tres cuartos de vuelta, por el lado del segundo.
		{[][2]float64{{50, 0}, {0, 50}, {100, 50}}, [2]float64{50 - 50*math.Sqrt2/2, 50 + 50*math.Sqrt2/2}},
	} {
		a := arcoPor(c.p)
		cerca := func(x, y [2]float64) bool { return math.Hypot(x[0]-y[0], x[1]-y[1]) < 1e-9 }
		if !cerca(a[0], c.p[0]) || !cerca(a[len(a)-1], c.p[2]) || !cerca(a[len(a)/2], c.medio) {
			t.Errorf("%v: va de %v a %v por %v", c.p, a[0], a[len(a)-1], a[len(a)/2])
		}
	}
	// En línea, o casi: el arco saldría de la hoja.
	for _, linea := range [][][2]float64{{{0, 0}, {1, 1}, {3, 3}}, {{0, 0}, {50, 0.004}, {100, 0}}} {
		if len(arcoPor(linea)) != 3 {
			t.Errorf("sale un arco de tres puntos en línea: %v", linea)
		}
	}
}

// Un volumen necesita su altura: con la base cerrada y sin ella, se pide; e Intro en el campo lo termina.
func TestUnVolumenPideSuAltura(t *testing.T) {
	p, m, listo, cerrar := abrirParaAnotar(t)
	defer cerrar()
	elegir(p, Volumen)
	h := p.hojas[0]
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	hecho := func() *Accion {
		f := p.franjaDibujo().(*franja)
		if f.texto != p.t("pdf.points.help.volume") || len(f.acciones) != 3 {
			t.Fatalf("la franja dice %q con %d mandos", f.texto, len(f.acciones))
		}
		return f.acciones[2].(*Accion)
	}
	base := func() {
		for _, q := range [][2]float64{{100, 100}, {200, 100}, {200, 200}} {
			bajarEn(h, q[0], q[1])
		}
	}
	base()
	bajarEn(h, 101, 101) // vuelve al primero: la base está
	if len(h.puntos) != 3 || p.dibujando != h || m.llego("/api/v1/pdf/annotate") != "" {
		t.Fatal("sin altura se da por terminado")
	}
	if c.Focused() != p.campoAltura {
		t.Error("no se pide la altura")
	}
	// Fyne quita el foco al soltar el botón fuera del campo.
	c.Unfocus()
	h.r.tapa.MouseUp(nil)
	esperarQue(t, listo, "el foco en la altura", func() bool { return c.Focused() == p.campoAltura })
	if !hecho().Inerte {
		t.Error("«Terminar» vale sin altura")
	}
	p.Recomponer()
	enLaFranja := hecho()
	campo := p.campoAltura
	test.Type(campo, "2,5")
	if enLaFranja.Inerte {
		t.Error("«Terminar» no se enciende al escribir la altura")
	}
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
	if campo.Texto() != "2," || len(h.puntos) != 3 {
		t.Fatalf("Retroceso en el campo: %q con %d esquinas", campo.Texto(), len(h.puntos))
	}
	if hecho().Inerte {
		t.Error("«Terminar» no vale con la altura escrita")
	}
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	esperarRed(t, listo)
	a := anotacionesDe(t, m.llego("/api/v1/pdf/annotate"))
	if len(a) != 1 || a[0].Tipo != "volumen" || len(a[0].Puntos) != 3 || a[0].Altura != 2 || a[0].Escala != 1 {
		t.Fatalf("llegó %+v", a)
	}
	// El siguiente ya la lleva, y se ve.
	hecho()
	if p.campoAltura.Texto() != "2," {
		t.Errorf("la altura del siguiente dice %q", p.campoAltura.Texto())
	}
	base()
	bajarEn(h, 101, 101)
	if p.dibujando != nil {
		t.Error("vuelve a pedir la altura")
	}
	esperarRed(t, listo)
}

// Las del menú se encuentran por su nombre; el menú, que no hace nada por sí solo, no.
func TestLasMedidasDelMenuEnLaPaleta(t *testing.T) {
	p, _, elegir := conPaleta(t, paginasDeTexto(1, "Un plano"))
	fyne.DoAndWait(func() {
		for _, c := range p.funciones() {
			if c.Rotulo == "" {
				t.Error("se ofrece algo sin nombre")
			}
		}
	})
	for _, id := range masMedidas {
		h, _ := buscarHerramienta(id)
		elegir(p.t(rotuloPestana[PestAnotar]), p.t(h.clave))
		fyne.DoAndWait(func() {
			if p.barra.Herramienta != id {
				t.Errorf("«%s» deja elegida la herramienta %v", p.t(h.clave), p.barra.Herramienta)
			}
		})
	}
}
