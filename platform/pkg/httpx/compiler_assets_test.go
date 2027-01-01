// SPDX-License-Identifier: Apache-2.0
package httpx

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

type observedCompilerFS struct {
	fs.FS
	reads *int
}

func (f observedCompilerFS) Open(name string) (fs.File, error) { *f.reads++; return f.FS.Open(name) }

func TestCompilerModulesAreAllowlistedLazyAndDigestBound(t *testing.T) {
	files := fstest.MapFS{"core/core.wasm": &fstest.MapFile{Data: []byte("core-artifact")}, "core/wasm_exec.js": &fstest.MapFile{Data: []byte("runtime")}, "office/core.wasm": &fstest.MapFile{Data: []byte("office-artifact")}, "office/wasm_exec.js": &fstest.MapFile{Data: []byte("runtime")}, "mail/core.wasm": &fstest.MapFile{Data: []byte("mail-artifact")}, "mail/wasm_exec.js": &fstest.MapFile{Data: []byte("runtime")}, "pdf/core.wasm": &fstest.MapFile{Data: []byte("pdf-artifact")}, "pdf/wasm_exec.js": &fstest.MapFile{Data: []byte("runtime")}}
	reads := 0
	a := NewCompilerAssets(observedCompilerFS{FS: files, reads: &reads}, map[string]string{"core": "core", "office": "office", "mail": "mail", "pdf": "pdf"})
	get := func(query, asset string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		a.Serve(w, httptest.NewRequest(http.MethodGet, "http://fixture.test/api/client-core/"+asset+query, http.NoBody), asset)
		return w
	}
	for _, query := range []string{"?module=../../", "?module=office&module=core", "?module=", "?other=office"} {
		if w := get(query, "manifest.json"); w.Code != 400 {
			t.Fatal("invalid module reached assets", query, w.Code)
		}
	}
	if reads != 0 {
		t.Fatal("invalid module read compiler bytes")
	}
	w := get("", "manifest.json")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	var manifest struct {
		ID   string `json:"module_id"`
		Wasm string `json:"wasm_sha256"`
	}
	if json.Unmarshal(w.Body.Bytes(), &manifest) != nil || manifest.ID != "core" || len(manifest.Wasm) != 64 {
		t.Fatal("core manifest binding")
	}
	coreReads := reads
	if w = get("?sha256="+manifest.Wasm, "core.wasm"); w.Code != 200 || w.Body.String() != "core-artifact" {
		t.Fatal("pinned artifact", w.Code)
	}
	if reads != coreReads {
		t.Fatal("compiler was loaded more than once")
	}
	if w = get("?module=office", "manifest.json"); w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &manifest) != nil || manifest.ID != "office" {
		t.Fatal("lazy office manifest")
	}
	if reads <= coreReads {
		t.Fatal("office was not loaded lazily")
	}
	officeReads := reads
	if w = get("?module=mail", "manifest.json"); w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &manifest) != nil || manifest.ID != "mail" {
		t.Fatal("lazy Mail manifest")
	}
	if reads <= officeReads {
		t.Fatal("Mail module was not loaded on demand")
	}
	if w = get("?module=mail&sha256="+manifest.Wasm, "core.wasm"); w.Code != 200 || w.Body.String() != "mail-artifact" {
		t.Fatal("Mail artifact is not pinned", w.Code)
	}
	if w = get("?module=core&sha256="+manifest.Wasm, "core.wasm"); w.Code != 412 {
		t.Fatal("cross-module digest accepted", w.Code)
	}
	// El motor de PDF del estudio de la bóveda (ADR 0086) se sirve igual: bajo demanda y
	// atado a su huella.
	mailReads := reads
	if w = get("?module=pdf", "manifest.json"); w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &manifest) != nil || manifest.ID != "pdf" {
		t.Fatal("lazy PDF manifest")
	}
	if reads <= mailReads {
		t.Fatal("PDF module was not loaded on demand")
	}
	if w = get("?module=pdf&sha256="+manifest.Wasm, "core.wasm"); w.Code != 200 || w.Body.String() != "pdf-artifact" {
		t.Fatal("PDF artifact is not pinned", w.Code)
	}
}

func TestCompilerAssetsSupportsETag304(t *testing.T) {
	files := fstest.MapFS{
		"core/core.wasm":    &fstest.MapFile{Data: []byte("core-artifact")},
		"core/wasm_exec.js": &fstest.MapFile{Data: []byte("runtime")},
	}
	a := NewCompilerAssets(files, map[string]string{"core": "core"})

	req := httptest.NewRequest(http.MethodGet, "http://fixture.test/api/client-core/manifest.json", http.NoBody)
	w := httptest.NewRecorder()
	a.Serve(w, req, "manifest.json")
	if w.Code != http.StatusOK {
		t.Fatalf("manifest status = %d", w.Code)
	}
	manifestETag := w.Header().Get("ETag")
	if manifestETag == "" || w.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("manifest headers: ETag=%q Cache-Control=%q", manifestETag, w.Header().Get("Cache-Control"))
	}
	var manifest struct {
		Wasm string `json:"wasm_sha256"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &manifest); err != nil {
		t.Fatal(err)
	}

	// Matching If-None-Match (exact, weak, and list) returns 304 without body.
	for _, inm := range []string{manifestETag, "W/" + manifestETag, `"other", ` + manifestETag} {
		req304 := httptest.NewRequest(http.MethodGet, "http://fixture.test/api/client-core/manifest.json", http.NoBody)
		req304.Header.Set("If-None-Match", inm)
		w304 := httptest.NewRecorder()
		a.Serve(w304, req304, "manifest.json")
		if w304.Code != http.StatusNotModified || w304.Body.Len() != 0 {
			t.Fatalf("manifest inm=%q: status=%d body=%d", inm, w304.Code, w304.Body.Len())
		}
	}

	// Mismatched If-None-Match returns 200 with full body.
	reqMiss := httptest.NewRequest(http.MethodGet, "http://fixture.test/api/client-core/manifest.json", http.NoBody)
	reqMiss.Header.Set("If-None-Match", `"stale"`)
	wMiss := httptest.NewRecorder()
	a.Serve(wMiss, reqMiss, "manifest.json")
	if wMiss.Code != http.StatusOK || wMiss.Body.Len() == 0 {
		t.Fatalf("manifest mismatch: status=%d body=%d", wMiss.Code, wMiss.Body.Len())
	}

	// Artifact also supports If-None-Match -> 304.
	reqArt := httptest.NewRequest(http.MethodGet, "http://fixture.test/api/client-core/core.wasm?sha256="+manifest.Wasm, http.NoBody)
	wArt := httptest.NewRecorder()
	a.Serve(wArt, reqArt, "core.wasm")
	artETag := wArt.Header().Get("ETag")
	if wArt.Code != http.StatusOK || artETag == "" {
		t.Fatalf("artifact: status=%d ETag=%q", wArt.Code, artETag)
	}
	reqArt304 := httptest.NewRequest(http.MethodGet, "http://fixture.test/api/client-core/core.wasm?sha256="+manifest.Wasm, http.NoBody)
	reqArt304.Header.Set("If-None-Match", artETag)
	wArt304 := httptest.NewRecorder()
	a.Serve(wArt304, reqArt304, "core.wasm")
	if wArt304.Code != http.StatusNotModified || wArt304.Body.Len() != 0 {
		t.Fatalf("artifact 304: status=%d body=%d", wArt304.Code, wArt304.Body.Len())
	}
}
