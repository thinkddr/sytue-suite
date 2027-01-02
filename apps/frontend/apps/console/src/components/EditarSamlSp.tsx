/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * EditarSamlSp — cambiar los datos de una aplicación SAML ya dada de alta.
 *
 * Renovar el certificado o mover el ACS obligaba a borrarla y darla de alta otra vez,
 * con la aplicación cortada entretanto. Se manda solo lo que cambia, y solo se le ponen
 * pegas a lo que se ha tocado: un dato viejo que hoy no se admitiría no impide renombrar.
 */
import { useState } from 'preact/hooks';
import {
  Button,
  Checkbox,
  FieldGroup,
  FieldHint,
  InlineHelp,
  Input,
  Modal,
  Select,
  Textarea,
  useAvisoAlSalir,
} from '@sytue/ui';
import type { Locale } from '@sytue/i18n';
import { useSesionCaida } from '@sytue/shell';
import { useT } from '../i18n/index.js';
import { useTHerramientas } from '../i18n/herramientas/index.js';
import {
  borradorDeSp,
  cambiosSamlSp,
  fallosSamlSp,
  NAMEID_FORMATS,
  SAML_ATTRS,
  type BorradorSamlSp,
} from '../lib/saml-sp.js';
import type { SamlSp, SamlSpInput } from '../lib/types.js';
import { ATTR_LABEL, FALLO, NAMEID_LABEL, arreglo } from './RegisterSamlSpWizard.js';

/** El nombre de cada campo del borrador en lo que se envía. */
const ENVIADO: Partial<Record<keyof BorradorSamlSp, keyof SamlSpInput>> = {
  name: 'name',
  entityId: 'entity_id',
  acsUrl: 'acs_url',
  certPem: 'cert_pem',
  nameIdFormat: 'name_id_format',
  attrs: 'attribute_mapping',
};

export default function EditarSamlSp({
  sp,
  locale,
  onGuardado,
  onCerrar,
}: {
  sp: SamlSp;
  locale: Locale;
  onGuardado: (sp: SamlSp) => void;
  onCerrar: () => void;
}) {
  const t = useT(locale);
  const th = useTHerramientas(locale);
  const [b, setB] = useState<BorradorSamlSp>(() => borradorDeSp(sp));
  const [guardando, setGuardando] = useState(false);
  const [rechazo, setRechazo] = useState('');
  // Con la sesión caída no se navega esta pestaña: se entra en otra para no perder los
  // metadatos ni el certificado pegados (useSesionCaida, como en RegisterSamlSpWizard).
  const sesion = useSesionCaida({ locale });

  const cambios = cambiosSamlSp(sp, b);
  const hayCambios = Object.keys(cambios).length > 0;
  useAvisoAlSalir(hayCambios);
  const fallos = fallosSamlSp(b);
  const error = (k: keyof BorradorSamlSp): string | undefined => {
    const campo = ENVIADO[k];
    const f = fallos[k];
    return f && campo && campo in cambios ? t(FALLO[f]) : undefined;
  };
  const conFallo = (Object.keys(ENVIADO) as (keyof BorradorSamlSp)[]).some(error);
  // Lo que tiene que coincidir con lo que hay puesto en la aplicación.
  const puedeCortar = Object.keys(cambios).some((k) => k !== 'name');

  const poner = <K extends keyof BorradorSamlSp>(k: K, v: BorradorSamlSp[K]) => {
    setB((prev) => ({ ...prev, [k]: v }));
    setRechazo('');
  };

  async function guardar() {
    if (guardando || !hayCambios || conFallo) return;
    setGuardando(true);
    setRechazo('');
    try {
      const res = await sesion.mandar(`/api/admin/apps/saml-sps/${encodeURIComponent(sp.id)}`, {
        method: 'PATCH',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify(cambios),
      });
      if (!res) return;
      if (!res.ok) {
        setRechazo(arreglo(res.status, t));
        return;
      }
      onGuardado((await res.json()) as SamlSp);
    } catch {
      setRechazo(arreglo(0, t));
    } finally {
      setGuardando(false);
    }
  }

  /** Los tres campos de texto, que solo cambian en su rótulo. */
  const texto = (k: 'name' | 'entityId' | 'acsUrl', rotulo: string) => {
    const e = error(k);
    return (
      <FieldGroup label={rotulo} htmlFor={`editar-sp-${k}`} required {...(e ? { error: e } : {})}>
        <Input
          id={`editar-sp-${k}`}
          value={b[k]}
          invalid={Boolean(e)}
          spellcheck={k === 'name'}
          {...(k === 'name' ? {} : { class: 'font-mono text-xs' })}
          onInput={(ev) => poner(k, ev.currentTarget.value)}
        />
      </FieldGroup>
    );
  };
  const errCert = error('certPem');
  const errAttrs = error('attrs');

  return (
    <Modal
      open
      onClose={() => {
        if (!guardando) onCerrar();
      }}
      title={t('common.editName', { name: sp.name })}
      size="lg"
      dismissable={!hayCambios}
      footer={
        <>
          <Button variant="ghost" disabled={guardando} onClick={onCerrar}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            loading={guardando}
            disabled={!hayCambios || conFallo}
            onClick={() => void guardar()}
          >
            {t('common.save')}
          </Button>
        </>
      }
    >
      <div class="flex flex-col gap-4">
        {texto('name', t('wizard.saml.app.nameLabel'))}
        {texto('entityId', t('wizard.saml.app.entityIdLabel'))}
        {texto('acsUrl', t('wizard.saml.app.acsLabel'))}
        <FieldGroup label={t('wizard.saml.identity.nameIdLabel')} htmlFor="editar-sp-nameid">
          <Select
            id="editar-sp-nameid"
            value={b.nameIdFormat}
            onChange={(e) => poner('nameIdFormat', e.currentTarget.value)}
          >
            {/* Uno que no está en la lista se enseña como está: elegir el primero en su
                lugar lo cambiaría sin que nadie lo haya pedido. */}
            {(NAMEID_FORMATS as readonly string[]).includes(sp.nameIdFormat) ? null : (
              <option value={sp.nameIdFormat}>{sp.nameIdFormat || '—'}</option>
            )}
            {NAMEID_FORMATS.map((f) => (
              <option key={f} value={f}>
                {t(NAMEID_LABEL[f])}
              </option>
            ))}
          </Select>
        </FieldGroup>
        <fieldset class="flex flex-col gap-3">
          <legend class="text-text text-sm font-semibold">
            {t('wizard.saml.identity.attrsLegend')}
          </legend>
          <p class="sytue-meta">{t('wizard.saml.identity.attrsHint')}</p>
          <div class="grid gap-3 sm:grid-cols-3">
            {SAML_ATTRS.map((k) => (
              <FieldGroup key={k} label={t(ATTR_LABEL[k])} htmlFor={`editar-sp-attr-${k}`}>
                <Input
                  id={`editar-sp-attr-${k}`}
                  value={b.attrs[k] ?? ''}
                  class="font-mono text-xs"
                  spellcheck={false}
                  placeholder={k}
                  invalid={Boolean(errAttrs) && /\s/.test((b.attrs[k] ?? '').trim())}
                  onInput={(e) => poner('attrs', { ...b.attrs, [k]: e.currentTarget.value })}
                />
              </FieldGroup>
            ))}
          </div>
          {errAttrs ? <FieldHint tone="danger">{errAttrs}</FieldHint> : null}
        </fieldset>
        <FieldGroup
          label={t('wizard.saml.identity.certLabel')}
          htmlFor="editar-sp-cert"
          help={t('wizard.saml.identity.certHint')}
          {...(errCert ? { error: errCert } : {})}
        >
          <Textarea
            id="editar-sp-cert"
            rows={6}
            value={b.certPem}
            class="font-mono text-xs"
            spellcheck={false}
            invalid={Boolean(errCert)}
            onInput={(e) => poner('certPem', e.currentTarget.value)}
          />
        </FieldGroup>
        <Checkbox
          label={t('wizard.saml.identity.idpInitiatedLabel')}
          checked={b.idpInitiated}
          onChange={(e) => poner('idpInitiated', e.currentTarget.checked)}
        />
        {b.idpInitiated ? (
          <FieldGroup
            label={t('wizard.saml.identity.relayStateLabel')}
            htmlFor="editar-sp-relay"
            help={t('wizard.saml.identity.relayStateHint')}
          >
            <Input
              id="editar-sp-relay"
              value={b.relayState}
              class="font-mono text-xs"
              spellcheck={false}
              onInput={(e) => poner('relayState', e.currentTarget.value)}
            />
          </FieldGroup>
        ) : null}
        {puedeCortar ? (
          <InlineHelp tone="warning">{th('herr.saml.puedeCortar', { name: sp.name })}</InlineHelp>
        ) : null}
        {sesion.aviso}
        {rechazo ? (
          <p class="text-danger-text text-sm" role="alert">
            {rechazo}
          </p>
        ) : null}
      </div>
    </Modal>
  );
}
