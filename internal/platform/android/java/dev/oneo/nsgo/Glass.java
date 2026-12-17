package dev.oneo.nsgo;

import android.graphics.RenderEffect;
import android.graphics.RuntimeShader;
import android.view.View;

/** Android 13 glass. The UI thread snapshots this shader's uniforms into a new effect for each pane. */
final class Glass {
    private Glass() {}

    private static final RuntimeShader shader = new RuntimeShader("""
            uniform shader source;
            uniform float2 size;
            uniform float4 corners;
            uniform float unit;
            uniform float tint;
            uniform float3 touch;

            half4 main(float2 p) {
                float2 halfSize = size * 0.5;
                float2 q = p - halfSize;
                float radius = q.y < 0.0 ? (q.x < 0.0 ? corners.x : corners.y) : (q.x < 0.0 ? corners.w : corners.z);
                float2 box = abs(q) - halfSize + radius;
                float2 arc = max(box, 0.0);
                float distance = radius - length(arc) - min(max(box.x, box.y), 0.0);
                float2 normal = sign(q) * (length(arc) > 0.001 ? arc / max(length(arc), 0.001) :
                        (box.x > box.y ? float2(1.0, 0.0) : float2(0.0, 1.0)));
                float edge = 1.0 - smoothstep(0.0, min(12.0 * unit, min(halfSize.x, halfSize.y)), distance);
                float2 sampleAt = p - normal * edge * unit * (4.0 + 2.0 * touch.z);
                half4 base = source.eval(clamp(sampleAt, float2(0.5), size - 0.5));
                float rim = 1.0 - smoothstep(0.0, unit * 1.4, distance);
                float light = 0.45 - dot(normal, float2(0.16, 0.26));
                float glow = 1.0 - smoothstep(0.0, unit * 100.0, length(p - touch.xy));
                float amount = tint + light * (0.10 * edge + 0.66 * rim) + touch.z * (0.07 + 0.18 * glow);
                return mix(base, half4(1.0), half(clamp(amount, 0.0, 1.0)));
            }
            """);

    static RenderEffect effect(View child, Box box, BackdropMath.Spec spec) {
        int w = child.getWidth(), h = child.getHeight();
        shader.setFloatUniform("size", w, h);
        shader.setFloatUniform("corners", box == null ? new float[4] : box.glassCorners(w, h));
        shader.setFloatUniform("unit", spec.density);
        shader.setFloatUniform("tint", spec.glass == 1 ? 0.19f : 0.045f);
        shader.setFloatUniform("touch", spec.pressX, spec.pressY, spec.press);
        return RenderEffect.createRuntimeShaderEffect(shader, "source");
    }
}
