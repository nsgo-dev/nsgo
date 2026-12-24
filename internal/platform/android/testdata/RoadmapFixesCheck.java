package dev.oneo.nsgo;

import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.Arrays;
import java.util.Locale;

/**
 * Pure-JVM verification for the Android 0.10.0 roadmap fixes:
 * NumericChars, ModalBackPreview, NavDepth, HeaderLayout scroll background,
 * and FontFallback variable-weight fvar parsing / variation merging.
 */
public final class RoadmapFixesCheck {
    private static void check(boolean ok, String why) {
        if (!ok) throw new AssertionError(why);
    }

    private static void near(float got, float want, String why) {
        if (Math.abs(got - want) > 1e-4f) {
            throw new AssertionError(why + ": got " + got + ", want " + want);
        }
    }

    public static void main(String[] args) throws IOException {
        checkNumericChars();
        checkModalBackPreview();
        checkNavDepth();
        checkHeaderBackgroundOnScroll();
        checkVariableFonts();
    }

    private static String applyDrops(String src, String dest, int dstart, int dend, boolean sign, boolean decimal, String points) {
        boolean[] drop = NumericChars.drops(src, 0, src.length(), dest, dstart, dend, sign, decimal, points);
        if (drop == null) return src;
        StringBuilder sb = new StringBuilder();
        for (int i = 0; i < src.length(); i++) {
            if (!drop[i]) sb.append(src.charAt(i));
        }
        return sb.toString();
    }

    private static void checkNumericChars() {
        // Locale decimal separator detection.
        String ptPoints = NumericChars.decimalPoints(new Locale("pt", "BR"));
        String usPoints = NumericChars.decimalPoints(Locale.US);
        String dePoints = NumericChars.decimalPoints(Locale.GERMANY);
        check(".,".equals(ptPoints), "pt-BR points: " + ptPoints);
        check(".".equals(usPoints), "en-US points: " + usPoints);
        check(".,".equals(dePoints), "de-DE points: " + dePoints);

        // Accepted character sets.
        String ptDecimal = new String(NumericChars.accepted(false, true, ptPoints));
        check(ptDecimal.contains(",") && ptDecimal.contains(".") && !ptDecimal.contains("-"),
                "pt-BR unsigned decimal accepted: " + ptDecimal);
        String usSigned = new String(NumericChars.accepted(true, true, usPoints));
        check(usSigned.contains("-") && usSigned.contains(".") && !usSigned.contains(","),
                "en-US signed decimal accepted: " + usSigned);
        String intOnly = new String(NumericChars.accepted(false, false, ptPoints));
        check(!intOnly.contains(",") && !intOnly.contains(".") && !intOnly.contains("-"),
                "unsigned integer accepted: " + intOnly);

        // Filtering rules: keeps locale comma, blocks duplicate decimal, blocks mid-string sign.
        check(",".equals(applyDrops(",", "12", 2, 2, false, true, ptPoints)),
                "first comma allowed");
        check("".equals(applyDrops(",", "12,3", 4, 4, false, true, ptPoints)),
                "second comma rejected");
        check("".equals(applyDrops(".", "12,3", 4, 4, false, true, ptPoints)),
                "dot after comma rejected");
        check(",".equals(applyDrops(",", "12,3", 2, 3, false, true, ptPoints)),
                "replacing existing comma allowed");
        check("-".equals(applyDrops("-", "12", 0, 0, true, false, usPoints)),
                "leading sign allowed");
        check("".equals(applyDrops("-", "12", 1, 1, true, false, usPoints)),
                "mid-string sign rejected");
        check("".equals(applyDrops("-", "-12", 0, 0, true, false, usPoints)),
                "duplicate leading sign rejected");
        check("".equals(applyDrops("1", "-12", 0, 0, true, false, usPoints)),
                "inserting before existing sign rejected");
        check("-125.6".equals(applyDrops("-12,5.6-", "", 0, 0, true, true, ptPoints)),
                "pasted string keeps single leading sign and one decimal");
    }

    private static void checkModalBackPreview() {
        ModalBackPreview p = new ModalBackPreview();
        check(p.atRest(), "starts at rest");
        near(p.eased(), 0f, "rest eased");

        p.follow(0.25f);
        near(p.eased(), 0.5f, "sqrt(0.25) = 0.5");
        near(p.translationY(2f, false), ModalBackPreview.TRAVEL_DP * 2f * 0.5f, "sheet shift at 0.25");
        near(p.scale(false), 1f - ModalBackPreview.SHRINK * 0.5f, "sheet scale at 0.25");
        near(p.alpha(), 1f - ModalBackPreview.DIM * 0.5f, "sheet alpha at 0.25");

        // Clamping and NaN handling.
        p.follow(2.5f);
        near(p.eased(), 1f, "clamped high");
        p.follow(Float.NaN);
        near(p.eased(), 0f, "NaN -> 0");

        // Fade variant uses FADE_TRAVEL and no scale.
        p.follow(1f);
        near(p.translationY(1f, true), ModalBackPreview.TRAVEL_DP * ModalBackPreview.FADE_TRAVEL, "fade shift");
        near(p.scale(true), 1f, "fade scale stays 1");
        near(p.alpha(), 1f - ModalBackPreview.DIM, "fade alpha");

        p.setEased(0.3f);
        near(p.eased(), 0.3f, "setEased");
        p.reset();
        check(p.atRest(), "reset returns to rest");

        // Panel selection: full-bounds backdrop stays put when sheet card sits beside it.
        check(Arrays.equals(ModalBackPreview.panels(new boolean[]{true, false}), new boolean[]{false, true}),
                "backdrop + card moves card only");
        check(Arrays.equals(ModalBackPreview.panels(new boolean[]{true}), new boolean[]{false}),
                "lone full-bounds child does not move");
        check(Arrays.equals(ModalBackPreview.panels(new boolean[]{false}), new boolean[]{true}),
                "single card moves card");
    }

    private static void checkNavDepth() {
        near(NavDepth.amount(0f, 400f), 0f, "settled at 0");
        near(NavDepth.amount(400f, 400f), 0f, "off-screen at width");
        near(NavDepth.amount(200f, 400f), 0.5f, "halfway LTR");
        near(NavDepth.amount(-100f, 400f), 0.75f, "quarter off RTL");
        near(NavDepth.amount(Float.NaN, 400f), 0f, "NaN safe");
        near(NavDepth.amount(100f, 0f), 0f, "zero width safe");

        check(NavDepth.scrimAlphaByte(0f) == 0, "scrim 0");
        check(NavDepth.scrimAlphaByte(1f) == Math.round(255f * NavDepth.SCRIM_ALPHA), "scrim full");
        check(NavDepth.edgeAlphaByte(0f) == 0, "edge 0");
        check(NavDepth.edgeAlphaByte(1f) == 255, "edge full");
    }

    private static void checkHeaderBackgroundOnScroll() {
        check(!HeaderLayout.isScrolled(0f), "0 not scrolled");
        check(!HeaderLayout.isScrolled(-10f), "negative not scrolled");
        check(!HeaderLayout.isScrolled(Float.NaN), "NaN not scrolled");
        check(HeaderLayout.isScrolled(0.5f), "0.5 scrolled");

        // Transparent + backgroundOnScroll: clear at top, theme/custom when scrolled.
        check(HeaderLayout.backgroundColor(0, true, true, false, 0xffffffff) == 0,
                "onScroll unscrolled default clear");
        check(HeaderLayout.backgroundColor(0, true, true, true, 0xffffffff) == 0xffffffff,
                "onScroll scrolled default theme");
        check(HeaderLayout.backgroundColor(0xff112233, true, true, false, 0xffffffff) == 0,
                "onScroll unscrolled custom clear");
        check(HeaderLayout.backgroundColor(0xff112233, true, true, true, 0xffffffff) == 0xff112233,
                "onScroll scrolled custom color");
        // Without backgroundOnScroll, transparent stays clear even when scrolled.
        check(HeaderLayout.backgroundColor(0, true, false, true, 0xffffffff) == 0,
                "plain transparent stays clear when scrolled");
    }

    private static void checkVariableFonts() throws IOException {
        byte[] vf = buildFvarSfnt(200, 400, 800);
        int[] range = FontFallback.readWeightRange(vf, 0);
        check(range != null && range[0] == 200 && range[1] == 800,
                "fvar range = " + Arrays.toString(range));

        // Clamped out-of-range axis.
        byte[] wide = buildFvarSfnt(-50, 400, 1500);
        int[] wideRange = FontFallback.readWeightRange(wide, 0);
        check(wideRange != null && wideRange[0] == 1 && wideRange[1] == 1000,
                "clamped fvar range = " + Arrays.toString(wideRange));

        // Static font (min == max) returns null.
        byte[] flat = buildFvarSfnt(400, 400, 400);
        check(FontFallback.readWeightRange(flat, 0) == null, "flat fvar -> null");

        // Variation string merging preserves existing wght and appends when missing.
        check("'wght' 650".equals(FontFallback.mergeWeightVariation(null, 650)), "null merge");
        check("'wght' 1000".equals(FontFallback.mergeWeightVariation("", 1200)), "empty merge clamps");
        check("'wdth' 85, 'wght' 500".equals(FontFallback.mergeWeightVariation("'wdth' 85", 500)), "append merge");
        check("'wght' 300, 'wdth' 85".equals(FontFallback.mergeWeightVariation("'wght' 300, 'wdth' 85", 700)),
                "existing wght kept");
        check(FontFallback.hasAxis("\"wght\" 400", "wght"), "double-quoted wght detected");
        check(!FontFallback.hasAxis("'wdth' 100", "wght"), "absent wght not detected");
    }

    private static byte[] buildFvarSfnt(int minW, int defW, int maxW) throws IOException {
        ByteArrayOutputStream fvar = new ByteArrayOutputStream();
        DataOutputStream fd = new DataOutputStream(fvar);
        fd.writeShort(1);  // majorVersion
        fd.writeShort(0);  // minorVersion
        fd.writeShort(16); // axesArrayOffset
        fd.writeShort(2);  // reserved
        fd.writeShort(1);  // axisCount
        fd.writeShort(20); // axisSize
        fd.writeShort(0);  // instanceCount
        fd.writeShort(0);  // instanceSize
        fd.writeInt(0x77676874); // "wght"
        fd.writeInt(minW << 16);
        fd.writeInt(defW << 16);
        fd.writeInt(maxW << 16);
        fd.writeShort(0);
        fd.writeShort(0);
        byte[] fvarBytes = fvar.toByteArray();

        ByteArrayOutputStream sfnt = new ByteArrayOutputStream();
        DataOutputStream sd = new DataOutputStream(sfnt);
        sd.writeInt(0x00010000);
        sd.writeShort(1); // numTables
        sd.writeShort(16);
        sd.writeShort(0);
        sd.writeShort(0);
        sd.writeInt(0x66766172); // "fvar"
        sd.writeInt(0);          // checksum
        sd.writeInt(28);         // offset = 12 + 16
        sd.writeInt(fvarBytes.length);
        sd.write(fvarBytes);
        return sfnt.toByteArray();
    }
}
