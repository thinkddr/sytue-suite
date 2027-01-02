// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"encoding/json"
	"image"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func capaLUT(t *testing.T, fichero, texto string) domain.Paso {
	t.Helper()
	tabla, vale := LeerLUT(fichero, []byte(texto))
	p := domain.Paso{Tipo: domain.PasoLUT, Tabla: tabla}
	if err := p.Valida(); !vale || err != nil {
		t.Fatalf("%s no se lee (%v)", fichero, err)
	}
	return p
}

func TestLosCubosDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	var casos []struct {
		Nombre, Texto string
		Muestra       []int
	}
	datos, err := os.ReadFile("testdata/luts.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) < 5 {
		t.Fatalf("solo hay %d casos", len(casos))
	}
	for _, c := range casos {
		if c.Muestra == nil {
			if _, vale := LeerLUT("mal.cube", []byte(c.Texto)); vale {
				t.Errorf("%s: vale", c.Nombre)
			}
			continue
		}
		colores := capaLUT(t, "Uno.CUBE", c.Texto).Colores()
		for i, toca := range c.Muestra {
			if sale := int(colores[211*i]); max(sale-toca, toca-sale) > 1 {
				t.Errorf("%s: el byte %d es %d y toca %d", c.Nombre, 211*i, sale, toca)
				break
			}
		}
	}
}

// TestLosDemasFormatos: escritos a mano según cada formato, y no por [EscribirLUT], que podría
// equivocarse en lo mismo que quien lee.
//
// VISTO EN ROJO (2026-12-28): con el .3dl sin darle la vuelta, y con los números del .look al
// revés de como van sus bytes.
func TestLosDemasFormatos(t *testing.T) {
	t.Parallel()
	// El rojo se va al azul, y el verde, a la mitad. Los ocho nudos, con el rojo primero.
	var csp, look, tresdl strings.Builder
	numero := map[float64]string{0: "00000000", 0.5: "0000003F", 1: "0000803f"}
	for i := range 8 {
		r, g := float64(i&1), float64(i>>1&1)/2
		csp.WriteString(strings.Join([]string{"0.0", numeroEn(g), numeroEn(r)}, " ") + "\n")
		look.WriteString(numero[0] + numero[g] + "\n      " + numero[r])
		// Y con el azul primero, en 12 bits.
		r, g = float64(i>>2&1), float64(i>>1&1)/2
		tresdl.WriteString(strings.Join([]string{"0", numeroEn(4096 * g), numeroEn(4095 * r)}, " ") + "\n")
	}
	enLook := func(lado string) string {
		return `<?xml version="1.0" ?><look><shaders><base></base></shaders><LUT><size>` + lado + `</size><data>"` + look.String() + `"</data></LUT></look>`
	}
	const recta = "2\n0.0 1.0\n0.0 1.0\n"
	enCSP := func(antes string) string {
		return "CSPLUTV100\n3D\n\nBEGIN METADATA\n1 2 3 lo que sea\nEND METADATA\n\n" + antes + recta + recta + "\n2 2 2\n" + csp.String()
	}
	recto := [4]int{0, 100, 128, 255}
	for _, c := range []struct {
		fichero, texto string
		quiero         [4]int // de 128, 200, 9
	}{
		{"flame.3dl", "# hola\n0 1023\n" + tresdl.String(), recto},
		{"lustre.3dl", "3DMESH\nMesh 1 12\n0 341 682 1023\n\n" + tresdl.String() + "\nLUT8\ngamma 1.0\n", recto},
		{"con curva.3dl", "0 0 0 1023\n" + tresdl.String(), [4]int{0, 45, 0, 255}},
		{"sin curva.3dl", tresdl.String(), recto},
		{"apagado.3dl", strings.ReplaceAll(tresdl.String(), "4095", "2600"), [4]int{0, 100, 81, 255}},
		{"uno.csp", enCSP(recta), recto},
		{"con curva.csp", enCSP("3\n0 0.5 1\n0 0.2 1\n"), [4]int{0, 100, 51, 255}},
		{"IRIDAS.look", enLook(`"2"`), recto},
	} {
		hay := colorEn(pintadaEn(t, lisa(4, 4, 128, 200, 9, 255), capaLUT(t, c.fichero, c.texto)), 1, 1)
		if !parecidos(hay, c.quiero, 8) {
			t.Errorf("%s: %v", c.fichero, hay)
		}
	}
	// Una curva por canal, y un cubo que no es igual por todos los lados.
	curvas := "CSPLUTV100\n1D\n" + strings.Repeat(recta, 3) + "3\n0 0 0\n0.2 0.5 0.5\n1 1 1\n"
	if hay := colorEn(pintadaEn(t, lisa(4, 4, 128, 128, 128, 255), capaLUT(t, "a.csp", curvas)), 1, 1); !parecidos(hay, [4]int{51, 128, 128, 255}, 2) {
		t.Errorf("curvas: %v", hay)
	}
	largo := "CSPLUTV100\n3D\n" + strings.Repeat(recta, 3) + "3 2 2\n" + strings.Repeat("0 0 0\n0.2 0 0\n1 0 0\n", 4)
	if hay := colorEn(pintadaEn(t, lisa(4, 4, 128, 128, 128, 255), capaLUT(t, "a.csp", largo)), 1, 1); !parecidos(hay, [4]int{51, 0, 0, 255}, 2) {
		t.Errorf("de tres por dos: %v", hay)
	}

	for fichero, texto := range map[string]string{
		"vacio.3dl":         "",
		"le falta uno.3dl":  strings.TrimSuffix(tresdl.String(), "0 2048 4095\n"),
		"dos curvas.3dl":    "0 1 2 3\n0 1 2 3\n" + tresdl.String(),
		"es un xml.3dl":     enLook("2"),
		"corto.csp":         "CSPLUTV100\n3D\n",
		"otra cosa.csp":     strings.Replace(enCSP(recta), "V100", "V200", 1),
		"al reves.csp":      enCSP("2\n1 0\n0 1\n"),
		"de un punto.csp":   enCSP("1\n0\n0\n"),
		"mal contada.csp":   enCSP("3\n0 1\n0 1\n"),
		"infinito.csp":      enCSP("2\n0 1\n0 inf\n"),
		"no cuadra.look":    enLook("3"),
		"sin lado.look":     enLook(""),
		"letras.look":       strings.Replace(enLook("2"), "0000803f", "0000803g", 1),
		"nan.look":          strings.Replace(enLook("2"), "0000803f", "0000C07F", 1),
		"no es un xml.look": "2",
	} {
		if _, vale := LeerLUT(fichero, []byte(texto)); vale {
			t.Errorf("%s: vale", fichero)
		}
	}
	if _, vale := LeerLUT("enorme.cube", make([]byte, MaxLUT+1)); vale {
		t.Error("cabe cualquier cosa")
	}
}

func numeroEn(v float64) string {
	b, _ := json.Marshal(v) //nolint:errchkjson // un número
	return string(b)
}

func TestLoQueSeExportaEsLoQueSeVe(t *testing.T) {
	t.Parallel()
	nuevas := lasNuevas(t)
	desenfoque := nuevas[domain.PasoDesenfoque]
	desenfoque.Nombre = "se queda fuera"
	recortada := domain.Paso{Tipo: domain.PasoInvertir, Recorta: true}
	aPincel := domain.Paso{Tipo: domain.PasoInvertir, Mascara: &domain.Mascara{Tipo: domain.MascaraPincel, Invertida: true}}
	deColor := []domain.Paso{
		{Tipo: domain.PasoExposicion, Params: numeros{"valor": 0.4}},
		{Tipo: domain.PasoSaturacion, Params: numeros{"valor": -0.4, "opacidad": 0.7}, Mascara: &domain.Mascara{
			Tipo: domain.MascaraLuces, Params: numeros{"min": 0.3, "max": 1, "suavidad": 0.5},
		}},
		{Tipo: domain.PasoGrupo, Mezcla: "normal", Params: numeros{"opacidad": 0.5}, Pasos: []domain.Paso{
			{Tipo: domain.PasoRelleno, Params: numeros{"r": 1, "g": 0.5, "b": 0}, Mezcla: "multiplicar"},
			{Tipo: domain.PasoContraste, Params: numeros{"valor": 0.3}},
		}},
		{Tipo: domain.PasoRelleno, Params: numeros{"r": 0, "g": 0.5, "b": 0.1}, Mascara: &domain.Mascara{
			Tipo: domain.MascaraCanal, Params: numeros{"canal": 2},
		}},
		recortada,
	}
	todas := slices.Clone(deColor)
	todas[2].Pasos = append(slices.Clone(deColor[2].Pasos), aPincel)
	todas = append(todas, desenfoque, recortada, domain.Paso{Tipo: domain.PasoInvertir, Oculto: true})
	m := fotoDePrueba(90, 60)
	quiero := pintadaEn(t, m, deColor...)
	for _, formato := range FormatosDeLUT {
		fichero, fuera := EscribirLUT(formato, "Mi \"receta\"\n1 2 3", domain.Receta{Version: 1, Pasos: todas})
		if len(fuera) != 3 || fuera[0].Mascara == nil || fuera[1].Nombre != desenfoque.Nombre || !fuera[2].EsCapa() {
			t.Errorf("%s: se quedan fuera %+v", formato, fuera)
		}
		if len(fichero) > MaxLUT/4 {
			t.Errorf("%s: pesa %d", formato, len(fichero))
		}
		iguales(t, formato, pintadaEn(t, m, capaLUT(t, "a."+formato, string(fichero))), quiero, 6)
	}
	fichero, _ := EscribirLUT("cube", "Tal cual", domain.RecetaVacia())
	if !bytes.HasPrefix(fichero, []byte("TITLE \"Tal cual\"\nLUT_3D_SIZE 33\n0.000000 0.000000 0.000000\n0.031373 0.000000 0.000000\n")) {
		t.Errorf("empieza por %.90q", fichero)
	}
}

// TestLasQueSoloMiranElColor: a dos píxeles del mismo color, estén donde estén, les hacen lo
// mismo. Se barajan los de una foto: si da igual hacerlo antes que después, la capa cabe en un
// LUT, y si no, no.
//
// VISTO EN ROJO (2026-12-28): sin `domain.PasoNormales` en esDeColor.
func TestLasQueSoloMiranElColor(t *testing.T) {
	t.Parallel()
	const w, h = 400, 150
	m := alAzar(w, h, 7)
	for o := range len(m.Pix) / 2 {
		if o%4 != 3 {
			m.Pix[o] = 100 + 100*uint8(o/(w*h)) + m.Pix[o]/16 //nolint:gosec // y dos partes tranquilas, una oscura y otra clara
		}
	}
	r := rand.New(rand.NewPCG(3, 3)) //nolint:gosec // una foto de prueba
	a := r.Perm(w * h)
	barajar := func(m *image.NRGBA) *image.NRGBA {
		c := image.NewNRGBA(m.Rect)
		for i, j := range a {
			copy(c.Pix[4*i:4*i+4], m.Pix[4*j:])
		}
		return c
	}
	cabe := func(p domain.Paso) bool {
		return bytes.Equal(pintadaEn(t, barajar(m), p).Pix, barajar(pintadaEn(t, m, p)).Pix)
	}
	otra := lasNuevas(t)
	otra["fórmula sin sitio"] = domain.Paso{Tipo: domain.PasoProcedural, Params: numeros{"p1": 1, "p2": 0, "p3": 0}, Texto: "r = 1 - g * p1"}
	otra["fórmula con sitio"] = domain.Paso{Tipo: domain.PasoProcedural, Params: numeros{"p1": 1, "p2": 0, "p3": 0}, Texto: "r = x"}
	otra["cuenta en CMYK"] = domain.Paso{Tipo: domain.PasoAplicar, Params: numeros{"encaje": 0, "espacio": domain.EspacioCMYK}, Texto: "k = 1 - c"}
	otra["cuenta que deja huecos"] = domain.Paso{Tipo: domain.PasoAplicar, Params: numeros{"encaje": 0, "espacio": domain.EspacioRGB}, Texto: "o = r"}
	otra["fórmula rota"] = domain.Paso{Tipo: domain.PasoProcedural, Params: numeros{"p1": 1, "p2": 0, "p3": 0}, Texto: "r ="}
	for nombre, k := range map[string]domain.Mascara{
		"luces":     {Tipo: domain.MascaraLuces, Params: numeros{"min": 0.5, "max": 1, "suavidad": 0.2}},
		"color":     {Tipo: domain.MascaraColor, Params: numeros{"tono": 20, "amplitud": 60, "suavidad": 0.3}},
		"canal":     {Tipo: domain.MascaraCanal, Params: numeros{"canal": 1}},
		"lineal":    {Tipo: domain.MascaraLineal, Params: numeros{"x0": 0, "y0": 0, "x1": 1, "y1": 0}},
		"suavizada": {Tipo: domain.MascaraCanal, Params: numeros{"canal": 1, "suavizado": 0.5}},
		"compuesta": {Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{{Tipo: domain.MascaraCanal, Params: numeros{"canal": 1}}}},
	} {
		otra["máscara "+nombre] = domain.Paso{Tipo: domain.PasoInvertir, Mascara: &k}
	}
	delete(otra, domain.PasoLUT) // la de estreno está sin tabla
	delete(otra, domain.PasoTexto)
	delete(otra, domain.PasoImagen) // y esta, sin foto
	if esDeColor(domain.Paso{Tipo: domain.PasoImagen, Foto: "a"}) || esDeColor(domain.Paso{Tipo: domain.PasoAplicar, Foto: "a"}) {
		t.Error("una capa con otra foto no cabe en un LUT")
	}
	// Las que cambian la foto de forma, de estreno la dejan como está.
	for tipo, o := range map[string]deformar.Orden{
		domain.PasoMalla:  {Que: "mover", Cuales: []int{0}, DX: 0.2, DY: 0.1},
		domain.PasoPlanos: {Que: "esquina", Cuales: []int{0}, X: 0.2, Y: 0.1},
	} {
		p, err := deformar.Aplicar(otra[tipo], o)
		if err != nil {
			t.Fatal(err)
		}
		otra[tipo] = p
	}
	anclas := otra[domain.PasoAnclas].Clonar()
	anclas.Puntos[len(anclas.Puntos)-2] += 0.2
	otra[domain.PasoAnclas] = anclas
	esfera := otra[domain.PasoEsfera].Clonar()
	esfera.Params["giro"] = 40
	otra[domain.PasoEsfera] = esfera
	vista := otra[domain.PasoProyeccion].Clonar()
	vista.Pasos = []domain.Paso{{Tipo: domain.PasoDesenfoque, Params: numeros{"radio": 0.02}}}
	otra[domain.PasoProyeccion] = vista
	delete(otra, domain.PasoTransparencia) // solo mira el color, pero un LUT no puede dejar huecos
	otra["ondas"] = domain.Paso{Tipo: domain.PasoFrecuencias, Params: numeros{"cantidad": 1}, Puntos: []float64{5, 3, 2}}
	otra["quitar ruido"] = domain.Paso{Tipo: domain.PasoRuido, Params: numeros{"valor": 1}}
	otra["quitar halos"] = domain.Paso{Tipo: domain.PasoHalos, Params: numeros{"cantidad": 1, "tono": 0, "amplitud": 180}}
	otra["retocada"] = retoque(domain.Paso{Tipo: domain.PasoClonar, Params: numeros{"dx": 0.3, "dy": 0.3}, Mascara: pincelada(0.1, 0.3, 0.3)})
	otra["media separación"] = domain.Paso{Tipo: domain.PasoSeparacion, Params: numeros{"metodo": 0, "radio": 0.02, "ver": 1}}
	for _, quieta := range []string{domain.PasoFrecuencias, domain.PasoRuido, domain.PasoHalos, domain.PasoRetoque, domain.PasoSeparacion} {
		delete(otra, quieta) // empiezan sin hacer nada
	}
	if esDeColor(otra["cuenta que deja huecos"]) {
		t.Error("un LUT no puede dejar huecos")
	}
	for nombre, p := range otra {
		if radio, hay := p.Params["radio"]; hay {
			p.Params["radio"] = max(radio, 0.02)
		}
		if hay := cabe(p); hay != esDeColor(p) && nombre != domain.PasoGrupo && nombre != "fórmula rota" && nombre != "cuenta que deja huecos" {
			t.Errorf("%s: cabe en un LUT, %v, y se dice que %v", nombre, hay, esDeColor(p))
		}
	}
}
