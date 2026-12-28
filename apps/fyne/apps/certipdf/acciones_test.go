// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"image/color"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

func TestLosPasosSonLosDeLaWeb(t *testing.T) {
	t.Parallel()
	fuente := webref.Read(t, "apps/frontend/packages/office/src/pdf/listaDeAcciones.ts")
	bloque := regexp.MustCompile(`(?s)TIPOS: readonly TipoDePaso\[\] = \[(.*?)\n\];`).FindStringSubmatch(fuente)
	if bloque == nil {
		t.Fatal("listaDeAcciones.ts ya no tiene TIPOS: ¿ha cambiado su forma?")
	}
	uno := regexp.MustCompile(`rotulo: '([^']+)',\s*(?:dialogo: '([a-z-]+)',\s*)?paso: (?:dePaginas\('([a-z-]+)'(?:, \{ capas: '([a-z]+)' \})?\)|\{ op: '([a-z-]+)'(?:, datos: \{ tipos: \['JavaScript'\] \})? \})`)
	leidos := uno.FindAllStringSubmatch(bloque[1], -1)
	web, aqui := make([]string, len(leidos)), make([]string, 0, len(tiposDePaso))
	for i, m := range leidos {
		web[i] = strings.Join(m[1:], "|")
	}
	dialogos := map[Dialogo]string{DialogoHerramientas: "herramientas", DialogoOrganizar: "organizar", DialogoCapas: "capas", DialogoProteger: "proteger", DialogoCopiaDeImprenta: "imprenta", DialogoExportar: "exportar"}
	for _, x := range tiposDePaso {
		op, suelta := x.paso.Campos["op"], x.paso.Op
		if op != "" {
			suelta = ""
		}
		dlg := dialogos[x.dialogo]
		if suelta == opProtegerCertificado || suelta == opExportarFormulario {
			dlg = suelta
		}
		aqui = append(aqui, strings.Join([]string{x.rotulo, dlg, op, x.paso.Campos["capas"], suelta}, "|"))
	}
	if !slices.Equal(web, aqui) {
		t.Errorf("en la web:\n%s\naquí:\n%s", strings.Join(web, "\n"), strings.Join(aqui, "\n"))
	}
}

// abrirAcciones abre el diálogo desde la cinta de Vista.
func abrirAcciones(t *testing.T, p *Pantalla) *dialogoAbierto {
	t.Helper()
	p.abrirDialogo(DialogoAcciones)
	hasta(t, func() bool { return p.dialogo != nil })
	return p.dialogo
}

func entradaDe(t *testing.T, a *dialogoAbierto, rotulo string) *ui.Entrada {
	t.Helper()
	for _, o := range objetosDe(a.cuerpo) {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == rotulo {
			return e
		}
	}
	t.Fatalf("no hay campo %q", rotulo)
	return nil
}

func iconoDe(t *testing.T, a *dialogoAbierto, rotulo string) *ui.BotonIcono {
	t.Helper()
	for _, o := range objetosDe(a.cuerpo) {
		if b, ok := o.(*ui.BotonIcono); ok && b.AccessibilityLabel() == rotulo {
			return b
		}
	}
	t.Fatalf("no hay mando %q", rotulo)
	return nil
}

// masOscuro es lo más oscuro que se pinta donde está o, de 0 a 255.
func masOscuro(w fyne.Window, o fyne.CanvasObject) uint8 {
	foto, sitio := w.Canvas().Capture(), absoluta(o)
	menos := uint8(255)
	for y := range int(o.Size().Height) {
		for x := range int(o.Size().Width) {
			menos = min(menos, color.GrayModel.Convert(foto.At(int(sitio.X)+x, int(sitio.Y)+y)).(color.Gray).Y)
		}
	}
	return menos
}

func marcarEn(t *testing.T, a *dialogoAbierto, rotulo string) {
	t.Helper()
	for _, c := range casillasDe(objetosDe(a.cuerpo)) {
		if c.rotulo == rotulo {
			c.Tapped(&fyne.PointEvent{})
			return
		}
	}
	t.Fatalf("no hay casilla %q", rotulo)
}

func elegirDe(t *testing.T, a *dialogoAbierto, rotulo, opcion string) {
	t.Helper()
	s := selectorDe(t, a, rotulo)
	i := slices.Index(s.Opciones, opcion)
	if i < 0 {
		t.Fatalf("%q no está entre %q", opcion, s.Opciones)
	}
	s.Elegida = i
	s.AlElegir(i)
}

// anadirPaso lo elige y pulsa «Añadir»; si tiene diálogo, devuelve el que se abre.
func anadirPaso(t *testing.T, p *Pantalla, tipo string) *dialogoAbierto {
	t.Helper()
	a := p.dialogo
	elegirDe(t, a, "Nuevo paso", tipo)
	botonesDe(objetosDe(a.cuerpo))["Añadir"].AlPulsar()
	if p.dialogo == a {
		return nil
	}
	return p.dialogo
}

func TestUnaAccionSeHaceSeCambiaYSeBorra(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, d, w := abrirDeVerdad(t, paginasDeTexto(2, "x"), func(p *Pantalla) { p.Almacen = memoria })
	a := abrirAcciones(t, p)
	if s := selectorDe(t, a, "Acción"); !slices.Equal(s.Opciones, []string{"Preparar para publicar", "Numerar un expediente", "Proteger con contraseña"}) {
		t.Errorf("de serie hay %q", s.Opciones)
	}
	iconoDe(t, a, "Nueva acción").AlPulsar()
	if a.dlg.Titulo != "Nueva acción" || !a.botonAplicar.Inerte {
		t.Error("sin nombre ni pasos se puede guardar")
	}
	if slices.Contains(selectorDe(t, a, "Nuevo paso").Opciones, "Reconocer texto") {
		t.Error("se ofrece reconocer texto sin reconocedor")
	}

	// El paso se elige en el diálogo de siempre, que en vez de aplicar contesta.
	marca := anadirPaso(t, p, "Marca de agua")
	if marca == nil || marca.dlg.Titulo != "Marca de agua" || !strings.Contains(enElDialogo(marca), "el documento abierto no cambia") {
		t.Fatalf("la marca de agua abre %+v", marca)
	}
	if k, _ := primero[*ui.Entrada](objetosDe(marca.cuerpo)); k != nil {
		k.PonerTexto("COPIA")
	}
	pulsarDelPie(t, marca)
	if p.dialogo != a || !strings.Contains(enElDialogo(a), "1. Marca de agua: COPIA") {
		t.Fatalf("no vuelve con el paso: %q", enElDialogo(a))
	}
	bajar := iconoDe(t, a, "Bajar: Marca de agua: COPIA")
	apagado := masOscuro(w, bajar)
	if x := anadirPaso(t, p, "Quitar los metadatos"); x != nil {
		t.Error("lo que no tiene nada que elegir abre un diálogo")
	}
	if encendido := masOscuro(w, bajar); encendido >= apagado {
		t.Errorf("con otro debajo, «Bajar» sigue pintándose apagado: %d y %d", apagado, encendido)
	}
	// Proteger se guarda sin contraseña, y dice cuándo se pide.
	proteger := anadirPaso(t, p, "Proteger el documento")
	if !strings.Contains(enElDialogo(proteger), "se pide cada vez que se ejecuta") || strings.Contains(enElDialogo(proteger), "Destinatarios") {
		t.Errorf("proteger dice %q", enElDialogo(proteger))
	}
	proteger.descartar()
	if strings.Contains(enElDialogo(a), "3. ") {
		t.Error("cancelar un paso lo añade")
	}
	pulsarDelPie(t, anadirPaso(t, p, "Proteger el documento"))

	entradaDe(t, a, "Nombre").PonerTexto("Entrega")
	marcarEn(t, a, "Preguntar cada vez que se ejecute")
	iconoDe(t, a, "Bajar: Marca de agua: COPIA").AlPulsar()
	pulsarDelPie(t, a)
	const quiero = `{"nombre":"Entrega","pasos":[{"op":"sanear"},{"op":"paginas","campos":{`
	guardado := memoria["pdfAcciones"]
	if !strings.Contains(guardado, quiero) || !strings.Contains(guardado, `"preguntar":true`) ||
		strings.Contains(guardado, "usuario") || strings.Contains(guardado, "dueno") {
		t.Errorf("se guarda %s", guardado)
	}
	if got := enElDialogo(a); a.dlg.Titulo != "Acciones por lotes" || !strings.Contains(got, "1. Quitar los metadatos\n2. Marca de agua: COPIA\n3. Proteger el documento") {
		t.Errorf("tras guardar, %q dice %q", a.dlg.Titulo, got)
	}
	if d.versiones("opaco-1") != 1 || len(d.nombres()) != 1 {
		t.Error("hacer una acción ha tocado el documento")
	}

	// Lo elegido en un paso vuelve a estar en su diálogo.
	iconoDe(t, a, "Editar").AlPulsar()
	iconoDe(t, a, "Editar: Marca de agua: COPIA").AlPulsar()
	if e, _ := primero[*ui.Entrada](objetosDe(p.dialogo.cuerpo)); e.Texto() != "COPIA" {
		t.Errorf("la marca vuelve con %q", e.Texto())
	}
	pulsarDelPie(t, p.dialogo)
	if pregunta := casillasDe(objetosDe(a.cuerpo))[0]; !pregunta.marcada {
		t.Error("cambiar lo elegido olvida que se preguntaba")
	}
	iconoDe(t, a, "Quitar: Quitar los metadatos").AlPulsar()
	a.dlg.Descartar() // el aspa deja de cambiarla, sin cerrar
	if p.dialogo != a || !strings.Contains(enElDialogo(a), "1. Quitar los metadatos") {
		t.Error("dejar de cambiarla guarda lo quitado")
	}

	iconoDe(t, a, "Duplicar").AlPulsar()
	if n := entradaDe(t, a, "Nombre").Texto(); n != "Entrega 2" {
		t.Errorf("la copia se llama %q", n)
	}
	pulsarDelPie(t, a)
	iconoDe(t, a, "Eliminar").AlPulsar()
	pulsarElDe(t, w, "Eliminar")
	otra := p.leerAcciones()
	if len(otra) != 4 || otra[3].Nombre != "Entrega" || len(otra[3].Pasos) != 3 {
		t.Errorf("quedan %+v", otra)
	}
	a.descartar()
	if p.dialogo != nil {
		t.Error("no se cierra")
	}

	// Cada operación, con lo suyo puesto y sin tocar el documento abierto.
	a = abrirAcciones(t, p)
	iconoDe(t, a, "Nueva acción").AlPulsar()
	for _, x := range []pasoDeAccion{
		{Op: "comprimir", Campos: map[string]string{"nivel": "fuerte", "web": "1"}},
		{Op: "recortar", Campos: map[string]string{"margenes": "9,9,9,9", "paginas": "2-3"}},
		{Op: "escaneos", Campos: map[string]string{"papel": "3", "motas": "0", "paginas": "400"}},
		{Op: "archivo", Campos: map[string]string{"nivel": "2B", "idioma": "fr"}},
		{Op: "paginas", Campos: map[string]string{"op": "rotar", "grados": "180", "paginas": "7"}},
		{Op: "paginas", Campos: map[string]string{"op": "invertir", "paginas": "2-8:pares"}},
		{Op: "metadatos", Datos: &motor.Metadatos{Autor: new("Ada"), Propias: []motor.Propiedad{{Nombre: "Expediente", Valor: "X-14"}}}},
		{Op: "tamano", Campos: map[string]string{"papel": "612,792", "contenido": "ajustar"}},
		{Op: "tamano", Campos: map[string]string{
			"papel": "720,150.945", "orientacion": "vertical", "contenido": "igual", "posicion": "inferior-derecha", "margen": "36", "paginas": "40-60",
		}},
		{Op: "imprenta", Campos: map[string]string{"sangre": "0", "anotaciones": "sin-comentarios"}},
		{Op: "imprenta", Campos: map[string]string{"condicion": "fogra47", "sangre": "3", "marcas": "1"}},
		{Op: "imprenta", Campos: map[string]string{"perfil": "aWNj", "sangre": "50", "anotaciones": "sin-comentarios"}},
	} {
		var sale *pasoDeAccion
		p.elegirPaso(x, true, func(y *pasoDeAccion) { sale = y })
		aplicarEl(t, p.dialogo)
		if sale == nil || sale.Op != x.Op || !maps.Equal(sale.Campos, x.Campos) || !reflect.DeepEqual(sale.Datos, x.Datos) {
			t.Errorf("de %+v sale %+v", x, sale)
		}
	}
	a.dlg.Descartar()
	a.descartar()

	// Una que no cabe se dice, y una de una versión que aquí no se conoce no estorba.
	memoria["pdfAcciones"] = `[{"nombre":"rara","pasos":[{"op":"de otra versión"}]},{"nombre":"buena","pasos":[{"op":"grises"}]}]`
	a = abrirAcciones(t, p)
	if s := selectorDe(t, a, "Acción"); !slices.Equal(s.Opciones, []string{"buena"}) {
		t.Errorf("se ofrece %q", s.Opciones)
	}
	if p.guardarAcciones([]accion{{Nombre: "x", Pasos: []pasoDeAccion{{Op: "paginas", Fichero: make([]byte, topeDeAcciones)}}}}) {
		t.Error("se guarda una que no cabe")
	}
}

// Los dos pasos que sueltos salen de otra parte: sin tocar nada, con lo que no se sabe hasta tener
// el documento, y con un perfil propio.
func TestLosPasosDelTamanoYDeLaImprenta(t *testing.T) {
	p, _, _ := abrirDeVerdad(t, paginasDeTexto(2, "x"))
	deCero := func(op string) (*dialogoAbierto, func() *pasoDeAccion) {
		var sale *pasoDeAccion
		p.elegirPaso(pasoDeAccion{Op: op}, true, func(y *pasoDeAccion) { sale = y })
		return p.dialogo, func() *pasoDeAccion { return sale }
	}
	a, sale := deCero("tamano")
	if s := selectorDe(t, a, "Papel"); slices.Contains(s.Opciones, "El de la primera página") || len(s.Opciones) != len(papelesDePagina)-1 {
		t.Errorf("se ofrece %q", s.Opciones)
	}
	elegirDe(t, a, "Papel", "A medida")
	entradaDe(t, a, "Ancho (mm)")
	elegirDe(t, a, "Papel", "A4")
	aplicarEl(t, a)
	if x := sale(); x == nil || !maps.Equal(x.Campos, map[string]string{"papel": "595.28,841.89", "contenido": "ajustar"}) {
		t.Errorf("el tamaño sale %+v", x)
	}

	a, sale = deCero("imprenta")
	if s := selectorDe(t, a, "Papel"); s.Elegida != 0 || s.Opciones[0] != "El de cada documento (si no, FOGRA39)" {
		t.Errorf("el papel es %d de %q", s.Elegida, s.Opciones)
	}
	if strings.Contains(enElDialogo(a), "Título") {
		t.Error("se pide el título, que es de cada documento")
	}
	entradaDe(t, a, "Sangre (mm)").PonerTexto("51")
	aplicarEl(t, a)
	if sale() != nil || p.dialogo != a || !entradaDe(t, a, "Sangre (mm)").Invalida {
		t.Error("vale una sangre que no hay")
	}
	// La marca se ve: se ponía después de repintar el número y el borde rojo no salía.
	if mal := recorrido.SinRepintar(fyne.CurrentApp().Driver().CanvasForObject(entradaDe(t, a, "Sangre (mm)"))); len(mal) > 0 {
		t.Errorf("la sangre corregida no se ve marcada: %v", mal)
	}
	entradaDe(t, a, "Sangre (mm)").PonerTexto("3")
	if entradaDe(t, a, "Sangre (mm)").Invalida {
		t.Error("al corregir la sangre sigue marcada")
	}
	perfil := filepath.Join(t.TempDir(), "papel.icc")
	if err := os.WriteFile(perfil, []byte("icc"), 0o600); err != nil {
		t.Fatal(err)
	}
	de := elegirPerfilICC
	t.Cleanup(func() { elegirPerfilICC = de })
	elegirPerfilICC = func(string) ([]string, error) { return nil, nil }
	elegirDe(t, a, "Papel", "Otro perfil (ICC)…")
	if s := selectorDe(t, a, "Papel"); s.Elegida != 0 {
		t.Error("al no elegir ninguno, el papel deja de ser el de antes")
	}
	elegirPerfilICC = func(string) ([]string, error) { return []string{perfil + " no está"}, nil }
	elegirDe(t, a, "Papel", "Otro perfil (ICC)…")
	hasta(t, func() bool { return a.fallo != "" })
	if s := selectorDe(t, a, "Papel"); s.Elegida != 0 {
		t.Error("sin fichero cambia de papel")
	}
	elegirPerfilICC = func(string) ([]string, error) { return []string{perfil}, nil }
	elegirDe(t, a, "Papel", "Otro perfil (ICC)…")
	hasta(t, func() bool { s := selectorDe(t, a, "Papel"); return s.Opciones[s.Elegida] == "papel.icc" })
	if a.fallo != "" {
		t.Errorf("sigue diciendo %q", a.fallo)
	}
	aplicarEl(t, a)
	if x := sale(); x == nil || !maps.Equal(x.Campos, map[string]string{"perfil": "aWNj", "sangre": "3", "anotaciones": "sin-comentarios"}) {
		t.Errorf("la copia sale %+v", x)
	}
	p.elegirPaso(*sale(), true, func(*pasoDeAccion) {})
	if s := selectorDe(t, p.dialogo, "Papel"); s.Opciones[s.Elegida] != "ICC" {
		t.Errorf("al volver, el papel es el %d de %q", s.Elegida, s.Opciones)
	}
	p.dialogo.descartar()

	a, sale = deCero("imprenta")
	if s := selectorDe(t, a, "Papel"); slices.Contains(s.Opciones, "") || a.botonAplicar.Texto != "Aplicar" {
		t.Errorf("se ofrece %q, y el botón dice %q", s.Opciones, a.botonAplicar.Texto)
	}
	elegirDe(t, a, "Papel", "Periódico (IFRA26)")
	aplicarEl(t, a)
	if x := sale(); x == nil || x.Campos["condicion"] != "ifra26" {
		t.Errorf("con otro papel sale %+v", x)
	}
}

// ejecutarHasta pulsa «Ejecutar» y espera el informe.
func ejecutarHasta(t *testing.T, a *dialogoAbierto) string {
	t.Helper()
	pulsarDelPie(t, a)
	return esperarInforme(t, a)
}

func esperarInforme(t *testing.T, a *dialogoAbierto) string {
	t.Helper()
	hasta(t, func() bool { return strings.Contains(enElDialogo(a), "Hechos: ") })
	return enElDialogo(a)
}

// aplicarEl pulsa lo que aplica en ese diálogo: el botón del pie o, en herramientas y
// propiedades, el de dentro.
func aplicarEl(t *testing.T, a *dialogoAbierto) {
	t.Helper()
	if a.botonAplicar != nil {
		pulsarDelPie(t, a)
		return
	}
	var b *Accion
	for _, o := range objetosDe(a.cuerpo) {
		if x, es := o.(*Accion); es && x.Icono == iconos.Ninguno { // «Añadir» lleva el suyo
			b = x
			break
		}
	}
	if b == nil || b.Inerte {
		t.Fatalf("no hay qué pulsar en %q", a.dlg.Titulo)
	}
	b.AlPulsar()
}

func rutasDe(t *testing.T, a *dialogoAbierto) *ui.AreaTexto {
	t.Helper()
	x, ok := primero[*ui.AreaTexto](objetosDe(a.cuerpo))
	if !ok {
		t.Fatal("no hay dónde escribir las rutas")
	}
	return x
}

func textoDelPDF(t *testing.T, datos []byte, clave string) string {
	t.Helper()
	doc, err := motor.LeerPDFConClave(datos, clave)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for i := range doc.NumPaginas() {
		s, err := doc.TextoPlano(i)
		if err != nil {
			t.Fatal(err)
		}
		out.WriteString(s + "\n")
	}
	return out.String()
}

func (d *driveDePrueba) datosDe(t *testing.T, nombre string) []byte {
	t.Helper()
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, f := range d.ficheros {
		if f.Name == nombre {
			vs := d.contenido[f.ID]
			return vs[len(vs)-1]
		}
	}
	t.Fatalf("no está %q", nombre)
	return nil
}

// Exportarlo va siempre el último, y lo que sale es de su formato y no se abre aquí.
func TestUnaAccionAcabaExportandolo(t *testing.T) {
	dir := descargasDePrueba(t)
	memoria := memoriaDePrueba{}
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(2, "x"), func(p *Pantalla) { p.Almacen = memoria })
	d.meter("acta.pdf", paginasDeTexto(1, "Texto del acta"))
	// Lo abre cualquiera, pero su autor no deja sacar lo que dice.
	entero, err := motor.LeerPDF(paginasDeTexto(1, "Reservado"))
	if err != nil {
		t.Fatal(err)
	}
	reservado, err := motor.ProtegerPDF(entero, motor.OpcionesProteccion{ContrasenaDueno: "mando"})
	if err != nil {
		t.Fatal(err)
	}
	d.meter("reservado.pdf", reservado)
	suelto := filepath.Join(t.TempDir(), "suelto.pdf")
	if err := os.WriteFile(suelto, paginasDeTexto(1, "Texto suelto"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.AlAbrirRuta = func(string) {}
	a := abrirAcciones(t, p)
	iconoDe(t, a, "Nueva acción").AlPulsar()
	entradaDe(t, a, "Nombre").PonerTexto("En texto")
	paso := anadirPaso(t, p, "Exportar a otro formato")
	if paso == nil || paso.dlg.Titulo != "Exportar a otro formato" || !strings.Contains(enElDialogo(paso), "Esto se guarda como un paso") {
		t.Fatal("no se elige cómo")
	}
	for _, o := range objetosDe(paso.cuerpo) {
		if e, es := o.(*ui.Entrada); es {
			t.Errorf("un paso pide %q", e.Rotulo)
		}
	}
	elegirDe(t, paso, "Formato", "Excel (.xlsx)")
	elegirDe(t, paso, "Hojas de cálculo", "Una por página")
	marcarEn(t, paso, "Solo las tablas")
	pulsarDelPie(t, paso)
	const excel, grises, limpiar = "Exportar: Excel (.xlsx)", "Pasar a grises", "Quitar los metadatos"
	if s := selectorDe(t, a, "Nuevo paso"); slices.Contains(s.Opciones, "Exportar a otro formato") {
		t.Error("se ofrece exportarlo otra vez")
	}
	anadirPaso(t, p, grises)
	anadirPaso(t, p, limpiar)
	if dice := enElDialogo(a); !strings.Contains(dice, "1. "+grises) || !strings.Contains(dice, "2. "+limpiar) || !strings.Contains(dice, "3. "+excel) {
		t.Errorf("los pasos son\n%s", dice)
	}
	for paso, quiero := range map[string][2]bool{grises: {true, false}, limpiar: {false, true}, excel: {true, true}} {
		if subir, bajar := iconoDe(t, a, "Subir: "+paso).Inerte, iconoDe(t, a, "Bajar: "+paso).Inerte; subir != quiero[0] || bajar != quiero[1] {
			t.Errorf("%s: subir apagado %v, bajar %v", paso, subir, bajar)
		}
	}
	// Al cambiarlo sale con lo que tenía.
	iconoDe(t, a, "Editar: "+excel).AlPulsar()
	paso = p.dialogo
	if s := selectorDe(t, paso, "Hojas de cálculo"); s.Opciones[s.Elegida] != "Una por página" || !casillasDe(objetosDe(paso.cuerpo))[0].marcada {
		t.Error("no trae lo elegido")
	}
	pulsarDelPie(t, paso)
	pulsarDelPie(t, a)
	if !strings.Contains(memoria["pdfAcciones"], `{"op":"exportar","exportar":{"formato":"xlsx","hojas":"pagina","solo_tablas":true,"nombres":{"tabla":"Tabla","pagina":"Página {n}","texto":"Texto"}}}`) {
		t.Errorf("se guarda %s", memoria["pdfAcciones"])
	}
	rutasDe(t, a).PonerTexto("/Nóminas/acta.pdf")
	if informe := ejecutarHasta(t, a); !strings.Contains(informe, "acta.pdf\n"+excel+": No hay ninguna tabla en esas páginas.") {
		t.Errorf("sin tablas dice\n%s", informe)
	}

	// En texto: junto al original, o en descargas si es del equipo.
	botonesDe(objetosDe(a.pie))["Volver"].AlPulsar()
	iconoDe(t, a, "Editar").AlPulsar()
	iconoDe(t, a, "Editar: "+excel).AlPulsar()
	elegirDe(t, p.dialogo, "Formato", "Texto (.txt)")
	pulsarDelPie(t, p.dialogo)
	pulsarDelPie(t, a)
	elegirVariosPDF = func(string) ([]string, error) { return []string{suelto}, nil }
	t.Cleanup(func() {
		elegirVariosPDF = func(s string) ([]string, error) { return ficheros.ElegirConTipos(s, "pdf") }
	})
	accionQueEmpieza(t, a, "Añadir PDF de este equipo").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "suelto.pdf") != nil })
	rutasDe(t, a).PonerTexto("/Nóminas/acta.pdf\n/Nóminas/reservado.pdf")
	informe := ejecutarHasta(t, a)
	for _, frase := range []string{"Hechos: 2. Sin cambios: 0. Con fallo: 1.", "acta (En texto).txt", "suelto (En texto).txt", "reservado.pdf\nExportar: Texto (.txt): Este documento pide que no se copie su contenido."} {
		if !strings.Contains(informe, frase) {
			t.Errorf("no dice %q:\n%s", frase, informe)
		}
	}
	for _, o := range objetosDe(a.cuerpo) {
		if x, es := o.(*ui.Enlace); es {
			t.Errorf("%q se abre como si fuera un PDF", x.Texto)
		}
	}
	if texto := string(d.datosDe(t, "acta (En texto).txt")); !strings.Contains(texto, "Texto del acta") {
		t.Errorf("sale %q", texto)
	}
	if texto, err := os.ReadFile(filepath.Join(dir, "suelto (En texto).txt")); err != nil || !strings.Contains(string(texto), "Texto suelto") {
		t.Errorf("en descargas sale %q, %v", texto, err)
	}
}

// El caso de verdad: el Bates sigue de un documento al siguiente, en el orden en que se leen,
// y el que falla ni para a los demás ni gasta números.
func TestUnaAccionPasaPorVariosDocumentos(t *testing.T) {
	dir := descargasDePrueba(t)
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(2, "x"), func(p *Pantalla) {
		p.Almacen = memoriaDePrueba{"pdfAcciones": `[{"nombre":"Número del juzgado","pasos":[
			{"op":"desproteger"},
			{"op":"paginas","campos":{"op":"bates","texto":"EXP-","digitos":"3"},"preguntar":true}]}]`}
	})
	d.meter("acta 10.pdf", paginasDeTexto(1, "diez"))
	d.meter("acta 2.pdf", paginasDeTexto(1, "dos"))
	d.meter("firmado.pdf", firmado(t))
	d.meter("roto.pdf", []byte("%PDF-1.7\nno lo es"))
	suelto := filepath.Join(t.TempDir(), "suelto.pdf")
	if err := os.WriteFile(suelto, paginasDeTexto(1, "suelto"), 0o600); err != nil {
		t.Fatal(err)
	}
	elegirVariosPDF = func(string) ([]string, error) { return []string{suelto, filepath.Join(dir, "no está.pdf")}, nil }
	t.Cleanup(func() {
		elegirVariosPDF = func(s string) ([]string, error) { return ficheros.ElegirConTipos(s, "pdf") }
	})
	var abierta string
	p.AlAbrirRuta = func(r string) { abierta = r }

	a := abrirAcciones(t, p)
	rutas := rutasDe(t, a)
	if rutas.Texto() != "/Nóminas/Contrato.pdf" {
		t.Errorf("se propone %q", rutas.Texto())
	}
	rutas.PonerTexto(" ")
	if !a.botonAplicar.Inerte {
		t.Error("sin ninguno se puede ejecutar")
	}
	rutas.PonerTexto("/Nóminas/\n/Nóminas/Contrato.pdf\n/Nóminas/no está.pdf")
	accionQueEmpieza(t, a, "Añadir PDF de este equipo").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "suelto.pdf") != nil })
	pulsarDelPie(t, a)
	// El Bates se pregunta, con lo guardado puesto; cancelar es no ejecutar.
	if p.dialogo == a {
		t.Fatal("no se pregunta el paso")
	}
	p.dialogo.descartar()
	if p.dialogo != a || strings.Contains(enElDialogo(a), "Hechos: ") || a.botonAplicar == nil {
		t.Fatal("cancelar la pregunta ejecuta")
	}
	pulsarDelPie(t, a)
	if e, _ := primero[*ui.Entrada](objetosDe(p.dialogo.cuerpo)); e.Texto() != "EXP-" {
		t.Errorf("la pregunta trae %q", e.Texto())
	}
	pulsarDelPie(t, p.dialogo)
	const quiero = "Hechos: 4. Sin cambios: 0. Con fallo: 4.\n" +
		"La numeración Bates sigue en el 6.\n" +
		"/Nóminas/no está.pdf\n"
	informe := esperarInforme(t, a)
	if !strings.HasPrefix(informe, quiero) {
		t.Errorf("el informe empieza por %q", informe)
	}
	for _, frase := range []string{
		"firmado.pdf\nNumeración Bates: EXP-: Está firmado y este cambio rompería sus firmas: no se ha tocado.",
		"roto.pdf\n",
		"no está.pdf\n",
	} {
		if !strings.Contains(informe, frase) {
			t.Errorf("no dice %q:\n%s", frase, informe)
		}
	}
	for nombre, numeros := range map[string][]string{
		"acta 2 (Número del juzgado).pdf": {"EXP-001"}, "acta 10 (Número del juzgado).pdf": {"EXP-002"},
		"Contrato (Número del juzgado).pdf": {"EXP-003", "EXP-004"},
	} {
		texto := textoDelPDF(t, d.datosDe(t, nombre), "")
		for _, n := range numeros {
			if !strings.Contains(texto, n) {
				t.Errorf("%s no lleva %s: %q", nombre, n, texto)
			}
		}
	}
	bajados, err := filepath.Glob(filepath.Join(dir, "suelto (*.pdf"))
	if err != nil || len(bajados) != 1 {
		t.Fatalf("en descargas hay %q, %v", bajados, err)
	}
	if datos, err := os.ReadFile(bajados[0]); err != nil || !strings.Contains(textoDelPDF(t, datos, ""), "EXP-005") {
		t.Error("el del equipo no sigue la cuenta", err)
	}
	for i := range 5 {
		if id := []string{"opaco-1", "opaco-2", "opaco-3", "opaco-4", "opaco-5"}[i]; d.versiones(id) != 1 {
			t.Errorf("el original %s ha cambiado", id)
		}
	}

	// Otra vez sobre la carpeta: las copias que ya dejó no pasan de nuevo.
	botonesDe(objetosDe(a.pie))["Volver"].AlPulsar()
	antes := len(d.nombres())
	pulsarDelPie(t, a)
	pulsarDelPie(t, p.dialogo)
	esperarInforme(t, a)
	if nuevos := d.nombres()[antes:]; len(nuevos) != 3 || slices.ContainsFunc(nuevos, func(n string) bool { return strings.Count(n, "(") != 1 }) {
		t.Errorf("la segunda vez deja %q", nuevos)
	}
	var copia *ui.Enlace
	for _, o := range objetosDe(a.cuerpo) {
		if x, ok := o.(*ui.Enlace); ok && strings.HasPrefix(x.Texto, "acta 2 ") {
			copia = x
		}
	}
	if copia == nil {
		t.Fatal("la copia no se puede abrir")
	}
	copia.AlPulsar()
	if abierta != "/Nóminas/"+copia.Texto || p.dialogo != nil {
		t.Errorf("abre %q", abierta)
	}
}

func TestQuitarElJavaScriptDeVariosDocumentos(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, conDeTodo(), func(p *Pantalla) {
		p.Almacen = memoriaDePrueba{"pdfAcciones": `[{"nombre":"Limpios","pasos":[{"op":"quitar-acciones"}]}]`}
	})
	d.meter("sin nada.pdf", paginasDeTexto(1, "x"))
	a := abrirAcciones(t, p)
	rutasDe(t, a).PonerTexto("/Nóminas/")
	pulsarDelPie(t, a)
	if informe := esperarInforme(t, a); !strings.HasPrefix(informe, "Hechos: 1. Sin cambios: 1. Con fallo: 0.") {
		t.Errorf("dice %q", informe)
	}
	doc, err := motor.LeerPDF(d.datosDe(t, "Contrato (Limpios).pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if quedan := doc.AccionesPDF(); quedan.Total != 2 || doc.Huella().ConJS {
		t.Errorf("quedan %+v", quedan.Acciones)
	}
}

// Proteger pide la contraseña cada vez, sin ninguna no sigue, y seguir con un firmado se elige.
func TestLaContrasenaSePideAlEjecutar(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, d, _ := abrirDeVerdad(t, firmado(t), func(p *Pantalla) { p.Almacen = memoria })
	a := abrirAcciones(t, p)
	elegirDe(t, a, "Acción", "Proteger con contraseña")
	marcarEn(t, a, "Cambiar también los firmados: la copia pierde sus firmas")
	pulsarDelPie(t, a)
	pide := p.dialogo
	pulsarDelPie(t, pide)
	if p.dialogo != pide {
		t.Fatal("sin contraseña sigue")
	}
	e, _ := primero[*ui.Entrada](objetosDe(pide.cuerpo))
	e.PonerTexto("abre")
	pulsarDelPie(t, pide)
	if informe := esperarInforme(t, a); !strings.HasPrefix(informe, "Hechos: 1. ") {
		t.Fatal(informe)
	}
	copia := d.datosDe(t, "Contrato (Proteger con contraseña).pdf")
	if _, err := motor.LeerPDF(copia); !errors.Is(err, motor.ErrPDFClaveIncorrecta) {
		t.Errorf("la copia se abre sin contraseña: %v", err)
	}
	textoDelPDF(t, copia, "abre")
	if strings.Contains(memoria["pdfAcciones"], "abre") {
		t.Error("se guarda la contraseña")
	}

	// La que se escribe para abrirlos vale para todos: quitar la contraseña por lotes.
	botonesDe(objetosDe(a.pie))["Volver"].AlPulsar()
	p.guardarAcciones([]accion{{Nombre: "Abrir", Pasos: []pasoDeAccion{{Op: "desproteger"}}}})
	a.descartar()
	a = abrirAcciones(t, p)
	rutasDe(t, a).PonerTexto("/Nóminas/Contrato (Proteger con contraseña).pdf\n/Nóminas/Contrato.pdf")
	entradaDe(t, a, "Contraseña de los que la pidan (opcional)").PonerTexto("abre")
	marcarEn(t, a, "Cambiar también los firmados: la copia pierde sus firmas")
	informe := ejecutarHasta(t, a)
	if !strings.HasPrefix(informe, "Hechos: 1. Sin cambios: 1. Con fallo: 0.") {
		t.Error(informe)
	}
	if nombres := d.nombres(); textoDelPDF(t, d.datosDe(t, nombres[len(nombres)-1]), "") == "" {
		t.Error("la copia no se lee")
	}
}

func TestPararUnaAccionDejaLosQueFaltan(t *testing.T) {
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(1, "x"), func(p *Pantalla) {
		p.Almacen = memoriaDePrueba{"pdfAcciones": `[{"nombre":"Girar","pasos":[{"op":"paginas","campos":{"op":"rotar","grados":"90"}}]}]`}
	})
	for range 5 {
		d.meter("otro.pdf", paginasDeTexto(1, "x"))
	}
	a := abrirAcciones(t, p)
	// Sin ninguno, o con demasiados, no se empieza.
	rutasDe(t, a).PonerTexto("/")
	pulsarDelPie(t, a)
	hasta(t, func() bool { return a.fallo == "No hay ningún PDF en esas rutas." })
	elegirVariosPDF = func(string) ([]string, error) { return make([]string, motor.MaxFormulariosReunidos+1), nil }
	t.Cleanup(func() {
		elegirVariosPDF = func(s string) ([]string, error) { return ficheros.ElegirConTipos(s, "pdf") }
	})
	accionQueEmpieza(t, a, "Añadir PDF de este equipo").AlPulsar()
	hasta(t, func() bool { return accionQueEmpieza(t, a, "Añadir PDF de este equipo") == nil })
	pulsarDelPie(t, a)
	hasta(t, func() bool { return a.fallo == "Como mucho, 500 documentos de una vez." })
	a.descartar()
	a = abrirAcciones(t, p)
	rutasDe(t, a).PonerTexto("/Nóminas/")
	pulsarDelPie(t, a)
	a.dlg.Descartar() // cerrar a medias es parar
	informe := esperarInforme(t, a)
	if p.dialogo != a || !strings.HasPrefix(informe, "Hechos: 0. Sin cambios: 0. Con fallo: 0.\nSe ha parado. Sin empezar: 6.") {
		t.Errorf("parada, dice %q", informe)
	}
	if n := len(d.nombres()); n != 6 {
		t.Errorf("hay %d", n)
	}
	a.dlg.Descartar()
	if p.dialogo != nil {
		t.Error("acabada, no se cierra")
	}
}

// Exportar datos de formulario en lote: va al final, admite XFDF/FDF/JSON/CSV, se guarda y se
// ejecuta dejando la copia exportada y omitiendo sin fallo los PDF sin campos.
func TestUnaAccionExportaDatosDeFormulario(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, d, _ := abrirDeVerdad(t, formularioDeDatos(t, "Ana"), func(p *Pantalla) { p.Almacen = memoria })
	d.meter("sinCampos.pdf", paginasDeTexto(1, "solo texto"))
	p.AlAbrirRuta = func(string) {}

	a := abrirAcciones(t, p)
	iconoDe(t, a, "Nueva acción").AlPulsar()
	entradaDe(t, a, "Nombre").PonerTexto("Datos")
	paso := anadirPaso(t, p, p.t("pdf.batch.exportForm"))
	if paso == nil {
		t.Fatal("exportar-formulario no abrió su diálogo")
	}
	sel := selectorDe(t, paso, p.t("pdf.batch.exportFormFormat"))
	if !slices.Equal(sel.Opciones, []string{"XFDF", "FDF", "JSON", "CSV"}) {
		t.Errorf("formatos = %q", sel.Opciones)
	}
	elegirDe(t, paso, p.t("pdf.batch.exportFormFormat"), "JSON")
	pulsarDelPie(t, paso)

	// Como paso terminal, no ofrece otro terminal y los demás se insertan antes.
	if s := selectorDe(t, a, "Nuevo paso"); slices.Contains(s.Opciones, p.t("pdf.batch.exportForm")) ||
		slices.Contains(s.Opciones, p.t("pdf.batch.protectCert")) ||
		slices.Contains(s.Opciones, "Exportar a otro formato") {
		t.Errorf("tras un terminal siguen ofreciéndose terminales: %q", s.Opciones)
	}
	anadirPaso(t, p, "Quitar los metadatos")
	nombreJSON := p.t("pdf.batch.exportForm") + ": JSON"
	if dice := enElDialogo(a); !strings.Contains(dice, "1. Quitar los metadatos") || !strings.Contains(dice, "2. "+nombreJSON) {
		t.Errorf("orden de pasos:\n%s", dice)
	}
	if subir, bajar := iconoDe(t, a, "Subir: "+nombreJSON).Inerte, iconoDe(t, a, "Bajar: "+nombreJSON).Inerte; !subir || !bajar {
		t.Errorf("el terminal se puede mover: subir=%v bajar=%v", subir, bajar)
	}

	// Reabrir para editar recuerda JSON y permite pasar a CSV.
	iconoDe(t, a, "Editar: "+nombreJSON).AlPulsar()
	paso = p.dialogo
	if s := selectorDe(t, paso, p.t("pdf.batch.exportFormFormat")); s.Opciones[s.Elegida] != "JSON" {
		t.Errorf("al editar trae %q", s.Opciones[s.Elegida])
	}
	elegirDe(t, paso, p.t("pdf.batch.exportFormFormat"), "CSV")
	pulsarDelPie(t, paso)
	// Dejar solo exportar-formulario para comprobar que sinCampos.pdf queda «Sin cambios».
	iconoDe(t, a, "Quitar: Quitar los metadatos").AlPulsar()
	pulsarDelPie(t, a)

	if guardado := memoria["pdfAcciones"]; !strings.Contains(guardado, `"op":"exportar-formulario"`) || !strings.Contains(guardado, `"formato":"csv"`) {
		t.Errorf("se guardó %s", guardado)
	}
	leidas := p.leerAcciones()
	if len(leidas) != 4 || len(leidas[3].Pasos) != 1 || leidas[3].Pasos[0].Op != opExportarFormulario || leidas[3].Pasos[0].Campos["formato"] != "csv" {
		t.Fatalf("al recargar sale %+v", leidas)
	}

	rutasDe(t, a).PonerTexto("/Nóminas/Contrato.pdf\n/Nóminas/sinCampos.pdf")
	informe := ejecutarHasta(t, a)
	if !strings.HasPrefix(informe, "Hechos: 1. Sin cambios: 1. Con fallo: 0.") {
		t.Fatalf("informe:\n%s", informe)
	}
	for _, o := range objetosDe(a.cuerpo) {
		if x, es := o.(*ui.Enlace); es {
			t.Errorf("%q no debería abrirse como PDF", x.Texto)
		}
	}
	csv := string(d.datosDe(t, "Contrato (Datos).csv"))
	if !strings.Contains(csv, "Ana") {
		t.Errorf("CSV exportado = %q", csv)
	}
}

func parCertificadoRSADePrueba(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "Destinatario Lote"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDataEncipherment,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		t.Fatal(err)
	}
	pk, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk})
}

// Proteger con certificado en lote: carga PEM desde fichero o texto, guarda permisos, va al
// final y cifra el PDF con Adobe.PubSec para el destinatario.
func TestUnaAccionProtegeConCertificado(t *testing.T) {
	memoria := memoriaDePrueba{}
	p, d, _ := abrirDeVerdad(t, paginasDeTexto(1, "Documento reservado del lote"), func(p *Pantalla) { p.Almacen = memoria })
	p.AlAbrirRuta = func(string) {}
	certPEM, keyPEM := parCertificadoRSADePrueba(t)
	rutaCert := filepath.Join(t.TempDir(), "dest.pem")
	if err := os.WriteFile(rutaCert, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	anterior := elegirCertificadosLote
	t.Cleanup(func() { elegirCertificadosLote = anterior })
	elegirCertificadosLote = func(string) ([]string, error) { return []string{rutaCert}, nil }

	a := abrirAcciones(t, p)
	iconoDe(t, a, "Nueva acción").AlPulsar()
	entradaDe(t, a, "Nombre").PonerTexto("Sobre")
	paso := anadirPaso(t, p, p.t("pdf.batch.protectCert"))
	if paso == nil {
		t.Fatal("proteger-certificado no abrió su diálogo")
	}
	if !paso.botonAplicar.Inerte {
		t.Error("sin certificados se puede aplicar")
	}
	if !strings.Contains(enElDialogo(paso), p.t("pdf.batch.protectCertLast")) ||
		!strings.Contains(enElDialogo(paso), p.t("pdf.batch.protectCertHint")) {
		t.Errorf("faltan avisos en el diálogo:\n%s", enElDialogo(paso))
	}
	area, _ := primero[*ui.AreaTexto](objetosDe(paso.cuerpo))
	area.PonerTexto("esto no es un certificado")
	pulsarDelPie(t, paso)
	if p.dialogo != paso || paso.fallo == "" {
		t.Fatal("un PEM inválido no muestra fallo")
	}
	area.PonerTexto("")
	accionQueEmpieza(t, paso, p.t("pdf.batch.protectCertPick")).AlPulsar()
	hasta(t, func() bool { return strings.Contains(area.Texto(), "BEGIN CERTIFICATE") })
	// Quitar copiar y modificar, dejando imprimir.
	marcarEn(t, paso, p.t("pdf.permission.copiar"))
	marcarEn(t, paso, p.t("pdf.permission.modificar"))
	pulsarDelPie(t, paso)

	if p.dialogo != a || !strings.Contains(enElDialogo(a), p.t("pdf.batch.protectCertLast")) {
		t.Fatalf("no vuelve a la acción con el aviso de paso final:\n%s", enElDialogo(a))
	}
	if s := selectorDe(t, a, "Nuevo paso"); slices.Contains(s.Opciones, p.t("pdf.batch.protectCert")) ||
		slices.Contains(s.Opciones, p.t("pdf.batch.exportForm")) ||
		slices.Contains(s.Opciones, "Exportar a otro formato") {
		t.Errorf("tras proteger-certificado siguen ofreciéndose terminales: %q", s.Opciones)
	}
	pulsarDelPie(t, a)

	guardado := memoria["pdfAcciones"]
	if !strings.Contains(guardado, `"op":"proteger-certificado"`) || !strings.Contains(guardado, "BEGIN CERTIFICATE") {
		t.Errorf("se guardó %s", guardado)
	}
	leidas := p.leerAcciones()
	ultimo := leidas[len(leidas)-1].Pasos[0]
	if ultimo.Op != opProtegerCertificado || strings.Contains(ultimo.Campos["permisos"], "copiar") || strings.Contains(ultimo.Campos["permisos"], "modificar") {
		t.Fatalf("paso recargado = %+v", ultimo)
	}

	rutasDe(t, a).PonerTexto("/Nóminas/Contrato.pdf")
	informe := ejecutarHasta(t, a)
	if !strings.HasPrefix(informe, "Hechos: 1. Sin cambios: 0. Con fallo: 0.") {
		t.Fatalf("informe:\n%s", informe)
	}
	copia := d.datosDe(t, "Contrato (Sobre).pdf")
	if _, err := motor.LeerPDF(copia); !errors.Is(err, motor.ErrPDFCertificadoNecesario) {
		t.Fatalf("sin certificado esperaba ErrPDFCertificadoNecesario, salió %v", err)
	}
	ficha, err := motor.FichaDeCertificadoPDF(copia, motor.CertificadoApertura{CertificadoPEM: certPEM, ClavePEM: keyPEM})
	if err != nil {
		t.Fatalf("FichaDeCertificadoPDF: %v", err)
	}
	doc, err := motor.LeerPDFConClave(copia, ficha)
	if err != nil {
		t.Fatalf("LeerPDFConClave: %v", err)
	}
	txt, err := doc.TextoPlano(0)
	if err != nil || !strings.Contains(txt, "Documento reservado del lote") {
		t.Errorf("texto descifrado = %q, err=%v", txt, err)
	}
	perms := doc.PermisosDelDocumento()
	if perms.Copiar || perms.Modificar || !perms.Imprimir {
		t.Errorf("permisos aplicados = %+v", perms)
	}
}
