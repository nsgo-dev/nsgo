package android.graphics;

public class Typeface {
    public static final int NORMAL = 0;
    public static final int BOLD = 1;
    public static final Typeface SANS_SERIF = new Typeface("sans-serif", 400);

    public final String name;
    public final int weight;

    private Typeface(String name, int weight) {
        this.name = name;
        this.weight = weight;
    }

    public static Typeface create(String familyName, int style) {
        return new Typeface(familyName, style == BOLD ? 700 : 500);
    }

    public static Typeface create(Typeface family, int weight, boolean italic) {
        return new Typeface(family != null ? family.name : "sans-serif", weight);
    }
}
