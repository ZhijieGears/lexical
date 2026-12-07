# Turns the ICU orders of sort-tailorings.js into the cases of sort-tailorings.json. For zh pinyin, stroke and zhuyin,
# which lexical builds from CLDR's full rules and ICU from the short ones, it keeps the longest run of ICU's order that
# lexical's order keeps too. Usage: python3 sort-tailorings.py jobs.json icu.json (rewrites the cases of
# sort-tailorings.json, keeping its header).
import bisect, json, sys

jobs = {j["tag"]: j for j in json.load(open(sys.argv[1]))}
out = []
for c in json.load(open(sys.argv[2])):
    j = jobs[c["params"]["language"]]
    if c["same"]:
        out.append({"params": c["params"], "value": c["value"], "order": c["order"]})
        continue
    rank = {v: i for i, v in enumerate(j["order"])}
    seq = [rank[v] for v in c["order"]]
    tails, tidx, prev = [], [], [-1] * len(seq)
    for i, x in enumerate(seq):
        k = bisect.bisect_left(tails, x)
        if k == len(tails):
            tails.append(x)
            tidx.append(i)
        else:
            tails[k], tidx[k] = x, i
        prev[i] = tidx[k - 1] if k > 0 else -1
    keep, i = set(), tidx[-1]
    while i >= 0:
        keep.add(c["order"][i])
        i = prev[i]
    strs = [s for i, s in enumerate(c["value"]) if i in keep]
    pos = {s: i for i, s in enumerate(strs)}
    out.append({"params": c["params"], "value": strs, "order": [pos[c["value"][k]] for k in c["order"] if c["value"][k] in pos]})
d = json.load(open("sort-tailorings.json"))
d["cases"] = out
open("sort-tailorings.json", "w").write(json.dumps(d, indent=1, ensure_ascii=False) + "\n")
