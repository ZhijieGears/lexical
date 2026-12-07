// Sorts each job of sort-tailorings.go.txt with ICU 78.3 through Node.js 24.21's Intl.Collator (ties broken by the
// original index) and reports where lexical's order differs. Usage: node sort-tailorings.js jobs.json icu.json
const fs = require("fs");
const jobs = JSON.parse(fs.readFileSync(process.argv[2]));
const cases = [];
const skipped = [];
let differ = 0;
for (const j of jobs) {
  const tag = j.tag.replace(/^und/, "en");
  const coll = new Intl.Collator(tag, { sensitivity: "variant" });
  if (coll.resolvedOptions().locale.split("-")[0] !== tag.split("-")[0]) {
    skipped.push(j.tag);
    continue;
  }
  const order = j.strings.map((_, i) => i).sort((a, b) => coll.compare(j.strings[a], j.strings[b]) || a - b);
  const same = order.every((v, i) => v === j.order[i]);
  if (!same) {
    differ++;
    let n = 0;
    for (let i = 0; i < order.length; i++) if (order[i] !== j.order[i]) n++;
    console.log("differs", j.tag, n, "of", order.length);
  }
  cases.push({ params: { language: j.tag }, value: j.strings, order, same });
}
console.log("Node " + process.version + ", ICU " + process.versions.icu + ", CLDR " + process.versions.cldr);
console.log("jobs", jobs.length, "vectors", cases.length, "differ", differ, "skipped", skipped.join(" "));
fs.writeFileSync(process.argv[3], JSON.stringify(cases));
