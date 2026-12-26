// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Poner, cambiar y quitar enlaces (`enlaces.ts` de la web). Se pregunta una sola cosa, adónde
lleva: un número o cómo se llama una página («iii») es esa página, con # delante es un destino
con nombre, y lo demás, una dirección, que comprueba y completa el motor («www.…», un correo).
*/

// destinoEscrito es adónde lleva lo que se ha escrito, con los campos que lee el motor.
func destinoEscrito(texto string, c *Contenido, conNombre []motor.DestinoConNombre) map[string]any {
	s := strings.TrimSpace(texto)
	for _, d := range conNombre {
		if s == "#"+d.Nombre {
			return map[string]any{"destino": d.Pagina, "nombrado": d.ID}
		}
	}
	if n := paginaQueSeLlama(s, c.rotulosQueDicen()); n > 0 {
		return map[string]any{"destino": n - 1}
	}
	// «iii (3)» y «(3)». Una dirección también puede acabar así: el nombre tiene que ser el suyo.
	if m := numeroEntreParentesis.FindStringSubmatch(s); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && (s == m[0] || s == c.NombreDePagina(n)) {
			return map[string]any{"destino": n - 1}
		}
	}
	if n, err := strconv.Atoi(s); err == nil && len(s) <= 6 && s[0] >= '0' && s[0] <= '9' {
		// Un número que no es de ninguna página lo dice el motor, como una dirección que no vale.
		return map[string]any{"destino": n - 1}
	}
	return map[string]any{"url": s, "destino": -1}
}

// comoSeEscribe es el destino de un enlace que ya está: lo que se edita y lo que se lee.
func comoSeEscribe(e Enlace, c *Contenido, conNombre []motor.DestinoConNombre) string {
	for _, d := range conNombre {
		if e.Nombrado != "" && e.Nombrado == d.ID {
			return "#" + d.Nombre
		}
	}
	if e.URL == "" {
		return c.NombreDePagina(e.Destino + 1)
	}
	if len(e.URL) > 7 && strings.EqualFold(e.URL[:7], "mailto:") {
		return e.URL[7:]
	}
	return e.URL
}

// enlazar pone un enlace en la zona marcada.
func (p *Pantalla) enlazar(pagina int, rect Rect) {
	p.preguntarDestino("pdf.link.ask", nil, func(texto string, conNombre []motor.DestinoConNombre) {
		nuevo := destinoEscrito(texto, p.Contenido, conNombre)
		nuevo["pagina"], nuevo["rect"] = pagina, rect
		p.cambiarEnlaces(map[string]any{"poner": []any{nuevo}})
	})
}

// cambiarEnlace le da otro destino al número `cual` de la lista; dejarlo vacío lo quita.
func (p *Pantalla) cambiarEnlace(cual int, e Enlace) {
	p.preguntarDestino("pdf.link.ask.edit", &e, func(texto string, conNombre []motor.DestinoConNombre) {
		if strings.TrimSpace(texto) == "" {
			p.cambiarEnlaces(map[string]any{"quitar": []int{cual}})
			return
		}
		x := destinoEscrito(texto, p.Contenido, conNombre)
		x["indice"] = cual
		p.cambiarEnlaces(map[string]any{"cambiar": []any{x}})
	})
}

// preguntarDestino pregunta adónde lleva `de`, o uno nuevo, con los destinos con nombre a mano.
// Sin poder leerlos se enlaza igual.
func (p *Pantalla) preguntarDestino(clave string, de *Enlace, si func(string, []motor.DestinoConNombre)) {
	preguntar := func(d motor.DestinosDelDocumento, _ error) {
		valor, o := "", ui.OpcionesPregunta{PermitirVacio: de != nil}
		if de != nil {
			valor = comoSeEscribe(*de, p.Contenido, d.Destinos)
		}
		if n := len(d.Destinos); n > 0 {
			o.Elegir.Rotulo = p.t("pdf.dest.title")
			todos := destinosEnOrden(d.Destinos, "", false, p.Idioma)
			for _, x := range todos[:min(n, destinosQueSeVen)] {
				o.Elegir.Opciones = append(o.Elegir.Opciones, "#"+x.Nombre)
			}
			if n > destinosQueSeVen {
				o.Elegir.Rotulo += fmt.Sprintf(" (%d / %d)", destinosQueSeVen, d.Total)
			}
		}
		p.preguntarCon(p.t(clave), valor, o, func(texto string) { si(texto, d.Destinos) })
	}
	if p.Contenido.Destinos == 0 {
		preguntar(motor.DestinosDelDocumento{}, nil)
		return
	}
	p.leerDestinos(preguntar)
}

func (p *Pantalla) cambiarEnlaces(datos map[string]any) {
	p.Aplicar(api.PDFCambio{Op: "enlaces", Datos: datos}, p.t("pdf.links.saved"), nil)
}

// enlacesEditables son las zonas de esa página con la herramienta de enlaces: se ven y se
// pulsan para cambiarlas.
func (p *Pantalla) enlacesEditables(pag Pagina) []fyne.CanvasObject {
	var out []fyne.CanvasObject
	for i, e := range p.Contenido.Enlaces {
		if e.Pagina != pag.Numero-1 {
			continue
		}
		x := nuevoEnlaceHoja(e, p.tv("pdf.link.edit", i18n.Vars{"dest": comoSeEscribe(e, p.Contenido, nil)}), func() { p.cambiarEnlace(i, e) })
		x.editable = true
		out = append(out, x)
	}
	return out
}
