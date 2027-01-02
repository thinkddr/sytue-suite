// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Dónde está cada campo en el papel, para rellenarlo ahí mismo, como en Acrobat y en
// Foxit: pulsar la casilla del NIF y escribir en ella. CampoFormulario decía un solo
// sitio, y un campo puede estar en varios —el nombre que se repite en cada hoja, las tres
// opciones de un grupo— y cada uno con su letra, su color y su giro.
package pdf

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// SitioDeCampo es uno de los sitios de un campo en las páginas.
type SitioDeCampo struct {
	Pagina int        `json:"pagina"`
	Rect   [4]float64 `json:"rect"`
	// Orden es su turno con el tabulador en todo el documento.
	Orden int `json:"orden"`
	// Valor, en una casilla o un botón de opción, es el que marca ESTE sitio, y Marcado, si
	// ahora lo está.
	Valor   string `json:"valor,omitempty"`
	Marcado bool   `json:"marcado,omitempty"`
	// Opcion es el nombre de su opción, si Valor no es ese porque lo llevan varios.
	Opcion string `json:"opcion,omitempty"`
	// Marca es el dibujo de su marca: «uve», «circulo», «aspa», «rombo», «cuadrado» o
	// «estrella».
	Marca string `json:"marca,omitempty"`
	// Tamano es el de su letra en puntos; 0, el que quepa.
	Tamano float64 `json:"tamano,omitempty"`
	// Fuente y estilo de la letra pedida por /DA (o /DR), para rellenar en la página con la
	// letra del campo.
	Fuente    string `json:"fuente,omitempty"`
	Negrita   bool   `json:"negrita,omitempty"`
	Cursiva   bool   `json:"cursiva,omitempty"`
	Remate    bool   `json:"remate,omitempty"`
	AnchoFijo bool   `json:"ancho_fijo,omitempty"`
	// Color, el de la letra, Fondo y Borde van como «#rrggbb»; sin Fondo, el del papel.
	Color string `json:"color,omitempty"`
	Fondo string `json:"fondo,omitempty"`
	Borde string `json:"borde,omitempty"`
	// Rotulo es el texto de un botón, si enseña un texto, y Accion, lo que hace al pulsarlo.
	Rotulo *string        `json:"rotulo,omitempty"`
	Accion *AccionDeBoton `json:"accion,omitempty"`
	// Imagen es dónde va la de un campo de imagen, un botón con la acción "imagen".
	Imagen *HuecoDeImagen `json:"imagen,omitempty"`
	// Giro son los grados que está girado respecto a la página, contra el reloj.
	Giro int `json:"giro,omitempty"`

	widget int // su objeto
}

// marcasDeCasilla son los nombres de los símbolos de /MK /CA.
var marcasDeCasilla = map[byte]string{
	simboloUve: "uve", simboloCirculo: "circulo", simboloAspa: "aspa",
	simboloRombo: "rombo", simboloCuadrado: "cuadrado", simboloEstrella: "estrella",
}

// lugarDeWidget es dónde y cuándo se llega a un widget.
type lugarDeWidget struct{ pagina, orden int }

// lugaresDeWidgets lleva el número de objeto de cada widget a su página y a su turno con el
// tabulador: el de /Tabs, por filas o por columnas, y si no lo dice, el de /Annots.
func (d *PDFDoc) lugaresDeWidgets() map[int][]lugarDeWidget {
	out := map[int][]lugarDeWidget{}
	l := &lienzo{d: d}
	orden := 0
	for i := range d.NumPaginas() {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		anots, _ := d.resolver(p.dict["Annots"]).(pdfArray)
		var widgets []widgetEnPagina
		for _, a := range anots {
			num := numDeRef(a)
			if num < 0 || slices.ContainsFunc(widgets, func(w widgetEnPagina) bool { return w.num == num }) {
				continue
			}
			ad, _ := d.resolver(a).(pdfDict)
			rect, _ := l.rectangulo(ad["Rect"])
			widgets = append(widgets, widgetEnPagina{num: num, rect: rect})
		}
		switch tabs, _ := d.resolver(p.dict["Tabs"]).(pdfName); tabs {
		case "R":
			widgets = porBandas(widgets, enFilas)
		case "C":
			widgets = porBandas(widgets, enColumnas)
		}
		for _, w := range widgets {
			out[w.num] = append(out[w.num], lugarDeWidget{pagina: i, orden: orden})
			orden++
		}
	}
	return out
}

type widgetEnPagina struct {
	num  int
	rect [4]float64
}

func enFilas(r [4]float64) (de, a, turno float64)    { return -r[3], -r[1], r[0] }
func enColumnas(r [4]float64) (de, a, turno float64) { return r[0], r[2], -r[3] }

// porBandas ordena por filas o por columnas: la primera banda es la del que empieza antes, y
// entran en ella los que tienen ahí su centro. `en` da el tramo que ocupa cada uno a través
// de las bandas y su turno dentro de la suya.
func porBandas(ws []widgetEnPagina, en func([4]float64) (de, a, turno float64)) []widgetEnPagina {
	quedan := slices.Clone(ws)
	slices.SortStableFunc(quedan, func(a, b widgetEnPagina) int {
		x, _, _ := en(a.rect)
		y, _, _ := en(b.rect)
		return cmp.Compare(x, y)
	})
	out := make([]widgetEnPagina, 0, len(ws))
	for len(quedan) > 0 {
		de, a, _ := en(quedan[0].rect)
		banda, resto := quedan[:1:1], []widgetEnPagina(nil)
		for _, w := range quedan[1:] {
			if d, h, _ := en(w.rect); (d+h)/2 > de && (d+h)/2 < a {
				banda = append(banda, w)
			} else {
				resto = append(resto, w)
			}
		}
		slices.SortStableFunc(banda, func(a, b widgetEnPagina) int {
			_, _, x := en(a.rect)
			_, _, y := en(b.rect)
			return cmp.Compare(x, y)
		})
		out, quedan = append(out, banda...), resto
	}
	return out
}

// raicesDeCampos son los campos de los que cuelga el formulario: los de /Fields, o el padre
// del que cuelgan si la lista nombra al hijo, y los que solo están en una página. Quien junta
// páginas de varios documentos se deja a veces la lista sin poner al día, y PDFium los
// rellena igual. En un documento firmado, solo los de la lista: rellenar uno que no está en
// ella no es un relleno para quien compruebe la firma.
func (d *PDFDoc) raicesDeCampos() pdfArray {
	forma := d.formulario()
	if forma == nil {
		return nil
	}
	var out pdfArray
	vistos := map[int]bool{}
	anadir := func(o pdfObj) {
		raiz := d.raizDeCampo(o)
		if num := numDeRef(raiz); num <= 0 || !vistos[num] {
			d.anotarRama(raiz, vistos, 0)
			out = append(out, raiz)
		}
	}
	campos, _ := d.resolver(forma["Fields"]).(pdfArray)
	for _, c := range campos {
		anadir(c)
	}
	if d.conservaFirmas() {
		return out
	}
	for i := range d.NumPaginas() {
		p, err := d.Pagina(i)
		if err != nil {
			continue
		}
		anots, _ := d.resolver(p.dict["Annots"]).(pdfArray)
		for _, a := range anots {
			ad, _ := d.resolver(a).(pdfDict)
			if sub, _ := d.resolver(ad["Subtype"]).(pdfName); sub == "Widget" && numDeRef(a) > 0 && !vistos[numDeRef(a)] {
				anadir(a)
			}
		}
	}
	return out
}

// raizDeCampo sube desde un campo hasta el primero de su rama. Un padre que no lo tiene entre
// sus /Kids lo quitó: no se sube a él.
func (d *PDFDoc) raizDeCampo(o pdfObj) pdfObj {
	for range maxProfundidadCampos {
		dict, _ := d.resolver(o).(pdfDict)
		padre, ok := dict["Parent"].(pdfRef)
		if !ok || !d.esHijoDe(o, padre) {
			break
		}
		o = padre
	}
	return o
}

// anotarRama apunta los objetos de una rama del formulario.
func (d *PDFDoc) anotarRama(o pdfObj, vistos map[int]bool, prof int) {
	num := numDeRef(o)
	if prof > maxProfundidadCampos || vistos[num] {
		return
	}
	vistos[num] = num > 0
	dict, _ := d.resolver(o).(pdfDict)
	hijos, _ := d.resolver(dict["Kids"]).(pdfArray)
	for _, h := range hijos {
		d.anotarRama(h, vistos, prof+1)
	}
}

// esHijoDe dice si ese campo está entre los /Kids del que nombra como padre.
func (d *PDFDoc) esHijoDe(o pdfObj, padre pdfRef) bool {
	pd, _ := d.resolver(padre).(pdfDict)
	hijos, _ := d.resolver(pd["Kids"]).(pdfArray)
	return slices.ContainsFunc(hijos, func(h pdfObj) bool { return numDeRef(h) == numDeRef(o) })
}

// sitiosDeCampo son los sitios de un campo: él mismo o sus /Kids. Los ocultos van aparte, y los
// que no están en ninguna página o no ocupan nada no se pueden pulsar.
func (d *PDFDoc) sitiosDeCampo(c CampoFormulario, ref pdfObj, dict, efectivo pdfDict, lugares map[int][]lugarDeWidget) (out, ocultos []SitioDeCampo) {
	hijos := d.widgetsDeCampo(dict)
	if len(hijos) == 0 {
		hijos = pdfArray{ref}
	}
	l := &lienzo{d: d}
	for i, h := range hijos {
		en := lugares[numDeRef(h)]
		w, _ := d.resolver(h).(pdfDict)
		f, _ := comoEntero(d.resolver(w["F"]))
		oculto := f&marcaOculta != 0
		if oculto {
			w = copiaLlana(w)
			w["F"] = f &^ marcaOculta // como quedaría al enseñarlo
		}
		rect, ok := l.rectangulo(w["Rect"])
		if len(en) == 0 || !ok || rect[2]-rect[0] < 1 || rect[3]-rect[1] < 1 || l.anotacionOculta(w) {
			continue
		}
		mk, _ := d.resolver(w["MK"]).(pdfDict)
		giro, _ := comoInt(d.resolver(mk["R"]))
		da, _ := d.resolver(w["DA"]).(pdfString)
		if len(da) == 0 {
			da, _ = d.resolver(efectivo["DA"]).(pdfString)
		}
		if len(da) == 0 {
			da, _ = d.resolver(d.formulario()["DA"]).(pdfString)
		}
		tam, color := interpretarDA(string(da))
		s := SitioDeCampo{
			Rect: rect, Tamano: math.Max(0, tam), Giro: ((giro%360 + 360) % 360) / 90 * 90,
			widget: numDeRef(h),
		}
		if f := l.fuenteParecidaDelDA(string(da), w, efectivo); f != nil {
			s.Fuente = sinPrefijo(f.nombreBase)
			s.Negrita, s.Cursiva, s.Remate, s.AnchoFijo = f.negrita, f.italica, f.conRemate, f.deAnchoFijo
		}
		if color != [3]float64{} {
			s.Color = colorHex(color)
		}
		if fondo, hay := rgbDeMK(d.resolver(mk["BG"])); hay {
			s.Fondo = colorHex(fondo)
		}
		if borde, hay := rgbDeMK(d.resolver(mk["BC"])); hay {
			s.Borde = colorHex(borde)
		}
		if c.Tipo == CampoCasilla || c.Tipo == CampoOpcion {
			d.marcaDeSitio(&s, c, i, w)
			s.Marca = marcasDeCasilla[simboloDeCasilla(d.resolver(mk["CA"]), c.Tipo == CampoOpcion)]
		}
		for _, lugar := range en {
			if s.Pagina, s.Orden = lugar.pagina, lugar.orden; oculto {
				ocultos = append(ocultos, s)
			} else {
				out = append(out, s)
			}
		}
	}
	return out, ocultos
}

// marcaDeSitio dice qué vale el sitio i de una casilla o una pregunta al marcarlo, y si lo está.
func (d *PDFDoc) marcaDeSitio(s *SitioDeCampo, c CampoFormulario, i int, w pdfDict) {
	s.Valor = d.estadoActivado(w)
	as, _ := d.resolver(w["AS"]).(pdfName)
	s.Marcado = string(as) == s.Valor
	if i >= len(c.optCrudo) {
		return
	}
	// Dos opciones que valen lo mismo no se distinguen por lo que valen, sino por su estado.
	if slices.Contains(slices.Delete(slices.Clone(c.optCrudo), i, i+1), c.optCrudo[i]) {
		s.Opcion = c.optCrudo[i]
	} else {
		s.Valor = c.optCrudo[i]
	}
}

func colorHex(c [3]float64) string {
	b := func(v float64) int { return int(math.Round(acotar01(v) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x", b(c[0]), b(c[1]), b(c[2]))
}

// FormularioCalculado es cómo queda el formulario con unos valores sin guardar todavía.
type FormularioCalculado struct {
	// Valores son los de los campos calculados: los totales.
	Valores map[string]string `json:"valores"`
	// Visibles es lo que enseña un campo cuando no es su valor tal cual: «1.234,50 €».
	Visibles map[string]string `json:"visibles"`
}

// CalcularFormulario pone al día los totales con unos valores que aún no se han guardado,
// para enseñarlos mientras se escribe. No cambia el documento.
func (d *PDFDoc) CalcularFormulario(valores map[string]string) (FormularioCalculado, error) {
	campos := d.CamposDelFormulario()
	if err := comprobarValores(campos, valores); err != nil {
		return FormularioCalculado{}, err
	}
	out := FormularioCalculado{Valores: map[string]string{}, Visibles: map[string]string{}}
	todos := d.conCalculados(campos, valores)
	for _, c := range campos {
		valor, cambia := todos[c.Nombre]
		if !cambia {
			valor = c.Valor
		}
		if c.Calculado {
			out.Valores[c.Nombre] = valor
		}
		if visto := c.formatoVisible(valor); visto != valor && (cambia || c.Calculado) {
			out.Visibles[c.Nombre] = visto
		}
	}
	return out, nil
}
