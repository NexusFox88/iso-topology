package io.github.nexusfox88.isotopology;

import com.google.gson.JsonParser;
import java.util.regex.Pattern;

/** Return offsets in the actual editor text, including escapes in a project envelope. */
final class SourcePosition {
    private static final Pattern LINE = Pattern.compile("(?i)\\bline (\\d{1,8})");
    private static final Pattern SOURCE = Pattern.compile("\"source\"\\s*:\\s*\"");
    private static final Pattern PART = Pattern.compile("\\bparts\\[(\\d{1,6})]");
    private static final Pattern ITEM = Pattern.compile("(?m)^\\s*-\\s+id:");
    static int offset(String text, boolean project, String problem) {
        String source = text;
        int start = 0;
        if (project) {
            try {
                var field = SOURCE.matcher(text);
                if (!field.find()) return 0;
                start = field.end();
                source = JsonParser.parseString(text).getAsJsonObject().get("source").getAsString();
            } catch (RuntimeException malformed) {
                start = 0;
                project = false;
            }
        }
        int offset = 0;
        var match = LINE.matcher(problem);
        var part = PART.matcher(problem);
        if (match.find()) {
            int line = Integer.parseInt(match.group(1));
            for (int i = 1; i < line; i++) {
                int next = source.indexOf('\n', offset);
                if (next < 0) break;
                offset = next + 1;
            }
        } else if (part.find()) {
            var item = ITEM.matcher(source);
            int index = Integer.parseInt(part.group(1));
            for (int i = 0; i <= index && item.find(); i++) offset = item.start();
        }
        if (!project) return offset;
        int raw = start;
        for (int i = 0; i < offset && raw < text.length(); i++) {
            if (text.charAt(raw++) == '\\' && raw < text.length())
                raw += text.charAt(raw) == 'u' ? 5 : 1;
        }
        return Math.min(raw, text.length());
    }
}
