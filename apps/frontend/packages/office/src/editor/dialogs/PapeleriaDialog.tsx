/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Sobres y etiquetas»: hace del documento un sobre, con su remite y su destinatario, o una hoja de
 * etiquetas, de las medidas que se ofrecen o de otras. Con el cursor en un documento que ya lo es,
 * lo cambia: lo que no se toque del texto conserva su formato. Los campos del origen de datos se
 * ponen con su nombre entre «»; combinar hace luego uno por registro. El gemelo nativo es
 * `papeleria.go`.
 */
import type { JSX } from 'preact';
import { useRef, useState } from 'preact/hooks';
import { formatNumber } from '@sytue/i18n';
import {
  Button,
  Checkbox,
  confirmarEnEditor,
  FieldGroup,
  Input,
  Modal,
  SegmentedControl,
  Select,
  Textarea,
  useToast,
} from '@sytue/ui';
import { leerOrigen, ponerPieza, tieneContenido } from '../canvas/combinacion';
import { getEditorRoot } from '../canvas/exec';
import {
  cabe,
  celdasDePieza,
  enBlanco,
  gastadasDe,
  lineasHtml,
  MEDIDAS,
  piezaDelFolio,
  porHoja,
  SOBRES,
  sobreDe,
  textoDeCelda,
  valorDePieza,
  type Etiquetas,
  type Pieza,
  type Sobre,
} from '../papeleria';
import { guardarRemite, leerRemite } from '../recuerdos';
import type { EditorContext } from '../types';
import type { DocsKey } from '../../i18n';

type Medidas<P> = Exclude<keyof P, 'tipo'>;

/** Los campos de una hoja de etiquetas a medida, de dos en dos. */
const DE_ETIQUETAS: readonly [Medidas<Etiquetas>, DocsKey][] = [
  ['ancho', 'slides.size.width'],
  ['alto', 'slides.size.height'],
  ['columnas', 'layout.columns'],
  ['filas', 'common.rows'],
  ['huecoX', 'mail.label.gapX'],
  ['huecoY', 'mail.label.gapY'],
  ['izquierda', 'mail.label.left'],
  ['arriba', 'mail.label.top'],
  ['papelAncho', 'mail.paper.width'],
  ['papelAlto', 'mail.paper.height'],
];
const SIN_MM: readonly string[] = ['columnas', 'filas'];

/** Lo escrito en los campos de una pieza: se lee al guardar, que a medias no es un número. */
type Escrito = Record<string, string>;
const escrito = (p: Pieza): Escrito =>
  Object.fromEntries(Object.entries(p).map(([k, v]) => [k, String(v)]));

function leer<P extends Pieza>(base: P, e: Escrito): P {
  const p = { ...base } as Record<string, unknown>;
  for (const k of Object.keys(base))
    if (k !== 'tipo') p[k] = Number((e[k] || 'x').trim().replace(',', '.'));
  return p as unknown as P;
}

const A_MEDIDA = 'medida';

/** La opción de la lista que es esa pieza. */
function opcionDe(p: Pieza): string {
  const i =
    p.tipo === 'sobre'
      ? SOBRES.findIndex((s) => s.ancho === p.papelAncho && s.alto === p.papelAlto)
      : MEDIDAS.findIndex((m) => valorDePieza(m) === valorDePieza(p));
  return i < 0 ? A_MEDIDA : String(i);
}

export function PapeleriaDialog({
  ctx,
  onClose,
}: {
  ctx: EditorContext;
  onClose: () => void;
}): JSX.Element {
  const { t } = ctx;
  const { notify } = useToast();
  // Lo que hay al abrir.
  const [antes] = useState(() => {
    const hay = piezaDelFolio(getEditorRoot());
    const celdas = hay ? celdasDePieza(hay) : [];
    return {
      pieza: hay?.pieza,
      html: celdas.map((td) => td.innerHTML),
      textos: celdas.map(textoDeCelda),
      gastadas: hay ? gastadasDe(hay.pieza, celdas) : 0,
      fin: celdas.findLastIndex((td) => !enBlanco(td)) + 1,
    };
  });
  const [campos] = useState(() => leerOrigen(getEditorRoot())?.fields ?? []);
  const [tipo, setTipo] = useState<Pieza['tipo']>(antes.pieza?.tipo ?? 'sobre');
  const esSobre = tipo === 'sobre';

  const [sobre, setSobre] = useState<Sobre>(
    antes.pieza?.tipo === 'sobre' ? antes.pieza : sobreDe(SOBRES[0]!.ancho, SOBRES[0]!.alto),
  );
  const [hoja, setHoja] = useState<Etiquetas>(
    antes.pieza?.tipo === 'etiquetas' ? antes.pieza : MEDIDAS[12]!,
  );
  const [opcion, setOpcion] = useState({ sobre: opcionDe(sobre), etiquetas: opcionDe(hoja) });
  const [escritoSobre, setEscritoSobre] = useState(() => escrito(sobre));
  const [escritoHoja, setEscritoHoja] = useState(() => escrito(hoja));

  // El destinatario y el texto de la etiqueta son lo mismo: cambiar de una a otro no lo pierde.
  const deQuien = antes.pieza?.tipo === 'sobre' ? (antes.textos[0] ?? '') : '';
  const laSuya = antes.pieza?.tipo === 'sobre' ? 1 : antes.gastadas;
  const aQuien = antes.textos[laSuya] ?? '';
  const [recordado] = useState(leerRemite);
  const [remite, setRemite] = useState(antes.pieza?.tipo === 'sobre' ? deQuien : recordado);
  const [recordar, setRecordar] = useState(recordado !== '');
  const [destino, setDestino] = useState(aQuien);
  const areaRemite = useRef<HTMLTextAreaElement>(null);
  const areaDestino = useRef<HTMLTextAreaElement>(null);
  const ultima = useRef<'remite' | 'destino'>('destino');

  const pieza: Pieza = esSobre ? leer(sobre, escritoSobre) : leer(hoja, escritoHoja);
  /** En qué etiqueta de la hoja se empieza, desde 1: las de antes ya están gastadas. */
  const [desde, setDesde] = useState(String(antes.gastadas + 1));
  const empieza = Number(desde.trim() || 'x');
  const hayEsa =
    esSobre || (Number.isInteger(empieza) && empieza >= 1 && empieza <= porHoja(pieza));
  const vale = cabe(pieza);
  const mm = (v: number): string => formatNumber(ctx.locale, v);

  const elegir = (v: string): void => {
    setOpcion((o) => ({ ...o, [tipo]: v }));
    if (v === A_MEDIDA) return;
    if (esSobre) {
      const s = sobreDe(SOBRES[Number(v)]!.ancho, SOBRES[Number(v)]!.alto);
      setSobre(s);
      setEscritoSobre(escrito(s));
    } else {
      setHoja(MEDIDAS[Number(v)]!);
      setEscritoHoja(escrito(MEDIDAS[Number(v)]!));
    }
  };

  /** Mete la ficha de un campo donde estaba el cursor del último cuadro en el que se escribió. */
  const meterCampo = (campo: string): void => {
    const enRemite = esSobre && ultima.current === 'remite';
    const area = (enRemite ? areaRemite : areaDestino).current;
    if (!area || !campo) return;
    const [ini, fin] = [area.selectionStart, area.selectionEnd];
    const texto = `${area.value.slice(0, ini)}«${campo}»${area.value.slice(fin)}`;
    (enRemite ? setRemite : setDestino)(texto);
    area.value = texto; // para poder poner ya el cursor detrás
    area.focus();
    area.setSelectionRange(ini + campo.length + 2, ini + campo.length + 2);
  };

  const celdas = (): string[] => {
    const como = (texto: string, i: number, era: string): string =>
      antes.html[i] !== undefined && texto === era ? antes.html[i] : lineasHtml(texto, campos);
    if (pieza.tipo === 'sobre') {
      if (antes.pieza?.tipo !== 'sobre')
        return [lineasHtml(remite, campos), como(destino, 0, aQuien)];
      // Varios sobres, de haber combinado: el remite es el de todos; el destinatario, el del primero.
      return antes.html.map((html, i) => {
        if (i % 2 === 0) return remite === deQuien ? html : lineasHtml(remite, campos);
        return i > 1 || destino === aQuien ? html : lineasHtml(destino, campos);
      });
    }
    const gastadas = Array.from({ length: empieza - 1 }, () => '');
    // Unas etiquetas ya escritas de una en una se quedan como están si el texto no se toca.
    const distintas = antes.textos.slice(antes.gastadas).some((x) => x !== aQuien);
    if (antes.pieza?.tipo === 'etiquetas' && destino === aQuien && distintas)
      return gastadas.concat(antes.html.slice(antes.gastadas, antes.fin));
    const una = como(destino, laSuya, aQuien);
    return gastadas.concat(Array.from({ length: porHoja(pieza) - gastadas.length }, () => una));
  };

  const guardar = async (): Promise<void> => {
    const root = getEditorRoot();
    if (!vale || !hayEsa || !root) return;
    const nuevas = celdas();
    if (esSobre) guardarRemite(recordar ? remite : '');
    onClose();
    if (
      !antes.pieza &&
      tieneContenido(root) &&
      !(await confirmarEnEditor({
        titulo: t('mail.envelopesLabels'),
        mensaje: t('mail.replace.confirm'),
        confirmLabel: t('merge.replaceDocument'),
      }))
    )
      return;
    if (!ponerPieza(pieza, nuevas))
      notify({
        tone: 'warning',
        title: t('doc.msg.sectionProtected'),
        description: t('section.protect.blocked'),
      });
  };

  const numero = (k: string, rotulo: DocsKey): JSX.Element => {
    const [valor, poner] = esSobre
      ? [escritoSobre, setEscritoSobre]
      : [escritoHoja, setEscritoHoja];
    const id = `sytue-pieza-${k}`;
    return (
      <FieldGroup key={k} htmlFor={id} label={SIN_MM.includes(k) ? t(rotulo) : `${t(rotulo)} (mm)`}>
        <Input
          id={id}
          type="text"
          inputMode="decimal"
          autocomplete="off"
          invalid={!vale}
          value={valor[k]}
          onInput={(e) => {
            const v = e.currentTarget.value;
            poner((x) => ({ ...x, [k]: v }));
          }}
        />
      </FieldGroup>
    );
  };
  const texto = (
    id: string,
    rotulo: DocsKey,
    cual: 'remite' | 'destino',
    ayuda?: DocsKey,
  ): JSX.Element => (
    <FieldGroup htmlFor={id} label={t(rotulo)} {...(ayuda && { help: t(ayuda) })}>
      <Textarea
        ref={cual === 'remite' ? areaRemite : areaDestino}
        id={id}
        rows={4}
        autocomplete="off"
        maxLength={2000}
        value={cual === 'remite' ? remite : destino}
        onFocus={() => (ultima.current = cual)}
        onInput={(e) => (cual === 'remite' ? setRemite : setDestino)(e.currentTarget.value)}
        {...(ayuda && { 'aria-describedby': `${id}-help` })}
      />
    </FieldGroup>
  );

  return (
    <Modal
      open
      onClose={onClose}
      title={t('mail.envelopesLabels')}
      size="lg"
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('action.cancel')}
          </Button>
          <Button disabled={!vale || !hayEsa} onClick={() => void guardar()}>
            {t(antes.pieza ? 'pivot.refresh' : 'action.insert')}
          </Button>
        </>
      }
    >
      <form
        class="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          void guardar();
        }}
      >
        <SegmentedControl<Pieza['tipo']>
          aria-label={t('mail.envelopesLabels')}
          valor={tipo}
          onChange={setTipo}
          rejilla={2}
          opciones={[
            { valor: 'sobre', rotulo: t('mail.envelope') },
            { valor: 'etiquetas', rotulo: t('mail.labels') },
          ]}
        />
        <FieldGroup htmlFor="sytue-pieza-medida" label={t('common.size')}>
          <Select
            id="sytue-pieza-medida"
            value={opcion[tipo]}
            onChange={(e) => elegir(e.currentTarget.value)}
          >
            {esSobre
              ? SOBRES.map((s, i) => (
                  <option key={i} value={String(i)}>
                    {`${s.nombre} ${mm(s.ancho)} × ${mm(s.alto)} mm`.trim()}
                  </option>
                ))
              : MEDIDAS.map((m, i) => (
                  <option key={i} value={String(i)}>
                    {t('mail.label.perSheet', { w: mm(m.ancho), h: mm(m.alto), n: porHoja(m) })}
                  </option>
                ))}
            <option value={A_MEDIDA}>{t('pdf.tools.size.custom')}</option>
          </Select>
        </FieldGroup>
        {opcion[tipo] === A_MEDIDA && (
          <div class="grid grid-cols-2 gap-3">
            {esSobre
              ? [
                  numero('papelAncho', 'slides.size.width'),
                  numero('papelAlto', 'slides.size.height'),
                ]
              : DE_ETIQUETAS.map(([k, rotulo]) => numero(k, rotulo))}
          </div>
        )}
        {esSobre && (
          <fieldset class="m-0 min-w-0 border-0 p-0">
            <legend class="sytue-label mb-1 p-0">{t('mail.recipient.place')}</legend>
            <div class="grid grid-cols-2 gap-3">
              {numero('x', 'drawing.prop.x')}
              {numero('y', 'drawing.prop.y')}
            </div>
          </fieldset>
        )}
        {!vale && (
          <p role="alert" class="text-danger-text m-0 text-sm">
            {t('mail.measures.invalid')}
          </p>
        )}
        {!esSobre && (
          <FieldGroup
            htmlFor="sytue-pieza-desde"
            label={t('mail.label.start')}
            help={t('mail.label.start.hint')}
            {...(vale &&
              !hayEsa && {
                error: t('pdf.fields.invalid.range', { min: 1, max: porHoja(pieza) }),
              })}
          >
            <Input
              id="sytue-pieza-desde"
              type="text"
              inputMode="numeric"
              autocomplete="off"
              invalid={vale && !hayEsa}
              value={desde}
              onInput={(e) => setDesde(e.currentTarget.value)}
            />
          </FieldGroup>
        )}
        {esSobre && texto('sytue-pieza-remite', 'mail.sender', 'remite')}
        {esSobre && (
          <Checkbox
            checked={recordar}
            onChange={(e) => setRecordar(e.currentTarget.checked)}
            label={t('mail.sender.remember')}
          />
        )}
        {texto(
          'sytue-pieza-destino',
          esSobre ? 'mail.recipient' : 'mail.label.content',
          'destino',
          esSobre ? 'mail.envelope.hint' : 'mail.labels.hint',
        )}
        {campos.length > 0 && (
          <Select
            aria-label={t('mail.mergeField.insert')}
            value=""
            onChange={(e) => {
              meterCampo(e.currentTarget.value);
              e.currentTarget.value = '';
            }}
          >
            <option value="">{t('mail.mergeField.insert')}</option>
            {campos.map((c, i) => (
              <option key={i} value={c}>
                {c}
              </option>
            ))}
          </Select>
        )}
      </form>
    </Modal>
  );
}
