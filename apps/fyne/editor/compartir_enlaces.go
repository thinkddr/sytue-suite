// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los enlaces públicos de «Gestionar acceso» (`ShareModal.tsx`): caducidad y contraseña al
// crearlos, la contraseña de los que ya existen y el techo de vida de la organización, que
// solo cambia quien la administra. Lo permitido lo decide el servicio.

// anchoTecho es el `w-28` de los días de la política.
var anchoTecho = tema.Espacio(28)

// claveValida es la de 8 a 128 caracteres que admite el servicio.
func claveValida(c string) bool {
	n := utf8.RuneCountInString(c)
	return n >= model.ClaveDeEnlaceMin && n <= model.ClaveDeEnlaceMax
}

// camposDeEnlace deja en blanco lo que se escribe en la sección. Son los mismos campos
// mientras el diálogo está abierto: repintar no pierde ni el texto ni el foco.
func (s *Compartir) camposDeEnlace() {
	s.editando, s.politica = "", nil
	s.caduca = ui.ConCalendario(ui.CampoFecha(ui.CampoMD), s.Idioma, time.Local)
	s.caduca.Rotulo = s.t("share.expiry.label")
	s.clave, s.claveNueva = ui.NuevaEntrada(""), ui.NuevaEntrada(s.t("share.password.new"))
	s.clave.Rotulo = s.t("share.password.label")
	s.techo = ui.NuevaEntrada("")
	s.techo.Rotulo, s.techo.Ancho = s.t("share.policy.title"), anchoTecho
	s.crear = ui.NuevoBoton(s.t("share.createLink"), s.crearEnlace).Con(ui.Secundario, ui.TallaSM)
	s.guardarClave = ui.NuevoBoton(s.t("share.policy.save"), func() {
		if claveValida(s.claveNueva.Texto()) {
			s.cambiarClave(s.editando, s.claveNueva.Texto())
		}
	}).Con(ui.Secundario, ui.TallaSM)
	s.ponerTecho = ui.NuevoBoton(s.t("share.policy.save"), s.guardarTecho).Con(ui.Secundario, ui.TallaSM)
	for _, e := range []*ui.Entrada{s.clave, s.claveNueva} {
		e.Contrasena(true)
	}
	for _, e := range []*ui.Entrada{s.caduca, s.clave, s.claveNueva, s.techo} {
		e.AlCambiar(func(string) { s.ajustarEnlaces() })
	}
}

// ajustarEnlaces apaga los botones según lo escrito, sin rehacer el diálogo.
func (s *Compartir) ajustarEnlaces() {
	_, fechaBien := s.caducidad()
	if s.caduca.Invalida == fechaBien {
		s.caduca.Invalida = !fechaBien
		s.caduca.Refresh()
	}
	clave := s.clave.Texto()
	s.crear.Inerte = s.ocupado || !fechaBien || clave != "" && !claveValida(clave)
	s.guardarClave.Inerte = s.ocupado || !claveValida(s.claveNueva.Texto())
	dias, ok := s.diasTecho()
	s.ponerTecho.Inerte = s.ocupado || !ok || s.politica == nil || dias == s.politica.MaxDays
	for _, b := range []*ui.Boton{s.crear, s.guardarClave, s.ponerTecho} {
		b.Refresh()
	}
}

// caducidad es el final del día LOCAL escrito, o cero si está en blanco: el máximo de la
// organización. Falso si lo escrito no es una fecha.
func (s *Compartir) caducidad() (time.Time, bool) {
	d, vacia, ok := ui.LeerFecha(s.caduca.Texto(), time.Local)
	if vacia || !ok {
		return time.Time{}, ok
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 23, 59, 59, 0, time.Local), true
}

func (s *Compartir) diasTecho() (int, bool) {
	n, err := strconv.Atoi(trimEspacios(s.techo.Texto()))
	return n, err == nil && n >= 0 && n <= model.TechoEnlacesMaximo
}

func (s *Compartir) fijarPolitica(p api.DocLinkPolicy) {
	s.politica = &p
	s.techo.PonerTexto(strconv.Itoa(p.MaxDays))
}

// avisarFallo dice por qué no se hizo, si el servicio lo explica; si no, `clave`.
func (s *Compartir) avisarFallo(err error, clave string) {
	if errors.Is(err, errNadie) {
		s.avisar(ui.AvisoPeligro, "share.unknownPerson")
		return
	}
	if e, ok := errors.AsType[*api.Error](err); ok {
		switch e.Code() {
		case "share_password_invalid":
			clave = "share.password.failed"
		case "share_expiry_too_far", "share_expiry_past":
			dias := 0
			if s.politica != nil {
				dias = s.politica.MaxDays
			}
			s.avisar(ui.AvisoPeligro, "share.expiry.rejected", i18n.Vars{"days": dias})
			return
		}
	}
	s.avisar(ui.AvisoPeligro, clave)
}

// editarClave abre o recoge el campo de contraseña de un enlace.
func (s *Compartir) editarClave(enlace string) {
	if s.editando == enlace {
		enlace = ""
	}
	s.editando = enlace
	s.claveNueva.PonerTexto("")
	s.pintar()
}

// cambiarClave pone, cambia o quita (vacía) la contraseña de un enlace que ya existe.
func (s *Compartir) cambiarClave(enlace, clave string) {
	hecho := "share.password.saved"
	if clave == "" {
		hecho = "share.password.removed"
	}
	s.cambiar(func(ctx context.Context) error { return s.Svc.SetSharePassword(ctx, s.ID, enlace, clave) },
		"share.password.failed", func() {
			s.editando = ""
			s.claveNueva.PonerTexto("")
			s.avisar(ui.AvisoExito, hecho)
		})
}

func (s *Compartir) guardarTecho() {
	dias, ok := s.diasTecho()
	if !ok {
		return
	}
	var p api.DocLinkPolicy
	s.cambiar(func(ctx context.Context) error {
		var err error
		p, err = s.Svc.SetLinkPolicy(ctx, dias)
		return err
	}, "share.policy.failed", func() {
		p.CanManage = true // quien acaba de guardarla puede
		s.fijarPolitica(p)
		s.caduca.PonerTexto("")
		s.avisar(ui.AvisoExito, "share.policy.saved", i18n.Vars{"count": p.Adjusted})
	})
}

// detalleEnlace es la línea del enlace: papel, caducidad, si la política lo acortó y si
// pide contraseña.
func (s *Compartir) detalleEnlace(e api.DocShare) string {
	partes := []string{s.t("share.role." + e.Role), s.t("share.noExpiry")}
	if e.ExpiresAt != nil {
		partes[1] = s.t("share.expires", i18n.Vars{"date": e.ExpiresAt.Format("2006-01-02")})
	}
	if e.AdjustedAt != nil {
		partes = append(partes, s.t("share.adjusted"))
	}
	if e.HasPassword {
		partes = append(partes, s.t("share.password.on"))
	}
	return strings.Join(partes, " · ")
}

// estrecho: por debajo de `sm`, lo que la web parte de línea va apilado.
func (s *Compartir) estrecho() bool { return s.lienzo.Width > 0 && s.lienzo.Width < ui.CorteSM }

// filaEnlace es un enlace con sus acciones, que bajan de línea si no caben (`flex-wrap`), y
// debajo el campo de la contraseña si se está cambiando.
func (s *Compartir) filaEnlace(e api.DocShare, v tema.Variante) fyne.CanvasObject {
	fantasma := func(clave string, f func()) *ui.Boton {
		b := ui.NuevoBoton(s.t(clave), f).Con(ui.Fantasma, ui.TallaSM)
		b.Inerte = s.ocupado
		return b
	}
	poner := "share.password.set"
	if e.HasPassword {
		poner = "share.password.change"
	}
	acciones := container.New(ui.Fila{Hueco: tema.Espacio(1)},
		fantasma(poner, func() { s.editarClave(e.ID) }),
		fantasma("share.revoke", func() {
			s.cambiar(func(ctx context.Context) error { return s.Svc.RevokeShare(ctx, s.ID, e.ID) }, "share.revokeFailed",
				func() {
					if s.nuevo != nil && s.nuevo.ID == e.ID {
						s.nuevo = nil
					}
				})
		}))
	px, py := tema.Espacio(3)+tema.Borde, tema.Espacio(2)+tema.Borde
	ancho := max(s.ancho()-2*px, 0)
	detalle := s.detalleEnlace(e)
	texto := ui.NuevoParrafo(detalle, tema.TextoXS, ui.Normal, "text-subtle", v).
		A(min(ui.Medir(detalle, tema.TextoXS, ui.Normal).Width+1, ancho))
	linea := ui.AlAncho(ancho, container.New(
		ui.FilaAuto{Hueco: tema.Espacio(3), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(1), Entre: true}, texto, acciones))
	dentro := []fyne.CanvasObject{linea}
	if s.editando == e.ID {
		botones := []fyne.CanvasObject{s.guardarClave}
		if e.HasPassword {
			botones = append(botones, fantasma("share.password.remove", func() { s.cambiarClave(e.ID, "") }))
		}
		if s.estrecho() {
			dentro = append(dentro, s.claveNueva, container.New(ui.Fila{Hueco: tema.Espacio(2)}, botones...))
		} else {
			dentro = append(dentro, container.New(filaCampo{}, append([]fyne.CanvasObject{s.claveNueva}, botones...)...))
		}
	}
	caja := ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioMD)
	return ui.DentroDeCaja(caja, ui.MargenXY(px, py), container.New(ui.Columna{Hueco: tema.Espacio(2)}, dentro...))
}

// formularioEnlace es la caducidad, la contraseña y «Crear un enlace», con sus pistas y,
// para quien administra la organización, la vida máxima de los enlaces.
func (s *Compartir) formularioEnlace(v tema.Variante) fyne.CanvasObject {
	s.ajustarEnlaces()
	campo := func(clave string, e *ui.Entrada) fyne.CanvasObject {
		return container.New(ui.Columna{Hueco: tema.Espacio(1)},
			ui.NuevoRotulo(s.t(clave), tema.TextoXS, ui.Normal, "text-subtle"), e)
	}
	pista := func(clave string, vars i18n.Vars) fyne.CanvasObject {
		p := ui.NuevaPistaCampo(s.t(clave, vars))
		p.Ancho = s.ancho()
		return p
	}
	fecha, clave := campo("share.expiry.label", s.caduca), campo("share.password.label", s.clave)
	var campos fyne.CanvasObject
	if s.estrecho() {
		campos = container.New(ui.Columna{Hueco: tema.Espacio(2)}, fecha, clave, container.New(ui.Fila{}, s.crear))
	} else {
		campos = container.New(dosCamposYBoton{}, fecha, clave, s.crear)
	}
	col := []fyne.CanvasObject{campos, pista("share.password.hint", nil)}
	if s.politica != nil {
		if s.politica.MaxDays > 0 {
			col = append(col, pista("share.expiry.hint", i18n.Vars{"days": s.politica.MaxDays}))
		} else {
			col = append(col, pista("share.expiry.noLimit", nil))
		}
		if s.politica.CanManage {
			raya := canvas.NewRectangle(tema.Color("border", v))
			raya.SetMinSize(fyne.NewSize(0, tema.Borde))
			col = append(col, ui.Espaciador(tema.Espacio(0.5)), raya, encabezado(s.t("share.policy.title")),
				container.New(ui.Fila{Hueco: tema.Espacio(2)}, s.techo, s.ponerTecho), pista("share.policy.hint", nil))
		}
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, col...)
}

// dosCamposYBoton es `flex items-end gap-2` con los dos campos repartiéndose lo que deja
// el botón.
type dosCamposYBoton struct{}

func (dosCamposYBoton) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b, c := objs[0].MinSize(), objs[1].MinSize(), objs[2].MinSize()
	return fyne.NewSize(2*max(a.Width, b.Width)+c.Width+2*tema.Espacio(2), max(a.Height, b.Height, c.Height))
}

func (dosCamposYBoton) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	boton := objs[2].MinSize()
	ancho := max((t.Width-boton.Width-2*tema.Espacio(2))/2, 0)
	x := float32(0)
	for i, o := range objs {
		m := fyne.NewSize(ancho, o.MinSize().Height)
		if i == 2 {
			m = boton
		}
		o.Move(fyne.NewPos(x, t.Height-m.Height))
		o.Resize(m)
		x += m.Width + tema.Espacio(2)
	}
}
