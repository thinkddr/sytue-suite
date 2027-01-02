/*
 * SPDX-License-Identifier: Apache-2.0
 * Copyright (c) 2026 Daniel Delgado Ramos
 *
 * Genera los textos de la ficha de Google Play de cada app (`<app>/<idioma>/*.txt`) a
 * partir del catálogo de www, que ya está en los 26 idiomas: las fichas dicen lo mismo
 * que la web y no hay una segunda traducción que mantener. Lo que la app del TELÉFONO no
 * hace (atajos de teclado, arrastrar, el cliente de escritorio, cámara, «en tu navegador»)
 * se deja fuera clave a clave, abajo. `bun apps/fyne/play/generar.ts` desde la raíz.
 *
 * Y, con las MISMAS fichas, los textos de la App Store (`../appstore/<app>/<locale>/*.txt`):
 * un generador y no dos, para que las dos tiendas no puedan decir cosas distintas.
 *
 * Con `--comprobar` no escribe nada: dice qué ficheros no son ya lo que generaría y sale
 * con 1. Lo usa `apps/frontend/apps/www/src/i18n/fichas-tiendas.test.ts`, porque cambiar
 * un texto de www sin regenerar deja las fichas publicadas diciendo lo de antes (pasó al
 * unificar el trato: las fichas seguían tuteando en alemán, estonio, húngaro y rumano).
 */
import { execFileSync } from "node:child_process";
import {
  existsSync,
  mkdirSync,
  readFileSync,
  rmSync,
  writeFileSync as escribirEnDisco,
} from "node:fs";
import { dirname, join, relative } from "node:path";

const COMPROBAR = process.argv.includes("--comprobar");
const distintos: string[] = [];
// Todo lo que este generador escribe pasa por aquí: en `--comprobar`, compara.
const writeFileSync = (f: string, contenido: string) => {
  if (!COMPROBAR) return escribirEnDisco(f, contenido);
  if (!existsSync(f) || readFileSync(f, "utf8") !== contenido)
    distintos.push(f);
};
const quitar = (f: string) => {
  if (!COMPROBAR) return rmSync(f, { force: true });
  if (existsSync(f)) distintos.push(f);
};
const crearDirectorio = (d: string) => {
  if (!COMPROBAR) mkdirSync(d, { recursive: true });
};

const AQUI = dirname(new URL(import.meta.url).pathname);
const WWW = join(AQUI, "../../frontend/apps/www/src/i18n/messages");

// Idioma de la suite → código de Play. `ga` y `mt` no están entre los de Play Console.
const IDIOMAS: Record<string, string> = {
  bg: "bg",
  cs: "cs-CZ",
  da: "da-DK",
  de: "de-DE",
  el: "el-GR",
  en: "en-US",
  es: "es-ES",
  et: "et",
  fi: "fi-FI",
  fr: "fr-FR",
  hr: "hr",
  hu: "hu-HU",
  is: "is-IS",
  it: "it-IT",
  lt: "lt",
  lv: "lv",
  nb: "no-NO",
  nl: "nl-NL",
  pl: "pl-PL",
  pt: "pt-PT",
  ro: "ro",
  sk: "sk",
  sl: "sl",
  sv: "sv-SE",
};

// Idioma de la suite → locale de App Store Connect. Diecinueve de los veintiséis: la App
// Store no tiene búlgaro, estonio, irlandés, islandés, letón, lituano ni maltés («App Store
// localizations», developer.apple.com/help/app-store-connect/reference/app-store-localizations;
// el esloveno, `sl-SI`, entró el 2026-03-31). Los códigos son los de la API, no los de Play.
const APPLE: Record<string, string> = {
  cs: "cs",
  da: "da",
  de: "de-DE",
  el: "el",
  en: "en-US",
  es: "es-ES",
  fi: "fi",
  fr: "fr-FR",
  hr: "hr",
  hu: "hu",
  it: "it",
  nb: "no",
  nl: "nl-NL",
  pl: "pl",
  pt: "pt-PT",
  ro: "ro",
  sk: "sk",
  sl: "sl-SI",
  sv: "sv",
};
const APPSTORE = join(AQUI, "../appstore");
const WINDOWS = join(AQUI, "../windows");
const LINUX_METAINFO = join(AQUI, "../linux/metainfo");
const NUCLEO = join(AQUI, "../../nucleo/i18n/locales");

// Las siete apps publicadas en las tiendas de escritorio (Apple, Microsoft Store/WinGet,
// Flathub y Snap): las de cmd/ que no van contenidas dentro de otra por `conjunto_apple`.
const APPS_TIENDA_ESCRITORIO = [
  "calendar",
  "drive",
  "hub",
  "mail",
  "notes",
  "photos",
  "rooms",
] as const;

const LINUX_CATEGORIAS: Record<string, string[]> = {
  hub: ["Office", "Network"],
  mail: ["Network", "Email", "Office"],
  calendar: ["Office", "Calendar"],
  notes: ["Office", "Utility"],
  drive: ["Network", "FileTransfer", "Utility"],
  photos: ["Graphics", "Photography", "Viewer"],
  rooms: ["Network", "Chat", "VideoConference"],
};

const LINUX_BRANDING: Record<string, { light: string; dark: string }> = {
  hub: { light: "#eef2ff", dark: "#1e293b" },
  mail: { light: "#e0f2fe", dark: "#0c4a6e" },
  calendar: { light: "#fef3c7", dark: "#78350f" },
  notes: { light: "#fef9c3", dark: "#713f12" },
  drive: { light: "#dcfce7", dark: "#14532d" },
  photos: { light: "#fce7f3", dark: "#831843" },
  rooms: { light: "#ede9fe", dark: "#4c1d95" },
};

const LINUX_OARS: Record<string, Record<string, string>> = {
  hub: {
    "social-chat": "intense",
    "social-audio": "intense",
    "social-info": "moderate",
  },
  mail: {
    "social-chat": "moderate",
  },
  rooms: {
    "social-chat": "intense",
    "social-audio": "intense",
    "social-info": "moderate",
  },
};

const appIdDe = (app: string) =>
  /^\s*ID\s*=\s*"([^"]+)"/m.exec(
    readFileSync(join(AQUI, `../cmd/${app}/FyneApp.toml`), "utf8"),
  )![1];

const xmlEsc = (s: string) =>
  s
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");

const sinPuntoFinal = (s: string) => s.trim().replace(/[.。]+$/, "");

type PartesDescripcion = {
  intro: string[];
  puntos: string[];
  cierre: string[];
};

const partirDescripcion = (texto: string): PartesDescripcion => {
  const intro: string[] = [];
  const puntos: string[] = [];
  const cierre: string[] = [];
  let vioPuntos = false;
  for (const cruda of texto.split("\n")) {
    const l = cruda.trim();
    if (!l) continue;
    if (l.startsWith("• ")) {
      vioPuntos = true;
      puntos.push(l.slice(2).trim());
    } else if (!vioPuntos) {
      intro.push(l);
    } else {
      cierre.push(l);
    }
  }
  return { intro, puntos, cierre };
};

// AppStream 1.0 localiza cada <p> y cada <li> dentro de un único <ul> (sin repetir
// <ul> por idioma ni poner xml:lang en <description> ni en <ul>).
const descripcionAppStreamXML = (
  trs: Record<string, TraduccionEscritorio>,
  idiomas: string[],
): string[] => {
  const base = partirDescripcion(trs.en.larga);
  const porIdioma = new Map<string, PartesDescripcion>();
  for (const id of idiomas) {
    if (id !== "en") porIdioma.set(id, partirDescripcion(trs[id].larga));
  }
  const lineas: string[] = ["  <description>"];
  for (let i = 0; i < base.intro.length; i++) {
    lineas.push(`    <p>${xmlEsc(base.intro[i])}</p>`);
    for (const [id, p] of porIdioma) {
      if (p.intro[i]) {
        lineas.push(`    <p xml:lang="${id}">${xmlEsc(p.intro[i])}</p>`);
      }
    }
  }
  if (base.puntos.length > 0) {
    lineas.push("    <ul>");
    for (let i = 0; i < base.puntos.length; i++) {
      lineas.push(`      <li>${xmlEsc(base.puntos[i])}</li>`);
      for (const [id, p] of porIdioma) {
        if (p.puntos.length === base.puntos.length && p.puntos[i]) {
          lineas.push(`      <li xml:lang="${id}">${xmlEsc(p.puntos[i])}</li>`);
        }
      }
    }
    lineas.push("    </ul>");
  }
  for (let i = 0; i < base.cierre.length; i++) {
    lineas.push(`    <p>${xmlEsc(base.cierre[i])}</p>`);
    for (const [id, p] of porIdioma) {
      if (p.cierre.length === base.cierre.length && p.cierre[i]) {
        lineas.push(`    <p xml:lang="${id}">${xmlEsc(p.cierre[i])}</p>`);
      }
    }
  }
  lineas.push("  </description>");
  return lineas;
};

type TraduccionEscritorio = {
  corta: string;
  larga: string;
};
const escritorioTraducciones: Record<
  string,
  Record<string, TraduccionEscritorio>
> = {};
for (const app of APPS_TIENDA_ESCRITORIO) escritorioTraducciones[app] = {};

/** El nombre de cada servicio en el catálogo común (`LINKED_SERVICE_LABEL` de la web). */
const SERVICIO: Record<string, string> = {
  mail: "dataflow.item.mail",
  calendar: "dataflow.item.events",
  contacts: "dataflow.item.contacts",
  notes: "dataflow.item.notes",
};

// Palabras clave de la App Store que no se traducen: los estándares y formatos que el
// catálogo de www nombra en cada producto. Ninguna marca ajena (App Review 2.3.7).
const SIGLAS: Record<string, string[]> = {
  hub: ["suite", "SSO"],
  mail: ["email", "JMAP", "PGP", "S/MIME"],
  drive: ["WebDAV", "S3", "cloud"],
  docus: ["DOCX", "ODT", "OpenDocument"],
  calcus: ["XLSX", "ODS", "CSV"],
  diapos: ["PPTX", "ODP", "slides"],
  certipdf: ["PDF", "signature", "annotate"],
  calendar: ["CalDAV", "ICS"],
  contacts: ["CardDAV", "CSV", "vCard"],
  notes: ["notes", "HTML", "PDF"],
  photos: ["EXIF", "album", "editor", "LUT"],
  rooms: ["chat", "video", "meeting"],
  cast: ["video", "live", "streaming"],
  erp: ["ERP", "invoicing", "accounting"],
  bases: ["database", "SQL", "CSV", "JSON"],
};

// `corta`: candidatas por orden; vale la primera que quepa en los 80 de Play en ESE idioma.
type Ficha = {
  producto: string;
  corta: string[];
  entrada?: string;
  claves: string[];
};
const pf = (p: string, n: number, fuera: number[] = []) =>
  Array.from({ length: n }, (_, i) => i + 1)
    .filter((i) => !fuera.includes(i))
    .map((i) => `product.${p}.f${i}`);
const pp = (p: string, fuera: number[] = []) =>
  [1, 2, 3, 4]
    .filter((i) => !fuera.includes(i))
    .map((i) => `product.${p}.p${i}`);

// La ficha de cada app: claves del catálogo. `entrada` abre la descripción larga (por
// defecto, la primera de tagline/blurb que no sea ya la corta); `claves`, los puntos.
const FICHAS: Record<string, Ficha> = {
  hub: {
    producto: "one",
    corta: ["product.one.blurb", "product.one.tagline"],
    claves: [...pp("one", [2]), ...pf("one", 11, [4])],
  },
  mail: {
    producto: "mail",
    corta: ["product.mail.tagline"],
    claves: [...pp("mail"), ...pf("mail", 16, [16])],
  },
  drive: {
    producto: "drive",
    corta: ["product.drive.tagline"],
    claves: [...pp("drive"), ...pf("drive", 14, [2, 12])],
  },
  // La lectura en voz alta (f10) es solo de la web en móviles.
  docus: {
    producto: "docs",
    corta: ["product.docs.blurb", "product.docs.p1", "product.docs.standard"],
    entrada: "product.docs.tagline",
    claves: [...pp("docs"), ...pf("docs", 15, [10])],
  },
  // f4 menciona el atajo de teclado Ctrl+Q (p1 ya cubre Análisis rápido).
  calcus: {
    producto: "sheets",
    corta: ["product.sheets.blurb", "product.sheets.tagline"],
    claves: [...pp("sheets"), ...pf("sheets", 14, [4])],
  },
  // f6 menciona atajos de teclado L/D/E/G (p2 ya cubre vista de presentador, láser y lápiz).
  diapos: {
    producto: "slides",
    corta: ["product.slides.blurb", "product.slides.tagline"],
    claves: [...pp("slides"), ...pf("slides", 13, [6])],
  },
  // La lectura en voz alta (f13) es de la web.
  certipdf: {
    producto: "pdf",
    corta: ["product.pdf.blurb", "product.pdf.p1"],
    claves: [...pp("pdf"), ...pf("pdf", 14, [13])],
  },
  calendar: {
    producto: "calendar",
    corta: ["product.calendar.tagline"],
    claves: [...pp("calendar"), ...pf("calendar", 14)],
  },
  contacts: {
    producto: "contacts",
    corta: ["product.contacts.tagline"],
    claves: [...pp("contacts"), ...pf("contacts", 13)],
  },
  notes: {
    producto: "notes",
    corta: ["product.notes.tagline"],
    claves: [...pp("notes"), ...pf("notes", 16)],
  },
  // Las 20 claves f1..f20 juntas superan los 4000 caracteres de Play/App Store en idiomas
  // largos (lituano, griego, francés): p1 y p4 cubren cronología, álbumes, motor por receta
  // e historial ramificado/instantáneas, y f3,f5,f7..f18 detallan todo el editor.
  photos: {
    producto: "photos",
    corta: [
      "product.photos.tagline",
      "product.photos.blurb",
      "product.photos.p4",
    ],
    claves: [...pp("photos"), ...pf("photos", 20, [1, 2, 4, 6, 19, 20])],
  },
  // Sin Ctrl+G (f15). El adaptador de contenido cifrado no implementa búsqueda
  // (p4/f13), programados (f6) ni comandos remotos/votos de tarjetas (f7). f8
  // promete pantalla y grabación en todos los destinos: iOS no tiene ReplayKit
  // y una llamada cifrada no admite la grabación del servidor. p2 cubre la llamada.
  rooms: {
    producto: "rooms",
    corta: ["product.rooms.tagline", "product.rooms.blurb", "product.rooms.p1"],
    claves: [...pp("rooms", [4]), ...pf("rooms", 16, [6, 7, 8, 13, 15])],
  },
  // En el teléfono se ve la versión WebM de 720p, no el HLS adaptativo que elige el
  // navegador (f3), y el reproductor incrustable con oEmbed es de la web (f12; ADR 0061:
  // «la única excepción es el incrustado»).
  cast: {
    producto: "cast",
    corta: [
      "product.cast.tagline",
      "product.cast.blurb",
      "product.cast.p1",
      "product.cast.p2",
    ],
    claves: [...pp("cast"), ...pf("cast", 14, [3, 12])],
  },
  erp: {
    producto: "erp",
    corta: ["product.erp.tagline", "product.erp.blurb"],
    claves: [...pp("erp"), ...pf("erp", 14)],
  },
  // En nativo todavía son solo web el editor de informes 16:9 (p1, f3, f4), el asistente de
  // orígenes externos (p2, f5), los formularios públicos y scripts (p3, f7), los atajos de
  // rejilla de teclado (f8) y la creación de tabla nueva desde CSV (f11).
  bases: {
    producto: "bases",
    corta: [
      "product.bases.blurb",
      "product.bases.tagline",
      "product.bases.p1",
      "product.bases.p3",
      "product.bases.p2",
    ],
    claves: [...pp("bases", [1, 2, 3]), ...pf("bases", 12, [3, 4, 5, 7, 8, 11])],
  },
};

// Cierre común a todas: lo que es verdad de la suite entera (inventario de lo que sale a
// terceros): cifrado en tránsito, infraestructura Sytue en la UE y ubicación de
// los servicios externos según su proveedor.
const CIERRE = "product.mail.p4";

const nombre = (app: string) =>
  /^\s*Name\s*=\s*"([^"]+)"/m.exec(
    readFileSync(join(AQUI, `../cmd/${app}/FyneApp.toml`), "utf8"),
  )![1];

// SYTUE ONE EN LAS TIENDAS DE APPLE (apps/fyne/conjunto/LEEME.md): allí el Hub lleva
// dentro a Docus, Calcus, Notes, Drive… y Mail a Contacts, como secciones (su
// `conjunto_apple`). Su nombre en la App Store es el de empaquetar.sh (`nombre-apple`:
// «Sytue One»), su etiqueta «App Privacy» la de todo lo que llevan dentro, y la
// descripción y el subtítulo del Hub, que presentan sus secciones, se escriben a mano
// (TEXTOS_PROPIOS_APPLE): este generador no los toca. Play no cambia: allí cada una es su
// propia app.
const conjuntoApple = (app: string) =>
  (
    /^\s*conjunto_apple\s*=\s*"([^"]*)"/m.exec(
      readFileSync(join(AQUI, `../cmd/${app}/FyneApp.toml`), "utf8"),
    )?.[1] ?? ""
  )
    .split(",")
    .map((n) => n.trim())
    .filter(Boolean);
const nombresApple = new Map<string, string>();
const nombreApple = (app: string) => {
  if (!conjuntoApple(app).length) return nombre(app);
  if (!nombresApple.has(app))
    nombresApple.set(
      app,
      execFileSync(
        "bash",
        [join(AQUI, "../scripts/empaquetar.sh"), "nombre-apple", app],
        { encoding: "utf8" },
      ).trim(),
    );
  return nombresApple.get(app)!;
};
const TEXTOS_PROPIOS_APPLE = new Set(["hub"]);

for (const [suite, play] of Object.entries(IDIOMAS)) {
  const mod = await import(join(WWW, `${suite}.ts`));
  const cat = Object.values(mod)[0] as Record<string, string>;
  const t = (k: string) => {
    const v = cat[k];
    if (!v) throw new Error(`${suite}: falta ${k}`);
    return v.trim();
  };
  const nucleo: Record<string, string> = JSON.parse(
    readFileSync(join(NUCLEO, `${suite}.json`), "utf8"),
  );
  for (const [app, f] of Object.entries(FICHAS)) {
    const dir = join(AQUI, app, play);
    crearDirectorio(dir);
    const corta = f.corta.map(t).find((v) => [...v].length <= 80);
    if (!corta)
      throw new Error(`${suite}/${app}: ninguna descripción corta cabe en 80`);
    const entrada = f.entrada
      ? t(f.entrada)
      : [`product.${f.producto}.tagline`, `product.${f.producto}.blurb`]
          .map(t)
          .find((v) => v !== corta)!;
    let larga = [
      entrada,
      "",
      ...f.claves.map((k) => `• ${t(k)}`),
      "",
      t(CIERRE),
    ].join("\n");
    const apple = APPLE[suite];
    const propios = TEXTOS_PROPIOS_APPLE.has(app);
    if (propios && apple) {
      const fHub = join(APPSTORE, app, apple, "description.txt");
      if (existsSync(fHub)) larga = readFileSync(fHub, "utf8").trim();
    }
    if ([...larga].length > 4000)
      throw new Error(
        `${suite}/${app}: la descripción larga supera los 4000 caracteres (${[...larga].length})`,
      );
    writeFileSync(join(dir, "title.txt"), nombreApple(app) + "\n");
    writeFileSync(join(dir, "short_description.txt"), corta + "\n");
    writeFileSync(join(dir, "full_description.txt"), larga + "\n");

    // ---- App Store: los mismos textos, con sus nombres y sus límites.
    if (!apple) continue;
    const dirA = join(APPSTORE, app, apple);
    crearDirectorio(dirA);
    const breve = nucleo[`app.${f.producto}.description`]?.trim() ?? "";
    // Subtítulo (≤ 30): lo que el Hub pone bajo el nombre de la app, la corta de Play si
    // cabe o el nombre del servicio («Calendario», «Contactos»), que «Sytue Calendar» no
    // dice en su idioma. Es opcional: en el idioma en que nada cabe no se escribe, antes
    // que recortar.
    const servicio = nucleo[SERVICIO[app] ?? ""]?.trim();
    const sub = [breve, corta, servicio].find((v) => v && [...v].length <= 30);
    const fsub = join(dirA, "subtitle.txt");
    if (propios) {
      // A mano: ver «SYTUE ONE EN LAS TIENDAS DE APPLE», arriba.
    } else if (sub) writeFileSync(fsub, sub.replace(/\.$/, "") + "\n");
    else quitar(fsub);
    // Palabras clave (≤ 100, con sus comas): las siglas del producto y las palabras de su
    // descripción breve en ESE idioma, sin repetir las del nombre (Apple ya indexa el nombre).
    const delNombre = nombreApple(app).toLowerCase().split(/\s+/);
    const claves: string[] = [];
    for (const c of [...SIGLAS[app], ...breve.split(/[^\p{L}\p{N}]+/u)]) {
      const yaEsta = claves.some((x) => x.toLowerCase() === c.toLowerCase());
      if ([...c].length < 4 && !SIGLAS[app].includes(c)) continue;
      if (yaEsta || delNombre.includes(c.toLowerCase())) continue;
      if ([...[...claves, c].join(",")].length > 100) break;
      claves.push(c);
    }
    writeFileSync(join(dirA, "name.txt"), nombreApple(app) + "\n");
    writeFileSync(join(dirA, "promotional_text.txt"), corta + "\n");
    if (!propios) writeFileSync(join(dirA, "description.txt"), larga + "\n");
    writeFileSync(join(dirA, "keywords.txt"), claves.join(",") + "\n");
  }
}

// ---- Tiendas de escritorio (Windows Store/WinGet y Linux Flathub/Snap AppStream)
// Las siete apps de `APPS_TIENDA_ESCRITORIO` reutilizan exactamente el mismo catálogo
// de 24 idiomas (y, para Sytue One, la descripción de conjunto de `appstore/hub/`).
for (const [suite, play] of Object.entries(IDIOMAS)) {
  const mod = await import(join(WWW, `${suite}.ts`));
  const cat = Object.values(mod)[0] as Record<string, string>;
  const t = (k: string) => cat[k]!.trim();
  const nucleo: Record<string, string> = JSON.parse(
    readFileSync(join(NUCLEO, `${suite}.json`), "utf8"),
  );
  for (const app of APPS_TIENDA_ESCRITORIO) {
    const f = FICHAS[app];
    const corta = f.corta.map(t).find((v) => [...v].length <= 80)!;
    const entrada = f.entrada
      ? t(f.entrada)
      : [`product.${f.producto}.tagline`, `product.${f.producto}.blurb`]
          .map(t)
          .find((v) => v !== corta)!;
    let larga = [
      entrada,
      "",
      ...f.claves.map((k) => `• ${t(k)}`),
      "",
      t(CIERRE),
    ].join("\n");
    const appleLoc = APPLE[suite];
    if (TEXTOS_PROPIOS_APPLE.has(app) && appleLoc) {
      const fHub = join(APPSTORE, app, appleLoc, "description.txt");
      if (existsSync(fHub)) larga = readFileSync(fHub, "utf8").trim();
    }
    escritorioTraducciones[app][suite] = { corta, larga };

    const dirW = join(WINDOWS, app, play);
    crearDirectorio(dirW);
    const breve = nucleo[`app.${f.producto}.description`]?.trim() ?? "";
    const delNombre = nombreApple(app).toLowerCase().split(/\s+/);
    const etiquetas: string[] = [];
    for (const c of [...SIGLAS[app], ...breve.split(/[^\p{L}\p{N}]+/u)]) {
      const ya = etiquetas.some((x) => x.toLowerCase() === c.toLowerCase());
      if ([...c].length < 3 && !SIGLAS[app].includes(c)) continue;
      if (ya || delNombre.includes(c.toLowerCase())) continue;
      if (etiquetas.length >= 7) break;
      etiquetas.push(c);
    }
    writeFileSync(join(dirW, "title.txt"), nombreApple(app) + "\n");
    writeFileSync(join(dirW, "short_description.txt"), corta + "\n");
    writeFileSync(join(dirW, "description.txt"), larga + "\n");
    writeFileSync(join(dirW, "keywords.txt"), etiquetas.join("\n") + "\n");
  }
}

crearDirectorio(LINUX_METAINFO);
for (const app of APPS_TIENDA_ESCRITORIO) {
  const appid = appIdDe(app);
  const titulo = nombreApple(app);
  const trs = escritorioTraducciones[app];
  const en = trs.en;
  const colores = LINUX_BRANDING[app];
  const oars = LINUX_OARS[app] ?? {};
  const capturasDir = join(APPSTORE, app, "capturas");
  const capturasMac = [1, 2, 3, 4]
    .map((n) => `mac-${n}.png`)
    .filter((n) => existsSync(join(capturasDir, n)));
  const lineas: string[] = [
    '<?xml version="1.0" encoding="UTF-8"?>',
    "<!-- SPDX-License-Identifier: CC0-1.0 -->",
    "<!-- Generado por apps/fyne/play/generar.ts; no editar a mano. -->",
    '<component type="desktop-application">',
    `  <id>${appid}</id>`,
    "  <metadata_license>CC0-1.0</metadata_license>",
    "  <project_license>Apache-2.0</project_license>",
    '  <developer id="eu.sytue">',
    "    <name>Sytue Projects, S.L.</name>",
    "  </developer>",
    `  <name>${xmlEsc(titulo)}</name>`,
    `  <summary>${xmlEsc(sinPuntoFinal(en.corta))}</summary>`,
  ];
  for (const suite of Object.keys(IDIOMAS)) {
    if (suite === "en") continue;
    lineas.push(
      `  <summary xml:lang="${suite}">${xmlEsc(sinPuntoFinal(trs[suite].corta))}</summary>`,
    );
  }
  lineas.push(...descripcionAppStreamXML(trs, Object.keys(IDIOMAS)));
  lineas.push(`  <launchable type="desktop-id">${appid}.desktop</launchable>`);
  lineas.push("  <branding>");
  lineas.push(
    `    <color type="primary" scheme_preference="light">${colores.light}</color>`,
  );
  lineas.push(
    `    <color type="primary" scheme_preference="dark">${colores.dark}</color>`,
  );
  lineas.push("  </branding>");
  lineas.push("  <categories>");
  for (const c of LINUX_CATEGORIAS[app])
    lineas.push(`    <category>${c}</category>`);
  lineas.push("  </categories>");
  lineas.push("  <keywords>");
  for (const k of ["Sytue", ...SIGLAS[app]])
    lineas.push(`    <keyword>${xmlEsc(k)}</keyword>`);
  lineas.push("  </keywords>");
  lineas.push('  <url type="homepage">https://sytue.eu</url>');
  lineas.push('  <url type="help">https://sytue.eu</url>');
  lineas.push(
    '  <url type="bugtracker">https://github.com/thinkddr/sytue-suite/issues</url>',
  );
  lineas.push(
    '  <url type="vcs-browser">https://github.com/thinkddr/sytue-suite</url>',
  );
  if (Object.keys(oars).length === 0) {
    lineas.push('  <content_rating type="oars-1.1" />');
  } else {
    lineas.push('  <content_rating type="oars-1.1">');
    for (const [clave, valor] of Object.entries(oars)) {
      lineas.push(
        `    <content_attribute id="${clave}">${valor}</content_attribute>`,
      );
    }
    lineas.push("  </content_rating>");
  }
  lineas.push("  <supports>");
  lineas.push("    <control>pointing</control>");
  lineas.push("    <control>keyboard</control>");
  lineas.push("    <control>touch</control>");
  lineas.push("  </supports>");
  lineas.push("  <requires>");
  lineas.push('    <display_length compare="ge">360</display_length>');
  lineas.push("  </requires>");
  lineas.push("  <screenshots>");
  capturasMac.forEach((fichero, idx) => {
    const attr = idx === 0 ? ' type="default"' : "";
    lineas.push(`    <screenshot${attr}>`);
    lineas.push(`      <caption>${xmlEsc(titulo)}</caption>`);
    lineas.push(
      `      <image>https://github.com/thinkddr/sytue-suite/raw/main/apps/fyne/appstore/${app}/capturas/${fichero}</image>`,
    );
    lineas.push("    </screenshot>");
  });
  lineas.push("  </screenshots>");
  lineas.push("  <releases>");
  lineas.push('    <release version="4.3.0" date="2026-12-27" />');
  lineas.push("  </releases>");
  lineas.push("</component>");
  writeFileSync(
    join(LINUX_METAINFO, `${appid}.metainfo.xml`),
    lineas.join("\n") + "\n",
  );
}

// ------------------------------------------------------------ Seguridad de los datos
//
// El CSV de «Seguridad de los datos», en el formato de exportación de Play Console. Sale
// del inventario de lo que sale a terceros (medido el 2026-09-14): nada se VENDE ni se
// COMPARTE —Scaleway, Mollie y Sweego son encargados que tratan por nuestra cuenta, que
// Play no cuenta como «compartir»—, no hay SDK de terceros ni analítica, los avisos de
// Android llegan por el SSE del Hub (sin Firebase: ni identificador de dispositivo) y todo
// va cifrado en tránsito (TLS 1.3). Lo «recogido» es lo que la app manda a NUESTROS
// servidores para funcionar.

// Tipos de datos del formulario: pregunta → respuestas posibles.
const TIPOS: Record<string, string[]> = {
  PSL_DATA_TYPES_PERSONAL: [
    "PSL_NAME",
    "PSL_EMAIL",
    "PSL_USER_ACCOUNT",
    "PSL_ADDRESS",
    "PSL_PHONE",
    "PSL_RACE_ETHNICITY",
    "PSL_POLITICAL_RELIGIOUS",
    "PSL_SEXUAL_ORIENTATION_GENDER_IDENTITY",
    "PSL_OTHER_PERSONAL",
  ],
  PSL_DATA_TYPES_FINANCIAL: [
    "PSL_CREDIT_DEBIT_BANK_ACCOUNT_NUMBER",
    "PSL_PURCHASE_HISTORY",
    "PSL_CREDIT_SCORE",
    "PSL_OTHER",
  ],
  PSL_DATA_TYPES_LOCATION: ["PSL_APPROX_LOCATION", "PSL_PRECISE_LOCATION"],
  PSL_DATA_TYPES_SEARCH_AND_BROWSING: ["PSL_WEB_BROWSING_HISTORY"],
  PSL_DATA_TYPES_EMAIL_AND_TEXT: [
    "PSL_EMAILS",
    "PSL_SMS_CALL_LOG",
    "PSL_OTHER_MESSAGES",
  ],
  PSL_DATA_TYPES_PHOTOS_AND_VIDEOS: ["PSL_PHOTOS", "PSL_VIDEOS"],
  PSL_DATA_TYPES_AUDIO: ["PSL_AUDIO", "PSL_MUSIC", "PSL_OTHER_AUDIO"],
  PSL_DATA_TYPES_HEALTH_AND_FITNESS: ["PSL_HEALTH", "PSL_FITNESS"],
  PSL_DATA_TYPES_CONTACTS: ["PSL_CONTACTS"],
  PSL_DATA_TYPES_CALENDAR: ["PSL_CALENDAR"],
  PSL_DATA_TYPES_APP_PERFORMANCE: [
    "PSL_CRASH_LOGS",
    "PSL_PERFORMANCE_DIAGNOSTICS",
    "PSL_OTHER_PERFORMANCE",
  ],
  PSL_DATA_TYPES_FILES_AND_DOCS: ["PSL_FILES_AND_DOCS"],
  PSL_DATA_TYPES_APP_ACTIVITY: [
    "PSL_USER_INTERACTION",
    "PSL_IN_APP_SEARCH_HISTORY",
    "PSL_APPS_ON_DEVICE",
    "PSL_USER_GENERATED_CONTENT",
    "PSL_OTHER_APP_ACTIVITY",
  ],
  PSL_DATA_TYPES_IDENTIFIERS: ["PSL_DEVICE_ID"],
};
const PROPOSITOS = [
  "PSL_APP_FUNCTIONALITY",
  "PSL_ANALYTICS",
  "PSL_DEVELOPER_COMMUNICATIONS",
  "PSL_FRAUD_PREVENTION_SECURITY",
  "PSL_ADVERTISING",
  "PSL_PERSONALIZATION",
  "PSL_ACCOUNT_MANAGEMENT",
];

// Un dato recogido: si solo se trata al vuelo (efímero), si el usuario puede no darlo
// (opcional) y para qué.
type Dato = { efimero?: boolean; opcional?: boolean; para: string[] };
const FUNCION: Dato = { para: ["PSL_APP_FUNCTIONALITY"] };
// La cuenta de Sytue ID, en todas: sin ella no hay app.
const CUENTA: Record<string, Dato> = {
  PSL_NAME: { para: ["PSL_APP_FUNCTIONALITY", "PSL_ACCOUNT_MANAGEMENT"] },
  PSL_EMAIL: { para: ["PSL_APP_FUNCTIONALITY", "PSL_ACCOUNT_MANAGEMENT"] },
  PSL_USER_ACCOUNT: {
    para: ["PSL_APP_FUNCTIONALITY", "PSL_ACCOUNT_MANAGEMENT"],
  },
  // La búsqueda de cada app pregunta al servidor y no se guarda.
  PSL_IN_APP_SEARCH_HISTORY: { efimero: true, para: ["PSL_APP_FUNCTIONALITY"] },
};
// Lo propio de cada app, además de la cuenta.
const DATOS: Record<string, Record<string, Dato>> = {
  // El alta guiada del Hub pide el móvil y lo verifica por SMS (Sweego, encargado).
  hub: {
    PSL_PHONE: {
      opcional: true,
      para: ["PSL_ACCOUNT_MANAGEMENT", "PSL_FRAUD_PREVENTION_SECURITY"],
    },
  },
  mail: {
    PSL_EMAILS: FUNCION,
    PSL_FILES_AND_DOCS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
  },
  drive: {
    PSL_FILES_AND_DOCS: FUNCION,
    PSL_PHOTOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_VIDEOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
  },
  docus: { PSL_FILES_AND_DOCS: FUNCION },
  calcus: { PSL_FILES_AND_DOCS: FUNCION },
  diapos: { PSL_FILES_AND_DOCS: FUNCION },
  certipdf: { PSL_FILES_AND_DOCS: FUNCION },
  calendar: { PSL_CALENDAR: FUNCION },
  contacts: { PSL_CONTACTS: FUNCION },
  notes: {
    PSL_USER_GENERATED_CONTENT: FUNCION,
    PSL_FILES_AND_DOCS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
  },
  // Los vídeos solo si se enciende la copia de seguridad de la galería y no se dejan
  // fuera (apps/fyne/apps/photos/copia.go): por eso son opcionales.
  photos: {
    PSL_PHOTOS: FUNCION,
    PSL_VIDEOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
  },
  // La voz y la cámara (o la pantalla) de una llamada van al SFU. No son efímeras: desde
  // el teléfono también se graba la reunión (`RecordMeeting`), y la grabación se guarda.
  rooms: {
    PSL_OTHER_MESSAGES: FUNCION,
    PSL_AUDIO: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_VIDEOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_PHOTOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_FILES_AND_DOCS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
  },
  // Los vídeos que se suben o se emiten (la grabación del directo se queda como vídeo), con
  // su audio; el póster propio, si se sube; el título y la descripción; y el chat y los
  // comentarios. Todo opcional: se puede ver sin subir, emitir ni escribir nada. La cámara
  // y el micrófono solo se abren al emitir.
  cast: {
    PSL_VIDEOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_AUDIO: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_PHOTOS: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    PSL_USER_GENERATED_CONTENT: {
      opcional: true,
      para: ["PSL_APP_FUNCTIONALITY"],
    },
    PSL_OTHER_MESSAGES: { opcional: true, para: ["PSL_APP_FUNCTIONALITY"] },
    // Quién está viendo un directo: `live_viewers` lo guarda mientras dura (el recuento y
    // el pico que ve quien emite), así que ni es efímero ni se puede evitar si se mira. La
    // vista de un vídeo se cuenta con un hash con sal de (persona o IP, vídeo, hora) en
    // memoria (services/cast/internal/service/vistas.go). La clave de emisión la crea el
    // servidor: no es un dato que se recoja del usuario.
    PSL_USER_INTERACTION: FUNCION,
  },
  // Los libros, facturas y movimientos de la organización.
  erp: { PSL_OTHER: FUNCION },
  // Lo que la organización escribe en sus tablas. Los adjuntos no se suben desde la app.
  bases: { PSL_USER_GENERATED_CONTENT: FUNCION },
};

// Métodos de alta y respuestas de borrado, con las etiquetas de la plantilla de Play.
const ALTAS: Record<string, string> = {
  PSL_ACM_USER_ID_PASSWORD: "Username and password",
  PSL_ACM_USER_ID_OTHER_AUTH: "Username and other authentication",
  PSL_ACM_USER_ID_PASSWORD_OTHER_AUTH:
    "Username, password, and other authentication",
  PSL_ACM_OAUTH: "OAuth",
  PSL_ACM_OTHER: "Other",
  PSL_ACM_NONE: "My app does not allow users to create an account",
};
const BORRADO: Record<string, string> = {
  DATA_DELETION_YES: "Yes",
  DATA_DELETION_NO: "No",
  DATA_DELETION_NO_AUTO_DELETED:
    "No, but user data is automatically deleted within 90 days",
};
const BORRAR_CUENTA = "https://id.sytue.eu/account/delete";
const BORRAR_DATOS = "https://sytue.eu/privacidad";

// Tipo de dato de Play → «Categoría: tipo» de la App Store (App Privacy Details). Apple
// no tiene «gestión de la cuenta» como finalidad: autenticar es «App Functionality».
const APPLE_PRIVACIDAD: Record<string, string> = {
  PSL_NAME: "Contact Info: Name",
  PSL_EMAIL: "Contact Info: Email Address",
  PSL_PHONE: "Contact Info: Phone Number",
  PSL_USER_ACCOUNT: "Identifiers: User ID",
  PSL_EMAILS: "User Content: Emails or Text Messages",
  PSL_OTHER_MESSAGES: "User Content: Emails or Text Messages",
  PSL_PHOTOS: "User Content: Photos or Videos",
  PSL_VIDEOS: "User Content: Photos or Videos",
  PSL_AUDIO: "User Content: Audio Data",
  PSL_FILES_AND_DOCS: "User Content: Other User Content",
  PSL_USER_GENERATED_CONTENT: "User Content: Other User Content",
  PSL_CALENDAR: "User Content: Other User Content",
  PSL_CONTACTS: "Contacts: Contacts",
  PSL_USER_INTERACTION: "Usage Data: Product Interaction",
  PSL_OTHER: "Financial Info: Other Financial Info",
};

const csv = (celdas: string[]) =>
  celdas
    .map((c) => (/[",\n]/.test(c) ? `"${c.replaceAll('"', '""')}"` : c))
    .join(",");
for (const app of Object.keys(FICHAS)) {
  const datos: Record<string, Dato> = { ...CUENTA, ...DATOS[app] };
  // En Android, igual que en Apple, Sytue One y Sytue Mail integran sus secciones
  // (`conjunto_apple`), así que su «Seguridad de los datos» en Google Play suma lo que
  // recoge cada sección contenida.
  for (const s of conjuntoApple(app)) {
    const extra = DATOS[s];
    if (!extra) throw new Error(`${app}: ${s} (conjunto_apple) no tiene datos`);
    for (const [r, d] of Object.entries(extra)) {
      const prev = datos[r];
      if (!prev) {
        datos[r] = {
          ...(d.efimero ? { efimero: true } : {}),
          opcional: true,
          para: [...d.para],
        };
      } else {
        const para = [...prev.para];
        for (const p of d.para) if (!para.includes(p)) para.push(p);
        datos[r] = {
          ...(prev.efimero && d.efimero ? { efimero: true } : {}),
          ...(prev.opcional ? { opcional: true } : {}),
          para,
        };
      }
    }
  }
  const filas = [
    [
      "Question ID (machine readable)",
      "Response ID (machine readable)",
      "Response value",
      "Answer requirement",
      "Human-friendly question label",
    ],
    [
      "PSL_DATA_COLLECTION_COLLECTS_PERSONAL_DATA",
      "",
      "true",
      "REQUIRED",
      "Does your app collect or share any of the required user data types?",
    ],
    [
      "PSL_DATA_COLLECTION_ENCRYPTED_IN_TRANSIT",
      "",
      "true",
      "MAYBE_REQUIRED",
      "Is all of the user data collected by your app encrypted in transit?",
    ],
  ];
  // Cómo se crea la cuenta: en Sytue ID, con usuario y contraseña (la verificación del móvil
  // por SMS y las invitaciones de la organización no son otro método de alta). Sin esta
  // pregunta la API rechaza el CSV entero («Response missing for
  // PSL_SUPPORTED_ACCOUNT_CREATION_METHODS»).
  for (const [r, etiqueta] of Object.entries(ALTAS))
    filas.push([
      "PSL_SUPPORTED_ACCOUNT_CREATION_METHODS",
      r,
      r === "PSL_ACM_USER_ID_PASSWORD" ? "true" : "",
      "MULTIPLE_CHOICE",
      `Which of the following methods of account creation does your app support? Select all that apply / ${etiqueta}`,
    ]);
  // Si se puede crear cuenta, Play exige la web para pedir que se borre sin abrir la app.
  filas.push([
    "PSL_ACCOUNT_DELETION_URL",
    "",
    BORRAR_CUENTA,
    "MAYBE_REQUIRED",
    "Add a link that users can use to request that their account and associated data is deleted",
  ]);
  // Y la de borrar datos SIN borrar la cuenta: la política de privacidad dice cómo ejercer la
  // supresión (RGPD, art. 17). Sin esta fila la API contesta «Response missing for
  // PSL_DATA_DELETION_URL» (Notes, 26/09).
  filas.push([
    "PSL_DATA_DELETION_URL",
    "",
    BORRAR_DATOS,
    "MAYBE_REQUIRED",
    "Add a link that users can use to request that some or all of their data is deleted, without requiring them to delete their account",
  ]);
  // Sustituye a PSL_DATA_COLLECTION_USER_REQUEST_DELETE, que ya no está en la plantilla.
  for (const [r, etiqueta] of Object.entries(BORRADO))
    filas.push([
      "PSL_SUPPORT_DATA_DELETION_BY_USER",
      r,
      r === "DATA_DELETION_YES" ? "true" : "",
      "SINGLE_CHOICE",
      `Do you provide a way for users to request that their data is deleted? / ${etiqueta}`,
    ]);
  for (const [pregunta, respuestas] of Object.entries(TIPOS))
    for (const r of respuestas)
      filas.push([
        pregunta,
        r,
        r in datos ? "true" : "",
        "MULTIPLE_CHOICE",
        `${pregunta} / ${r}`,
      ]);
  for (const [r, d] of Object.entries(datos)) {
    const q = `PSL_DATA_USAGE_RESPONSES:${r}`;
    filas.push([
      `${q}:PSL_DATA_USAGE_COLLECTION_AND_SHARING`,
      "PSL_DATA_USAGE_ONLY_COLLECTED",
      "true",
      "MULTIPLE_CHOICE",
      `${r}: collected`,
    ]);
    filas.push([
      `${q}:PSL_DATA_USAGE_COLLECTION_AND_SHARING`,
      "PSL_DATA_USAGE_ONLY_SHARED",
      "",
      "MULTIPLE_CHOICE",
      `${r}: shared`,
    ]);
    filas.push([
      `${q}:PSL_DATA_USAGE_EPHEMERAL`,
      "",
      d.efimero ? "true" : "false",
      "SINGLE_CHOICE",
      `${r}: processed ephemerally`,
    ]);
    filas.push([
      `${q}:DATA_USAGE_USER_CONTROL`,
      d.opcional
        ? "PSL_DATA_USAGE_USER_CONTROL_OPTIONAL"
        : "PSL_DATA_USAGE_USER_CONTROL_REQUIRED",
      "true",
      "SINGLE_CHOICE",
      `${r}: required or optional`,
    ]);
    for (const p of PROPOSITOS)
      filas.push([
        `${q}:DATA_USAGE_COLLECTION_PURPOSE`,
        p,
        d.para.includes(p) ? "true" : "",
        "MULTIPLE_CHOICE",
        `${r}: collection purpose`,
      ]);
  }
  writeFileSync(
    join(AQUI, app, "seguridad-datos.csv"),
    filas.map(csv).join("\n") + "\n",
  );

  // Las etiquetas de privacidad de la App Store («App Privacy»), de los MISMOS datos: lo
  // declarado a Apple no puede decir otra cosa que lo declarado a Google. La API de App
  // Store Connect no las admite: este fichero es lo que se marca a mano en la web. La de
  // un conjunto (Sytue One) suma la de cada app que lleva dentro.
  const etiquetas = new Map<string, string[]>();
  const fuentes = [
    datos,
    ...conjuntoApple(app).map((s) => {
      if (!DATOS[s])
        throw new Error(`${app}: ${s} (conjunto_apple) no tiene datos`);
      return DATOS[s];
    }),
  ];
  for (const fuente of fuentes)
    for (const [r, d] of Object.entries(fuente)) {
      // Para Apple «recoger» es guardar más de lo que dura atender la petición: lo efímero
      // (la búsqueda) no se declara.
      if (d.efimero) continue;
      const tipo = APPLE_PRIVACIDAD[r];
      if (!tipo) throw new Error(`${app}: ${r} no tiene tipo de dato de Apple`);
      const de = etiquetas.get(tipo) ?? [];
      if (!de.includes(r)) etiquetas.set(tipo, [...de, r]);
    }
  writeFileSync(
    join(APPSTORE, app, "privacidad.txt"),
    [
      "¿Recoge datos esta app? SÍ",
      "¿Se usan para seguimiento (tracking)? NO, ninguno",
      "",
      "Tipo de dato | Finalidad | Vinculado a la identidad | Seguimiento | Sale de (Play)",
      ...[...etiquetas].map(
        ([tipo, de]) =>
          `${tipo} | App Functionality | Sí | No | ${de.join(", ")}`,
      ),
    ].join("\n") + "\n",
  );
}

if (COMPROBAR && distintos.length > 0) {
  const raiz = join(AQUI, "../../..");
  console.error(
    `Las fichas de las tiendas no son las que salen del catálogo de www (${distintos.length}):\n` +
      distintos.map((f) => `  ${relative(raiz, f)}`).join("\n") +
      "\nRegenerarlas con `bun apps/fyne/play/generar.ts` desde la raíz.",
  );
  process.exit(1);
}
