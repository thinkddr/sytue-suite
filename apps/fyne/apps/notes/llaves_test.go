// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// llaveroFalso es el llavero de la suite en memoria. Con cerrojo: se usa desde las rutinas
// de la pantalla.
type llaveroFalso struct {
	mu             sync.Mutex
	equipo, cuenta map[string][]byte
	cerrados       map[string]bool
	aLaCuenta      int
}

func nuevoLlavero() *llaveroFalso {
	return &llaveroFalso{equipo: map[string][]byte{}, cuenta: map[string][]byte{}, cerrados: map[string]bool{}}
}

func (l *llaveroFalso) DelEquipo(_ context.Context, id string, _ api.NotesCrypto) ([]byte, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return bytes.Clone(l.equipo[id]), l.cerrados[id]
}

func (l *llaveroFalso) DeLaCuenta(_ context.Context, id string, _ api.NotesCrypto) []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.aLaCuenta++
	return bytes.Clone(l.cuenta[id])
}

func (l *llaveroFalso) Guardar(_ context.Context, id string, _ api.NotesCrypto, clave []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.equipo[id], l.cuenta[id] = bytes.Clone(clave), bytes.Clone(clave)
	delete(l.cerrados, id)
}

func (l *llaveroFalso) Cerrar(_ context.Context, id string, _ api.NotesCrypto) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.equipo, id)
	l.cerrados[id] = true
}

func (l *llaveroFalso) sabe(id string) (enEquipo, cerrado bool, aLaCuenta int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.equipo[id] != nil, l.cerrados[id], l.aLaCuenta
}

// cuadernoCifrado es un cuaderno con una nota, su clave y sus parámetros en crudo.
func cuadernoCifrado(t *testing.T) (c Cuaderno, nota api.Note, clave []byte) {
	t.Helper()
	params, clave, err := api.NuevoCifradoNotas("contraseña larga de prueba")
	if err != nil {
		t.Fatal(err)
	}
	crudo, _ := json.Marshal(params)
	cifrado, err := api.EmpaquetarNota(clave, api.NotaEnClaro{Title: "Diario", Content: "<p>hoy</p>"})
	if err != nil {
		t.Fatal(err)
	}
	return DeCuaderno(api.Notebook{ID: "cc", Title: "Privado", Encrypted: true, Crypto: crudo}),
		api.Note{ID: "n1", NotebookID: "cc", Kind: "text", ContentCipher: cifrado, Data: []byte(`{}`)}, clave
}

// espera sondea en el hilo de la interfaz hasta que se cumple.
func espera(t *testing.T, que string, ok func() bool) {
	t.Helper()
	for fin := time.Now().Add(10 * time.Second); time.Now().Before(fin); time.Sleep(5 * time.Millisecond) {
		var si bool
		fyne.DoAndWait(func() { si = ok() })
		if si {
			return
		}
	}
	t.Fatal("en diez segundos no: " + que)
}

func pantallaConCifrado(t *testing.T, c Cuaderno, nota api.Note, l Llaves) *Pantalla {
	t.Helper()
	notas, _ := json.Marshal(map[string]any{"notes": []api.Note{nota}})
	p, _ := pantallaConServicio(t, map[string]string{"GET /notebooks/cc/notes/page": string(notas)})
	p.win = test.NewTempWindow(t, p.Objeto())
	p.win.Resize(fyne.NewSize(1280, 800))
	p.Llaves = l
	fyne.DoAndWait(func() { p.abrirCuaderno(c) })
	return p
}

func dialogos(p *Pantalla) int { return len(p.win.Canvas().Overlays().List()) }

// TestElCuadernoSaleAbiertoSiElLlaveroTieneSuClave: con la clave en el equipo no se pide
// nada ni se pregunta a la cuenta; en un equipo nuevo la trae la cuenta; y donde se bloqueó
// a propósito se queda cerrado sin buscarla.
func TestElCuadernoSaleAbiertoSiElLlaveroTieneSuClave(t *testing.T) {
	c, nota, clave := cuadernoCifrado(t)
	titulo := func(p *Pantalla) string { n, _ := p.nota("n1"); return n.Titulo }

	enEquipo := nuevoLlavero()
	enEquipo.equipo["cc"] = clave
	p := pantallaConCifrado(t, c, nota, enEquipo)
	espera(t, "las notas llegan", func() bool { return p.cuadernoLeido == "cc" })
	fyne.DoAndWait(func() {
		if p.bloqueado || titulo(p) != "Diario" || dialogos(p) != 0 {
			t.Errorf("con la clave en el equipo: bloqueado %v, título %q, %d diálogos", p.bloqueado, titulo(p), dialogos(p))
		}
	})
	if _, _, n := enEquipo.sabe("cc"); n != 0 {
		t.Errorf("con la clave en el equipo se ha preguntado %d veces a la cuenta", n)
	}

	enCuenta := nuevoLlavero()
	enCuenta.cuenta["cc"] = clave
	p = pantallaConCifrado(t, c, nota, enCuenta)
	espera(t, "lo abre la cuenta", func() bool { return !p.bloqueado && titulo(p) == "Diario" })

	cerrado := nuevoLlavero()
	cerrado.cuenta["cc"], cerrado.cerrados["cc"] = clave, true
	p = pantallaConCifrado(t, c, nota, cerrado)
	espera(t, "las notas llegan", func() bool { return p.cuadernoLeido == "cc" })
	if _, _, n := cerrado.sabe("cc"); n != 0 || !p.bloqueado {
		t.Errorf("bloqueado a propósito: preguntas a la cuenta %d, bloqueado %v", n, p.bloqueado)
	}
}

// TestBloquearAhoraMandaSobreElLlavero: el equipo olvida la clave y el cuaderno no se
// vuelve a abrir solo al cambiar a otro y volver.
func TestBloquearAhoraMandaSobreElLlavero(t *testing.T) {
	c, nota, clave := cuadernoCifrado(t)
	l := nuevoLlavero()
	l.equipo["cc"], l.cuenta["cc"] = clave, clave
	p := pantallaConCifrado(t, c, nota, l)
	espera(t, "se abre", func() bool { return p.cuadernoLeido == "cc" && !p.bloqueado })
	fyne.DoAndWait(p.bloquear)
	espera(t, "el llavero lo sabe", func() bool { _, cerrado, _ := l.sabe("cc"); return cerrado })
	fyne.DoAndWait(func() { p.abrirCuaderno(p.cuadernos[0]); p.abrirCuaderno(c) })
	espera(t, "las notas llegan", func() bool { return p.cuadernoLeido == "cc" })
	fyne.DoAndWait(func() {
		if !p.bloqueado || p.clave != nil {
			t.Error("bloqueado a propósito, el cuaderno se ha abierto solo al volver")
		}
	})
}

// TestElCandadoDelArbolNoPreguntaLoQueElLlaveroSabe: pulsar el candado de otro cuaderno
// solo pide la contraseña si nadie tiene su clave.
func TestElCandadoDelArbolNoPreguntaLoQueElLlaveroSabe(t *testing.T) {
	c, nota, clave := cuadernoCifrado(t)
	for _, sabe := range []bool{true, false} {
		l := nuevoLlavero()
		if sabe {
			l.cuenta["cc"] = clave
		}
		p := pantallaConCifrado(t, DeCuaderno(api.Notebook{ID: "c2", Title: "Trabajo"}), nota, l)
		fyne.DoAndWait(func() { p.abrirYDesbloquear(c) })
		espera(t, "abierto, o la contraseña en pantalla", func() bool { return !p.bloqueado && p.cuadernoLeido == "cc" || dialogos(p) > 0 })
		fyne.DoAndWait(func() {
			if p.bloqueado == sabe || (dialogos(p) == 0) != sabe {
				t.Errorf("con la clave en la cuenta %v: bloqueado %v, %d diálogos", sabe, p.bloqueado, dialogos(p))
			}
		})
	}
}

// TestCifrarUnCuadernoNoPideDosVecesLaContrasena: recién cifrado, el cuaderno abierto sigue
// abierto con la clave que se acaba de crear, y el llavero la guarda. Antes la clave se
// tiraba y la pantalla se quedaba sin ella, sin decir que estaba cerrado.
func TestCifrarUnCuadernoNoPideDosVecesLaContrasena(t *testing.T) {
	c, _, clave := cuadernoCifrado(t)
	params, _ := api.CryptoDe(c.Crudo.Crypto)
	guardado, _ := json.Marshal(api.Notebook{ID: "c1", Title: "Mudanza", Encrypted: true, Crypto: c.Crudo.Crypto})
	p, _ := pantallaConServicio(t, map[string]string{"PUT /notebooks/c1": string(guardado)})
	l := nuevoLlavero()
	p.Llaves = l
	p.recien.Store(&claveRecien{sal: params.Salt, clave: bytes.Clone(clave)})
	if _, err := p.guardarCuaderno("c1", api.NotebookInput{Title: "Mudanza", Encrypted: true, Crypto: c.Crudo.Crypto}); err != nil {
		t.Fatal(err)
	}
	espera(t, "sigue abierto", func() bool { return p.activo.Cifrado && !p.bloqueado && bytes.Equal(p.clave, clave) })
	espera(t, "el llavero la guarda", func() bool { ok, _, _ := l.sabe("c1"); return ok })
}

// TestLoGuardadoConTouchIDPasaAlLlavero: se usa una última vez, con la verificación que su
// dueño pidió, y deja de estar en el almacén del equipo. Sin verificar, la contraseña.
func TestLoGuardadoConTouchIDPasaAlLlavero(t *testing.T) {
	c, nota, clave := cuadernoCifrado(t)
	for _, reconoce := range []bool{true, false} {
		var mu sync.Mutex
		viejas := map[string][]byte{cuentaCuaderno("cc"): bytes.Clone(clave)}
		l := nuevoLlavero()
		p := pantallaConCifrado(t, c, nota, l)
		p.Recordar = &Recordador{
			Verificar: func(context.Context, string) error {
				if !reconoce {
					return errors.New("cancelado")
				}
				return nil
			},
			Leer:   func(k string) ([]byte, error) { mu.Lock(); defer mu.Unlock(); return viejas[k], nil },
			Borrar: func(k string) error { mu.Lock(); defer mu.Unlock(); delete(viejas, k); return nil },
		}
		espera(t, "las notas llegan y nadie la busca", func() bool { return p.cuadernoLeido == "cc" && p.buscandoLlave == "" })
		fyne.DoAndWait(p.desbloquear)
		espera(t, "abierto, o la contraseña en pantalla", func() bool { return !p.bloqueado || dialogos(p) > 0 })
		if reconoce {
			espera(t, "pasa al llavero", func() bool { ok, _, _ := l.sabe("cc"); return ok })
		}
		mu.Lock()
		if queda := viejas[cuentaCuaderno("cc")] != nil; queda == reconoce || p.bloqueado == reconoce {
			t.Errorf("reconocido %v: queda en el almacén %v, bloqueado %v", reconoce, queda, p.bloqueado)
		}
		mu.Unlock()
	}
}
