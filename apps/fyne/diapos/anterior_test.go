// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// La app nativa que ya está instalada no conoce los campos de las funciones de 2026-12, y la
// única manera de que no los borre es que su `Fiel` diga que no los entiende: abre la
// presentación en solo lectura. Aquí están sus tipos, copiados tal cual de la versión anterior
// (los que han cambiado; los demás son los mismos), con la prueba de que con CADA campo nuevo
// se planta y de que sin ninguno se escribe lo mismo, byte a byte.

//nolint:tagliatelle // las claves son las de `SlidesModel` en la web
type (
	modeloAnterior struct {
		Diapos     []diapoAnterior `json:"slides"`
		Tema       string          `json:"theme,omitempty"`
		Temas      []TemaPropio    `json:"themes,omitempty"`
		Patron     *patronAnterior `json:"master,omitempty"`
		Tamano     *Tamano         `json:"size,omitempty"`
		Proteccion *Proteccion     `json:"protect,omitempty"`
	}
	patronAnterior struct {
		Cajas   []cajaAnterior   `json:"boxes"`
		Disenos []disenoAnterior `json:"layouts,omitempty"`
	}
	disenoAnterior struct {
		ID         string             `json:"id"`
		Nombre     string             `json:"name"`
		Cajas      []cajaAnterior     `json:"boxes"`
		Decor      []cajaAnterior     `json:"decor,omitempty"`
		Conectores []conectorAnterior `json:"connectors,omitempty"`
		SinPatron  bool               `json:"hideMaster,omitempty"`
	}
	diapoAnterior struct {
		ID         string             `json:"id"`
		Cajas      []cajaAnterior     `json:"boxes"`
		Conectores []conectorAnterior `json:"connectors,omitempty"`
		Transicion string             `json:"transition,omitempty"`
		Notas      string             `json:"notes,omitempty"`
		Fondo      string             `json:"bg,omitempty"`
		SinPatron  *bool              `json:"hideMaster,omitempty"`
		Diseno     string             `json:"layout,omitempty"`
		Oculta     *bool              `json:"hidden,omitempty"`
	}
	cajaAnterior struct {
		ID        string           `json:"id"`
		X         float64          `json:"x"`
		Y         float64          `json:"y"`
		W         float64          `json:"w"`
		H         float64          `json:"h"`
		Tipo      string           `json:"kind,omitempty"`
		HTML      string           `json:"html"`
		Src       string           `json:"src,omitempty"`
		Alt       string           `json:"alt,omitempty"`
		TipoMedio string           `json:"mediaType,omitempty"`
		Cartel    string           `json:"poster,omitempty"`
		AutoPlay  *bool            `json:"autoplay,omitempty"`
		Bucle     *bool            `json:"loop,omitempty"`
		Controles *bool            `json:"controls,omitempty"`
		Pistas    []Pista          `json:"tracks,omitempty"`
		Forma     string           `json:"shape,omitempty"`
		Relleno   string           `json:"fill,omitempty"`
		Trazo     string           `json:"stroke,omitempty"`
		Grafico   *graficoAnterior `json:"chart,omitempty"`
		Diagrama  *Diagrama        `json:"smartart,omitempty"`
		Anims     []animAnterior   `json:"anims,omitempty"`
		Anim      *animAnterior    `json:"anim,omitempty"`
		Accion    json.RawMessage  `json:"action,omitempty"`
		Grupo     string           `json:"groupId,omitempty"`
		Giro      float64          `json:"rot,omitempty"`
	}
	conectorAnterior struct {
		ID          string  `json:"id"`
		Trazado     string  `json:"kind"`
		Desde       Extremo `json:"from"`
		Hasta       Extremo `json:"to"`
		PuntaInicio *bool   `json:"startArrow,omitempty"`
		PuntaFin    *bool   `json:"endArrow,omitempty"`
		Trazo       string  `json:"stroke,omitempty"`
	}
	animAnterior struct {
		Tipo    string  `json:"type"`
		Orden   float64 `json:"order"`
		Disparo string  `json:"trigger,omitempty"`
		Puntos  []Punto `json:"points,omitempty"`
	}
	graficoAnterior struct {
		Tipo    string     `json:"type"`
		Rejilla [][]string `json:"grid"`
	}
)

// abrirConLaAnterior es lo que hace la nativa instalada al abrir: su modelo, y si lo entiende
// entero (si no, solo lectura).
func abrirConLaAnterior(t *testing.T, crudo string) (*modeloAnterior, bool) {
	t.Helper()
	var m modeloAnterior
	if err := json.Unmarshal([]byte(crudo), &m); err != nil {
		t.Fatal(err)
	}
	var antes, despues any
	if json.Unmarshal([]byte(crudo), &antes) != nil || json.Unmarshal([]byte(comoJSON(m)), &despues) != nil {
		t.Fatal("no es JSON")
	}
	return &m, reflect.DeepEqual(antes, despues)
}

// sinNovedades lleva de todo menos las funciones nuevas.
const sinNovedades = `{"slides":[{"id":"a","boxes":[` +
	`{"id":"t","x":10,"y":10,"w":40,"h":20,"html":"<p>hola <b>dos</b> &lt;tres&gt;</p>","action":"next","anims":[{"type":"fade","order":1,"trigger":"after"}]},` +
	`{"id":"i","x":10,"y":40,"w":40,"h":30,"kind":"image","html":"","src":"data:image/png;base64,AA","alt":"un pez","rot":15},` +
	`{"id":"f","x":55,"y":10,"w":20,"h":20,"kind":"shape","html":"","shape":"rect","fill":"#DC2626","stroke":"#0A0A0A"},` +
	`{"id":"g","x":55,"y":40,"w":40,"h":40,"kind":"chart","html":"","chart":{"type":"bar","grid":[["","A"],["Ene","1"]]}}],` +
	`"connectors":[{"id":"c","kind":"elbow","from":{"boxId":"t","anchor":"right"},"to":{"x":80,"y":90},"endArrow":true}],` +
	`"transition":"fade","notes":"una nota"},{"id":"b","boxes":[],"hidden":true}],"theme":"menta"}`

func TestUnaNativaSinActualizarNoBorraLoNuevo(t *testing.T) {
	if _, entiende := abrirConLaAnterior(t, sinNovedades); !entiende {
		t.Fatal("la muestra ya lleva algo que la versión anterior no entiende")
	}
	uno, no, dos := 1.0, false, 2.5
	novedades := map[string]func(d *Diapo){
		"imagen de fondo":   func(d *Diapo) { d.ImagenFondo = "data:image/png;base64,AA" },
		"sección":           func(d *Diapo) { d.Seccion = "Apertura" },
		"transición con ms": func(d *Diapo) { d.TransicionMS = &uno },
		"tiempo ensayado":   func(d *Diapo) { d.Avance = &dos },
		"narración": func(d *Diapo) {
			d.Narracion = &Narracion{Medio: strings.Repeat("a", 64), Tipo: "audio/mp4", MS: &dos, Pasos: []float64{1}}
		},
		"recorte del inicio":  func(d *Diapo) { d.Cajas[1].QuitaInicio = &uno },
		"recorte del final":   func(d *Diapo) { d.Cajas[1].QuitaFin = &uno },
		"adorno":              func(d *Diapo) { d.Cajas[1].Decorativa = puntero(true) },
		"enlace web":          func(d *Diapo) { d.Cajas[0].Enlace = "https://example.org/" },
		"margen":              func(d *Diapo) { d.Cajas[0].Margen = &uno },
		"alineación vertical": func(d *Diapo) { d.Cajas[0].Vertical = "middle" },
		"opacidad":            func(d *Diapo) { d.Cajas[0].Opacidad = &uno },
		"sombra":              func(d *Diapo) { d.Cajas[0].Sombra = &no },
		"voltear h":           func(d *Diapo) { d.Cajas[1].VolteoH = &no },
		"voltear v":           func(d *Diapo) { d.Cajas[1].VolteoV = &no },
		"recorte":             func(d *Diapo) { d.Cajas[1].Recorte = &dibujo.Recorte{T: .1} },
		"correcciones":        func(d *Diapo) { d.Cajas[1].Tono = "20 0" },
		"resplandor":          func(d *Diapo) { d.Cajas[1].Resplandor = "8 #2563EB" },
		"bordes suaves":       func(d *Diapo) { d.Cajas[1].Suave = 6 },
		"reflejo":             func(d *Diapo) { d.Cajas[1].Reflejo = "55 4" },
		"sombra interior":     func(d *Diapo) { d.Cajas[1].Interior = "5 4 45" },
		"bisel":               func(d *Diapo) { d.Cajas[1].Bisel = "circle 6" },
		"grosor":              func(d *Diapo) { d.Cajas[2].Grosor = &uno },
		"punta al inicio":     func(d *Diapo) { d.Cajas[2].PuntaInicio = puntero(true) },
		"raya":                func(d *Diapo) { d.Cajas[2].Raya = "dot" },
		"grosor del conector": func(d *Diapo) { d.Conectores[0].Grosor = &uno },
		"raya del conector":   func(d *Diapo) { d.Conectores[0].Raya = "dash" },
		"duración":            func(d *Diapo) { d.Cajas[0].Anims[0].Dur = &uno },
		"retardo":             func(d *Diapo) { d.Cajas[0].Anims[0].Retardo = &uno },
		"variante":            func(d *Diapo) { d.Cajas[3].Grafico.Variante = "barh" },
		"título del gráfico":  func(d *Diapo) { d.Cajas[3].Grafico.Titulo = "x" },
		"leyenda":             func(d *Diapo) { d.Cajas[3].Grafico.Leyenda = "right" },
		"etiquetas":           func(d *Diapo) { d.Cajas[3].Grafico.Etiquetas = &no },
		"colores":             func(d *Diapo) { d.Cajas[3].Grafico.Colores = []string{"#DC2626"} },
	}
	todas := map[string]func(m *Modelo){
		"presentaciones personalizadas": func(m *Modelo) { m.Pases = []Pase{{ID: "p", Nombre: "P", Diapos: []string{"a"}}} },
	}
	for nombre, poner := range novedades {
		todas[nombre] = func(m *Modelo) { poner(&m.Diapos[0]) }
	}
	for nombre, poner := range todas {
		m, err := Leer([]byte(sinNovedades))
		if err != nil {
			t.Fatal(err)
		}
		poner(m)
		crudo := comoJSON(m)
		if crudo == sinNovedades {
			t.Errorf("%s no se escribe", nombre)
		}
		if _, entiende := abrirConLaAnterior(t, crudo); entiende {
			t.Errorf("%s: la versión anterior lo abre para editar y lo borraría al guardar", nombre)
		}
		nuevo, err := Leer([]byte(crudo))
		if err != nil || !nuevo.Fiel([]byte(crudo)) {
			t.Errorf("%s: esta versión lo abre en solo lectura", nombre)
		}
	}
	// Que no se quede fuera ninguno: los campos que tiene esta versión y no la anterior.
	faltan := 0
	for _, par := range [][2]reflect.Type{
		{reflect.TypeFor[Diapo](), reflect.TypeFor[diapoAnterior]()},
		{reflect.TypeFor[Caja](), reflect.TypeFor[cajaAnterior]()},
		{reflect.TypeFor[Conector](), reflect.TypeFor[conectorAnterior]()},
		{reflect.TypeFor[Anim](), reflect.TypeFor[animAnterior]()},
		{reflect.TypeFor[Grafico](), reflect.TypeFor[graficoAnterior]()},
		{reflect.TypeFor[Modelo](), reflect.TypeFor[modeloAnterior]()},
		{reflect.TypeFor[Patron](), reflect.TypeFor[patronAnterior]()},
		{reflect.TypeFor[Diseno](), reflect.TypeFor[disenoAnterior]()},
	} {
		faltan += seGuardan(par[0]) - seGuardan(par[1])
	}
	if faltan != len(todas) {
		t.Errorf("el modelo tiene %d campos nuevos y aquí se prueban %d", faltan, len(todas))
	}
}

// seGuardan son los campos de un tipo que se escriben.
func seGuardan(t reflect.Type) int {
	n := 0
	for f := range t.Fields() {
		if f.Tag.Get("json") != "-" {
			n++
		}
	}
	return n
}

// Sin nada nuevo, las dos versiones escriben lo mismo.
func TestSinFuncionesNuevasSeEscribeLoMismoByteAByte(t *testing.T) {
	for _, crudo := range []string{sinNovedades, conGraficoYDiagrama, protegida} {
		m, err := Leer([]byte(crudo))
		if err != nil {
			t.Fatal(err)
		}
		anterior, _ := abrirConLaAnterior(t, crudo)
		if a, b := comoJSON(anterior), comoJSON(m); a != b {
			t.Errorf("esta versión escribe\n%s\ny la anterior\n%s", b, a)
		}
	}
	// Abrir, elegir cada caja y mirar sus paneles no escribe nada.
	e, _, _ := montar(t, sinNovedades)
	antes := e.Serializar()
	for _, c := range e.m.Diapos[0].Cajas {
		e.SeleccionarSolo(c.ID)
		for _, p := range []string{abajoObjeto, abajoAnim, abajoGrafico} {
			e.abajo = p
			e.recomponer()
		}
	}
	if e.Serializar() != antes {
		t.Error("mirar los paneles ha cambiado la presentación")
	}
}

// Una nativa anterior con la presentación YA abierta para editar cuando alguien le pone algo
// nuevo en la web: guarda solo lo que ella ha cambiado, y lo nuevo sigue.
func TestLoQueGuardaUnaNativaYaAbiertaNoPisaLoNuevo(t *testing.T) {
	anterior, _ := abrirConLaAnterior(t, sinNovedades)
	base := comoJSON(anterior)
	anterior.Diapos[0].Cajas[1].X = 33 // mueve la imagen
	anterior.Diapos[0].Notas = "otra nota"
	cambios, err := api.Diferencias(base, comoJSON(anterior))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := Leer([]byte(sinNovedades))
	d := &m.Diapos[0]
	d.Cajas[1].Recorte, d.Cajas[1].Enlace = &dibujo.Recorte{L: .25}, "https://example.org/"
	d.Avance, d.ImagenFondo = puntero(3.5), "data:image/png;base64,AA"
	var suyos []model.Cambio
	if err := json.Unmarshal([]byte(comoJSON(cambios)), &suyos); err != nil {
		t.Fatal(err)
	}
	queda, err := model.AplicarCambios(comoJSON(m), suyos)
	if err != nil {
		t.Fatal(err)
	}
	r, _ := Leer([]byte(queda))
	c := r.Diapos[0].Cajas[1]
	if c.X != 33 || r.Diapos[0].Notas != "otra nota" {
		t.Errorf("no se ha guardado lo suyo: %+v", c)
	}
	if c.Recorte == nil || c.Recorte.L != .25 || c.Enlace == "" || r.Diapos[0].Avance == nil || r.Diapos[0].ImagenFondo == "" {
		t.Errorf("ha pisado lo nuevo: %s", queda)
	}
	if !slices.ContainsFunc(suyos, func(c model.Cambio) bool { return strings.Contains(string(c.Value), "33") }) {
		t.Error("el parche no lleva el cambio")
	}
}
