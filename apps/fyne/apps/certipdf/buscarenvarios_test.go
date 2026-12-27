// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// abreLasRutas hace lo que `control.abrirRuta`, y apunta qué se abre.
func abreLasRutas(t *testing.T, p *Pantalla) *[]string {
	t.Helper()
	pdf, abiertas := p.doc.pdf, &[]string{}
	p.AlAbrirRuta = func(ruta string) {
		*abiertas = append(*abiertas, ruta)
		p.Cargar()
		doc, err := AbrirDocumento(t.Context(), pdf, ruta)
		if err != nil {
			p.FalloAlAbrir(err)
			return
		}
		p.Abrir(doc)
	}
	return abiertas
}

func abrirEnVarios(t *testing.T, p *Pantalla, w fyne.Window) *dialogoAbierto {
	t.Helper()
	c := &lienzoConAtajos{Canvas: w.Canvas(), atajos: map[string]func(fyne.Shortcut){}}
	p.Atajos(c)
	s := &desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}
	c.atajos[s.ShortcutName()](s)
	if p.dialogo == nil {
		t.Fatal("no se abre")
	}
	return p.dialogo
}

func esperarBusqueda(t *testing.T, a *dialogoAbierto) string {
	t.Helper()
	hasta(t, func() bool { return a.pie != nil && botonesDe(objetosDe(a.pie))["Volver"] != nil })
	return enLaLista(a)
}

// enLaLista es lo que se lee: los párrafos y, de cada hallazgo, su página.
func enLaLista(a *dialogoAbierto) string {
	var out []string
	for _, o := range objetosDe(a.cuerpo) {
		switch x := o.(type) {
		case *filaResultado:
			s := x.pagina + ": " + x.parr.Texto
			if x.actual {
				s = "*" + s
			}
			out = append(out, s)
		case *ui.Parrafo:
			if n := len(out); n == 0 || !strings.HasSuffix(out[n-1], ": "+x.Texto) {
				out = append(out, x.Texto)
			}
		}
	}
	return strings.Join(append(out, a.fallo), "\n")
}

func pulsarHallazgo(t *testing.T, a *dialogoAbierto, empieza string) {
	t.Helper()
	for _, o := range objetosDe(a.cuerpo) {
		if x, ok := o.(*filaResultado); ok && strings.HasPrefix(x.Nombre, empieza) {
			x.AlPulsar()
			return
		}
	}
	t.Fatalf("no está %q en\n%s", empieza, enLaLista(a))
}

func unEscaneo(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 60, 80))); err != nil {
		t.Fatal(err)
	}
	datos, err := motor.ImagenesAPDF([]motor.ImagenAPagina{{Datos: b.Bytes()}})
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func conContrasena(t *testing.T, datos []byte, clave string) []byte {
	t.Helper()
	doc, err := motor.LeerPDF(datos)
	if err != nil {
		t.Fatal(err)
	}
	datos, err = motor.ProtegerPDF(doc, motor.OpcionesProteccion{ContrasenaUsuario: clave, Permitir: motor.PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// Lo de cada documento va con su nombre, en el orden en que se leen; de los que no se han
// podido leer se dice por qué. Pulsar uno abre el suyo con la búsqueda puesta y ese delante.
func TestBuscarEnVariosDocumentos(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(2, "nada de ella"))
	d.meter("acta 10.pdf", paginasDeTexto(1, "Vino Aroa SOUTO tarde"))
	d.meter("acta 2.pdf", paginasDeTexto(3, "La señora Souto y otra: soutomaior"))
	d.meter("roto.pdf", []byte("%PDF-1.7\nno lo es"))
	d.meter("con clave.pdf", conContrasena(t, paginasDeTexto(1, "Souto"), "abre"))
	d.meter("escaneo.pdf", unEscaneo(t))
	d.meter("ella (copia).pdf", paginasDeTexto(1, "Souto"))
	w.Resize(fyne.NewSize(1280, 2000)) // caben todas las filas
	abiertas := abreLasRutas(t, p)

	p.abrirPanel(PanelBuscar)
	p.panel.buscarP.campo.PonerTexto("souto")
	p.halla.entera = true
	a := abrirEnVarios(t, p, w)
	if q, r := entradaDe(t, a, "Buscar").Texto(), rutasDe(t, a).Texto(); q != "souto" || r != "/Nóminas/" {
		t.Errorf("se propone buscar %q en %q", q, r)
	}
	entradaDe(t, a, "Buscar").PonerTexto("s")
	if !a.botonAplicar.Inerte {
		t.Error("con una letra se puede buscar")
	}
	entradaDe(t, a, "Buscar").PonerTexto("souto")
	rutasDe(t, a).PonerTexto("/Nóminas/\n/Nóminas/no está.pdf")
	pulsarDelPie(t, a)
	const quiero = `Resultados: 5. Documentos: 3 de 7.
Documentos que no se han podido leer, o no del todo: 4.
acta 2.pdf · 3
Página 1: Hoja 1 La señora Souto y otra: soutomaior
Página 2: Hoja 2 La señora Souto y otra: soutomaior
Página 3: Hoja 3 La señora Souto y otra: soutomaior
acta 10.pdf · 1
Página 1: Hoja 1 Vino Aroa SOUTO tarde
ella (copia).pdf · 1
Página 1: Hoja 1 Souto
con clave.pdf
Este documento está protegido
escaneo.pdf
Páginas con texto que no se puede leer (un escaneo, por ejemplo), para revisar a mano: 1.
roto.pdf
Este PDF está dañado y no se puede leer. Si tienes el original, vuelve a exportarlo desde la aplicación que lo creó.
/Nóminas/no está.pdf
`
	if dice := esperarBusqueda(t, a); !strings.HasPrefix(dice, quiero) {
		t.Errorf("dice\n%s", dice)
	}
	if a.dlg.Titulo != "Buscar en varios PDF: «souto»" {
		t.Errorf("el título es %q", a.dlg.Titulo)
	}

	pulsarHallazgo(t, a, "Página 2. ")
	abierto(t, p)
	hasta(t, func() bool { return p.halla.hay() })
	if !slices.Equal(*abiertas, []string{"/Nóminas/acta 2.pdf"}) || p.dialogo != nil {
		t.Errorf("abre %q", *abiertas)
	}
	if p.halla.cual != 1 || p.PaginaActual != 2 || len(p.halla.lista) != 3 || !p.PanelAbierto {
		t.Errorf("va al %d de %d, página %d", p.halla.cual, len(p.halla.lista), p.PaginaActual)
	}
	if q := p.panel.buscarP.campo.Texto(); q != "souto" || !p.halla.entera || p.buscarEn != nil {
		t.Errorf("en el buscador pone %q", q)
	}

	// La lista sigue ahí, por el que se abrió, mientras no se busque otra cosa.
	a = abrirEnVarios(t, p, w)
	if dice := enLaLista(a); !strings.Contains(dice, "\n*Página 2: Hoja 2 ") || strings.Count(dice, "*") != 1 {
		t.Errorf("al volver dice\n%s", dice)
	}
	// Del mismo documento, sin abrirlo otra vez.
	pulsarHallazgo(t, a, "Página 3. ")
	hasta(t, func() bool { return p.PaginaActual == 3 && p.halla.cual == 2 })
	if len(*abiertas) != 1 {
		t.Error("vuelve a abrir el que ya se ve")
	}
	p.panel.buscarP.campo.PonerTexto("aroa")
	if a = abrirEnVarios(t, p, w); a.botonAplicar == nil || entradaDe(t, a, "Buscar").Texto() != "aroa" {
		t.Error("con otra búsqueda escrita sale la lista de antes")
	}
	a.descartar()
	p.panel.Abrir(PanelPaginas)
	if a = abrirEnVarios(t, p, w); a.botonAplicar != nil {
		t.Error("cerrado el buscador, la lista se pierde")
	}
	botonesDe(objetosDe(a.pie))["Volver"].AlPulsar()
	if q, r := entradaDe(t, a, "Buscar").Texto(), rutasDe(t, a).Texto(); q != "souto" || r != "/Nóminas/\n/Nóminas/no está.pdf" {
		t.Errorf("al volver se propone %q en %q", q, r)
	}
}

// Lo escrito sin guardar se pregunta antes de abrir otro, y el que se ve se lee con su contraseña.
func TestAbrirUnHallazgoPreguntaPorLoSinGuardar(t *testing.T) {
	p, d, w := abrirDeVerdad(t, formularioDeDatos(t, "Ana"))
	d.meter("otro.pdf", paginasDeTexto(1, "Ana Lens"))
	abiertas := abreLasRutas(t, p)
	p.panel.respuestas().poner(p.Contenido.Campos[0], "sin guardar")
	if !p.HayRespuestas() {
		t.Fatal("no hay nada sin guardar")
	}
	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("Ana Lens")
	pulsarDelPie(t, a)
	esperarBusqueda(t, a)
	pulsarHallazgo(t, a, "Página 1. Hoja 1")
	if len(*abiertas) != 0 {
		t.Fatalf("no pregunta, y abre %q", *abiertas)
	}
	pulsarElDe(t, w, p.t("ui.cancel"))
	if p.dialogo != a || p.buscarEn != nil {
		t.Error("cancelar pierde la lista")
	}
	pulsarHallazgo(t, a, "Página 1. Hoja 1")
	pulsarElDe(t, w, p.t("pdf.fill.discard"))
	abierto(t, p)
	hasta(t, func() bool { return p.halla.hay() })
	if p.doc.Ruta() != "/Nóminas/otro.pdf" {
		t.Errorf("se ve %q", p.doc.Ruta())
	}
}

// Si el del hallazgo no llegó a abrirse, el siguiente que se abra no carga con su búsqueda.
func TestElHallazgoDeOtroNoSeQuedaEsperando(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	d.meter("otro.pdf", paginasDeTexto(1, "x"))
	abreLasRutas(t, p)
	p.buscarEn = &porBuscar{busqueda: busqueda{consulta: "Hoja"}, ruta: "/Nóminas/borrado.pdf"}
	p.AlAbrirRuta("/Nóminas/otro.pdf")
	abierto(t, p)
	if p.buscarEn != nil || p.halla.consulta != "" {
		t.Errorf("busca %q", p.halla.consulta)
	}
}

func TestUnoDelEquipoSeAbreConUnaCopia(t *testing.T) {
	dir := t.TempDir()
	suelto := filepath.Join(dir, "suelto.pdf")
	if err := os.WriteFile(suelto, paginasDeTexto(2, "la fianza"), 0o600); err != nil {
		t.Fatal(err)
	}
	elegirVariosPDF = func(string) ([]string, error) { return []string{suelto}, nil }
	t.Cleanup(func() {
		elegirVariosPDF = func(s string) ([]string, error) { return ficheros.ElegirConTipos(s, "pdf") }
	})
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, "la fianza"))
	libre := p.doc.datos
	p.doc.datos, p.doc.clave = conContrasena(t, libre, "abre"), "abre"
	d.contenido[p.doc.ID()] = [][]byte{p.doc.datos}
	abiertas := abreLasRutas(t, p)
	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("fianza")
	rutasDe(t, a).PonerTexto("/Nóminas/Contrato.pdf")
	accionQueEmpieza(t, a, "Añadir PDF de este equipo").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "suelto.pdf") != nil })
	pulsarDelPie(t, a)
	// El que se ve se lee con su contraseña.
	if dice := esperarBusqueda(t, a); !strings.HasPrefix(dice, "Resultados: 3. Documentos: 2 de 2.\nContrato.pdf · 1\n") ||
		!strings.Contains(dice, "suelto.pdf · 2\nGuarda una copia en la carpeta PDF de tu Drive y la abre aquí.") {
		t.Errorf("dice\n%s", dice)
	}
	d.contenido[p.doc.ID()] = [][]byte{libre}
	pulsarHallazgo(t, a, "Página 2. ")
	hasta(t, func() bool { return len(*abiertas) == 1 })
	abierto(t, p)
	if !slices.Equal(d.nombres(), []string{"Contrato.pdf", "suelto.pdf"}) {
		t.Errorf("en Drive hay %q", d.nombres())
	}
	// El siguiente va a la misma copia.
	a = abrirEnVarios(t, p, w)
	pulsarHallazgo(t, a, "Página 1. Hoja 1 la fianza") // el de Contrato.pdf
	hasta(t, func() bool { return len(*abiertas) == 2 })
	abierto(t, p)
	a = abrirEnVarios(t, p, w)
	pulsarHallazgo(t, a, "Página 2. ")
	if !slices.Equal(*abiertas, []string{"/PDF/suelto.pdf", "/Nóminas/Contrato.pdf", "/PDF/suelto.pdf"}) || len(d.nombres()) != 2 {
		t.Errorf("abre %q", *abiertas)
	}
	abierto(t, p)
	// Si son de varias carpetas, cada uno sale con la suya.
	a = abrirEnVarios(t, p, w)
	botonesDe(objetosDe(a.pie))["Volver"].AlPulsar()
	rutasDe(t, a).PonerTexto("/Nóminas/\n/PDF/")
	pulsarDelPie(t, a)
	if dice := esperarBusqueda(t, a); !strings.Contains(dice, "\n/Nóminas/Contrato.pdf · 1\n") || !strings.Contains(dice, "\n/PDF/suelto.pdf · 2\n") {
		t.Errorf("dice\n%s", dice)
	}
}

// Dos a la vez y no más, y parar deja lo encontrado y dice cuántos faltan.
func TestPararDeBuscarEnVarios(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	for i := range 6 {
		d.meter(fmt.Sprintf("%d.pdf", i+1), paginasDeTexto(1, "aquí está"))
	}
	var ahora, empezados atomic.Int32
	seguir := make(chan struct{})
	d.alBajar = func(string) {
		ahora.Add(1)
		empezados.Add(1)
		<-seguir
		ahora.Add(-1)
	}
	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("está")
	pulsarDelPie(t, a)
	hasta(t, func() bool { return ahora.Load() == buscadosALaVez })
	time.Sleep(50 * time.Millisecond)
	if n := ahora.Load(); n != 2 { // ninguna acaba hasta `seguir`
		t.Errorf("hay %d a la vez", n)
	}
	seguir <- struct{}{}
	hasta(t, func() bool {
		dice := enLaLista(a)
		return empezados.Load() == 3 && strings.Contains(dice, "1 de 7\n") && strings.Contains(dice, ".pdf · 1\nPágina 1: Hoja 1 aquí está")
	})
	a.dlg.Descartar() // cerrar a medias es parar
	if p.dialogo != a || !botonesDe(objetosDe(a.pie))["Trabajando…"].Inerte {
		t.Error("cerrar a medias pierde lo encontrado")
	}
	close(seguir)
	if dice := esperarBusqueda(t, a); !strings.HasPrefix(dice, "Resultados: 3. Documentos: 3 de 3.\nSe ha parado. Sin empezar: 4.\n1.pdf · 1\n") {
		t.Errorf("parada, dice\n%s", dice)
	}
	a.dlg.Descartar()
	if p.dialogo != nil {
		t.Error("acabada, no se cierra")
	}
}

// Ir a un hallazgo no para la búsqueda; empezar otra, sí.
func TestOtraBusquedaParaLaDeAntes(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, "aquí está"))
	d.meter("otro.pdf", paginasDeTexto(1, "aquí está"))
	seguir := make(chan struct{})
	d.alBajar = func(string) { <-seguir }
	abreLasRutas(t, p)
	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("está")
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(enLaLista(a), "Contrato.pdf · 1") })
	primera := p.enVarios
	pulsarHallazgo(t, a, "Página 1. ")
	if p.dialogo != nil || primera.acabada || primera.parar.Load() {
		t.Error("ir a un hallazgo la para")
	}
	p.panel.buscarP.campo.PonerTexto("aquí")
	a = abrirEnVarios(t, p, w)
	pulsarDelPie(t, a)
	hasta(t, func() bool { return p.enVarios != primera })
	if !primera.parar.Load() {
		t.Error("sigue buscando lo de antes")
	}
	close(seguir)
	if dice := esperarBusqueda(t, a); !strings.HasPrefix(dice, "Resultados: 2. ") {
		t.Errorf("dice\n%s", dice)
	}
}

// Uno que acaba tarde va en su sitio, por delante, y cada fila sigue teniendo su alto.
func TestVariosLlegaTardeElPrimero(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	lento := d.meter("1.pdf", paginasDeTexto(3, "aquí está"))
	d.meter("2.pdf", paginasDeTexto(1, "aquí está"))
	d.meter("3.pdf", paginasDeTexto(1, "aquí está"))
	w.Resize(fyne.NewSize(1280, 2000))
	seguir := make(chan struct{})
	d.alBajar = func(id string) {
		if id == lento.ID {
			<-seguir
		}
	}
	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("está")
	pulsarDelPie(t, a)
	hasta(t, func() bool { return strings.Contains(enLaLista(a), "3.pdf · 1") })
	close(seguir)
	if dice := esperarBusqueda(t, a); !strings.Contains(dice, ".\n1.pdf · 3\n") {
		t.Errorf("dice\n%s", dice)
	}
	altos := map[float32]int{}
	for _, o := range objetosDe(a.cuerpo) {
		if x, ok := o.(*filaResultado); ok {
			altos[x.Size().Height]++
		}
	}
	if len(altos) != 1 {
		t.Errorf("los hallazgos miden %v", altos)
	}
}

// Con miles solo se pintan las que se ven, y las flechas van de una a otra.
func TestLaListaDeVariosEsVirtual(t *testing.T) {
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, "x"))
	d.meter("largo.pdf", paginasDeTexto(maxResultados+20, "otra vez"))
	d.meter("z.pdf", paginasDeTexto(2, "otra vez"))
	abreLasRutas(t, p)
	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("otra vez")
	pulsarDelPie(t, a)
	dice := esperarBusqueda(t, a)
	if !strings.Contains(dice, "largo.pdf · 320\nSe ven 300 de 320\nPágina 1: ") {
		t.Errorf("dice\n%s", dice)
	}
	if n := strings.Count(dice, "\nPágina "); n == 0 || n > 20 {
		t.Errorf("pinta %d", n)
	}
	lista, _ := primero[*widget.List](objetosDe(a.cuerpo))
	filas := func() (out []*filaResultado) {
		for _, o := range objetosDe(a.cuerpo) {
			if x, ok := o.(*filaResultado); ok {
				out = append(out, x)
			}
		}
		return out
	}
	enfocada := func() string {
		f, _ := w.Canvas().Focused().(*filaResultado)
		if f == nil {
			return ""
		}
		return f.pagina
	}
	tecla := func(k fyne.KeyName) { w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k}) }
	lista.ScrollTo(300) // la última de largo.pdf; detrás va la cabecera de z.pdf
	w.Canvas().Focus(filas()[len(filas())-1])
	if enfocada() != "Página 300" {
		t.Fatalf("abajo está %q", enfocada())
	}
	tecla(fyne.KeyDown)
	if enfocada() != "Página 1" {
		t.Errorf("abajo va a %q", enfocada())
	}
	tecla(fyne.KeyDown)
	tecla(fyne.KeyDown)
	if enfocada() != "Página 2" {
		t.Errorf("al final se queda en %q", enfocada())
	}
	for range 3 {
		tecla(fyne.KeyUp)
	}
	if enfocada() != "Página 299" {
		t.Errorf("hacia arriba va a %q", enfocada())
	}
	tecla(fyne.KeyReturn)
	abierto(t, p)
	hasta(t, func() bool { return p.halla.hay() })
	if p.PaginaActual != 299 || p.halla.cual != 298 {
		t.Errorf("Intro va al %d, en la %d", p.halla.cual, p.PaginaActual)
	}
	// La lista vuelve a salir por él.
	if dice := enLaLista(abrirEnVarios(t, p, w)); !strings.Contains(dice, "\n*Página 299: ") {
		t.Errorf("al volver dice\n%s", dice)
	}
}

// En una ventana estrecha el buscador va en un cajón que tapa el documento: el diálogo sale
// desde él y, al ir a un hallazgo, se cierra.
func TestVariosEnUnaVentanaEstrecha(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(3, "la renta"))
	abreLasRutas(t, p)
	w.Resize(fyne.NewSize(390, 800))
	p.abrirPanel(PanelBuscar)
	p.panel.buscarP.campo.PonerTexto("renta")
	if !p.enCajon() || !p.hayAlgoDelante() {
		t.Fatal("no va en el cajón")
	}
	pulsarElDe(t, w, "En varios PDF…")
	a := p.dialogo
	if a == nil {
		t.Fatal("desde el cajón no se abre")
	}
	if abrirEnVarios(t, p, w) != a {
		t.Error("con el diálogo abierto, el atajo abre otro")
	}
	entradaDe(t, a, "Buscar").PonerTexto("la renta")
	pulsarDelPie(t, a)
	esperarBusqueda(t, a)
	pulsarHallazgo(t, a, "Página 3. ")
	hasta(t, func() bool { return p.halla.hay() })
	if p.PanelAbierto || p.hayAlgoDelante() || p.halla.cual != 2 || p.PaginaActual != 3 {
		t.Errorf("abierto %v, va al %d en la %d", p.PanelAbierto, p.halla.cual, p.PaginaActual)
	}
	p.abrirPanel(PanelBuscar)
	if q := p.panel.buscarP.campo.Texto(); q != "la renta" || !p.halla.hay() || p.halla.cual != 2 {
		t.Errorf("al abrirlo pone %q y va al %d", q, p.halla.cual)
	}
}

// El índice de texto completo se guarda en preferencias, se reutiliza sin volver a descargar los
// PDF sin cambios y abre el hallazgo directamente en su página.
func TestIndiceDeTextoPersistenteYDesdeCache(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, d, w := abrirDeVerdad(t, paginasDeTexto(2, "clausula alfa"), func(p *Pantalla) { p.Almacen = memoria })
	d.meter("uno.pdf", paginasDeTexto(3, "clausula beta"))
	d.meter("dos.pdf", paginasDeTexto(2, "clausula gamma"))
	w.Resize(fyne.NewSize(1280, 2000))
	abiertas := abreLasRutas(t, p)

	var bajadas atomic.Int32
	d.alBajar = func(string) { bajadas.Add(1) }

	a := abrirEnVarios(t, p, w)
	if !strings.Contains(enElDialogo(a), p.t("pdf.index.empty")) {
		t.Errorf("sin indexar no muestra estado vacío:\n%s", enElDialogo(a))
	}
	entradaDe(t, a, "Buscar").PonerTexto("clausula")
	pulsarDelPie(t, a)
	esperarBusqueda(t, a)
	if n := bajadas.Load(); n != 2 {
		t.Errorf("primera búsqueda descargó %d ficheros, esperaba 2", n)
	}
	crudo := memoria[claveIndiceTexto]
	if crudo == "" {
		t.Fatal("el índice no se ha guardado en Almacen")
	}
	idx, err := motor.CargarIndiceDeTexto([]byte(crudo))
	if err != nil || len(idx.Documentos) != 3 {
		t.Fatalf("índice guardado inválido: %d docs, err=%v", len(idx.Documentos), err)
	}
	a.descartar()

	// Simular nueva sesión recargando el índice desde Almacen.
	p.indiceTexto = nil
	p.enVarios = nil
	bajadas.Store(0)

	a = abrirEnVarios(t, p, w)
	estadoEsperado := p.tv("pdf.index.status", i18n.Vars{"n": 3})
	if !strings.Contains(enElDialogo(a), estadoEsperado) {
		t.Errorf("esperaba estado %q en:\n%s", estadoEsperado, enElDialogo(a))
	}
	entradaDe(t, a, "Buscar").PonerTexto("beta")
	pulsarDelPie(t, a)
	dice := esperarBusqueda(t, a)
	if n := bajadas.Load(); n != 0 {
		t.Errorf("desde caché descargó %d ficheros", n)
	}
	if !strings.Contains(dice, p.t("pdf.index.fromCache")) || !strings.Contains(dice, "uno.pdf · 3") {
		t.Errorf("búsqueda cacheada dice:\n%s", dice)
	}
	pulsarHallazgo(t, a, "Página 2. ")
	abierto(t, p)
	hasta(t, func() bool { return p.halla.hay() })
	if !slices.Equal(*abiertas, []string{"/Nóminas/uno.pdf"}) || p.PaginaActual != 2 {
		t.Errorf("abrió %q en página %d", *abiertas, p.PaginaActual)
	}
}

// Solo se reindexan los PDF nuevos o modificados, se purgan los borrados, y «Actualizar»,
// «Vaciar» y desactivar el índice funcionan como se espera.
func TestIndiceIncrementalActualizarYVaciar(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, d, w := abrirDeVerdad(t, paginasDeTexto(1, "termino portada"), func(p *Pantalla) { p.Almacen = memoria })
	fA := d.meter("a.pdf", paginasDeTexto(1, "termino inicial"))
	fB := d.meter("b.pdf", paginasDeTexto(1, "termino fijo"))
	d.mu.Lock()
	for i := range d.ficheros {
		d.ficheros[i].Version = 1
		d.ficheros[i].SizeBytes = int64(len(d.contenido[d.ficheros[i].ID][0]))
	}
	d.mu.Unlock()
	w.Resize(fyne.NewSize(1280, 2000))

	var mu sync.Mutex
	var bajados []string
	d.alBajar = func(id string) {
		mu.Lock()
		bajados = append(bajados, id)
		mu.Unlock()
	}

	a := abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("termino")
	pulsarDelPie(t, a)
	esperarBusqueda(t, a)
	a.descartar()

	// Modificar a.pdf, borrar b.pdf y añadir c.pdf.
	nuevosA := paginasDeTexto(1, "termino renovado")
	nuevosC := paginasDeTexto(1, "termino nuevo")
	fC := d.meter("c.pdf", nuevosC)
	d.mu.Lock()
	d.contenido[fA.ID] = append(d.contenido[fA.ID], nuevosA)
	for i := range d.ficheros {
		switch d.ficheros[i].ID {
		case fA.ID:
			d.ficheros[i].Version = 2
			d.ficheros[i].SizeBytes = int64(len(nuevosA))
		case fC.ID:
			d.ficheros[i].Version = 1
			d.ficheros[i].SizeBytes = int64(len(nuevosC))
		}
	}
	d.ficheros = slices.DeleteFunc(d.ficheros, func(f api.File) bool { return f.ID == fB.ID })
	delete(d.contenido, fB.ID)
	d.mu.Unlock()

	mu.Lock()
	bajados = nil
	mu.Unlock()
	p.enVarios = nil
	a = abrirEnVarios(t, p, w)
	entradaDe(t, a, "Buscar").PonerTexto("termino")
	pulsarDelPie(t, a)
	dice := esperarBusqueda(t, a)

	mu.Lock()
	gotBajados := slices.Clone(bajados)
	mu.Unlock()
	slices.Sort(gotBajados)
	esperados := []string{fA.ID, fC.ID}
	slices.Sort(esperados)
	if !slices.Equal(gotBajados, esperados) {
		t.Errorf("actualización incremental descargó %q, esperaba solo %q", gotBajados, esperados)
	}
	if !strings.Contains(dice, "renovado") || !strings.Contains(dice, "nuevo") || strings.Contains(dice, "fijo") {
		t.Errorf("resultados incrementales:\n%s", dice)
	}
	idx, err := motor.CargarIndiceDeTexto([]byte(memoria[claveIndiceTexto]))
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(idx.Documentos, func(doc motor.DocIndexado) bool { return doc.Ruta == "/Nóminas/b.pdf" }) {
		t.Error("b.pdf borrado no se purgó del índice")
	}
	if len(idx.Documentos) != 3 {
		t.Errorf("el índice tiene %d documentos, esperaba 3", len(idx.Documentos))
	}

	// Volver al formulario y probar «Actualizar índice» y «Vaciar índice».
	botonesDe(objetosDe(a.pie))["Volver"].AlPulsar()
	mu.Lock()
	bajados = nil
	mu.Unlock()
	accionQueEmpieza(t, a, p.t("pdf.index.rebuild")).AlPulsar()
	hasta(t, func() bool {
		mu.Lock()
		n := len(bajados)
		mu.Unlock()
		return n == 2 && !accionQueEmpieza(t, a, p.t("pdf.index.rebuild")).Inerte
	})
	accionQueEmpieza(t, a, p.t("pdf.index.clear")).AlPulsar()
	if memoria[claveIndiceTexto] != "" || len(p.indiceTexto.Documentos) != 0 {
		t.Error("vaciar índice no limpió memoria y almacén")
	}
	if !strings.Contains(enElDialogo(a), p.t("pdf.index.empty")) {
		t.Errorf("tras vaciar no muestra vacío:\n%s", enElDialogo(a))
	}

	// Desactivar «Usar índice de texto completo» hace búsqueda directa sin volver a poblar el índice.
	marcarEn(t, a, p.t("pdf.index.use"))
	entradaDe(t, a, "Buscar").PonerTexto("renovado")
	pulsarDelPie(t, a)
	dice = esperarBusqueda(t, a)
	if !strings.Contains(dice, "a.pdf · 1") || strings.Contains(dice, p.t("pdf.index.fromCache")) {
		t.Errorf("sin índice dice:\n%s", dice)
	}
	if memoria[claveIndiceTexto] != "" {
		t.Error("con el índice desactivado se escribió en Almacen")
	}
}
