package android.graphics;

import java.util.HashMap;

/** Check that each pane binds every declared input before snapshotting the effect. */
public class RuntimeShader {
    private final String source;
    private final HashMap<String, float[]> uniforms = new HashMap<>();

    public RuntimeShader(String source) { this.source = source; }

    public void setFloatUniform(String key, float... values) {
        String type = "float" + (values.length > 1 ? values.length : "");
        if (!source.contains("uniform " + type + " " + key + ";")) throw new AssertionError("unexpected uniform " + key);
        uniforms.put(key, values);
    }

    void check(String input) {
        if (!source.contains("uniform shader " + input + ";") || uniforms.size() != 5) throw new AssertionError("missing shader input");
        uniforms.clear();
    }
}
