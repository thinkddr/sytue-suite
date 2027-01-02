// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"io/fs"
	"net/url"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// VISTO EN ROJO (24-12-2026) apagando con el primero que termina: colgar la llamada dejaba
// que se apagara la pantalla en mitad del vídeo.
func TestLaPantallaSigueEncendidaMientrasAlguienLaPida(t *testing.T) {
	a := test.NewTempApp(t)
	var puestas []bool
	antes := encender
	encender = func(_ fyne.App, si bool) { puestas = append(puestas, si) }
	t.Cleanup(func() { encender = antes })

	PantallaEncendida(a, "llamada", true)
	PantallaEncendida(a, "llamada", true)
	PantallaEncendida(a, "cast", true)
	PantallaEncendida(a, "llamada", false)
	if !slices.Equal(puestas, []bool{true}) || LaPide("llamada") || !LaPide("cast") {
		t.Errorf("con el vídeo en marcha, el sistema ha recibido %v", puestas)
	}
	PantallaEncendida(a, "cast", false)
	PantallaEncendida(a, "cast", false)
	if !slices.Equal(puestas, []bool{true, false}) {
		t.Errorf("al acabar los dos, el sistema ha recibido %v; quería encender una vez y soltar una", puestas)
	}
}

// VISTO EN ROJO sin quitar el icono al terminar, y pintando en cada llamada.
func TestElProgresoDelIcono(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var enIcono []float64
		p := progresos{enviar: func(f float64) error {
			mu.Lock()
			defer mu.Unlock()
			enIcono = append(enIcono, f)
			return nil
		}}
		vistas := func() []float64 {
			synctest.Wait()
			mu.Lock()
			defer mu.Unlock()
			return slices.Clone(enIcono)
		}
		// Un segundo de una subida que avisa cada milisegundo.
		for i := range 1000 {
			p.poner("subida", float64(i)/1000)
			time.Sleep(time.Millisecond)
		}
		if v := vistas(); len(v) > 5 || len(v) < 4 {
			t.Errorf("en un segundo se ha pintado %d veces; como mucho cuatro (y la primera)", len(v))
		}
		p.poner("subida", 1)
		p.poner("copia", 0.5)
		time.Sleep(ritmoProgreso)
		if v := vistas(); v[len(v)-1] != 0.75 {
			t.Errorf("con una al 100 %% y otra al 50 %% el icono dice %v", v[len(v)-1])
		}
		p.poner("subida", -1)
		p.poner("copia", -1)
		time.Sleep(ritmoProgreso)
		if v := vistas(); v[len(v)-1] >= 0 {
			t.Errorf("han acabado las dos y el icono se queda en %v", v[len(v)-1])
		}
		// Al salir, la burbuja falla si la rutina que pinta sigue viva.
	})
}

func TestSinIconoQuePintarNoSeInsiste(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		veces := 0
		p := progresos{enviar: func(float64) error { veces++; return escritorio.ErrNoDisponible }}
		for i := range 10 {
			p.poner("x", float64(i)/10)
			time.Sleep(ritmoProgreso)
		}
		synctest.Wait()
		if veces != 1 {
			t.Errorf("el sistema ha dicho que no tiene dónde y se le ha preguntado %d veces", veces)
		}
	})
}

// Las entradas del icono las ejecuta el sistema: si la app no entiende el enlace, la entrada
// solo abre la ventana, y es un botón que miente.
//
// VISTO EN ROJO con `?action=new` en Notepads.
func TestLasAccionesRapidasLasEntiendeSuApp(t *testing.T) {
	// Cada app registra los suyos en su `init`, y aquí no hay ninguna.
	suyo := map[string]func() fs.FS{
		"mail": catalogos.Mail, "notes": catalogos.Notes, "calendar": catalogos.Calendar, "contacts": catalogos.Contacts,
		"docs": catalogos.Docs, "sheets": catalogos.Docs, "slides": catalogos.Docs, "photos": catalogos.Photos,
		"drive": catalogos.Drive, "rooms": catalogos.Rooms, "one": catalogos.Portal,
	}
	textos := func(producto string) *i18n.Translator {
		tr, err := i18n.New("es", i18n.Common(), suyo[producto]())
		if err != nil {
			t.Fatal(err)
		}
		return tr
	}
	for producto := range accionesSuite {
		for _, x := range AccionesRapidas(producto, false, textos(producto)) {
			u, err := url.Parse(x.URL)
			if err != nil || api.LeerAccion(producto, u) == "" {
				t.Errorf("%s: su app no entiende %q", producto, x.URL)
			}
			if x.Titulo == "" || x.Titulo == accionesSuite[producto][0].clave {
				t.Errorf("%s: la entrada sale sin traducir (%q)", producto, x.Titulo)
			}
		}
	}
	// Las de Sytue Office las comprueba quien lee sus enlaces: `local/correo` y `calendario`.
	for _, sin := range []string{"bases", "cast", "pdf", "erp"} {
		if a := AccionesRapidas(sin, false, nil); len(a) != 0 {
			t.Errorf("%s no tiene acción por enlace y ofrece %v", sin, a)
		}
	}
	if a := AccionesRapidas("notes", true, nil); len(a) != 0 {
		t.Errorf("Notepads de Sytue Office no crea notas por enlace y ofrece %v", a)
	}
}

// VISTO EN ROJO sin mirar quién puso la variable: la escala que la persona fija a mano en
// `FYNE_SCALE` la pisaba la del sistema.
func TestElTamanoDeTextoDelSistema(t *testing.T) {
	for nombre, c := range map[string]struct {
		entorno, puesta string
		ajustes, texto  float32
		poner           bool
		valor           string
	}{
		"texto normal":                      {texto: 1, poner: true},
		"texto grande":                      {texto: 1.5, poner: true, valor: "1.50"},
		"grande y con escala de Fyne":       {ajustes: 2, texto: 1.5, poner: true, valor: "3.00"},
		"la puso la persona":                {entorno: "2", texto: 1.5},
		"la heredó del Hub, que la calculó": {entorno: "1.50", puesta: "1", texto: 1.2, poner: true, valor: "1.20"},
		"la persona vuelve al texto normal": {entorno: "1.50", puesta: "1", texto: 1, poner: true},
	} {
		if poner, valor := escalaDelSistema(c.entorno, c.puesta, c.ajustes, c.texto); poner != c.poner || valor != c.valor {
			t.Errorf("%s: poner=%v %q; quería %v %q", nombre, poner, valor, c.poner, c.valor)
		}
	}
}

func TestIconoEnPausaNoDespiertaPorIntervalos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var enviados []float64
		p := progresos{enviar: func(f float64) error { enviados = append(enviados, f); return nil }}
		p.poner("archivo", 0.5)
		time.Sleep(2 * ritmoProgreso)
		synctest.Wait()
		if p.pintando {
			t.Error("el pintor sigue vivo sin cambios")
		}
		p.poner("archivo", 0.5)
		p.poner("archivo", -1)
		synctest.Wait()
		if !slices.Equal(enviados, []float64{0.5, -1}) {
			t.Fatalf("se enviaron %v", enviados)
		}
	})
}
