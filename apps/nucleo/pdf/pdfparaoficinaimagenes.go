// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/pdfoficina"
)

// Las figuras que se llevan a Word o a PowerPoint: una foto, tal cual está en el PDF; un gráfico
// hecho con trazos, un sello o una foto recortada, pintados.

const (
	// pppDeFigura es a cuánto se pinta lo que no es una foto.
	pppDeFigura = 200.0
	// trozosSueltos son los de una página que se pintan uno a uno antes de pintarla entera.
	trozosSueltos = 2
	// pngGrande: por encima, se prueba si en JPEG ocupa la mitad.
	pngGrande         = 150 << 10
	calidadDeFigura   = 88
	maxLadoDeUnaImage = 1 << 14
)

// vistaDeOficina es la página pintada, con texto o sin él.
type vistaDeOficina struct {
	entera *image.RGBA
	trozos int // los que ya se han pintado sueltos
}

// figura es la imagen de una pieza.
func (o *lectorDeOficina) figura(z *piezaDePagina) []pdfoficina.Pieza {
	for _, op := range z.ops {
		o.usados[op] = true
	}
	caja := cajaComun(z.caja, o.l.ancho)
	if o.op.SinImagenes || o.op.Formato == pdfoficina.Plano || cajaVacia(caja) {
		return nil
	}
	p := pdfoficina.Pieza{Clase: pdfoficina.Figura, Caja: o.enHoja(caja), Alt: z.alt}
	columna := o.columnaDe(caja)
	p.Columna = [2]float64{aDosCifras(columna[0] - o.l.ancho[0]), aDosCifras(columna[1] - o.l.ancho[0])}
	if len(z.ops) == 1 && len(z.renglones) == 0 {
		p.Imagen = o.talCual(z.ops[0])
	}
	if p.Imagen == nil {
		p.Imagen = o.pintada(caja, len(z.renglones) > 0 || len(z.annots) > 0)
	}
	if p.Imagen == nil {
		return nil
	}
	return []pdfoficina.Pieza{p}
}

// soloDibujo es la imagen de lo que se ve en una hoja en la que no hay nada que leer, sin el papel de
// alrededor.
func (o *lectorDeOficina) soloDibujo() []pdfoficina.Pieza {
	if o.op.SinImagenes || o.op.Formato == pdfoficina.Plano {
		return nil
	}
	vista := o.paginaPintada(true)
	if vista == nil {
		return nil
	}
	tinta := image.Rectangle{}
	for y := vista.Rect.Min.Y; y < vista.Rect.Max.Y; y++ {
		for x := vista.Rect.Min.X; x < vista.Rect.Max.X; x++ {
			if c := vista.RGBAAt(x, y); min(c.R, c.G, c.B) < 250 {
				tinta = tinta.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	base, ok := matrizBase(o.l.pagina).inversa()
	if tinta.Empty() || !ok {
		return nil
	}
	escala := float64(vista.Bounds().Dx()) / o.l.pagina.Ancho
	x0, y0 := puntoEn(base, float64(tinta.Min.X)/escala, float64(tinta.Min.Y)/escala)
	x1, y1 := puntoEn(base, float64(tinta.Max.X)/escala, float64(tinta.Max.Y)/escala)
	caja := o.l.cajaEnSusEjes([4]float64{min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)})
	return o.figura(&piezaDePagina{tipo: etFigura, caja: caja, annots: make([]pdfRef, 1)})
}

// talCual es la del PDF sin tocar, si se ve entera y derecha y no hay nada encima.
func (o *lectorDeOficina) talCual(id string) *pdfoficina.Imagen {
	i := slices.IndexFunc(o.objetos, func(x ObjetoDePagina) bool { return x.ID == id })
	if i < 0 {
		return nil
	}
	im := o.objetos[i]
	e := im.esquinas
	derecha := func(a, b [2]float64) [2]float64 { // de una punta a otra, en los ejes de lectura
		x0, y0 := alRenglon(o.l.cx, o.l.sy, a[0], a[1])
		x1, y1 := alRenglon(o.l.cx, o.l.sy, b[0], b[1])
		return [2]float64{x1 - x0, y1 - y0}
	}
	ancho, alto := derecha(e[0], e[1]), derecha(e[1], e[2])
	entera := cajaDePuntos(e[:])
	switch {
	case im.st == nil || im.Tipo != "" || im.EsMascara || im.Torcida,
		ancho[0] <= 0 || math.Abs(ancho[1]) > 0.5, alto[1] <= 0 || math.Abs(alto[0]) > 0.5,
		superficie(im.Rect) < 0.98*superficie(entera),
		slices.ContainsFunc(o.objetos[i+1:], func(x ObjetoDePagina) bool {
			return superficie(cajaComun(x.Rect, im.Rect)) > 0.01*superficie(im.Rect)
		}):
		return nil
	}
	recursos, _ := o.d.resolver(o.l.pagina.dict["Resources"]).(pdfDict)
	href, ok := (&lienzo{d: o.d}).datosImagen(im.st, recursos)
	if !ok {
		return nil
	}
	tipo, b64, _ := strings.Cut(href, ";base64,")
	datos, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil
	}
	c, formato, err := image.DecodeConfig(bytes.NewReader(datos))
	if err != nil || c.Width < 1 || c.Height < 1 || max(c.Width, c.Height) > maxLadoDeUnaImage {
		return nil
	}
	out := &pdfoficina.Imagen{Datos: datos, Ancho: c.Width, Alto: c.Height}
	switch {
	case formato == "png" && tipo == "data:image/png":
		out.Tipo = "png"
	case formato == "jpeg" && c.ColorModel != nil:
		out.Tipo = "jpg"
	default:
		return nil
	}
	return out
}

// pintada es ese trozo de la página como se ve.
func (o *lectorDeOficina) pintada(caja [4]float64, conTexto bool) *pdfoficina.Imagen {
	p := o.l.pagina
	base := matrizBase(p)
	enPuntos := escalaQueCabe(p.Ancho, p.Alto, pppDeFigura/72)
	entera := image.Rect(0, 0, int(math.Ceil(p.Ancho*enPuntos)), int(math.Ceil(p.Alto*enPuntos)))
	escala := float64(entera.Dx()) / p.Ancho
	enPagina := o.l.enPagina(caja)
	x0, y0 := puntoEn(base, enPagina[0], enPagina[1])
	x1, y1 := puntoEn(base, enPagina[2], enPagina[3])
	r := image.Rect(int(math.Floor(min(x0, x1)*escala)), int(math.Floor(min(y0, y1)*escala)), int(math.Ceil(max(x0, x1)*escala)), int(math.Ceil(max(y0, y1)*escala))).Intersect(entera)
	if r.Empty() {
		return nil
	}
	vista := o.trozoPintado(conTexto, r)
	if vista == nil {
		return nil
	}
	// Los ejes de lectura pueden no ser los de la hoja como se ve: una apaisada en el papel.
	cx, cy := base[0]*o.l.cx+base[2]*o.l.sy, base[1]*o.l.cx+base[3]*o.l.sy
	vueltas := int(math.Round(math.Atan2(cy, cx)/(math.Pi/2)))%4 + 4
	return comoFichero(girada(vista, r, vueltas%4))
}

// girada copia ese trozo dándole esos cuartos de vuelta en contra de las agujas del reloj.
func girada(src *image.RGBA, r image.Rectangle, vueltas int) *image.RGBA {
	w, h := r.Dx(), r.Dy()
	if vueltas%2 == 1 {
		w, h = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	if vueltas == 0 {
		draw.Draw(out, out.Bounds(), src, r.Min, draw.Src)
		return out
	}
	for y := range h {
		for x := range w {
			sx, sy := r.Dx()-1-x, r.Dy()-1-y
			switch vueltas {
			case 1:
				sx, sy = r.Dx()-1-y, x
			case 3:
				sx, sy = y, r.Dy()-1-x
			}
			out.SetRGBA(x, y, src.RGBAAt(r.Min.X+sx, r.Min.Y+sy))
		}
	}
	return out
}

func comoFichero(img *image.RGBA) *pdfoficina.Imagen {
	datos, ok := bytesPNG(img)
	if !ok {
		return nil
	}
	out := &pdfoficina.Imagen{Datos: datos, Tipo: "png", Ancho: img.Rect.Dx(), Alto: img.Rect.Dy()}
	if len(datos) > pngGrande {
		var b bytes.Buffer
		if jpeg.Encode(&b, img, &jpeg.Options{Quality: calidadDeFigura}) == nil && b.Len() < len(datos)/2 {
			out.Datos, out.Tipo = b.Bytes(), "jpg"
		}
	}
	return out
}

func (o *lectorDeOficina) paginaPintada(conTexto bool) *image.RGBA {
	v := &o.vistas[0]
	if conTexto {
		v = &o.vistas[1]
	}
	if v.entera == nil {
		v.entera = o.pintar(conTexto, image.Rectangle{})
	}
	return v.entera
}

// trozoPintado es la página con esos píxeles pintados: solo ellos, si son los primeros que se piden,
// que cuesta la tercera parte; la página entera, y para todos, si ya van unos cuantos.
func (o *lectorDeOficina) trozoPintado(conTexto bool, r image.Rectangle) *image.RGBA {
	v := &o.vistas[0]
	if conTexto {
		v = &o.vistas[1]
	}
	if v.entera != nil || v.trozos == trozosSueltos {
		return o.paginaPintada(conTexto)
	}
	v.trozos++
	return o.pintar(conTexto, r)
}

func (o *lectorDeOficina) pintar(conTexto bool, trozo image.Rectangle) *image.RGBA {
	img, err := o.d.RenderizarPaginaRGBA(o.l.indice, OpcionesRender{Escala: pppDeFigura / 72, SinTexto: !conTexto, SinAnotaciones: !conTexto, trozo: trozo, fuentes: o.fuentes})
	if err != nil {
		return nil
	}
	return img
}

// --- El fondo -----------------------------------------------------------------------

// fondo es lo que se pinta y no va en ninguna pieza. Le hace falta a lo que pone cada cosa en su
// sitio; al texto seguido de Word, solo el de los márgenes, que va en la cabecera y en el pie.
func (o *lectorDeOficina) fondo() []pdfoficina.Pieza {
	todo := o.op.Formato == pdfoficina.PPTX || o.op.ComoLaHoja
	if !todo && !o.op.Formato.DeWord() || o.op.SinImagenes {
		return nil
	}
	var quedan, arriba, abajo []ObjetoDePagina
	papelDe := o.enLosMargenes()
	for _, x := range o.objetos {
		caja := cajaComun(o.l.cajaEnSusEjes(x.Rect), o.l.ancho)
		if o.usados[x.ID] || cajaVacia(caja) {
			continue
		}
		quedan = append(quedan, x)
		switch papelDe(caja) {
		case pdfoficina.Cabecera:
			arriba = append(arriba, x)
		case pdfoficina.Pie:
			abajo = append(abajo, x)
		}
	}
	if todo {
		return o.formasDeFondo(quedan, o.l.ancho, maxFormasDeFondo, "")
	}
	return slices.Concat(o.formasDeFondo(arriba, o.cajaDe(arriba), maxFormasDeMargen, pdfoficina.Cabecera),
		o.formasDeFondo(abajo, o.cajaDe(abajo), maxFormasDeMargen, pdfoficina.Pie))
}

// enLosMargenes dice de una caja si está en el margen de arriba o en el de abajo, sin llegar a nada
// de lo que se lee.
func (o *lectorDeOficina) enLosMargenes() func(caja [4]float64) pdfoficina.Papel {
	alto := margenDePagina * (o.l.ancho[3] - o.l.ancho[1])
	debajo, encima := o.l.ancho[1]+alto, o.l.ancho[3]-alto // donde empieza cada margen
	for _, z := range o.l.piezas {
		if z.tipo != etArtefacto {
			debajo, encima = min(debajo, z.caja[1]), max(encima, z.caja[3])
		}
	}
	return func(caja [4]float64) pdfoficina.Papel {
		switch {
		case caja[1] >= encima-1:
			return pdfoficina.Cabecera
		case caja[3] <= debajo+1:
			return pdfoficina.Pie
		}
		return ""
	}
}

func (o *lectorDeOficina) cajaDe(xs []ObjetoDePagina) [4]float64 {
	var out [4]float64
	for i, x := range xs {
		caja := cajaComun(o.l.cajaEnSusEjes(x.Rect), o.l.ancho)
		if i == 0 {
			out = caja
		}
		out = cajaQueJunta(out, caja)
	}
	return out
}

// formasDeFondo son esos objetos uno a uno o, si son muchos, la imagen de donde están.
func (o *lectorDeOficina) formasDeFondo(xs []ObjetoDePagina, caja [4]float64, uno int, papel pdfoficina.Papel) []pdfoficina.Pieza {
	if len(xs) > uno {
		if im := o.pintada(caja, false); im != nil {
			return []pdfoficina.Pieza{{Clase: pdfoficina.Figura, Papel: papel, Caja: o.enHoja(caja), Imagen: im}}
		}
	}
	var out []pdfoficina.Pieza
	for _, x := range xs {
		for _, p := range o.deFondo(x) {
			p.Papel = papel
			out = append(out, p)
		}
	}
	return out
}

func (o *lectorDeOficina) deFondo(x ObjetoDePagina) []pdfoficina.Pieza {
	var out []pdfoficina.Pieza
	for _, r := range o.rellenos {
		if r.id == x.ID {
			out = append(out, pdfoficina.Pieza{Clase: pdfoficina.Recuadro, Caja: o.enHoja(r.caja), Relleno: r.color})
		}
	}
	for _, r := range o.rayas {
		if r.id != x.ID {
			continue
		}
		medio := max(r.grosor, 0.25) / 2
		c := [4]float64{r.desde, r.fijo - medio, r.hasta, r.fijo + medio}
		if r.vertical {
			c = [4]float64{r.fijo - medio, r.desde, r.fijo + medio, r.hasta}
		}
		out = append(out, pdfoficina.Pieza{Clase: pdfoficina.Recuadro, Caja: o.enHoja(c), Relleno: r.color})
	}
	if len(out) > 0 {
		return out
	}
	caja := cajaComun(o.l.cajaEnSusEjes(x.Rect), o.l.ancho)
	im := o.talCual(x.ID)
	if im == nil {
		im = o.pintada(caja, false)
	}
	if im == nil {
		return nil
	}
	return []pdfoficina.Pieza{{Clase: pdfoficina.Figura, Caja: o.enHoja(caja), Imagen: im}}
}
