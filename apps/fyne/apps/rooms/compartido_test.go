// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// La lógica que Rooms comparte con la web, contra los MISMOS casos: el JSON es el que lee
// `src/lib/compartido.test.ts`. Si las dos se separan, falla una.

type par struct{ a, b string }

func (p *par) UnmarshalJSON(b []byte) error {
	var v [2]string
	err := json.Unmarshal(b, &v)
	p.a, p.b = v[0], v[1]
	return err
}

type casosCompartidos struct {
	Cita []struct{ Nombre, Cuerpo, Autor, Quiero string }
	//nolint:tagliatelle // Las claves son las que ya lee la web.
	PlegarTexto []struct {
		Nombre, Antes, Repite, Acaba string
		Veces, Letras                int
	} `json:"plegarTexto"`
	Plegar []struct {
		Nombre                  string
		Lineas, Ancho, Visibles int
	}
	Canales []struct {
		Texto  string
		Quiero []par
	}
	MisCanales []string `json:"misCanales"` //nolint:tagliatelle // ídem
	Recientes  []struct {
		Lista  []string
		Emoji  string
		Quiero []string
	}
	Rapidas    []struct{ Recientes, Quiero []string }
	Reloj      [][2]any
	Teclas     []par
	Silenciado []struct {
		Nombre  string
		Medidas [][3]any
	}
	Zoom     [][3]float32
	Arrastre [][4]float32
	Dia      []struct {
		Instantes []time.Time
		Inicio    time.Time
		Quiero    int
	}
	Respuestas    []par
	Usar          [][3]string
	Ocupados      [][2]any
	Recordatorios struct {
		Lista            [][3]any
		Ahora            int64
		Vencidos, Quedan []string
	}
	Enviar []struct {
		Mayus, Ctrl bool
		ConCtrl     bool `json:"conCtrl"` //nolint:tagliatelle // ídem
		Quiero      bool
	}
	Voz struct {
		PCM []int16
		WAV string
	}
	Sonido []struct {
		Nombre, Clase, Nivel, Tipo         string
		Propio, Personal, Bloqueado        bool
		Silencio, Silenciado, Activo, Foco bool
		Directos                           *bool // sin él, el de por defecto: encendido
		SinCanal                           bool  `json:"sinCanal"` //nolint:tagliatelle // ídem
		Resto, Quiero                      bool
	}
	PalabrasClave []struct {
		Texto  string
		Claves []string
		Quiero bool
	} `json:"palabrasClave"` //nolint:tagliatelle // ídem
}

func leerCompartidos(t *testing.T) casosCompartidos {
	t.Helper()
	datos, err := os.ReadFile("testdata/compartido.json")
	if err != nil {
		t.Fatal(err)
	}
	var c casosCompartidos
	if err := json.Unmarshal(datos, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCompartidoConLaWeb(t *testing.T) {
	casos := leerCompartidos(t)
	t.Run("citar", func(t *testing.T) {
		for _, c := range casos.Cita {
			if d := CuerpoCitado(c.Cuerpo, c.Autor); d != c.Quiero {
				t.Errorf("%s: %q, quiero %q", c.Nombre, d, c.Quiero)
			}
		}
	})
	t.Run("plegar", func(t *testing.T) {
		for _, c := range casos.Plegar {
			cuerpo := strings.TrimSuffix(strings.Repeat(strings.Repeat("x", c.Ancho)+"\n", c.Lineas), "\n")
			n := 0
			if r := CuerpoPlegado(cuerpo); r != "" {
				n = strings.Count(r, "\n") + 1
			}
			if n != c.Visibles {
				t.Errorf("%s: %d líneas, quiero %d", c.Nombre, n, c.Visibles)
			}
		}
		for _, c := range casos.PlegarTexto {
			r := CuerpoPlegado(c.Antes + strings.Repeat(c.Repite, c.Veces))
			if !strings.HasSuffix(r, c.Acaba) || len([]rune(r)) != c.Letras {
				t.Errorf("%s: %d letras y acaba en %q", c.Nombre, len([]rune(r)), r[max(0, len(r)-20):])
			}
		}
	})
	t.Run("canales", func(t *testing.T) {
		for _, c := range casos.Canales {
			var hay []par
			for _, x := range PartirCanales(c.Texto, casos.MisCanales) {
				hay = append(hay, par{x.Texto, x.Canal})
			}
			if !slices.Equal(hay, c.Quiero) {
				t.Errorf("%q: %v, quiero %v", c.Texto, hay, c.Quiero)
			}
		}
	})
	t.Run("emoji", func(t *testing.T) {
		for _, c := range casos.Recientes {
			if d := AnadirReciente(c.Lista, c.Emoji); !slices.Equal(d, c.Quiero) {
				t.Errorf("%v + %s = %v, quiero %v", c.Lista, c.Emoji, d, c.Quiero)
			}
		}
		for _, c := range casos.Rapidas {
			if d := Rapidas(c.Recientes); !slices.Equal(d, c.Quiero) {
				t.Errorf("rápidas de %v = %v, quiero %v", c.Recientes, d, c.Quiero)
			}
		}
	})
	t.Run("llamada", func(t *testing.T) {
		for _, c := range casos.Reloj {
			s := c[0].(float64)
			if d := RelojDeLlamada(time.Duration(s * float64(time.Second))); d != c[1] {
				t.Errorf("%v s = %s, quiero %v", s, d, c[1])
			}
		}
		for _, c := range casos.Teclas {
			if d := AccionDeTecla(c.a); string(d) != c.b {
				t.Errorf("%q = %q, quiero %q", c.a, d, c.b)
			}
		}
		cero := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
		for _, c := range casos.Silenciado {
			var s Silenciado
			for _, m := range c.Medidas {
				ms := m[0].(float64)
				if d := s.Medir(m[1].(float64), cero.Add(time.Duration(ms)*time.Millisecond)); d != m[2] {
					t.Errorf("%s en %v ms: %v, quiero %v", c.Nombre, ms, d, m[2])
				}
			}
		}
	})
	t.Run("visor", func(t *testing.T) {
		for _, c := range casos.Zoom {
			if d := ZoomSiguiente(c[0], int(c[1])); d != c[2] {
				t.Errorf("%v paso %v = %v, quiero %v", c[0], c[1], d, c[2])
			}
		}
		for _, c := range casos.Arrastre {
			if d := AcotarArrastre(c[0], c[1], c[2]); d != c[3] {
				t.Errorf("arrastre %v = %v", c, d)
			}
		}
	})
	t.Run("día", func(t *testing.T) {
		for _, c := range casos.Dia {
			var ms []api.RoomsMessage
			for _, x := range c.Instantes {
				ms = append(ms, api.RoomsMessage{CreatedAt: x})
			}
			if d := ElegirDelDia(ms, c.Inicio); d != c.Quiero {
				t.Errorf("%v desde %v = %d, quiero %d", c.Instantes, c.Inicio, d, c.Quiero)
			}
		}
	})
	t.Run("respuestas", func(t *testing.T) {
		for _, c := range casos.Respuestas {
			if d := NombreDeRespuesta(c.a); d != c.b {
				t.Errorf("%q = %q, quiero %q", c.a, d, c.b)
			}
		}
		for _, c := range casos.Usar {
			if d := TextoConRespuesta(c[0], c[1]); d != c[2] {
				t.Errorf("%q sobre %q = %q, quiero %q", c[1], c[0], d, c[2])
			}
		}
		for _, c := range casos.Ocupados {
			if d := NombreOcupado(c[0].(string), []api.RoomsCommand{{Name: "jira"}}); d != c[1] {
				t.Errorf("%v ocupado = %v, quiero %v", c[0], d, c[1])
			}
		}
	})
	t.Run("recordatorios", func(t *testing.T) {
		var lista []Recordatorio
		for _, c := range casos.Recordatorios.Lista {
			lista = ConRecordatorio(lista, Recordatorio{Canal: c[0].(string), Mensaje: c[1].(string), Cuando: int64(c[2].(float64))})
		}
		ids := func(rs []Recordatorio) (out []string) {
			for _, r := range rs {
				out = append(out, r.Mensaje)
			}
			return out
		}
		vencidos, quedan := RepartirRecordatorios(lista, casos.Recordatorios.Ahora)
		if !slices.Equal(ids(vencidos), casos.Recordatorios.Vencidos) || !slices.Equal(ids(quedan), casos.Recordatorios.Quedan) {
			t.Errorf("vencidos %v y quedan %v", ids(vencidos), ids(quedan))
		}
		if n := len(ConRecordatorio(lista, Recordatorio{Canal: "c1", Mensaje: "m1", Cuando: 9})); n != 3 {
			t.Errorf("pedirlo otra vez lo duplica: %d", n)
		}
	})
	t.Run("enviar", func(t *testing.T) {
		for _, c := range casos.Enviar {
			if d := EnviaLaTecla(c.Mayus, c.Ctrl, c.ConCtrl); d != c.Quiero {
				t.Errorf("%+v = %v", c, d)
			}
		}
	})
	t.Run("sonido", func(t *testing.T) {
		for _, c := range casos.Sonido {
			canal := &Canal{
				Silenciado: c.Silenciado,
				Nivel:      map[string]Aviso{"": AvisarTodo, "mentions": AvisarMenciones, "none": AvisarNada}[c.Nivel],
			}
			if c.Clase == "direct" {
				canal.Clase = Directo
			}
			if c.SinCanal {
				canal = nil
			}
			prefs := PreferenciasSonido{Directos: c.Directos == nil || *c.Directos, Resto: c.Resto}
			if d := DebeSonar(canal, ContextoSonido{
				Propio: c.Propio, Llamada: c.Tipo == "call", Personal: c.Personal, Bloqueado: c.Bloqueado,
				Silencio: c.Silencio, CanalActivo: c.Activo, VentanaConFoco: c.Foco, Prefs: prefs,
			}); d != c.Quiero {
				t.Errorf("%s: suena %v, quiero %v", c.Nombre, d, c.Quiero)
			}
		}
		for _, c := range casos.PalabrasClave {
			if d := LlevaPalabraClave(c.Texto, c.Claves); d != c.Quiero {
				t.Errorf("%q con %q = %v, quiero %v", c.Texto, c.Claves, d, c.Quiero)
			}
		}
	})
	t.Run("voz", func(t *testing.T) {
		datos := WAVDe(casos.Voz.PCM)
		if d := base64.StdEncoding.EncodeToString(datos); d != casos.Voz.WAV {
			t.Errorf("WAV %s, quiero %s", d, casos.Voz.WAV)
		}
		// Y se vuelve a leer, tres veces más largo: a la velocidad de la tarjeta.
		pcm, err := PCMDe(datos)
		if err != nil || len(pcm) != len(casos.Voz.PCM)*razonVoz || pcm[razonVoz] != casos.Voz.PCM[1] {
			t.Errorf("de vuelta %v, %v", pcm, err)
		}
		if _, err := PCMDe([]byte("RIFFxxxxWAVEfmt ")); err == nil {
			t.Error("un WAV sin datos no se puede oír")
		}
	})
}
