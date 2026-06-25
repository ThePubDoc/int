"use strict";

const state = {
  currency: "INR",
  currentMonthIndex: 1,
};

// ---- API helper ----------------------------------------------------------
async function api(path, options) {
  const res = await fetch(path, options);
  const body = await res.json();
  if (!res.ok || !body.success) {
    throw new Error(body.error || `Request failed: ${res.status}`);
  }
  return body.data;
}

// ---- formatting ----------------------------------------------------------
const LOCALES = { INR: "en-IN", USD: "en-US" };

function money(amount) {
  const locale = LOCALES[state.currency] || "en-US";
  return new Intl.NumberFormat(locale, {
    style: "currency",
    currency: state.currency,
    maximumFractionDigits: 0,
  }).format(amount || 0);
}

function el(tag, attrs = {}, children = []) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (k === "class") node.className = v;
    else if (k === "text") node.textContent = v;
    else node.setAttribute(k, v);
  }
  for (const c of [].concat(children)) {
    if (c) node.appendChild(typeof c === "string" ? document.createTextNode(c) : c);
  }
  return node;
}

// ---- renderers -----------------------------------------------------------
function renderEmployee(view) {
  state.currency = view.currency;
  document.getElementById("brand-sub").textContent =
    `${view.country} · ${view.financialYear}`;
  document.getElementById("fy-badge").textContent = view.financialYear;
  document.getElementById("employee-chip").innerHTML =
    `<strong>${view.name}</strong>${view.id} · ${view.country}`;

  const select = document.getElementById("component-select");
  select.innerHTML = "";
  for (const comp of view.savingComponents) {
    select.appendChild(
      el("option", { value: comp.id, text: `${comp.name} — cap ${money(comp.limit)}` })
    );
  }
  const declared = view.declarations || {};
  const first = view.savingComponents[0];
  if (first && declared[first.id]) {
    document.getElementById("amount-input").value = declared[first.id];
  }

  // Company allowances (FBP)
  state.companyComponents = view.companyComponents || [];
  const allowanceSelect = document.getElementById("allowance-select");
  allowanceSelect.innerHTML = "";
  for (const a of state.companyComponents) {
    allowanceSelect.appendChild(el("option", { value: a.id, text: a.name }));
  }
  updateAllowanceCap();
  const declaredAllow = view.companyAllowances || {};
  const firstAllow = state.companyComponents[0];
  if (firstAllow && declaredAllow[firstAllow.id]) {
    document.getElementById("allowance-input").value = declaredAllow[firstAllow.id];
  }
}

function updateAllowanceCap() {
  const id = document.getElementById("allowance-select").value;
  const comp = (state.companyComponents || []).find((a) => a.id === id);
  document.getElementById("allowance-cap").textContent =
    comp ? `· exempt up to ${money(comp.annualLimit)}/yr` : "";
}

function metric(label, value, sub, accent) {
  return el("div", { class: accent ? "metric accent" : "metric" }, [
    el("div", { class: "label", text: label }),
    el("div", { class: "value", text: value }),
    sub ? el("div", { class: "sub", text: sub }) : null,
  ]);
}

function renderSummary(s) {
  state.currentMonthIndex = s.monthsCompleted + 1;

  const cards = document.getElementById("summary-cards");
  cards.innerHTML = "";
  cards.append(
    metric("Net tax paid till date", money(s.netTaxPaidTillDate),
      `${s.monthsCompleted} month(s) processed · now ${s.currentMonthName}`),
    metric("Projected next-month tax", money(s.projectedNextMonthTax),
      "Recurring monthly TDS"),
    metric("Projected annual tax", money(s.projectedAnnualTax),
      `Effective on ${money(s.taxableIncome)} taxable`, true),
    metric("Taxable income", money(s.taxableIncome),
      `Gross ${money(s.annualGross)}`),
  );

  renderBreakdown(s);
}

function renderBreakdown(s) {
  const box = document.getElementById("deduction-breakdown");
  box.innerHTML = "";
  box.appendChild(el("p", { class: "group-label", text: "Deductions applied" }));
  for (const d of s.deductions || []) {
    box.appendChild(line(d.name, money(d.amount)));
  }
  box.appendChild(line("Taxable income", money(s.taxableIncome), "total"));
  if (s.rebate) box.appendChild(line("§87A rebate", "− " + money(s.rebate)));
  if (s.surcharge) box.appendChild(line("Cess / surcharge", money(s.surcharge)));
  box.appendChild(line("Annual tax", money(s.projectedAnnualTax), "total tax"));
}

function line(name, value, cls) {
  return el("div", { class: cls ? `line ${cls}` : "line" }, [
    el("span", { text: name }),
    el("span", { text: value }),
  ]);
}

function renderPayslip(ps) {
  const box = document.getElementById("payslip");
  box.innerHTML = "";
  box.appendChild(el("p", { class: "group-label", text: "Earnings" }));
  for (const e of ps.earnings) box.appendChild(line(e.name, money(e.amount)));
  box.appendChild(line("Gross earnings", money(ps.grossEarnings), "total"));

  box.appendChild(el("p", { class: "group-label", text: "Deductions" }));
  for (const d of ps.deductions) {
    const cls = d.name.includes("TDS") ? "tax" : "";
    box.appendChild(line(d.name, money(d.amount), cls));
  }
  box.appendChild(line("Total deductions", money(ps.totalDeductions), "total"));
  box.appendChild(line("Net pay", money(ps.netPay), "net total"));
}

function renderYear(y) {
  const body = document.getElementById("year-body");
  const foot = document.getElementById("year-foot");
  body.innerHTML = "";

  const monthSelect = document.getElementById("month-select");
  monthSelect.innerHTML = "";

  for (const ps of y.payslips) {
    const statutory = ps.totalDeductions - ps.tax;
    const tr = el("tr", ps.monthIndex === state.currentMonthIndex ? { class: "current" } : {});
    tr.append(
      el("td", { text: `${ps.monthName} ${ps.year}` }),
      el("td", { class: "num", text: money(ps.grossEarnings) }),
      el("td", { class: "num", text: money(statutory) }),
      el("td", { class: "num", text: money(ps.tax) }),
      el("td", { class: "num", text: money(ps.netPay) }),
    );
    body.appendChild(tr);

    monthSelect.appendChild(
      el("option", { value: ps.monthIndex, text: `${ps.monthName} ${ps.year}` })
    );
  }
  monthSelect.value = String(state.currentMonthIndex);

  foot.innerHTML = "";
  const ft = el("tr");
  ft.append(
    el("td", { text: "Total" }),
    el("td", { class: "num", text: money(y.totalEarnings) }),
    el("td", { class: "num", text: money(y.totalStatutoryDeductions) }),
    el("td", { class: "num", text: money(y.totalTax) }),
    el("td", { class: "num", text: money(y.totalNetPay) }),
  );
  foot.appendChild(ft);
}

// ---- actions -------------------------------------------------------------
async function loadPayslip(monthIndex) {
  const ps = await api(`/api/payslip?month=${monthIndex}`);
  renderPayslip(ps);
}

async function refreshTaxViews() {
  const [summary, year] = await Promise.all([
    api("/api/tax/summary"),
    api("/api/year"),
  ]);
  renderSummary(summary);
  renderYear(year);
}

async function refreshAfterChange(summary) {
  renderSummary(summary);
  await Promise.all([
    api("/api/year").then(renderYear),
    loadPayslip(document.getElementById("month-select").value),
  ]);
}

async function onDeclare(event) {
  event.preventDefault();
  const status = document.getElementById("declare-status");
  status.style.color = "var(--color-positive)";
  const componentId = document.getElementById("component-select").value;
  const amount = parseFloat(document.getElementById("amount-input").value) || 0;
  try {
    const summary = await api("/api/declarations", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ componentId, amount }),
    });
    await refreshAfterChange(summary);
    status.textContent = `Updated — projected annual tax is now ${money(summary.projectedAnnualTax)}.`;
  } catch (err) {
    status.style.color = "var(--color-warn)";
    status.textContent = err.message;
  }
}

async function onDeclareAllowance(event) {
  event.preventDefault();
  const status = document.getElementById("allowance-status");
  status.style.color = "var(--color-positive)";
  const componentId = document.getElementById("allowance-select").value;
  const monthlyAmount = parseFloat(document.getElementById("allowance-input").value) || 0;
  try {
    const summary = await api("/api/company-allowances", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ componentId, monthlyAmount }),
    });
    await refreshAfterChange(summary);
    status.textContent = `Applied — gross ${money(summary.annualGross)}/yr, taxable ${money(summary.taxableIncome)}.`;
  } catch (err) {
    status.style.color = "var(--color-warn)";
    status.textContent = err.message;
  }
}

// ---- bootstrap -----------------------------------------------------------
async function init() {
  try {
    const employee = await api("/api/employee");
    renderEmployee(employee);

    await refreshTaxViews();
    await loadPayslip(state.currentMonthIndex);

    const countries = await api("/api/countries");
    document.getElementById("countries-note").textContent =
      `Engine supports ${countries.length} countries: ` +
      countries.map((c) => `${c.name} (${c.currency})`).join(", ") + ".";

    document.getElementById("declare-form").addEventListener("submit", onDeclare);
    document.getElementById("allowance-form").addEventListener("submit", onDeclareAllowance);
    document.getElementById("allowance-select").addEventListener("change", updateAllowanceCap);
    document.getElementById("month-select").addEventListener("change", (e) =>
      loadPayslip(e.target.value)
    );
  } catch (err) {
    document.getElementById("brand-sub").textContent = "Error: " + err.message;
  }
}

init();
