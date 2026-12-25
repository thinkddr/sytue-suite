// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// mandosDeMentira son los del sistema: apunta lo que se le enseña.
type mandosDeMentira struct {
	m       escritorio.MandosDeMedio
	puestos []escritorio.Medio
	abierto bool
}

func (s *mandosDeMentira) Poner(m escritorio.Medio) { s.puestos = append(s.puestos, m) }
func (s *mandosDeMentira) Cerrar()                  { s.abierto = false }

func (s *mandosDeMentira) ultimo() escritorio.Medio {
	if len(s.puestos) == 0 {
		return escritorio.Medio{}
	}
	return s.puestos[len(s.puestos)-1]
}

func conMandos(t *testing.T) *mandosDeMentira {
	t.Helper()
	s := &mandosDeMentira{}
	antes := abrirMedios
	abrirMedios = func(_, _ string, m escritorio.MandosDeMedio) (mandosDelSistema, error) {
		s.m, s.abierto = m, true
		return s, nil
	}
	t.Cleanup(func() { abrirMedios = antes })
	return s
}

// Los mandos del sistema paran y mueven el vídeo que suena, en la página o en su ventana
// pequeña, y se sueltan con él.
//
// VISTO EN ROJO (24-12-2026) sin actualizarMedios al cerrar la ventana: el vídeo ya parado
// seguía en «Ahora suena», y la tecla de pausa no le llegaba a la música. Y sin mirar
// Pausado antes de abrirlos: los ocupaba con solo abrir la ficha.
func TestLosMandosDelSistemaMandanSobreElVideo(t *testing.T) {
	s := conMandos(t)
	a, _, vaciar, _ := verConEscalera(t)
	a.actualizarMedios() // el pulso del reloj
	if s.abierto {
		t.Fatal("abrir la ficha de un vídeo ocupa los mandos sin que suene nada")
	}
	r := a.reproductor
	r.Reproducir()
	vaciar("los mandos", func() bool { return s.abierto && !s.ultimo().Pausado })
	if m := s.ultimo(); m.Titulo != a.ver.video.Title || m.Titulo == "" || m.Duracion != r.Duracion() || m.EnDirecto {
		t.Errorf("enseña %+v", m)
	}

	s.m.Pausar()
	vaciar("la pausa", func() bool { return r.Pausado() && s.ultimo().Pausado })
	van := len(s.puestos)
	for range 3 {
		a.actualizarMedios()
	}
	if len(s.puestos) != van {
		t.Errorf("sin cambios, el sistema oye lo mismo otra vez (%d veces)", len(s.puestos)-van)
	}
	// El vídeo de prueba dura poco: el salto se mira contra lo que cuenta el sistema.
	s.m.Buscar(time.Second)
	vaciar("el salto", func() bool { return r.Posicion() >= time.Second })

	// En su ventana y con la página dejada, siguen siendo suyos.
	a.alternarPiP()
	a.Ir(RutaInicio)
	if !s.abierto {
		t.Fatal("dejar la página soltó los mandos del vídeo que está en su ventana")
	}
	s.m.Alternar()
	vaciar("que siga", func() bool { return !r.Pausado() })
	if m := s.ultimo(); m.Titulo == "" {
		t.Errorf("fuera de la página pierde el título: %+v", m)
	}
	a.cerrarPiP(false)
	if s.abierto {
		t.Error("cerrada la ventana, el sistema sigue enseñando el vídeo")
	}
	fyne.DoAndWait(a.Cerrar)
}

func TestQueSeLeCuentaAlSistema(t *testing.T) {
	suena := escritorio.Medio{Titulo: "Viaje", Posicion: 10 * time.Second, Velocidad: 1}
	otro := func(f func(*escritorio.Medio)) escritorio.Medio { m := suena; f(&m); return m }
	pausado := otro(func(m *escritorio.Medio) { m.Pausado = true })
	doble := otro(func(m *escritorio.Medio) { m.Velocidad = 2 })
	en := func(m escritorio.Medio, d time.Duration) escritorio.Medio { m.Posicion = d; return m }
	for _, c := range []struct {
		nombre       string
		antes, ahora escritorio.Medio
		quiero       bool
	}{
		{"avanza a su paso", suena, en(suena, 15*time.Second), false},
		{"avanza al doble", doble, en(doble, 20*time.Second), false},
		{"se ha buscado hacia delante", suena, en(suena, 40*time.Second), true},
		{"se ha buscado hacia atrás", suena, en(suena, 5*time.Second), true},
		{"en pausa no avanza", pausado, pausado, false},
		{"en pausa se busca", pausado, en(pausado, 20*time.Second), true},
		{"se para", suena, en(pausado, 15*time.Second), true},
		{"cambia la velocidad", suena, en(doble, 15*time.Second), true},
		{"cambia el título", suena, otro(func(m *escritorio.Medio) { m.Titulo, m.Posicion = "Otro", 15*time.Second }), true},
	} {
		if hay := hayQueDecirlo(c.antes, c.ahora, 5*time.Second); hay != c.quiero {
			t.Errorf("%s: %v", c.nombre, hay)
		}
	}
}
