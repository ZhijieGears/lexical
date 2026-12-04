const inp=require("./in.json");
const out={};
const tags=["zh","zh-u-co-pinyin","zh-u-co-stroke","zh-Hant","zh-u-co-zhuyin","ja","es","es-u-co-trad","de","de-u-co-phonebk","sv","da","fi","fr","en","tr","cs","und","ko"];
for (const t of tags){ const c=new Intl.Collator(t); out[t]={zh:[...inp.zh].sort(c.compare), words:[...inp.words].sort(c.compare), resolved:c.resolvedOptions().locale+" "+c.resolvedOptions().collation};}
const n=new Intl.Collator("en",{numeric:true}); out["en-numeric"]={words:[...inp.words].sort(n.compare), zh:[]};
require("fs").writeFileSync("icu.json",JSON.stringify(out));
