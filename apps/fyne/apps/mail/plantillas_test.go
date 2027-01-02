// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// Las plantillas del servicio falso: las tiene, como *api.Mail. Leerlas no se apunta, que
// las pide cada redactor.
func (s *servicioFalso) Templates(context.Context) ([]api.MailTemplate, error) {
	return slices.Clone(s.plantillas), s.errPlantillas
}

func (s *servicioFalso) SaveTemplate(_ context.Context, id, nombre, cuerpo string) (api.MailTemplate, error) {
	s.apuntar("SaveTemplate", id, nombre, cuerpo)
	if s.errPlantillas != nil {
		return api.MailTemplate{}, s.errPlantillas
	}
	p := api.MailTemplate{ID: id, Name: nombre, Body: cuerpo}
	if id == "" {
		p.ID = fmt.Sprintf("p%d", len(s.plantillas)+1)
		s.plantillas = append(s.plantillas, p)
		return p, nil
	}
	i := slices.IndexFunc(s.plantillas, func(x api.MailTemplate) bool { return x.ID == id })
	s.plantillas[i] = p
	return p, nil
}

func (s *servicioFalso) DeleteTemplate(_ context.Context, id string) error {
	s.apuntar("DeleteTemplate", id)
	if s.errPlantillas != nil {
		return s.errPlantillas
	}
	s.plantillas = slices.DeleteFunc(s.plantillas, func(x api.MailTemplate) bool { return x.ID == id })
	return nil
}

func servicioConPlantillas() *servicioFalso {
	s := servicioConTodas()
	s.plantillas = []api.MailTemplate{
		{ID: "p1", Name: "Horario", Body: "Hola:\n\nDe 9 a 14."},
		{ID: "p2", Name: "gracias", Body: "Gracias por <b>escribir</b>."},
	}
	return s
}

func nombresDePlantillas(xs []api.MailTemplate) string {
	out := make([]string, len(xs))
	for i, p := range xs {
		out[i] = p.Name
	}
	return strings.Join(out, ",")
}

func TestLasPlantillasSeCreanSeCambianYSeBorran(t *testing.T) {
	s := servicioConPlantillas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.verAjustes()
	if b.P.Ajustes.Boton("templates") == nil {
		t.Fatal("Ajustes no tiene «Plantillas de respuesta»")
	}
	b.abrirAjuste("templates")
	if ofrece(w, b.P.T.T("templates.add", nil)) == nil {
		t.Fatal("la fila no abre el diálogo")
	}

	g := b.verPlantillas()
	if got := nombresDePlantillas(g.lista); got != "gracias,Horario" {
		t.Errorf("la lista va por nombre sin mirar mayúsculas: %s", got)
	}

	// Crear: con el nombre de otra no se puede; con uno nuevo, sí, y el formulario se vacía.
	g.nombre.PonerTexto(" HORARIO ")
	if !g.nombre.Invalida || !g.guardar.Inerte {
		t.Error("un nombre repetido se deja guardar")
	}
	g.nombre.PonerTexto(" Vacaciones ")
	g.texto.PonerTexto("Vuelvo el lunes.\n")
	g.guardar.AlPulsar()
	if got := s.pidio("SaveTemplate"); got != 1 {
		t.Fatalf("se ha guardado %d veces", got)
	}
	if p := s.plantillas[2]; p.Name != "Vacaciones" || p.Body != "Vuelvo el lunes.\n" {
		t.Errorf("se guarda %+v: el nombre se recorta y el texto no", p)
	}
	if g.nombre.Texto() != "" || g.texto.Texto() != "" || nombresDePlantillas(b.plantillas) != "gracias,Horario,Vacaciones" {
		t.Errorf("tras crear: campo %q, menú del redactor %s", g.nombre.Texto(), nombresDePlantillas(b.plantillas))
	}

	// Cambiar: su propio nombre no cuenta como repetido.
	g.editar(s.plantillas[0])
	if g.nombre.Invalida || g.guardar.Inerte || g.texto.Texto() != s.plantillas[0].Body {
		t.Errorf("al editar: inválida %v, inerte %v, texto %q", g.nombre.Invalida, g.guardar.Inerte, g.texto.Texto())
	}
	g.texto.PonerTexto("De 8 a 15.")
	g.guardar.AlPulsar()
	if s.plantillas[0].Body != "De 8 a 15." || g.editando != "" || len(g.lista) != 3 {
		t.Errorf("tras cambiar: %+v, editando %q, %d en la lista", s.plantillas[0], g.editando, len(g.lista))
	}

	// Borrar pregunta en la fila; si el servidor no la borra, vuelve.
	s.errPlantillas = errors.New("caído")
	g.borrar(s.plantillas[1])
	if nombresDePlantillas(g.lista) != "gracias,Horario,Vacaciones" {
		t.Errorf("no se ha borrado y la lista dice %s", nombresDePlantillas(g.lista))
	}
	// Y si ya no estaba, es lo que se quería.
	s.errPlantillas = fmt.Errorf("%w: 404", model.ErrTemplateGone)
	g.borrar(s.plantillas[1])
	if nombresDePlantillas(g.lista) != "Horario,Vacaciones" {
		t.Errorf("una que ya no existe resucita: %s", nombresDePlantillas(g.lista))
	}
}

func TestLaPlantillaQueNoSeGuardaDicePorQue(t *testing.T) {
	for err, quiero := range map[error]string{
		model.ErrTemplateExists:  "templates.nameDuplicate",
		model.ErrTemplateLimit:   "templates.errorLimit",
		model.ErrInvalidTemplate: "templates.errorInvalid",
		model.ErrTemplateGone:    "templates.errorGone",
		privateMail.ErrNotFound:  "templates.errorGone",
		errors.New("caído"):      "templates.errorSave",
	} {
		if got := avisoDePlantilla(fmt.Errorf("envuelto: %w", err)); got != quiero {
			t.Errorf("%v: %s; quiero %s", err, got, quiero)
		}
	}

	// Un alta que falla no vacía lo escrito.
	s := servicioConPlantillas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	g := b.verPlantillas()
	s.errPlantillas = errors.New("caído")
	g.nombre.PonerTexto("Nueva")
	g.texto.PonerTexto("Texto")
	g.guardar.AlPulsar()
	if g.nombre.Texto() != "Nueva" || g.texto.Texto() != "Texto" || g.guardar.Cargando || g.guardar.Inerte {
		t.Errorf("tras el fallo: %q, %q, cargando %v, inerte %v", g.nombre.Texto(), g.texto.Texto(), g.guardar.Cargando, g.guardar.Inerte)
	}

	// Una más larga que el campo, escrita por otra vía, no se recorta por abrirla.
	largo := strings.Repeat("a", maxTextoPlantilla+50)
	g.editar(api.MailTemplate{ID: "p1", Name: "Horario", Body: largo})
	if g.texto.Texto() != largo {
		t.Errorf("abrir una plantilla larga la recorta a %d", len(g.texto.Texto()))
	}

	// Con cien no cabe otra, pero sí cambiar una.
	s.errPlantillas, s.plantillas = nil, nil
	for i := range model.TemplatesMax {
		s.plantillas = append(s.plantillas, api.MailTemplate{ID: fmt.Sprintf("p%d", i), Name: fmt.Sprintf("n%d", i)})
	}
	g = b.verPlantillas()
	g.nombre.PonerTexto("Una más")
	if !g.guardar.Inerte {
		t.Error("deja añadir la 101")
	}
	g.editar(s.plantillas[0])
	if g.guardar.Inerte {
		t.Error("en el tope no deja cambiar una")
	}
}

func TestElRedactorInsertaUnaPlantillaComoTextoPlano(t *testing.T) {
	s := servicioConPlantillas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.abrirRedactor(Borrador{Para: "ada@example.org", Asunto: "Hola", Cuerpo: "Un saludo"})
	rd := b.redaccion
	if rd == nil || rd.plantillas == nil {
		t.Fatal("el redactor no ofrece «Plantillas»")
	}
	menu := b.menuPlantillas(rd)
	entradas := elementosDe(menu)
	if len(entradas) != 2 || entradas[1].Texto != "gracias" {
		t.Fatalf("el menú ofrece %d entradas", len(entradas))
	}
	entradas[1].AlPulsar()
	if !strings.Contains(rd.r.B.Cuerpo, "Gracias por <b>escribir</b>.") || !strings.Contains(rd.r.B.HTML, "&lt;b&gt;") || !strings.Contains(rd.r.B.Cuerpo, "Un saludo") {
		t.Errorf("cuerpo %q, html %q: el texto entra tal cual y lo escrito sigue", rd.r.B.Cuerpo, rd.r.B.HTML)
	}

	// Mientras se envía no se cambia el cuerpo.
	antes := rd.r.B.Cuerpo
	rd.r.Bloqueado = true
	entradas[0].AlPulsar()
	if rd.r.B.Cuerpo != antes {
		t.Error("una plantilla entra en un correo bloqueado")
	}

	// Sin ninguna, el menú dice dónde se crean.
	b.plantillas = nil
	if xs := elementosDe(b.menuPlantillas(rd)); len(xs) != 1 || !xs[0].Inerte || xs[0].Rotulo != b.P.T.T("compose.templatesEmpty", nil) {
		t.Errorf("sin plantillas el menú tiene %d entradas", len(xs))
	}
}

// Al cambiar de persona, el menú no enseña las de la anterior ni mientras llegan las suyas.
func TestLasPlantillasNoPasanALaSiguientePersona(t *testing.T) {
	b, _, _ := buzonConVentana(t, servicioConPlantillas(), fyne.NewSize(1280, 800))
	b.CambiarSesion(t.Context(), "emisor\x00ada\x00acme")
	b.leerPlantillas()
	if len(b.plantillas) == 0 {
		t.Fatal("no se leyeron las plantillas")
	}
	b.CambiarSesion(t.Context(), "emisor\x00bob\x00acme")
	if len(b.plantillas) != 0 {
		t.Errorf("quedan %s, que son de la persona anterior", nombresDePlantillas(b.plantillas))
	}
}

// sinPlantillas es el correo de la edición local: un Servicio que no cumple MailTemplates.
type sinPlantillas struct{ Servicio }

func TestUnCorreoSinPlantillasNoLasOfrece(t *testing.T) {
	b, _, _ := buzonConVentana(t, sinPlantillas{servicioConPlantillas()}, fyne.NewSize(1280, 800))
	b.verAjustes()
	if b.P.Ajustes.Boton("templates") != nil || b.verPlantillas() != nil {
		t.Error("ofrece unas plantillas que no se pueden guardar")
	}
	b.abrirRedactor(Borrador{Para: "ada@example.org"})
	if b.redaccion.plantillas != nil {
		t.Error("el redactor ofrece plantillas sin tenerlas")
	}
}

func elementosDe(m *ui.Menu) []*ui.ElementoMenu {
	var out []*ui.ElementoMenu
	for _, o := range m.Elementos {
		if e, ok := o.(*ui.ElementoMenu); ok {
			out = append(out, e)
		}
	}
	return out
}
