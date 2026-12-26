import assert from 'node:assert/strict';
import { currencies, parseUnits, decimal, amount } from './src/money.ts';
for (const code of currencies) {
  for (const units of [0n,-9223372036854775808n,9223372036854775807n,100n,-1n]) {
    assert.equal(parseUnits(decimal(units,code),code),units);
  }
}
assert.equal(amount('-1234567890123456789','USD'),'−12,345,678,901,234,567.89 USD');
assert.equal(parseUnits('12.345','KWD'),12345n);
assert.equal(parseUnits('+3.00','JPY'),3n);
assert.throws(()=>parseUnits('3.01','JPY'));
assert.match(amount('100','XXX'),/unsupported currency/);
assert.throws(()=>parseUnits('1','XXX'));
for (const raw of ['1e1','0.001','92233720368547758.08','1,000','NaN','-','']) assert.throws(()=>parseUnits(raw,'USD'));
