// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"regexp"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/codigos"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// CAMPOS DE CÓDIGO DE BARRAS.
//
// Es un campo de texto de solo lectura cuyo widget lleva un /PMD (PaperMetaData): dice qué
// código es, y el dibujo sale de su valor. No es de ISO 32000: viene del suplemento de Adobe a
// la 1.7 (ExtensionLevel 3, tabla 8.39), y la 2.0 lo da por obsoleto sin poner otro.
//
// El valor sale de otros campos con un guion en /AA /C, como un total, así que se calcula, se
// ordena, se renombra y se redibuja con lo que ya lo hace con ellos (pdfformcalculo.go).

// CodigoDeCampo es lo que dibuja un campo de código de barras.
type CodigoDeCampo struct {
	// Clase es "qr", "pdf417" o "datamatrix".
	Clase string `json:"clase"`
	// Nivel es la corrección de errores: 0 a 3 en un QR (L, M, Q, H) y 0 a 8 en un PDF417. Un
	// Data Matrix lleva siempre la suya.
	Nivel int `json:"nivel,omitempty"`
	// Campos son los nombres de los que lleva, como los escribe Acrobat al separar con
	// tabuladores: una línea con los nombres y otra con los valores. Con SinNombres, solo la
	// segunda. Sin ellos, el código es de Texto.
	Campos     []string `json:"campos,omitempty"`
	SinNombres bool     `json:"sin_nombres,omitempty"`
	Texto      string   `json:"texto,omitempty"`
	// Ajeno es que lo calcula un guion que no es de los de aquí. Al cambiarlo, se queda.
	Ajeno bool `json:"ajeno,omitempty"`
	// Aviso solo se lee: "no-cabe" si no hay código que dibujar, y "pequeno" si sus módulos
	// miden menos de un cuarto de milímetro, que ya no se lee bien impreso.
	Aviso string `json:"aviso,omitempty"`
}

const (
	// maxCamposDeCodigo es holgado: con los nombres, el código más grande se llena antes.
	maxCamposDeCodigo = 500
	// ppiCodigo es el /Resolution: un módulo mide un número entero de esos píxeles.
	ppiCodigo = 300
	// pixelesLegibles es lo que tiene que medir un módulo para no avisar: 0,25 mm.
	pixelesLegibles = 3
)

// clasesDeCodigo son, por clase, su /Symbology y su nivel más alto.
var clasesDeCodigo = map[string]struct {
	simbolo pdfName
	niveles int
}{"qr": {"QRCode", codigos.NivelH}, "pdf417": {"PDF417", 8}, "datamatrix": {"DataMatrix", 0}}

// El guion de un código que lleva otros campos. La primera pieza va antes de los nombres.
const (
	guionCodigoAntes   = `var c = new Array (`
	guionCodigoDespues = `), n = [], v = []; for (var i = 0; i < c.length; i++) { var f = this.getField(c[i]); ` +
		`if (f) { n.push(c[i]); v.push(f.valueAsString.replace(/^Off$/, "").replace(/[\t\r\n]+/g, " ")); } } event.value = `
	guionCodigoNombres = `n.join("\t") + "\n" + `
	guionCodigoValores = `v.join("\t");`
)

var (
	reGuionCodigo = expresion.Perezosa(`(?s)^\s*` + regexp.QuoteMeta(guionCodigoAntes) + `(.*)` + regexp.QuoteMeta(guionCodigoDespues) +
		`(` + regexp.QuoteMeta(guionCodigoNombres) + `)?` + regexp.QuoteMeta(guionCodigoValores) + `\s*$`)
	reSeparadorCodigo = expresion.Perezosa(`[\t\r\n]+`)
)

func (q CodigoDeCampo) guion() string {
	if len(q.Campos) == 0 {
		return ""
	}
	nombres := guionCodigoNombres
	if q.SinNombres {
		nombres = ""
	}
	return guionCodigoAntes + listaDeCadenas(q.Campos) + guionCodigoDespues + nombres + guionCodigoValores
}

// camposDelCodigo son los que lleva el guion de un código, y si va sin sus nombres.
func camposDelCodigo(guion string) (campos []string, sinNombres, ok bool) {
	m := reGuionCodigo.FindStringSubmatch(guion)
	if m == nil {
		return nil, false, false
	}
	campos, ok = cadenasDeLista(m[1])
	return campos, m[2] == "", ok
}

// textoDelCodigo es lo que da ese guion.
func textoDelCodigo(guion string, valores map[string]string) (string, bool) {
	campos, sinNombres, ok := camposDelCodigo(guion)
	var n, v []string
	for _, c := range campos {
		if valor, hay := valores[c]; hay {
			n, v = append(n, c), append(v, reSeparadorCodigo.ReplaceAllString(valor, " "))
		}
	}
	texto := strings.Join(v, "\t")
	if !sinNombres {
		texto = strings.Join(n, "\t") + "\n" + texto
	}
	return texto, ok
}

// pmdDe es el /PMD de un widget, con lo suyo ya resuelto. Nil si no lleva.
func (d *PDFDoc) pmdDe(w pdfDict) pdfDict {
	pmd, _ := d.resolver(w["PMD"]).(pdfDict)
	if pmd == nil {
		return nil
	}
	pmd = copiaLlana(pmd)
	for k, v := range pmd {
		pmd[k] = d.resolver(v)
	}
	return pmd
}

// codigoDePMD dice qué código pide un /PMD.
func codigoDePMD(pmd pdfDict) (CodigoDeCampo, bool) {
	simbolo, _ := pmd["Symbology"].(pdfName)
	for clase, c := range clasesDeCodigo {
		if c.simbolo == simbolo {
			nivel, _ := comoInt(pmd["ECC"])
			return CodigoDeCampo{Clase: clase, Nivel: min(max(nivel, 0), c.niveles)}, true
		}
	}
	return CodigoDeCampo{}, false
}

// leerCodigo mira si el campo es un código, por el primero de sus widgets que lo dice.
func (d *PDFDoc) leerCodigo(c *CampoFormulario, dict pdfDict) {
	if c.Tipo != CampoTexto {
		return
	}
	for _, w := range append([]pdfObj{dict}, d.widgetsDeCampo(dict)...) {
		wd, _ := d.resolver(w).(pdfDict)
		q, ok := codigoDePMD(d.pmdDe(wd))
		if !ok {
			continue
		}
		if q.Campos, q.SinNombres, ok = camposDelCodigo(c.calculo); !ok {
			q.Texto, q.Ajeno = c.Valor, strings.TrimSpace(c.calculo) != ""
		}
		c.Codigo, c.Cuenta = &q, nil
		return
	}
}

// conAvisos dice de cada código si se puede dibujar y leer.
func conAvisos(campos []CampoFormulario) []CampoFormulario {
	for i, c := range campos {
		if c.Codigo == nil || strings.TrimSpace(c.Valor) == "" {
			continue
		}
		for _, s := range c.Sitios {
			_, pixeles := c.Codigo.rejilla(c.Valor, s.Rect[2]-s.Rect[0], s.Rect[3]-s.Rect[1])
			switch {
			case pixeles == 0:
				campos[i].Codigo.Aviso = "no-cabe"
			case pixeles < pixelesLegibles && c.Codigo.Aviso == "":
				campos[i].Codigo.Aviso = "pequeno"
			}
		}
	}
	return campos
}

// rejilla es el código de un texto y cuántos píxeles mide un módulo para llenar ese hueco, en
// puntos; cero, que no cabe.
func (q CodigoDeCampo) rejilla(texto string, ancho, alto float64) (c *codigos.Codigo, pixeles int) {
	var err error
	switch q.Clase {
	case "qr":
		c, err = codigos.QR(texto, q.Nivel)
	case "pdf417":
		c, err = codigos.PDF417(texto, q.Nivel, ancho/max(alto, 1))
	default:
		c, err = codigos.DataMatrix(texto)
	}
	if err != nil {
		return nil, 0
	}
	modulo := min(ancho/float64(c.Ancho+2*c.Margen), alto/float64(c.Alto*c.AltoDeFila+2*c.Margen))
	return c, max(int(modulo*ppiCodigo/72+1e-6), 0)
}

// dibujar pinta el código en negro y centrado, con todos sus módulos en un solo trazo: de uno
// en uno se verían las juntas.
func (q CodigoDeCampo) dibujar(b *strings.Builder, texto string, ancho, alto float64) {
	if strings.TrimSpace(texto) == "" {
		return
	}
	c, pixeles := q.rejilla(texto, ancho, alto)
	if pixeles == 0 {
		return // uno a medias engañaría a quien lo lea
	}
	modulo := float64(pixeles) * 72 / ppiCodigo
	fila := modulo * float64(c.AltoDeFila)
	x0, y0 := (ancho-modulo*float64(c.Ancho))/2, (alto+fila*float64(c.Alto))/2
	b.WriteString("q 0 g\n")
	for y := range c.Alto {
		for x := 0; x < c.Ancho; x++ {
			desde := x
			for x < c.Ancho && c.Oscuro(x, y) {
				x++
			}
			if x > desde {
				fmt.Fprintf(b, "%s %s %s %s re\n", numPDF(x0+modulo*float64(desde)), numPDF(y0-fila*float64(y+1)), numPDF(modulo*float64(x-desde)), numPDF(fila))
			}
		}
	}
	b.WriteString("f Q\n")
}

// pmd es el /PMD de este código en un hueco de ese tamaño, en puntos.
func (q CodigoDeCampo) pmd(texto string, ancho, alto float64) pdfDict {
	c, pixeles := q.rejilla(texto, ancho, alto)
	pixeles = max(pixeles, 1)
	pmd := pdfDict{
		"Type": pdfName("PaperMetaData"), "Version": int64(1), "Resolution": int64(ppiCodigo), "Symbology": clasesDeCodigo[q.Clase].simbolo,
		"Width": ancho / 72, "Height": alto / 72, "XSymWidth": int64(pixeles), "YSymHeight": int64(pixeles),
	}
	if q.Clase != "datamatrix" {
		pmd["ECC"] = int64(q.Nivel)
	}
	if q.Clase == "pdf417" {
		pmd["YSymHeight"] = int64(3 * pixeles)
		if c != nil {
			pmd["nCodeWordRow"], pmd["nCodeWordCol"] = int64(c.Alto), int64((c.Ancho-1)/17-4)
		}
	}
	return pmd
}

// codigo convierte un campo de texto en un código de barras, o cambia el que era.
func (c *editorDeCampos) codigo(campos []CampoFormulario, campo CampoFormulario, q CodigoDeCampo) error {
	clase, ok := clasesDeCodigo[q.Clase]
	if campo.Tipo != CampoTexto || !ok || q.Nivel < 0 || q.Nivel > clase.niveles || len(q.Campos) > maxCamposDeCodigo {
		return inputError("That is not a valid barcode.")
	}
	si, no, sinTope := true, false, 0
	redibujar := false
	// Varias líneas: lleva una con los nombres y otra con los valores.
	if err := c.banderas(campo, CampoCambiado{SoloLectura: &si, Peine: &no, Contrasena: &no, VariasLineas: &si, MaxLongitud: &sinTope}, &redibujar); err != nil {
		return err
	}
	if !q.Ajeno {
		if err := c.calcularCon(campos, campo, q.Campos, q.guion()); err != nil {
			return err
		}
		if len(q.Campos) == 0 {
			var texto pdfObj
			if q.Texto != "" {
				texto = cadenaDeTexto(q.Texto)
			}
			c.poner(campo, "V", texto)
			c.poner(campo, "DV", texto) // restablecer el formulario no lo borra
			c.poner(campo, "RV", nil)
		}
	}
	for _, num := range c.widgetsDe(campo) {
		c.dict(num)["PMD"] = q.pmd("", 0, 0) // las medidas, al dibujarlo
		c.dibujar[num] = otroAspecto
	}
	return nil
}
