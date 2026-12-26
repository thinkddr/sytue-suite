package pdf

import (
	"image/color"
	"testing"
)

// Los colores esperados son los que pinta PDFium (pypdfium2) con estas mismas
// páginas. Cada caso fallaba antes del cambio: el ICCBased roto salía en RGB, el
// `cs` volvía el color a negro y los operandos que faltaban se rellenaban con
// ceros.
func TestEspacioDeColorInvalidoComoPDFium(t *testing.T) {
	const relleno = " 10 10 80 80 re f"
	sinPerfil := "/Resources << /ColorSpace << /CS0 [/ICCBased 99 0 R] >> >>"
	conFlujo := "/Resources << /ColorSpace << /CS0 [/ICCBased 5 0 R] >> >>"
	flujo := func(dict string) string { return "<< " + dict + " /Length 4 >>\nstream\nxxxx\nendstream" }
	recurso := func(cs string) string { return "/Resources << /ColorSpace << /CS0 " + cs + " >> >>" }
	tinta := "<< /FunctionType 2 /Domain [0 1] /C0 [0 0 0] /C1 [1 0.5 0] /N 1 >>"
	gris := func(v uint8) color.RGBA { return color.RGBA{v, v, v, 255} }
	verde := color.RGBA{0, 255, 0, 255}
	casos := []struct {
		nombre, contenido, pagina string
		objs                      []string
		punto                     [2]int
		quiere                    color.RGBA
	}{
		// Un ICCBased inválido no cambia el espacio: el `scn` cae en el gris
		// inicial y toma su primer operando.
		{"perfil que falta", "/CS0 cs 0.86 0.4 0.3 scn" + relleno, sinPerfil, nil, [2]int{50, 50}, gris(219)},
		{
			"/Alternate sin /N", "/CS0 cs 0.2 0.5 0.9 scn" + relleno, conFlujo,
			[]string{flujo("/Alternate /DeviceRGB")},
			[2]int{50, 50},
			gris(51),
		},
		{"/N 2", "/CS0 cs 0.2 0.5 0.9 scn" + relleno, conFlujo, []string{flujo("/N 2")}, [2]int{50, 50}, gris(51)},
		// Con RGB de antes, el `scn` sigue en RGB.
		{
			"perfil que falta tras rg", "0 1 0 rg /CS0 cs 0.2 0.5 0.9 scn" + relleno, sinPerfil, nil,
			[2]int{50, 50},
			color.RGBA{51, 128, 230, 255},
		},
		{
			"recurso que no existe", "0 1 0 rg /CSX cs 0.2 0.5 0.9 scn" + relleno, recurso("/DeviceRGB"), nil,
			[2]int{50, 50},
			color.RGBA{51, 128, 230, 255},
		},
		{
			"Indexed sobre un perfil que falta", "/CS0 cs 0 scn" + relleno,
			recurso("[/Indexed [/ICCBased 99 0 R] 1 <db664d 102030>]"), nil,
			[2]int{50, 50},
			gris(0),
		},
		{"Lab sin blanco", "/CS0 cs 0.4 60 60 scn" + relleno, recurso("[/Lab << >>]"), nil, [2]int{50, 50}, gris(102)},
		{"Lab sin diccionario", "/CS0 cs 0.4 60 60 scn" + relleno, recurso("[/Lab]"), nil, [2]int{50, 50}, gris(102)},
		{
			"Lab con un blanco que no es blanco, tras rg", "0 1 0 rg /CS0 cs 0.2 0.5 0.9 scn" + relleno,
			recurso("[/Lab << /WhitePoint [0.9 0.9 0.9] >>]"), nil,
			[2]int{50, 50},
			color.RGBA{51, 128, 230, 255},
		},
		{
			"Separation sobre un perfil que falta", "/CS0 cs 0.5 scn" + relleno,
			recurso("[/Separation /T [/ICCBased 99 0 R] 5 0 R]"),
			[]string{tinta},
			[2]int{50, 50},
			gris(128),
		},
		{
			"DeviceN sobre un perfil que falta", "/CS0 cs 0.5 0.5 scn" + relleno,
			recurso("[/DeviceN [/A /B] [/ICCBased 99 0 R] 5 0 R]"),
			[]string{tinta},
			[2]int{50, 50},
			gris(128),
		},
		// Un `cs` válido no devuelve el color al negro.
		{"cs conserva el color", "0 1 0 rg /CS0 cs" + relleno, recurso("/DeviceGray"), nil, [2]int{50, 50}, verde},
		{
			"cs Indexed conserva el color", "0 1 0 rg /CS0 cs" + relleno,
			recurso("[/Indexed /DeviceRGB 1 <ff0000 0000ff>]"), nil,
			[2]int{50, 50},
			verde,
		},
		// Operandos que faltan o sobran.
		{"scn con menos componentes", "0 1 0 rg /CS0 cs 0.5 scn" + relleno, recurso("/DeviceRGB"), nil, [2]int{50, 50}, verde},
		{"rg con dos", "0 1 0 rg 0.5 0.6 rg" + relleno, "", nil, [2]int{50, 50}, verde},
		{"rg con cuatro", "0 1 0 rg 0.2 0.5 0.9 0.1 rg" + relleno, "", nil, [2]int{50, 50}, verde},
		{"k con tres", "0 1 0 rg 0.1 0.2 0.3 k" + relleno, "", nil, [2]int{50, 50}, verde},
		{"k con cinco", "0 1 0 rg 0.9 0.1 0.2 0.3 0 k" + relleno, "", nil, [2]int{50, 50}, verde},
		{"RG con dos", "0 1 0 RG 8 w 0.5 0.6 RG 20 20 60 60 re S", "", nil, [2]int{20, 50}, verde},
		{
			"SCN con menos componentes", "0 1 0 RG 8 w /CS0 CS 0.5 SCN 20 20 60 60 re S", recurso("/DeviceRGB"), nil,
			[2]int{20, 50},
			verde,
		},
		// `g` toma el último operando, como antes.
		{"g con dos", "0 1 0 rg 0.2 0.7 g" + relleno, "", nil, [2]int{50, 50}, gris(179)},
		// Un sombreado en un espacio inválido no se pinta.
		{
			"sombreado", "/Sh0 sh", "/Resources << /Shading << /Sh0 5 0 R >> >>",
			[]string{
				"<< /ShadingType 2 /ColorSpace [/ICCBased 99 0 R] /Coords [0 0 100 0] /Function 6 0 R /Extend [true true] >>",
				"<< /FunctionType 2 /Domain [0 1] /C0 [1 0 0] /C1 [0 0 1] /N 1 >>",
			},
			[2]int{50, 50},
			gris(255),
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := pintarPuntos(t, pdfConContenido(t, c.contenido, c.pagina, c.objs...), c.punto)[0]
			if !cercaRGBA(p, c.quiere) {
				t.Errorf("pinta %v; PDFium pinta %v", p, c.quiere)
			}
		})
	}
}

// Una imagen en un espacio inválido no la pinta PDFium. Aquí va por el camino
// de la imagen ilegible, con su recuadro gris, y no en los colores de sus
// muestras leídas como RGB.
func TestImagenEnUnEspacioInvalido(t *testing.T) {
	pdf := pdfConContenido(t, "q 80 0 0 80 10 10 cm /Im0 Do Q", "/Resources << /XObject << /Im0 5 0 R >> >>",
		"<< /Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace [/ICCBased 99 0 R] /BitsPerComponent 8 /Length 3 >>\nstream\n\xdb\x66\x4d\nendstream")
	p := pintarPuntos(t, pdf, [2]int{50, 50})[0]
	if cercaRGBA(p, color.RGBA{219, 102, 77, 255}) {
		t.Errorf("la imagen se pintó con sus muestras como RGB: %v", p)
	}
}
