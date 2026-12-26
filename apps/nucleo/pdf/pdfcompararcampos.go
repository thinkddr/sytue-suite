// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode"
)

// campoComparado es uno de los campos de un documento y el del otro que se llama igual, si lo hay.
type campoComparado struct {
	suyo, otro *CampoFormulario
	// escrito: solo está aquí, pero en la página del otro pone lo mismo.
	escrito bool
}

type campoAplanado struct {
	caja  [4]float64
	valor string
}

// mirarCampos busca cada campo en el otro documento. De los que no están, mira si en su sitio
// está escrito lo mismo, y lo de ese sitio deja de contar como texto y como imagen de la página:
// un formulario aplanado no dice nada nuevo.
func (c *cotejo) mirarCampos() {
	for _, l := range []*ladoComparado{&c.a, &c.b} {
		vistos := map[string]bool{}
		for _, f := range l.d.CamposDelFormulario() {
			if !vistos[f.Nombre] && f.Pagina >= 0 && f.Pagina < l.leidas && !cajaVacia(f.Rect) {
				vistos[f.Nombre] = true
				l.campos = append(l.campos, campoComparado{suyo: &f})
			}
		}
	}
	for _, l := range []*ladoComparado{&c.a, &c.b} { // por páginas, que hay que dibujarlas
		slices.SortStableFunc(l.campos, func(x, y campoComparado) int { return x.suyo.Pagina - y.suyo.Pagina })
	}
	for _, x := range [][2]*ladoComparado{{&c.a, &c.b}, {&c.b, &c.a}} {
		l, otro := x[0], x[1]
		for k := range l.campos {
			f := &l.campos[k]
			if i := slices.IndexFunc(otro.campos, func(g campoComparado) bool { return g.suyo.Nombre == f.suyo.Nombre }); i >= 0 {
				f.otro = otro.campos[i].suyo
				continue
			}
			f.escrito = c.estaEscrito(l, otro, f.suyo)
		}
	}
	if !c.hayAplanados {
		return
	}
	c.a.sinLoAplanado(c)
	c.b.sinLoAplanado(c)
	c.texto()
	c.emparejarPaginas()
}

// estaEscrito: en las páginas del otro pone lo mismo en los sitios del campo. De uno en blanco basta
// con que el otro ya no sea un formulario. También los que pueden estar en lo que no se ha
// leído: no se sabe.
func (c *cotejo) estaEscrito(l, otro *ladoComparado, f *CampoFormulario) bool {
	// De un pulsador y de una firma, lo que hay es su rótulo: solo cuenta si está firmada.
	conRotulo := f.Tipo == CampoBoton || f.Tipo == CampoFirma
	escrito := conRotulo && !tieneAlgo(f) || !conRotulo && (tieneAlgo(f) || len(otro.campos) == 0)
	if l.pareja[f.Pagina] < 0 {
		return conRotulo && escrito || c.leidas > 0
	}
	sitios := slices.DeleteFunc(l.sitiosDe(f), func(s SitioDeCampo) bool { return l.pareja[s.Pagina] < 0 })
	for _, s := range sitios {
		p := &otro.paginas[l.pareja[s.Pagina]]
		p.deCampos = append(p.deCampos, s.Rect)
		escrito = escrito && (conRotulo || c.escritoEn(l, otro, f, s))
	}
	if escrito || conRotulo {
		for _, s := range sitios {
			p, q := &otro.paginas[l.pareja[s.Pagina]], &l.paginas[s.Pagina]
			p.aplanados = append(p.aplanados, campoAplanado{s.Rect, f.Valor})
			q.aplanados = append(q.aplanados, campoAplanado{caja: s.Rect}) // lo impreso debajo
			c.hayAplanados = true
		}
	}
	return escrito
}

func tieneAlgo(f *CampoFormulario) bool {
	return f.Tipo != CampoBoton && f.Valor != "" || f.Firma != nil && f.Firma.Firmado
}

// escritoEn: en ese sitio de la página pone lo que dice el campo, o se ve lo que se ve en él, que
// no siempre es lo mismo: una casilla, un importe con su moneda, lo que no cabe.
func (c *cotejo) escritoEn(l, otro *ladoComparado, f *CampoFormulario, s SitioDeCampo) bool {
	j := l.pareja[s.Pagina]
	if f.Tipo != CampoCasilla && f.Tipo != CampoOpcion && !f.Contrasena {
		p := &otro.paginas[j]
		var pone strings.Builder
		for _, x := range slices.Concat(otro.palabras[p.ini:p.fin], p.adornos) {
			if dentroDeCaja(x.partes[0].caja, s.Rect) {
				pone.WriteString(x.texto)
			}
		}
		if soloLetras(pone.String()) == soloLetras(f.Valor) {
			return true
		}
	}
	return c.vistas.seVeElCampo(l, otro, j, s)
}

// sinLoAplanado aparta lo que hay escrito y puesto donde en el otro hay un campo que dice lo mismo.
func (l *ladoComparado) sinLoAplanado(c *cotejo) {
	palabras := l.palabras
	l.palabras = nil
	for i := range l.paginas {
		p := &l.paginas[i]
		cual, resto := -1, ""
		es := func(x palabraPuesta) bool {
			if k := p.aplanado(x.partes[0].caja); k >= 0 {
				if k != cual {
					cual, resto = k, p.aplanados[k].valor
				}
				_, resto, _ = strings.Cut(resto, x.texto)
				return true
			}
			// Lo que no cabía en el campo está escrito a continuación, aunque no se vea.
			sigue, si := strings.CutPrefix(strings.TrimSpace(resto), x.texto)
			if cual, resto = -1, sigue; !si {
				resto = ""
			}
			return si
		}
		ini := len(l.palabras)
		l.palabras = append(l.palabras, slices.DeleteFunc(palabras[p.ini:p.fin], es)...)
		p.ini, p.fin = ini, len(l.palabras)
		p.adornos = slices.DeleteFunc(p.adornos, es)
	}
	l.claves = c.clavesDe(l.palabras)
	l.imagenes = slices.DeleteFunc(l.imagenes, func(im imagenComparada) bool { return l.paginas[im.pagina].aplanado(im.caja) >= 0 })
}

func (p *paginaComparada) aplanado(z [4]float64) int {
	return slices.IndexFunc(p.aplanados, func(a campoAplanado) bool { return dentroDeCaja(z, a.caja) })
}

// cambiosDeCampos dice lo que se ha escrito, elegido o firmado distinto, y los campos que solo están
// en uno. De una contraseña solo se dice que ha cambiado.
func (c *cotejo) cambiosDeCampos() {
	for _, x := range c.a.campos {
		if x.otro == nil && !x.escrito {
			c.cambioDeCampo(x.suyo, nil)
		}
	}
	for _, x := range c.b.campos {
		antes, ahora := x.otro, x.suyo
		switch {
		case antes == nil:
			if !x.escrito {
				c.cambioDeCampo(nil, ahora)
			}
		case ahora.Tipo != CampoBoton && (antes.Valor != ahora.Valor || tieneAlgo(antes) != tieneAlgo(ahora)):
			c.cambioDeCampo(antes, ahora)
		}
	}
}

// sitiosDe son los sitios del campo en lo que se ha leído.
func (l *ladoComparado) sitiosDe(f *CampoFormulario) []SitioDeCampo {
	return slices.DeleteFunc(slices.Clone(f.Sitios), func(s SitioDeCampo) bool {
		return s.Pagina < 0 || s.Pagina >= l.leidas || cajaVacia(s.Rect)
	})
}

// seVeElCampo: la página del otro, sin sus campos, se ve ahí como esta con los suyos. El borde da igual.
func (v *vistasComparadas) seVeElCampo(l, otro *ladoComparado, j int, s SitioDeCampo) bool {
	const orilla = 0.17
	if !v.queda() {
		return false
	}
	m := orilla * min(s.Rect[2]-s.Rect[0], s.Rect[3]-s.Rect[1])
	caja := [4]float64{s.Rect[0] + m, s.Rect[1] + m, s.Rect[2] - m, s.Rect[3] - m}
	a := recorteDeVista(v.vista(l.cual+conCampos, l.d, s.Pagina), l.d, imagenComparada{pagina: s.Pagina, caja: caja})
	b := recorteDeVista(v.vista(otro.cual, otro.d, j), otro.d, imagenComparada{pagina: j, caja: caja})
	return a != nil && b != nil && a.Rect.Size() == b.Rect.Size() &&
		compararImagenes(a, b, OpcionesVisual{}.normalizadas(), escalaDeImagenes, false).diferentes == 0
}

func soloLetras(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, comoSeCompara(s))
}

// dentroDeCaja: el centro de x cae en la caja.
func dentroDeCaja(x, caja [4]float64) bool {
	h, v := (x[0]+x[2])/2, (x[1]+x[3])/2
	return h >= caja[0] && h <= caja[2] && v >= caja[1] && v <= caja[3]
}

func (c *cotejo) cambioDeCampo(x, y *CampoFormulario) {
	out := CambioComparado{Tipo: "campo", Hace: "cambiado"}
	lado := func(l *ladoComparado, f *CampoFormulario) LadoDelCambio {
		out.Campo = cmp.Or(f.Etiqueta, f.Nombre)
		return LadoDelCambio{Texto: Excerpt(f.Valor, letrasDeUnCambio), Sitios: l.dondeSeVe(f)}
	}
	if x != nil {
		out.A, out.orden = lado(&c.a, x), [2]int{c.filaA[x.Pagina], math.MaxInt - 2}
	}
	if y != nil {
		out.B, out.orden = lado(&c.b, y), [2]int{c.filaB[y.Pagina], math.MaxInt - 2}
	}
	switch {
	case y == nil:
		out.Hace = "quitado"
	case x == nil:
		out.Hace = "anadido"
	case x.Contrasena || y.Contrasena:
	case !tieneAlgo(y):
		out.Hace = "quitado"
	case !tieneAlgo(x):
		out.Hace = "anadido"
	}
	if x != nil && x.Contrasena || y != nil && y.Contrasena {
		out.A.Texto, out.B.Texto = "", ""
	}
	c.cambios = append(c.cambios, out)
}

// dondeSeVe son los sitios del campo; de una casilla o unas opciones, los marcados, si los hay.
func (l *ladoComparado) dondeSeVe(f *CampoFormulario) (out []SitioDelCambio) {
	sitios := l.sitiosDe(f)
	if slices.ContainsFunc(sitios, func(s SitioDeCampo) bool { return s.Marcado }) {
		sitios = slices.DeleteFunc(sitios, func(s SitioDeCampo) bool { return !s.Marcado })
	}
	for _, s := range sitios {
		i := slices.IndexFunc(out, func(x SitioDelCambio) bool { return x.Pagina == s.Pagina+1 })
		if i < 0 {
			i, out = len(out), append(out, SitioDelCambio{Pagina: s.Pagina + 1})
		}
		out[i].Zonas = append(out[i].Zonas, enCentesimas(s.Rect))
	}
	return out
}
