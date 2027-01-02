// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"strconv"
	"strings"
	"unicode/utf16"
)

// El encabezado y el pie de una hoja impresa. Cada uno son tres zonas, y cada zona, un texto con los
// códigos de Excel (ECMA-376 §18.3.1.46): los campos (&P página, &N páginas, &D fecha, &T hora,
// &F libro, &A hoja) y el aspecto (&B, &I, &U y &S se encienden y se apagan; &12 es el tamaño y
// &KRRGGBB, el color). Gemelo de sheets/encabezado.ts; testdata/encabezado.json los ata.

// Zonas es lo de la izquierda, el centro y la derecha.
type Zonas [3]string

// CabeceraPie es lo de arriba y lo de abajo de unas páginas.
type CabeceraPie struct {
	Header Zonas `json:"header,omitzero"`
	Footer Zonas `json:"footer,omitzero"`
}

// EncabezadoHoja es el `headerFooter` de una impresión. Con First o Even, la primera página o las
// pares llevan eso en vez de lo de todas, aunque esté en blanco.
type EncabezadoHoja struct {
	CabeceraPie
	First *CabeceraPie `json:"first,omitempty"`
	Even  *CabeceraPie `json:"even,omitempty"`
}

// EncabezadoDeSerie es lo que sale si la hoja no dice nada.
var EncabezadoDeSerie = CabeceraPie{Footer: Zonas{1: "&A   &P / &N"}}

const (
	// CamposZona son los campos, en el orden de sus botones.
	CamposZona = "PNDTFA"
	// TamZona es el cuerpo de serie, en puntos.
	TamZona = 10
	// MaxZonas es lo que caben las tres juntas: Excel no abre un encabezado de más de 255 con sus
	// códigos.
	MaxZonas = 240

	maxTamZona    = 409
	maxCrudaZona  = 1000 // de lo que llega, lo que se mira
	columnasDeHex = 6
)

// AspectoZona es cómo se escribe un tramo.
type AspectoZona struct {
	Negrita, Cursiva, Subrayado, Tachado bool
	Tam                                  int    // 0 = TamZona
	Color                                string // «RRGGBB»; vacío = negro
}

// TrozoZona es un texto o un campo, con su aspecto.
type TrozoZona struct {
	Texto string
	Campo byte // uno de CamposZona; 0 si es Texto
	Suma  int  // lo que se le añade al número de página
	AspectoZona
}

// estilosDeFuente son las palabras con las que Excel, en cada idioma, dice negrita y cursiva en un
// `&"fuente,estilo"`.
var (
	estilosNegrita = []string{"bold", "negr", "gras", "fett", "vet", "grassetto", "fet", "pogrub", "tučn", "félkövér"}
	estilosCursiva = []string{"italic", "cursiv", "kursiv", "itáli", "italique", "corsivo", "oblique", "kurzív", "dőlt"}
)

// LeerZona parte una zona en sus tramos. Lo que no se entiende (una imagen, el nombre de una fuente)
// se deja fuera.
func LeerZona(s string) []TrozoZona {
	rs := []rune(s)
	rs = rs[:min(len(rs), maxCrudaZona)]
	var out []TrozoZona
	var a AspectoZona
	texto := func(r rune) {
		if n := len(out); n > 0 && out[n-1].Campo == 0 && out[n-1].AspectoZona == a {
			out[n-1].Texto += string(r)
			return
		}
		out = append(out, TrozoZona{Texto: string(r), AspectoZona: a})
	}
	for i := 0; i < len(rs); i++ {
		if rs[i] != '&' {
			if r := rs[i]; r >= ' ' || r == '\n' {
				texto(r)
			} else if r == '\t' {
				texto(' ')
			}
			continue
		}
		i++
		if i == len(rs) {
			break
		}
		switch c := rs[i]; {
		case c == '&':
			texto('&')
		case strings.ContainsRune(CamposZona, c):
			t := TrozoZona{Campo: byte(c), AspectoZona: a} //nolint:gosec // es una de CamposZona
			if c == 'P' {
				var n int
				t.Suma, n = sumaDePagina(rs[i+1:])
				i += n
			}
			out = append(out, t)
		default:
			i += a.codigo(rs[i:]) - 1
		}
	}
	return out
}

// sumaDePagina lee el «+1» o el «-1» que puede seguir a &P, y dice cuánto ocupa.
func sumaDePagina(rs []rune) (suma, n int) {
	if len(rs) < 2 || rs[0] != '+' && rs[0] != '-' {
		return 0, 0
	}
	v, n := cifras(rs[1:], 4)
	if n == 0 {
		return 0, 0
	}
	if rs[0] == '-' {
		v = -v
	}
	return v, n + 1
}

func cifras(rs []rune, tope int) (v, n int) {
	for n < len(rs) && n < tope && rs[n] >= '0' && rs[n] <= '9' {
		v = v*10 + int(rs[n]-'0')
		n++
	}
	return v, n
}

// codigo aplica el que empieza en rs[0] y dice cuánto ocupa.
func (a *AspectoZona) codigo(rs []rune) int {
	switch c := rs[0]; {
	case c == 'B':
		a.Negrita = !a.Negrita
	case c == 'I':
		a.Cursiva = !a.Cursiva
	case c == 'U' || c == 'E': // el doble, como uno
		a.Subrayado = !a.Subrayado
	case c == 'S':
		a.Tachado = !a.Tachado
	case c >= '0' && c <= '9':
		v, n := cifras(rs, 3)
		if v >= 1 && v <= maxTamZona {
			a.Tam = v
		}
		return n
	case c == 'K' && len(rs) > columnasDeHex:
		h := strings.ToUpper(string(rs[1 : 1+columnasDeHex]))
		if strings.Trim(h, "0123456789ABCDEF") == "" {
			a.Color = h
			return 1 + columnasDeHex
		}
		if h[2] == '+' || h[2] == '-' { // un color del tema, con su matiz
			a.Color = ""
			return 1 + columnasDeHex
		}
	case c == '"':
		fuente, _, hay := strings.Cut(string(rs[1:]), `"`)
		if !hay {
			return len(rs)
		}
		estilo := strings.ToLower(fuente[strings.LastIndexByte(fuente, ',')+1:])
		lleva := func(palabras []string) bool {
			for _, p := range palabras {
				if strings.Contains(estilo, p) {
					return true
				}
			}
			return false
		}
		a.Negrita, a.Cursiva = lleva(estilosNegrita), lleva(estilosCursiva)
		return len([]rune(fuente)) + 2
	}
	return 1
}

// EscribirZona es la inversa de LeerZona, sin códigos de más.
func EscribirZona(ts []TrozoZona) string {
	var b strings.Builder
	var a AspectoZona
	for _, t := range ts {
		if t.Campo == 0 && t.Texto == "" {
			continue
		}
		trasTam := a.escribirHasta(t.AspectoZona, &b, escribirCodigo)
		if t.Campo != 0 {
			b.WriteString("&" + string(t.Campo))
			if t.Suma != 0 {
				b.WriteString(conSigno(t.Suma))
			}
			continue
		}
		if trasTam && t.Texto[0] >= '0' && t.Texto[0] <= '9' {
			b.WriteByte(' ') // si no, sería más tamaño
		}
		b.WriteString(strings.ReplaceAll(t.Texto, "&", "&&"))
	}
	return b.String()
}

func conSigno(n int) string {
	if n > 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func escribirCodigo(c string) string { return "&" + c }

// escribirHasta escribe lo que cambia de a al siguiente, que pasa a ser a, y dice si lo último ha
// sido el tamaño.
func (a *AspectoZona) escribirHasta(sig AspectoZona, b *strings.Builder, codigo func(string) string) (trasTam bool) {
	if sig.Tam != a.Tam {
		tam := sig.Tam
		if tam == 0 {
			tam = TamZona
		}
		b.WriteString(codigo(strconv.Itoa(tam)))
		trasTam = true
	}
	if sig.Color != a.Color {
		c := sig.Color
		if c == "" {
			c = "000000"
		}
		b.WriteString(codigo("K" + c))
		trasTam = false
	}
	for _, x := range []struct {
		antes, ahora bool
		c            string
	}{{a.Negrita, sig.Negrita, "B"}, {a.Cursiva, sig.Cursiva, "I"}, {a.Subrayado, sig.Subrayado, "U"}, {a.Tachado, sig.Tachado, "S"}} {
		if x.antes != x.ahora {
			b.WriteString(codigo(x.c))
			trasTam = false
		}
	}
	*a = sig
	return trasTam
}

func largoUTF16(s string) int { return len(utf16.Encode([]rune(s))) }

// Caben dice si las tres juntas no pasan de [MaxZonas].
func (z Zonas) Caben() bool { return largoUTF16(strings.Join(z[:], "")) <= MaxZonas }

// sanas deja cada zona como la escribe EscribirZona, y las tres dentro de lo que admite Excel.
func (z Zonas) sanas() (out Zonas) {
	libre := MaxZonas
	for i, s := range z {
		ts := LeerZona(s)
		s = EscribirZona(ts)
		for largoUTF16(s) > libre {
			u := &ts[len(ts)-1]
			if rs := []rune(u.Texto); len(rs) > 1 {
				u.Texto = string(rs[:len(rs)-1])
			} else {
				ts = ts[:len(ts)-1]
			}
			s = EscribirZona(ts)
		}
		if enBlanco(ts) {
			s = ""
		}
		out[i] = s
		libre -= largoUTF16(s)
	}
	return out
}

func enBlanco(ts []TrozoZona) bool {
	for _, t := range ts {
		if t.Campo != 0 || strings.Trim(t.Texto, " \n") != "" {
			return false
		}
	}
	return true
}

func (p *CabeceraPie) sana() *CabeceraPie {
	if p == nil {
		return nil
	}
	return &CabeceraPie{p.Header.sanas(), p.Footer.sanas()}
}

// Sano es el mismo ya limpio; nil si es lo de serie.
func (e *EncabezadoHoja) Sano() *EncabezadoHoja {
	if e == nil {
		return nil
	}
	out := &EncabezadoHoja{CabeceraPie: *e.sana(), First: e.First.sana(), Even: e.Even.sana()}
	if out.First == nil && out.Even == nil && out.CabeceraPie == EncabezadoDeSerie {
		return nil
	}
	return out
}

// De es lo que lleva una página, contada desde 1.
func (e *EncabezadoHoja) De(pagina int, primera bool) CabeceraPie {
	switch {
	case e == nil:
		return EncabezadoDeSerie
	case primera && e.First != nil:
		return *e.First
	case pagina%2 == 0 && e.Even != nil:
		return *e.Even
	}
	return e.CabeceraPie
}

// DatosDePagina es lo que valen los campos en una página.
type DatosDePagina struct {
	Pagina, Paginas          int
	Fecha, Hora, Libro, Hoja string
}

// Valor es lo que se escribe de un tramo.
func (t TrozoZona) Valor(d DatosDePagina) string {
	switch t.Campo {
	case 'P':
		return strconv.Itoa(d.Pagina + t.Suma)
	case 'N':
		return strconv.Itoa(d.Paginas)
	case 'D':
		return d.Fecha
	case 'T':
		return d.Hora
	case 'F':
		return d.Libro
	case 'A':
		return d.Hoja
	}
	return t.Texto
}

func sanearEncabezado(crudo any) *EncabezadoHoja {
	zonas := func(crudo any) (out Zonas) {
		xs, _ := crudo.([]any)
		for i := range min(len(xs), len(out)) {
			out[i], _ = xs[i].(string)
		}
		return out
	}
	partes := func(crudo any) *CabeceraPie {
		m, ok := crudo.(map[string]any)
		if !ok {
			return nil
		}
		return &CabeceraPie{zonas(m["header"]), zonas(m["footer"])}
	}
	todas := partes(crudo)
	if todas == nil {
		return nil
	}
	m, _ := crudo.(map[string]any)
	return (&EncabezadoHoja{*todas, partes(m["first"]), partes(m["even"])}).Sano()
}

// ---- cómo se escribe una zona en el cuadro ----

// TextoZona es una zona para escribirla: los campos van por su nombre entre corchetes, como
// «[Página]», y los cambios de aspecto de dentro, como «[b]», «[12]» o «[#FF0000]». La negrita, la
// cursiva y el subrayado del principio van aparte, en sus botones.
type TextoZona struct {
	Texto                       string
	Negrita, Cursiva, Subrayado bool
}

// TextoDeZona escribe una zona con los nombres de los campos, en el orden de CamposZona.
func TextoDeZona(zona string, nombres [len(CamposZona)]string) TextoZona {
	ts := LeerZona(zona)
	if len(ts) == 0 {
		return TextoZona{}
	}
	out := TextoZona{Negrita: ts[0].Negrita, Cursiva: ts[0].Cursiva, Subrayado: ts[0].Subrayado}
	a := AspectoZona{Negrita: out.Negrita, Cursiva: out.Cursiva, Subrayado: out.Subrayado}
	var b strings.Builder
	for _, t := range ts {
		a.escribirHasta(t.AspectoZona, &b, func(c string) string {
			if c[0] == 'K' {
				return "[#" + c[1:] + "]"
			}
			return "[" + strings.ToLower(c) + "]"
		})
		if t.Campo == 0 {
			b.WriteString(t.Texto)
			continue
		}
		b.WriteString("[" + nombres[strings.IndexByte(CamposZona, t.Campo)] + "]")
		if t.Suma != 0 {
			b.WriteString(conSigno(t.Suma))
		}
	}
	out.Texto = b.String()
	return out
}

// Zona es la inversa de TextoDeZona. Lo que va entre corchetes y no es un campo es texto.
func (t TextoZona) Zona(nombres [len(CamposZona)]string) string {
	var b strings.Builder
	for _, x := range []struct {
		si bool
		c  string
	}{{t.Negrita, "&B"}, {t.Cursiva, "&I"}, {t.Subrayado, "&U"}} {
		if x.si {
			b.WriteString(x.c)
		}
	}
	trasTam := false
	for resto := t.Texto; resto != ""; {
		if c, n := corchete(resto, nombres); n > 0 {
			b.WriteString("&" + c)
			trasTam = c[0] >= '0' && c[0] <= '9'
			resto = resto[n:]
			continue
		}
		if trasTam && resto[0] >= '0' && resto[0] <= '9' {
			b.WriteByte(' ')
		}
		trasTam = false
		if resto[0] == '&' {
			b.WriteByte('&')
		}
		b.WriteByte(resto[0])
		resto = resto[1:]
	}
	return EscribirZona(LeerZona(b.String()))
}

// corchete es el código de lo que hay entre corchetes al principio de s, y lo que ocupa; 0 si no es
// ninguno.
func corchete(s string, nombres [len(CamposZona)]string) (codigo string, n int) {
	if s[0] != '[' {
		return "", 0
	}
	fin := strings.IndexByte(s, ']')
	if fin < 2 {
		return "", 0
	}
	d := strings.ToLower(s[1:fin])
	for i, nombre := range nombres {
		if strings.EqualFold(d, nombre) {
			return CamposZona[i : i+1], fin + 1
		}
	}
	if len(d) == 1 && strings.ContainsRune("bius", rune(d[0])) {
		return strings.ToUpper(d), fin + 1
	}
	if h, ok := strings.CutPrefix(d, "#"); ok && len(h) == columnasDeHex && strings.Trim(h, "0123456789abcdef") == "" {
		return "K" + strings.ToUpper(h), fin + 1
	}
	if v, k := cifras([]rune(d), 3); k == len(d) && v >= 1 && v <= maxTamZona {
		return strconv.Itoa(v), fin + 1
	}
	return "", 0
}
