// Writes the expected orders of the sortTexts cases below with ICU 78.3 through Node.js 24.21's Intl.Collator. Usage:
// node cases.js > cases.json. Intl.Collator takes only co, kf and kn from a tag; ka-shifted is its ignorePunctuation
// and kc with primary strength its sensitivity "case". und is ICU's root, which Node names en.
const lists = [
  [{ language: "zh" }, ["张", "b", "中", "A", "1", "阿", "a", "ア"]],
  [{ language: "zh" }, ["叭", "扒", "笆", "拔", "罢", "耙", "扮", "拌", "重庆", "长城"]],
  [{ language: "zh-u-co-stroke" }, ["猩", "猫", "搜", "搏", "一", "乙", "丁"]],
  [{ language: "zh-u-co-zhuyin" }, ["叭", "扒", "膊", "卜", "ㄅ", "八", "妈", "麻"]],
  [{ language: "zh-u-co-unihan" }, ["中", "丁", "乡", "亅", "丬", "人", "一"]],
  [{ language: "ja" }, ["熙", "专", "丽", "丧", "か", "カ", "が", "ガ", "ｶ", "かあ", "かー", "あ"]],
  [{ language: "ko" }, ["한", "가", "漢字", "a10", "각", "나"]],
  [{ language: "und" }, ["丁", "丂", "𠀀", "万", "中", "亅", "乡", "丬", "丽", "丧"]],
  [{ language: "es-u-co-trad" }, ["cosa", "chico", "dama", "llama", "luz", "lz", "cuna"]],
  [{ language: "de-u-co-phonebk" }, ["Müller", "Mueller", "Muller", "Mzz", "ö", "œ", "oe"]],
  [{ language: "da" }, ["abc", "Abc", "ABC", "aa", "Aa", "å", "z", "ø", "æ", "Resume", "resume", "œ"]],
  [{ language: "fi" }, ["đ", "ð", "d", "v", "w", "ü", "y"]],
  [{ language: "fr-CA" }, ["cote", "côte", "coté", "côté"]],
  [{ language: "en-u-kf-upper" }, ["a", "A", "b", "B", "ab", "Ab"]],
  [{ language: "en-u-kn" }, ["a10", "a9", "a100", "a09", "b1"]],
  [{ language: "en-US-u-va-posix" }, ["a", "B", "A", "b", " ", "~", "-"]],
  [{ language: "sr" }, ["я", "z", "а", "a", "ж", "č"]],
  [{ language: "sr-Latn" }, ["я", "z", "а", "a", "ž", "č", "c", "ć"]],
  [{ language: "th" }, ["เก", "กา", "ก", "ข", "แก"]],
  [{ language: "und-u-co-emoji" }, ["😃", "😀", "a", "1", "€", "🥙", "☦"]],
  [{ language: "en-u-ka-shifted" }, ["ab", "a b", "a-b", "a_c", "ac", "a,b"]],
  [{ language: "en-u-kc", strength: "primary" }, ["a", "A", "á", "Á", "b"]],
];
// 1000 short texts for the performance target of the README (2 ms): Chinese names and words, Latin words and codes with
// digits.
function thousand() {
  let x = 12345;
  const next = (n) => { x = (x * 1103515245 + 12345) % 2147483648; return x % n; };
  const han = "张王李赵刘陈杨黄周吴徐孙马朱胡郭何高林罗郑梁谢宋唐许韩冯邓曹彭曾肖田董袁潘于蒋蔡余杜叶程苏魏吕丁任沈姚卢姜崔钟谭陆汪范金石廖贾夏韦付方白邹孟熊秦邱江尹薛闫段雷侯龙史陶黎贺顾毛郝龚邵万钱严覃武戴莫孔向汤长重行乐和";
  const latin = ["apple", "Banana", "cherry", "Éclair", "delta", "Zürich", "Ångström", "naïve", "résumé", "Oslo", "ørsted", "straße", "Ölfeld", "llama", "Chile", "co-op", "e-mail", "O'Brien", "MacDonald", "mcdonald"];
  const out = new Set();
  while (out.size < 1000) {
    switch (next(4)) {
      case 0: case 1: {
        let s = "";
        for (let k = 2 + next(2); k > 0; k--) s += han[next(han.length)];
        out.add(s);
        break;
      }
      case 2: out.add(latin[next(latin.length)] + (next(2) ? "" : " " + latin[next(latin.length)])); break;
      default: out.add(["A", "B", "x", "No."][next(4)] + next(2000) + (next(2) ? "" : "-" + next(10)));
    }
  }
  return [...out];
}
lists.push([{ language: "zh" }, thousand()]);
const out = [];
for (const [params, value] of lists) {
  let tag = params.language.replace(/^und/, "en");
  const o = { sensitivity: { primary: "base", secondary: "accent" }[params.strength] || "variant" };
  if (tag.includes("-ka-shifted")) { tag = tag.replace("-u-ka-shifted", ""); o.ignorePunctuation = true; }
  if (tag.includes("-kc")) { tag = tag.replace("-u-kc", ""); o.sensitivity = "case"; }
  const coll = new Intl.Collator(tag, o);
  const want = tag.split("-")[0];
  if (coll.resolvedOptions().locale.split("-")[0] !== want) throw new Error("no ICU data for " + tag);
  const order = value.map((_, i) => i).sort((a, b) => coll.compare(value[a], value[b]) || a - b);
  out.push({ params, value, order });
}
console.log(JSON.stringify(out, null, 1));
