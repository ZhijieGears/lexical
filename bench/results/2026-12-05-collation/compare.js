// Checks orders produced by lexical against ICU 78.3 through Node.js 24.21's Intl.Collator. Usage: node compare.js
// jobs.json. A job is {tag, sensitivity, strings, order}: order is lexical's order of strings.
const fs = require("fs");
const jobs = JSON.parse(fs.readFileSync(process.argv[2]));
const options = {
  base: { sensitivity: "base" },
  accent: { sensitivity: "accent" },
  variant: { sensitivity: "variant" },
  case: { sensitivity: "case" },
  punct: { sensitivity: "variant", ignorePunctuation: true },
};
let checked = 0, pairs = 0, bad = 0, quirks = 0;
const noData = [];
for (const j of jobs) {
  const coll = new Intl.Collator(j.tag.replace(/^und/, "en"), options[j.sensitivity || "variant"]);
  const resolved = coll.resolvedOptions().locale;
  const want = j.tag.replace(/^und/, "en").split("-")[0];
  if (resolved.split("-")[0] !== want) {
    noData.push(j.tag + " -> " + resolved);
    continue;
  }
  checked++;
  let diffs = 0;
  const ex = [];
  for (let i = 1; i < j.order.length; i++) {
    const ia = j.order[i - 1], ib = j.order[i];
    const a = j.strings[ia], b = j.strings[ib];
    pairs++;
    const c = coll.compare(a, b);
    if (c < 0 || (c === 0 && ia < ib)) continue;
    // ICU 78.3's compare() skips an identical prefix and only backs up over digits that the tailoring itself maps, so
    // in a tailoring a non-ASCII digit after a shared ASCII digit is not read as part of the number, unlike in ICU's
    // sort keys. Different first letters keep the prefix from being skipped; the first is the smaller one at the
    // tertiary level.
    const [x, y] = j.tag.includes("kf-upper") ? ["X", "x"] : ["x", "X"];
    const r = coll.compare(x + a, y + b);
    if (j.tag.includes("-kn") && c > 0 && (r < 0 || (r === 0 && ia < ib))) {
      quirks++;
      continue;
    }
    diffs++;
    if (ex.length < 6) ex.push(JSON.stringify(a) + " > " + JSON.stringify(b));
  }
  if (diffs) {
    bad++;
    console.log(j.tag, j.sensitivity || "", "->", resolved, coll.resolvedOptions().collation, "n=" + j.order.length, "diffs=" + diffs, ex.join(" | "));
  }
}
console.log("Node " + process.version + ", ICU " + process.versions.icu + ", CLDR " + process.versions.cldr + ", Unicode " + process.versions.unicode);
console.log("jobs " + jobs.length + ", checked " + checked + ", adjacent pairs " + pairs + ", jobs with differences " + bad + ", ICU compare() prefix quirk " + quirks);
console.log("Node has no data for: " + [...new Set(noData)].join(", "));
