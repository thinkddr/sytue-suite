// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// pulsarBoton busca un botón por su rótulo y lo pulsa.
func pulsarBoton(t *testing.T, o fyne.CanvasObject, rotulo string) {
	t.Helper()
	for _, b := range botonesHondos(o) {
		if b.Texto == rotulo && !b.Inerte {
			b.AlPulsar()
			return
		}
	}
	t.Fatalf("no hay botón «%s» (activo)", rotulo)
}

// botonesHondos entra también en los widgets: la ficha va dentro de sus tarjetas.
func botonesHondos(o fyne.CanvasObject) []*ui.Boton {
	var fuera []*ui.Boton
	switch x := o.(type) {
	case *ui.Boton:
		fuera = append(fuera, x)
	case *fyne.Container:
		for _, h := range x.Objects {
			fuera = append(fuera, botonesHondos(h)...)
		}
	case fyne.Widget:
		for _, h := range test.WidgetRenderer(x).Objects() {
			fuera = append(fuera, botonesHondos(h)...)
		}
	}
	return fuera
}

func elemento(t *testing.T, es []fyne.CanvasObject, rotulo string) *ui.ElementoMenu {
	t.Helper()
	var hay []string
	for _, o := range es {
		if e, ok := o.(*ui.ElementoMenu); ok {
			if e.Texto == rotulo {
				return e
			}
			hay = append(hay, e.Texto)
		}
	}
	t.Fatalf("el menú no lleva «%s»: %v", rotulo, hay)
	return nil
}

func equipoDePrueba() []api.Contact {
	cs := make([]api.Contact, 0, TopeCompaneros+2)
	for i := range TopeCompaneros + 2 {
		cs = append(cs, deOrganizacion(fmt.Sprint("p", i), "Acme"))
	}
	return cs
}

// TestVerTodosLosDeLaOrganizacion: la ficha enseña hasta seis compañeros y «Ver todos»
// los pone en la lista con el operador a la vista; en el teléfono, además, suelta la
// ficha, que tapa la lista.
func TestVerTodosLosDeLaOrganizacion(t *testing.T) {
	s := &servicioFalso{contactos: append(equipoDePrueba(), persona("otro", "Otro"))}
	a := appDePrueba(t, s)
	a.Cargar()
	a.elegir(a.todos[1]) // p0
	textos := textosHondos(a.Pantalla.ficha())
	if !contiene(textos, "También en Acme") {
		t.Fatalf("la ficha no dice quién más hay en Acme: %v", textos)
	}
	pulsarBoton(t, a.Pantalla.ficha(), "Ver todos (7)")
	if a.Pantalla.Busqueda != `org:"Acme"` || len(a.Pantalla.Contactos) != TopeCompaneros+2 {
		t.Errorf("busca %q y salen %d", a.Pantalla.Busqueda, len(a.Pantalla.Contactos))
	}
	if a.Pantalla.Seleccionado == nil {
		t.Error("en el escritorio la ficha no se suelta: cabe junto a la lista")
	}
	for _, w := range fyne.CurrentApp().Driver().AllWindows() {
		if w.Canvas() == a.lienzo() {
			w.Resize(fyne.NewSize(390, 788))
		}
	}
	a.Pantalla.AlVerOrganizacion("Acme")
	if a.Pantalla.Seleccionado != nil || a.Pantalla.DetalleAbierto {
		t.Error("en el teléfono la ficha sigue tapando la lista")
	}
}

// TestLaNotaRapidaSeGuardaSinPerderElResto: el PUT sustituye el contacto entero, así que
// tiene que llevar lo demás; y si falla, lo escrito se queda.
func TestLaNotaRapidaSeGuardaSinPerderElResto(t *testing.T) {
	ana := conCorreo(persona("ana", "Ana"), "ana@x.test")
	ana.Note = "De la feria"
	s := &servicioFalso{contactos: []api.Contact{ana}}
	a := appDePrueba(t, s)
	a.Cargar()
	p := a.Pantalla
	a.elegir(a.todos[0])
	pulsarBoton(t, p.ficha(), "Añadir una nota")
	if p.notaRapida == nil {
		t.Fatal("no se abre el cuadro")
	}
	p.notaRapida.area.PonerTexto("Llamó el martes")
	pulsarBoton(t, p.ficha(), "Añadir")
	if len(s.escrituras) != 1 || s.escrituras[0].ruta != "PUT /api/v1/contacts/ana" {
		t.Fatalf("escrituras %v", s.escrituras)
	}
	var in api.ContactInput
	_ = json.Unmarshal([]byte(s.escrituras[0].cuerpo), &in)
	if !strings.HasSuffix(in.Note, " — Llamó el martes\nDe la feria") || len(in.Emails) != 1 || in.FormattedName != "Ana" {
		t.Errorf("se guarda %+v", in)
	}
	if p.notaRapida != nil {
		t.Error("guardada, el cuadro sigue abierto")
	}
	// Lo que se escribe para una persona no pasa a la siguiente.
	pulsarBoton(t, p.ficha(), "Añadir una nota")
	p.notaRapida.area.PonerTexto("De Ana")
	p.AlNota = func(_ api.Contact, _ string, listo func(error)) { listo(api.ErrNoSeAbre) }
	pulsarBoton(t, p.ficha(), "Añadir")
	if p.notaRapida == nil || p.notaRapida.area.Texto() != "De Ana" {
		t.Fatal("al fallar se pierde lo escrito")
	}
	otra := persona("luis", "Luis")
	p.Seleccionado = &otra
	p.ficha()
	if p.notaRapida != nil {
		t.Error("lo escrito para Ana sigue en la ficha de Luis")
	}
}

// TestDuplicarEsUnAlta: mismos datos, un POST (no un PUT sobre el original) y sin
// «Eliminar»; y la foto, que el formulario no enseña en su entrada, también va.
func TestDuplicarEsUnAlta(t *testing.T) {
	ana := conCorreo(persona("ana", "Ana"), "ana@x.test")
	ana.HasPhoto = true
	s := &servicioFalso{contactos: []api.Contact{ana}, fotos: map[string][]byte{"u-ana": []byte("\x89PNG\r\n\x1a\nfoto")}}
	a := appDePrueba(t, s)
	a.Cargar()
	elemento(t, a.Pantalla.elementosMas(a.todos[0], "ana@x.test"), "Duplicar").AlPulsar()
	d, ok := capaDialogo(a)
	if !ok || d.Titulo != "Nuevo contacto" {
		t.Fatalf("«Duplicar» abre %+v", d)
	}
	for _, b := range botonesHondos(d.Pie) {
		if b.Texto == "Eliminar" {
			t.Error("el duplicado aún no existe y ofrece eliminarlo")
		}
	}
	// Ana ya tiene ese correo: se avisa antes de guardar, con la vía a su ficha.
	if textos := textosHondos(d.Cuerpo); !contiene(textos, "Ana ya tiene este correo o teléfono.") {
		t.Errorf("no avisa de que ya existe: %v", textos)
	}
	pulsarBoton(t, d.Pie, "Guardar")
	if len(s.escrituras) < 2 || s.escrituras[0].ruta != "POST /api/v1/address-books/l1/contacts" {
		t.Fatalf("escrituras %v", s.escrituras)
	}
	if !strings.Contains(s.escrituras[0].cuerpo, "ana@x.test") {
		t.Errorf("el alta no lleva los datos: %s", s.escrituras[0].cuerpo)
	}
	if !strings.Contains(s.escrituras[1].cuerpo, "data:image/png;base64,") {
		t.Errorf("la foto no se copia: %v", s.escrituras[1])
	}
}

// TestAlEditarNoSeAvisaDeQueExiste: es ella misma.
func TestAlEditarNoSeAvisaDeQueExiste(t *testing.T) {
	ana := conCorreo(persona("ana", "Ana"), "ana@x.test")
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{ana}})
	a.Cargar()
	if f := a.abrirFormulario(&a.todos[0]); f.existente != nil {
		t.Errorf("al editar a Ana se avisa de que existe %s", f.existente.ID)
	}
}

// TestCrearEtiquetaYPonerla: una creación y un lote; si el lote falla, la etiqueta ya
// existe y no se dice que no se pudo crear, o quien reintenta acaba con dos.
func TestCrearEtiquetaYPonerla(t *testing.T) {
	for _, falla := range []bool{false, true} {
		s := &servicioFalso{contactos: []api.Contact{persona("ana", "Ana")}, fallarMiembros: falla}
		a := appDePrueba(t, s)
		a.Cargar()
		a.Pantalla.AlCrearEtiquetaPara(a.todos)
		d, _ := capaDialogo(a)
		campoDe(d.Cuerpo).PonerTexto("Nueva")
		pulsarBoton(t, d.Pie, "Crear")
		if len(s.escrituras) != 2 || s.escrituras[1].ruta != "POST /api/v1/groups/g-nueva/members" ||
			s.escrituras[1].cuerpo != `{"add":true,"uids":["u-ana"]}` {
			t.Fatalf("fallando %v: escrituras %v", falla, s.escrituras)
		}
		quiero := "Añadidos a «Nueva»"
		if falla {
			quiero = "No se pudo actualizar la etiqueta"
		}
		if av := a.avisos.Avisos(); len(av) != 1 || av[0].Titulo != quiero {
			t.Errorf("fallando %v: aviso %+v y es «%s»", falla, av[0].Titulo, quiero)
		}
		if _, abierto := capaDialogo(a); abierto {
			t.Errorf("fallando %v: el diálogo sigue abierto y volver a crear haría otra", falla)
		}
	}
}

// TestNoSonLaMismaPersona: el grupo desaparece del diálogo y del contador, y no vuelve al
// entrar otra vez.
func TestNoSonLaMismaPersona(t *testing.T) {
	uno, dos := conCorreo(persona("a", "Ana"), "ana@x.test"), conCorreo(persona("b", "Ana R."), "ana@x.test")
	alm := &almacenDePrueba{}
	entrar := func() *App {
		a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{uno, dos}})
		a.Almacen = alm
		a.IniciarCarga()
		return a
	}
	a := entrar()
	if _, n := a.cuentasLibreta(); n != 1 {
		t.Fatalf("duplicados %d", n)
	}
	d := a.verDuplicados()
	pulsarBoton(t, d.Cuerpo, "No son la misma persona")
	if !contieneTexto(textosDe(d.Cuerpo), "No se han detectado contactos duplicados.") {
		t.Errorf("descartado el único grupo, el diálogo dice %v", textosDe(d.Cuerpo))
	}
	if _, n := a.cuentasLibreta(); n != 0 {
		t.Errorf("el contador sigue en %d", n)
	}
	if _, n := entrar().cuentasLibreta(); n != 0 {
		t.Errorf("al volver a entrar propone %d", n)
	}
}

// TestVaciarLaPapeleraVaMasAllaDeUnaTanda: el servicio la entrega cortada, y «todo» es
// todo. Vaciar pregunta; restaurar no.
func TestVaciarLaPapeleraVaMasAllaDeUnaTanda(t *testing.T) {
	llena := func() *servicioFalso {
		s := &servicioFalso{tandaPapelera: 2}
		for i := range 5 {
			s.papelera = append(s.papelera, api.TrashItem{ID: fmt.Sprint("t", i), FormattedName: fmt.Sprint("Persona ", i)})
		}
		return s
	}
	s := llena()
	a := appDePrueba(t, s)
	a.Cargar()
	x := a.verPapelera()
	pulsarBoton(t, x.pie, "Restaurar todo")
	if len(s.papelera) != 0 || len(s.escrituras) != 5 {
		t.Errorf("quedan %d dentro tras %d peticiones", len(s.papelera), len(s.escrituras))
	}
	if av := a.avisos.Avisos(); len(av) != 1 || av[0].Titulo != "Contactos restaurados: 5" {
		t.Errorf("avisos %+v", av)
	}

	// Con uno que no sale, se para en vez de pedirlo para siempre, y se dice.
	s = llena()
	s.atascados = map[string]bool{"t1": true}
	a = appDePrueba(t, s)
	a.Cargar()
	x = a.verPapelera()
	pulsarBoton(t, x.pie, "Vaciar la papelera")
	if len(s.escrituras) != 0 {
		t.Fatal("vaciar no tiene vuelta atrás y no ha preguntado")
	}
	d, _ := capaDialogo(a)
	pulsarBoton(t, d.Pie, "Vaciar la papelera")
	if len(s.papelera) != 1 {
		t.Errorf("quedan %v", s.papelera)
	}
	if av := a.avisos.Avisos(); len(av) != 1 || av[0].Titulo != "Sin completar: 1" {
		t.Errorf("avisos %+v", av)
	}
}

func TestBuscarEnLaPapelera(t *testing.T) {
	s := &servicioFalso{papelera: []api.TrashItem{{ID: "1", FormattedName: "Óscar"}, {ID: "2", FormattedName: "Ana", Organization: "Acme"}}}
	a := appDePrueba(t, s)
	a.Cargar()
	x := a.verPapelera()
	x.buscador.PonerTexto("oscar")
	x.pintar()
	if v := x.visibles(); len(v) != 1 || v[0].ID != "1" {
		t.Errorf("«oscar» encuentra %v", v)
	}
	x.buscador.PonerTexto("zzz")
	x.pintar()
	if !contieneTexto(textosDe(x.cuerpo), "No hay coincidencias con tu búsqueda.") {
		t.Errorf("sin resultados dice %v", textosDe(x.cuerpo))
	}
}

// TestAgruparPorOrganizacion: se agrupa también con un filtro puesto, se guarda, y desde
// ahí el menú ofrece volver al nombre.
func TestAgruparPorOrganizacion(t *testing.T) {
	s := &servicioFalso{contactos: []api.Contact{deOrganizacion("ana", "Zeta"), persona("bruno", "bruno"), deOrganizacion("carla", "Acme"), deOrganizacion("dani", "zeta")}}
	a := appDePrueba(t, s)
	alm := &almacenDePrueba{}
	a.Almacen = alm
	a.Cargar()
	elemento(t, a.Pantalla.elementosES(), "Agrupar por organización").AlPulsar()
	if got := nombres(a.Pantalla.Contactos); !iguales(got, []string{"carla", "ana", "dani", "bruno"}) {
		t.Errorf("orden %v", got)
	}
	a.Pantalla.AlBuscar("-has:email")
	a.Pantalla.montarFilas()
	var cabeceras []string
	for _, f := range a.Pantalla.filasLista {
		if f.cabecera != "" {
			cabeceras = append(cabeceras, f.cabecera)
		}
	}
	if !iguales(cabeceras, []string{"Acme", "Zeta", "Sin organización"}) {
		t.Errorf("con un filtro puesto, las cabeceras son %v", cabeceras)
	}
	a.Pantalla.PorOrganizacion = false
	a.restaurarOrden()
	if !a.Pantalla.PorOrganizacion {
		t.Error("la agrupación no se guarda")
	}
	elemento(t, a.Pantalla.elementosES(), "Ordenar por nombre").AlPulsar()
	if a.Pantalla.PorOrganizacion || a.Pantalla.PorApellido {
		t.Error("no vuelve al nombre")
	}
}

// TestLosVistosSalenEnElMenu: el último abierto, el primero; y si se cierra la sesión, no
// se queda para quien entre después.
func TestLosVistosSalenEnElMenu(t *testing.T) {
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{persona("ana", "Ana"), persona("luis", "Luis")}})
	a.Cargar()
	a.elegir(a.todos[0])
	a.elegir(a.todos[1])
	if got := nombres(a.Pantalla.Recientes); !iguales(got, []string{"Luis", "Ana"}) {
		t.Errorf("recientes %v", got)
	}
	// El menú montado tiene el ancho del carril. Una copia sin colocar
	// mide cero y el recorte de los rótulos solo deja las iniciales.
	textos := textosHondos(a.Pantalla.armazon.Menu)
	if luis, ana := slices.Index(textos, "Luis"), slices.Index(textos, "Ana"); luis < 0 || ana < luis {
		t.Errorf("el menú no los lleva del último al primero: %v", textos)
	}
	a.Vaciar()
	if len(a.vistos) != 0 || len(a.Pantalla.Recientes) != 0 {
		t.Errorf("tras vaciar quedan %v", a.vistos)
	}
	if quedan := textosHondos(a.Pantalla.armazon.Menu); slices.Contains(quedan, "Luis") || slices.Contains(quedan, "Ana") {
		t.Errorf("tras cerrar sesión el menú aún enseña contactos: %v", quedan)
	}
}

// TestReunionConLaEtiqueta: Calendar con sus miembros invitados y el nombre de la
// etiqueta por asunto.
func TestReunionConLaEtiqueta(t *testing.T) {
	bruno := conCorreo(persona("bruno", "Bruno"), "bruno@x.test")
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{bruno, conCorreo(persona("ana", "Ana"), "ana@x.test")}})
	ab := &abridorFalso{}
	a.Abridor = ab
	a.Cargar()
	a.Pantalla.EtiquetaActiva = "g1"
	a.repintar()
	a.Pantalla.AlReunionEtiqueta()
	if quiero := "sytue-calendar:/?action=create&attendees=bruno%40x.test&title=Amigos"; len(ab.urls) != 1 || ab.urls[0] != quiero {
		t.Errorf("se abrió %v y es %s", ab.urls, quiero)
	}
}

// TestElSMSVaAlMovil: con un fijo no se ofrece.
func TestElSMSVaAlMovil(t *testing.T) {
	c := persona("ana", "Ana")
	c.Phones = []api.ContactPhone{{Phone: "976 11 22 33", Type: "home"}, {Phone: "600 11 22 33", Type: "cell"}}
	a := appDePrueba(t, &servicioFalso{contactos: []api.Contact{c}})
	ab := &abridorFalso{}
	a.Abridor = ab
	a.Cargar()
	a.elegir(a.todos[0])
	pulsarBoton(t, a.Pantalla.ficha(), "Enviar un SMS")
	if len(ab.urls) != 1 || !strings.HasPrefix(ab.urls[0], "sms:600") {
		t.Errorf("se abrió %v", ab.urls)
	}
	c.Phones = c.Phones[:1]
	if movilDe(c) != "" {
		t.Error("a un fijo se le ofrece un SMS")
	}
}
