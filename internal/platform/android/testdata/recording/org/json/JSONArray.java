package org.json;
import java.util.*;
public class JSONArray {
    private final List<Object> values = new ArrayList<>();
    public JSONArray put(Object value) { values.add(value); return this; }
    @Override public String toString() {
        StringJoiner out = new StringJoiner(",", "[", "]");
        for (Object v : values) out.add(String.valueOf(v));
        return out.toString();
    }
}
