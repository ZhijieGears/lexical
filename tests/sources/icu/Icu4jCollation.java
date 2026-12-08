// Orders lists with ICU4J 78.3: a job is a locale tag (Collator.getInstance, which honours every -u- collation key) or
// a rule string (RuleBasedCollator over the root); a tag may end in #primary or #secondary for that strength. Reads one job per line, base64 fields separated by tabs: kind
// ("tag" or "rules"), the tag or rules, the strings separated by U+001F; writes per line the order (ties by input
// index) or "error <message>". Usage: java -cp icu4j-78.3.jar Icu4jCollation.java < jobs.txt > orders.txt
import com.ibm.icu.text.Collator;
import com.ibm.icu.text.RuleBasedCollator;
import com.ibm.icu.util.ULocale;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Base64;
import java.util.List;

public class Icu4jCollation {
    static String dec(String s) {
        return new String(Base64.getDecoder().decode(s), StandardCharsets.UTF_8);
    }

    public static void main(String[] args) throws Exception {
        BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        StringBuilder out = new StringBuilder();
        for (String line; (line = in.readLine()) != null; ) {
            String[] f = line.split("\t", -1);
            String spec = dec(f[1]);
            String joined = dec(f[2]);
            String[] strs = joined.isEmpty() ? new String[0] : joined.split("\u001f", -1);
            Collator c;
            try {
                if (f[0].equals("tag")) {
                    String[] ts = spec.split("#", -1);
                    c = Collator.getInstance(new ULocale(ts[0]));
                    if (ts.length > 1) c.setStrength(ts[1].equals("primary") ? Collator.PRIMARY : Collator.SECONDARY);
                } else {
                    c = new RuleBasedCollator(spec);
                }
            } catch (Exception e) {
                out.append("error ").append(e.getClass().getSimpleName()).append(": ").append(String.valueOf(e.getMessage()).replace('\n', ' ')).append('\n');
                continue;
            }
            List<Integer> order = new ArrayList<>();
            for (int i = 0; i < strs.length; i++) order.add(i);
            final Collator cc = c;
            order.sort((a, b) -> {
                int r = cc.compare(strs[a], strs[b]);
                return r != 0 ? r : Integer.compare(a, b);
            });
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < order.size(); i++) {
                if (i > 0) sb.append(',');
                sb.append(order.get(i));
            }
            out.append(sb).append('\n');
        }
        System.out.print(out);
    }
}
