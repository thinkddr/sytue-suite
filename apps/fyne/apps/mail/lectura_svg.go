// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/base64"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/apps/notes"
)

// LOS SVG de un correo recibido, solo para pantalla. Se pintan los que se ven en la web: los del
// propio HTML y los que van en una `data:`. Los remotos y los de una parte del mensaje, no: allí
// tampoco. De lo que llevan dentro, notes.LeerSVG solo mira los trazados.

const (
	prefijoSVG = "data:image/svg+xml;base64,"
	// prefijoSVGEnLinea es el de los `<svg>` del propio HTML, que heredan el color del texto.
	prefijoSVGEnLinea = "data:image/svg+xml;enlinea;base64,"
	maxBytesSVG       = 512 << 10
)

// svgDeDatos son los bytes de una `data:` con un SVG, en base64 o con sus `%`.
func svgDeDatos(src string) (datos []byte, enLinea, ok bool) {
	cabeza, cuerpo, hay := strings.Cut(strings.TrimSpace(src), ",")
	cabeza = strings.ToLower(cabeza)
	if !hay || !strings.HasPrefix(cabeza, "data:image/svg+xml") || len(cuerpo) > 3*maxBytesSVG {
		return nil, false, false
	}
	if strings.HasSuffix(cabeza, ";base64") {
		cuerpo = strings.TrimRight(strings.Join(strings.Fields(cuerpo), ""), "=")
		if strings.Contains(cuerpo, "%") {
			cuerpo, _ = url.PathUnescape(cuerpo)
			cuerpo = strings.TrimRight(cuerpo, "=")
		}
		var err error
		if datos, err = base64.RawStdEncoding.DecodeString(cuerpo); err != nil {
			return nil, false, false
		}
	} else if suelto, err := url.PathUnescape(cuerpo); err == nil {
		datos = []byte(suelto)
	} else {
		datos = []byte(cuerpo) // un `%` suelto: tal cual, como el navegador
	}
	return datos, strings.HasPrefix(src, prefijoSVGEnLinea), len(datos) > 0 && len(datos) <= maxBytesSVG
}

// imagenDePantalla es imagenSeguraLectura con los SVG que se pintan en pantalla.
func imagenDePantalla(u string) (string, bool) {
	if datos, _, ok := svgDeDatos(u); ok {
		return prefijoSVG + base64.StdEncoding.EncodeToString(datos), true
	}
	return imagenSeguraLectura(u)
}

// svgEnLinea es un `<svg>` del HTML como la imagen que lo pinta, con sus medidas en su estilo.
func (s *saneadorLectura) svgEnLinea(b *strings.Builder, n *html.Node, ancestros []*html.Node) {
	m := s.mapaEstilos(n, ancestros)
	var crudo strings.Builder
	if esOcultoLectura(m) || html.Render(&crudo, n) != nil || crudo.Len() > maxBytesSVG {
		return
	}
	for _, lado := range [2]string{"width", "height"} {
		if v, ok := atributoDe(n, lado); ok {
			if v = strings.TrimSpace(v); strings.Trim(v, "0123456789.") == "" {
				v += "px"
			}
			s.aplicar(m, declCSS{prop: lado, val: v}, 0, -3)
		}
	}
	s.anchoDeSVG(m, []byte(crudo.String()))
	// En una caja flexible encoge por debajo de su `width`, y un `<img>` no.
	s.aplicar(m, declCSS{prop: "min-width", val: "0"}, 0, -3)
	src := prefijoSVGEnLinea + base64.StdEncoding.EncodeToString([]byte(crudo.String()))
	b.WriteString(`<img src="` + src + `"`)
	alt, _ := atributoDe(n, "aria-label")
	b.WriteString(` alt="` + html.EscapeString(alt) + `"`)
	if estilo := s.serializar(m); estilo != "" {
		b.WriteString(` style="` + html.EscapeString(estilo) + `"`)
	}
	b.WriteString(">")
}

// anchoDeSVG le da todo el ancho al que no dice lo que mide, ni él ni el correo: como en el
// navegador, lo suyo es solo su proporción.
func (s *saneadorLectura) anchoDeSVG(m map[string]valorCSS, datos []byte) {
	for _, lado := range [2]string{"width", "height"} {
		if v, ok := m[lado]; ok && v.val != "auto" {
			return
		}
	}
	if svg, ok := notes.LeerSVG(datos, false); ok && svg.Suelto() {
		s.aplicar(m, declCSS{prop: "width", val: "100%"}, 0, -3)
	}
}

// medirSVG es anchoDeSVG de un `<img>` con un SVG en una `data:`.
func (s *saneadorLectura) medirSVG(n *html.Node, m map[string]valorCSS) {
	if n.Data != "img" || !s.cajas {
		return
	}
	src, _ := atributoDe(n, "src")
	datos, _, ok := svgDeDatos(src)
	if !ok {
		return
	}
	for _, lado := range [2]string{"width", "height"} {
		if v, hay := atributoDe(n, lado); hay && strings.TrimSpace(v) != "" {
			return
		}
	}
	s.anchoDeSVG(m, datos)
}
