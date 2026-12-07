import { parseCost, parseInteger, formatMoney, formatCostInput, formatQuantity } from "./format.js";

if (window.calculadoraWasmReady) await window.calculadoraWasmReady;

let Calculate;
let CalculateWithMarkup;
let copyText;

if (window.calculadoraWasm) {
  const callWasm = (method, ...args) => {
    const response = method(...args);
    if (response.error) throw new Error(response.error);
    return response;
  };
  Calculate = (...args) => callWasm(window.calculadoraWasm.calculate, ...args);
  CalculateWithMarkup = (...args) => callWasm(window.calculadoraWasm.calculateWithMarkup, ...args);
  copyText = text => navigator.clipboard.writeText(text);
} else {
  ({ Calculate, CalculateWithMarkup } = await import("../bindings/calculadora/app.js"));
  const { Clipboard } = await import("/wails/runtime.js");
  copyText = text => Clipboard.SetText(text);
}

const form = document.getElementById("pricing-form");
const cost = document.getElementById("cost");
const quantity = document.getElementById("quantity");
const markup = document.getElementById("markup");
const mode = document.getElementById("mode");
const status = document.getElementById("status");
const error = document.getElementById("error");
const unitPrice = document.getElementById("unit-price");
const totalPrice = document.getElementById("total-price");
const detail = document.getElementById("total-detail");
const results = document.querySelector(".results");
const copyButtons = [...document.querySelectorAll("[data-copy]")];
let manual = false;
let revision = 0;
let timer;
let result = null;

function updateMode() {
  mode.textContent = manual ? "Manual" : "Automático";
  mode.classList.toggle("manual", manual);
}

function invalidate() {
  clearTimeout(timer);
  revision++;
  result = null;
  unitPrice.textContent = totalPrice.textContent = "—";
  detail.textContent = "Preencha os dados para calcular";
  status.textContent = error.textContent = "";
  results.setAttribute("aria-busy", "false");
  copyButtons.forEach(button => { button.disabled = true; });
  [cost, quantity, markup].forEach(input => {
    input.removeAttribute("aria-invalid");
    document.getElementById(`${input.id}-error`).textContent = "";
  });
}

function read(input, parser) {
  try { return parser(input.value); }
  catch (err) {
    input.setAttribute("aria-invalid", "true");
    document.getElementById(`${input.id}-error`).textContent = err.message;
    return null;
  }
}

async function calculate(explicit = false) {
  const current = revision;
  if (!explicit && (!cost.value.trim() || !quantity.value.trim())) return;
  const cents = read(cost, parseCost);
  const units = read(quantity, parseInteger);
  const percent = manual ? read(markup, value => parseInteger(value, true)) : null;
  if (cents === null || units === null || (manual && percent === null)) return;
  results.setAttribute("aria-busy", "true");
  status.textContent = "Calculando…";
  try {
    const response = manual
      ? await CalculateWithMarkup(cents, units, percent)
      : await Calculate(cents, units);
    if (current !== revision) return;
    result = response;
    markup.value = response.markup;
    markup.disabled = false;
    unitPrice.textContent = formatMoney(response.unitPrice);
    totalPrice.textContent = formatMoney(response.totalPrice);
    detail.textContent = `${formatQuantity(units)} ${units === "1" ? "unidade" : "unidades"} · acréscimo de ${response.markup}%`;
    status.textContent = manual ? "Preço calculado com o acréscimo manual." : "Preço calculado com o acréscimo da tabela.";
    copyButtons.forEach(button => { button.disabled = false; });
  } catch (err) {
    if (current !== revision) return;
    status.textContent = "";
    error.textContent = err.message || "Não foi possível calcular. Verifique os valores e tente novamente.";
  } finally {
    if (current === revision) results.setAttribute("aria-busy", "false");
  }
}

for (const input of [cost, quantity]) {
  input.addEventListener("input", () => {
    manual = false;
    markup.value = "";
    markup.disabled = true;
    updateMode();
    invalidate();
    timer = setTimeout(() => calculate(), 250);
  });
}

markup.addEventListener("input", () => {
  manual = true;
  updateMode();
  invalidate();
  timer = setTimeout(() => calculate(), 250);
});

cost.addEventListener("blur", () => {
  try { cost.value = formatCostInput(parseCost(cost.value)); } catch { /* Validar ao calcular. */ }
});

form.addEventListener("submit", event => {
  event.preventDefault();
  invalidate();
  calculate(true);
});

copyButtons.forEach(button => button.addEventListener("click", async () => {
  if (!result) return;
  const current = revision;
  try {
    await copyText(formatMoney(result[button.dataset.copy]));
    if (current === revision) status.textContent = "Valor copiado!";
  } catch {
    if (current === revision) error.textContent = "Não foi possível copiar o valor. Tente novamente.";
  }
}));
