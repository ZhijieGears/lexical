// Writes the normalizeDate vectors: the full, long, medium and short dates and the year with month that ICU 78.3
// (CLDR 48.0) writes through Node.js 24.21's Intl.DateTimeFormat for three dates in 46 locales, with the Gregorian
// calendar; a text a locale writes twice is kept once. Usage: node normalize-date.js > normalize-date.json.
const locales = ["en-US", "en-GB", "en-IN", "de", "fr", "fr-CA", "es", "es-MX", "it", "pt", "pt-PT", "nl", "sv", "da", "nb", "fi", "pl", "cs", "ru", "uk", "bg", "sr", "el", "tr", "hu", "ro", "ar", "fa", "he", "hi", "bn", "th", "vi", "id", "ms", "zh", "zh-Hant", "zh-HK", "ja", "ko", "sw", "yo", "ca", "lt", "kk", "dz"];
const dates = [[2026, 12, 4], [2026, 3, 7], [1999, 11, 30]];
const out = [];
for (const loc of locales) {
  const seen = new Set();
  for (const [i, [y, m, d]] of dates.entries()) {
    const t = new Date(Date.UTC(y, m - 1, d));
    const iso = `${y}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
    const forms = ['full', 'long', 'medium', 'short'].map(s => [new Intl.DateTimeFormat(loc, {dateStyle: s, timeZone: 'UTC', calendar: 'gregory'}).format(t), iso]);
    if (i === 0) forms.push([new Intl.DateTimeFormat(loc, {year: 'numeric', month: 'long', timeZone: 'UTC', calendar: 'gregory'}).format(t), iso.slice(0, 7)]);
    for (const [v, want] of forms) {
      if (seen.has(v)) continue;
      seen.add(v);
      out.push({params: {language: loc, reference: '2026-12-05'}, value: v, date: want});
    }
  }
}
console.log(JSON.stringify(out, null, 1)); // the cases of normalize-date.json, whose header names the reference
