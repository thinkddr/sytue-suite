// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los casos de testdata/*.json, que también recorre la web (lib/veinte.test.ts).
func casos(t *testing.T, nombre string, destino any) {
	t.Helper()
	datos, err := os.ReadFile("testdata/" + nombre + ".json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, destino); err != nil {
		t.Fatal(err)
	}
}

func enS(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func TestEditorDeCapitulosComoEnLaWeb(t *testing.T) {
	var c struct {
		Poner []struct {
			Nombre, Antes, Titulo, Despues string
			S                              float64
		}
		Quitar []struct {
			Nombre, Antes, Despues string
			S                      float64
		}
		Navegar struct {
			Capitulos []struct {
				S      float64
				Titulo string
			}
			Casos []struct {
				S                   float64
				En                  int
				Siguiente, Anterior *float64
			}
		}
	}
	casos(t, "capitulos", &c)
	for _, x := range c.Poner {
		if da := PonerCapitulo(x.Antes, enS(x.S), x.Titulo, "Inicio"); da != x.Despues {
			t.Errorf("%s: %q, want %q", x.Nombre, da, x.Despues)
		}
	}
	for _, x := range c.Quitar {
		if da := QuitarCapitulo(x.Antes, enS(x.S)); da != x.Despues {
			t.Errorf("%s: %q, want %q", x.Nombre, da, x.Despues)
		}
	}
	caps := make([]Capitulo, 0, len(c.Navegar.Capitulos))
	for _, x := range c.Navegar.Capitulos {
		caps = append(caps, Capitulo{Inicio: enS(x.S), Titulo: x.Titulo})
	}
	for _, x := range c.Navegar.Casos {
		if en := CapituloEn(caps, enS(x.S)); en != x.En {
			t.Errorf("en %v: %d, want %d", x.S, en, x.En)
		}
		for sentido, want := range map[int]*float64{1: x.Siguiente, -1: x.Anterior} {
			da, ok := CapituloVecino(caps, enS(x.S), sentido)
			if ok != (want != nil) || (ok && da != enS(*want)) {
				t.Errorf("vecino %d de %v: %v %v", sentido, x.S, da, ok)
			}
		}
	}
}

func TestGustosComoEnLaWeb(t *testing.T) {
	var c struct {
		Validar []struct {
			Crudo string
			Gustos
		}
		Calidad []struct {
			Gusto, Da int
			Alturas   []int
		}
	}
	casos(t, "gustos", &c)
	for _, x := range c.Validar {
		if da := ValidarGustos(x.Crudo); da != x.Gustos {
			t.Errorf("%s: %+v, want %+v", x.Crudo, da, x.Gustos)
		}
	}
	for _, x := range c.Calidad {
		if da := CalidadPara(x.Gusto, x.Alturas); da != x.Da {
			t.Errorf("%+v: %d", x, da)
		}
	}
}

func TestVerDespuesComoEnLaWeb(t *testing.T) {
	var c struct {
		Alternar []struct {
			Cola, Da []string
			ID       string
		}
		Acabar []struct {
			Cola, Queda []string
			ID          string
			Siguiente   string
		}
	}
	casos(t, "despues", &c)
	for _, x := range c.Alternar {
		if da := AlternarDespues(x.Cola, x.ID); !slices.Equal(da, x.Da) {
			t.Errorf("alternar %+v: %v", x, da)
		}
	}
	for _, x := range c.Acabar {
		if queda, sig := TrasAcabar(x.Cola, x.ID); !slices.Equal(queda, x.Queda) || sig != x.Siguiente {
			t.Errorf("acabar %+v: %v %q", x, queda, sig)
		}
	}
	if da := LeerDespues(`["a","","a","b"]`); !slices.Equal(da, []string{"a", "b"}) {
		t.Errorf("sin basura: %v", da)
	}
	if da := LeerDespues(`{"no":1}`); da != nil {
		t.Errorf("basura: %v", da)
	}
}

func TestNotasComoEnLaWeb(t *testing.T) {
	var c struct {
		Poner []struct {
			Nombre         string
			Antes, Despues []Nota
			Nota           Nota
		}
		Texto struct {
			Titulo, Da string
			Notas      []Nota
		}
	}
	casos(t, "notas", &c)
	for _, x := range c.Poner {
		if da := PonerNota(x.Antes, x.Nota); !slices.Equal(da, x.Despues) {
			t.Errorf("%s: %+v", x.Nombre, da)
		}
	}
	if da := TextoDeNotas(c.Texto.Titulo, c.Texto.Notas); da != c.Texto.Da {
		t.Errorf("texto: %q", da)
	}
}

func TestTramoComoEnLaWeb(t *testing.T) {
	type ab struct{ A, B *float64 }
	tramo := func(x ab) (out Tramo) {
		if x.A != nil {
			out.A, out.HayA = enS(*x.A), true
		}
		if x.B != nil {
			out.B, out.HayB = enS(*x.B), true
		}
		return out
	}
	var c struct {
		Marcar []struct {
			ab
			A, B *float64
			S    float64
			Da   ab
		}
		Vuelta []struct {
			A, B, Da *float64
			S        float64
		}
	}
	casos(t, "tramo", &c)
	for _, x := range c.Marcar {
		if da := tramo(ab{x.A, x.B}).Marcar(enS(x.S)); da != tramo(x.Da) {
			t.Errorf("marcar en %v: %+v", x.S, da)
		}
	}
	for _, x := range c.Vuelta {
		da, ok := tramo(ab{x.A, x.B}).Vuelta(enS(x.S))
		if ok != (x.Da != nil) || (ok && da != enS(*x.Da)) {
			t.Errorf("vuelta en %v: %v %v", x.S, da, ok)
		}
	}
}

func TestSubtitulosComoEnLaWeb(t *testing.T) {
	type frase struct {
		Desde, Hasta float64
		Texto        string
	}
	lista := func(fs []frase) (out []Frase) {
		for _, f := range fs {
			out = append(out, Frase{Desde: enS(f.Desde), Hasta: enS(f.Hasta), Texto: f.Texto})
		}
		return out
	}
	var c struct {
		Leer []struct {
			Nombre, Texto string
			Frases        []frase
		}
		En struct {
			Frases []frase
			Casos  []struct {
				S  float64
				Da string
			}
		}
	}
	casos(t, "subtitulos", &c)
	for _, x := range c.Leer {
		da, ok := LeerSubtitulos(x.Texto)
		if ok != (x.Frases != nil) || !slices.Equal(da, lista(x.Frases)) {
			t.Errorf("%s: %+v %v", x.Nombre, da, ok)
		}
	}
	for _, x := range c.En.Casos {
		if da := FraseEn(lista(c.En.Frases), enS(x.S)); da != x.Da {
			t.Errorf("en %v: %q", x.S, da)
		}
	}
	if da := textoDeFichero([]byte{0x61, 0xf1, 0x6f}); da != "año" {
		t.Errorf("Windows-1252: %q", da)
	}
}

func TestMisVideosSeOrdenanComoEnLaWeb(t *testing.T) {
	var c struct {
		Videos []api.CastVideo
		Casos  []struct {
			Orden, Estado, Visibilidad string
			Da                         []string
		}
	}
	casos(t, "mios", &c)
	for _, x := range c.Casos {
		da := []string{}
		for _, v := range OrdenarVideos(c.Videos, FiltroMios{x.Orden, x.Estado, x.Visibilidad}, "es") {
			da = append(da, v.ID)
		}
		if !slices.Equal(da, x.Da) {
			t.Errorf("%+v: %v", x, da)
		}
	}
}

func TestComentariosSeOrdenanComoEnLaWeb(t *testing.T) {
	var c struct {
		Comentarios []struct {
			ID, Body, Autor, A string
			En                 time.Time
		}
		Casos []struct {
			Orden, Q string
			Da       []string
		}
	}
	casos(t, "comentarios", &c)
	lista := make([]api.CastComment, 0, len(c.Comentarios))
	for _, x := range c.Comentarios {
		lista = append(lista, api.CastComment{ID: x.ID, Body: x.Body, Author: api.CastAuthor{Name: x.Autor}, ReplyTo: x.A, CreatedAt: x.En})
	}
	for _, x := range c.Casos {
		da := []string{}
		for _, h := range OrdenarHilos(EnHilos(lista), x.Orden, x.Q) {
			da = append(da, h.Raiz.ID)
		}
		if !slices.Equal(da, x.Da) {
			t.Errorf("%+v: %v", x, da)
		}
	}
}

func TestCodigoDeInsercionComoEnLaWeb(t *testing.T) {
	var c struct {
		Codigos []struct {
			Titulo, Da      string
			Ancho, Alto, W  int
			Inicio          float64
			Autoplay, Bucle bool
		}
	}
	casos(t, "insercion", &c)
	for _, x := range c.Codigos {
		da := CodigoInsercion("https://x.eu/cast/watch/1", "1", x.Titulo, x.Ancho, x.Alto,
			OpcionesInsercion{Inicio: int(x.Inicio), Autoplay: x.Autoplay, Bucle: x.Bucle, Ancho: x.W})
		if da != x.Da {
			t.Errorf("%s:\n%s\nwant\n%s", x.Titulo, da, x.Da)
		}
	}
}

func TestSeguirViendoLoUltimoPrimero(t *testing.T) {
	ahora := time.Now()
	hace := func(d time.Duration) int64 { return ahora.Add(-d).UnixMilli() }
	p := Puntos{
		"viejo": {S: 50, T: 100, En: hace(91 * 24 * time.Hour)},
		"ayer":  {S: 50, T: 100, En: hace(24 * time.Hour)},
		"hoy":   {S: 20, T: 100, En: hace(time.Minute)},
		"visto": {S: 99, T: 100, En: hace(time.Second)},
	}
	if da := p.Empezados(ahora); !reflect.DeepEqual(da, []string{"hoy", "ayer"}) {
		t.Errorf("empezados = %v", da)
	}
}
