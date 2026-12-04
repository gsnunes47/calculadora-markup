import { parseCost, parseInteger, formatMoney, formatCostInput } from "../src/format.js";

function equal(got, want) {
  if (got !== want) throw new Error(`Recebido ${got}; esperado ${want}`);
}

for (const [text, want] of [["10", "1000"], ["10,5", "1050"], ["1.234,56", "123456"], ["R$ 0,01", "1"], ["90.071.992.547.409,93", "9007199254740993"]]) {
  equal(parseCost(text), want);
}
for (const text of ["", "0", "-1", "10.50", "1,234", "1e3", "1.23,45"]) {
  let rejected = false;
  try { parseCost(text); } catch { rejected = true; }
  equal(rejected, true);
}
equal(parseInteger("00300"), "300");
equal(parseInteger("0", true), "0");
for (const text of ["", "0", "1.5", "1e3", "-1"]) {
  let rejected = false;
  try { parseInteger(text); } catch { rejected = true; }
  equal(rejected, true);
}
equal(formatMoney("1900").replaceAll("\u00a0", " "), "R$ 19,00");
equal(formatMoney("9007199254740993").replaceAll("\u00a0", " "), "R$ 90.071.992.547.409,93");
equal(formatCostInput("123456"), "1.234,56");
console.log("Conversão e formatação pt-BR: OK");
