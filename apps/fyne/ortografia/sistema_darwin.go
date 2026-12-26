// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package ortografia

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"
	"unsafe"

	"fyne.io/fyne/v2"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Hay dice si el sistema puede revisar alguno de esos idiomas. macOS trae el corrector siempre, y
// cuáles tiene solo se le pregunta desde el hilo de la interfaz: lo hace delSistema.
func Hay(idiomas []string) bool { return len(idiomas) > 0 }

// corrector es NSSpellChecker, que es de AppKit y se usa desde el hilo principal.
type corrector struct {
	id     objc.ID
	idioma objc.ID // una NSString que se queda
}

// rango es NSRange.
type rango struct{ Desde, Largo uint }

var cargarAppKit = sync.OnceValue(func() bool {
	_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_GLOBAL|purego.RTLD_LAZY)
	return err == nil
})

func delSistema(idioma string) (d diccionario) {
	if !cargarAppKit() {
		return nil
	}
	enElPrincipal(func() {
		id := objc.ID(objc.GetClass("NSSpellChecker")).Send(objc.RegisterName("sharedSpellChecker"))
		if id == 0 {
			return
		}
		if suyo := elQueTiene(lista(id.Send(objc.RegisterName("availableLanguages"))), idioma); suyo != "" {
			d = &corrector{id: id, idioma: cadena(suyo).Send(objc.RegisterName("retain"))}
		}
	})
	return d
}

func enElPrincipal(f func()) {
	fyne.DoAndWait(func() {
		// El pozo es del hilo: si Go mueve esto a otro antes de vaciarlo, revienta. En la app
		// ya es el principal; en las pruebas, no.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		pozo := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
		defer pozo.Send(objc.RegisterName("drain"))
		f()
	})
}

func (c *corrector) Sabe(palabra string) (bien bool) {
	enElPrincipal(func() {
		mal := objc.Send[rango](c.id,
			objc.RegisterName("checkSpellingOfString:startingAt:language:wrap:inSpellDocumentWithTag:wordCount:"),
			cadena(palabra), 0, c.idioma, false, 0, unsafe.Pointer(nil))
		bien = mal.Largo == 0
	})
	return bien
}

func (c *corrector) Sugiere(palabra string) (salen []string) {
	enElPrincipal(func() {
		salen = lista(c.id.Send(objc.RegisterName("guessesForWordRange:inString:language:inSpellDocumentWithTag:"),
			rango{0, uint(len(utf16.Encode([]rune(palabra))))}, cadena(palabra), c.idioma, 0))
	})
	return salen[:min(len(salen), maxSugerencias)]
}

func (c *corrector) Aprende(palabra string) {
	enElPrincipal(func() { c.id.Send(objc.RegisterName("learnWord:"), cadena(palabra)) })
}

func cadena(s string) objc.ID {
	return objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), strings.ReplaceAll(s, "\x00", "")+"\x00")
}

func lista(nsarray objc.ID) []string {
	if nsarray == 0 {
		return nil
	}
	n := objc.Send[uint](nsarray, objc.RegisterName("count"))
	salen := make([]string, 0, n)
	for i := range n {
		salen = append(salen, objc.Send[string](nsarray.Send(objc.RegisterName("objectAtIndex:"), i), objc.RegisterName("UTF8String")))
	}
	return slices.Clip(salen)
}
