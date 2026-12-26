package org.json;

import java.util.LinkedHashMap;
import java.util.Map;

public class JSONObject {
    private final Map<String, Object> values = new LinkedHashMap<>();

    public JSONObject put(String name, Object value) throws JSONException {
        values.put(name, value);
        return this;
    }

    public static String quote(String data) {
        return "\"" + data.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "\\n") + "\"";
    }

    @Override
    public String toString() {
        StringBuilder out = new StringBuilder("{");
        for (Map.Entry<String, Object> field : values.entrySet()) {
            if (out.length() > 1) out.append(',');
            Object value = field.getValue();
            out.append(quote(field.getKey())).append(':').append(value instanceof Number ? value.toString() : quote(String.valueOf(value)));
        }
        return out.append('}').toString();
    }
}
