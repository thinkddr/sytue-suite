// SPDX-License-Identifier: Apache-2.0
// EL MOTOR DE PHOTOS COMPILADO PARA EL NAVEGADOR (ADR 0106) DA LOS PÍXELES DEL SERVICIO.
// Arranca el WebAssembly de verdad con el `wasm_exec.js` de su toolchain y le pide las recetas
// de `pixeles.json`, que escribe Go. Las pruebas de Go y las del navegador llaman al mismo
// código sin pasar por aquí: con todas en verde, este rechazaba cada petición porque preguntaba
// `Length()` a un texto de JavaScript, que en syscall/js es un pánico (visto el 2026-12-27).
// Uso: node photos-nucleo.mjs core.wasm wasm_exec.js
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";

const [wasm, runtime] = process.argv.slice(2);
await import(pathToFileURL(runtime).href);
const go = new Go();
const { instance } = await WebAssembly.instantiate(
  await readFile(wasm),
  go.importObject,
);
void go.run(instance);
for (let i = 0; !globalThis.sytuePqc && i < 200; i++)
  await new Promise((listo) => setTimeout(listo, 5));
const nucleo = globalThis.sytuePqc;
assert.equal(nucleo.module_id, "photos");

let peticion = 0;
const pedir = (operation, resto) =>
  nucleo.invoke({ _request_id: (peticion += 1), operation, ...resto });
const bien = async (operation, resto) => {
  const r = await pedir(operation, resto);
  assert.equal(r.ok, true, `${operation}: ${r.code} ${r.motivo ?? ""}`);
  return r.value;
};
const enBytes = (receta) => new TextEncoder().encode(JSON.stringify(receta));

/** La de `fotoDePrueba` en Go (`render/pixeles_test.go`). */
function pincelada(radio, dureza, ...puntos) {
  return { tipo: "pincel", trazos: [{ radio, dureza, puntos }] };
}

function fotoDePrueba(w, h) {
  const pixeles = new Uint8Array(4 * w * h);
  const [cx, cy] = [Math.floor(w / 4), Math.floor(h / 2)];
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      let c = [
        Math.floor((x * 255) / (w - 1)),
        Math.floor((y * 255) / (h - 1)),
        (x * y * 37) % 256,
      ];
      if ((x - cx) ** 2 + (y - cy) ** 2 <= Math.floor((h * h) / 16))
        c = [210, 40, 45];
      else if (x > Math.floor((w * 2) / 3) && y > cy) c = [128, 128, 128];
      pixeles.set([...c, 255], 4 * (y * w + x));
    }
  }
  return pixeles;
}
const poner = (foto, w, h, pixeles = fotoDePrueba(w, h)) =>
  bien("photos.poner", {
    foto,
    pixeles,
    ancho: w,
    alto: h,
    anchoorigen: w,
    altoorigen: h,
  });

// El núcleo recibe la foto con su retoque y su geometría ya hechos: valen los casos sin ellos.
const ANTES = new Set(
  "clonar corregir ojosrojos licuar lente perspectiva giro espejo enderezar recorte tamanyo lienzo".split(
    " ",
  ),
);
const casos = JSON.parse(
  await readFile(
    new URL(
      "../../apps/nucleo/photos/render/testdata/pixeles.json",
      import.meta.url,
    ),
    "utf8",
  ),
).filter((c) => !c.receta.pasos.some((p) => ANTES.has(p.tipo)));
assert.ok(casos.length > 40, `solo hay ${casos.length} casos`);
for (const [i, c] of casos.entries()) {
  const foto = `caso${i}`;
  await poner(foto, c.ancho, c.alto);
  const m = await bien("photos.pintar", {
    foto,
    receta: enBytes(c.receta),
    lado: 0,
  });
  const rgb = m.pixeles.filter((_, k) => k % 4 !== 3);
  assert.equal(
    Buffer.from(rgb).toString("base64"),
    c.rgb,
    `${c.nombre}: no da lo que el servicio`,
  );
  await bien("photos.quitar", { foto });
}

// Lo que solo sabe pintar él: un grupo con un efecto sobre una foto transparente.
await poner("clara", 64, 48, new Uint8Array(4 * 64 * 48));
const forma = {
  tipo: "forma",
  params: {
    figura: 0,
    x: 0.25,
    y: 0.25,
    ancho: 0.5,
    alto: 0.5,
    grosor: 0,
    r: 1,
    g: 0,
    b: 0,
    opacidad: 1,
  },
  efectos: [
    {
      tipo: "contorno",
      params: { radio: 0.05, alineacion: 0, opacidad: 1, r: 0, g: 0, b: 1 },
    },
  ],
};
const conGrupo = {
  version: 1,
  pasos: [{ tipo: "grupo", mezcla: "normal", pasos: [forma] }],
};
const m = await bien("photos.pintar", {
  foto: "clara",
  receta: enBytes(conGrupo),
  lado: 0,
});
const en = (x, y) => [...m.pixeles.subarray(4 * (y * m.ancho + x)).slice(0, 4)];
assert.deepEqual(en(32, 24), [255, 0, 0, 255], "la figura");
assert.deepEqual(en(14, 24), [0, 0, 255, 255], "su contorno");
assert.equal(en(2, 2)[3], 0, "y alrededor, nada");

// Una figura con su línea, y los mandos que se le ponen encima.
const estrella = {
  tipo: "trazado",
  figura: "estrella",
  params: {
    x: 0.5,
    y: 0.5,
    ancho: 0.5,
    lados: 5,
    radio: 0.5,
    tinta: 1,
    r: 1,
    lineatinta: 1,
    lb: 1,
    grosor: 0.03,
    lado: 1,
  },
};
const deFigura = { version: 1, pasos: [estrella] };
const trazada = await bien("photos.pintar", {
  foto: "clara",
  receta: enBytes(deFigura),
  lado: 0,
});
const enLaFigura = (x, y) => [
  ...trazada.pixeles.subarray(4 * (y * trazada.ancho + x)).slice(0, 4),
];
assert.deepEqual(enLaFigura(32, 24), [255, 0, 0, 255], "la estrella");
assert.deepEqual(enLaFigura(32, 11), [0, 0, 255, 255], "su línea");
assert.equal(enLaFigura(18, 10)[3], 0, "y fuera de ella, nada");
const mandos = JSON.parse(
  await bien("photos.figura", {
    receta: enBytes(deFigura),
    anchofoto: 6400,
    altofoto: 4800,
  }),
);
assert.match(mandos.camino, /^M0\.5 0(L[\d.]+ [\d.]+)+Z$/);
assert.deepEqual(
  mandos.asas.map((a) => a.param).toSorted(),
  ["radio", "redondeo", "redondeo2"],
);
assert.deepEqual(mandos.asas[0].en.length, 2);
const deElipse = JSON.parse(
  await bien("photos.figura", {
    receta: enBytes({
      version: 1,
      pasos: [
        { tipo: "trazado", figura: "elipse", params: { x: 0.5, y: 0.5, ancho: 0.4 } },
      ],
    }),
    anchofoto: 6400,
    altofoto: 4800,
  }),
);
assert.deepEqual(deElipse.asas, [], "la que no tiene asas lo dice con una lista vacía");
for (const pasos of [[], [forma], [estrella, estrella]]) {
  const r = await pedir("photos.figura", {
    receta: enBytes({ version: 1, pasos }),
    anchofoto: 6400,
    altofoto: 4800,
  });
  assert.equal(r.ok, false, "los mandos son de una figura");
}

// Los nudos de una curva y las operaciones entre formas: lo que llega y lo que vuelve son capas.
const recta = {
  tipo: "trazado",
  params: { x: 0.25, y: 0.5, ancho: 0.25, estirar: 0.01, lineatinta: 1, grosor: 0.01 },
  curvas: [{ nudos: [0, 0, 0.5, 0, 0, 0, 0, 0, 1, 0.5, 0, 0, 0, 0] }],
};
const enElMarco = { anchofoto: 400, altofoto: 300 };
const conNudos = (pasos, orden, otras = []) =>
  pedir("photos.nudos", {
    receta: enBytes({ version: 1, pasos }),
    otras: enBytes({ version: 1, pasos: otras }),
    orden: enBytes(orden),
    ...enElMarco,
  });
const movido = await conNudos([recta], { que: "mover", cuales: [1], va: [0, -50] });
assert.equal(movido.ok, true, "mover un nudo");
const { pasos: movidas, cuales, guias } = JSON.parse(movido.value);
assert.deepEqual([cuales, guias], [[1], []]);
assert.ok(Math.abs(movidas[0].params.y - 125 / 300) < 1e-4, "la caja va con él");
const sinNudos = JSON.parse(
  (await conNudos([recta], { que: "quitar", cuales: [0] })).value,
);
assert.equal(sinNudos.pasos[0].tipo, "", "la que se queda sin curvas viene sin tipo");
for (const [pasos, orden] of [
  [[estrella], { que: "mover", cuales: [0] }],
  [[recta], { que: "bailar" }],
  [[recta], 3],
]) {
  assert.equal((await conNudos(pasos, orden)).ok, false, "no lleva nudos, o no se puede");
}
const circulo = (x, mas = {}) => ({
  tipo: "trazado",
  figura: "elipse",
  params: { x, y: 0.5, ancho: 0.25, tinta: 1, ...mas },
});
const juntas = async (pasos, orden) =>
  JSON.parse(
    await bien("photos.juntar", {
      receta: enBytes({ version: 1, pasos }),
      orden: enBytes(orden),
      ...enElMarco,
    }),
  );
const [suma, ...demas] = await juntas([circulo(0.4), circulo(0.5)], { que: "sumar" });
assert.deepEqual([suma.figura, demas], [undefined, []]);
assert.ok(Math.abs(suma.params.ancho - 0.35) < 1e-4, "ocupa lo de las dos");
assert.equal(await juntas([circulo(0.2), circulo(0.8)], { que: "cruzar" }), "nada");
const [unida] = await juntas([circulo(0.4), circulo(0.5)], { que: "componer", op: 1 });
assert.deepEqual([unida.figura, unida.pasos[1].params.op], ["compuesta", 1]);
unida.pasos[0].params.x = 0.3;
const [cenyida] = JSON.parse(
  await bien("photos.cenyir", {
    receta: enBytes({ version: 1, pasos: [unida] }),
    ...enElMarco,
  }),
);
assert.ok(Math.abs(cenyida.params.x - 0.296) < 0.01, "la caja se ciñe a lo que se ve");

// Lo que dice un código QR se escribe a partir de sus campos, y se vuelve a leer.
const red = {
  tipo: "wifi",
  campos: { red: "La del bar", seguridad: "WPA", clave: "cafe;solo" },
};
const escrito = async (datos, nivel = 1) =>
  JSON.parse(await bien("photos.qr", { datos: enBytes(datos), nivel }));
const wifi = await escrito(red);
assert.deepEqual(wifi, {
  texto: "WIFI:T:WPA;S:La del bar;P:cafe\\;solo;;",
  malos: [],
  cabe: true,
});
assert.deepEqual(
  JSON.parse(await bien("photos.leerqr", { texto: wifi.texto })),
  red,
);
assert.deepEqual(await escrito({ tipo: "telefono", campos: {} }), {
  texto: "",
  malos: ["telefono"],
  cabe: false,
});
const enorme = { tipo: "texto", campos: { texto: "ñ".repeat(1400) } };
assert.equal((await escrito(enorme, 0)).cabe, true);
assert.equal((await escrito(enorme, 1)).cabe, false);

// Y lo que no vale se rechaza, sin caerse: después sigue contestando.
for (const mala of [
  { foto: "nadie", receta: enBytes(conGrupo), lado: 0 },
  {
    foto: "clara",
    receta: enBytes({ version: 1, pasos: [{ tipo: "x" }] }),
    lado: 0,
  },
  { foto: "clara", receta: enBytes(conGrupo), lado: -1 },
  { foto: 7, receta: enBytes(conGrupo), lado: 0 },
])
  assert.equal((await pedir("photos.pintar", mala)).ok, false);
await bien("photos.pintar", {
  foto: "clara",
  receta: enBytes(conGrupo),
  lado: 16,
});

// Al mover un mando de la de arriba no se rehace lo de debajo, y se ve lo mismo que de cero.
const saturada = (valor) =>
  enBytes({
    version: 1,
    pasos: [
      { tipo: "invertir", params: { opacidad: 0.5 } },
      { tipo: "grupo", mezcla: "normal", pasos: [forma] },
      { tipo: "saturacion", params: { valor, opacidad: 1 } },
    ],
  });
await poner("seguida", 64, 48);
for (const valor of [0.1, 0.5, -0.8]) {
  const receta = saturada(valor);
  const seguida = await bien("photos.pintar", {
    foto: "seguida",
    receta,
    lado: 0,
  });
  await poner(`de cero ${valor}`, 64, 48);
  const deCero = await bien("photos.pintar", {
    foto: `de cero ${valor}`,
    receta,
    lado: 0,
  });
  assert.ok(
    Buffer.from(seguida.pixeles).equals(Buffer.from(deCero.pixeles)),
    `con ${valor} no da lo mismo que de cero`,
  );
}

// Otra foto puesta encima: mientras no está se pinta sin ella, y al llegar se ve, con lo que lleva
// hecho y también repetida o de por medio en una fórmula.
const lisa = (color, n) =>
  new Uint8Array(4 * n).map((_, i) => [...color, 255][i % 4]);
await poner("debajo", 64, 32, lisa([100, 100, 100], 64 * 32));
const enElCentro = async (paso, x = 32) => {
  const m = await bien("photos.pintar", {
    foto: "debajo",
    receta: enBytes({ version: 1, pasos: [paso] }),
    lado: 0,
  });
  return [...m.pixeles.subarray(4 * (16 * 64 + x)).slice(0, 3)];
};
const puesta = {
  tipo: "imagen",
  foto: "roja",
  params: { x: 0.5, y: 0.5, ancho: 0.25, opacidad: 1 },
};
assert.deepEqual(await enElCentro(puesta), [100, 100, 100], "aún no está");
await poner("otra:roja", 16, 16, lisa([255, 0, 0], 16 * 16));
assert.deepEqual(await enElCentro(puesta), [255, 0, 0], "ya está");
assert.deepEqual(await enElCentro(puesta, 4), [100, 100, 100], "y no más allá");
assert.deepEqual(
  await enElCentro({ ...puesta, params: { ...puesta.params, motivo: 1 } }, 4),
  [255, 0, 0],
  "repetida",
);
assert.deepEqual(
  await enElCentro({
    ...puesta,
    edicion: [{ tipo: "invertir", params: { opacidad: 1 } }],
  }),
  [0, 255, 255],
  "con su edición",
);
assert.deepEqual(
  await enElCentro({
    tipo: "aplicar",
    foto: "roja",
    texto: "b = sr",
    params: { encaje: 1, espacio: 0, opacidad: 1 },
  }),
  [100, 100, 255],
  "en una fórmula",
);

// Pintar encima, y volver a lo de antes con la foto de partida, que es la que no tiene nombre.
const verde = {
  tipo: "pintura",
  trazos: [
    {
      radio: 0.1,
      dureza: 1,
      punta: 1,
      puntos: [0.1, 0.5, 0.9, 0.5],
      params: { r: 0, g: 1, b: 0 },
    },
  ],
  puntas: [{ params: { separa: 0.1 } }],
};
assert.deepEqual(await enElCentro(verde), [0, 255, 0], "pintado");
await poner("otra:", 64, 32, lisa([10, 20, 30], 64 * 32));
assert.deepEqual(
  await enElCentro({ tipo: "antes", mascara: pincelada(0.1, 1, 0.5, 0.5) }),
  [10, 20, 30],
  "como estaba",
);

// Las ondas de una foto a rayas de ocho píxeles: treinta y dos de lado a lado de 256.
const rayas = new Uint8Array(4 * 256 * 128);
for (let i = 0; i < rayas.length; i += 4)
  rayas.set([...Array(3).fill(100 + 50 * (((i / 16) % 2) | 0)), 255], i);
await poner("rayas", 256, 128, rayas);
const ondas = await bien("photos.espectro", {
  foto: "rayas",
  receta: enBytes({ version: 1, pasos: [] }),
  lado: 0,
});
assert.deepEqual([ondas.lado, ondas.ondas], [128, 256]);
assert.equal(ondas.pixeles[4 * (64 * 128 + 80)], 255, "la trama no se ve");
assert.ok(ondas.pixeles[4 * (64 * 128 + 84)] < 128, "y a su lado, nada");

// Los visores dibujan lo que se ve, y solo lo seleccionado si se dice: esa trama va de 100 a 150.
const conPuntos = (de) =>
  new Set(
    [...de.pixeles.keys()]
      .filter((i) => i % 4 === 0 && de.pixeles[i] === 255)
      .map((i) => Math.floor(i / 4 / de.ancho)),
  );
const deLaTrama = {
  foto: "rayas",
  receta: enBytes({ version: 1, pasos: [] }),
  lado: 0,
  ganancia: 8,
};
const onda = await bien("photos.visor", { ...deLaTrama, cual: "intensidad" });
assert.deepEqual([onda.ancho, onda.alto], [512, 256]);
assert.deepEqual([...conPuntos(onda)], [105, 155]);
const vector = await bien("photos.visor", { ...deLaTrama, cual: "vector" });
assert.deepEqual([...conPuntos(vector)], [128], "el gris va en el centro");
const deUnaRaya = {
  coge: Uint8Array.from({ length: 64 }, (_, x) => 255 * (x % 2)),
  anchocoge: 64,
};
const deLaClara = await bien("photos.visor", {
  ...deLaTrama,
  ...deUnaRaya,
  cual: "intensidad",
});
assert.deepEqual([...conPuntos(deLaClara)], [105]);
for (const mal of [
  { cual: "otro" },
  { cual: "onda", ganancia: 9 },
  { cual: "onda", ...deUnaRaya, anchocoge: 7 },
]) {
  assert.equal(
    (await pedir("photos.visor", { ...deLaTrama, ...mal })).ok,
    false,
  );
}

// La foto con su retoque y nada más: sin girar y sin capas, que eso lo pone la página.
const retoque = [
  {
    tipo: "clonar",
    params: { dx: 0.5, dy: 0, escala: 2 },
    mascara: pincelada(0.05, 1, 0.25, 0.5),
  },
  {
    tipo: "licuar",
    params: { modo: 0, fuerza: 1 },
    mascara: pincelada(0.1, 0, 0.6, 0.5, 0.8, 0.5),
  },
];
const deRetoque = enBytes({
  version: 1,
  pasos: [
    ...retoque,
    { tipo: "giro", params: { grados: 90 } },
    { tipo: "invertir" },
  ],
});
const retocada = await bien("photos.retocar", {
  foto: "rayas",
  receta: deRetoque,
  lado: 0,
});
assert.deepEqual([retocada.ancho, retocada.alto], [256, 128]);
assert.deepEqual(
  retocada.pixeles.subarray(0, 4 * 40),
  rayas.subarray(0, 4 * 40),
  "lejos del retoque es la de partida",
);
assert.notDeepEqual(
  retocada.pixeles.subarray(4 * (64 * 256 + 56), 4 * (64 * 256 + 72)),
  rayas.subarray(4 * (64 * 256 + 56), 4 * (64 * 256 + 72)),
  "lo clonado al doble",
);
const malla = await bien("photos.malla", {
  foto: "rayas",
  receta: deRetoque,
  lado: 40,
});
assert.deepEqual([malla.ancho, malla.alto], [41, 21]);
const nudos = new Float32Array(malla.puntos.slice().buffer);
assert.equal(nudos.length, 2 * 41 * 21);
assert.equal(malla.hielo.length, 41 * 21);
assert.ok(nudos[2 * (10 * 41 + 28)] > 0.71, "lo empujado se ha movido");
assert.ok(Math.abs(nudos[2 * (10 * 41 + 5)] - 0.125) < 1e-6, "y lo demás, no");

// Dónde se rompe una fórmula.
const formula = (texto) =>
  bien("photos.formula", { tipo: "procedural", texto });
assert.deepEqual(await formula("r = l"), { linea: 0, columna: 0 });
assert.deepEqual(await formula("r = l\ng = (l"), { linea: 2, columna: 7 });
const enEspacio = (espacio) =>
  bien("photos.formula", { tipo: "aplicar", texto: "k = sk", espacio });
assert.deepEqual(await enEspacio(2), { linea: 0, columna: 0 }, "CMYK");
assert.equal((await enEspacio(0)).linea, 1, "en RGB no hay negro");

// Una tabla sale y vuelve a entrar, y lo que no es solo color se queda fuera y se dice.
for (const formato of ["cube", "3dl", "csp", "look"]) {
  const { fichero, fuera } = await bien("photos.lut", {
    formato,
    titulo: "Prueba",
    receta: enBytes({
      version: 1,
      pasos: [
        { tipo: "invertir", params: { opacidad: 1 } },
        { tipo: "mediana", nombre: "Suave", params: { radio: 0.01 } },
      ],
    }),
  });
  assert.deepEqual(fuera, [{ tipo: "mediana", nombre: "Suave" }]);
  const tabla = await bien("photos.leerlut", {
    nombre: `prueba.${formato}`,
    datos: fichero,
  });
  await poner(
    "negra",
    8,
    8,
    new Uint8Array(256).fill(255).map((v, i) => (i % 4 === 3 ? v : 0)),
  );
  const vuelta = await bien("photos.pintar", {
    foto: "negra",
    receta: enBytes({
      version: 1,
      pasos: [{ tipo: "lut", tabla, params: { opacidad: 1 } }],
    }),
    lado: 0,
  });
  assert.deepEqual(
    [...vuelta.pixeles.subarray(0, 4)],
    [255, 255, 255, 255],
    formato,
  );
}
assert.equal(
  await bien("photos.leerlut", { nombre: "x.cube", datos: enBytes("nada") }),
  "",
);
assert.equal(
  (
    await pedir("photos.lut", {
      formato: "exe",
      titulo: "x",
      receta: enBytes(conGrupo),
    })
  ).ok,
  false,
);

// Otro marco: lo de encima se queda donde estaba, y lo que se añade es transparente o de un color.
const real = { anchofoto: 640, altofoto: 480 };
const conMarco = async (receta, orden) =>
  JSON.parse(
    await bien("photos.marco", {
      ...real,
      receta: enBytes(receta),
      orden: enBytes(orden),
    }),
  );
const agrandada = await conMarco(
  { version: 1, pasos: [forma] },
  { que: "ventana", x: -640, y: 0, ancho: 1280, alto: 480 },
);
assert.deepEqual(
  agrandada.receta.pasos.map((p) => [p.tipo, p.params.x, p.params.ancho]),
  [
    ["lienzo", -1, 2],
    ["forma", 0.625, 0.25],
  ],
);
const deLado = await conMarco(
  { version: 1, pasos: [] },
  {
    que: "girar",
    grados: 90,
    seleccion: { tipo: "silueta", pasos: [forma] },
  },
);
assert.equal(deLado.receta.pasos[0].params.grados, 90);
assert.equal(deLado.seleccion.tipo, "silueta", "lo seleccionado va con él");
await poner("marco", 64, 48);
const pideMarco = (pasos, mas = {}) => ({
  foto: "marco",
  receta: enBytes({ version: 1, pasos }),
  lado: 0,
  ...real,
  ...mas,
});
const lienzo = agrandada.receta.pasos[0];
const ampliada = await bien("photos.encuadrar", pideMarco([lienzo]));
assert.equal(ampliada.ancho / ampliada.alto, 1280 / 480);
assert.equal(ampliada.pixeles[3], 0, "lo que asoma es transparente");
assert.equal(ampliada.pixeles.at(-1), 255, "y la foto, no");
// Lo visible se mira ya con su marco, que es la foto que tiene la página.
await poner("marco", ampliada.ancho, ampliada.alto, ampliada.pixeles);
assert.deepEqual(
  await bien("photos.visible", pideMarco([lienzo])),
  [640, 0, 640, 480],
  "lo que no es transparente, en píxeles de la de verdad",
);
assert.equal((await pedir("photos.marco", { ...real })).ok, false);

// Una vista se edita de frente: el trozo de la foto que enseña, con lo que hay debajo y como si fuera
// una foto suelta.
const vista360 = {
  tipo: "proyeccion",
  params: { modo: 1, giro: 0, cabeceo: 0, alabeo: 0, campo: 90, opacidad: 1 },
};
await poner("redonda", 128, 64, new Uint8Array(4 * 128 * 64).fill(255));
const pideVista = (paso, lado = 0) => ({
  foto: "redonda",
  receta: enBytes({
    version: 1,
    pasos: [{ tipo: "exposicion", params: { valor: -1, opacidad: 1 } }],
  }),
  lado,
  paso: enBytes(paso),
});
const deFrente = await bien("photos.defrente", pideVista(vista360));
assert.deepEqual(
  [deFrente.anchofoto, deFrente.altofoto],
  [deFrente.ancho, deFrente.alto],
);
assert.ok(deFrente.ancho > 32 && deFrente.ancho < 64, "un cuarto de vuelta");
const tono = deFrente.pixeles[0];
assert.ok(tono > 0 && tono < 255, "lo que hay debajo está puesto");
const chica = await bien("photos.defrente", pideVista(vista360, 16));
assert.equal(Math.max(chica.ancho, chica.alto), 16);
assert.equal(chica.anchofoto, deFrente.ancho, "dice lo que mide entera");
assert.equal(
  (await pedir("photos.defrente", pideVista({ tipo: "exposicion" }))).ok,
  false,
);

// Mirar a otro lado, o tirar de una malla, es una orden sobre la capa.
const conOrden = (paso, orden) =>
  pedir("photos.deformar", { paso: enBytes(paso), orden: enBytes(orden) });
const mirada = await conOrden(vista360, { que: "mirar", dx: 0.5, dy: 0 });
assert.notEqual(JSON.parse(mirada.value).params.giro, 0);
const planos = {
  tipo: "planos",
  params: { caras: 1, opacidad: 1 },
  puntos: [0, 0, 1, 0, 0, 1, 1, 1, 0, 0, 1, 0, 0, 1, 1, 1],
};
const llevada = await conOrden(planos, {
  que: "esquina",
  cuales: [0],
  x: 0.25,
  y: 0.125,
});
assert.deepEqual(
  JSON.parse(llevada.value).puntos.slice(0, 2),
  [0.25, 0.125],
  "una esquina va donde se la lleva",
);
assert.equal((await conOrden(planos, { que: "volar" })).ok, false);

// Y a cuántos puntos por pulgada se imprime, en la cabecera del fichero.
const jpeg = await bien("photos.conppp", {
  datos: new Uint8Array([0xff, 0xd8, 0xff, 0xd9]),
  ppp: 240,
});
assert.deepEqual([...jpeg.subarray(13, 18)], [1, 0, 240, 0, 240]);

// La muestra de un pincel es un trazo en negro sobre nada.
const muestra = await bien("photos.muestra", {
  punta: enBytes({ params: { separa: 0.1 } }),
  radio: 0.03,
  dureza: 1,
  ancho: 60,
  alto: 20,
});
assert.deepEqual([muestra.ancho, muestra.alto], [60, 20]);
const tapa = [...muestra.pixeles].filter((_, i) => i % 4 === 3);
assert.equal(tapa[0], 0, "en la esquina no hay nada");
assert.equal(Math.max(...tapa), 255);

// Un pincel de lo que se ve: lo que coge la selección se recorta, y sale una forma suya.
const recorte = await bien("photos.recorte", {
  foto: "clara",
  receta: enBytes(conGrupo),
  mascara: enBytes({
    version: 1,
    pasos: [
      {
        tipo: "relleno",
        mascara: pincelada(0, 1, 0.25, 0.25, 0.75, 0.25, 0.75, 0.75, 0.25, 0.75),
        params: { opacidad: 1, r: 0, g: 0, b: 0 },
      },
    ],
  }),
  lado: 0,
});
assert.deepEqual([recorte.ancho, recorte.alto], [32, 24], "sobra sitio");
const conForma = (de, mas = {}) =>
  pedir("photos.forma", {
    punta: enBytes({ params: { separa: 0.2 } }),
    cual: 0,
    ancho: de.ancho,
    alto: de.alto,
    pixeles: de.pixeles,
    ...mas,
  });
const deColor = JSON.parse((await conForma(recorte, { color: true })).value);
assert.equal(deColor.params.separa, 0.2);
assert.equal(deColor.dibujos[0].color, true);
const papel = JSON.parse((await conForma(recorte, { papel: true })).value);
assert.ok(papel.textura.pix && !papel.dibujos);
assert.equal((await conForma(recorte, { ancho: 31 })).ok, false);
const vista = await bien("photos.dibujo", {
  punta: enBytes(deColor),
  lado: 16,
});
assert.deepEqual([vista.ancho, vista.alto], [16, 12]);
assert.deepEqual([...vista.pixeles.subarray(0, 4)], [255, 0, 0, 255]);

// Una biblioteca va y vuelve por su fichero; lo que no lo es, se dice.
const pinceles = await bien("photos.pinceles", {
  datos: enBytes({
    version: 1,
    pinceles: [{ nombre: "Tinta", radio: 9, dureza: 1, punta: {} }],
  }),
});
assert.deepEqual(JSON.parse(pinceles).pinceles, [
  { nombre: "Tinta", radio: 0.5, dureza: 1, punta: {} },
]);
assert.equal(
  await bien("photos.pinceles", { datos: enBytes("esto no es un ABR") }),
  "",
);

console.log(
  `motor de Photos en WebAssembly: ${casos.length} recetas, los píxeles de Go`,
);
process.exit(0);
