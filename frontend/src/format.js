const currency = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });
const integer = new Intl.NumberFormat("pt-BR");

export function parseCost(text) {
  const value = text.trim().replace(/^R\$\s*/, "");
  if (!/^(?:\d+|\d{1,3}(?:\.\d{3})+)(?:,\d{1,2})?$/.test(value)) {
    throw new Error("Informe o custo em reais. Ex.: 10,50 ou 1.234,56.");
  }
  const [whole, fraction = ""] = value.replaceAll(".", "").split(",");
  const cents = BigInt(whole) * 100n + BigInt(fraction.padEnd(2, "0"));
  if (cents <= 0n) throw new Error("O custo deve ser maior que zero.");
  return cents.toString();
}

export function parseInteger(text, allowZero = false) {
  const value = text.trim();
  if (!/^\d+$/.test(value) || (!allowZero && BigInt(value) === 0n)) {
    throw new Error(allowZero ? "Informe um percentual inteiro, a partir de 0%." : "Informe uma quantidade inteira maior que zero.");
  }
  return BigInt(value).toString();
}

export function formatMoney(cents) {
  const value = BigInt(cents);
  return currency.formatToParts(value / 100n).map(part =>
    part.type === "fraction" ? (value % 100n).toString().padStart(2, "0") : part.value
  ).join("");
}

export function formatCostInput(cents) {
  const value = BigInt(cents);
  return `${integer.format(value / 100n)},${(value % 100n).toString().padStart(2, "0")}`;
}

export function formatQuantity(quantity) {
  return integer.format(BigInt(quantity));
}
