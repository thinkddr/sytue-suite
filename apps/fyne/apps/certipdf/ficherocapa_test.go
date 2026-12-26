// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// conFicheroElegido hace que el selector del sistema dé ese fichero mientras dure la prueba.
func conFicheroElegido(t *testing.T, nombre, datos string, err error) {
	t.Helper()
	antes := elegirParaCapa
	t.Cleanup(func() { elegirParaCapa = antes })
	elegirParaCapa = func(_ string, listo func(string, []byte, error)) { listo(nombre, []byte(datos), err) }
}

func selectorLlamado(t *testing.T, objs []fyne.CanvasObject, rotulo string) *ui.Selector {
	t.Helper()
	for _, o := range objs {
		if s, ok := o.(*ui.Selector); ok && s.Rotulo == rotulo {
			return s
		}
	}
	t.Fatalf("no está el selector %q", rotulo)
	return nil
}

func entradaLlamada(objs []fyne.CanvasObject, rotulo string) *ui.Entrada {
	for _, o := range objs {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == rotulo {
			return e
		}
	}
	return nil
}

func desplegarOpciones(objs []fyne.CanvasObject) {
	d, _ := primero[*detalles](objs)
	d.AlPulsar()
}

// botonDeFichero es la zona discontinua, y si sale señalada en rojo.
func botonDeFichero(t *testing.T, objs []fyne.CanvasObject, nombre string) (boton *Accion, rojo bool) {
	t.Helper()
	for _, o := range objs {
		switch x := o.(type) {
		case *Accion:
			if x.Nombre == nombre {
				boton = x
			}
		case *ui.BordeDiscontinuo:
			rojo = x.Token == "danger"
		}
	}
	if boton == nil {
		t.Fatalf("no está el botón %q", nombre)
	}
	return boton, rojo
}

const (
	porcentaje  = "Porcentaje de la página"
	paginaDePDF = "Página del PDF"
)

// TestUnaMarcaDeAguaConUnFichero manda el fichero y lo suyo; sin elegirlo no se aplica, y lo
// que no vale se dice sin perder lo demás.
func TestUnaMarcaDeAguaConUnFichero(t *testing.T) {
	m := &motorDeCapas{}
	p, listo, objetos := dialogoConCapas(t, m)
	aplicar := func() { botonesDe(objetos())["Aplicar"].AlPulsar() }
	selectorLlamado(t, objetos(), "Contenido").AlElegir(1)

	aplicar()
	boton, rojo := botonDeFichero(t, objetos(), "Elegir un fichero")
	if !rojo || len(m.pedidos) != 0 {
		t.Errorf("sin fichero: señalado %v y pedido %v", rojo, m.pedidos)
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(boton); c == nil || c.Focused() != fyne.Focusable(boton) {
		t.Error("sin fichero no se lleva a elegirlo")
	}
	conFicheroElegido(t, "foto.png", "", errAdjuntoGrande)
	boton.AlPulsar()
	if !dice(objetos(), "El fichero elegido es demasiado grande: como mucho, 25 MB y, si es una imagen, 40 megapíxeles.") {
		t.Error("no se dice que es demasiado grande")
	}
	for _, err := range []error{errors.New("no se deja leer"), nil} { // nil: está vacío
		conFicheroElegido(t, "foto.png", "", errAdjuntoGrande)
		boton.AlPulsar()
		conFicheroElegido(t, "foto.png", "", err)
		boton.AlPulsar()
		if !dice(objetos(), "El fichero elegido no es una imagen ni un PDF que se pueda leer.") {
			t.Errorf("no se dice que no se puede leer: %v", err)
		}
	}

	// De un PDF se elige la página.
	conFicheroElegido(t, "Membrete.PDF", "%PDF", nil)
	boton.AlPulsar()
	boton, rojo = botonDeFichero(t, objetos(), "Membrete.PDF · Elegir un fichero")
	if rojo || !dice(objetos(), "Membrete.PDF") || dice(objetos(), "El fichero elegido no es una imagen ni un PDF que se pueda leer.") {
		t.Error("elegido uno bueno, sigue diciendo que está mal")
	}
	if boton.Alto < 44 {
		t.Errorf("la zona mide %v de alto", boton.Alto)
	}
	entradaLlamada(objetos(), paginaDePDF).PonerTexto("3")
	desplegarOpciones(objetos())
	posicion := selectorLlamado(t, objetos(), "Posición")
	if posicion.Valor() != "Centro" || len(posicion.Opciones) != 7 {
		t.Errorf("se pone en %q, de %q", posicion.Valor(), posicion.Opciones)
	}
	posicion.AlElegir(3)
	if entradaLlamada(objetos(), "Tamaño en puntos") != nil {
		t.Error("a un fichero se le pide el tamaño de la letra")
	}
	if e := entradaLlamada(objetos(), porcentaje); e == nil || e.Texto() != "50" {
		t.Fatal("no se propone la mitad de la página")
	}
	// Vacío no se manda: se corrige a la vista.
	entradaLlamada(objetos(), porcentaje).PonerTexto("")
	aplicar()
	if e := entradaLlamada(objetos(), porcentaje); len(m.pedidos) != 0 || !e.Invalida {
		t.Errorf("sin porcentaje se manda %v", m.pedidos)
	}
	entradaLlamada(objetos(), porcentaje).PonerTexto("200")
	aplicar()
	if e := entradaLlamada(objetos(), porcentaje); len(m.pedidos) != 0 || e.Texto() != "100" {
		t.Errorf("un 200 %% se queda en %q y se manda %v", e.Texto(), m.pedidos)
	}
	entradaLlamada(objetos(), porcentaje).PonerTexto("20")
	entradaLlamada(objetos(), "Giro a la derecha (grados)").PonerTexto("-90")
	aplicar()
	esperarRed(t, listo)

	// Otro fichero no hereda la página, y ajustado a ella no hay porcentaje.
	conFicheroElegido(t, "logo.png", "PNG!", nil)
	boton, _ = botonDeFichero(t, objetos(), "Membrete.PDF · Elegir un fichero")
	boton.AlPulsar()
	if entradaLlamada(objetos(), paginaDePDF) != nil {
		t.Error("de una imagen se pide la página")
	}
	selectorLlamado(t, objetos(), "Tamaño").AlElegir(0)
	if entradaLlamada(objetos(), porcentaje) != nil {
		t.Error("ajustada a la página, se pide un porcentaje")
	}
	aplicar()
	esperarRed(t, listo)

	pdf := map[string]string{"op": "marca-agua", "nombre": "Membrete.PDF", "hoja": "3", "posicion": "superior-derecha", "escala": "20", "giro": "-90"}
	logo := map[string]string{"op": "marca-agua", "nombre": "logo.png", "posicion": "superior-derecha", "escala": "pagina", "giro": "-90"}
	if want := []map[string]string{pdf, logo}; !reflect.DeepEqual(m.pedidos, want) {
		t.Errorf("se pidió\n%v\ny quería\n%v", m.pedidos, want)
	}
	if want := []string{"%PDF", "PNG!"}; !slices.Equal(m.ficheros, want) {
		t.Errorf("se mandó %q; quería %q", m.ficheros, want)
	}
	// Un encabezado no lo admite.
	k := nuevoDialogoCapas(p.dialogo, "encabezado")
	k.deFichero = true
	if k.conFichero() {
		t.Error("un encabezado se hace con un fichero")
	}
}

// TestAlCambiarLaDeUnFicheroNoSeVuelveAPedir, pero para poner una nueva sí hace falta.
func TestAlCambiarLaDeUnFicheroNoSeVuelveAPedir(t *testing.T) {
	m := &motorDeCapas{otras: `{"id":"c3","clase":"fondo","texto":"Papel.pdf","paginas":"","cuantas":5,
		"campos":{"nombre":"Papel.pdf","escala":"30","opacidad":"40"}}`}
	_, listo, objetos := dialogoConCapas(t, m)
	cambiar := func() { accionesDe(objetos())["Cambiar"][0].AlPulsar() }
	cambiar()
	if s := selectorLlamado(t, objetos(), "Contenido"); s.Valor() != "Imagen o PDF" {
		t.Errorf("el contenido es %q", s.Valor())
	}
	botonDeFichero(t, objetos(), "Papel.pdf · Elegir un fichero")
	if entradaLlamada(objetos(), paginaDePDF) != nil {
		t.Error("del otro PDF solo queda esa página: no hay cuál elegir")
	}
	desplegarOpciones(objetos())
	if e := entradaLlamada(objetos(), porcentaje); e == nil || e.Texto() != "30" {
		t.Fatal("no trae el tamaño que tenía")
	}
	entradaLlamada(objetos(), "Opacidad (%)").PonerTexto("70")
	botonesDe(objetos())["Aplicar"].AlPulsar()
	esperarRed(t, listo)
	quiere := map[string]string{"op": "fondo", "nombre": "Papel.pdf", "escala": "30", "opacidad": "70", "sustituye": "c3"}
	if !reflect.DeepEqual(m.pedidos, []map[string]string{quiere}) || !slices.Equal(m.ficheros, []string{"—"}) {
		t.Errorf("se pidió %v con %q", m.pedidos, m.ficheros)
	}
	cambiar()
	botonesDe(objetos())["Aplicar"].AlPulsar()
	if _, rojo := botonDeFichero(t, objetos(), "Elegir un fichero"); !rojo || len(m.pedidos) != 1 {
		t.Errorf("se pone una nueva con el fichero de la otra: %v", m.pedidos)
	}
	// El que se acaba de elegir sí se queda al soltarla.
	cambiar()
	conFicheroElegido(t, "logo.png", "PNG!", nil)
	boton, _ := botonDeFichero(t, objetos(), "Papel.pdf · Elegir un fichero")
	boton.AlPulsar()
	cambiar()
	botonDeFichero(t, objetos(), "logo.png · Elegir un fichero")
}

// TestUnFondoConUnFicheroSeAjustaALaPagina si no se dice otra cosa, y al dejar de estarlo se
// propone la mitad.
func TestUnFondoConUnFicheroSeAjustaALaPagina(t *testing.T) {
	_, _, objetos := dialogoConCapas(t, &motorDeCapas{otras: `{"id":"c3","clase":"fondo","texto":"Papel.pdf","paginas":"","cuantas":5,
		"campos":{"nombre":"Papel.pdf","escala":"pagina"}}`})
	ajustado := func() {
		t.Helper()
		if s := selectorLlamado(t, objetos(), "Tamaño"); s.Valor() != "Ajustar a la página" || entradaLlamada(objetos(), porcentaje) != nil {
			t.Errorf("un fondo ocupa %q", s.Valor())
		}
	}
	selectorLlamado(t, objetos(), "Contenido").AlElegir(1)
	desplegarOpciones(objetos())
	s, _ := primero[*ui.Selector](objetos())
	s.AlElegir(1)
	ajustado()
	accionesDe(objetos())["Cambiar"][0].AlPulsar()
	ajustado()
	selectorLlamado(t, objetos(), "Tamaño").AlElegir(1)
	if e := entradaLlamada(objetos(), porcentaje); e == nil || e.Texto() != "50" {
		t.Error("al dejar de ajustarse no propone la mitad de la página")
	}
}

// TestUnFondoPuedeSerUnaCapaDelDocumento: su nombre va con lo demás, sin pasarse de largo, y lo
// que numera no lo lleva.
func TestUnFondoPuedeSerUnaCapaDelDocumento(t *testing.T) {
	m := &motorDeCapas{otras: `{"id":"c3","clase":"fondo","texto":"Papel.pdf","paginas":"","cuantas":5,
		"campos":{"nombre":"Papel.pdf","capa":"Membrete"}}`}
	_, listo, objetos := dialogoConCapas(t, m)
	const rotulo, ayuda = "Nombre de la capa", "Con un nombre es una capa del documento, que se enciende y se apaga desde «Capas», en el panel «Editar»."
	accionesDe(objetos())["Cambiar"][0].AlPulsar()
	desplegarOpciones(objetos())
	e := entradaLlamada(objetos(), rotulo)
	if e == nil || e.Texto() != "Membrete" || !dice(objetos(), ayuda) {
		t.Fatal("no trae la capa en que estaba")
	}
	e.PonerTexto(strings.Repeat("ñ", 101))
	if n := len([]rune(e.Texto())); n != 100 {
		t.Errorf("deja escribir %d letras", n)
	}
	e.PonerTexto(" Papel ")
	botonesDe(objetos())["Aplicar"].AlPulsar()
	esperarRed(t, listo)
	quiere := map[string]string{"op": "fondo", "nombre": "Papel.pdf", "escala": "pagina", "capa": "Papel", "sustituye": "c3"}
	if !reflect.DeepEqual(m.pedidos, []map[string]string{quiere}) {
		t.Errorf("se pidió %v", m.pedidos)
	}
	s, _ := primero[*ui.Selector](objetos())
	s.AlElegir(2)
	if entradaLlamada(objetos(), rotulo) != nil || dice(objetos(), ayuda) {
		t.Error("a la numeración se le pide una capa")
	}
}

// TestLeerElegidoTieneTope: uno enorme se rechaza por lo que mide, sin leerlo.
func TestLeerElegidoTieneTope(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		nombre string
		mide   int64
		quiere error
	}{{"justo.png", maxAdjuntoBytes, nil}, {"enorme.png", maxAdjuntoBytes + 1, errAdjuntoGrande}, {"", 0, os.ErrNotExist}} {
		ruta := filepath.Join(dir, "no está")
		if c.nombre != "" {
			ruta = filepath.Join(dir, c.nombre)
			f, err := os.Create(ruta)
			if err != nil {
				t.Fatal(err)
			}
			if err := errors.Join(f.Truncate(c.mide), f.Close()); err != nil {
				t.Fatal(err)
			}
		}
		var fallo error
		hecho := make(chan struct{}, 1)
		leerElegido(func() ([]string, error) { return []string{ruta}, nil }, func(_ string, datos []byte, err error) {
			if fallo = err; err == nil && int64(len(datos)) != c.mide {
				fallo = errors.New("incompleto")
			}
			hecho <- struct{}{}
		})
		esperarRed(t, hecho)
		if !errors.Is(fallo, c.quiere) {
			t.Errorf("%q: %v; quería %v", c.nombre, fallo, c.quiere)
		}
	}
}
