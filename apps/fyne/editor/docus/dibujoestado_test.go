// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// sesionDePrueba es una sesión nueva de 640 × 400 en castellano.
func sesionDePrueba(t testing.TB) *estadoDibujo {
	t.Helper()
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	return nuevoEstadoDibujo(escena.Vacia(640, 400, "Capa 1"), func(clave string, vars ...i18n.Vars) string {
		if len(vars) > 0 {
			return tr.T(clave, vars[0])
		}
		return tr.T(clave, nil)
	})
}

func pt(x, y float64) escena.Punto { return escena.Punto{X: x, Y: y} }

// dibujar es un gesto entero con el ratón.
func (d *estadoDibujo) dibujar(h herramienta, puntos ...escena.Punto) {
	d.herr = h
	d.pulsar(puntos[0], "", 5, false)
	for _, p := range puntos[1:] {
		d.arrastrar(p, 5)
	}
	d.soltar(puntos[len(puntos)-1])
}

// nombres son los de los objetos de la escena que se ve, de abajo arriba.
func (d *estadoDibujo) nombres() string {
	var out []string
	for _, c := range d.escena().Capas {
		for _, n := range c.Nodos {
			out = append(out, n.Nombre)
		}
	}
	return strings.Join(out, ", ")
}

// TestLoQueSeDibujaEsLoDeLaWeb compara con lo que da `estado.ts` de la web (los vectores se
// sacan de él con bun): cada herramienta con un clic, con un arrastre corto y con uno largo en
// los dos sentidos, y las ocho asas.
func TestLoQueSeDibujaEsLoDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/dibujo_estado_web.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Nodos []struct {
			H    herramienta
			G    [4]float64
			Nodo map[string]any
		}
		Caja escena.Rect
		Asas []struct {
			Asa  asaDibujo
			P    escena.Punto
			En   escena.Punto
			Caja escena.Rect
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Nodos) < 60 || len(v.Asas) != 32 {
		t.Fatalf("faltan vectores: %d nodos y %d asas", len(v.Nodos), len(v.Asas))
	}
	e := escena.Vacia(640, 400, "Capa 1")
	d := nuevoEstadoDibujo(e, func(string, ...i18n.Vars) string { return "Cosa" })
	for i, c := range v.Nodos {
		e = escena.Agregar(e, "capa1", d.nodoNuevo(c.H, e, pt(c.G[0], c.G[1]), pt(c.G[2], c.G[3])))
		var g struct {
			Capas []struct{ Nodos []map[string]any }
		}
		if err := json.Unmarshal([]byte(escena.Serializar(e)), &g); err != nil {
			t.Fatal(err)
		}
		mio := g.Capas[0].Nodos[i]
		delete(mio, "id")
		if !reflect.DeepEqual(mio, c.Nodo) {
			t.Errorf("%s con %v:\n sale  %v\n la web %v", c.H, c.G, mio, c.Nodo)
		}
	}
	for _, c := range v.Asas {
		if en, caja := c.Asa.en(v.Caja), c.Asa.caja(v.Caja, c.P); en != c.En || caja != c.Caja {
			t.Errorf("asa %s hasta %v: %v %v; la web, %v %v", c.Asa, c.P, en, caja, c.En, c.Caja)
		}
	}
}

// TestCadaGestoEsUnPasoDelHistorial: dibujar arrastrando, mover, estirar por un asa y dibujar a
// mano son un paso cada uno, por muchos movimientos que lleven; deshacer y rehacer los recorren,
// y un clic sin mover no abre ninguno.
func TestCadaGestoEsUnPasoDelHistorial(t *testing.T) {
	d := sesionDePrueba(t)
	d.dibujar("rect", pt(100, 100), pt(150, 120), pt(200, 160))
	if d.nombres() != "Rectángulo 1" || d.herr != herrSeleccionar || len(d.sel) != 1 || len(d.pasado) != 1 {
		t.Fatalf("tras dibujar: %q, herramienta %q, %d elegidos, %d pasos", d.nombres(), d.herr, len(d.sel), len(d.pasado))
	}
	caja := func() escena.Rect {
		v, ok := d.unico()
		if !ok {
			t.Fatal("no hay un solo objeto elegido")
		}
		return escena.Rect{X: v.Nodo.X, Y: v.Nodo.Y, W: v.Nodo.W, H: v.Nodo.H}
	}
	if caja() != (escena.Rect{X: 100, Y: 100, W: 100, H: 60}) {
		t.Fatalf("la caja es %v", caja())
	}
	d.dibujar(herrSeleccionar, pt(150, 130)) // clic
	if len(d.pasado) != 1 {
		t.Error("un clic sin mover no cambia nada, y ha abierto un paso")
	}
	d.dibujar(herrSeleccionar, pt(150, 130), pt(160, 130), pt(170.4, 125.6))
	if caja() != (escena.Rect{X: 120, Y: 96, W: 100, H: 60}) || len(d.pasado) != 2 {
		t.Errorf("mover deja %v con %d pasos", caja(), len(d.pasado))
	}
	d.herr = herrSeleccionar
	d.pulsar(pt(220, 156), "se", 5, false)
	d.arrastrar(pt(230, 170), 5)
	d.arrastrar(pt(240, 176), 5)
	d.soltar(pt(240, 176))
	if caja() != (escena.Rect{X: 120, Y: 96, W: 120, H: 80}) || len(d.pasado) != 3 {
		t.Errorf("estirar deja %v con %d pasos", caja(), len(d.pasado))
	}
	d.deshacer()
	d.deshacer()
	d.deshacer()
	d.deshacer() // de más: no hace nada
	if d.nombres() != "" || len(d.futuro) != 3 || d.presente != d.inicial {
		t.Errorf("deshacerlo todo deja %q y %d por rehacer", d.nombres(), len(d.futuro))
	}
	d.rehacer()
	d.rehacer()
	d.rehacer()
	if d.nombres() != "Rectángulo 1" || len(d.futuro) != 0 || len(d.pasado) != 3 {
		t.Errorf("rehacerlo todo deja %q", d.nombres())
	}
	for range 150 {
		d.sel = []string{d.presente.Capas[0].Nodos[0].ID}
		d.mover(1, 0)
	}
	if len(d.pasado) != maxHistorialDibujo {
		t.Errorf("se guardan %d pasos y el tope es %d", len(d.pasado), maxHistorialDibujo)
	}
}

// Los tiradores amarillos de una forma retocada en un dibujo, que van encima de los de estirar.
func TestLosTiradoresAmarillosDelDibujo(t *testing.T) {
	d := sesionDePrueba(t)
	d.dibujar("triangle", pt(100, 100), pt(300, 200))
	if a := d.asas(); len(a) != 9 || a[0].asa != tirador+"0" || a[0].en != (escena.Punto{X: 200, Y: 102}) {
		t.Fatalf("las asas de un triángulo: %+v", a)
	}
	pasos := len(d.pasado)
	d.pulsar(pt(200, 102), tirador+"0", 5, false)
	d.arrastrar(pt(120, 150), 5)
	d.arrastrar(pt(151, 150), 5)
	d.soltar(pt(151, 150))
	v, _ := d.unico()
	if v.Nodo.Forma != "triangle:25000" || v.Nodo.W != 200 || len(d.pasado) != pasos+1 {
		t.Errorf("queda %q, de %v de ancho, con %d pasos más", v.Nodo.Forma, v.Nodo.W, len(d.pasado)-pasos)
	}
	d.dibujar("ellipse", pt(100, 100), pt(300, 200))
	if a := d.asas(); len(a) != 8 {
		t.Errorf("una elipse no se retoca, y tiene %d asas", len(a))
	}
}

// Con el teclado: el tabulador recorre los tiradores y sale, y las flechas mueven el que toca.
func TestLosTiradoresDelDibujoConElTeclado(t *testing.T) {
	d := sesionDePrueba(t)
	d.dibujar("triangle", pt(100, 100), pt(300, 200))
	forma := func() string { v, _ := d.unico(); return v.Nodo.Forma }
	if d.empujarTirador(10) || d.pasarDeTirador(-1) {
		t.Fatal("sin tirador elegido, las flechas y Mayús+Tab no son suyos")
	}
	if !d.pasarDeTirador(1) || d.pasarDeTirador(1) {
		t.Fatal("un triángulo tiene un tirador, y el Tab entra y sale")
	}
	pasos := len(d.pasado)
	if !d.empujarTirador(-10) || forma() != "triangle:44898" || len(d.pasado) != pasos+1 {
		t.Errorf("10 a la izquierda lo dejan en %q con %d pasos más", forma(), len(d.pasado)-pasos)
	}
	d.empujarTirador(-1000)
	pasos = len(d.pasado)
	if !d.empujarTirador(-10) || forma() != "triangle:0" || len(d.pasado) != pasos {
		t.Errorf("en el tope queda %q con %d pasos más", forma(), len(d.pasado)-pasos)
	}
	if !d.pasarDeTirador(-1) || d.empujarTirador(10) {
		t.Error("Mayús+Tab no vuelve al objeto")
	}
	d.pasarDeTirador(1)
	d.soltarAlgo()
	if d.enTirador != "" || len(d.seleccion()) != 1 {
		t.Error("Escape no suelta solo el tirador")
	}
	d.pasarDeTirador(1)
	d.dibujar("triangle", pt(400, 100), pt(500, 200))
	if d.empujarTirador(10) {
		t.Error("el tirador de una forma se queda en la siguiente")
	}
	d.dibujar("ellipse", pt(100, 100), pt(300, 200))
	if d.pasarDeTirador(1) {
		t.Error("una elipse no se retoca, y el Tab no sale")
	}
}

// TestElLapizYLaGoma: el trazo lleva su color y su grosor, se limpia al soltar y va a la capa
// activa; en una oculta o bloqueada no se dibuja; la goma se lleva los trazos que toca en un
// solo paso y deja las formas.
func TestElLapizYLaGoma(t *testing.T) {
	d := sesionDePrueba(t)
	d.dibujar("rect", pt(0, 0), pt(200, 200))
	d.tintaLapiz, d.grosorLapiz = "#dc2626", 4
	raya := func(y float64) []escena.Punto {
		out := make([]escena.Punto, 0, 60)
		for x := range 60 {
			out = append(out, pt(float64(20+2*x), y))
		}
		return out
	}
	d.dibujar(herrLapiz, raya(50)...)
	d.dibujar(herrLapiz, raya(100)...)
	n := d.presente.Capas[0].Nodos[1]
	if n.Tipo != escena.Trazo || n.Nombre != "Trazo a mano alzada 1" || n.Estilo.Trazo != "#dc2626" || *n.Estilo.Grosor != 4 || d.herr != herrLapiz {
		t.Fatalf("el trazo es %+v, con %+v, y la herramienta %q", n, n.Estilo, d.herr)
	}
	if len(n.Puntos) >= 60 {
		t.Errorf("una raya recta de 60 puntos guarda %d: no se ha limpiado", len(n.Puntos)/2)
	}
	pasos := len(d.pasado)
	d.dibujar(herrBorrador, pt(60, 20), pt(60, 50), pt(60, 75), pt(60, 100))
	if d.nombres() != "Rectángulo 1" || len(d.pasado) != pasos+1 {
		t.Errorf("la goma deja %q con %d pasos más", d.nombres(), len(d.pasado)-pasos)
	}
	d.dibujar(herrBorrador, pt(100, 150))
	if d.nombres() != "Rectángulo 1" || len(d.pasado) != pasos+1 {
		t.Error("la goma se lleva una forma, o abre un paso sin haber borrado nada")
	}
	for _, cambio := range []func(*escena.Capa){func(c *escena.Capa) { c.Visible = false }, func(c *escena.Capa) { c.Visible, c.Bloqueada = true, true }} {
		d.cambiarCapa("capa1", cambio)
		d.dibujar(herrLapiz, raya(80)...)
		if d.nombres() != "Rectángulo 1" {
			t.Errorf("se ha dibujado en una capa que no se puede tocar: %q", d.nombres())
		}
	}
}

// TestElMarcoYMayusEligenVarios: el marco elige lo que toca, con Mayús suma a lo que había, y
// el clic con Mayús alterna; pulsar uno de varios elegidos los mueve todos.
func TestElMarcoYMayusEligenVarios(t *testing.T) {
	d := sesionDePrueba(t)
	d.dibujar("rect", pt(10, 10), pt(60, 60))
	d.dibujar("ellipse", pt(100, 10), pt(160, 60))
	d.dibujar("star", pt(300, 300), pt(360, 360))
	elegidos := func() string {
		out := make([]string, 0, len(d.seleccion()))
		for _, id := range d.seleccion() {
			v, _ := escena.Buscar(d.presente, id)
			out = append(out, v.Nodo.Nombre)
		}
		return strings.Join(out, ", ")
	}
	d.herr = herrSeleccionar
	d.pulsar(pt(5, 80), "", 5, false)
	d.arrastrar(pt(110, 30), 5)
	if d.marco == nil || *d.marco != (escena.Rect{X: 5, Y: 30, W: 105, H: 50}) {
		t.Errorf("el marco es %v", d.marco)
	}
	d.soltar(pt(110, 30))
	if elegidos() != "Rectángulo 1, Elipse 1" || d.marco != nil {
		t.Errorf("el marco elige %q", elegidos())
	}
	d.pulsar(pt(400, 380), "", 5, true)
	d.arrastrar(pt(350, 350), 5)
	d.soltar(pt(350, 350))
	if elegidos() != "Rectángulo 1, Elipse 1, Estrella 1" {
		t.Errorf("el marco con Mayús elige %q", elegidos())
	}
	d.pulsar(pt(330, 330), "", 5, true)
	d.soltar(pt(330, 330))
	if elegidos() != "Rectángulo 1, Elipse 1" {
		t.Errorf("Mayús sobre uno elegido deja %q", elegidos())
	}
	antes := d.presente.Capas[0].Nodos[1].X
	d.dibujar(herrSeleccionar, pt(30, 30), pt(40, 30))
	if d.presente.Capas[0].Nodos[1].X != antes+10 || elegidos() != "Rectángulo 1, Elipse 1" {
		t.Error("arrastrar uno de los elegidos no los mueve todos")
	}
	d.dibujar(herrSeleccionar, pt(600, 50))
	if elegidos() != "" {
		t.Errorf("un clic en el vacío deja %q", elegidos())
	}
}

// TestConectarAgruparYDiagramas: el conector une a los dos elegidos con una flecha y los sigue;
// el grupo se nombra y se deshace en sus hijos; un diagrama va a una capa nueva, que pasa a ser
// la activa.
func TestConectarAgruparYDiagramas(t *testing.T) {
	d := sesionDePrueba(t)
	d.dibujar("rect", pt(10, 10), pt(60, 60))
	d.conectar()
	if len(d.pasado) != 1 {
		t.Error("con un solo objeto se ha conectado algo")
	}
	d.dibujar("ellipse", pt(200, 10), pt(260, 60))
	a, b := d.presente.Capas[0].Nodos[0].ID, d.presente.Capas[0].Nodos[1].ID
	d.sel = []string{a, b}
	d.conectar()
	v, ok := d.unico()
	if !ok || v.Nodo.Tipo != escena.Conector || v.Nodo.Nombre != "Conector 1" || v.Nodo.Trazado != "straight" ||
		v.Nodo.Desde.Nodo != a || v.Nodo.Hasta.Nodo != b || !v.Nodo.FlechaFin || v.Nodo.FlechaIni {
		t.Fatalf("el conector es %+v", v.Nodo)
	}
	con := v.Nodo.ID
	antes, _ := escena.CajaMundo(d.presente, con)
	d.sel = []string{b}
	d.mover(0, 200)
	if luego, _ := escena.CajaMundo(d.presente, con); luego.H <= antes.H {
		t.Errorf("al mover la elipse el conector no la sigue: %v y %v", antes, luego)
	}

	d.sel = []string{a, b}
	d.agrupar()
	v, _ = d.unico()
	if v.Nodo == nil || v.Nodo.Tipo != escena.Grupo || v.Nodo.Nombre != "Grupo 1" && v.Nodo.Nombre != "Agrupar 1" || len(v.Nodo.Hijos) != 2 {
		t.Fatalf("el grupo es %+v", v.Nodo)
	}
	d.desagrupar()
	if got := d.seleccion(); !slices.Equal(got, []string{a, b}) {
		t.Errorf("desagrupar elige %v y no sus dos hijos", got)
	}

	d.diagrama("matriz")
	if len(d.presente.Capas) != 2 || d.capa != d.presente.Capas[1].ID || len(d.seleccion()) < 4 {
		t.Fatalf("el diagrama deja %d capas, la activa %q y %d elegidos", len(d.presente.Capas), d.capa, len(d.seleccion()))
	}
	if s := escena.Serializar(d.presente); !strings.Contains(s, "Elemento 4") {
		t.Errorf("el diagrama no lleva sus textos de ejemplo: %s", s)
	}
}

// TestLasCapas: se añaden y pasan a ser la activa, se dibuja en ella, y al quitarla la activa
// es otra; la última no se quita.
func TestLasCapas(t *testing.T) {
	d := sesionDePrueba(t)
	d.capaNueva()
	nueva := d.capa
	if nueva == "capa1" || d.presente.Capas[1].Nombre != "Capa 2" {
		t.Fatalf("la capa nueva es %q, %+v", nueva, d.presente.Capas[1])
	}
	d.dibujar("rect", pt(10, 10), pt(60, 60))
	if len(d.presente.CapaDe(nueva).Nodos) != 1 {
		t.Error("no se dibuja en la capa activa")
	}
	d.ordenarCapa(nueva, escena.Atras)
	if d.presente.Capas[0].ID != nueva {
		t.Error("no baja")
	}
	d.borrarCapa(nueva)
	if len(d.presente.Capas) != 1 || d.capa != "capa1" || len(d.seleccion()) != 0 {
		t.Errorf("quitarla deja %d capas, la activa %q y %v elegidos", len(d.presente.Capas), d.capa, d.seleccion())
	}
	pasos := len(d.pasado)
	d.borrarCapa("capa1")
	if len(d.presente.Capas) != 1 || len(d.pasado) != pasos {
		t.Error("se ha quitado la última capa")
	}
	// Deshacer hasta antes de crearla deja activa una que ya no está: se dibuja en la de arriba.
	d.capaNueva()
	d.deshacer()
	d.dibujar("rect", pt(10, 10), pt(60, 60))
	if d.nombres() != "Rectángulo 1" {
		t.Errorf("sin la capa activa no se dibuja: %q", d.nombres())
	}
}

// TestElTecladoDelDibujo: Intro coloca en el centro la herramienta armada, los corchetes
// recorren lo que se puede tocar, y Escape suelta por orden el gesto, la herramienta y la
// selección.
func TestElTecladoDelDibujo(t *testing.T) {
	d := sesionDePrueba(t)
	d.colocarEnCentro()
	if len(d.pasado) != 0 {
		t.Error("Intro con la flecha de seleccionar ha colocado algo")
	}
	for _, h := range []herramienta{"rect", herrTexto, herrFlecha} {
		d.herr = h
		d.colocarEnCentro()
	}
	if d.nombres() != "Rectángulo 1, Texto 1, Flecha 1" {
		t.Fatalf("Intro coloca %q", d.nombres())
	}
	if n := d.presente.Capas[0].Nodos[0]; n.X != 250 || n.Y != 155 {
		t.Errorf("el rectángulo está en %v, %v y no en el centro", n.X, n.Y)
	}
	actual := func() string {
		if v, ok := d.unico(); ok {
			return v.Nodo.Nombre
		}
		return ""
	}
	d.sel = nil
	pasos := []int{1, 1, 1, 1, -1}
	visto := make([]string, 0, len(pasos))
	for _, paso := range pasos {
		d.recorrer(paso)
		visto = append(visto, actual())
	}
	if got := strings.Join(visto, ", "); got != "Rectángulo 1, Texto 1, Flecha 1, Rectángulo 1, Flecha 1" {
		t.Errorf("los corchetes recorren %q", got)
	}
	d.sel = nil
	d.recorrer(-1)
	if actual() != "Flecha 1" {
		t.Errorf("hacia atrás desde ninguno va a %q", actual())
	}

	d.herr = "star"
	d.pulsar(pt(10, 10), "", 5, false)
	d.arrastrar(pt(90, 90), 5)
	if !d.soltarAlgo() || d.nombres() != "Rectángulo 1, Texto 1, Flecha 1" || d.herr != "star" {
		t.Error("el primer Escape no suelta solo el gesto")
	}
	d.soltar(pt(90, 90)) // el ratón se suelta después: ya no hay gesto
	if d.nombres() != "Rectángulo 1, Texto 1, Flecha 1" {
		t.Error("soltar tras Escape ha dibujado")
	}
	if !d.soltarAlgo() || d.herr != herrSeleccionar || len(d.seleccion()) != 1 {
		t.Error("el segundo no suelta solo la herramienta")
	}
	if !d.soltarAlgo() || len(d.seleccion()) != 0 {
		t.Error("el tercero no suelta la selección")
	}
	if d.soltarAlgo() {
		t.Error("sin nada que soltar, Escape es del diálogo")
	}
}
