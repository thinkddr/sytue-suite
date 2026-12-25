// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Lo que se decide igual en los tres sistemas; lo que ejecuta cada uno se prueba en su
// fichero.

// TestDespertarCuentaUnaVez: reanudar y desbloquear seguidos son la misma vuelta, y si no
// cada conexión se rehace dos veces; pero dormirse entre medias empieza de nuevo. VISTO EN
// ROJO sin el margen y sin el `Suspende` que lo borra.
func TestDespertarCuentaUnaVez(t *testing.T) {
	ahora := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	var got []SucesoEquipo
	f := sinRepetir(func() time.Time { return ahora }, func(s SucesoEquipo) { got = append(got, s) })
	paso := func(d time.Duration, s SucesoEquipo) { ahora = ahora.Add(d); f(s) }
	paso(0, Bloquea)
	paso(0, Suspende)
	paso(time.Hour, Reanuda)
	paso(time.Second, Desbloquea) // la misma vuelta
	paso(time.Second, Suspende)
	paso(500*time.Millisecond, Reanuda) // otra, aunque hayan pasado menos de tres segundos
	paso(time.Minute, Bloquea)
	paso(time.Minute, Desbloquea)
	paso(-time.Hour, Desbloquea) // le han cambiado la hora: no se queda mudo
	want := []SucesoEquipo{Bloquea, Suspende, Reanuda, Suspende, Reanuda, Bloquea, Desbloquea, Desbloquea}
	if !slices.Equal(got, want) {
		t.Errorf("han llegado %v, y se esperaban %v", got, want)
	}
}

// TestElProgresoSeQuedaEntreCeroYUno: un tamaño desconocido da NaN, y se quita en vez de
// pintar cualquier cosa.
func TestElProgresoSeQuedaEntreCeroYUno(t *testing.T) {
	for f, quiere := range map[float64]float64{-0.1: -1, 0: 0, 0.5: 0.5, 1: 1, 1.7: 1, math.Inf(1): 1, math.Inf(-1): -1} {
		if got := fraccionValida(f); got != quiere {
			t.Errorf("fraccionValida(%v) = %v", f, got)
		}
	}
	if got := fraccionValida(math.NaN()); got != -1 {
		t.Errorf("fraccionValida(NaN) = %v", got)
	}
}

// TestLasAccionesDelIconoSoloAbrenLaSuite: las ejecuta el sistema. VISTO EN ROJO sin mirar
// el esquema.
func TestLasAccionesDelIconoSoloAbrenLaSuite(t *testing.T) {
	a := []AccionRapida{
		{"Escribir un correo", "sytue-mail:/?action=compose"},
		{"Web", "https://mail.sytue.eu"},
		{"Fichero", "file:///Applications/Calculator.app"},
		{"", "sytue-mail:/?action=compose"},
		{"Redactar", "sytueoffice-mail:/redactar"},
	}
	if got := accionesRapidasValidas(a); !slices.Equal(got, []AccionRapida{a[0], a[4]}) {
		t.Errorf("quedan %+v", got)
	}
}

// medioFalso es un sistema que apunta lo que le ponen.
type medioFalso struct {
	puestos []Medio
	cerrado int
}

func (f *medioFalso) poner(m Medio) { f.puestos = append(f.puestos, m) }
func (f *medioFalso) cerrar()       { f.cerrado++ }

// TestLosMandosDeUnDirectoNoBuscan: el sistema enseña la barra aunque no se pueda buscar,
// y pide lo que quiere. VISTO EN ROJO sin mirar `EnDirecto` y sin acotar a la duración.
func TestLosMandosDeUnDirectoNoBuscan(t *testing.T) {
	var buscado []time.Duration
	so, s := &medioFalso{}, &Medios{}
	m := s.vigilados(MandosDeMedio{Buscar: func(d time.Duration) { buscado = append(buscado, d) }})
	s.so = so
	video := Medio{Titulo: "Acta", Duracion: time.Minute, Velocidad: 1}
	s.Poner(video)
	s.Poner(video) // lo mismo no se vuelve a publicar
	m.Buscar(2 * time.Minute)
	m.Buscar(-time.Second)
	s.Poner(Medio{Titulo: "Pleno", EnDirecto: true})
	m.Buscar(time.Second)
	s.Cerrar()
	s.Cerrar()
	s.Poner(video)
	if !slices.Equal(buscado, []time.Duration{time.Minute, 0}) {
		t.Errorf("se ha buscado en %v", buscado)
	}
	if len(so.puestos) != 2 || so.cerrado != 1 {
		t.Errorf("se ha publicado %d veces y cerrado %d", len(so.puestos), so.cerrado)
	}
	var nadie *Medios // quien no ha podido abrirlos llama igual
	nadie.Poner(video)
	nadie.Cerrar()
	if s.vigilados(MandosDeMedio{}).Buscar != nil {
		t.Error("se ofrece buscar a quien no sabe")
	}
}

// TestUnaDescargaQueFallaNoDejaMedioFichero: arrastrar fuera algo que está en Drive lo
// baja al soltarlo. VISTO EN ROJO escribiendo directamente en el destino y sin borrar lo
// que se quedó a medias.
func TestUnaDescargaQueFallaNoDejaMedioFichero(t *testing.T) {
	destino := filepath.Join(t.TempDir(), "informe.pdf")
	escribe := func(err error) FicheroFuera {
		return FicheroFuera{Nombre: "informe.pdf", Escribir: func(d string) error {
			if d == destino {
				t.Error("mientras baja ya está con su nombre: quien lo abra lee medio fichero")
			}
			if e := os.WriteFile(d, []byte("medio"), 0o600); e != nil {
				return e
			}
			return err
		}}
	}
	if err := escribe(errors.New("sin red")).escribirFuera(destino); err == nil {
		t.Fatal("el fallo se ha callado")
	}
	if hay, _ := os.ReadDir(filepath.Dir(destino)); len(hay) != 0 {
		t.Fatalf("ha quedado %v", hay)
	}
	if err := escribe(nil).escribirFuera(destino); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(destino); err != nil || string(b) != "medio" {
		t.Fatalf("%q, %v", b, err)
	}
}

// TestElNombreNoSaleDeLaCarpeta: el nombre lo puso otra persona en Drive. VISTO EN ROJO
// devolviendo `Nombre` tal cual.
func TestElNombreNoSaleDeLaCarpeta(t *testing.T) {
	for nombre, quiere := range map[string]string{
		"informe.pdf": "informe.pdf", "../../.bashrc": "_.._.bashrc", `C:\x.exe`: "C__x.exe",
		"acta\n2.txt": "acta_2.txt", "..": "_", "Año «1».odt": "Año «1».odt",
	} {
		if got := (FicheroFuera{Nombre: nombre}).nombreFuera(); got != quiere {
			t.Errorf("%q se queda en %q, y se esperaba %q", nombre, got, quiere)
		}
	}
	if got := (FicheroFuera{Ruta: "/tmp/a b.txt"}).nombreFuera(); got != "a b.txt" {
		t.Errorf("sin nombre se usa el de la ruta: %q", got)
	}
}

// TestLoQueNoSeOfreceNoRevienta: sin nadie detrás, cada función contesta que no se puede.
func TestLoQueNoSeOfreceNoRevienta(t *testing.T) {
	for nombre, err := range map[string]error{
		"reciente relativo": ApuntarReciente("acta.odt", ""),
		"vista sin rutas":   VistaRapida(nil, 0, nil),
		"vista relativa":    VistaRapida([]string{"acta.odt"}, 0, nil),
		"arrastrar nada":    ArrastrarFuera(1, nil),
		"arrastrar vacío":   ArrastrarFuera(1, []FicheroFuera{{Nombre: "x"}}),
	} {
		if !errors.Is(err, ErrNoDisponible) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}
