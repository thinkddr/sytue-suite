// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// hojas es un PDF con esas páginas; cada una, sus renglones.
func hojas(paginas ...string) []byte {
	w := pdfsimple.Nuevo()
	for i, p := range paginas {
		if i > 0 {
			w.NuevaPagina()
		}
		for _, renglon := range strings.Split(p, "\n") {
			if renglon != "" {
				w.Texto(renglon, "F1", 12)
			}
		}
	}
	return w.Bytes()
}

const (
	contratoDeAntes = "Contrato de arrendamiento de la nave\nLa renta mensual es de 1200 euros\nEl plazo es de cinco prorrogables"
	contratoDeAhora = "Contrato de arrendamiento de la nave\nLa renta mensual es de 1300 euros\nEl plazo es de cinco prorrogables"
)

// comparado es la vista de comparar el abierto con ese otro.
func comparado(t *testing.T, p *Pantalla, x *comparador) *vistaComparada {
	t.Helper()
	fyne.DoAndWait(func() {
		p.compararCon(x, func(v *vistaComparada, err error) {
			if err != nil {
				t.Errorf("no se compara: %v", err)
				return
			}
			p.ponerComparada(v)
		})
	})
	return comparadaPuesta(t, p)
}

func comparadaPuesta(t *testing.T, p *Pantalla) *vistaComparada {
	t.Helper()
	hasta(t, func() bool { return p.comparada != nil || t.Failed() })
	if t.Failed() {
		t.FailNow()
	}
	quieta(t, p.comparada)
	return p.comparada
}

// quieta espera a que no quede nada por llegar.
func quieta(t *testing.T, v *vistaComparada) {
	t.Helper()
	hasta(t, func() bool {
		for _, d := range v.paginas.dibujos {
			for n := range d.quiero {
				if d.enVuelo || d.falta(n) {
					return false
				}
			}
		}
		e := v.visual
		if !v.enVisual || e.fallo {
			return true
		}
		if e.res == nil {
			return false
		}
		for _, x := range e.paginas {
			if x.cargando {
				return false
			}
		}
		return true
	})
}

// dosPuestos abre el primero y lo compara con el segundo, que está en su misma carpeta.
func dosPuestos(t *testing.T, a, b []byte) (*vistaComparada, *driveDePrueba, fyne.Window) {
	t.Helper()
	p, d, w := abrirDeVerdad(t, a)
	p.Atajos(w.Canvas())
	d.meter("Otro.pdf", b)
	x := &comparador{abierto: p.doc}
	x.turno.ruta = "/Nóminas/Otro.pdf"
	return comparado(t, p, x), d, w
}

func enFrases(v *vistaComparada) (out []string) {
	for i := range v.k.cambios {
		out = append(out, v.k.cambios[i].enUnaFrase(v.p.t))
	}
	return out
}

func compararDesdeElMenu(t *testing.T, p *Pantalla) *dialogoAbierto {
	t.Helper()
	fyne.DoAndWait(func() { p.abrirDialogo(DialogoComparar) })
	if p.dialogo == nil {
		t.Fatal("no se abre")
	}
	return p.dialogo
}

func esperarElFallo(t *testing.T, a *dialogoAbierto) string {
	t.Helper()
	hasta(t, func() bool { return a.fallo != "" })
	return a.fallo
}

// ---- El diálogo ----

func TestCompararConUnaRuta(t *testing.T) {
	p, d, w := abrirDeVerdad(t, hojas(contratoDeAntes))
	d.meter("Otro.pdf", hojas(contratoDeAhora))
	a := compararDesdeElMenu(t, p)
	if !a.botonAplicar.Inerte {
		t.Error("sin decir con cuál, se puede comparar")
	}
	entradaDe(t, a, p.t("pdf.dialog.comparar.path")).PonerTexto(" /Nóminas/Otro.pdf ")
	pulsarDelPie(t, a)
	v := comparadaPuesta(t, p)
	if p.dialogo != nil || w.Canvas().Overlays().Top() != nil {
		t.Error("el diálogo se queda encima")
	}
	if got := enFrases(v); !slices.Equal(got, []string{"Cambiado: 1200 → 1300"}) {
		t.Errorf("cambia %q", got)
	}
	if got := v.seLlaman(); got != [2]string{"Contrato.pdf", "Otro.pdf"} {
		t.Errorf("se llaman %q", got)
	}
	if d.versiones("opaco-1") != 1 || len(d.nombres()) != 2 {
		t.Error("al comparar se ha guardado algo")
	}
}

func TestLoQueNoSePuedeCompararSeDiceYSeCorrige(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, hojas(contratoDeAntes))
	d.meter("Otro.pdf", hojas(contratoDeAhora))
	d.meter("roto.pdf", []byte("esto no es un PDF"))
	perdido := d.meter("perdido.pdf", nil)
	delete(d.contenido, perdido.ID)
	a := compararDesdeElMenu(t, p)
	ruta := entradaDe(t, a, p.t("pdf.dialog.comparar.path"))
	for nombre, quiero := range map[string]string{
		"no está.pdf": "No se ha podido leer el otro documento.",
		"perdido.pdf": "No se ha podido leer el otro documento.",
		"roto.pdf":    "Este fichero no es un PDF. Comprueba que es el documento que querías abrir.",
	} {
		ruta.PonerTexto("/Nóminas/" + nombre)
		if a.fallo != "" {
			t.Errorf("sigue diciendo %q de la de antes", a.fallo)
		}
		pulsarDelPie(t, a)
		if got := esperarElFallo(t, a); got != quiero {
			t.Errorf("%s: %q; quiero %q", nombre, got, quiero)
		}
		if p.dialogo != a || ruta.Texto() != "/Nóminas/"+nombre {
			t.Fatal("se cierra, o se pierde lo escrito")
		}
	}
	ruta.PonerTexto("/Nóminas/Otro.pdf")
	pulsarDelPie(t, a)
	comparadaPuesta(t, p)
}

func TestPideLaContrasenaDelOtro(t *testing.T) {
	p, d, w := abrirDeVerdad(t, hojas(contratoDeAntes))
	d.meter("Otro.pdf", conContrasena(t, hojas(contratoDeAhora), "suya"))
	d.meter("Libre.pdf", hojas(contratoDeAhora))
	a := compararDesdeElMenu(t, p)
	rotulo := p.t("pdf.compare.password")
	hayCampo := func() bool {
		return slices.ContainsFunc(objetosDe(a.cuerpo), func(o fyne.CanvasObject) bool { e, ok := o.(*ui.Entrada); return ok && e.Rotulo == rotulo })
	}
	if hayCampo() {
		t.Error("la pide antes de saber si la tiene")
	}
	ruta := entradaDe(t, a, p.t("pdf.dialog.comparar.path"))
	ruta.PonerTexto("/Nóminas/Otro.pdf")
	pulsarDelPie(t, a)
	hasta(t, hayCampo)
	clave := entradaDe(t, a, rotulo)
	if a.fallo != "" || !a.botonAplicar.Inerte || w.Canvas().Focused() != fyne.Focusable(clave) {
		t.Errorf("al pedirla: fallo %q, apagado %v, foco en %T", a.fallo, a.botonAplicar.Inerte, w.Canvas().Focused())
	}
	clave.PonerTexto("otra")
	pulsarDelPie(t, a)
	if got := esperarElFallo(t, a); got != p.t("sheet.msg.wrongPassword") || clave.Texto() != "" {
		t.Errorf("si no es: %q, y queda escrito %q", got, clave.Texto())
	}
	// Con otro documento, la contraseña era del de antes.
	ruta.PonerTexto("/Nóminas/Libre.pdf")
	if hayCampo() || a.fallo != "" {
		t.Error("al cambiar de documento sigue pidiéndola")
	}
	ruta.PonerTexto("/Nóminas/Otro.pdf")
	pulsarDelPie(t, a)
	hasta(t, hayCampo)
	entradaDe(t, a, rotulo).PonerTexto("suya")
	pulsarDelPie(t, a)
	v := comparadaPuesta(t, p)
	for _, d := range v.paginas.dibujos {
		if x := d.hechos[1]; x == nil || x.img == nil {
			t.Error("falta el dibujo de uno")
		}
	}
}

// Cada uno con la suya; sin decir ninguna, vale la del abierto.
func TestCompararDosConContrasenasDistintas(t *testing.T) {
	antes, ahora := hojas(contratoDeAntes), hojas(contratoDeAhora)
	for nombre, x := range map[string]struct{ suya, escrita string }{
		"distintas": {"suya", "suya"}, "la misma": {"mía", ""},
	} {
		t.Run(nombre, func(t *testing.T) {
			p, d, _ := abrirDeVerdad(t, antes)
			p.doc.mu.Lock()
			p.doc.datos, p.doc.clave = conContrasena(t, antes, "mía"), "mía"
			p.doc.mu.Unlock()
			d.meter("Otro.pdf", conContrasena(t, ahora, x.suya))
			con := &comparador{abierto: p.doc, clave: x.escrita}
			con.turno.ruta = "/Nóminas/Otro.pdf"
			v := comparado(t, p, con)
			if got := enFrases(v); !slices.Equal(got, []string{"Cambiado: 1200 → 1300"}) {
				t.Errorf("cambia %q", got)
			}
			for i, d := range v.paginas.dibujos {
				if x := d.hechos[1]; x == nil || x.img == nil {
					t.Errorf("falta el dibujo del %d", i)
				}
			}
			// La copia comentada sigue con la contraseña del que se comenta.
			guardada(t, v)
			nombre, datos := loUltimo(d)
			if nombre != "Otro (cambios comentados).pdf" {
				t.Fatalf("guarda %q", nombre)
			}
			if _, err := motor.LeerPDFConClave(datos, ""); err == nil {
				t.Error("la copia ha perdido la contraseña")
			}
			if doc, err := motor.LeerPDFConClave(datos, x.suya); err != nil || len(doc.AnotacionesDelDocumento()) == 0 {
				t.Errorf("la copia no se abre con la suya, o no lleva comentarios: %v", err)
			}
		})
	}
}

func TestCompararConUnoDelEquipo(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, hojas(contratoDeAntes))
	uno := filepath.Join(t.TempDir(), "de casa.pdf")
	if err := os.WriteFile(uno, hojas(contratoDeAhora), 0o600); err != nil {
		t.Fatal(err)
	}
	antes := elegirVariosPDF
	defer func() { elegirVariosPDF = antes }()
	elegirVariosPDF = func(string) ([]string, error) { return []string{uno}, nil }
	a := compararDesdeElMenu(t, p)
	ruta := entradaDe(t, a, p.t("pdf.dialog.comparar.path"))
	ruta.PonerTexto("/Nóminas/x.pdf")
	pulsarElegir := func() {
		for _, x := range accionesDe(objetosDe(a.cuerpo)) {
			if strings.Contains(x[0].Texto+x[0].Nombre, p.t("pdf.open.pick")) {
				x[0].AlPulsar()
				return
			}
		}
		t.Fatal("no se puede elegir uno del equipo")
	}
	pulsarElegir()
	hasta(t, func() bool { return !a.botonAplicar.Inerte && ruta.Texto() == "" })
	pulsarDelPie(t, a)
	v := comparadaPuesta(t, p)
	if got := v.seLlaman(); got != [2]string{"Contrato.pdf", "de casa.pdf"} {
		t.Errorf("se llaman %q", got)
	}
	// Su copia comentada se queda junto al abierto: de su carpeta no se sabe si se puede escribir.
	guardada(t, v)
	if nombre, _ := loUltimo(d); nombre != "de casa (cambios comentados).pdf" || v.guarda.ruta != "/Nóminas/de casa (cambios comentados).pdf" {
		t.Errorf("guarda %q en %q", nombre, v.guarda.ruta)
	}
}

func TestDejarDeComparar(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, hojas(contratoDeAntes))
	otro := d.meter("Otro.pdf", hojas(contratoDeAhora))
	bajando, seguir := make(chan struct{}, 8), make(chan struct{})
	var fuera atomic.Int32
	d.alBajar = func(id string) {
		if id == otro.ID {
			bajando <- struct{}{}
			<-seguir
			fuera.Add(1)
		}
	}
	a := compararDesdeElMenu(t, p)
	entradaDe(t, a, p.t("pdf.dialog.comparar.path")).PonerTexto("/Nóminas/Otro.pdf")
	pulsarDelPie(t, a)
	<-bajando
	parar := botonesDe(objetosDe(a.pie))[p.t("pdf.autoscroll.stop")]
	if parar == nil {
		t.Fatal("no se puede parar")
	}
	fyne.DoAndWait(func() { test.Tap(parar) })
	if p.dialogo != a || a.botonAplicar.Inerte || entradaDe(t, a, p.t("pdf.dialog.comparar.path")).Texto() != "/Nóminas/Otro.pdf" {
		t.Error("al parar no vuelve a lo que se había puesto")
	}
	// Y cerrando el diálogo mientras se compara.
	fyne.DoAndWait(func() { pulsarDelPie(t, a) })
	<-bajando
	fyne.DoAndWait(func() { a.dlg.AlCerrar() })
	if p.dialogo != nil {
		t.Error("no se cierra")
	}
	close(seguir)
	hasta(t, func() bool { return fuera.Load() == 2 })
	esperarPasos(t)
	if p.comparada != nil || a.fallo != "" {
		t.Error("lo que se dejó llega igual")
	}
}

// esperarPasos deja terminar lo que hubiera pendiente de contestar.
func esperarPasos(t *testing.T) {
	t.Helper()
	n := 0
	hasta(t, func() bool { n++; return n > 20 })
}

// ---- Lo que se firmó ----

// firmadoYCambiado es uno firmado al que después le han puesto un comentario.
func firmadoYCambiado(t *testing.T) []byte {
	t.Helper()
	suyo := conUnaFirma(t, hojas(contratoDeAntes))
	out := anotado(t, suyo, []motor.Anotacion{{Tipo: motor.AnotNota, Pagina: 0, Rect: [4]float64{100, 100, 120, 120}, Texto: "Ojo con esto"}}, nil)
	if !strings.HasPrefix(string(out), string(suyo)) {
		t.Fatal("al ponerle el comentario se ha vuelto a escribir entero")
	}
	return out
}

func TestCompararConLoQueSeFirmo(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, conUnaFirma(t, hojas(contratoDeAntes)))
	a := compararDesdeElMenu(t, p)
	firmadas := func(a *dialogoAbierto) (out []*Accion) {
		for _, x := range accionesDe(objetosDe(a.cuerpo)) {
			if strings.HasPrefix(x[0].Texto, "Ada") {
				out = append(out, x[0])
			}
		}
		return out
	}
	if len(firmadas(a)) != 0 {
		t.Error("ofrece comparar con una firma que lo cubre todo")
	}
	a.cerrar()

	p, d, _ := abrirDeVerdad(t, firmadoYCambiado(t))
	a = compararDesdeElMenu(t, p)
	f := firmadas(a)
	if len(f) != 1 {
		t.Fatalf("hay %d", len(f))
	}
	fyne.DoAndWait(f[0].AlPulsar)
	v := comparadaPuesta(t, p)
	if got := enFrases(v); !slices.Equal(got, []string{"Añadido · Comentario: Ojo con esto"}) {
		t.Errorf("cambia %q", got)
	}
	if got := v.seLlaman(); got != [2]string{"Lo que se firmó", "Contrato.pdf"} || v.titulo() != "Ver qué ha cambiado" {
		t.Errorf("se llaman %q, y la vista, %q", got, v.titulo())
	}
	for _, o := range objetosDe(v.raiz) {
		if o == fyne.CanvasObject(v.intercambia) {
			t.Error("lo que se firmó se puede poner el segundo")
		}
	}
	if len(v.paginasDe(elPrimero)) != 1 || v.paginasDe(elPrimero)[0].Alto == 0 || v.paginas.dibujos[1].hechos[1] == nil || v.paginas.dibujos[1].hechos[1].img == nil {
		t.Error("no se ven las páginas de lo que se firmó")
	}
	if n := len(v.paginas.filas[0][0].marcas); n != 0 {
		t.Errorf("en lo que se firmó, %d marcas", n)
	}
	if d.versiones("opaco-1") != 1 {
		t.Error("comparar ha escrito")
	}
}

// Desde el panel «Firmas», en las que dicen que hay algo detrás.
func TestLasFirmasEnsenanQueHaCambiado(t *testing.T) {
	p, _, w := abrirDeVerdad(t, firmadoYCambiado(t))
	ver := p.t("pdf.compare.sinceSigned")
	informar := func(alcances ...string) {
		fyne.DoAndWait(func() {
			p.panel.Abrir(PanelFirmas)
			f := p.panel.firmasP
			f.informe = &InformeVerificacion{}
			for _, x := range alcances {
				f.informe.Firmas = append(f.informe.Firmas, FirmaVerificada{Nombre: "Ada", Cambios: CambiosPosteriores{Alcance: x}})
			}
			f.rehacer()
		})
	}
	botones := func(rotulo string) []*Accion { return accionesDe(objetosDe(p.panel.firmasP.vista))[rotulo] }
	informar("ninguno", "otros")
	if n := len(botones(ver)); n != 1 {
		t.Fatalf("hay %d botones", n)
	}
	// La segunda no la hay: se dice ahí, y se puede volver a pedir.
	fyne.DoAndWait(botones(ver)[0].AlPulsar)
	f := p.panel.firmasP
	hasta(t, func() bool { return f.alComparar != "" })
	if f.alComparar != p.t("pdf.error.signedVersion") || f.comparando != 0 || p.comparada != nil || len(botones(ver)) != 1 {
		t.Errorf("dice %q", f.alComparar)
	}
	if !slices.ContainsFunc(objetosDe(f.vista), func(o fyne.CanvasObject) bool { x, ok := o.(*ui.Parrafo); return ok && x.Texto == f.alComparar }) {
		t.Error("no se ve por qué")
	}
	// Otro documento, otras firmas.
	fyne.DoAndWait(f.olvidar)
	if f.alComparar != "" {
		t.Error("lo de antes se queda pegado")
	}
	// Al teléfono el panel es un cajón: la vista no se queda debajo.
	w.Resize(fyne.NewSize(390, 800))
	informar("otros")
	fyne.DoAndWait(botones(ver)[0].AlPulsar)
	v := comparadaPuesta(t, p)
	if v.x.firma != 1 || f.alComparar != "" || p.PanelAbierto {
		t.Errorf("compara con la %d; dice %q; panel abierto: %v", v.x.firma, f.alComparar, p.PanelAbierto)
	}
	fyne.DoAndWait(v.cerrar)

	// Pulsado otra vez, para.
	fyne.DoAndWait(func() { f.compararCon(1); f.compararCon(1) })
	if f.comparando != 0 {
		t.Error("no para")
	}
	esperarPasos(t)
	if p.comparada != nil {
		t.Error("lo que se paró llega igual")
	}
}

// Comparar desde «Firmas» guarda antes lo rellenado en el formulario para que aparezca en la
// comparación, y no abre la comparación si ese guardado falla.
func TestCompararDesdeFirmasGuardaElFormularioAntes(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "formulario.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	p, _, caja, listo := abrirConMotor(t, conUnaFirma(t, raw))
	fyne.DoAndWait(func() {
		p.panel.Abrir(PanelFirmas)
		p.panel.respuestas().poner(zona(t, p, "nombre", 0).x, "Clara")
	})
	if !p.HayRespuestas() {
		t.Fatal("debería constar como rellenado sin guardar")
	}
	// Si guardar falla, no compara y conserva lo escrito.
	caja.falla = os.ErrPermission
	fyne.DoAndWait(func() { p.panel.firmasP.compararCon(1) })
	esperarQue(t, listo, "fallar al guardar antes de comparar", func() bool {
		return p.Error != "" && !p.Trabajando && p.panel.firmasP.comparando == 0
	})
	if p.comparada != nil || !p.HayRespuestas() || caja.guardados.Load() != 0 {
		t.Fatalf("si falla guardar: comparada=%v respuestas=%v guardados=%d", p.comparada != nil, p.HayRespuestas(), caja.guardados.Load())
	}
	// Si guardar sale bien, primero guarda el formulario y luego abre la comparación sin cancelarla al recargar.
	caja.falla = nil
	fyne.DoAndWait(func() {
		p.Error = ""
		p.panel.firmasP.compararCon(1)
	})
	v := comparadaPuesta(t, p)
	if v.x.firma != 1 || caja.guardados.Load() != 1 || p.HayRespuestas() {
		t.Errorf("tras guardar y comparar: firma=%d guardados=%d respuestas=%v", v.x.firma, caja.guardados.Load(), p.HayRespuestas())
	}
	fyne.DoAndWait(v.cerrar)
}

// ---- Los cambios como comentarios ----

func loUltimo(d *driveDePrueba) (nombre string, datos []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f := d.ficheros[len(d.ficheros)-1]
	vs := d.contenido[f.ID]
	return f.Name, vs[len(vs)-1]
}

func deVista(v *vistaComparada, rotulo string) *Accion {
	if x := accionesDe(objetosDe(v.raiz))[rotulo]; len(x) > 0 {
		return x[0]
	}
	return nil
}

// guardada pide la copia y espera a lo que diga.
func guardada(t *testing.T, v *vistaComparada) string {
	t.Helper()
	b := deVista(v, v.p.t("pdf.compare.saveCopy"))
	if b == nil || b.Inerte {
		t.Fatal("no se puede guardar")
	}
	fyne.DoAndWait(b.AlPulsar)
	hasta(t, func() bool { return !v.guarda.guardando })
	return v.guarda.dice + v.guarda.fallo
}

func TestLaCopiaConLosCambiosComentados(t *testing.T) {
	v, d, _ := dosPuestos(t, hojas(contratoDeAntes), hojas(contratoDeAhora))
	p := v.p
	p.Autor = "Ane"
	abiertas := &[]string{}
	p.AlAbrirRuta = func(r string) { *abiertas = append(*abiertas, r) }
	if dice := guardada(t, v); dice != "Guardado como «Otro (cambios comentados).pdf». El original no se ha tocado." {
		t.Errorf("dice %q", dice)
	}
	nombre, datos := loUltimo(d)
	doc, err := motor.LeerPDF(datos)
	if err != nil || nombre != "Otro (cambios comentados).pdf" {
		t.Fatalf("%q: %v", nombre, err)
	}
	notas := doc.AnotacionesDelDocumento()
	if len(notas) != 1 || !strings.Contains(notas[0].Texto, "Cambiado") || !strings.Contains(notas[0].Texto, "1200") {
		t.Errorf("con comentarios %+v", notas)
	}
	fyne.DoAndWait(deVista(v, p.t("pdf.saved.open")).AlPulsar)
	if !slices.Equal(*abiertas, []string{"/Nóminas/Otro (cambios comentados).pdf"}) {
		t.Errorf("abre %q", *abiertas)
	}
	// Al revés, el segundo es el que está abierto.
	fyne.DoAndWait(v.intercambiar)
	guardada(t, v)
	if nombre, _ := loUltimo(d); nombre != "Contrato (cambios comentados).pdf" || v.guarda.ruta != "/Nóminas/Contrato (cambios comentados).pdf" {
		t.Errorf("al revés guarda %q en %q", nombre, v.guarda.ruta)
	}
	if d.versiones("opaco-1") != 1 || d.versiones("opaco-2") != 1 {
		t.Error("ha tocado los que había")
	}
}

// Los comentarios van detrás de lo firmado, que sigue valiendo. Si no se puede, se pregunta.
func TestUnFirmadoPreguntaAntesDeComentarLaCopia(t *testing.T) {
	suyo := conUnaFirma(t, hojas(contratoDeAhora))
	v, d, _ := dosPuestos(t, hojas(contratoDeAntes), suyo)
	guardada(t, v)
	if _, datos := loUltimo(d); !bytes.HasPrefix(datos, suyo) {
		t.Fatalf("la firma se ha roto sin preguntar: %q", v.guarda.dice+v.guarda.fallo)
	}

	i := bytes.LastIndex(suyo, []byte("startxref")) + len("startxref\n")
	roto := append(slices.Clone(suyo[:i]), "7\n%%EOF\n"...) // la tabla no está donde dice
	v, d, _ = dosPuestos(t, hojas(contratoDeAntes), roto)
	hay := len(d.nombres())
	guardada(t, v)
	dlg, cancelar, _ := botonesDeConfirmacion(t, v.p)
	if dlg == nil || cancelar == nil || v.guarda.fallo != "" || len(d.nombres()) != hay {
		t.Fatalf("no pregunta: %q", v.guarda.dice+v.guarda.fallo)
	}
	fyne.DoAndWait(cancelar.AlPulsar)
	esperarPasos(t)
	if len(d.nombres()) != hay || v.guarda.guardando {
		t.Error("con un no, sigue")
	}
	guardada(t, v)
	_, _, seguir := botonesDeConfirmacion(t, v.p)
	fyne.DoAndWait(seguir.AlPulsar)
	hasta(t, func() bool { return !v.guarda.guardando })
	if len(d.nombres()) != hay+1 || v.guarda.fallo != "" {
		t.Errorf("con un sí no se guarda: %q", v.guarda.fallo)
	}
}

func TestLoQueNoSePuedeGuardarSeDice(t *testing.T) {
	v, d, _ := dosPuestos(t, hojas(contratoDeAntes), hojas(contratoDeAhora))
	v.x.otro.Datos = []byte("ya no es un PDF")
	hay := len(d.nombres())
	fyne.DoAndWait(func() { v.guardar(nil) })
	if b := deVista(v, v.p.t("pdf.compare.saveCopy")); b == nil || !b.Inerte && v.guarda.guardando {
		t.Error("mientras se guarda se puede pedir otra vez")
	}
	hasta(t, func() bool { return !v.guarda.guardando })
	if v.guarda.fallo == "" || len(d.nombres()) != hay || v.cerrada {
		t.Errorf("dice %q", v.guarda.fallo)
	}
}

// Los que no caben en la lista del motor tampoco van en la copia, y se dice.
func TestLaCopiaDiceSiSeHanQuedadoCambiosFuera(t *testing.T) {
	antes, ahora := make([]string, 60), make([]string, 60)
	for i := range antes {
		var a, b strings.Builder
		for j := range 40 {
			a.WriteString("palabra" + strings.Repeat("x", j%3) + " ")
			b.WriteString("palabra" + strings.Repeat("x", j%3) + " ")
			a.WriteString("uno ")
			b.WriteString("dos ")
		}
		antes[i], ahora[i] = a.String(), b.String()
	}
	v, _, _ := dosPuestos(t, hojas(antes...), hojas(ahora...))
	if !v.k.HayMas {
		t.Fatalf("con %d cambios no hay más", len(v.k.Cambios))
	}
	if dice := guardada(t, v); !strings.Contains(dice, "2000") && !strings.Contains(dice, "2.000") {
		t.Errorf("dice %q", dice)
	}
}

func TestCerrarLaVentanaParaLoQueSeCompara(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, hojas(contratoDeAntes))
	otro := d.meter("Otro.pdf", hojas(contratoDeAhora))
	ctx, parar := context.WithCancel(p.ctx)
	p.ctx = ctx
	d.alBajar = func(id string) {
		if id == otro.ID {
			parar()
		}
	}
	x := &comparador{abierto: p.doc}
	x.turno.ruta = "/Nóminas/Otro.pdf"
	var llega bool
	var fallo error
	fyne.DoAndWait(func() { p.compararCon(x, func(_ *vistaComparada, err error) { llega, fallo = true, err }) })
	hasta(t, func() bool { return llega })
	if fallo == nil {
		t.Error("sigue como si nada")
	}
}
