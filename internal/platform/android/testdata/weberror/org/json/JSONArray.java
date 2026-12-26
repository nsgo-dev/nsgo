package org.json;

/** An array of one plain string, which is all WebNode parses. */
public class JSONArray {
    private final String text;

    public JSONArray(String json) throws JSONException {
        text = json;
    }

    public String getString(int index) throws JSONException {
        return text.substring(2, text.length() - 2);
    }
}
