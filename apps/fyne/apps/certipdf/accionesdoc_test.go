// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

const suma = `AFSimple_Calculate\("SUM", new Array\("a"\)\);`

// pdfConAcciones es una hoja con esos sitios puestos en ella y lo demás de su catálogo; tras la
// hoja van los objetos 5, 6…, que son esos.
func pdfConAcciones(catalogo string, puestos ...string) []byte {
	var annots strings.Builder
	for i := range puestos {
		fmt.Fprintf(&annots, "%d 0 R ", 5+i)
	}
	return pdfDeObjetos(append([]string{
		"<< /Type /Catalog /Pages 2 0 R " + catalogo + " >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Annots [" + annots.String() + "] >>",
	}, puestos...))
}

func enlaceA(accion string) string {
	return "<< /Type /Annot /Subtype /Link /P 4 0 R /Rect [100 500 300 520] /A << " + accion + " >> >>"
}

// conDeTodo tiene un guion al abrirse, una web, un programa y un total.
func conDeTodo() []byte {
	const campo = "<< /Type /Annot /Subtype /Widget /FT /Tx /P 4 0 R /Rect [100 %d 300 %d] /T (%s) %s >>"
	return pdfConAcciones(
		`/OpenAction << /S /JavaScript /JS (app.launchURL\("http://a.example"\);\nthis.print\(\);) >> /AcroForm << /Fields [7 0 R 8 0 R] /CO [8 0 R] >>`,
		enlaceA("/S /URI /URI (http://b.example/uno)"),
		enlaceA("/S /Launch /F (cmd.exe)"),
		fmt.Sprintf(campo, 400, 420, "a", "/V (7)"),
		fmt.Sprintf(campo, 300, 320, "total", "/AA << /C << /S /JavaScript /JS ("+suma+") >> >>"))
}

func conAcciones(t *testing.T, datos []byte) (*Pantalla, *panelAcciones, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, datos)
	if len(p.panel.tira()) != len(tiraDelPanel(p.Contenido)) {
		t.Error("sin pedirlas, ya hay una pestaña")
	}
	fyne.DoAndWait(func() { p.abrirDialogo(DialogoHerramientas) })
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Ver las acciones") })
	alDiaLasAcciones(t, p)
	return p, p.panel.accionesP, d, w
}

func alDiaLasAcciones(t *testing.T, p *Pantalla) {
	t.Helper()
	hasta(t, func() bool {
		a := p.panel.accionesP
		return !p.Trabajando && a != nil && !a.leyendo && a.de == p.Contenido
	})
}

// seQuitan hace eso y espera a la lista de después.
func seQuitan(t *testing.T, p *Pantalla, f func()) {
	t.Helper()
	antes := p.Contenido
	fyne.DoAndWait(f)
	hasta(t, func() bool { return p.Contenido != antes || p.Error != "" })
	alDiaLasAcciones(t, p)
}

// la es la primera de ese tipo.
func (a *panelAcciones) la(t *testing.T, tipo string) motor.AccionDelDocumento {
	t.Helper()
	i := slices.IndexFunc(a.informe.Acciones, func(x motor.AccionDelDocumento) bool { return x.Tipo == tipo })
	if i < 0 {
		t.Fatalf("no hay ninguna %s en %+v", tipo, a.informe.Acciones)
	}
	return a.informe.Acciones[i]
}

func (a *panelAcciones) marcar(nombre string) *casillaNativa {
	c := a.mandos.puestos[nombre].(*casillaNativa)
	fyne.DoAndWait(c.AlPulsar)
	return c
}

func (a *panelAcciones) pie(nombre string) *Accion { return a.mandos.puestos[nombre].(*Accion) }

func (a *panelAcciones) tipos() []string {
	out := make([]string, len(a.informe.Acciones))
	for i, x := range a.informe.Acciones {
		out[i] = x.Tipo
	}
	slices.Sort(out)
	return out
}

func TestLasAccionesSeCuentanTalCual(t *testing.T) {
	p, a, _, _ := conAcciones(t, conDeTodo())
	for _, x := range []string{
		"Acciones: 4. Se hacen solas: 1.", "Se hacen solas", "Guiones", "Direcciones web", "Programas y ficheros",
		"Documento · Al abrir el documento", "Enlace · Página 2 · Al pulsarlo", "http://b.example/uno", "cmd.exe",
		"Campo · total · Página 2 · Al calcular", "Se aplica al rellenar, sin ejecutarla.",
	} {
		if !diceElPanel(p, x) {
			t.Errorf("no dice «%s»", x)
		}
	}
	if diceElPanel(p, "Lo demás") || diceElPanel(p, "Formularios que se envían") {
		t.Error("enseña grupos sin nada")
	}
	// Lo que hace, con palabras, y lo que conviene mirar dos veces, en ámbar.
	insignias := map[string]ui.Tono{}
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.Insignia:
			insignias[x.Texto] = x.Tono
		case *ui.Enlace:
			t.Errorf("hay un enlace: %q", x.Texto)
		}
	})
	if tono, hay := insignias["Imprime"]; !hay || tono != ui.InsigniaNeutra || insignias["Sale a internet"] != ui.InsigniaAviso || insignias["Pone algo en marcha"] != ui.InsigniaAviso {
		t.Errorf("las insignias son %v", insignias)
	}
	// El código, tal cual y como texto; se copia entero, y no se puede cambiar.
	guion := a.la(t, "JavaScript")
	if a.mandos.puestos["guion "+guion.ID] != nil {
		t.Error("el código está desplegado sin pedirlo")
	}
	f := a.mandos.puestos["codigo "+guion.ID].(*filaDeProblema)
	if f.Nombre != "Código: JavaScript · Documento · Al abrir el documento" {
		t.Errorf("el código se anuncia %q", f.Nombre)
	}
	fyne.DoAndWait(f.AlPulsar)
	const codigo = "app.launchURL(\"http://a.example\");\nthis.print();"
	letra := a.mandos.puestos["guion "+guion.ID].(*ui.AreaTexto)
	fyne.DoAndWait(func() { letra.TypedRune('x') })
	if letra.Texto() != codigo || letra.Filas != 3 {
		t.Errorf("enseña %q en %d renglones", letra.Texto(), letra.Filas)
	}
	fyne.DoAndWait(a.pie("copiar " + guion.ID).AlPulsar)
	if got := fyne.CurrentApp().Clipboard().Content(); got != codigo || a.copiada != guion.ID {
		t.Errorf("copia %q", got)
	}
	// Ir a su sitio solo lleva la página, y lo enmarca mientras el panel está abierto.
	web := a.la(t, "URI")
	fyne.DoAndWait(a.pie("ver " + web.ID).AlPulsar)
	if r := enmarcado(p, 2); p.PaginaActual != 2 || r == nil || *r != (Rect{98, 498, 302, 522}) {
		t.Errorf("en la página %d enmarca %v", p.PaginaActual, r)
	}
	if a.mandos.puestos["ver "+guion.ID] != nil {
		t.Error("ofrece ir a la página de lo que no está en ninguna")
	}
	fyne.DoAndWait(func() { p.panel.Abrir(PanelPaginas) })
	if enmarcado(p, 2) != nil {
		t.Error("con otro panel, el marco sigue")
	}
}

func TestSeQuitanLasElegidas(t *testing.T) {
	p, a, d, w := conAcciones(t, conDeTodo())
	hasta(t, func() bool { return p.imagenes[1] != nil })
	dibujada := p.imagenes[1]
	if b := a.pie("quitar"); !b.Inerte || b.Texto != "Quitar las elegidas (0)" {
		t.Errorf("sin elegir nada: %q, inerte %v", b.Texto, b.Inerte)
	}
	programa := a.la(t, "Launch")
	if c := a.marcar("accion " + programa.ID); c.Nombre != "Abrir un programa o un fichero · Enlace · Página 2 · Al pulsarlo" {
		t.Errorf("la casilla se anuncia %q", c.Nombre)
	}
	a.marcar("todas pdf.actions.doc.group.web")
	web := a.la(t, "URI")
	if !a.elegidas[web.ID] || !a.mandos.puestos["accion "+web.ID].(*casillaNativa).marcada || a.pie("quitar").Texto != "Quitar las elegidas (2)" {
		t.Errorf("elegidas %v, y el botón dice %q", a.elegidas, a.pie("quitar").Texto)
	}
	a.marcar("todas pdf.actions.doc.group.web")
	if a.elegidas[web.ID] {
		t.Error("el grupo no se deja sin elegir")
	}
	seQuitan(t, p, a.pie("quitar").AlPulsar)
	if got := a.tipos(); !slices.Equal(got, []string{"JavaScript", "JavaScript", "URI"}) || d.versiones("opaco-1") != 2 {
		t.Fatalf("quedan %v en la versión %d: %q", got, d.versiones("opaco-1"), p.Error)
	}
	if len(a.elegidas) != 0 || p.imagenes[1] != dibujada {
		t.Error("lo elegido sigue, o la página se ha vuelto a dibujar")
	}
	// Una cuenta que aquí sí se hace: se avisa, y decir que no la deja.
	fyne.DoAndWait(a.pie("quitar js").AlPulsar)
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Cancelar") })
	if p.Trabajando || d.versiones("opaco-1") != 2 {
		t.Error("ha dicho que no, y lo quita")
	}
	fyne.DoAndWait(a.pie("quitar js").AlPulsar)
	seQuitan(t, p, func() { pulsarElDe(t, w, "Quitar") })
	if got := a.tipos(); !slices.Equal(got, []string{"URI"}) || a.mandos.puestos["quitar js"] != nil {
		t.Errorf("quedan %v: %q", got, p.Error)
	}
}

// Si el documento ya no es el que se leyó, se dice y se vuelve a leer.
func TestLasAccionesDeOtraVersionSeReleen(t *testing.T) {
	p, a, d, _ := conAcciones(t, conDeTodo())
	i := slices.IndexFunc(a.informe.Acciones, func(x motor.AccionDelDocumento) bool { return x.Tipo == "URI" })
	a.informe.Acciones[i].ID = "de-antes"
	fyne.DoAndWait(func() { a.elegir(a.informe.Acciones[i:i+1], true); a.quitarElegidas() })
	hasta(t, func() bool { return !p.Trabajando && !a.leyendo && p.Error != "" })
	if !strings.HasPrefix(p.Error, "El documento ha cambiado desde que se leyeron sus acciones.") || d.versiones("opaco-1") != 1 {
		t.Errorf("dice %q", p.Error)
	}
	if a.la(t, "URI").ID == "de-antes" || len(a.elegidas) != 0 {
		t.Error("no se ha vuelto a leer")
	}
	// Otro fallo no borra lo elegido.
	fyne.DoAndWait(func() { a.elegir(a.informe.Acciones[:1], true) })
	turno := a.turno
	a.trasFallar(&api.Error{Status: 422, Body: `{"code":"pdf_actions_none"}`})
	if a.turno != turno || len(a.elegidas) != 1 {
		t.Error("cualquier fallo vuelve a leer")
	}
}

func TestQuitarAccionesDeUnFirmadoPregunta(t *testing.T) {
	p, a, d, w := conAcciones(t, conUnaFirma(t, conDeTodo()))
	fyne.DoAndWait(func() { a.elegir([]motor.AccionDelDocumento{a.la(t, "URI")}, true); a.quitarElegidas() })
	pregunta := func() { hasta(t, func() bool { return !p.Trabajando && w.Canvas().Overlays().Top() != nil }) }
	pregunta()
	fyne.DoAndWait(func() { pulsarElDe(t, w, p.t("ui.cancel")) })
	if d.versiones("opaco-1") != 1 || len(a.elegidas) != 1 {
		t.Fatal("ha dicho que no, y algo ha cambiado")
	}
	fyne.DoAndWait(a.pie("quitar").AlPulsar)
	pregunta()
	seQuitan(t, p, func() { pulsarElDe(t, w, p.t("pdf.signatures.invalidate.apply")) })
	if slices.Contains(a.tipos(), "URI") {
		t.Errorf("no la quita: %q", p.Error)
	}
}

func TestSinAccionesSeDice(t *testing.T) {
	p, a, _, _ := conAcciones(t, pdfConAcciones("", enlaceA("/S /GoTo /D [3 0 R /Fit]")))
	if !diceElPanel(p, "Este documento no hace nada por su cuenta.") || !diceElPanel(p, "Enlaces y marcadores que solo llevan a otra parte del documento: 1.") {
		t.Errorf("con %+v no lo dice", a.informe)
	}
	if a.mandos.puestos["quitar"] != nil {
		t.Error("ofrece quitar lo que no hay")
	}
}

// Un grupo con cientos va plegado y se enseña por partes; elegirlo son todas.
func TestUnGrupoLargoSeEnsenaPorPartes(t *testing.T) {
	puestos := make([]string, 130)
	for i := range puestos {
		puestos[i] = enlaceA(fmt.Sprintf("/S /URI /URI (http://b.example/%d)", i))
	}
	p, a, _, _ := conAcciones(t, pdfConAcciones("", puestos...))
	cuantas := func() (n int) {
		for nombre := range a.mandos.puestos {
			if strings.HasPrefix(nombre, "accion ") {
				n++
			}
		}
		return n
	}
	f := a.mandos.puestos["grupo 0"].(*filaDeProblema)
	if cuantas() != 0 || f.Nombre != "Direcciones web · 130" {
		t.Errorf("empieza con %d a la vista de %q", cuantas(), f.Nombre)
	}
	fyne.DoAndWait(f.AlPulsar)
	mas := a.pie("mas pdf.actions.doc.group.web")
	if cuantas() != 100 || mas.Texto != "Enseñar 30 más" {
		t.Errorf("al abrirlo se ven %d, y luego %q", cuantas(), mas.Texto)
	}
	a.marcar("todas pdf.actions.doc.group.web")
	if a.pie("quitar").Texto != "Quitar las elegidas (130)" {
		t.Errorf("el grupo elige: %q", a.pie("quitar").Texto)
	}
	fyne.DoAndWait(mas.AlPulsar)
	if cuantas() != 130 || a.mandos.puestos["mas pdf.actions.doc.group.web"] != nil {
		t.Errorf("con más se ven %d", cuantas())
	}
	a.informe.Total = 6000
	fyne.DoAndWait(a.rehacer)
	if !diceElPanel(p, "Se enseñan 130 de 6000.") && !diceElPanel(p, "Se enseñan 130 de 6.000.") {
		t.Error("no dice que hay más de las que enseña")
	}
}

// Lo que lleva JavaScript se avisa en «Proteger», y desde ahí se va a verlo.
func TestDesdeProtegerSeVenLasAcciones(t *testing.T) {
	p, _, w := abrirDeVerdad(t, conDeTodo())
	fyne.DoAndWait(func() { p.abrirDialogo(DialogoProteger) })
	fyne.DoAndWait(func() { pulsarElDe(t, w, "Ver las acciones") })
	alDiaLasAcciones(t, p)
	if p.dialogo != nil || p.panel.on != PanelAcciones {
		t.Error("no lleva al panel")
	}
}

func TestLasAccionesEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, a, _, w := conAcciones(t, conDeTodo())
	fyne.DoAndWait(func() { w.Resize(fyne.NewSize(390, 844)); p.abrirAcciones() })
	guion := a.la(t, "JavaScript")
	fyne.DoAndWait(a.mandos.puestos["codigo "+guion.ID].(*filaDeProblema).AlPulsar)
	for nombre, x := range a.mandos.puestos {
		if h := x.MinSize().Height; h < 44 && x.Size().Height < 44 {
			t.Errorf("%s mide %g", nombre, h)
		}
	}
	fyne.DoAndWait(a.pie("ver " + a.la(t, "URI").ID).AlPulsar)
	if p.PanelAbierto || enmarcado(p, 2) == nil {
		t.Error("el panel sigue delante, o no se enmarca")
	}
}

func TestDondeEstaYCuandoOcurre(t *testing.T) {
	_, a, _, _ := conAcciones(t, conDeTodo())
	for quiere, x := range map[string]motor.AccionDelDocumento{
		"Campo · total · Página 1 · Al calcular": {Donde: "campo", Nombre: "total", Evento: "calcular"},
		"XFA · Al abrir el documento":            {Donde: "xfa", Evento: "abrir", Pagina: -1},
	} {
		if dice := a.dondeYCuando(x); dice != quiere {
			t.Errorf("dice %q, y es %q", dice, quiere)
		}
	}
}

func TestCadaAccionEnSuGrupo(t *testing.T) {
	t.Parallel()
	tipos := strings.Fields("Trans FormCalc Launch URI SubmitForm GoToR JavaScript ImportData GoToE Thread Inventada")
	todas := append(make([]motor.AccionDelDocumento, 0, len(tipos)+2), motor.AccionDelDocumento{Tipo: "URI", Sola: true}, motor.AccionDelDocumento{})
	for _, tipo := range tipos {
		todas = append(todas, motor.AccionDelDocumento{Tipo: tipo})
	}
	grupos := enGrupos(todas)
	sale := make([]string, 0, len(grupos))
	for _, g := range grupos {
		tipos := []string{strings.TrimPrefix(g.clave, "pdf.actions.doc.group.")}
		for _, x := range g.acciones {
			tipos = append(tipos, x.Tipo)
		}
		sale = append(sale, strings.Join(tipos, " "))
	}
	if got := strings.Join(sale, "\n"); got != "auto URI\nscripts FormCalc JavaScript\nweb URI\nforms SubmitForm\nfiles Launch GoToR ImportData GoToE Thread\nother  Trans Inventada" {
		t.Errorf("sale\n%s", got)
	}
}

// Los códigos son los del motor y se cuentan como en la web.
func TestLasAccionesSeCuentanComoEnLaWeb(t *testing.T) {
	t.Parallel()
	web := webref.Read(t, "apps/frontend/packages/office/src/pdf/accionesDelDocumento.ts")
	par := regexp.MustCompile(`(?m)^ {2}'?([\w-]+)'?: \[?'([\w.]+)'(, true)?`)
	suyos := map[string]string{}
	for _, m := range par.FindAllStringSubmatch(web, -1) {
		suyos[m[1]] = m[2] + m[3]
	}
	nuestros := map[string]string{}
	for _, tabla := range []map[string]string{tiposDeAccion, sitiosDeAccion, cuandoOcurre} {
		for k, v := range tabla {
			nuestros[k] = v
		}
	}
	for k, v := range loQueHace {
		nuestros[k] = v.clave
		if v.ojo {
			nuestros[k] += ", true"
		}
	}
	for k, v := range nuestros {
		if suyos[k] != v {
			t.Errorf("%s es %q aquí y %q en la web", k, v, suyos[k])
		}
	}
	if len(suyos) != len(nuestros) {
		t.Errorf("la web tiene %d, y aquí hay %d", len(suyos), len(nuestros))
	}
	// Y los del motor tienen todos su texto.
	fuente := webref.Read(t, "apps/nucleo/pdf/pdfacciones.go")
	for _, m := range regexp.MustCompile(`(?m)"[A-Za-z]+": +"([a-z]+(?:-[a-z]+)*)"|^\thace\w+ += "([a-z]+)"|^\taccionDe\w* += "([a-z]+)"`).FindAllStringSubmatch(fuente, -1) {
		codigo := m[1] + m[2] + m[3]
		if nuestros[codigo] == "" && codigo != "xfa" && codigo != "pagina" { // la página se dice por su número
			t.Errorf("%q no tiene texto", codigo)
		}
	}
}
