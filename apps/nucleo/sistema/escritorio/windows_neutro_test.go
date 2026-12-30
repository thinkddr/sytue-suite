// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"encoding/xml"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Un toast con botones es XML bien formado, con el enlace de cada botón entero —clave y
// acción— y sin nada del título que se salga de su sitio. VISTO EN ROJO sin el `textoXML` de
// `content` y sin el de `arguments`.
func TestElToastLlevaSusBotonesEscapados(t *testing.T) {
	const enlace = "sytue-mail:/_aviso?clave=ab&ruta=%2Fmail"
	guion := guionToast("eu.sytue.mail", "", enlace, "Título", "Cuerpo",
		Accion{ID: "archivar", Titulo: `Arxiva l’e-mail"/><action content='`},
		Accion{ID: "", Titulo: "Sin identificador"},
		Accion{ID: "leer", Titulo: "Marcar <leído> & ya"},
		Accion{ID: "a&b=1", Titulo: "Tercero"},
		Accion{ID: "cuarto", Titulo: "No cabe"},
	)
	for _, linea := range strings.Split(guion, "\n") {
		if n := strings.Count(linea, "'"); strings.Contains(linea, "LoadXml") && n != 2 {
			t.Errorf("la línea del XML tiene %d comillas simples y no 2: %s", n, linea)
		}
	}
	_, resto, _ := strings.Cut(guion, "LoadXml('")
	crudo, _, _ := strings.Cut(resto, "')\n")
	var toast struct {
		Acciones []struct {
			Tipo      string `xml:"activationType,attr"`
			Contenido string `xml:"content,attr"`
			Argumento string `xml:"arguments,attr"`
		} `xml:"actions>action"`
	}
	if err := xml.Unmarshal([]byte(crudo), &toast); err != nil {
		t.Fatalf("no es XML: %v\n%s", err, crudo)
	}
	quiero := [][2]string{
		{`Arxiva l’e-mail"/><action content='`, enlace + "&accion=archivar"},
		{"Marcar <leído> & ya", enlace + "&accion=leer"},
		{"Tercero", enlace + "&accion=a%26b%3D1"},
	}
	if len(toast.Acciones) != len(quiero) {
		t.Fatalf("lleva %d botones y no %d: %+v", len(toast.Acciones), len(quiero), toast.Acciones)
	}
	for i, a := range toast.Acciones {
		if a.Contenido != quiero[i][0] || a.Argumento != quiero[i][1] || a.Tipo != "protocol" {
			t.Errorf("el botón %d es %+v y no %q", i, a, quiero[i])
		}
	}
	if g := guionToast("x", "", enlace, "a", "b"); strings.Contains(g, "<actions") {
		t.Error("un aviso sin botones lleva la caja de los botones")
	}
}

// El enlace de una tarea del icono es UN argumento, y no puede cerrar sus comillas. VISTO EN
// ROJO sin las sustituciones.
func TestElArgumentoDeUnaTareaEsElEnlaceEntero(t *testing.T) {
	for url, quiero := range map[string]string{
		"sytue-mail:/?action=compose": `"sytue-mail:/?action=compose"`,
		`sytue-mail:/?a="b c\`:        `"sytue-mail:/?a=%22b%20c%5C"`,
	} {
		if r := argumentoDeEnlace(url); r != quiero {
			t.Errorf("%s da %s y no %s", url, r, quiero)
		}
	}
}

func TestLosMensajesDeWindowsSonLosSucesosDelEquipo(t *testing.T) {
	for _, c := range []struct {
		mensaje uint32
		w       uintptr
		quiero  SucesoEquipo
		ok      bool
	}{
		{wmPowerBroadcast, pbtSuspend, Suspende, true},
		{wmPowerBroadcast, pbtResumeAutomatic, Reanuda, true},
		{wmPowerBroadcast, pbtResumeSuspend, Reanuda, true},
		{wmPowerBroadcast, 0xA, 0, false}, // ha cambiado la batería, no el sueño
		{wmWtsSessionChange, wtsSessionBloqueada, Bloquea, true},
		{wmWtsSessionChange, wtsSessionLibre, Desbloquea, true},
		{wmWtsSessionChange, 5, 0, false}, // ha entrado alguien
		{0x001A, pbtSuspend, 0, false},
	} {
		if s, ok := sucesoDeMensaje(c.mensaje, c.w); s != c.quiero || ok != c.ok {
			t.Errorf("%#x/%#x da %v, %v y no %v, %v", c.mensaje, c.w, s, ok, c.quiero, c.ok)
		}
	}
}

// Una presentación calla; la reunión de Rooms a pantalla completa, no. VISTO EN ROJO sin
// mirar de quién es la ventana.
func TestCallaMientrasSePresenta(t *testing.T) {
	for _, c := range []struct {
		estado int32
		propia bool
		calla  bool
	}{
		{0, false, false}, // no ha contestado
		{1, false, false}, // bloqueado
		{2, false, true},
		{2, true, false},
		{3, false, true},
		{3, true, false},
		{4, false, true},
		{4, true, true},
		{5, false, false},
		{6, false, true},
		{7, false, false},
	} {
		if r := callaEnWindows(c.estado, c.propia); r != c.calla {
			t.Errorf("con el estado %d (propia: %v) da %v", c.estado, c.propia, r)
		}
	}
}

// Solo se arrastra lo que está en el disco con el nombre que se le pide: el Explorador
// copia el fichero tal cual, y uno guardado con su huella saldría con ese nombre.
func TestSoloSeSueltaLoQueEstaEnElDiscoConSuNombre(t *testing.T) {
	dir := t.TempDir()
	informe := filepath.Join(dir, "Informe año.pdf")
	if err := os.WriteFile(informe, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r, ok := rutasParaSoltar([]FicheroFuera{{Ruta: informe}, {Nombre: "Informe año.pdf", Ruta: informe}}); !ok || !slices.Equal(r, []string{informe, informe}) {
		t.Errorf("no se puede soltar uno que está: %q, %v", r, ok)
	}
	for que, f := range map[string][]FicheroFuera{
		"con otro nombre": {{Ruta: informe}, {Nombre: "Otro.pdf", Ruta: informe}},
		"que no está":     {{Ruta: filepath.Join(dir, "no.pdf")}},
		"sin ruta":        {{Nombre: "a.pdf", Escribir: func(string) error { return nil }}},
		"relativo":        {{Ruta: "Informe año.pdf"}},
		"ninguno":         nil,
	} {
		if r, ok := rutasParaSoltar(f); ok {
			t.Errorf("se suelta uno %s: %q", que, r)
		}
	}
}

func TestLosBotonesDeLosMandosHacenLoSuyo(t *testing.T) {
	var hecho string
	m := MandosDeMedio{
		Reproducir: func() { hecho += "R" },
		Pausar:     func() { hecho += "P" },
		Alternar:   func() { hecho += "A" },
	}
	for _, b := range []int32{botonReproducir, botonPausar, botonParar} {
		mandoDeBoton(m, b)()
	}
	if hecho != "RPP" {
		t.Errorf("los botones han hecho %q", hecho)
	}
	if mandoDeBoton(m, 6) != nil || mandoDeBoton(MandosDeMedio{}, botonPausar) != nil {
		t.Error("un botón que no se ofrece hace algo")
	}
}

func TestElTiempoVaEnCientosDeNanosegundos(t *testing.T) {
	if n := tics(90 * time.Second); n != 900_000_000 {
		t.Errorf("90 s son %d", n)
	}
	if n := tics(-time.Second); n != 0 {
		t.Errorf("un tiempo negativo da %d", n)
	}
	if d := deTics(tics(83 * time.Minute)); d != 83*time.Minute {
		t.Errorf("no vuelve igual: %v", d)
	}
	if deTics(math.MaxInt64) != math.MaxInt64 || deTics(-5) != 0 {
		t.Error("lo que no cabe da la vuelta")
	}
}

// Windows no cuenta la posición él solo: se la decimos con la velocidad puesta y sin pasar
// del final.
func TestLaPosicionAvanzaConLaVelocidad(t *testing.T) {
	m := Medio{Duracion: time.Minute, Posicion: 20 * time.Second, Velocidad: 2}
	if p := posicionTras(m, 5*time.Second); p != 30*time.Second {
		t.Errorf("a doble velocidad va por %v", p)
	}
	if p := posicionTras(m, time.Hour); p != time.Minute {
		t.Errorf("se pasa del final: %v", p)
	}
	m.Pausado = true
	if p := posicionTras(m, 5*time.Second); p != 20*time.Second {
		t.Errorf("en pausa avanza: %v", p)
	}
}
