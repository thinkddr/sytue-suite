package pdf

import (
	"image"
	"math"
	"math/rand"
	"strings"
	"testing"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

// glifoFueraDe solo puede saltarse lo que `rellenarRegla` iba a descartar: si
// dice «fuera», la caja del contorno aplanado tiene que salir vacía. Se prueba
// con glifos de curvas de segundo grado (TrueType) y de tercero (CFF), giros,
// sesgos, simetrías, tamaños de un píxel a millones y glifos pegados al borde
// del área, que es donde un margen corto se equivocaría.
func TestGlifoFueraDeNoDescartaLoQueSePinta(t *testing.T) {
	caras := []*sfnt.Font{pdffuente.Pila(false, false)[1].SFNT(), pdffuente.Mono(false, false), pdffuente.Sans(false, false)}
	al := rand.New(rand.NewSource(7))
	fuera, dentro, rozando := 0, 0, 0
	for i := range 6000 {
		cara := caras[i%len(caras)]
		upem := float64(cara.UnitsPerEm())
		gid := sfnt.GlyphIndex(1 + al.Intn(min(cara.NumGlyphs()-1, 400)))
		r := &rasterizador{escala: 0.5 + al.Float64()*2.5, pagina: image.Rect(0, 0, 400, 300)}
		x0, y0 := al.Intn(400), al.Intn(300)
		area := image.Rect(x0, y0, x0+1+al.Intn(120), y0+1+al.Intn(120)).Intersect(r.pagina)
		rc := &recorteRaster{rect: area}

		ang := al.Float64() * 2 * math.Pi
		esc := math.Pow(10, al.Float64()*2-1) // de 0,1 a 10 puntos por unidad
		switch i % 50 {
		case 0:
			esc = 1e6 // contra el tope de acotarCoordenada
		case 25:
			esc = 1e30 // más allá de lo que cabe en un int: tapa la página entera
		}
		sx, sy := esc, esc*(0.3+al.Float64())
		if al.Intn(4) == 0 {
			sy = -sy
		}
		sesgo := (al.Float64() - 0.5) * esc
		dx, dy, tamano := al.Float64()*0.5, al.Float64()*0.5, 1+al.Float64()*30
		// El origen del glifo, en el área o a menos de un glifo y medio de ella:
		// unos caen dentro, otros fuera y muchos, a caballo del borde.
		g := min(tamano*esc*r.escala, 1000)
		px := float64(area.Min.X) + al.Float64()*float64(area.Dx()) + (al.Float64()-0.5)*3*g
		py := float64(area.Min.Y) + al.Float64()*float64(area.Dy()) + (al.Float64()-0.5)*3*g
		c, s := math.Cos(ang), math.Sin(ang)
		trm := matriz{sx * c, sx * s, -sy*s + sesgo, sy * c, px / r.escala, py / r.escala}

		cg := r.cajaDeGlifo(cara, gid, upem)
		salta := r.glifoFueraDe(area, cg, trm, dx, dy, tamano, upem)
		caja := r.caja(r.contorno(cara, gid, upem, trm, dx, dy, tamano), rc)
		switch {
		case salta && !caja.Empty():
			t.Fatalf("caso %d: se salta el glifo %d y pinta en %v (área %v)", i, gid, caja, area)
		case salta:
			fuera++
		case caja.Empty():
			rozando++ // fuera por poco: se pinta como antes, sin efecto
		default:
			dentro++
		}
	}
	// Que la prueba no pase por no saltar nunca, ni por no pintar nunca.
	if fuera < 1000 || dentro < 1000 {
		t.Fatalf("reparto pobre: %d fuera, %d dentro, %d rozando", fuera, dentro, rozando)
	}
	t.Logf("%d fuera, %d dentro, %d rozando", fuera, dentro, rozando)
}

// La caja guardada de un glifo cubre todo su contorno aplanado: con las
// esquinas de las curvas de tercer grado, que son las de las CFF, y las de
// segundo, que son las de las TrueType.
func TestCajaDeGlifoCubreElContorno(t *testing.T) {
	for _, cara := range []*sfnt.Font{pdffuente.Pila(false, false)[1].SFNT(), pdffuente.Mono(false, false), pdffuente.Sans(false, false)} {
		upem := float64(cara.UnitsPerEm())
		r := &rasterizador{escala: 1}
		for gid := sfnt.GlyphIndex(1); int(gid) < min(cara.NumGlyphs(), 600); gid++ {
			c := r.cajaDeGlifo(cara, gid, upem)
			if c.ilegible || c.vacio {
				continue
			}
			// Con tamano = upem cada unidad de la tipografía es un píxel, y la y
			// va al revés.
			x0, x1 := float32(c.x0/64)-0.01, float32(c.x1/64)+0.01
			y0, y1 := -float32(c.y1/64)-0.01, -float32(c.y0/64)+0.01
			for _, sub := range r.contorno(cara, gid, upem, identidad, 0, 0, upem) {
				for _, p := range sub {
					if p.x < x0 || p.x > x1 || p.y < y0 || p.y > y1 {
						t.Fatalf("glifo %d: el punto %v cae fuera de su caja [%v,%v]×[%v,%v]", gid, p, x0, x1, y0, y1)
					}
				}
			}
		}
	}
}

// Cada punto de cada segmento cuenta, también el final de una curva: en una
// esquina picuda es el extremo y nada más llega hasta él.
func TestCajaDeSegmentosCuentaCadaPunto(t *testing.T) {
	p := fixed.P
	segs := []sfnt.Segment{
		{Op: sfnt.SegmentOpMoveTo, Args: [3]fixed.Point26_6{p(0, 0)}},
		{Op: sfnt.SegmentOpLineTo, Args: [3]fixed.Point26_6{p(1, 5)}},
		{Op: sfnt.SegmentOpQuadTo, Args: [3]fixed.Point26_6{p(2, 2), p(-3, 1)}},
		{Op: sfnt.SegmentOpCubeTo, Args: [3]fixed.Point26_6{p(1, 1), p(2, -2), p(9, -4)}},
	}
	x0, y0, x1, y1 := cajaDeSegmentos(segs)
	if x0 != -3*64 || y0 != -4*64 || x1 != 9*64 || y1 != 5*64 {
		t.Fatalf("caja [%v,%v]×[%v,%v], quiero [-192,576]×[-256,320]", x0, x1, y0, y1)
	}
}

// Un párrafo largo recortado a una caja pequeña (la apariencia de un campo de
// texto) no cuesta por cada letra que no se ve: lo que reserva pintarlo no
// crece con el texto de fuera.
func TestTextoFueraDelRecorteNoSeAplana(t *testing.T) {
	recursos := `/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >>`
	reservas := func(lineas int) float64 {
		var b strings.Builder
		b.WriteString("q 10 80 80 15 re W n BT /F1 12 Tf 14 TL 12 84 Td\n")
		for range lineas {
			b.WriteString("(Lorem ipsum dolor sit amet, consetetur sadipscing elitr) '\n")
		}
		b.WriteString("ET Q")
		d, err := LeerPDF(pdfConContenido(t, b.String(), recursos))
		if err != nil {
			t.Fatal(err)
		}
		return testing.AllocsPerRun(3, func() {
			if _, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1}); err != nil {
				t.Fatal(err)
			}
		})
	}
	poco, mucho := reservas(2), reservas(400)
	// 398 líneas más son 21.000 glifos; aplanados serían decenas de miles de
	// reservas. Lo que queda es lo de cada cadena (sus glifos y su avance).
	if extra := mucho - poco; extra > 20*398 {
		t.Fatalf("400 líneas reservan %.0f veces más que 2: el texto de fuera se aplana", extra)
	}
}

// En PNG no se monta el `<text>` del SVG: nadie lo lee.
func TestEmitirTextoNoMontaSVGSiSoloSePinta(t *testing.T) {
	l := &lienzo{d: &PDFDoc{}, soloRaster: true, r: &rasterizador{}}
	e := ejecucion{l: l, tm: identidad, estado: estadoG{tamano: 12, escalaH: 1, ctm: identidad, relleno: "#000000"}}
	f := &fuentePDF{familia: "Helvetica"}
	glifos := []glifo{{codigo: 65, texto: "A", ancho: 667}, {codigo: 66, texto: "B", ancho: 667}}
	if n := testing.AllocsPerRun(10, func() { e.emitirTexto(f, glifos) }); n != 0 {
		t.Fatalf("emitirTexto reserva %.0f veces en PNG", n)
	}
}
