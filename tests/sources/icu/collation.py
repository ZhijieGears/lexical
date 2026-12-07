# Writes the jobs of collation-rules.json and sort-settings.json for Icu4jCollation.java, then those vectors from its
# output. Usage, from tests/sources/icu: python3 collation.py jobs; java -cp icu4j-78.3.jar Icu4jCollation.java
# < jobs.txt > orders.txt; python3 collation.py vectors (writes the cases of both files, keeping their headers).
import base64, json, sys
def b(s): return base64.b64encode(s.encode()).decode()
G = ["a","b","c","x","y","z","A","X","á","à","â","ä","ã","á","-","'","\\"," ","$","€","%","1","2","10","α","β","а","б","一","丁","七","万","丈","𠀀","́","ー","かー","カ","ｶ","￾","￿","\u0000"]
rules = []
def R(r, extra=()):
    rules.append((r, list(dict.fromkeys(list(extra)+G))))
R("@", ["cote","côte","coté","côté"])
R("[backwards 2]", ["cote","côte","coté","côté"])
R("!&a<b")
R("&a<''", ["'a","a'"])
R("&a<'-'<'x''y'", ["x'y","xy"])
R("&a<\\-<\\'")
R("&b<'a")
R("&a<b\\")
R("[import xx]")
R("[import xx-u-co-phonebk]")
R("[import de-u-co-bogus]")
R("[import sr-Latn]", ["č","ć","c","d"])
R("[import de-u-co-phonebk]", ["ö","oe","oz","Öl","Oel"])
R("[import und-u-co-emoji]", ["😀","😃","☦"])
R("[suppressContractions [a-c]]&a<b")
R("[optimize [a-c x]]&a<b")
R("&a<b[strength 2]")
R("[strength 1]&a<b", ["B","b","Á"])
R("[strength I]", ["a","A","á","á"])
R("[alternate shifted]", ["a b","ab","a-b"])
R("[alternate bogus]")
R("[maxVariable currency][alternate shifted]", ["a$b","ab","a b","a-b"])
R("[maxVariable latin]")
R("[caseFirst upper]", ["a","A","b","B"])
R("[caseFirst bogus]")
R("[caseLevel on]", ["a","A","á","Á","b"])
R("[caseLevel maybe]")
R("[numericOrdering on]", ["a10","a9","a100","a09"])
R("[hiraganaQ on]")
R("[hiraganaQ off]")
R("[normalization on]")
R("[reorder Grek Latn]")
R("[reorder others Grek]")
R("[reorder Latn Latn]")
R("[bogus]")
R("[")
R("&a<<<")
R("&")
R("<a")
specials = ["first tertiary ignorable","last tertiary ignorable","first secondary ignorable","last secondary ignorable",
 "first primary ignorable","last primary ignorable","first variable","last variable","first regular","last regular",
 "first implicit","last implicit","first trailing","last trailing","bogus position"]
for p in specials:
    R("&[%s]<x<<y<<<z" % p)
    R("&[%s]<<x<<<y" % p)
    R("&[%s]<<<x" % p)
    R("&[%s]=x" % p)
    for n, op in ((1,"<"),(2,"<<"),(3,"<<<")):
        R("&[before %d][%s]%sx" % (n, p, op))
for c in ["a","一","丁","丈","龥","𠀀","́","$","ー"]:
    for n, op in ((1,"<"),(2,"<<"),(3,"<<<")):
        R("&[before %d]%s%sx%sy" % (n, c, op, op))
    R("&%s<x<<y<<<z" % c)
    R("&%s<<x<<<y" % c)
    R("&%s<<<x" % c)
R("[reorder Brai Grek]")

R("[backwards 2]", ["a\ufffeb","a\ufffeB","á\ufffeb","a\ufffeá","ab","a"])
for p in ["first secondary ignorable","first primary ignorable","first tertiary ignorable","last secondary ignorable","last primary ignorable","first variable","last variable","first regular","last regular","first implicit","first trailing"]:
    R("&[%s]<<<x&[%s]<<<y" % (p, p))
    R("&[%s]<<x&[%s]<<y" % (p, p))
    R("&[%s]<x&[%s]<y" % (p, p))
    R("&[before 3][%s]<<<x&[%s]<<y" % (p, p))
    R("&[before 2][%s]<<x&[%s]<y" % (p, p))
R("&a<x<<y<<z<<<w&b<<v")
R("&[before 2]a<<x<<y&[before 3]a<<<z")
R("&[first primary ignorable]<<x<<y<<z")
R("&[first secondary ignorable]<<<x<<<y")
R("&a<*bcd", ["b","c","d"])
R("&a<*b-d", ["b","c","d"])
R("&a<*d-b")
R("&a<x|y", ["xy","ay"])
R("&a<x/y", ["x","xy","ay"])
R("&a=b=c", ["b","c"])
R("&a<b#comment\n<c")
R("&a < b < c  # comment")
tags = []
L = ["a","b","A","B","á","Á","ä","ö","α","β","Α","а","б","1","2","10","٢","$","€","%","-","_"," ","a b","a-b","ab","a$b","a%b","a€b","!","?","~","^","☺","一","中","あ","ア"]
for t in ["en-u-kb-true","en-u-kb","fr-CA-u-kb-false","en-u-kb-false",
          "en-u-ka-shifted-kv-space","en-u-ka-shifted-kv-punct","en-u-ka-shifted-kv-symbol","en-u-ka-shifted-kv-currency",
          "en-u-ka-noignore","th-u-ka-shifted","en-u-kr-grek-latn","en-u-kr-grek-latn-cyrl","en-u-kr-digit-latn","en-u-kr-zzzz-latn","en-u-kr-brai-grek","en-u-kr-latn-zzzz-grek","en-u-kr-zzzz-grek","en-u-kr-space-punct-symbol-currency-digit","en-u-kr-hani-kana","ru-u-kr-latn","el-u-kr-cyrl",
          "en-u-kc-true-kf-upper","en-u-kc-kf-lower","en-u-kc-false","en-u-kf-false","en-u-kf-lower"]:
    tags.append((t, L))
N = ["0","1","9","73","74","75","113","114","10233","10234","10235","10236","1000000","1032254","1032255","1032256","2655489","10000000","12345678","100000000","123456789012","1000000000000","00001","0000","10200","0102","123456789012345678901234567890","9"*300,"1"+"0"*300,"x1","x01","x001"]
tags.append(("en-u-kn", N))
tags.append(("en-u-kn-kc-ka-shifted", N[:12]+["a 1","a-1","a1"]))
tags.append(("en-u-ka-shifted-kv-punct", L+["a-\u0301b","a-b\u0301","a\u0301-b","-\u0301","a\ufffe-b"]))
tags.append(("en-u-kb", L+["a\ufffeb","á\ufffeb","a\ufffeá","côte\ufffecote","cote\ufffecôte"]))
tags.append(("ja", ["ー","aー","かー","カー","ｶー","あー","ゝ","かゝ","ヽ","カヽ","か","が","ゞ","かゞ"]))
def write_jobs():
  with open("jobs.txt","w") as f:
      for r, s in rules: f.write("rules\t%s\t%s\n" % (b(r), b("\x1f".join(s))))
      for t, s in tags: f.write("tag\t%s\t%s\n" % (b(t), b("\x1f".join(s))))

def write_vectors():
    orders = open("orders.txt").read().split("\n")[:-1]
    assert len(orders) == len(rules) + len(tags)
    rc = [{"rules": r, "value": s, "error": o[6:]} if o.startswith("error") else {"rules": r, "value": s, "order": [int(x) for x in o.split(",")]}
          for (r, s), o in zip(rules, orders[:len(rules)])]
    tc = [{"params": {"language": t}, "value": s, "order": [int(x) for x in o.split(",")]}
          for (t, s), o in zip(tags, orders[len(rules):]) if not o.startswith("error")]
    for name, cases in (("collation-rules.json", rc), ("sort-settings.json", tc)):
        d = json.load(open(name))
        d["cases"] = cases
        open(name, "w").write(json.dumps(d, indent=1, ensure_ascii=False) + "\n")

write_jobs() if sys.argv[1] == "jobs" else write_vectors()
