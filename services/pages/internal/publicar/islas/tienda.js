// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Isla de tienda para webs publicadas de Sytue Webs.
// Sin dependencias externas, construcción DOM segura, sin estilos en línea, compatible con CSP estricta.

function parseJSON(raw, fallback) {
  if (!raw) return fallback;
  try {
    return JSON.parse(raw);
  } catch {
    return fallback;
  }
}

function el(tag, attrs, children) {
  const node = document.createElement(tag);
  if (attrs) {
    for (const [k, v] of Object.entries(attrs)) {
      if (v === undefined || v === null || v === false) continue;
      if (k === 'className') {
        node.className = v;
      } else if (k === 'text') {
        node.textContent = String(v);
      } else if (k === 'hidden') {
        node.hidden = Boolean(v);
      } else if (k === 'disabled') {
        node.disabled = Boolean(v);
      } else if (k === 'checked') {
        node.checked = Boolean(v);
      } else if (k === 'value') {
        node.value = String(v);
      } else {
        node.setAttribute(k, String(v));
      }
    }
  }
  if (children) {
    for (const ch of children) {
      if (ch === undefined || ch === null || ch === false) continue;
      node.append(typeof ch === 'string' ? document.createTextNode(ch) : ch);
    }
  }
  return node;
}

function clear(node) {
  while (node.firstChild) node.removeChild(node.firstChild);
}

function makeUUID() {
  if (globalThis.crypto && typeof globalThis.crypto.randomUUID === 'function') {
    return globalThis.crypto.randomUUID();
  }
  const bytes = new Uint8Array(16);
  if (globalThis.crypto && typeof globalThis.crypto.getRandomValues === 'function') {
    globalThis.crypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < 16; i += 1) bytes[i] = Math.floor(Math.random() * 256);
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

async function sha256Hex(text) {
  const data = new TextEncoder().encode(text);
  const digest = await globalThis.crypto.subtle.digest('SHA-256', data);
  return Array.from(new Uint8Array(digest), (b) => b.toString(16).padStart(2, '0')).join('');
}

async function solveAltcha(challenge) {
  if (!challenge || challenge.algorithm !== 'SHA-256') {
    throw new Error('altcha_unsupported');
  }
  const maxNumber = challenge.maxnumber && challenge.maxnumber > 0 ? challenge.maxnumber : 100000;
  const target = String(challenge.challenge || '').toLowerCase();
  const salt = String(challenge.salt || '');
  for (let n = 0; n <= maxNumber; n += 1) {
    const hash = await sha256Hex(salt + String(n));
    if (hash === target) {
      return btoa(
        JSON.stringify({
          algorithm: challenge.algorithm,
          challenge: challenge.challenge,
          number: n,
          salt: challenge.salt,
          signature: challenge.signature,
        }),
      );
    }
  }
  throw new Error('altcha_unsolved');
}

function safeHref(raw) {
  if (!raw || typeof raw !== 'string') return '#';
  const trimmed = raw.trim();
  if (trimmed.startsWith('/') && !trimmed.startsWith('//') && !trimmed.startsWith('/\\')) {
    return trimmed;
  }
  try {
    const u = new URL(trimmed, globalThis.location.origin);
    if (u.protocol === 'https:' || u.protocol === 'http:') return u.href;
  } catch {
    return '#';
  }
  return '#';
}

// La dirección de una ruta de esta misma web; si saliera de ella, la portada.
function rutaPropia(ruta) {
  const u = new URL(ruta, globalThis.location.origin);
  return u.origin === globalThis.location.origin ? u.href : '/';
}

function localizedText(map, lang, fallback) {
  if (!map || typeof map !== 'object') return fallback || '';
  if (map[lang]) return map[lang];
  if (map.es) return map.es;
  if (map.en) return map.en;
  for (const v of Object.values(map)) {
    if (v) return v;
  }
  return fallback || '';
}

function initStorefront() {
  const drawer = document.getElementById('sp-cart-drawer');
  const cartPage = document.querySelector('[data-sp-cart-page]');
  const orderPage = document.querySelector('[data-sp-order-page]');
  const productPage = document.querySelector('[data-sp-product-page]');

  const cfgSource = drawer || cartPage || orderPage;
  if (!cfgSource) return;

  const store = parseJSON(cfgSource.getAttribute('data-sp-store'), null);
  const i18n = parseJSON(cfgSource.getAttribute('data-sp-i18n'), {});
  if (!store) return;

  const lang = store.lang || document.documentElement.lang || 'es';
  const base = store.base || '';
  const currency = store.currency || 'EUR';
  const storageKey = `sytue:cart:${store.site_id || 'site'}:${globalThis.location.host}`;
  let memoryCart = { items: [] };

  const formatter = new Intl.NumberFormat(lang, { style: 'currency', currency });
  const fmtMoney = (cents) => formatter.format((Number(cents) || 0) / 100);
  const t = (key, vars) => {
    let text = i18n[key] || key;
    if (vars) {
      for (const [k, v] of Object.entries(vars)) {
        text = text.replaceAll(`{${k}}`, String(v));
      }
    }
    return text;
  };

  function loadCart() {
    try {
      const raw = globalThis.localStorage.getItem(storageKey);
      const parsed = parseJSON(raw, null);
      if (parsed && Array.isArray(parsed.items)) {
        memoryCart = {
          items: parsed.items
            .filter((it) => it && typeof it.sku === 'string' && Number(it.qty) > 0)
            .map((it) => ({
              sku: String(it.sku),
              productId: String(it.productId || ''),
              slug: String(it.slug || ''),
              name: String(it.name || it.sku),
              variantLabel: String(it.variantLabel || ''),
              priceCents: Math.max(0, Math.trunc(Number(it.priceCents) || 0)),
              vatRate: Number(it.vatRate) || 0,
              maxPerOrder: Math.max(1, Math.trunc(Number(it.maxPerOrder) || 10)),
              image: String(it.image || ''),
              qty: Math.max(1, Math.trunc(Number(it.qty) || 1)),
            })),
        };
        return memoryCart;
      }
    } catch {
      // localStorage blocked; fall back to in-memory cart
    }
    return memoryCart;
  }

  let checkoutToken = makeUUID();
  const listeners = [];

  function saveCart(cart) {
    memoryCart = cart;
    checkoutToken = makeUUID();
    try {
      globalThis.localStorage.setItem(storageKey, JSON.stringify(cart));
    } catch {
      // ignore storage quota / privacy mode errors
    }
    for (const fn of listeners) fn(cart);
  }

  function addItem(entry, qtyToAdd) {
    const cart = loadCart();
    const qty = Math.max(1, Math.trunc(Number(qtyToAdd) || 1));
    const max = Math.max(1, Math.trunc(Number(entry.maxPerOrder) || 10));
    const existing = cart.items.find((x) => x.sku === entry.sku);
    if (existing) {
      existing.qty = Math.min(max, existing.qty + qty);
      existing.priceCents = entry.priceCents;
      existing.name = entry.name || existing.name;
      existing.variantLabel = entry.variantLabel || existing.variantLabel;
      if (entry.image) existing.image = entry.image;
      if (entry.slug) existing.slug = entry.slug;
    } else {
      cart.items.push({
        sku: entry.sku,
        productId: entry.productId || '',
        slug: entry.slug || '',
        name: entry.name || entry.sku,
        variantLabel: entry.variantLabel || '',
        priceCents: Math.max(0, Math.trunc(Number(entry.priceCents) || 0)),
        vatRate: Number(entry.vatRate) || 0,
        maxPerOrder: max,
        image: entry.image || '',
        qty: Math.min(max, qty),
      });
    }
    saveCart(cart);
  }

  function setItemQty(sku, qty) {
    const cart = loadCart();
    const nextQty = Math.trunc(Number(qty) || 0);
    if (nextQty <= 0) {
      cart.items = cart.items.filter((x) => x.sku !== sku);
    } else {
      const it = cart.items.find((x) => x.sku === sku);
      if (it) it.qty = Math.min(it.maxPerOrder || 99, nextQty);
    }
    saveCart(cart);
  }

  function removeItem(sku) {
    const cart = loadCart();
    cart.items = cart.items.filter((x) => x.sku !== sku);
    saveCart(cart);
  }

  function clearCart() {
    saveCart({ items: [] });
  }

  function calcSubtotal(cart) {
    return cart.items.reduce((sum, it) => sum + it.priceCents * it.qty, 0);
  }

  function calcTotalCount(cart) {
    return cart.items.reduce((sum, it) => sum + it.qty, 0);
  }

  function calcVAT(cart) {
    return cart.items.reduce(
      (sum, it) => sum + Math.trunc((it.priceCents * it.qty * (Number(it.vatRate) || 0)) / 100),
      0,
    );
  }

  function pickShippingMethod(methodId, country) {
    const methods = Array.isArray(store.shipping) ? store.shipping : [];
    const eligible = country
      ? methods.filter(
          (m) => !Array.isArray(m.countries) || m.countries.length === 0 || m.countries.includes(country),
        )
      : methods;
    const pool = eligible.length > 0 ? eligible : methods;
    if (methodId) {
      const found = pool.find((m) => m.id === methodId);
      if (found) return found;
    }
    return pool[0] || null;
  }

  function calcShippingCost(method, subtotal) {
    if (!method) return 0;
    if (method.free_over_cents !== undefined && method.free_over_cents !== null && subtotal >= method.free_over_cents) {
      return 0;
    }
    return Math.max(0, Math.trunc(Number(method.price_cents) || 0));
  }

  function renderFreeShippingBanner(container, method, subtotal) {
    clear(container);
    if (!method || method.free_over_cents === undefined || method.free_over_cents === null || subtotal <= 0) {
      container.hidden = true;
      return;
    }
    const threshold = Number(method.free_over_cents);
    if (threshold <= 0) {
      container.hidden = true;
      return;
    }
    container.hidden = false;
    if (subtotal >= threshold) {
      container.className = 'sp-shipping-bar sp-shipping-unlocked';
      container.append(el('p', { className: 't-small', text: t('free_shipping_unlocked') }));
    } else {
      container.className = 'sp-shipping-bar';
      const remaining = threshold - subtotal;
      container.append(
        el('p', {
          className: 't-small',
          text: t('free_shipping_remaining', { amount: fmtMoney(remaining) }),
        }),
      );
    }
  }

  function updateBadges(cart) {
    const count = calcTotalCount(cart);
    for (const badge of document.querySelectorAll('[data-sp-cart-count]')) {
      badge.textContent = String(count);
      badge.hidden = count === 0;
    }
  }

  function buildCartLine(item, liveInfo) {
    const href = item.slug ? `${base}/${lang}/p/${encodeURIComponent(item.slug)}/` : `${base}/${lang}/`;
    const thumb = item.image
      ? el('img', {
          src: safeHref(item.image),
          alt: '',
          className: 'sp-cart-thumb',
          width: '64',
          height: '64',
          loading: 'lazy',
        })
      : null;
    const title = el('a', { href: safeHref(href), className: 'sp-cart-item-name t-body', text: item.name });
    const meta = item.variantLabel
      ? el('p', { className: 't-small sp-muted', text: item.variantLabel })
      : null;
    const stockWarn =
      liveInfo && liveInfo.available === false
        ? el('p', { className: 't-small sp-error-text', text: t('sold_out') })
        : null;

    const btnMinus = el('button', {
      type: 'button',
      className: 'sp-qty-btn',
      'aria-label': t('decrease_qty'),
      text: '−',
    });
    btnMinus.addEventListener('click', () => setItemQty(item.sku, item.qty - 1));

    const qtyText = el('span', { className: 'sp-qty-val', text: String(item.qty) });

    const btnPlus = el('button', {
      type: 'button',
      className: 'sp-qty-btn',
      'aria-label': t('increase_qty'),
      disabled: item.qty >= (item.maxPerOrder || 99),
      text: '+',
    });
    btnPlus.addEventListener('click', () => setItemQty(item.sku, item.qty + 1));

    const btnRemove = el('button', {
      type: 'button',
      className: 'sp-link-btn t-small',
      text: t('remove'),
    });
    btnRemove.addEventListener('click', () => removeItem(item.sku));

    const controls = el('div', { className: 'sp-cart-item-controls' }, [
      el('div', { className: 'sp-qty-stepper' }, [btnMinus, qtyText, btnPlus]),
      el('span', { className: 'sp-cart-item-price t-body', text: fmtMoney(item.priceCents * item.qty) }),
      btnRemove,
    ]);

    return el('li', { className: 'sp-cart-item' }, [
      thumb,
      el('div', { className: 'sp-cart-item-body' }, [title, meta, stockWarn, controls]),
    ]);
  }

  // --- Drawer ---
  const drawerBackdrop = document.getElementById('sp-cart-backdrop');
  function openDrawer() {
    if (!drawer) return;
    drawer.hidden = false;
    if (drawerBackdrop) drawerBackdrop.hidden = false;
    document.body.classList.add('sp-drawer-open');
    const closeBtn = drawer.querySelector('[data-sp-drawer-close]');
    if (closeBtn) closeBtn.focus();
  }

  function closeDrawer() {
    if (!drawer) return;
    drawer.hidden = true;
    if (drawerBackdrop) drawerBackdrop.hidden = true;
    document.body.classList.remove('sp-drawer-open');
  }

  function renderDrawer(cart) {
    if (!drawer) return;
    const body = drawer.querySelector('[data-sp-drawer-body]');
    const foot = drawer.querySelector('[data-sp-drawer-foot]');
    const shipBar = drawer.querySelector('[data-sp-drawer-shipping]');
    if (!body || !foot) return;
    clear(body);
    clear(foot);

    if (cart.items.length === 0) {
      if (shipBar) shipBar.hidden = true;
      body.append(el('p', { className: 't-body sp-muted', text: t('cart_empty') }));
      return;
    }

    const list = el(
      'ul',
      { className: 'sp-cart-list' },
      cart.items.map((it) => buildCartLine(it, null)),
    );
    body.append(list);

    const subtotal = calcSubtotal(cart);
    const defaultShip = pickShippingMethod('', '');
    const shipCost = calcShippingCost(defaultShip, subtotal);
    if (shipBar) renderFreeShippingBanner(shipBar, defaultShip, subtotal);

    foot.append(
      el('div', { className: 'sp-summary-row' }, [
        el('span', { text: t('subtotal') }),
        el('strong', { text: fmtMoney(subtotal) }),
      ]),
      el('div', { className: 'sp-summary-row t-small' }, [
        el('span', { text: t('shipping') }),
        el('span', { text: shipCost === 0 ? t('shipping_free') : fmtMoney(shipCost) }),
      ]),
      el('div', { className: 'sp-summary-row sp-summary-total' }, [
        el('span', { text: t('total') }),
        el('strong', { text: fmtMoney(subtotal + shipCost) }),
      ]),
      el('a', {
        href: safeHref(`${base}/${lang}/cart/`),
        className: 'sp-button sp-button-primary t-button sp-btn-block',
        text: t('proceed_to_checkout'),
      }),
    );
  }

  if (drawer) {
    for (const btn of drawer.querySelectorAll('[data-sp-drawer-close]')) {
      btn.addEventListener('click', closeDrawer);
    }
    if (drawerBackdrop) drawerBackdrop.addEventListener('click', closeDrawer);
    document.addEventListener('keydown', (ev) => {
      if (ev.key === 'Escape' && !drawer.hidden) closeDrawer();
    });
    for (const trigger of document.querySelectorAll('[data-sp-cart-toggle]')) {
      trigger.addEventListener('click', (ev) => {
        if (cartPage) return; // already on cart page
        ev.preventDefault();
        openDrawer();
      });
    }
  }

  // --- Quick Add on Product Grids ---
  for (const btn of document.querySelectorAll('[data-sp-quick-add]')) {
    btn.addEventListener('click', () => {
      const sku = btn.getAttribute('data-sku');
      if (!sku) return;
      addItem(
        {
          sku,
          productId: btn.getAttribute('data-product-id') || '',
          slug: btn.getAttribute('data-slug') || '',
          name: btn.getAttribute('data-name') || sku,
          variantLabel: btn.getAttribute('data-variant-label') || '',
          priceCents: Number(btn.getAttribute('data-price')) || 0,
          vatRate: Number(btn.getAttribute('data-vat')) || 0,
          maxPerOrder: Number(btn.getAttribute('data-max')) || 10,
          image: btn.getAttribute('data-image') || '',
        },
        1,
      );
      const original = btn.textContent;
      btn.textContent = t('added_to_cart');
      setTimeout(() => {
        btn.textContent = original;
      }, 1500);
      openDrawer();
    });
  }

  // --- Product Detail Page ---
  if (productPage) {
    const product = parseJSON(productPage.getAttribute('data-sp-product'), null);
    if (product && Array.isArray(product.variants) && product.variants.length > 0) {
      const mainImg = productPage.querySelector('[data-sp-main-img]');
      for (const thumbBtn of productPage.querySelectorAll('[data-sp-thumb]')) {
        thumbBtn.addEventListener('click', () => {
          const thumb = thumbBtn.querySelector('img');
          const src = thumb && thumb.getAttribute('src');
          if (mainImg && src) mainImg.setAttribute('src', safeHref(src));
          for (const b of productPage.querySelectorAll('[data-sp-thumb]')) {
            b.setAttribute('aria-pressed', b === thumbBtn ? 'true' : 'false');
          }
        });
      }

      const selectedOpts = {};
      const initialVariant = product.variants.find((v) => v.available) || product.variants[0];
      if (initialVariant && initialVariant.options) {
        Object.assign(selectedOpts, initialVariant.options);
      }

      const priceEl = productPage.querySelector('[data-sp-price]');
      const compareEl = productPage.querySelector('[data-sp-compare]');
      const lowestEl = productPage.querySelector('[data-sp-lowest]');
      const skuEl = productPage.querySelector('[data-sp-sku]');
      const stockEl = productPage.querySelector('[data-sp-stock]');
      const qtyInput = productPage.querySelector('[data-sp-qty]');
      const qtyDec = productPage.querySelector('[data-sp-qty-dec]');
      const qtyInc = productPage.querySelector('[data-sp-qty-inc]');
      const addBtn = productPage.querySelector('[data-sp-pdp-add]');
      const feedbackEl = productPage.querySelector('[data-sp-feedback]');

      function currentVariant() {
        return (
          product.variants.find((v) =>
            Object.entries(selectedOpts).every(([k, val]) => v.options && v.options[k] === val),
          ) || initialVariant
        );
      }

      function variantSummary(v) {
        if (!v || !v.options || !Array.isArray(product.options)) return '';
        const parts = [];
        for (const axis of product.options) {
          const valKey = v.options[axis.key];
          if (!valKey) continue;
          const valObj = (axis.values || []).find((x) => x.key === valKey);
          const axisLabel = localizedText(axis.name, lang, axis.key);
          const valueLabel = valObj ? localizedText(valObj.label, lang, valKey) : valKey;
          parts.push(`${axisLabel}: ${valueLabel}`);
        }
        return parts.join(' · ');
      }

      function syncVariantUI() {
        const v = currentVariant();
        if (!v) return;
        if (priceEl) priceEl.textContent = fmtMoney(v.price_cents);
        const onSale = v.compare_at_cents && v.compare_at_cents > v.price_cents;
        if (compareEl) {
          compareEl.textContent = onSale ? fmtMoney(v.compare_at_cents) : '';
          compareEl.hidden = !onSale;
        }
        if (lowestEl) {
          lowestEl.textContent = onSale
            ? t('lowest_30d', { price: fmtMoney(v.lowest_30d_cents || v.price_cents) })
            : '';
          lowestEl.hidden = !onSale;
        }
        if (skuEl) skuEl.textContent = v.sku;
        if (stockEl) {
          if (!v.available || v.stock_state === 'out') {
            stockEl.textContent = t('sold_out');
            stockEl.className = 'sp-stock-badge sp-stock-out';
          } else if (v.stock_state === 'low') {
            stockEl.textContent = t('low_stock');
            stockEl.className = 'sp-stock-badge sp-stock-low';
          } else {
            stockEl.textContent = t('in_stock');
            stockEl.className = 'sp-stock-badge sp-stock-in';
          }
        }
        if (addBtn) {
          addBtn.disabled = !v.available || !store.checkout || Boolean(store.preview);
        }
        for (const optBtn of productPage.querySelectorAll('[data-sp-axis]')) {
          const axis = optBtn.getAttribute('data-sp-axis');
          const val = optBtn.getAttribute('data-sp-val');
          optBtn.setAttribute('aria-pressed', selectedOpts[axis] === val ? 'true' : 'false');
        }
      }

      for (const optBtn of productPage.querySelectorAll('[data-sp-axis]')) {
        optBtn.addEventListener('click', () => {
          const axis = optBtn.getAttribute('data-sp-axis');
          const val = optBtn.getAttribute('data-sp-val');
          if (axis && val) {
            selectedOpts[axis] = val;
            syncVariantUI();
          }
        });
      }

      const maxQty = Math.max(1, Number(product.max_per_order) || 10);
      if (qtyDec && qtyInput) {
        qtyDec.addEventListener('click', () => {
          qtyInput.value = String(Math.max(1, (Number(qtyInput.value) || 1) - 1));
        });
      }
      if (qtyInc && qtyInput) {
        qtyInc.addEventListener('click', () => {
          qtyInput.value = String(Math.min(maxQty, (Number(qtyInput.value) || 1) + 1));
        });
      }

      if (addBtn) {
        addBtn.addEventListener('click', () => {
          const v = currentVariant();
          if (!v || !v.available) return;
          const qty = Math.min(maxQty, Math.max(1, Number(qtyInput ? qtyInput.value : 1) || 1));
          addItem(
            {
              sku: v.sku,
              productId: product.id,
              slug: product.slug_current || '',
              name: product.name_current || v.sku,
              variantLabel: variantSummary(v),
              priceCents: v.price_cents,
              vatRate: product.vat_rate,
              maxPerOrder: maxQty,
              image: product.primary_image || '',
            },
            qty,
          );
          if (feedbackEl) feedbackEl.textContent = t('added_to_cart');
          openDrawer();
        });
      }

      syncVariantUI();

      // Refresh live availability and prices from /_pages/catalog (fail-open)
      const skus = product.variants.map((v) => v.sku).filter(Boolean);
      if (skus.length > 0 && !store.preview) {
        fetch(`/_pages/catalog?skus=${encodeURIComponent(skus.join(','))}`)
          .then((res) => (res.ok ? res.json() : null))
          .then((data) => {
            if (!data || !Array.isArray(data.items)) return;
            for (const live of data.items) {
              const target = product.variants.find((v) => v.sku === live.sku);
              if (!target) continue;
              target.available = Boolean(live.available);
              target.stock_state = live.stock_state || (live.available ? 'in' : 'out');
              if (typeof live.price_cents === 'number' && live.price_cents > 0) {
                target.price_cents = live.price_cents;
              }
              if (live.compare_at_cents !== undefined) {
                target.compare_at_cents = live.compare_at_cents;
              }
              if (typeof live.lowest_30d_cents === 'number' && live.lowest_30d_cents > 0) {
                target.lowest_30d_cents = live.lowest_30d_cents;
              }
            }
            syncVariantUI();
          })
          .catch(() => {
            // Keep static snapshot prices/availability when offline
          });
      }
    }
  }

  // --- Cart & Checkout Page ---
  if (cartPage) {
    const itemsContainer = document.getElementById('sp-cart-items');
    const shipBar = document.getElementById('sp-free-shipping');
    const subtotalEl = document.getElementById('sp-summary-subtotal');
    const shippingEl = document.getElementById('sp-summary-shipping');
    const vatEl = document.getElementById('sp-summary-vat');
    const totalEl = document.getElementById('sp-summary-total');
    const form = document.getElementById('sp-checkout-form');
    const errorBox = document.getElementById('sp-checkout-error');
    const submitBtn = document.getElementById('sp-checkout-submit');
    const countrySelect = document.getElementById('sp-shipping-country');
    const addressSection = document.getElementById('sp-shipping-address-fields');
    const invoiceToggle = document.getElementById('sp-need-invoice');
    const invoiceFields = document.getElementById('sp-invoice-fields');
    const invoiceTaxInput = document.getElementById('sp-invoice-tax-id');
    const invoiceNameInput = document.getElementById('sp-invoice-name');
    const shippingMethodList = document.getElementById('sp-shipping-methods');

    const liveCatalog = {};

    function getSelectedRadio(name) {
      const checked = cartPage.querySelector(`input[name="${name}"]:checked`);
      return checked ? checked.value : '';
    }

    function showCheckoutError(msg) {
      if (!errorBox) return;
      errorBox.textContent = msg;
      errorBox.hidden = !msg;
    }

    function syncShippingVisibility(method) {
      if (!addressSection) return;
      const isPickup = Boolean(method && method.pickup);
      addressSection.hidden = isPickup;
      for (const inp of addressSection.querySelectorAll('input[data-sp-addr-req], select[data-sp-addr-req]')) {
        inp.required = !isPickup;
      }
    }

    function syncShippingMethodsForCountry() {
      if (!shippingMethodList) return;
      const country = countrySelect ? countrySelect.value : '';
      const methods = Array.isArray(store.shipping) ? store.shipping : [];
      const eligible = country
        ? methods.filter(
            (m) => !Array.isArray(m.countries) || m.countries.length === 0 || m.countries.includes(country),
          )
        : methods;
      const visible = eligible.length > 0 ? eligible : methods;
      const currentID = getSelectedRadio('shipping_method');
      const selected = visible.find((m) => m.id === currentID) || visible[0];

      clear(shippingMethodList);
      for (const m of visible) {
        const radio = el('input', {
          type: 'radio',
          name: 'shipping_method',
          value: m.id,
          checked: selected && m.id === selected.id,
          disabled: Boolean(store.preview),
        });
        radio.addEventListener('change', () => renderCheckoutPage(loadCart()));
        const nameLabel = localizedText(m.name, lang, m.id);
        const priceLabel = m.price_cents === 0 ? t('shipping_free') : fmtMoney(m.price_cents);
        const freeHint =
          m.free_over_cents !== undefined && m.free_over_cents !== null && m.free_over_cents > 0
            ? ` (${t('shipping_free')} ≥ ${fmtMoney(m.free_over_cents)})`
            : '';
        const pickupHint = m.pickup ? ` · ${t('pickup_in_store')}` : '';
        shippingMethodList.append(
          el('label', { className: 'sp-radio-card' }, [
            radio,
            el('span', { className: 'sp-radio-text' }, [
              el('strong', { text: nameLabel }),
              el('span', { className: 't-small sp-muted', text: `${priceLabel}${freeHint}${pickupHint}` }),
            ]),
          ]),
        );
      }
    }

    function syncInvoiceVisibility(totalCents) {
      if (!invoiceFields || !invoiceToggle) return;
      const mustInvoice = totalCents > 300000;
      if (mustInvoice) {
        invoiceToggle.checked = true;
        invoiceToggle.disabled = true;
      } else if (!store.preview) {
        invoiceToggle.disabled = false;
      }
      const open = mustInvoice || invoiceToggle.checked;
      invoiceFields.hidden = !open;
      if (invoiceTaxInput) invoiceTaxInput.required = open;
      if (invoiceNameInput) invoiceNameInput.required = open;
    }

    function renderCheckoutPage(cart) {
      if (itemsContainer) {
        clear(itemsContainer);
        if (cart.items.length === 0) {
          itemsContainer.append(
            el('div', { className: 'sp-empty-cart' }, [
              el('p', { className: 't-body', text: t('cart_empty') }),
              el('a', {
                href: safeHref(`${base}/${lang}/`),
                className: 'sp-button sp-button-secondary t-button',
                text: t('continue_shopping'),
              }),
            ]),
          );
        } else {
          itemsContainer.append(
            el(
              'ul',
              { className: 'sp-cart-list' },
              cart.items.map((it) => buildCartLine(it, liveCatalog[it.sku] || null)),
            ),
          );
        }
      }

      const subtotal = calcSubtotal(cart);
      const country = countrySelect ? countrySelect.value : '';
      const method = pickShippingMethod(getSelectedRadio('shipping_method'), country);
      const shipCost = cart.items.length > 0 ? calcShippingCost(method, subtotal) : 0;
      const total = subtotal + shipCost;
      const vat = calcVAT(cart);

      syncShippingVisibility(method);
      syncInvoiceVisibility(total);
      if (shipBar) renderFreeShippingBanner(shipBar, method, subtotal);

      if (subtotalEl) subtotalEl.textContent = fmtMoney(subtotal);
      if (shippingEl) shippingEl.textContent = shipCost === 0 ? t('shipping_free') : fmtMoney(shipCost);
      if (vatEl) vatEl.textContent = fmtMoney(vat);
      if (totalEl) totalEl.textContent = fmtMoney(total);
      if (submitBtn && !store.preview) {
        submitBtn.disabled = cart.items.length === 0 || !store.checkout;
      }
    }

    if (countrySelect) {
      countrySelect.addEventListener('change', () => {
        syncShippingMethodsForCountry();
        renderCheckoutPage(loadCart());
      });
    }
    if (invoiceToggle) {
      invoiceToggle.addEventListener('change', () => renderCheckoutPage(loadCart()));
    }

    syncShippingMethodsForCountry();
    listeners.push(renderCheckoutPage);

    // Refresh cart SKUs against live catalog
    const initialCart = loadCart();
    if (initialCart.items.length > 0 && !store.preview) {
      const skus = initialCart.items.map((x) => x.sku).join(',');
      fetch(`/_pages/catalog?skus=${encodeURIComponent(skus)}`)
        .then((res) => (res.ok ? res.json() : null))
        .then((data) => {
          if (!data || !Array.isArray(data.items)) return;
          const cart = loadCart();
          let changed = false;
          for (const live of data.items) {
            liveCatalog[live.sku] = live;
            const it = cart.items.find((x) => x.sku === live.sku);
            if (it && typeof live.price_cents === 'number' && live.price_cents > 0 && it.priceCents !== live.price_cents) {
              it.priceCents = live.price_cents;
              changed = true;
            }
          }
          if (changed) saveCart(cart);
          else renderCheckoutPage(cart);
        })
        .catch(() => {
          // ignore network errors
        });
    }

    if (form && form.tagName === 'FORM') {
      form.addEventListener('submit', async (ev) => {
        ev.preventDefault();
        showCheckoutError('');
        const cart = loadCart();
        if (cart.items.length === 0) {
          showCheckoutError(t('error_empty_cart'));
          return;
        }
        const fd = new FormData(form);
        const buyerName = String(fd.get('buyer_name') || '').trim();
        const buyerEmail = String(fd.get('buyer_email') || '').trim();
        const buyerPhone = String(fd.get('buyer_phone') || '').trim();
        const termsAccepted = fd.get('accept_terms') === 'on';
        const country = String(fd.get('shipping_country') || (store.countries && store.countries[0]) || 'ES').trim();
        const method = pickShippingMethod(getSelectedRadio('shipping_method'), country);
        const gateway = getSelectedRadio('payment_gateway') || (store.payment_options && store.payment_options[0] && store.payment_options[0].gateway) || '';
        const paymentOption = (store.payment_options || []).find((o) => o.gateway === gateway);

        if (!termsAccepted) {
          showCheckoutError(t('error_terms_required'));
          return;
        }
        if (!buyerName || !buyerEmail || !method || !gateway) {
          showCheckoutError(t('error_required_fields'));
          return;
        }

        let shippingAddress;
        if (!method.pickup) {
          const street = String(fd.get('shipping_street') || '').trim();
          const postalCode = String(fd.get('shipping_postal_code') || '').trim();
          const city = String(fd.get('shipping_city') || '').trim();
          const region = String(fd.get('shipping_region') || '').trim();
          if (!street || !postalCode || !city) {
            showCheckoutError(t('error_required_fields'));
            return;
          }
          shippingAddress = {
            street,
            postal_code: postalCode,
            city,
            region,
            country,
          };
        }

        const subtotal = calcSubtotal(cart);
        const total = subtotal + calcShippingCost(method, subtotal);
        let invoice;
        if (total > 300000 || (invoiceToggle && invoiceToggle.checked)) {
          const taxId = String(fd.get('invoice_tax_id') || '').trim();
          const invName = String(fd.get('invoice_name') || '').trim();
          if (!taxId || !invName) {
            showCheckoutError(t('error_tax_id'));
            return;
          }
          invoice = {
            tax_id: taxId,
            name: invName,
            address: shippingAddress || { country },
          };
        }

        if (submitBtn) {
          submitBtn.disabled = true;
          submitBtn.textContent = t('processing_order');
        }

        try {
          const altchaRes = await fetch('/_pages/altcha', { method: 'GET' });
          if (!altchaRes.ok) throw new Error('altcha_failed');
          const challenge = await altchaRes.json();
          const altchaPayload = await solveAltcha(challenge);

          const payload = {
            checkout_token: checkoutToken,
            items: cart.items.map((it) => ({ sku: it.sku, qty: it.qty })),
            buyer: { email: buyerEmail, name: buyerName, phone: buyerPhone },
            shipping: { method_id: method.id, address: shippingAddress },
            payment: { gateway, method: (paymentOption && paymentOption.method) || '' },
            terms_version: Number(store.terms_version) || 1,
            language: lang,
            altcha: altchaPayload,
            base,
          };
          if (invoice) payload.invoice = invoice;

          const res = await fetch('/_pages/checkout', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
          });
          const body = await res.json().catch(() => null);
          if (!res.ok) {
            const code = body && body.error && body.error.code;
            if (code === 'out_of_stock') showCheckoutError(t('error_out_of_stock'));
            else if (code === 'tax_id_invalid') showCheckoutError(t('error_tax_id'));
            else showCheckoutError((body && body.error && body.error.message) || t('error_generic'));
            if (submitBtn) {
              submitBtn.disabled = false;
              submitBtn.textContent = t('pay_now');
            }
            return;
          }

          if (body && body.order_id && body.order_token) {
            try {
              const saved = JSON.stringify({
                order_id: body.order_id,
                order_token: body.order_token,
                payment_id: body.pay && body.pay.payment_id ? body.pay.payment_id : '',
              });
              globalThis.sessionStorage.setItem(`sytue:order:${body.order_id}`, saved);
              globalThis.sessionStorage.setItem('sytue:last_order', saved);
            } catch {
              // ignore sessionStorage errors
            }
          }

          clearCart();

          if (body && body.pay && body.pay.url) {
            const dest = safeHref(body.pay.url);
            if (dest !== '#') {
              globalThis.location.assign(dest);
              return;
            }
          }
          if (body && body.pay && body.pay.payment_id && body.order_token) {
            submitSameOriginPost(`/_pages/pay/${encodeURIComponent(body.pay.payment_id)}`, {
              token: body.order_token,
            });
            return;
          }
          if (body && body.order_id) {
            globalThis.location.assign(
              rutaPropia(`${base}/${lang}/order/?id=${encodeURIComponent(body.order_id)}`),
            );
            return;
          }
        } catch {
          showCheckoutError(t('error_generic'));
          if (submitBtn) {
            submitBtn.disabled = false;
            submitBtn.textContent = t('pay_now');
          }
        }
      });
    }
  }

  function submitSameOriginPost(actionPath, fields, targetBlank) {
    const f = el('form', {
      method: 'post',
      action: safeHref(actionPath),
      target: targetBlank ? '_blank' : undefined,
      hidden: true,
    });
    for (const [k, v] of Object.entries(fields)) {
      f.append(el('input', { type: 'hidden', name: k, value: v }));
    }
    document.body.append(f);
    f.submit();
  }

  // --- Order Status Page ---
  if (orderPage) {
    const statusRoot = document.getElementById('sp-order-status');
    const params = new URLSearchParams(globalThis.location.search);
    let orderID = params.get('id') || '';
    let orderToken = params.get('token') || '';
    let paymentID = '';

    try {
      const rawSaved = orderID
        ? globalThis.sessionStorage.getItem(`sytue:order:${orderID}`)
        : globalThis.sessionStorage.getItem('sytue:last_order');
      const saved = parseJSON(rawSaved, null);
      if (saved) {
        if (!orderID && saved.order_id) orderID = saved.order_id;
        if (!orderToken && saved.order_token) orderToken = saved.order_token;
        if (saved.payment_id) paymentID = saved.payment_id;
      }
    } catch {
      // ignore sessionStorage errors
    }

    function renderOrder(order) {
      if (!statusRoot) return;
      clear(statusRoot);
      const statusKey = `order_status_${order.status}`;
      const rows = (order.items || []).map((it) =>
        el('li', { className: 'sp-summary-row' }, [
          el('span', { text: `${it.name} × ${it.quantity}` }),
          el('span', { text: fmtMoney(it.total_cents) }),
        ]),
      );

      const actions = [];
      if (order.status === 'pending_payment' && paymentID && orderToken) {
        const retryBtn = el('button', {
          type: 'button',
          className: 'sp-button sp-button-primary t-button',
          text: t('order_retry_payment'),
        });
        retryBtn.addEventListener('click', () => {
          submitSameOriginPost(`/_pages/pay/${encodeURIComponent(paymentID)}`, { token: orderToken });
        });
        actions.push(retryBtn);
      }
      if (order.has_invoice && orderToken) {
        const invBtn = el('button', {
          type: 'button',
          className: 'sp-button sp-button-secondary t-button',
          text: t('order_download_invoice'),
        });
        invBtn.addEventListener('click', () => {
          submitSameOriginPost(
            `/_pages/orders/${encodeURIComponent(order.id)}/invoice`,
            { token: orderToken },
            true,
          );
        });
        actions.push(invBtn);
      }
      actions.push(
        el('a', {
          href: safeHref(`${base}/${lang}/`),
          className: 'sp-button sp-button-secondary t-button',
          text: t('back_to_shop'),
        }),
      );

      statusRoot.append(
        el('div', { className: 'sp-order-card' }, [
          el('p', { className: 't-label sp-muted', text: `${t('order_number')} ${order.number}` }),
          el('p', { className: `sp-order-status sp-status-${order.status} t-h4`, text: t(statusKey) }),
          el('ul', { className: 'sp-order-items' }, rows),
          el('div', { className: 'sp-summary-row' }, [
            el('span', { text: t('subtotal') }),
            el('span', { text: fmtMoney(order.subtotal_cents) }),
          ]),
          el('div', { className: 'sp-summary-row' }, [
            el('span', { text: t('shipping') }),
            el('span', { text: order.shipping_cents === 0 ? t('shipping_free') : fmtMoney(order.shipping_cents) }),
          ]),
          el('div', { className: 'sp-summary-row sp-summary-total' }, [
            el('span', { text: t('total') }),
            el('strong', { text: fmtMoney(order.total_cents) }),
          ]),
          el('p', { className: 't-small sp-muted', text: t('withdrawal_14d') }),
          el('div', { className: 'sp-order-actions' }, actions),
        ]),
      );
    }

    let polls = 0;
    async function pollOrder() {
      if (!statusRoot) return;
      if (!orderID || !orderToken) {
        clear(statusRoot);
        statusRoot.append(
          el('p', { className: 't-body', text: t('order_not_found') }),
          el('a', {
            href: safeHref(`${base}/${lang}/`),
            className: 'sp-button sp-button-secondary t-button',
            text: t('back_to_shop'),
          }),
        );
        return;
      }
      try {
        const res = await fetch(`/_pages/orders/${encodeURIComponent(orderID)}`, {
          method: 'GET',
          headers: { 'X-Sytue-Pedido': orderToken },
        });
        if (!res.ok) throw new Error('order_fetch_failed');
        const order = await res.json();
        if (order.status === 'paid' || order.status === 'fulfilled') {
          if (loadCart().items.length > 0) clearCart();
        }
        renderOrder(order);
        if (order.status === 'pending_payment' && polls < 10) {
          polls += 1;
          setTimeout(pollOrder, 3000);
        }
      } catch {
        clear(statusRoot);
        statusRoot.append(el('p', { className: 't-body', text: t('order_not_found') }));
      }
    }

    pollOrder();
  }

  listeners.push(updateBadges, renderDrawer);
  const startCart = loadCart();
  for (const fn of listeners) fn(startCart);

  globalThis.addEventListener('storage', (ev) => {
    if (ev.key === storageKey) {
      const updated = loadCart();
      for (const fn of listeners) fn(updated);
    }
  });
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initStorefront, { once: true });
} else {
  initStorefront();
}
