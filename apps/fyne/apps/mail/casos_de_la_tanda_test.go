// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"testing"
	"time"
)

// Los casos que la web y Fyne deciden igual, de los ficheros de `testdata/` que leen también
// las pruebas de `apps/frontend/apps/mail/src/lib/`.

// normalizado es un valor guardado, tal como sale del JSON, y lo que se lee de él.
type normalizado[T any] struct {
	Nombre string
	Entra  any
	Sale   T
}

func comprobar[T any](t *testing.T, casos []normalizado[T], f func(any) T) {
	t.Helper()
	if len(casos) == 0 {
		t.Error("el fichero de casos no los trae")
	}
	for _, c := range casos {
		igual(t, c.Nombre, f(c.Entra), c.Sale)
	}
}

func TestLoGuardadoEnElDispositivo(t *testing.T) {
	casos := casosCompartidos[struct {
		MarcarLeido, Respuesta, CopiaParaMi []normalizado[string]
		TamanoTexto                         []normalizado[int]
		Importantes                         []normalizado[[]string]
		NombresDeBusqueda                   []normalizado[map[string]string]
		Recordatorios                       []normalizado[[]Recordatorio]
	}](t, "en-el-dispositivo.json")
	comprobar(t, casos.MarcarLeido, normalizarMarcarLeido)
	comprobar(t, casos.Respuesta, normalizarRespuesta)
	comprobar(t, casos.CopiaParaMi, normalizarCopiaParaMi)
	comprobar(t, casos.TamanoTexto, normalizarTamanoTexto)
	comprobar(t, casos.Importantes, normalizarImportantes)
	comprobar(t, casos.NombresDeBusqueda, normalizarNombres)
	comprobar(t, casos.Recordatorios, normalizarRecordatorios)
}

// TestLosRecordatoriosVencidos: el que ya ha llegado a su hora, el más antiguo primero.
func TestLosRecordatoriosVencidos(t *testing.T) {
	ahora := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	got := recordatoriosVencidos([]Recordatorio{
		{"mañana", "2026-12-27T08:00:00.000Z"}, {"hoy", "2026-12-26T09:00:00.000Z"}, {"ayer", "2026-12-25T08:00:00.000Z"},
	}, ahora)
	igual(t, "vencidos", got, []Recordatorio{{"ayer", "2026-12-25T08:00:00.000Z"}, {"hoy", "2026-12-26T09:00:00.000Z"}})
}

func TestBuscarEnTexto(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Texto, Consulta string
		Total                   int
		Fragmentos              []Fragmento
	}](t, "buscar-en-conversacion.json") {
		total, fs := BuscarEnTexto(c.Texto, c.Consulta)
		igual(t, c.Nombre+" (cuántas)", total, c.Total)
		if len(fs)+len(c.Fragmentos) > 0 {
			igual(t, c.Nombre, fs, c.Fragmentos)
		}
	}
}

func TestConversacionComoTexto(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Asunto, Sale string
		Mensajes             []MensajeComoTexto
	}](t, "conversacion-como-texto.json") {
		igual(t, c.Nombre, ConversacionComoTexto(c.Asunto, c.Mensajes), c.Sale)
	}
}

func TestConCopiaParaMi(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Para, CC, CCO, Propia, Modo string
		Sale                                struct{ CC, CCO string }
	}](t, "copia-para-mi.json") {
		cc, cco := ConCopiaParaMi(c.Para, c.CC, c.CCO, c.Propia, c.Modo)
		igual(t, c.Nombre, [2]string{cc, cco}, [2]string{c.Sale.CC, c.Sale.CCO})
	}
}

func TestPasarACco(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Para, CC, CCO, Propia string
		Sale                          struct{ Para, CC, CCO string }
	}](t, "pasar-a-cco.json") {
		para, cc, cco := PasarACco(c.Para, c.CC, c.CCO, c.Propia)
		igual(t, c.Nombre, [3]string{para, cc, cco}, [3]string{c.Sale.Para, c.Sale.CC, c.Sale.CCO})
	}
}

func TestEnlacesDelCorreo(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, HTML, Texto string
		Enlaces             []struct{ Texto, URL, Dominio, Limpia string }
	}](t, "enlaces-del-correo.json") {
		got := EnlacesDelCorreo(c.HTML, c.Texto)
		if len(got) != len(c.Enlaces) {
			t.Errorf("%s: %+v, y se esperaban %+v", c.Nombre, got, c.Enlaces)
			continue
		}
		for i, e := range c.Enlaces {
			igual(t, c.Nombre, [4]string{got[i].Texto, got[i].URL, got[i].Dominio, SinSeguimiento(got[i].URL)},
				[4]string{e.Texto, e.URL, e.Dominio, e.Limpia})
		}
	}
}

func TestOrdenarDestinos(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Consulta string
		Nombres          []string
		Orden            []int
	}](t, "ir-a.json") {
		if got := OrdenarDestinos(c.Nombres, c.Consulta); len(got)+len(c.Orden) > 0 {
			igual(t, c.Nombre, got, c.Orden)
		}
	}
}

func TestIDsDelRemitente(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Direccion, Entrada string
		Conservar                  bool
		Mensajes                   []SobreDeRemitente
		IDs                        []string
	}](t, "limpiar-remitente.json") {
		if got := IDsDelRemitente(c.Mensajes, c.Direccion, c.Entrada, c.Conservar); len(got)+len(c.IDs) > 0 {
			igual(t, c.Nombre, got, c.IDs)
		}
	}
}

func TestMedidasReducidas(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre      string
		Ancho, Alto int
		Sale        struct{ Ancho, Alto int }
	}](t, "medidas-foto.json") {
		w, h := MedidasReducidas(c.Ancho, c.Alto)
		igual(t, c.Nombre, [2]int{w, h}, [2]int{c.Sale.Ancho, c.Sale.Alto})
	}
}

func TestMensajesIntermedios(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre  string
		Leidos  []bool
		Abre    int
		Ocultos []int // desde y hasta, incluidos; nil, ninguno
	}](t, "mensajes-intermedios.json") {
		igual(t, c.Nombre+" (dónde abre)", DondeAbrir(c.Leidos), c.Abre)
		desde, hasta, hay := Intermedios(c.Leidos)
		if hay != (c.Ocultos != nil) || hay && !slices.Equal(c.Ocultos, []int{desde, hasta}) {
			t.Errorf("%s: esconde %d-%d (%v), y se esperaba %v", c.Nombre, desde, hasta, hay, c.Ocultos)
		}
	}
}

func TestPartirPegado(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Texto string
		Fichas        []string
		Repetidas     []int
	}](t, "pegar-direcciones.json") {
		got := PartirPegado(c.Texto)
		igual(t, c.Nombre, got, c.Fichas)
		igual(t, c.Nombre+" (repetidas)", Repetidas(got), c.Repetidas)
		// Lo que se pega vuelve a leerse igual del texto del campo.
		if fichas, actual := PartirDirecciones(UnirDireccionesCampo(got, "")); len(got) > 0 {
			igual(t, c.Nombre+" (ida y vuelta)", fichas, got)
			igual(t, c.Nombre+" (sin nada a medias)", actual, "")
		}
	}
}

func TestEsPrimeraVez(t *testing.T) {
	for _, c := range casosCompartidos[[]struct {
		Nombre, Hilo, Direccion string
		Encontrados             []Encontrado
		Sale                    bool
	}](t, "primera-vez.json") {
		igual(t, c.Nombre, EsPrimeraVez(c.Encontrados, c.Hilo, c.Direccion), c.Sale)
	}
}
