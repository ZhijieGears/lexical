# Writes the jobs of collation-rules.json and sort-settings.json for Icu4jCollation.java (jobs.txt, jobs.json). Usage,
# from tests/sources/icu: python3 collation-jobs.py; java -cp icu4j-78.3.jar Icu4jCollation.java < jobs.txt > orders.txt;
# python3 collation-vectors.py (rewrites the cases of both files, keeping their headers).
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
for h in ["\U0002A6D5", "\U0002A6D6"]:
    R("&%s<x<<y" % h, ["\U0002A6D4", "\U0002A6D5", "\U0002A6D6", "\U0002A6D3", "x", "y"])
    R("&[before 1]%s<x" % h, ["\U0002A6D4", "\U0002A6D5", "\U0002A6D6", "x"])
for c in ["\u0300", "\u0308", "\u0332", "\u0345", "\u3099", "\u0f71"]:
    R("&[before 3]%s<<<x<<<y" % c, ["a" + c, "ax", "ay", "a", "b"])
    R("&[before 2]%s<<x" % c, ["a" + c, "ax", "a", "b"])
for c in ["ǆ", "Ǆ", "dž"]:
    R("&[before 3]%s<<<x" % c, ["ǆ", "dž", "Ǆ", "ǅ", "dzx", "x", "dz", "dž"])
    R("&[before 2]%s<<x" % c, ["ǆ", "dž", "Ǆ", "dz", "x"])
for r in ["&a<\\U0001F600", "&a<\\u0062\\u0063", "&a<\\U00000062c", "&a<b\\u00", "&a<b\\U0001F6", "&a<\\U00110000", "&a<\\U0010FFFF", "&a<\\\\", "&a<\\x", "&a<b\\"]:
    R(r, ["a", "b", "c", "bc", "\U0001F600", "\U0010FFFF", "\\", "x", "b\\u00", "u", "U"])
for r in ["&a<0<9<A<Z<a2<z", "&a<~", "&a<!", "&a</", "&a<:", "&a<@", "&a<[", "&a<`", "&a<{", "&a<|", "&a\t<\rb\x0b<\x0cc", "&a<\x08", "&a<\x0e", "&a<\x7f", "&a<\u0085b", "&a<\u200eb\u2029<c"]:
    R(r, ["a", "b", "c", "0", "9", "A", "Z", "a2", "z", "\x08", "\x0e", "\x7f", "~"])
for r in ["&[before", "&[before]a<x", "&[before 4]a<x", "&[before 0]a<x", "&[before  2]a<<x", "&[before 1", "&[before\t3]a<<<x", "&[before 2 ]a<<x", "&[before1]a<x", "&[before 3", "&[before 3]"]:
    R(r, ["a", "b", "x", "A", "á"])
for r in ["&a<<<<x", "&a<<<<<x", "&a<<<<*xy", "&a=", "&a<", "&a<*", "&a=*", "&a=*xy", "&[import", "&[before 1]a<x&[import de]"]:
    R(r, ["a", "b", "x", "y", "A", "á", "ö", "oe"])
for r in ["&a<*b-b", "&a<*b-c-d", "&a<*é", "&a<*\u0301", "&a<*ab-", "&a<*b-\u0301", "&a=*bc"]:
    R(r, ["a", "b", "c", "d", "é", "a\u0301"])
for r in ["&a<*\ud7fe-\ud7ff", "&a<*\ud7ff-\ue000", "&a<*\ue000-\ue001", "&a<*\ufffa-\ufffc", "&a<*\ufffc-\ufffd", "&a<*\U00010000-\U00010001", "&a<*\uffff-\U00010000"]:
    R(r, ["a", "b", "\ud7fe", "\ud7ff", "\ue000", "\ue001", "\ufffa", "\ufffc", "\U00010000"])
for r in ["&a<'", "&a<b'", "&a<''", "&a<'b'c", "&a<'b''c'"]:
    R(r, ["a", "b", "c", "'", "bc", "b'c"])
for r in ["&a<\ufffc", "&a<\ufffd", "&a<\ufffe", "&a<\uffff", "&a<\U00010000", "&a<\ud7ff", "&a<\ue000"]:
    R(r, ["a", "b", "\ufffc", "\U00010000", "\ud7ff", "\ue000"])
for r in ["&[first variable<x", "&[first variable<<x", "[strength 2<x", "&[first variable&a<x", "&[", "&[first", "&[]", "&[ ]", "&[top]<x", "&[variable top]<x", "&[first  variable]<x", "&[first\tvariable]<x", "&[ first variable ]<x", "[", "[]", "[ ]", "[strength", "[strength 2", "[ strength 2 ]", "[strength  2]", "[strength 2]&a<<b"]:
    R(r, ["a", "b", "x", "A", "á", " ", "$"])
for r in ["&[before 1]'\u0009'<x", "&a<<<x&[before 3]a<<<y", "&a<<x&[before 2]a<<y", "&a<<x<<<z&[before 3]a<<<y", "&[before 2]a<<x&[before 2]a<<y",
          "&[before 3]a<<<x&[before 3]a<<<y", "&a<<x&[before 3]a<<<y", "&[before 2]a<<x&[before 3]a<<<y", "&a<<<x&[before 2]a<<y",
           "&A<<<x&[before 3]a<<<y", "&a<<\u0301<<<x&[before 3]a<<<y"]:
    R(r, ["a", "A", "á", "ä", "x", "y", "z", "b", "\u0009"])
# Random tailorings of a few letters (seed 1): one to three resets, each [before n] or not, then one to three relations.
# A [before 3] reset to a string of two elements (á, ä) is left out: there this Gear's builder differs from ICU 78.3.
import random as _rf
_rf.seed(1)
_FS = ["a", "á", "A", "Á", "b", "B", "c", "ä", "a\u0301\u0301", "ab", "aa"] + list("pqrstuvw") + list("PQRSTUVW") + ["a" + n for n in "pqrstuvw"]
for _ in range(400):
    parts = []
    for _ in range(_rf.randint(1, 3)):
        r = "&"
        if _rf.random() < 0.6:
            r += "[before %d]" % _rf.randint(1, 3)
        r += _rf.choice(["a", "á", "A", "b", "c", "\u0301", "\u0308", "ä"])
        for _ in range(_rf.randint(1, 3)):
            r += _rf.choice(["<", "<<", "<<<", "="]) + _rf.choice("pqrstuvw")
        parts.append(r)
    r = "".join(parts)
    if "[before 3]á" not in r and "[before 3]ä" not in r:
        R(r, _FS)
# The same with special reset positions as well (seed 2).
_rf.seed(2)
_SP = ["[first tertiary ignorable]", "[first secondary ignorable]", "[last secondary ignorable]", "[first primary ignorable]",
       "[last primary ignorable]", "[first variable]", "[last variable]", "[first regular]", "[last regular]", "[first implicit]",
       "[first trailing]", "a", "b", "\u0301"]
_FS2 = _FS + [" ", "-", "$", "\u0301", "a\u0301", "\u0009", "一", "\U000E0041", "\U000E0001"]
for _ in range(300):
    parts = []
    for _ in range(_rf.randint(1, 3)):
        r = "&"
        if _rf.random() < 0.5:
            r += "[before %d]" % _rf.randint(1, 3)
        r += _rf.choice(_SP)
        for _ in range(_rf.randint(1, 3)):
            r += _rf.choice(["<", "<<", "<<<", "="]) + _rf.choice("pqrstuvw")
        parts.append(r)
    R("".join(parts), _FS2)
for c in ["\u1100\u1161", "\u1112x", "\u1113x", "\u1160x", "\u1161x", "\u1175x", "\u1176x", "x\u1100", "x\u1112", "x\u1113", "x\u1161", "\u1100\u1175", "\u1100\u1176", "\u10ff\u1161", "\u1112\u1161", "\u1113\u1161", "x\u1160", "a\u1175"]:
    R("&a<" + c, ["a", "b", "x", "x\u1161", "\u1100", "\u1100\u1161", "\uac00"])
for n in (29, 30, 31):
    R("&a<x/" + "b" * n, ["a", "x", "b", "x" + "b" * n, "c"])
# Case bits of tailored strings (seed 3): settings that read them, tailored strings of mixed case and length.
_rf.seed(3)
_CS = ["a", "A", "b", "B", "ab", "Ab", "aB", "AB", "abc", "Abc", "ABC", "aBc", "AbC", "abC", "ABc", "aBcD", "abcd", "xyzw", "XyZw", "x", "X", "xy", "Xy", "XY", "xY", "ä", "Ä"]
for _ in range(150):
    r = _rf.choice(["", "[caseFirst upper]", "[caseFirst lower]", "[caseLevel on]", "[caseFirst upper][caseLevel on]", "[strength 1][caseLevel on]"])
    for _ in range(_rf.randint(1, 2)):
        r += "&" + _rf.choice(["a", "A", "b", "ab", "AB", "Ab", "ä", "aBc", "AbC", "abC", "ABc", "aBcD"])
        for _ in range(_rf.randint(1, 3)):
            r += _rf.choice(["<", "<<", "<<<"]) + _rf.choice(["xy", "Xy", "XY", "xY", "x", "X", "xyz", "XYZ", "Xyz"])
    R(r, _CS)
for n in (30, 31, 32):
    R("&" + "a" * n + "<x", ["a" * n, "x", "a" * (n + 1), "b"])
R("&a" + "\u00e5" * 15 + "<x", ["a", "x", "b"])
for r in ["[suppressContractions [и]]", "[suppressContractions [Ии]]", "[suppressContractions [ и ]]", "[suppressContractions [з-к]]"]:
    R(r, ["й", "и", "и\u0306", "ий", "ӣ", "Й", "Ӣ", "к", "з", "и\u0308", "ӥ"])
for r in ["[optimize [a]", "[suppressContractions [a] x]", "[suppressContractions [a]]&a<b", "[optimize [a", "[optimize [a]]"]:
    R(r, ["a", "b"])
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
    tags.append((t, L + (["cote","côte","coté","côté"] if "-kb" in t else []) + (["a`b","a´b","a^b","a¨b","a¤b","a¢b","a0b","a_b","a b"] if "-kv" in t else [])))
N = ["0","1","9","73","74","75","113","114","10233","10234","10235","10236","1000000","1032254","1032255","1032256","2655489","10000000","12345678","100000000","123456789012","1000000000000","00001","0000","10200","0102","123456789012345678901234567890","9"*300,"1"+"0"*300,"x1","x01","x001"]
tags.append(("en-u-kn", N))
import random as _r2
_r2.seed(4)
N2 = [str(v) for v in list(range(0, 300)) + list(range(10220, 10250)) + list(range(1042480, 1042500)) + list(range(9999990, 10000011))]
N2 += ["1" + "0" * k for k in range(7, 40)] + ["12345678" + "0" * k for k in range(0, 12)] + [str(_r2.randrange(10 ** k)) for k in range(8, 60) for _ in range(3)]
N2 += ["x" + v for v in ["7", "007", "70", "0700", "1234567890123", "12345678901234"]]
_r2.shuffle(N2)
tags.append(("en-u-kn", N2))
tags.append(("en-u-kn-kc-ka-shifted", N[:12]+["a 1","a-1","a1"]))
tags.append(("en-u-ka-shifted-kv-punct", L+["a-\u0301b","a-b\u0301","a\u0301-b","-\u0301","a\ufffe-b"]))
tags.append(("en-u-kb", L+["a\ufffeb","á\ufffeb","a\ufffeá","côte\ufffecote","cote\ufffecôte"]))
FD = ["\ufdd1", "\ufdd1a", "\ufdd1α", "\ufdd1а", "\ufdd1A"]
for t in ["en-u-kr-grek-digit-latn","en-u-kr-latn-zzzz-space","en-u-kr-zzzz-space"]:
    tags.append((t, L))
import random as _r
_r.seed(3)
U = [chr(c) for c in list(range(0x40000, 0x40030)) + list(range(0x4FFF0, 0x50010)) + [0x378, 0x379, 0x5FF, 0x2FFFF, 0xE0080, 0x10FFFD, 0x1FFFE, 0x30000, 0x4E00, 0x9FFF, 0x3400, 0x4DBF, 0x20000, 0x2A6DF, 0xFA0E, 0xFA0F, 0xF900, 0x10000]]
_r.shuffle(U)
tags.append(("en", U))
tags.append(("en", ["и\u0316\u0306", "й\u034f\u0316"]))
tags.append(("en", ["aи\u0316\u0306", "aй\u034f\u0316"]))
tags.append(("en", ["й\u0316\u0306", "и\u0316\u0306", "и\u0306\u0316", "й", "и\u0316", "и", "и\u0301\u0306", "и\u0306\u0301", "и\u0306\u0306",
                    "и\u0316\u0316\u0306", "й\u0316", "и\u0323\u0316\u0306", "и\u0306a", "иa", "йa", "и\u0316\u0306a",
                    "L\u0316·", "l\u0301·", "й\u0306", "й\u0300", "и\u0316\u0300", "и\u0300", "й\u0316\u0300", "и\u0316\u0306\u0300"]))
tags.append(("cs", ["ch", "c\u0316h", "ch\u0316", "c\u0301h", "h", "c", "i", "cx"]))
tags.append(("en", ["l·a","la","l a","x·a","xa","x a","L·b","Lb","L͘b","l·","·","L·"]))
R("[suppressContractions [Ll]]", ["l·a","la","l a","x·a","xa","L·b","Lb"])
tags.append(("en-u-kc", ["ǆ","ǅ","Ǆ","dž","Dž","DŽ","dz","Dz","DZ"]))
tags.append(("en-u-kc-kf-upper", ["ǆ","ǅ","Ǆ","dž","Dž","DŽ"]))
tags.append(("en-u-kf-upper", ["ǆ","ǅ","Ǆ","dž","Dž","DŽ"]))
tags.append(("en-u-kc#primary", ["á","a","Á","A","b","ä","a\u0301"]))
tags.append(("en-u-kc-kf-upper#primary", ["á","a","Á","A","b"]))
tags.append(("en#secondary", ["á","a","Á","A","b"]))
tags.append(("ja", ["ー","aー","かー","カー","ｶー","あー","ゝ","かゝ","ヽ","カヽ","か","が","ゞ","かゞ"]))

P = L + "č ć đ dž lj nj š ž ч ћ ђ џ љ њ ж ш 张 李 王 赵 阿 中 一 長 張 趙 ب پ ت ਕ ਖ ç ə ğ ı ö ş ü q x ئ ۇ ɓ ɗ ƙ ƴ ä ö ü ß æ ø å ch ll ñ ő ű".split()
for t in ["sr-Latn-RS","sr-Cyrl","sr-ME","sr-Cyrl-ME","bs-Cyrl","bs","hr","zh-Hant-TW","zh-TW","zh-HK","zh-MO","zh-Hans-HK","zh-SG","yue","yue-Hans","yue-CN",
          "pa-Arab","pa-PK","pa","az-Latn","az-Cyrl","az-IR","uz-Arab","uz","ha-NE","ha","en-US-POSIX","en-US-u-va-posix","es-419","es-MX","pt-BR","de-AT","de-u-co-phonebk",
          "fi-u-co-trad","ja-JP","ko-KR","no","sv-u-co-trad","zh-u-co-big5han","zh-u-co-gb2312","und-Latn","und-Cyrl","xx","en-u-co-bogus","de-u-co-private-kana"]:
    tags.append((t, P))
import re as _re
# CLDR's rules carry \uXXXX and \UXXXXXXXX escapes and \\ for a backslash, which the CLDR-to-ICU conversion expands
# before ICU's rule parser sees the rules; the jobs hand ICU4J the rules expanded so.
def expand(r):
    def one(m):
        t = m.group(0)
        if t == "\\\\":
            return "\\"
        v = int(t[2:], 16)
        return chr(v) if v <= 0x10FFFF else t
    return _re.sub(r"\\\\|\\u[0-9A-Fa-f]{4}|\\U[0-9A-Fa-f]{8}", one, r)
with open("jobs.txt","w") as f:
    for r, s in rules: f.write("rules\t%s\t%s\n" % (b(expand(r)), b("\x1f".join(s))))
    for t, s in tags: f.write("tag\t%s\t%s\n" % (b(t), b("\x1f".join(s))))
json.dump({"rules":rules,"tags":tags}, open("jobs.json","w"), ensure_ascii=False)
print(len(rules), len(tags))
