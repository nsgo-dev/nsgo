package dev.oneo.nsgo;

import android.content.Context;
import android.os.Build;
import java.io.DataOutputStream;
import java.io.IOException;

/** The system's dynamic colors, Material You's, which end the environment (core.Env.DynamicColors). */
final class DynamicColors {
    private DynamicColors() {}

    /** Material 3's roles in core.ColorScheme's order, in light and in dark (Android 14 and later). */
    private static final int[] LIGHT = {
            android.R.color.system_primary_light, android.R.color.system_on_primary_light,
            android.R.color.system_primary_container_light, android.R.color.system_on_primary_container_light,
            android.R.color.system_secondary_light, android.R.color.system_on_secondary_light,
            android.R.color.system_secondary_container_light, android.R.color.system_on_secondary_container_light,
            android.R.color.system_tertiary_light, android.R.color.system_on_tertiary_light,
            android.R.color.system_tertiary_container_light, android.R.color.system_on_tertiary_container_light,
            android.R.color.system_surface_light, android.R.color.system_on_surface_light,
            android.R.color.system_surface_variant_light, android.R.color.system_on_surface_variant_light,
            android.R.color.system_surface_dim_light, android.R.color.system_surface_bright_light,
            android.R.color.system_surface_container_lowest_light, android.R.color.system_surface_container_low_light,
            android.R.color.system_surface_container_light, android.R.color.system_surface_container_high_light,
            android.R.color.system_surface_container_highest_light, android.R.color.system_outline_light,
            android.R.color.system_outline_variant_light
    };
    private static final int[] DARK = {
            android.R.color.system_primary_dark, android.R.color.system_on_primary_dark,
            android.R.color.system_primary_container_dark, android.R.color.system_on_primary_container_dark,
            android.R.color.system_secondary_dark, android.R.color.system_on_secondary_dark,
            android.R.color.system_secondary_container_dark, android.R.color.system_on_secondary_container_dark,
            android.R.color.system_tertiary_dark, android.R.color.system_on_tertiary_dark,
            android.R.color.system_tertiary_container_dark, android.R.color.system_on_tertiary_container_dark,
            android.R.color.system_surface_dark, android.R.color.system_on_surface_dark,
            android.R.color.system_surface_variant_dark, android.R.color.system_on_surface_variant_dark,
            android.R.color.system_surface_dim_dark, android.R.color.system_surface_bright_dark,
            android.R.color.system_surface_container_lowest_dark, android.R.color.system_surface_container_low_dark,
            android.R.color.system_surface_container_dark, android.R.color.system_surface_container_high_dark,
            android.R.color.system_surface_container_highest_dark, android.R.color.system_outline_dark,
            android.R.color.system_outline_variant_dark
    };

    /** The five tonal palettes, accent1 to 3 and neutral1 and 2, each from shade 0 to 1000 (Android 12 and later). */
    private static final int[] PALETTES = {
            android.R.color.system_accent1_0, android.R.color.system_accent1_10, android.R.color.system_accent1_50, android.R.color.system_accent1_100, android.R.color.system_accent1_200, android.R.color.system_accent1_300, android.R.color.system_accent1_400,
            android.R.color.system_accent1_500, android.R.color.system_accent1_600, android.R.color.system_accent1_700, android.R.color.system_accent1_800, android.R.color.system_accent1_900, android.R.color.system_accent1_1000,
            android.R.color.system_accent2_0, android.R.color.system_accent2_10, android.R.color.system_accent2_50, android.R.color.system_accent2_100, android.R.color.system_accent2_200, android.R.color.system_accent2_300, android.R.color.system_accent2_400,
            android.R.color.system_accent2_500, android.R.color.system_accent2_600, android.R.color.system_accent2_700, android.R.color.system_accent2_800, android.R.color.system_accent2_900, android.R.color.system_accent2_1000,
            android.R.color.system_accent3_0, android.R.color.system_accent3_10, android.R.color.system_accent3_50, android.R.color.system_accent3_100, android.R.color.system_accent3_200, android.R.color.system_accent3_300, android.R.color.system_accent3_400,
            android.R.color.system_accent3_500, android.R.color.system_accent3_600, android.R.color.system_accent3_700, android.R.color.system_accent3_800, android.R.color.system_accent3_900, android.R.color.system_accent3_1000,
            android.R.color.system_neutral1_0, android.R.color.system_neutral1_10, android.R.color.system_neutral1_50, android.R.color.system_neutral1_100, android.R.color.system_neutral1_200, android.R.color.system_neutral1_300, android.R.color.system_neutral1_400,
            android.R.color.system_neutral1_500, android.R.color.system_neutral1_600, android.R.color.system_neutral1_700, android.R.color.system_neutral1_800, android.R.color.system_neutral1_900, android.R.color.system_neutral1_1000,
            android.R.color.system_neutral2_0, android.R.color.system_neutral2_10, android.R.color.system_neutral2_50, android.R.color.system_neutral2_100, android.R.color.system_neutral2_200, android.R.color.system_neutral2_300, android.R.color.system_neutral2_400,
            android.R.color.system_neutral2_500, android.R.color.system_neutral2_600, android.R.color.system_neutral2_700, android.R.color.system_neutral2_800, android.R.color.system_neutral2_900, android.R.color.system_neutral2_1000
    };

    /** Writes the device's dynamic colors: the roles where the system names them, else the palettes Go takes them from, else none. */
    static void write(Context context, DataOutputStream d) throws IOException {
        if (Build.VERSION.SDK_INT >= 34) {
            d.writeByte(Protocol.DYNAMIC_COLORS_ROLES);
            for (int id : LIGHT) d.writeInt(context.getColor(id));
            for (int id : DARK) d.writeInt(context.getColor(id));
        } else if (Build.VERSION.SDK_INT >= 31) {
            d.writeByte(Protocol.DYNAMIC_COLORS_PALETTES);
            for (int id : PALETTES) d.writeInt(context.getColor(id));
        } else {
            d.writeByte(Protocol.DYNAMIC_COLORS_NONE);
        }
    }
}
