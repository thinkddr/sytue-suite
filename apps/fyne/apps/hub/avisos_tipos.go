// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

// En la web: apps/frontend/apps/portal/src/components/PreferenciasAvisos.tsx

import (
	"context"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// FilaDeTipos es una fila de «Por tipo» dentro de un origen: su rótulo
// (`inbox.prefsKind.<ID>`) y los tipos del Hub que reúne, que para quien lee son lo mismo.
type FilaDeTipos struct {
	ID    string
	Tipos []string
	// Critico pide actuar y no se puede callar: sale fijo y encendido.
	Critico bool
}

func peticionesDeAcceso(app string) []FilaDeTipos {
	return []FilaDeTipos{
		{ID: "accessRequests", Tipos: []string{app + ".access.requested"}},
		{ID: "accessGranted", Tipos: []string{app + ".access.granted"}},
	}
}

// tiposDeDocumentos: Docus, Calcus y Diapos avisan con los mismos tipos `docs.*`.
var tiposDeDocumentos = append([]FilaDeTipos{
	{ID: "shared", Tipos: []string{"docs.shared"}},
	{ID: "comments", Tipos: []string{"docs.comment"}},
	{ID: "mentions", Tipos: []string{"docs.mention"}},
	{ID: "invitations", Tipos: []string{"docs.call"}},
}, peticionesDeAcceso("docs")...)

// TiposDeAvisos es `TIPOS_DE_AVISOS` de @sytue/shell: los tipos de cada origen, para
// callar solo una parte («las menciones sí, cada correo nuevo no»). Un origen sin entrada
// solo tiene su interruptor. `TestLosTiposDeAvisosSonLosDeLaWeb` compara las dos.
var TiposDeAvisos = map[string][]FilaDeTipos{
	"mail": append([]FilaDeTipos{
		{ID: "messages", Tipos: []string{"mail.message.received"}},
		{ID: "heldMail", Tipos: []string{"mail.inbound.deferred"}, Critico: true},
	}, peticionesDeAcceso("mail")...),
	"rooms": {
		{ID: "directMessages", Tipos: []string{"rooms.message"}},
		{ID: "mentions", Tipos: []string{"rooms.mention"}},
		{ID: "invitations", Tipos: []string{"rooms.invitation", "rooms.invitation.direct"}},
		{ID: "reports", Tipos: []string{"rooms.report"}, Critico: true},
	},
	"calendar": append([]FilaDeTipos{
		{ID: "invitations", Tipos: []string{"calendar.invitation"}},
		{ID: "reminders", Tipos: []string{"calendar.reminder.due"}},
	}, peticionesDeAcceso("calendar")...),
	"drive": append([]FilaDeTipos{
		{ID: "shared", Tipos: []string{"drive.share.created"}},
		{ID: "quota", Tipos: []string{"drive.quota.warning"}},
	}, peticionesDeAcceso("drive")...),
	"docs":   tiposDeDocumentos,
	"sheets": tiposDeDocumentos,
	"slides": tiposDeDocumentos,
	"pdf": {
		{ID: "signatureRequests", Tipos: []string{"docs.signature.requested", "docs.signature.reminder"}},
		{ID: "signatureUpdates", Tipos: []string{"docs.signature.completed", "docs.signature.declined", "docs.signature.expired"}},
	},
	"notes": append([]FilaDeTipos{
		{ID: "shared", Tipos: []string{"notes.shared"}},
		{ID: "mentions", Tipos: []string{"notes.mention"}},
		{ID: "reminders", Tipos: []string{"notes.reminder.due", "notes.reminder.untitled"}},
	}, peticionesDeAcceso("notes")...),
	"photos": {
		{ID: "shared", Tipos: []string{"photos.shared"}},
		{ID: "albumChanges", Tipos: []string{"photos.album.added", "photos.album.renamed"}},
	},
	"erp": append([]FilaDeTipos{
		{ID: "tasks", Tipos: []string{"erp.task.assigned"}},
		{ID: "approvals", Tipos: []string{"erp.approval.requested"}},
	}, peticionesDeAcceso("erp")...),
	"bases": {
		{ID: "comments", Tipos: []string{"bases.comment"}},
		{ID: "mentions", Tipos: []string{"bases.mention"}},
		{ID: "transfers", Tipos: []string{"bases.transferred"}},
	},
	"pages": {
		{ID: "orders", Tipos: []string{"pages.order.paid"}},
		{ID: "forms", Tipos: []string{"pages.form.received"}},
		{ID: "domains", Tipos: []string{"pages.domain.active", "pages.domain.failed"}},
		{ID: "exports", Tipos: []string{"pages.export.ready"}},
		{ID: "settingsChanges", Tipos: []string{"pages.settings.changed"}},
		{ID: "storeIncidents", Tipos: []string{
			"pages.order.oversold", "pages.payment.duplicated", "pages.erp.failed", "pages.store.busy",
		}, Critico: true},
		{ID: "withdrawals", Tipos: []string{"pages.withdrawal.requested"}, Critico: true},
	},
	"cast": {
		{ID: "live", Tipos: []string{"cast.live"}},
		{ID: "reports", Tipos: []string{"cast.report"}, Critico: true},
	},
	"cloud": {{ID: "deploys", Tipos: []string{"cloud.deploy.ready", "cloud.deploy.failed"}}},
	"one":   {{ID: "updates", Tipos: []string{"one.update.available"}}},
}

// TiposPartidos dice de qué tipo salió cada uno de los que se partieron, cuya regla
// guardada sigue valiendo para ellos: la misma tabla que `tiposPartidos` del Hub.
var TiposPartidos = map[string]string{
	"cloud.deploy.ready":  "cloud.deploy",
	"cloud.deploy.failed": "cloud.deploy",
}

// reglaDeTipo es la regla exacta de origen y tipo, o nil.
func reglaDeTipo(reglas []api.HubNotificationPref, origen, tipo string) *api.HubNotificationPref {
	i := slices.IndexFunc(reglas, func(p api.HubNotificationPref) bool { return p.Source == origen && p.Kind == tipo })
	if i < 0 || tipo == "" {
		return nil
	}
	p := reglas[i]
	return &p
}

// TipoSilenciado decide como el Hub al entregar (`domain.Muted`): manda la regla de origen
// y tipo; si no la hay, la del tipo del que salió, y si no, la del origen entero.
func TipoSilenciado(reglas []api.HubNotificationPref, origen, tipo string) bool {
	if origen == OrigenFijo || slices.Contains(TiposCriticos, tipo) {
		return false
	}
	if p := reglaDeTipo(reglas, origen, tipo); p != nil {
		return p.Muted
	}
	if p := reglaDeTipo(reglas, origen, TiposPartidos[tipo]); p != nil {
		return p.Muted
	}
	return Silenciado(reglas, origen)
}

// FilaSilenciada: una fila sale apagada solo si están callados TODOS sus tipos.
func FilaSilenciada(reglas []api.HubNotificationPref, origen string, tipos []string) bool {
	return !slices.ContainsFunc(tipos, func(t string) bool { return !TipoSilenciado(reglas, origen, t) })
}

// ConReglaDeTipo cambia la regla exacta de un tipo por la dada, o la quita con nil.
func ConReglaDeTipo(reglas []api.HubNotificationPref, origen, tipo string, regla *api.HubNotificationPref) []api.HubNotificationPref {
	out := slices.DeleteFunc(slices.Clone(reglas), func(p api.HubNotificationPref) bool {
		return p.Source == origen && p.Kind == tipo
	})
	if regla != nil {
		out = append(out, *regla)
	}
	return out
}

// contraReglas son los tipos de un origen que se permiten a propósito («callar Rooms
// salvo las menciones»): al volver a permitir el origen entero sobran, como en el Hub.
func contraReglas(reglas []api.HubNotificationPref, origen string) []api.HubNotificationPref {
	var out []api.HubNotificationPref
	for _, p := range reglas {
		if p.Source == origen && p.Kind != "" && !p.Muted {
			out = append(out, p)
		}
	}
	return out
}

// claveDeFila distingue en `GuardandoRegla` y `FalloRegla` una fila de tipos de su origen.
func claveDeFila(origen string, f FilaDeTipos) string { return origen + ":" + f.ID }

// silenciarFila guarda cada tipo de la fila por su cuenta: se pinta ya y, si alguno no se
// guarda, vuelve solo ese a la regla que tenía y lo dice la fila.
func (v *Vista) silenciarFila(origen string, fila FilaDeTipos, silenciar bool) {
	clave := claveDeFila(origen, fila)
	v.mu.Lock()
	if v.avisos.GuardandoRegla[clave] {
		v.mu.Unlock()
		return
	}
	antes := map[string]*api.HubNotificationPref{}
	// Con el origen sin callar, permitir un tipo es quitar su regla (el Hub la borra): una
	// contra-regla muda haría que callar luego el origen no callara este tipo.
	guardar := silenciar || Silenciado(v.avisos.Reglas, origen)
	reglas := v.avisos.Reglas
	for _, tipo := range fila.Tipos {
		antes[tipo] = reglaDeTipo(reglas, origen, tipo)
		var nueva *api.HubNotificationPref
		if guardar {
			nueva = &api.HubNotificationPref{Source: origen, Kind: tipo, Muted: silenciar}
		}
		reglas = ConReglaDeTipo(reglas, origen, tipo, nueva)
	}
	v.avisos.Reglas = reglas
	v.avisos.GuardandoRegla = conClave(v.avisos.GuardandoRegla, clave, true)
	v.avisos.FalloRegla = conClave(v.avisos.FalloRegla, clave, false)
	v.mu.Unlock()
	v.enUI(func() {}) // repinta
	v.segundoPlano(func(ctx context.Context) {
		var fallidos []string
		for _, tipo := range fila.Tipos {
			if _, err := v.buzon.SetNotificationPref(ctx, api.HubNotificationPref{Source: origen, Kind: tipo, Muted: silenciar}); err != nil {
				fallidos = append(fallidos, tipo)
			}
		}
		v.enUI(func() {
			for _, tipo := range fallidos {
				v.avisos.Reglas = ConReglaDeTipo(v.avisos.Reglas, origen, tipo, antes[tipo])
			}
			v.avisos.FalloRegla = conClave(v.avisos.FalloRegla, clave, len(fallidos) > 0)
			v.avisos.GuardandoRegla = conClave(v.avisos.GuardandoRegla, clave, false)
		})
	})
}

// ---- El dibujo ----

// Bajo cada interruptor: el botón «Por tipo» con `ms-9` y, abierto, sus tipos en
// `ms-9 border-s ps-3 flex-col gap-2`.
const (
	SangriaTipos       float32 = 9 * 0.25 * tema.Rem
	SangriaFilaDeTipos float32 = 3 * 0.25 * tema.Rem
	HuecoFilasDeTipos  float32 = 2 * 0.25 * tema.Rem
	iconoPorTipo       float32 = 14
)

// tiposDeOrigen es lo que va bajo el interruptor de un origen. Los controles se crean una
// vez y sobreviven a los repintados, como los de los orígenes.
type tiposDeOrigen struct {
	boton *ui.Boton
	guia  *canvas.Rectangle
	filas []*filaDeTipos
}

type filaDeTipos struct {
	fila        FilaDeTipos
	interruptor *ui.Conmutador
	// nota es el porqué de los críticos o que no se ha podido guardar; nil si nada.
	nota *ui.Parrafo
}

// nuevosTipos crea «Por tipo» para un origen, o nil si no tiene más que uno general.
func (a *Avisos) nuevosTipos(origen, nombre string) *tiposDeOrigen {
	filas := TiposDeAvisos[origen]
	if len(filas) == 0 {
		return nil
	}
	b := ui.NuevoBoton(a.T.T("inbox.prefsKindsToggle", nil), func() {
		a.tiposAbiertos = conClave(a.tiposAbiertos, origen, !a.tiposAbiertos[origen])
		a.Refresh()
	}).Con(ui.Fantasma, ui.TallaXS)
	b.Rotulo = a.T.T("inbox.prefsKindsOf", i18n.Vars{"app": nombre})
	b.TamIcono = iconoPorTipo
	ts := &tiposDeOrigen{boton: b, guia: canvas.NewRectangle(nil)}
	for _, f := range filas {
		c := ui.NuevoConmutador(a.T.T("inbox.prefsKind."+f.ID, nil), func(recibir bool) {
			if a.AlSilenciarFila != nil {
				a.AlSilenciarFila(origen, f, !recibir)
			}
		})
		ts.filas = append(ts.filas, &filaDeTipos{fila: f, interruptor: c})
	}
	return ts
}

// rehacerTipos pone el «Por tipo» de un origen en su estado.
func (r *avisosRenderer) rehacerTipos(origen string, v tema.Variante) {
	a, ts := r.a, r.tipos[origen]
	if ts == nil {
		return
	}
	ts.boton.IconoDetras = iconos.ChevronAbajo
	if a.tiposAbiertos[origen] {
		ts.boton.IconoDetras = iconos.ChevronArriba
	}
	ts.boton.Refresh()
	ts.guia.FillColor = tema.Color("border", v)
	for _, f := range ts.filas {
		clave := claveDeFila(origen, f.fila)
		f.nota = nil
		f.interruptor.Encendido = f.fila.Critico || !FilaSilenciada(a.Reglas, origen, f.fila.Tipos)
		if f.fila.Critico {
			f.nota = ui.NuevoParrafo(a.T.T("inbox.prefsKindCritical", nil), tema.TextoSM, ui.Normal, "text-muted", v)
		} else if a.FalloRegla[clave] {
			f.nota = ui.NuevoParrafo(a.T.T("inbox.prefsSaveError", nil), tema.TextoXS, ui.Normal, "danger-text", v)
		}
		if f.fila.Critico || a.GuardandoRegla[clave] {
			f.interruptor.Disable()
		} else {
			f.interruptor.Enable()
		}
	}
}

// objetosDeTipos son los de un origen, en el orden en que se recorren con el tabulador.
func (r *avisosRenderer) objetosDeTipos(origen string) []fyne.CanvasObject {
	ts := r.tipos[origen]
	if ts == nil {
		return nil
	}
	out := []fyne.CanvasObject{ts.boton}
	if !r.a.tiposAbiertos[origen] {
		return out
	}
	out = append(out, ts.guia)
	for _, f := range ts.filas {
		out = append(out, f.interruptor)
		if f.nota != nil {
			out = append(out, f.nota)
		}
	}
	return out
}

// colocarTipos pone el «Por tipo» de un origen bajo su interruptor y devuelve lo que
// ocupa, con el hueco de encima; con `mover` a false solo mide.
func (r *avisosRenderer) colocarTipos(origen string, x, y, ancho float32, mover bool) float32 {
	ts := r.tipos[origen]
	if ts == nil {
		return 0
	}
	y0 := y
	y += SangriaFalloRegla
	x, ancho = x+SangriaTipos, max(0, ancho-SangriaTipos)
	b := ts.boton.MinSize()
	if mover {
		ts.boton.Move(fyne.NewPos(x, y))
		ts.boton.Resize(b)
	}
	y += b.Height
	if !r.a.tiposAbiertos[origen] {
		return y - y0
	}
	y += SangriaFalloRegla
	desde := y
	fx, fancho := x+tema.Borde+SangriaFilaDeTipos, max(0, ancho-tema.Borde-SangriaFilaDeTipos)
	for i, f := range ts.filas {
		if i > 0 {
			y += HuecoFilasDeTipos
		}
		w := min(f.interruptor.MinSize().Width, fancho)
		h := f.interruptor.AltoPara(w)
		if mover {
			f.interruptor.Move(fyne.NewPos(fx, y))
			f.interruptor.Resize(fyne.NewSize(w, h))
		}
		y += h
		if f.nota == nil {
			continue
		}
		// `ps-11.5 gap-0.5` la de los críticos; `gap-1`, sin sangría, el fallo.
		sangria, hueco := float32(0), SangriaFalloRegla
		if f.fila.Critico {
			sangria, hueco = SangriaNotaFija, HuecoNotaFija
		}
		hn := ui.AltoParrafo(f.nota, max(0, fancho-sangria))
		if mover {
			f.nota.Move(fyne.NewPos(fx+sangria, y+hueco))
			f.nota.Resize(fyne.NewSize(max(0, fancho-sangria), hn))
		}
		y += hueco + hn
	}
	if mover {
		ts.guia.Move(fyne.NewPos(x, desde))
		ts.guia.Resize(fyne.NewSize(tema.Borde, y-desde))
	}
	return y - y0
}
