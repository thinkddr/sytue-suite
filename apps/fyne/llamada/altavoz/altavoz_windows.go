// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

// gocritic lee este fichero ya pasado por cgo y da avisos de otro código («dupImport»
// de `C` y `unsafe`): se silencia en el fichero, y el resto de linters sí lo miran.
//
//nolint:gocritic // cgo: los avisos no son de este fichero, ver arriba
package altavoz

/*
#cgo LDFLAGS: -lole32 -loleaut32 -lmsdmo -ldmoguids -lwmcodecdspuuid -luuid -lpropsys
#define COBJMACROS
#include <windows.h>
#include <initguid.h>
#include <mediaobj.h>
#include <dmo.h>
#include <propsys.h>
#include <uuids.h>
#include <wmcodecdsp.h>
#include <stdint.h>
#include <stdlib.h>

extern void sytueVozEntradaWin(int16_t *pcm, int n);

// Las propiedades del DSP de voz (wmcodecdsp.h no las trae en MinGW).
DEFINE_PROPERTYKEY(SYTUE_AEC_SYSTEM_MODE, 0x6f52c567, 0x0360, 0x4bd2, 0x96, 0x17, 0xcc, 0xbf, 0x14, 0x21, 0xc9, 0x39, 2);
DEFINE_PROPERTYKEY(SYTUE_AEC_SOURCE_MODE, 0x6f52c567, 0x0360, 0x4bd2, 0x96, 0x17, 0xcc, 0xbf, 0x14, 0x21, 0xc9, 0x39, 3);

// Un IMediaBuffer mínimo sobre un búfer fijo: el DSP escribe ahí su salida.
typedef struct {
	IMediaBufferVtbl *lpVtbl;
	BYTE datos[16000];
	DWORD largo;
} Buf;

static HRESULT STDMETHODCALLTYPE bQI(IMediaBuffer *b, REFIID r, void **o) {
	if (IsEqualIID(r, &IID_IUnknown) || IsEqualIID(r, &IID_IMediaBuffer)) { *o = b; return S_OK; }
	*o = NULL;
	return E_NOINTERFACE;
}
static ULONG STDMETHODCALLTYPE bAdd(IMediaBuffer *b) { return 1; }
static ULONG STDMETHODCALLTYPE bRel(IMediaBuffer *b) { return 1; }
static HRESULT STDMETHODCALLTYPE bSet(IMediaBuffer *b, DWORD n) { ((Buf *)b)->largo = n; return S_OK; }
static HRESULT STDMETHODCALLTYPE bMax(IMediaBuffer *b, DWORD *n) { *n = sizeof(((Buf *)b)->datos); return S_OK; }
static HRESULT STDMETHODCALLTYPE bGet(IMediaBuffer *b, BYTE **p, DWORD *n) {
	if (p) *p = ((Buf *)b)->datos;
	if (n) *n = ((Buf *)b)->largo;
	return S_OK;
}
static IMediaBufferVtbl bVtbl = {bQI, bAdd, bRel, bSet, bMax, bGet};

typedef struct {
	HANDLE listo;
	HRESULT hr;
	volatile LONG parar;
} estadoVozWin;

static estadoVozWin *estadoActual;
static HANDLE hilo;

// leerVoz crea, usa y suelta el DSP de captura de voz dentro del mismo hilo MTA: así no
// choca con el apartamento STA del hilo que llama, y si al cerrar no acaba en plazo no
// hay use-after-free (el propio hilo suelta dmo y su estado al salir).
static DWORD WINAPI leerVoz(LPVOID p) {
	estadoVozWin *st = (estadoVozWin *)p;
	HRESULT co = CoInitializeEx(NULL, COINIT_MULTITHREADED);
	IMediaObject *dmo = NULL;
	HRESULT hr = CoCreateInstance(&CLSID_CWMAudioAEC, NULL, CLSCTX_INPROC_SERVER, &IID_IMediaObject, (void **)&dmo);
	if (FAILED(hr)) goto fallo;
	{
		IPropertyStore *ps = NULL;
		if (SUCCEEDED(IMediaObject_QueryInterface(dmo, &IID_IPropertyStore, (void **)&ps))) {
			PROPVARIANT v;
			PropVariantInit(&v);
			v.vt = VT_I4;
			v.lVal = 0; // SINGLE_CHANNEL_AEC
			IPropertyStore_SetValue(ps, &SYTUE_AEC_SYSTEM_MODE, &v);
			v.vt = VT_BOOL;
			v.boolVal = VARIANT_TRUE;
			IPropertyStore_SetValue(ps, &SYTUE_AEC_SOURCE_MODE, &v);
			IPropertyStore_Release(ps);
		}
	}
	{
		DMO_MEDIA_TYPE t;
		if (FAILED(hr = MoInitMediaType(&t, sizeof(WAVEFORMATEX)))) goto fallo;
		t.majortype = MEDIATYPE_Audio;
		t.subtype = MEDIASUBTYPE_PCM;
		t.formattype = FORMAT_WaveFormatEx;
		t.bFixedSizeSamples = TRUE;
		t.lSampleSize = 2;
		WAVEFORMATEX *f = (WAVEFORMATEX *)t.pbFormat;
		f->wFormatTag = WAVE_FORMAT_PCM;
		f->nChannels = 1;
		f->nSamplesPerSec = 16000;
		f->nAvgBytesPerSec = 32000;
		f->nBlockAlign = 2;
		f->wBitsPerSample = 16;
		f->cbSize = 0;
		hr = IMediaObject_SetOutputType(dmo, 0, &t, 0);
		MoFreeMediaType(&t);
		if (FAILED(hr)) goto fallo;
	}
	if (FAILED(hr = IMediaObject_AllocateStreamingResources(dmo))) goto fallo;
	st->hr = S_OK;
	SetEvent(st->listo);
	{
		Buf buf = {&bVtbl, {0}, 0};
		int16_t sube[16000 * 3];
		int16_t previa = 0;
		while (!InterlockedCompareExchange(&st->parar, 0, 0)) {
			DMO_OUTPUT_DATA_BUFFER o = {0};
			o.pBuffer = (IMediaBuffer *)&buf;
			DWORD estado;
			do {
				buf.largo = 0;
				o.dwStatus = 0;
				if (FAILED(IMediaObject_ProcessOutput(dmo, 0, 1, &o, &estado))) break;
				int n = (int)(buf.largo / 2);
				int16_t *m = (int16_t *)buf.datos;
				for (int i = 0; i < n; i++) {
					int a = previa, b = m[i];
					sube[3 * i] = (int16_t)((2 * a + b) / 3);
					sube[3 * i + 1] = (int16_t)((a + 2 * b) / 3);
					sube[3 * i + 2] = (int16_t)b;
					previa = m[i];
				}
				if (n > 0) sytueVozEntradaWin(sube, 3 * n);
			} while (o.dwStatus & DMO_OUTPUT_DATA_BUFFERF_INCOMPLETE);
			Sleep(10);
		}
	}
	IMediaObject_FreeStreamingResources(dmo);
	IMediaObject_Release(dmo);
	if (SUCCEEDED(co)) CoUninitialize();
	free(st);
	return 0;
fallo:
	if (dmo) IMediaObject_Release(dmo);
	st->hr = hr;
	SetEvent(st->listo);
	if (SUCCEEDED(co)) CoUninitialize();
	return 0;
}

static void sytueVozCerrarWin(void);

// sytueVozAbrirWin arranca el DSP de captura de voz de Windows (el de Skype y Teams) en
// modo fuente: él abre el micro y el altavoz por omisión y resta del micro lo que suena.
static HRESULT sytueVozAbrirWin(void) {
	sytueVozCerrarWin();
	estadoVozWin *st = (estadoVozWin *)calloc(1, sizeof *st);
	if (!st) return E_OUTOFMEMORY;
	st->listo = CreateEvent(NULL, TRUE, FALSE, NULL);
	if (!st->listo) { free(st); return E_FAIL; }
	st->hr = E_FAIL;
	HANDLE h = CreateThread(NULL, 0, leerVoz, st, 0, NULL);
	if (!h) { CloseHandle(st->listo); free(st); return E_FAIL; }
	WaitForSingleObject(st->listo, 5000);
	HRESULT hr = st->hr;
	CloseHandle(st->listo);
	st->listo = NULL;
	if (FAILED(hr)) {
		InterlockedExchange(&st->parar, 1);
		if (WaitForSingleObject(h, 2000) == WAIT_OBJECT_0) free(st);
		CloseHandle(h);
		return hr;
	}
	estadoActual = st;
	hilo = h;
	return S_OK;
}

static void sytueVozCerrarWin(void) {
	if (estadoActual) {
		InterlockedExchange(&estadoActual->parar, 1);
		estadoActual = NULL;
	}
	if (hilo) {
		WaitForSingleObject(hilo, 2000);
		CloseHandle(hilo);
		hilo = NULL;
	}
}
*/
import "C"

import (
	"sync"
	"unsafe"

	"github.com/gen2brain/malgo"
)

// La tarjeta de Windows: el micrófono por el DSP de captura de voz (CLSID_CWMAudioAEC),
// que quita el eco de lo que suena por el altavoz por omisión, y el altavoz por
// miniaudio. Si el DSP no arranca, miniaudio en los dos sentidos, sin eco.
//
// ponytail: SIN PROBAR en un Windows de verdad; compila y enlaza con MinGW en el frontal.
// Lo que falta verlo es que el DSP arranque en un equipo con su micro, y medir el eco
// como hace eco_darwin_test.go en macOS.

var (
	winMu     sync.Mutex
	winVidaMu sync.Mutex
	winTrozos *trozos
)

//export sytueVozEntradaWin
func sytueVozEntradaWin(pcm *C.int16_t, n C.int) {
	winMu.Lock()
	t := winTrozos
	winMu.Unlock()
	if t != nil && n > 0 {
		t.capturar(unsafe.Slice((*int16)(unsafe.Pointer(pcm)), int(n)))
	}
}

func abrirSistema(capturado, reproducir func([]int16)) (func(), error) {
	winVidaMu.Lock()
	t := &trozos{capturado: capturado, reproducir: reproducir}
	winMu.Lock()
	winTrozos = t
	winMu.Unlock()
	abierto := C.sytueVozAbrirWin() == 0
	winVidaMu.Unlock()
	if !abierto {
		winMu.Lock()
		if winTrozos == t {
			winTrozos = nil
		}
		winMu.Unlock()
		return abrirMiniaudio(capturado, reproducir, Sistema{}, malgo.Duplex)
	}
	cerrarAltavoz, err := abrirMiniaudio(nil, reproducir, Sistema{}, malgo.Playback)
	if err != nil {
		winVidaMu.Lock()
		C.sytueVozCerrarWin()
		winVidaMu.Unlock()
		winMu.Lock()
		if winTrozos == t {
			winTrozos = nil
		}
		winMu.Unlock()
		return nil, err
	}
	var una sync.Once
	return func() {
		una.Do(func() {
			cerrarAltavoz()
			winVidaMu.Lock()
			C.sytueVozCerrarWin()
			winVidaMu.Unlock()
			winMu.Lock()
			if winTrozos == t {
				winTrozos = nil
			}
			winMu.Unlock()
		})
	}, nil
}
