// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package escritorio

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Lo de macOS que se puede mirar sin enseñar nada en la pantalla de nadie. El hilo principal
// lo pone el TestMain de barratitulo_darwin_test.go.

// TestElDockLlevaLaBarraYSeQuedaLimpio: a la mitad, la mitad de la barra; al acabar, el icono
// de siempre. VISTO EN ROJO sin el `contentView = nil` y pintando la barra entera.
func TestElDockLlevaLaBarraYSeQuedaLimpio(t *testing.T) {
	ponerDelegadoPrueba() // crea la aplicación
	for _, f := range []float64{0.5, 0.9} {
		if err := Progreso("eu.sytue.drive", f); err != nil {
			t.Fatal(err)
		}
		if got := barraPintada(); math.Abs(got-f) > 0.06 {
			t.Errorf("con %.0f %% se pinta el %.0f %% de la barra", f*100, got*100)
		}
	}
	if err := Progreso("eu.sytue.drive", -1); err != nil {
		t.Fatal(err)
	}
	if got := barraPintada(); got != -1 {
		t.Errorf("ha acabado y el icono sigue con barra (%v)", got)
	}
}

// TestElDelegadoDaElMenuDelDock: el delegado de la aplicación es de GLFW y no tiene el
// método; se le añade, y volver a poner las acciones cambia las que da. VISTO EN ROJO sin el
// `class_addMethod`.
func TestElDelegadoDaElMenuDelDock(t *testing.T) {
	ponerDelegadoPrueba()
	if got := menuDockPuesto(); got != "" {
		t.Fatalf("antes de poner nada ya da %q", got)
	}
	for _, a := range [][]AccionRapida{
		{{"Escribir un correo", "sytue-mail:/?action=compose"}},
		{{"Nueva «nota»", "sytue-notes:/?action=create"}, {"Otra", "sytue-notes:/"}},
	} {
		if err := menuDelDock(a); err != nil {
			t.Fatal(err)
		}
		want := ""
		for _, x := range a {
			want += x.Titulo + "|" + x.URL + "\n"
		}
		if got := menuDockPuesto(); got != want {
			t.Errorf("el Dock enseña %q, y se esperaba %q", got, want)
		}
	}
}

// TestElEquipoAvisaDeQueSeDuerme: con los avisos de NSWorkspace, que no salen del proceso.
// VISTO EN ROJO con los números cambiados y sin cerrar la cola al parar.
func TestElEquipoAvisaDeQueSeDuerme(t *testing.T) {
	c := make(chan SucesoEquipo, 8)
	parar, err := AlSuceso(func(s SucesoEquipo) { c <- s })
	if err != nil {
		t.Fatal(err)
	}
	fingirSuceso(false)
	fingirSuceso(true)
	var got []SucesoEquipo
	for range 2 {
		select {
		case s := <-c:
			got = append(got, s)
		case <-time.After(5 * time.Second):
			t.Fatalf("solo han llegado %v", got)
		}
	}
	if !slices.Equal(got, []SucesoEquipo{Suspende, Reanuda}) {
		t.Errorf("han llegado %v", got)
	}
	parar()
	parar()
	fingirSuceso(false)
	if s, ok := espera(c); ok {
		t.Errorf("después de parar ha llegado %v", s)
	}
}

// TestLosMandosDeUnVideoSoltadoNoHacenNada: el sistema puede pulsar lo que ya no está. VISTO
// EN ROJO sin comparar la sesión.
func TestLosMandosDeUnVideoSoltadoNoHacenNada(t *testing.T) {
	hecho := make(chan string, 8)
	di := func(s string) func() { return func() { hecho <- s } }
	mediosMu.Lock()
	mediosAhora = &mediosMac{sesion: 7, mandos: MandosDeMedio{
		Alternar: di("alternar"), Reproducir: di("reproducir"), Pausar: di("pausar"),
		Buscar: func(d time.Duration) { hecho <- d.String() },
	}}
	mediosMu.Unlock()
	t.Cleanup(func() { mediosAhora = nil })
	for i, quiere := range []string{"alternar", "reproducir", "pausar", "1m30.5s"} {
		pulsarMando(7, i, 90.5)
		if got, _ := espera(hecho); got != quiere {
			t.Errorf("el mando %d hace %q, y se esperaba %q", i, got, quiere)
		}
	}
	pulsarMando(6, 2, 0)
	if got, ok := espera(hecho); ok {
		t.Errorf("un mando de otro vídeo ha hecho %q", got)
	}
}

// TestSinPaqueteNoSePideNada: en un `go run` o en estas pruebas, lo que iría a nombre de la
// app no existe, y contestar que no es lo que deja la interfaz sin botones muertos. VISTO EN
// ROJO sin `hayPaquete` en los mandos.
func TestSinPaqueteNoSePideNada(t *testing.T) {
	if hayPaquete() {
		t.Skip("las pruebas corren empaquetadas")
	}
	_, errMedios := AbrirMedios("eu.sytue.cast", "Sytue Cast", MandosDeMedio{})
	for nombre, err := range map[string]error{
		"aviso":     Avisar(Aviso{Titulo: "x"}),
		"acciones":  PonerAccionesRapidas("eu.sytue.mail", nil),
		"reciente":  ApuntarReciente(filepath.Join(t.TempDir(), "acta.odt"), ""),
		"olvidar":   OlvidarRecientes(),
		"mandos":    errMedios,
		"arrastrar": ArrastrarFuera(1, []FicheroFuera{{Ruta: "/tmp/x"}}), // fuera del hilo de la interfaz
	} {
		if !errors.Is(err, ErrNoDisponible) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if b, texto := AccionesDeAviso(); b || texto {
		t.Error("sin paquete se ofrecen botones en un aviso que no va a salir")
	}
	if r := Recientes(); r != nil {
		t.Errorf("sin paquete hay recientes: %v", r)
	}
}

// TestLosMismosBotonesSonLaMismaCategoria: si cada aviso registrara la suya, el sistema las
// acumularía sin fin; y si dos juegos de botones compartieran nombre, el primer aviso
// enseñaría los del segundo. VISTO EN ROJO con un nombre fijo.
func TestLosMismosBotonesSonLaMismaCategoria(t *testing.T) {
	leer := []Accion{{ID: "leer", Titulo: "Marcar como leída"}}
	n1, b1 := categoriaDe(leer)
	n2, _ := categoriaDe(slices.Clone(leer))
	n3, _ := categoriaDe([]Accion{{ID: "leer", Titulo: "Mark as read"}})
	if n1 == "" || n1 != n2 || n1 == n3 {
		t.Errorf("las categorías son %q, %q y %q", n1, n2, n3)
	}
	if want := `[{"id":"leer","titulo":"Marcar como leída","texto":false,"sugerencia":"","abre":false}]`; b1 != want {
		t.Errorf("los botones van como %s", b1)
	}
	if n, b := categoriaDe([]Accion{{ID: "sin título"}}); n != "" || b != "" {
		t.Errorf("sin botones que enseñar sale la categoría %q %q", n, b)
	}
}

// TestLaVistaRapidaEncuentraLosFicheros: el panel busca quién lo gobierna por la cadena de
// respondedores, y las ventanas no son nuestras. VISTO EN ROJO sin colgarlo de la aplicación.
func TestLaVistaRapidaEncuentraLosFicheros(t *testing.T) {
	ponerDelegadoPrueba()
	if !HayVistaRapida() {
		t.Fatal("macOS siempre la tiene")
	}
	for _, rutas := range [][]string{{"/tmp/a.psd", "/tmp/b c.pages"}, {"/tmp/ñ.key"}} {
		if err := vistaDe(rutas, 0, false); err != nil {
			t.Fatal(err)
		}
		if got := vistaPreparada(); got != len(rutas) {
			t.Errorf("el panel encontraría %d ficheros de %d", got, len(rutas))
		}
	}
}

// TestUnaPromesaSeCumpleDondeSeSuelta: con su nombre saneado, y una de un arrastre anterior ya
// no escribe nada. VISTO EN ROJO sin vaciar las promesas al empezar otro arrastre.
func TestUnaPromesaSeCumpleDondeSeSuelta(t *testing.T) {
	baja := FicheroFuera{Nombre: "../acta.txt", Escribir: func(d string) error { return os.WriteFile(d, []byte("hola"), 0o600) }}
	r := prometer([]FicheroFuera{baja, {Ruta: "/tmp/ya está.txt"}})
	if r[0].Nombre != ".._acta.txt" && strings.ContainsAny(r[0].Nombre, `/\`) || r[0].Promesa == 0 || r[1].Promesa != 0 || r[1].Nombre != "ya está.txt" {
		t.Fatalf("se arrastra %+v", r)
	}
	destino := filepath.Join(t.TempDir(), "acta.txt")
	if err := cumplir(r[0].Promesa, destino); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(destino); err != nil || string(b) != "hola" {
		t.Fatalf("%q, %v", b, err)
	}
	prometer([]FicheroFuera{baja})
	if err := cumplir(r[0].Promesa, filepath.Join(t.TempDir(), "x")); !errors.Is(err, ErrNoDisponible) {
		t.Errorf("una promesa de otro arrastre se cumple: %v", err)
	}
}

// textosPrueba son los del menú, cada uno su propia clave.
func textosPrueba(antes string) map[string]string {
	m := map[string]string{}
	for k := range TextosDelMenu {
		m[k] = antes + k
	}
	return m
}

// TestElMenuDeMacOSSaleEnteroYTraducido: sobre una barra como la de GLFW, todo lo que trae en
// inglés cambia, lo que falta se añade en su sitio y volver a ponerlo (otro idioma) no lo
// duplica. VISTO EN ROJO sin quitar lo puesto antes y sin traducir el menú Ventana.
func TestElMenuDeMacOSSaleEnteroYTraducido(t *testing.T) {
	ponerDelegadoPrueba()
	barraPrueba()
	for _, idioma := range []string{"x ", "es "} {
		if err := menuEnBarra(Menu{Textos: textosPrueba(idioma), Acciones: []AccionRapida{{"Nueva nota", "sytue-notes:/?action=create"}}}); err != nil {
			t.Fatal(err)
		}
		want := strings.ReplaceAll(`
  @orderFrontStandardAboutPanel:
  @ajustes|,
  @servicios
  @hide:|h
  @hideOtherApplications:
  @unhideAllApplications:
  @terminate:|q
@archivo
  Nueva nota
  @recientes
  @cerrar|w
@edicion
  @deshacer|z
  @rehacer|Z
  @cortar|x
  @copiar|c
  @pegar|v
  @seleccionar|a
@ventana
  @performMiniaturize:|m
  @performZoom:
  @arrangeInFront:
  @toggleFullScreen:|f
@ayuda
  @atajos
`, "@", idioma)
		if got := menuPuesto(); got != want {
			t.Errorf("el menú queda así:\n%s", got)
		}
	}
}

// TestLasTeclasDelMenuLleganUnaVez: el menú se queda la tecla antes que la ventana, así que lo
// que no reenvíe se pierde y lo que reenvíe dos veces pega dos veces. VISTO EN ROJO sin añadir
// `paste:` al delegado y con el número de Rehacer en Deshacer.
func TestLasTeclasDelMenuLleganUnaVez(t *testing.T) {
	ponerDelegadoPrueba()
	barraPrueba()
	var hechas []Orden
	if err := menuEnBarra(Menu{Textos: textosPrueba(""), Hacer: func(o Orden, _ uintptr) { hechas = append(hechas, o) }}); err != nil {
		t.Fatal(err)
	}
	for tecla, quiere := range map[byte]Orden{
		'z': OrdenDeshacer, 'Z': OrdenRehacer, 'x': OrdenCortar, 'c': OrdenCopiar, 'v': OrdenPegar, 'a': OrdenSeleccionar, ',': OrdenAjustes,
	} {
		hechas = nil
		if cogida := pulsarMenu(tecla); !cogida || !slices.Equal(hechas, []Orden{quiere}) {
			t.Errorf("⌘%c: la coge el menú = %v, y hace %v (se esperaba %v)", tecla, cogida, hechas, quiere)
		}
	}
	hechas = nil
	if pulsarMenu('k') || hechas != nil {
		t.Error("⌘K es de la paleta de la suite, y se la queda el menú")
	}
}

// TestUnEnlaceSeComparteComoEnlace: con uno, el sistema ofrece lo de los enlaces; una frase es
// texto aunque también valga como dirección. VISTO EN ROJO dando por enlace todo lo que
// `NSURL` admite.
func TestUnEnlaceSeComparteComoEnlace(t *testing.T) {
	for _, c := range []struct {
		rutas  []string
		texto  string
		quiere int
	}{
		{nil, "https://cast.sytue.eu/v/abc", 1},
		{nil, "nota:recuerda", 100},
		{nil, "javascript:alert(1)", 100},
		{[]string{"/tmp/a.pdf", "/tmp/b ñ.pdf"}, "", 2},
		{[]string{"/tmp/a.pdf"}, "Acta", 101},
	} {
		if got := sonEnlaces(c.rutas, c.texto); got != c.quiere {
			t.Errorf("%v %q: %d, y se esperaba %d", c.rutas, c.texto, got, c.quiere)
		}
	}
}

// TestCadaServicioLlegaConLoSuyo: el sistema los llama por su nombre del Info.plist, con el
// texto o los ficheros de un portapapeles que no es el de la persona. VISTO EN ROJO sin el
// método `subir:` y mandando también la ruta como texto.
func TestCadaServicioLlegaConLoSuyo(t *testing.T) {
	type pedido struct {
		servicio, texto string
		rutas           int
	}
	c := make(chan pedido, 4)
	AlServicio(func(s, texto string, rutas []string) { c <- pedido{s, texto, len(rutas)} })
	t.Cleanup(func() { quienSirve.Store(nil) })
	acta := filepath.Join(t.TempDir(), "acta ñ.pdf")
	if err := os.WriteFile(acta, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct {
		mensaje, texto, ruta string
		quiere               pedido
	}{
		{ServicioNota, "Comprar pan\ny leche", "", pedido{ServicioNota, "Comprar pan\ny leche", 0}},
		{ServicioCorreo, "Hola", "", pedido{ServicioCorreo, "Hola", 0}},
		{ServicioAdjuntar, "", acta, pedido{ServicioAdjuntar, "", 1}},
		{ServicioSubir, "", acta, pedido{ServicioSubir, "", 1}},
	} {
		if !pedirServicio(p.mensaje, p.texto, p.ruta) {
			t.Errorf("el servicio %q no existe", p.mensaje)
			continue
		}
		if got, _ := espera(c); got != p.quiere {
			t.Errorf("%s llega como %+v", p.mensaje, got)
		}
	}
}
