// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

// Los vectores de testdata/vectores.json los escribió el paquete de la web
// (`@sytue/escena`): lo que sale de aquí tiene que ser lo mismo, letra a letra, porque el
// dibujo se guarda en uno y se edita en el otro.
type vectores struct {
	Base, Vista string
	Lecturas    []struct{ Entrada, Motivo, Salida, SVG, SVGBloque, PDF string }
	Ops         []struct {
		Op     string
		Args   []json.RawMessage
		Salida string
	}
	Golpes [][4]any
	Cajas  []struct {
		ID         string
		X, Y, W, H float64
	}
	Marcos []struct {
		R   Rect
		IDs []string
	}
	Trazos    []struct{ Entrada, Salida []float64 }
	Diagramas []struct {
		Tipo   string
		Textos []string
		Salida string
	}
}

func leerVectores(t *testing.T) vectores {
	t.Helper()
	b, err := os.ReadFile("testdata/vectores.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectores
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func leerBien(t *testing.T, s string) *Escena {
	t.Helper()
	e, err := Leer(s)
	if err != nil {
		t.Fatalf("%v en %.200s", err, s)
	}
	return e
}

// igual compara dos textos largos y enseña solo dónde se separan.
func igual(t *testing.T, que, sale, quiere string) {
	t.Helper()
	if sale == quiere {
		return
	}
	i := 0
	for i < len(sale) && i < len(quiere) && sale[i] == quiere[i] {
		i++
	}
	trozo := func(s string) string { return s[max(0, min(i-60, len(s))):min(len(s), i+80)] }
	t.Errorf("%s: distinto en %d\n sale   …%s…\n quiere …%s…", que, i, trozo(sale), trozo(quiere))
}

func TestLeerYEscribirComoLaWeb(t *testing.T) {
	motivos := map[string]error{"json": ErrJSON, "forma": ErrForma, "version-futura": ErrVersionFutura}
	for _, l := range leerVectores(t).Lecturas {
		e, err := Leer(l.Entrada)
		if l.Motivo != "" {
			if !errors.Is(err, motivos[l.Motivo]) {
				t.Errorf("%q: err = %v, la web dice %s", l.Entrada, err, l.Motivo)
			}
			continue
		}
		if err != nil {
			t.Errorf("%.80q: %v", l.Entrada, err)
			continue
		}
		igual(t, "serializar", Serializar(e), l.Salida)
		igual(t, "svg", SVG(e, Opciones{}), l.SVG)
		igual(t, "svg del bloque", SVG(e, Opciones{Responsivo: true, Etiqueta: "Dibujo", Marcas: true}), l.SVGBloque)
		pdf := make([]rune, 0, len(l.PDF)) // el vector va en latin1
		for _, b := range PDF(e) {
			pdf = append(pdf, rune(b))
		}
		igual(t, "pdf", string(pdf), l.PDF)
		// Y lo ya canónico no cambia al volver a pasar.
		igual(t, "idempotente", Serializar(leerBien(t, l.Salida)), l.Salida)
	}
}

func TestLasOperacionesDanLoMismoQueLaWeb(t *testing.T) {
	v := leerVectores(t)
	base := leerBien(t, v.Base)
	for i, o := range v.Ops {
		s := func(k int) (s string) { _ = json.Unmarshal(o.Args[k], &s); return s }
		ids := func(k int) (s []string) { _ = json.Unmarshal(o.Args[k], &s); return s }
		n := func(k int) (f float64) { _ = json.Unmarshal(o.Args[k], &f); return f }
		b := func(k int) (b bool) { _ = json.Unmarshal(o.Args[k], &b); return b }
		var e *Escena
		switch o.Op {
		case "mover":
			e = Mover(base, n(1), n(2), ids(0)...)
		case "eliminar":
			e = Eliminar(base, ids(0)...)
		case "redimensionar":
			var r Rect
			_ = json.Unmarshal(o.Args[1], &r)
			e = Redimensionar(base, s(0), r)
		case "ordenar":
			e = Ordenar(base, OrdenZ(s(0)), ids(1)...)
		case "ordenarCapa":
			e = OrdenarCapa(base, s(1), OrdenZ(s(0)))
		case "alinear":
			e = Alinear(base, Borde(s(0)), b(1), ids(2)...)
		case "distribuir":
			e = Distribuir(base, b(0), ids(1)...)
		case "agrupar":
			e = Agrupar(base, s(0), ids(1)...)
		case "desagrupar":
			e = Desagrupar(base, s(0))
		case "agregarCapa":
			e = AgregarCapa(base, s(0), s(1))
		case "eliminarCapa":
			e = EliminarCapa(base, s(0))
		default:
			t.Fatalf("operación %q sin port", o.Op)
		}
		igual(t, o.Op+" "+string(o.Args[0]), Serializar(e), o.Salida)
		// La de partida no se toca, y sin cambios se devuelve la misma.
		if sale := Serializar(base); sale != v.Base {
			t.Fatalf("la operación %d (%s) cambió la escena de partida", i, o.Op)
		}
		if o.Salida == v.Base && e != base && o.Op != "redimensionar" {
			t.Errorf("%s %s no cambia nada y devuelve otra escena: abriría un paso de deshacer", o.Op, o.Args)
		}
	}
}

func TestElPunteroAlcanzaLoMismoQueEnLaWeb(t *testing.T) {
	v := leerVectores(t)
	vista := leerBien(t, v.Vista)
	for _, g := range v.Golpes {
		p := Punto{g[0].(float64), g[1].(float64)} //nolint:forcetypeassert // vector nuestro
		id, capa := "", ""
		if n, c := Golpear(vista, p, 5); n != nil {
			id, capa = n.ID, c.ID
		}
		if id != g[2] || capa != g[3] {
			t.Errorf("en %v: %q de %q, la web %v de %v", p, id, capa, g[2], g[3])
		}
	}
	for _, m := range v.Marcos {
		if ids := EnRect(vista, m.R); !slices.Equal(ids, m.IDs) {
			t.Errorf("marco %v: %v, la web %v", m.R, ids, m.IDs)
		}
	}
	base := leerBien(t, v.Base)
	for _, c := range v.Cajas {
		r, ok := CajaMundo(base, c.ID)
		if d := math.Abs(r.X-c.X) + math.Abs(r.Y-c.Y) + math.Abs(r.W-c.W) + math.Abs(r.H-c.H); !ok || d > 1e-6 {
			t.Errorf("caja de %s: %v, la web %v", c.ID, r, c)
		}
	}
	for i, x := range v.Trazos {
		if s := Limpiar(x.Entrada); !slices.Equal(s, x.Salida) && len(s)+len(x.Salida) > 0 {
			t.Errorf("trazo %d: %v, la web %v", i, s, x.Salida)
		}
	}
}

func TestLosDiagramasSonLosDeLaWeb(t *testing.T) {
	for _, d := range leerVectores(t).Diagramas {
		nodos, alto := diagrama(d.Tipo, d.Textos)
		e := Vacia(anchoDiagrama, alto, "Capa 1")
		e.Capas[0].Nodos = nodos
		igual(t, d.Tipo, Serializar(e), d.Salida)

		// Añadido a otro dibujo: capa nueva encima, ids nuevos y los conectores tras ellos.
		otro := Agregar(Vacia(100, 1000, "Mía"), "capa1", &Nodo{ID: "n1", Tipo: Forma, Forma: "rect", W: 10, H: 10})
		con, ids := AgregarDiagrama(otro, d.Tipo, d.Textos, "Diagrama")
		if len(otro.Capas) != 1 || len(con.Capas) != 2 || con.Ancho != anchoDiagrama || con.Alto != 1000 || len(ids) != len(nodos) {
			t.Fatalf("%s: %d capas, %v×%v, %d ids", d.Tipo, len(con.Capas), con.Ancho, con.Alto, len(ids))
		}
		for _, n := range leerBien(t, Serializar(con)).Capas[1].Nodos {
			if n.Tipo == Conector && (n.Desde.Nodo == "" || n.Hasta.Nodo == "" || n.Desde.Nodo == "n1") {
				t.Errorf("%s: el conector %q quedó suelto o anclado al nodo que ya había", d.Tipo, n.Nombre)
			}
		}
	}
}

func TestLasPartesLlevanElTextoEnContornos(t *testing.T) {
	e := Vacia(200, 100, "Capa")
	e = Agregar(e, "capa1", &Nodo{ID: "a", Tipo: Forma, Forma: "rect", W: 100, H: 40, Texto: "Año"})
	e = Agregar(e, "capa1", &Nodo{ID: "i", Tipo: Imagen, Href: "/x.png", X: 5, Y: 6, W: 10, H: 10})
	e = Agregar(e, "capa1", &Nodo{ID: "b", Tipo: Texto, X: 10, Y: 50, W: 100, H: 20, Texto: "ok 😀"})
	partes := Partes(e, "#123456")
	if len(partes) != 4 {
		t.Fatalf("%d partes, quería rectángulo, su texto, imagen y renglón con emoji", len(partes))
	}
	if s := partes[0].SVG + partes[1].SVG; strings.Contains(s, "<text") || strings.Contains(s, "currentColor") || strings.Count(s, "<path") != 1 || !strings.Contains(s, `fill="#123456"/>`) {
		t.Errorf("el rótulo no salió en contornos con la tinta: %s", s)
	}
	if c := partes[1].Caja; c.X < 0 || c.X+c.W > 100 || c.Y < 0 || c.Y+c.H > 40 || c.W < 10 {
		t.Errorf("la caja del rótulo es %+v", c)
	}
	partes = partes[1:]
	if partes[1].Imagen != "/x.png" || partes[1].M.Aplicar(Punto{}) != (Punto{5, 6}) {
		t.Errorf("imagen: %+v", partes[1])
	}
	if partes[2].Linea != "ok 😀" || partes[2].Y != TamTextoDefecto || partes[2].Color != "#123456" {
		t.Errorf("renglón: %+v", partes[2])
	}
}
