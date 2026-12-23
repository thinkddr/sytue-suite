// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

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
	if len(a) != 1 || a[0].Tipo != "area" || len(a[0].Puntos) != 3 || a[0].Escala != 50 || a[0].Etiqueta != "" {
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
	if v, hilos := HilosVisibles(anots, "", false); hilos != 1 || !slices.Equal(v, []int{1}) || cuantosComentarios(anots) != 1 {
		t.Errorf("salen %v de %d hilos y se cuentan %d", v, hilos, cuantosComentarios(anots))
	}
	// Resuelto el comentario, su otra mitad no lo deja entre los que quedan por resolver.
	anots[1].Estado = "Accepted"
	if v, _ := HilosVisibles(anots, "", true); len(v) != 0 {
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
	color, _ := primero[*ui.MuestraColor](objs)
	if !hay || color == nil {
		t.Fatal("no está la escala o la paleta")
	}
	a := absoluta(campo)
	const goma, video = 34, 34 // «Vídeo o sonido», medido en la web el 2026-12-23
	cerca(t, "la escala x", a.X, 585.547+video+goma)
	cerca(t, "la escala ancho", campo.Size().Width, 56)
	cerca(t, "el centro de la escala", a.Y+campo.Size().Height/2, 70)
	cerca(t, "la paleta", absoluta(color).X, 659.547+video+goma)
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
