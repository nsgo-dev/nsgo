package dev.oneo.nsgo;

import java.io.DataInputStream;
import java.io.IOException;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.function.BiConsumer;
import java.util.function.IntPredicate;

/**
 * The animation graph on the UI thread: a port of internal/driver/animator.go,
 * same formulas and semantics, so a run plays without a round trip to Go per
 * frame. NsgoView feeds it each ItemAnimation as android.go's
 * writeAnimation encodes it, steps it on Choreographer frames while it runs
 * and draws what changed reports over each view's style. Finished runs and
 * reads go back to Go as EventAnimation. Times are seconds, as in Go.
 */
final class Animator {
    // Op kinds, as core.AnimationOpKind.
    static final int CREATE_VALUE = 1;
    static final int CREATE_INTERPOLATE = 2;
    static final int CREATE_MATH = 3;
    static final int CREATE_DIFF_CLAMP = 4;
    static final int SET = 5;
    static final int SET_OFFSET = 6;
    static final int FLATTEN_OFFSET = 7;
    static final int EXTRACT_OFFSET = 8;
    static final int STOP_VALUE = 9;
    static final int READ = 10;
    static final int START = 11;
    static final int STOP = 12;
    static final int BIND = 13;
    static final int BIND_PAN = 14;
    static final int BIND_SCROLL = 15;
    static final int RELEASE = 16;
    static final int BIND_PINCH = 17;
    static final int BIND_ROTATION = 18;
    static final int RESET = 19;
    static final int FORGET_RUN = 20;
    static final int BIND_PULL = 21;
    static final int CREATE_RUBBER_BAND = 22;

    // Bound properties, as core.AnimatedProp.
    static final int PROP_OPACITY = 0;
    static final int PROP_TRANSLATE_X = 1;
    static final int PROP_TRANSLATE_Y = 2;
    static final int PROP_SCALE = 3;
    static final int PROP_SCALE_X = 4;
    static final int PROP_SCALE_Y = 5;
    static final int PROP_ROTATE = 6;
    static final int PROP_BACKGROUND = 7;
    static final int PROP_BORDER_COLOR = 8;
    static final int PROP_SHADOW_COLOR = 9;
    static final int PROP_SHADOW_RADIUS = 10;
    static final int PROP_SHADOW_OPACITY = 11;
    static final int PROP_TEXT_COLOR = 12;
    static final int PROP_ROTATE_X = 13;
    static final int PROP_ROTATE_Y = 14;
    static final int PROP_COUNT = 15;

    // Math ops, as core.MathOp.
    static final int MATH_ADD = 1;
    static final int MATH_SUB = 2;
    static final int MATH_MUL = 3;
    static final int MATH_DIV = 4;
    static final int MATH_MOD = 5;

    // Extrapolation, as core.Extrapolate; 0 is unset.
    static final int EXTRAPOLATE_CLAMP = 1;
    static final int EXTRAPOLATE_EXTEND = 2;
    static final int EXTRAPOLATE_IDENTITY = 3;

    // Easing kinds and modes, as core.EasingKind and core.EaseMode.
    static final int EASING_BEZIER = 0;
    static final int EASING_QUAD = 1;
    static final int EASING_CUBIC = 2;
    static final int EASING_POLY = 3;
    static final int EASING_SIN = 4;
    static final int EASING_CIRCLE = 5;
    static final int EASING_EXP = 6;
    static final int EASING_ELASTIC = 7;
    static final int EASING_BACK = 8;
    static final int EASING_BOUNCE = 9;
    static final int EASING_STEPS = 10;
    // Step positions, as core.StepPosition.
    static final int JUMP_END = 0;
    static final int JUMP_START = 1;
    static final int JUMP_NONE = 2;
    static final int JUMP_BOTH = 3;
    static final int EASE_IN = 0;
    static final int EASE_OUT = 1;
    static final int EASE_IN_OUT = 2;

    // Animation kinds, as core.AnimationKind.
    static final int TIMING = 1;
    static final int SPRING = 2;
    static final int DECAY = 3;
    static final int SEQUENCE = 4;
    static final int PARALLEL = 5;
    static final int STAGGER = 6;
    static final int DELAY = 7;
    static final int LOOP = 8;

    /** Receives finished runs and reads, as EventAnimation's Count, Value and Finished. */
    interface Reporter {
        void report(int id, float value, boolean finished);
    }

    private final Map<Integer, ANode> nodes = new HashMap<>();
    private final Map<Integer, Run> runs = new LinkedHashMap<>();
    private final Map<Integer, AView> views = new HashMap<>();
    private final Map<Integer, int[]> pans = new HashMap<>();
    private final Map<Integer, int[]> scrolls = new HashMap<>();
    /** The values pinches and rotations on a view move, and where a gesture's values were as it began: pan x, y, pinch, rotation. */
    private final Map<Integer, Integer> pinches = new HashMap<>(), rotations = new HashMap<>();
    /** The values scroll views' pulls past their tops set. */
    private final Map<Integer, Integer> pulls = new HashMap<>();
    private final Map<Integer, double[]> starts = new HashMap<>();
    private final LinkedHashSet<Integer> changedViews = new LinkedHashSet<>();
    private final LinkedHashSet<Integer> unbound = new LinkedHashSet<>();
    private boolean viewsStale;
    private final Values scratchValues = new Values();
    /** Canvas, shader and native views' bound arguments, and which views changed since changedCanvases looked. */
    private final Map<Integer, ACanvas> canvases = new HashMap<>();
    private final LinkedHashSet<Integer> dirtyCanvases = new LinkedHashSet<>();
    private boolean canvasesStale;
    /** Scroll views' bound sticky inset node IDs for visibility reachability (wantsFrames). */
    private final Map<Integer, int[]> stickies = new HashMap<>();
    /** Reverse indices from graph nodes to derived nodes and bound consumers. */
    private final Map<Integer, ArrayList<Integer>> deps = new HashMap<>();
    private final Map<Integer, ArrayList<Integer>> viewUsers = new HashMap<>();
    private final Map<Integer, ArrayList<Integer>> canvasUsers = new HashMap<>();
    private final Map<Integer, ArrayList<Integer>> stickyUsers = new HashMap<>();
    /** Where the values each run moves were as it started, for a reset: node, value pairs. */
    private final Map<Integer, double[]> runStarts = new HashMap<>();
    /** The snapping diff clamps easing to a bound. */
    private final LinkedHashSet<ANode> settling = new LinkedHashSet<>();
    private long driversEpoch;
    private boolean wantsCacheValid, wantsCacheVal;
    private long wantsCacheEpoch;
    /** How long a snapping diff clamp takes to its bound, in seconds. */
    private static final double SETTLE = 0.2;
    private static final double CHECK_SECONDS = 0.1;
    private static final double FIRST_FRAME_STALL = 0.050;
    private static final double FIRST_FRAME_STEP = 1.0 / 60.0;
    private final Reporter report;
    private long gen; // bumped when any value changes
    private double now; // seconds of the last step

    Animator(Reporter report) {
        this.report = report;
    }

    /** A node of the graph. */
    private static final class ANode {
        int id;
        int kind; // the op that made it
        double value, offset;
        double vel; // units per second, from the driver moving it
        Leaf driver; // the animation moving a value
        Op op;
        // The node's output in generation gen.
        long gen;
        double num;
        int color;
        // Diff-clamp state, and a snapping one's settling.
        double last, lastIn;
        boolean primed;
        double settleFrom, settleTo, settleStarted;
    }

    /** A canvas's bound nodes and the values changedCanvases last reported. */
    static final class ACanvas {
        final int[] nodes;
        final double[] nums;
        final int[] colors;
        boolean sent;

        ACanvas(int[] nodes) {
            this.nodes = nodes;
            nums = new double[nodes.length];
            colors = new int[nodes.length];
        }
    }

    private static final class AView {
        final int[] nodes = new int[PROP_COUNT];
        Values sent = new Values();

        boolean empty() {
            for (int n : nodes) if (n != 0) return false;
            return true;
        }
    }

    /** An op's fields, as core.AnimationOp. */
    static final class Op {
        int kind, node, input, math, id, view, prop, x, y;
        double value, min, max;
        boolean snap;
        int aNode, bNode;
        double aConst, bConst;
        Interpolation interpolation;
        Spec animation;
        /** A run's AtFrameRate, 0 for every frame. */
        double frameRate;
    }

    /**
     * The bound properties of a view as last evaluated, as
     * core.AnimatedValues: translations and the shadow radius in points,
     * rotation in degrees and colors as core's RGBA.
     */
    static final class Values {
        int set;
        float opacity, translateX, translateY, scale, scaleX, scaleY, rotate, shadowRadius;
        float shadowOpacity, rotateX, rotateY;
        int background, borderColor, shadowColor, textColor;

        boolean has(int prop) {
            return (set & (1 << prop)) != 0;
        }

        void reset() {
            set = 0;
            opacity = translateX = translateY = scale = scaleX = scaleY = rotate = shadowRadius = 0;
            shadowOpacity = rotateX = rotateY = 0;
            background = borderColor = shadowColor = textColor = 0;
        }

        Values copy() {
            Values c = new Values();
            c.set = set;
            c.opacity = opacity;
            c.translateX = translateX;
            c.translateY = translateY;
            c.scale = scale;
            c.scaleX = scaleX;
            c.scaleY = scaleY;
            c.rotate = rotate;
            c.shadowRadius = shadowRadius;
            c.shadowOpacity = shadowOpacity;
            c.rotateX = rotateX;
            c.rotateY = rotateY;
            c.background = background;
            c.borderColor = borderColor;
            c.shadowColor = shadowColor;
            c.textColor = textColor;
            return c;
        }

        @Override
        public boolean equals(Object o) {
            if (!(o instanceof Values)) return false;
            Values v = (Values) o;
            return set == v.set && opacity == v.opacity && translateX == v.translateX
                    && translateY == v.translateY && scale == v.scale && scaleX == v.scaleX
                    && scaleY == v.scaleY && rotate == v.rotate && shadowRadius == v.shadowRadius
                    && background == v.background && borderColor == v.borderColor && shadowColor == v.shadowColor
                    && shadowOpacity == v.shadowOpacity && rotateX == v.rotateX && rotateY == v.rotateY
                    && textColor == v.textColor;
        }

        @Override
        public int hashCode() {
            return set;
        }
    }

    /** An easing, as core.Easing. */
    static final class Easing {
        int kind, mode, steps;
        float x1, y1, x2, y2;
        double param;

        static Easing read(DataInputStream in) throws IOException {
            Easing e = new Easing();
            e.kind = in.readUnsignedByte();
            e.mode = in.readUnsignedByte();
            e.x1 = in.readFloat();
            e.y1 = in.readFloat();
            e.x2 = in.readFloat();
            e.y2 = in.readFloat();
            e.param = in.readDouble();
            e.steps = in.readUnsignedByte();
            return e;
        }

        /** The eased progress at time fraction x from 0 to 1. */
        double at(double x) {
            if (kind == EASING_BEZIER) return bezier(x1, y1, x2, y2, x);
            if (kind == EASING_STEPS) return steps(x);
            switch (mode) {
                case EASE_OUT:
                    return 1 - in(1 - x);
                case EASE_IN_OUT:
                    if (x < 0.5) return in(x * 2) / 2;
                    return 1 - in((1 - x) * 2) / 2;
                default:
                    return in(x);
            }
        }

        /** CSS's steps(): param steps jumping at the steps' positions. */
        private double steps(double x) {
            double n = Math.max(Math.round(param), 1);
            double step = Math.floor(x * n);
            if (steps == JUMP_START || steps == JUMP_BOTH) step++;
            double jumps = n;
            if (steps == JUMP_BOTH) jumps++;
            else if (steps == JUMP_NONE) jumps = Math.max(n - 1, 1);
            if (x >= 0 && step < 0) step = 0;
            if (x <= 1 && step > jumps) step = jumps;
            return step / jumps;
        }

        /** The curve's "in" form, React Native's Easing functions. */
        private double in(double t) {
            switch (kind) {
                case EASING_QUAD:
                    return t * t;
                case EASING_CUBIC:
                    return t * t * t;
                case EASING_POLY: {
                    double n = param == 0 ? 2 : param;
                    return Math.pow(t, n);
                }
                case EASING_SIN:
                    return 1 - Math.cos(t * Math.PI / 2);
                case EASING_CIRCLE:
                    return 1 - Math.sqrt(Math.max(1 - t * t, 0));
                case EASING_EXP:
                    if (t <= 0) return 0;
                    return Math.pow(2, 10 * (t - 1));
                case EASING_ELASTIC: {
                    double b = param == 0 ? 1 : param;
                    double p = b * Math.PI;
                    return 1 - Math.pow(Math.cos(t * Math.PI / 2), 3) * Math.cos(t * p);
                }
                case EASING_BACK: {
                    double s = param == 0 ? 1.70158 : param;
                    return t * t * ((s + 1) * t - s);
                }
                case EASING_BOUNCE:
                    return bounce(t);
                default:
                    return t;
            }
        }

        private static double bounce(double t) {
            if (t < 1 / 2.75) return 7.5625 * t * t;
            if (t < 2 / 2.75) {
                t -= 1.5 / 2.75;
                return 7.5625 * t * t + 0.75;
            }
            if (t < 2.5 / 2.75) {
                t -= 2.25 / 2.75;
                return 7.5625 * t * t + 0.9375;
            }
            t -= 2.625 / 2.75;
            return 7.5625 * t * t + 0.984375;
        }
    }

    /** core.Curve.At: a cubic Bézier's progress at time fraction x; linear when all are 0. */
    static double bezier(float cx1, float cy1, float cx2, float cy2, double x) {
        if (cx1 == 0 && cy1 == 0 && cx2 == 0 && cy2 == 0 || x <= 0 || x >= 1) {
            return Math.min(Math.max(x, 0), 1);
        }
        double x1 = cx1, y1 = cy1, x2 = cx2, y2 = cy2;
        // Find t with bez(t) == x on the x axis by bisection, then map to y.
        double lo = 0, hi = 1;
        for (int i = 0; i < 40; i++) {
            double mid = (lo + hi) / 2;
            if (bez(mid, x1, x2) < x) lo = mid;
            else hi = mid;
        }
        return bez((lo + hi) / 2, y1, y2);
    }

    private static double bez(double t, double p1, double p2) {
        double u = 1 - t;
        return 3 * u * u * t * p1 + 3 * u * t * t * p2 + t * t * t;
    }

    /** An interpolation, as core.Interpolation. */
    static final class Interpolation {
        double[] input, output;
        int[] colors;
        int extrapolate, left, right;
        Easing easing;
        /** The color of the last at, when it has colors. */
        int color;

        static Interpolation read(DataInputStream in) throws IOException {
            Interpolation r = new Interpolation();
            r.input = new double[in.readInt()];
            for (int i = 0; i < r.input.length; i++) r.input[i] = in.readDouble();
            r.output = new double[in.readInt()];
            for (int i = 0; i < r.output.length; i++) r.output[i] = in.readDouble();
            r.colors = new int[in.readInt()];
            for (int i = 0; i < r.colors.length; i++) r.colors[i] = in.readInt();
            r.extrapolate = in.readUnsignedByte();
            r.left = in.readUnsignedByte();
            r.right = in.readUnsignedByte();
            r.easing = Easing.read(in);
            return r;
        }

        /** Maps x: a number, and in color a color when it has colors. */
        double at(double x) {
            color = 0;
            double[] in = input;
            int k = in.length;
            if (k == 0) return x;
            if (k == 1) return output(0, 0, 0);
            int i = 0;
            while (i < k - 2 && x > in[i + 1]) i++;
            double lo = in[i], hi = in[i + 1];
            double t = 0;
            if (hi != lo) t = (x - lo) / (hi - lo);
            if (x < in[0]) {
                switch (left != 0 ? left : extrapolate) {
                    case EXTRAPOLATE_IDENTITY:
                        return x;
                    case 0:
                    case EXTRAPOLATE_CLAMP:
                        t = 0;
                        break;
                    default:
                        break;
                }
            } else if (x > in[k - 1]) {
                switch (right != 0 ? right : extrapolate) {
                    case EXTRAPOLATE_IDENTITY:
                        return x;
                    case 0:
                    case EXTRAPOLATE_CLAMP:
                        t = 1;
                        break;
                    default:
                        break;
                }
            }
            if (t >= 0 && t <= 1) t = easing.at(t);
            return output(i, i + 1, t);
        }

        private double output(int i, int j, double t) {
            if (colors.length > j) {
                color = lerpColor(colors[i], colors[j], t);
                return t;
            }
            if (output.length > j) return output[i] + (output[j] - output[i]) * t;
            return 0;
        }
    }

    static int lerpColor(int a, int b, double t) {
        t = Math.min(Math.max(t, 0), 1);
        int out = 0;
        for (int shift = 0; shift < 32; shift += 8) {
            double x = (a >>> shift) & 0xff, y = (b >>> shift) & 0xff;
            out |= ((int) Math.round(x + (y - x) * t)) << shift;
        }
        return out;
    }

    /** An animation, as core.Animation; durations in nanoseconds. */
    static final class Spec {
        int kind, value;
        double to;
        long duration, timingDelay;
        Easing easing;
        double stiffness, damping, mass, springVelocity;
        double decayVelocity, deceleration, min, max, bounce;
        boolean clamp;
        Spec[] steps;
        long delay;
        int iterations;
        boolean noReset;

        static Spec read(DataInputStream in) throws IOException {
            Spec s = new Spec();
            s.kind = in.readUnsignedByte();
            s.value = in.readInt();
            s.to = in.readDouble();
            s.duration = in.readLong();
            s.timingDelay = in.readLong();
            s.easing = Easing.read(in);
            s.stiffness = in.readDouble();
            s.damping = in.readDouble();
            s.mass = in.readDouble();
            s.springVelocity = in.readDouble();
            s.decayVelocity = in.readDouble();
            s.deceleration = in.readDouble();
            s.clamp = in.readUnsignedByte() != 0;
            s.min = in.readDouble();
            s.max = in.readDouble();
            s.bounce = in.readDouble();
            s.delay = in.readLong();
            int iterations = in.readInt();
            // A loop's NoReset is the word's top bit.
            s.noReset = iterations < 0;
            s.iterations = iterations & 0x7fffffff;
            s.steps = new Spec[in.readInt()];
            for (int i = 0; i < s.steps.length; i++) s.steps[i] = read(in);
            return s;
        }
    }

    /** time.Duration.Seconds of nanoseconds d. */
    static double seconds(long d) {
        return (double) (d / 1_000_000_000L) + (double) (d % 1_000_000_000L) / 1e9;
    }

    /** Reads one op as android.go's writeAnimation writes it. */
    static Op readOp(DataInputStream in) throws IOException {
        Op o = new Op();
        o.kind = in.readUnsignedByte();
        o.node = in.readInt();
        switch (o.kind) {
            case CREATE_VALUE:
            case SET:
            case SET_OFFSET:
                o.value = in.readDouble();
                break;
            case CREATE_INTERPOLATE:
                o.input = in.readInt();
                o.interpolation = Interpolation.read(in);
                break;
            case CREATE_MATH:
                o.math = in.readUnsignedByte();
                o.aNode = in.readInt();
                o.aConst = in.readDouble();
                o.bNode = in.readInt();
                o.bConst = in.readDouble();
                break;
            case CREATE_DIFF_CLAMP:
                o.input = in.readInt();
                o.min = in.readDouble();
                o.max = in.readDouble();
                o.snap = in.readUnsignedByte() != 0;
                break;
            case CREATE_RUBBER_BAND:
                o.input = in.readInt();
                o.min = in.readDouble();
                o.max = in.readDouble();
                o.value = in.readDouble();
                break;
            case READ:
            case STOP:
            case RESET:
            case FORGET_RUN:
                o.id = in.readInt();
                break;
            case START:
                o.id = in.readInt();
                if (in.readUnsignedByte() != 0) {
                    o.animation = Spec.read(in);
                    o.frameRate = in.readDouble();
                }
                break;
            case BIND:
                o.view = in.readInt();
                o.prop = in.readUnsignedByte();
                break;
            case BIND_PAN:
            case BIND_SCROLL:
                o.view = in.readInt();
                o.x = in.readInt();
                o.y = in.readInt();
                break;
            case BIND_PINCH:
            case BIND_ROTATION:
            case BIND_PULL:
                o.view = in.readInt();
                o.node = in.readInt();
                break;
            default:
                break;
        }
        return o;
    }

    /** Reusable scratch buffers for depth-bounded BFS, incremental dirty propagation, reachability and snap stepping. */
    private final ArrayDeque<Integer> dependsQueue = new ArrayDeque<>();
    private final HashSet<Integer> dependsSeen = new HashSet<>();
    private final ArrayDeque<Integer> dirtyQueue = new ArrayDeque<>();
    private final HashSet<Integer> dirtySeen = new HashSet<>();
    private final ArrayDeque<Integer> reachQueue = new ArrayDeque<>();
    private final HashSet<Integer> reachSeen = new HashSet<>();
    private final ArrayList<Integer> valScratch = new ArrayList<>();
    private final ArrayList<ANode> snapBuf = new ArrayList<>();
    private static final int MAX_DEPENDS_DEPTH = 64;

    private void removeSnap(ANode n) {
        if (settling.remove(n)) {
            driversEpoch++;
        }
    }

    private static void addEdge(Map<Integer, ArrayList<Integer>> m, int key, int val) {
        ArrayList<Integer> list = m.computeIfAbsent(key, k -> new ArrayList<>());
        if (!list.contains(val)) list.add(val);
    }

    private static void removeEdge(Map<Integer, ArrayList<Integer>> m, int key, int val) {
        ArrayList<Integer> list = m.get(key);
        if (list == null) return;
        int idx = list.indexOf(val);
        if (idx < 0) return;
        int last = list.size() - 1;
        if (idx != last) list.set(idx, list.get(last));
        list.remove(last);
        if (list.isEmpty()) m.remove(key);
    }

    private void linkDeps(ANode n) {
        switch (n.kind) {
            case CREATE_INTERPOLATE:
            case CREATE_DIFF_CLAMP:
            case CREATE_RUBBER_BAND:
                if (n.op.input != 0) addEdge(deps, n.op.input, n.id);
                break;
            case CREATE_MATH:
                if (n.op.aNode != 0) addEdge(deps, n.op.aNode, n.id);
                if (n.op.bNode != 0 && n.op.bNode != n.op.aNode) addEdge(deps, n.op.bNode, n.id);
                break;
            default:
                break;
        }
    }

    private void unlinkDeps(ANode n) {
        switch (n.kind) {
            case CREATE_INTERPOLATE:
            case CREATE_DIFF_CLAMP:
            case CREATE_RUBBER_BAND:
                if (n.op.input != 0) removeEdge(deps, n.op.input, n.id);
                break;
            case CREATE_MATH:
                if (n.op.aNode != 0) removeEdge(deps, n.op.aNode, n.id);
                if (n.op.bNode != 0 && n.op.bNode != n.op.aNode) removeEdge(deps, n.op.bNode, n.id);
                break;
            default:
                break;
        }
    }

    private void replaceNode(int id, ANode n) {
        n.id = id;
        ANode old = nodes.get(id);
        if (old != null) {
            interrupt(old);
            removeSnap(old);
            unlinkDeps(old);
        }
        nodes.put(id, n);
        linkDeps(n);
        wantsCacheValid = false;
        touchNode(id);
    }

    /** Applies one change to the graph. */
    void apply(Op o) {
        switch (o.kind) {
            case CREATE_VALUE: {
                ANode n = new ANode();
                n.kind = o.kind;
                n.value = o.value;
                replaceNode(o.node, n);
                break;
            }
            case CREATE_INTERPOLATE:
            case CREATE_MATH:
            case CREATE_DIFF_CLAMP:
            case CREATE_RUBBER_BAND: {
                ANode n = new ANode();
                n.kind = o.kind;
                n.op = o;
                replaceNode(o.node, n);
                break;
            }
            case SET:
            case SET_OFFSET:
            case FLATTEN_OFFSET:
            case EXTRACT_OFFSET:
            case STOP_VALUE: {
                ANode n = value(o.node);
                if (n == null) return;
                if (o.kind != SET_OFFSET) interrupt(n);
                switch (o.kind) {
                    case SET:
                        n.value = o.value;
                        break;
                    case SET_OFFSET:
                        n.offset = o.value;
                        break;
                    case FLATTEN_OFFSET:
                        n.value += n.offset;
                        n.offset = 0;
                        break;
                    case EXTRACT_OFFSET:
                        n.offset += n.value;
                        n.value = 0;
                        break;
                    default:
                        break;
                }
                touchNode(o.node);
                break;
            }
            case READ: {
                double v = 0;
                ANode n = nodes.get(o.node);
                if (n != null) v = eval(n);
                report.report(o.id, (float) v, true);
                break;
            }
            case START: {
                if (o.animation == null) return;
                Run r = new Run(o.id, build(o.animation), endless(o.animation), o.frameRate);
                List<Integer> moved = new ArrayList<>();
                r.root.values(moved);
                double[] starts = new double[moved.size() * 2];
                int k = 0;
                for (int id : moved) {
                    ANode n = value(id);
                    if (n == null) continue;
                    starts[k++] = id;
                    starts[k++] = n.value;
                }
                runStarts.put(o.id, java.util.Arrays.copyOf(starts, k));
                runs.put(o.id, r);
                driversEpoch++;
                r.root.bind(r);
                r.root.start(this, -1);
                break;
            }
            case STOP: {
                Run r = runs.get(o.id);
                if (r != null) end(r, false);
                break;
            }
            case RESET: {
                Run r = runs.get(o.id);
                if (r != null) end(r, false);
                double[] starts = runStarts.get(o.id);
                if (starts != null) {
                    for (int i = 0; i + 1 < starts.length; i += 2) {
                        int nid = (int) starts[i];
                        ANode n = value(nid);
                        if (n == null) continue;
                        interrupt(n);
                        n.value = starts[i + 1];
                        n.vel = 0;
                        touchNode(nid);
                    }
                }
                break;
            }
            case FORGET_RUN:
                runStarts.remove(o.id);
                break;
            case BIND: {
                AView v = views.get(o.view);
                if (v == null) {
                    if (o.node == 0) return;
                    v = new AView();
                    views.put(o.view, v);
                }
                int oldNode = v.nodes[o.prop];
                if (oldNode != o.node) {
                    v.nodes[o.prop] = o.node;
                    if (oldNode != 0) {
                        boolean stillUsed = false;
                        for (int nid : v.nodes) {
                            if (nid == oldNode) {
                                stillUsed = true;
                                break;
                            }
                        }
                        if (!stillUsed) removeEdge(viewUsers, oldNode, o.view);
                    }
                    if (o.node != 0) addEdge(viewUsers, o.node, o.view);
                    wantsCacheValid = false;
                }
                changedViews.add(o.view);
                if (v.empty()) {
                    views.remove(o.view);
                    unbound.add(o.view);
                } else {
                    unbound.remove(o.view);
                }
                break;
            }
            case BIND_PAN:
                pans.put(o.view, new int[] {o.x, o.y});
                break;
            case BIND_SCROLL:
                scrolls.put(o.view, new int[] {o.x, o.y});
                break;
            case BIND_PINCH:
                pinches.put(o.view, o.node);
                break;
            case BIND_ROTATION:
                rotations.put(o.view, o.node);
                break;
            case BIND_PULL:
                pulls.put(o.view, o.node);
                break;
            case RELEASE: {
                ANode n = nodes.get(o.node);
                if (n != null) {
                    interrupt(n);
                    removeSnap(n);
                    unlinkDeps(n);
                    nodes.remove(o.node);
                    wantsCacheValid = false;
                    touchNode(o.node);
                }
                break;
            }
            default:
                break;
        }
    }

    /** Notes that node id changed and marks only consumers reachable from id as dirty. */
    private void touchNode(int id) {
        gen++;
        if (id == 0) return;
        dirtySeen.clear();
        dirtyQueue.clear();
        dirtySeen.add(id);
        dirtyQueue.add(id);
        while (!dirtyQueue.isEmpty()) {
            int cur = dirtyQueue.poll();
            ArrayList<Integer> vUsers = viewUsers.get(cur);
            if (vUsers != null) changedViews.addAll(vUsers);
            ArrayList<Integer> cUsers = canvasUsers.get(cur);
            if (cUsers != null) dirtyCanvases.addAll(cUsers);
            ArrayList<Integer> nexts = deps.get(cur);
            if (nexts != null) {
                for (int i = 0; i < nexts.size(); i++) {
                    int next = nexts.get(i);
                    if (dirtySeen.add(next)) dirtyQueue.add(next);
                }
            }
        }
    }

    /** Marks every bound view and canvas/shader/native consumer dirty (used on reveal after suppression). */
    void markBoundDirty() {
        gen++;
        if (!views.isEmpty()) viewsStale = true;
        if (!canvases.isEmpty()) canvasesStale = true;
    }

    /** Invalidates the cached wantsFrames result after visibility or attachment changes. */
    void invalidateVisibility() {
        wantsCacheValid = false;
    }

    /** Monotonic counter incremented when active runs or settling diff clamps are added or removed. */
    long driversEpoch() {
        return driversEpoch;
    }

    /** Whether any bound view or canvas/shader/native consumer has pending updates. */
    boolean hasPending() {
        return !changedViews.isEmpty() || !unbound.isEmpty() || viewsStale
                || !dirtyCanvases.isEmpty() || canvasesStale;
    }

    private static boolean anyVisible(ArrayList<Integer> users, IntPredicate visible) {
        if (users == null) return false;
        for (int i = 0; i < users.size(); i++) {
            if (visible.test(users.get(i))) return true;
        }
        return false;
    }

    /**
     * Whether any active run or settling diff clamp reaches a consumer whose
     * view is visible according to visible, cached per driversEpoch.
     */
    boolean wantsFrames(IntPredicate visible) {
        if (!running()) return false;
        if (visible == null) return true;
        if (wantsCacheValid && wantsCacheEpoch == driversEpoch) return wantsCacheVal;
        reachSeen.clear();
        reachQueue.clear();
        for (Run r : runs.values()) {
            valScratch.clear();
            r.root.values(valScratch);
            for (int i = 0; i < valScratch.size(); i++) {
                int id = valScratch.get(i);
                if (id != 0 && reachSeen.add(id)) reachQueue.add(id);
            }
        }
        for (ANode n : settling) {
            if (n.id != 0 && reachSeen.add(n.id)) reachQueue.add(n.id);
        }
        boolean found = false;
        while (!reachQueue.isEmpty()) {
            int cur = reachQueue.poll();
            if (anyVisible(viewUsers.get(cur), visible)
                    || anyVisible(canvasUsers.get(cur), visible)
                    || anyVisible(stickyUsers.get(cur), visible)) {
                found = true;
                break;
            }
            ArrayList<Integer> nexts = deps.get(cur);
            if (nexts != null) {
                for (int i = 0; i < nexts.size(); i++) {
                    int next = nexts.get(i);
                    if (next != 0 && reachSeen.add(next)) reachQueue.add(next);
                }
            }
        }
        reachQueue.clear();
        wantsCacheValid = true;
        wantsCacheEpoch = driversEpoch;
        wantsCacheVal = found;
        return found;
    }

    /** Registers animated node IDs driving sticky cell insets inside scroll view view. */
    void bindSticky(int view, int[] nodeIds) {
        int[] old = stickies.remove(view);
        if (old != null) {
            for (int nid : old) removeEdge(stickyUsers, nid, view);
            wantsCacheValid = false;
        }
        if (nodeIds == null || nodeIds.length == 0) return;
        int[] unique = new int[nodeIds.length];
        int count = 0;
        for (int nid : nodeIds) {
            if (nid == 0) continue;
            boolean dup = false;
            for (int i = 0; i < count; i++) {
                if (unique[i] == nid) {
                    dup = true;
                    break;
                }
            }
            if (!dup) {
                unique[count++] = nid;
                addEdge(stickyUsers, nid, view);
            }
        }
        if (count > 0) {
            stickies.put(view, count == unique.length ? unique : java.util.Arrays.copyOf(unique, count));
            wantsCacheValid = false;
        }
    }

    /** Has nodes drive arguments of canvas/shader/native view's drawing, replacing what it bound. */
    void bindCanvas(int view, int[] nodeIds) {
        ACanvas old = canvases.remove(view);
        if (old != null) {
            for (int nid : old.nodes) {
                if (nid != 0) removeEdge(canvasUsers, nid, view);
            }
        }
        if (nodeIds == null || nodeIds.length == 0) {
            dirtyCanvases.remove(view);
            wantsCacheValid = false;
            return;
        }
        canvases.put(view, new ACanvas(nodeIds));
        for (int nid : nodeIds) {
            if (nid != 0) addEdge(canvasUsers, nid, view);
        }
        dirtyCanvases.add(view);
        wantsCacheValid = false;
    }

    private void checkCanvas(int id, ACanvas c, BiConsumer<Integer, ACanvas> fn) {
        boolean changed = !c.sent;
        c.sent = true;
        for (int i = 0; i < c.nodes.length; i++) {
            ANode n = nodes.get(c.nodes[i]);
            double num = n != null ? eval(n) : 0;
            int color = n != null ? n.color : 0;
            if (num != c.nums[i] || color != c.colors[i]) {
                c.nums[i] = num;
                c.colors[i] = color;
                changed = true;
            }
        }
        if (changed) fn.accept(id, c);
    }

    /** Calls fn with each canvas whose bound values changed since the last call, its nodes' numbers and colors. */
    void changedCanvases(BiConsumer<Integer, ACanvas> fn) {
        if (canvasesStale) {
            canvasesStale = false;
            dirtyCanvases.clear();
            for (Map.Entry<Integer, ACanvas> e : canvases.entrySet()) {
                checkCanvas(e.getKey(), e.getValue(), fn);
            }
            return;
        }
        if (dirtyCanvases.isEmpty()) return;
        Integer[] ids = dirtyCanvases.toArray(new Integer[0]);
        dirtyCanvases.clear();
        for (int id : ids) {
            ACanvas c = canvases.get(id);
            if (c != null) checkCanvas(id, c, fn);
        }
    }

    private ANode value(int id) {
        ANode n = nodes.get(id);
        return n != null && n.kind == CREATE_VALUE ? n : null;
    }

    /** Stops the animation moving n, ending its run unfinished. */
    private void interrupt(ANode n) {
        Leaf l = n.driver;
        if (l != null) {
            n.driver = null;
            Run r = l.run;
            if (r != null && runs.get(r.id) == r) end(r, false);
        }
    }

    /** Finishes run r, reporting whether it ran to its end. */
    private void end(Run r, boolean finished) {
        if (runs.remove(r.id) != null) {
            driversEpoch++;
        }
        r.root.stop(this);
        report.report(r.id, 0, finished);
    }

    /** Whether an animation runs or a snapping diff clamp settles, so the view keeps its frame callback. */
    boolean running() {
        return !runs.isEmpty() || !settling.isEmpty();
    }

    /** Whether something runs that ends on its own: a finite animation or a settling clamp. */
    boolean ending() {
        if (!settling.isEmpty()) return true;
        for (Run r : runs.values()) {
            if (!r.forever) return true;
        }
        return false;
    }

    /**
     * Earliest monotonic nanosecond time at which a finite running animation or
     * settling diff clamp next needs a step (with 1 ms slack past a future end),
     * or -1 when only endless animations (or none) are active.
     */
    long deadline(long nowNanos) {
        if (!running()) return -1L;
        double nowSec = seconds(nowNanos);
        double best = 0;
        boolean has = false;
        for (Run r : runs.values()) {
            if (r.forever) continue;
            double at = r.root.deadline(nowSec);
            if (!Double.isNaN(at) && (!has || at < best)) {
                best = at;
                has = true;
            }
        }
        for (ANode n : settling) {
            double at = n.settleStarted < 0 ? nowSec : n.settleStarted + SETTLE;
            if (!has || at < best) {
                best = at;
                has = true;
            }
        }
        if (!has) return -1L;
        if (best <= nowSec) return nowNanos;
        return (long) Math.ceil(best * 1_000_000_000.0) + 1_000_000L;
    }

    /**
     * Frames a second the running animations need, or 0 when one needs every
     * display frame (or none run), for a backend to pace its frame clock.
     */
    double frameRate() {
        if (!settling.isEmpty()) return 0;
        double rate = 0;
        for (Run r : runs.values()) {
            if (!(r.rate > 0) || Double.isInfinite(r.rate)) return 0;
            if (r.rate > rate) rate = r.rate;
        }
        return rate;
    }

    /**
     * Remaining nanoseconds from nowNanos until the next capped run is due to
     * step, 0 when one has not stepped yet or is already due, or -1 when
     * nothing runs or any run needs every display frame.
     */
    long nextStep(long nowNanos) {
        if (runs.isEmpty() || !settling.isEmpty()) return -1L;
        double nowSec = seconds(nowNanos);
        long best = Long.MAX_VALUE;
        for (Run r : runs.values()) {
            if (!(r.rate > 0) || Double.isInfinite(r.rate)) return -1L;
            if (!r.moved) return 0L;
            double remSec = r.last + 1.0 / r.rate - nowSec;
            if (remSec <= 0) return 0L;
            double remNs = Math.ceil(remSec * 1_000_000_000.0 - 1e-3);
            if (remNs <= 0) return 0L;
            long rem = remNs >= Long.MAX_VALUE ? Long.MAX_VALUE : (long) remNs;
            if (rem < best) best = rem;
        }
        return best == Long.MAX_VALUE ? -1L : best;
    }

    /**
     * Advances running animations for a display frame at nanos, shifting the
     * start once when an animation's first display frame stalled past 50 ms.
     */
    void stepFrame(long nanos) {
        double nowSec = seconds(nanos);
        for (Run r : runs.values()) {
            r.root.commitFirstFrame(nowSec, r.rate);
        }
        step(nanos);
    }

    /** Advances the running animations to now, monotonic nanoseconds. */
    void step(long nanos) {
        now = seconds(nanos);
        if (!runs.isEmpty()) {
            for (Run r : new ArrayList<>(runs.values())) {
                if (runs.get(r.id) != r) continue;
                // A run with a frame rate moves only when its next frame is due.
                if (r.rate > 0) {
                    if (r.moved && now - r.last < 1 / r.rate - FRAME_SLACK) continue;
                    r.last = now;
                    r.moved = true;
                }
                if (r.root.step(this, now)) end(r, true);
            }
        }
        if (!settling.isEmpty()) {
            snapBuf.clear();
            snapBuf.addAll(settling);
            for (int i = 0; i < snapBuf.size(); i++) {
                ANode n = snapBuf.get(i);
                if (!settling.contains(n)) continue;
                // Settling starts with the first frame after the rest.
                if (n.settleStarted < 0) n.settleStarted = now;
                double p = (now - n.settleStarted) / SETTLE;
                if (p >= 1) {
                    n.last = n.settleTo;
                    removeSnap(n);
                } else {
                    double e = 1 - Math.pow(1 - Math.max(p, 0), 3);
                    n.last = n.settleFrom + (n.settleTo - n.settleFrom) * e;
                }
                touchNode(n.id);
            }
            snapBuf.clear();
        }
    }

    /**
     * Starts the snapping diff clamps that follow scroll view view's values
     * toward their nearer bound, as core.Animator.Settle does: the view
     * calls it where a scroll comes to rest.
     */
    void settle(int view) {
        int[] ids = scrolls.get(view);
        if (ids == null) return;
        for (ANode n : nodes.values()) {
            if (n.kind != CREATE_DIFF_CLAMP || !n.op.snap || !dependsOn(n.op.input, ids)) continue;
            eval(n);
            double lo = n.op.min, hi = n.op.max, to = lo;
            if (n.lastIn >= hi && n.last - lo >= hi - n.last) to = hi;
            if (n.last == to) continue;
            n.settleFrom = n.last;
            n.settleTo = to;
            n.settleStarted = -1;
            if (settling.add(n)) {
                driversEpoch++;
            }
        }
    }

    /**
     * Whether node id reads one of the values ids via a shortest path of at
     * most MAX_DEPENDS_DEPTH + 1 (65) edges, using level-by-level BFS so
     * diamond Math DAGs and cycles run in O(V + E) time.
     */
    private boolean dependsOn(int id, int[] ids) {
        if (id == 0) return false;
        if (id == ids[0] || id == ids[1]) return true;
        dependsQueue.clear();
        dependsSeen.clear();
        dependsSeen.add(id);
        dependsQueue.add(id);
        for (int depth = 0; depth <= MAX_DEPENDS_DEPTH && !dependsQueue.isEmpty(); depth++) {
            int levelSize = dependsQueue.size();
            for (int k = 0; k < levelSize; k++) {
                ANode n = nodes.get(dependsQueue.poll());
                if (n == null) continue;
                int a = 0, b = 0;
                switch (n.kind) {
                    case CREATE_INTERPOLATE:
                    case CREATE_DIFF_CLAMP:
                    case CREATE_RUBBER_BAND:
                        a = n.op.input;
                        break;
                    case CREATE_MATH:
                        a = n.op.aNode;
                        b = n.op.bNode;
                        break;
                    default:
                        break;
                }
                if (a != 0) {
                    if (a == ids[0] || a == ids[1]) {
                        dependsQueue.clear();
                        return true;
                    }
                    if (dependsSeen.add(a)) dependsQueue.add(a);
                }
                if (b != 0) {
                    if (b == ids[0] || b == ids[1]) {
                        dependsQueue.clear();
                        return true;
                    }
                    if (dependsSeen.add(b)) dependsQueue.add(b);
                }
            }
        }
        dependsQueue.clear();
        return false;
    }

    /** Node id's output now, or NaN without one. */
    double valueOf(int id) {
        ANode n = nodes.get(id);
        return n == null ? Double.NaN : eval(n);
    }

    /** Calls fn with each bound view whose values may have changed since the last call, and their values. */
    void changed(BiConsumer<Integer, Values> fn) {
        if (!unbound.isEmpty()) {
            Integer[] ids = unbound.toArray(new Integer[0]);
            unbound.clear();
            for (int id : ids) {
                changedViews.remove(id);
                if (!views.containsKey(id)) fn.accept(id, new Values());
            }
        }
        if (!changedViews.isEmpty()) {
            Integer[] ids = changedViews.toArray(new Integer[0]);
            changedViews.clear();
            for (int id : ids) {
                AView vw = views.get(id);
                if (vw == null) continue;
                evalViewInto(vw, scratchValues);
                if (scratchValues.equals(vw.sent)) continue;
                Values vals = scratchValues.copy();
                vw.sent = vals;
                fn.accept(id, vals);
            }
        }
        if (!viewsStale) return;
        viewsStale = false;
        for (Map.Entry<Integer, AView> e : views.entrySet()) {
            AView vw = e.getValue();
            evalViewInto(vw, scratchValues);
            if (scratchValues.equals(vw.sent)) continue;
            Values vals = scratchValues.copy();
            vw.sent = vals;
            fn.accept(e.getKey(), vals);
        }
    }

    /** View's bound values, or null when it has none. */
    Values values(int view) {
        AView vw = views.get(view);
        if (vw == null) return null;
        Values v = new Values();
        evalViewInto(vw, v);
        return v;
    }

    private void evalViewInto(AView vw, Values v) {
        v.reset();
        for (int p = 0; p < PROP_COUNT; p++) {
            int id = vw.nodes[p];
            if (id == 0) continue;
            ANode n = nodes.get(id);
            if (n == null) continue;
            double num = eval(n);
            int col = n.color;
            v.set |= 1 << p;
            switch (p) {
                case PROP_OPACITY: v.opacity = (float) Math.min(Math.max(num, 0), 1); break;
                case PROP_TRANSLATE_X: v.translateX = (float) num; break;
                case PROP_TRANSLATE_Y: v.translateY = (float) num; break;
                case PROP_SCALE: v.scale = (float) num; break;
                case PROP_SCALE_X: v.scaleX = (float) num; break;
                case PROP_SCALE_Y: v.scaleY = (float) num; break;
                case PROP_ROTATE: v.rotate = (float) num; break;
                case PROP_BACKGROUND: v.background = col; break;
                case PROP_BORDER_COLOR: v.borderColor = col; break;
                case PROP_SHADOW_COLOR: v.shadowColor = col; break;
                case PROP_SHADOW_RADIUS: v.shadowRadius = (float) Math.max(num, 0); break;
                case PROP_SHADOW_OPACITY: v.shadowOpacity = (float) Math.min(Math.max(num, 0), 1); break;
                case PROP_TEXT_COLOR: v.textColor = col; break;
                case PROP_ROTATE_X: v.rotateX = (float) num; break;
                case PROP_ROTATE_Y: v.rotateY = (float) num; break;
                default: break;
            }
        }
    }

    /**
     * Moves the values bound to a gesture of kind on view, as
     * core.Animator.Gesture does: a pan's by its translation (x, y), a
     * pinch's scaled by value, a rotation's turned by value, from where
     * they were as it began. Returns null when none is bound, else a pan's
     * values as it begins and ends ({} otherwise).
     */
    float[] gesture(int kind, int view, int phase, float x, float y, float value) {
        double[] s = starts.computeIfAbsent(view, k -> new double[4]);
        boolean began = phase == Protocol.GESTURE_BEGAN;
        float[] out = {};
        if (kind == Protocol.EVENT_PAN) {
            int[] ids = pans.get(view);
            if (ids == null) return null;
            if (began) {
                s[0] = current(ids[0], 0);
                s[1] = current(ids[1], 0);
            }
            set(ids[0], s[0] + x);
            set(ids[1], s[1] + y);
            if (began || phase == Protocol.GESTURE_ENDED || phase == Protocol.GESTURE_CANCELLED) {
                out = new float[] {(float) current(ids[0], 0), (float) current(ids[1], 0)};
            }
            touchNode(ids[0]);
            touchNode(ids[1]);
        } else if (kind == Protocol.EVENT_PINCH || kind == Protocol.EVENT_ROTATION) {
            boolean pinch = kind == Protocol.EVENT_PINCH;
            Integer id = (pinch ? pinches : rotations).get(view);
            if (id == null) return null;
            int slot = pinch ? 2 : 3;
            if (began) s[slot] = current(id, pinch ? 1 : 0);
            set(id, pinch ? s[slot] * value : s[slot] + value);
            touchNode(id);
        } else {
            return null;
        }
        return out;
    }

    /** Value id's value, stopping what animates it; unset without one. */
    private double current(int id, double unset) {
        ANode n = value(id);
        if (n == null) return unset;
        interrupt(n);
        return n.value;
    }

    private void set(int id, double v) {
        ANode n = value(id);
        if (n != null) n.value = v;
    }

    /** Sets the values bound to scroll view view to its offset, in points. */
    boolean scroll(int view, float x, float y) {
        return drive(scrolls, view, x, y);
    }

    private boolean drive(Map<Integer, int[]> m, int view, float x, float y) {
        int[] ids = m.get(view);
        if (ids == null) return false;
        ANode nx = value(ids[0]);
        if (nx != null) {
            interrupt(nx);
            nx.value = x;
        }
        ANode ny = value(ids[1]);
        if (ny != null) {
            interrupt(ny);
            ny.value = y;
        }
        // Scrolling again ends the settling where it is.
        if (!settling.isEmpty()) {
            if (settling.removeIf(n -> dependsOn(n.op.input, ids))) {
                driversEpoch++;
            }
        }
        touchNode(ids[0]);
        touchNode(ids[1]);
        return true;
    }

    /** Whether a value follows view's pull. */
    boolean pulls(int view) {
        return pulls.containsKey(view);
    }

    /** Sets the value bound to scroll view view's pull to how far it is pulled past its top, in points. */
    boolean pull(int view, float distance) {
        Integer id = pulls.get(view);
        ANode n = id == null ? null : value(id);
        if (n == null || n.value == distance) return false;
        interrupt(n);
        n.value = distance;
        touchNode(id);
        return true;
    }

    /** Drops what is bound to a deleted view. */
    void forget(int view) {
        ACanvas c = canvases.remove(view);
        if (c != null) {
            for (int nid : c.nodes) {
                if (nid != 0) removeEdge(canvasUsers, nid, view);
            }
            dirtyCanvases.remove(view);
            wantsCacheValid = false;
        }
        AView vw = views.remove(view);
        if (vw != null) {
            for (int nid : vw.nodes) {
                if (nid != 0) removeEdge(viewUsers, nid, view);
            }
            wantsCacheValid = false;
        }
        bindSticky(view, null);
        pulls.remove(view);
        pans.remove(view);
        scrolls.remove(view);
        pinches.remove(view);
        rotations.remove(view);
        starts.remove(view);
        changedViews.remove(view);
        unbound.remove(view);
    }

    /** N's output in the current generation; a color's goes to n.color. */
    private double eval(ANode n) {
        if (n.gen == gen && n.gen != 0) return n.num;
        n.gen = gen;
        switch (n.kind) {
            case CREATE_VALUE:
                n.num = n.value + n.offset;
                break;
            case CREATE_INTERPOLATE: {
                double in = 0;
                ANode src = nodes.get(n.op.input);
                if (src != null) in = eval(src);
                n.num = n.op.interpolation.at(in);
                n.color = n.op.interpolation.color;
                break;
            }
            case CREATE_MATH: {
                double x = operand(n.op.aNode, n.op.aConst), y = operand(n.op.bNode, n.op.bConst);
                switch (n.op.math) {
                    case MATH_ADD: n.num = x + y; break;
                    case MATH_SUB: n.num = x - y; break;
                    case MATH_MUL: n.num = x * y; break;
                    case MATH_DIV: n.num = y != 0 ? x / y : 0; break;
                    case MATH_MOD: n.num = y != 0 ? fmod(fmod(x, y) + y, y) : 0; break;
                    default: break;
                }
                break;
            }
            case CREATE_DIFF_CLAMP: {
                double in = 0;
                ANode src = nodes.get(n.op.input);
                if (src != null) in = eval(src);
                if (!n.primed) {
                    n.primed = true;
                    n.last = Math.min(Math.max(in, n.op.min), n.op.max);
                } else if (!settling.contains(n)) {
                    n.last = Math.min(Math.max(n.last + in - n.lastIn, n.op.min), n.op.max);
                }
                n.lastIn = in;
                n.num = n.last;
                break;
            }
            case CREATE_RUBBER_BAND: {
                double in = 0;
                ANode src = nodes.get(n.op.input);
                if (src != null) in = eval(src);
                n.num = rubberBand(in, n.op.min, n.op.max, n.op.value);
                break;
            }
            default:
                break;
        }
        return n.num;
    }

    /** driver.RubberBand: x resisted past lo and hi, by at most dimension. */
    static double rubberBand(double x, double lo, double hi, double dimension) {
        if (x >= lo && x <= hi) return x;
        double over = x < lo ? lo - x : x - hi;
        double band = dimension <= 0 ? 0 : (1 - 1 / (over * 0.55 / dimension + 1)) * dimension;
        return x < lo ? lo - band : hi + band;
    }

    /** Go's math.Mod: the remainder with x's sign, as Java's % on doubles. */
    private static double fmod(double x, double y) {
        return x % y;
    }

    private double operand(int node, double constant) {
        if (node == 0) return constant;
        ANode n = nodes.get(node);
        return n != null ? eval(n) : 0;
    }

    // Runs and their steps.

    private static final class Run {
        final int id;
        final Step root;
        final boolean forever;
        /** Its frame rate, 0 for every step; last is when it last moved, once moved. */
        final double rate;
        double last;
        boolean moved;

        Run(int id, Step root, boolean forever, double rate) {
            this.id = id;
            this.root = root;
            this.forever = forever;
            this.rate = rate;
        }
    }

    static boolean endless(Spec an) {
        if (an == null) return false;
        if (an.kind == LOOP && an.iterations == 0) return true;
        if (an.steps != null) {
            for (Spec c : an.steps) {
                if (endless(c)) return true;
            }
        }
        return false;
    }

    private static double firstFrameShift(double t0, double now, double rate) {
        double limit = FIRST_FRAME_STALL;
        if (rate > 0) {
            limit = Math.max(limit, 2.0 / rate);
        }
        double gap = now - t0;
        return gap > limit ? gap - FIRST_FRAME_STEP : 0.0;
    }

    /**
     * How early a run's frame may land, in seconds, as core's frameSlack: a
     * display frame a little before the rate's own would otherwise wait for
     * the one after it, halving the rate.
     */
    private static final double FRAME_SLACK = 0.002;

    /** A node of a running animation's tree. */
    private abstract static class Step {
        /** When the step ended, set by a step that reports it is done. */
        double end;

        /** Begins at time at, in seconds, or on the next step when at is negative. */
        abstract void start(Animator a, double at);

        /** Advances to now and reports whether the step is done; end says when it ended. */
        abstract boolean step(Animator a, double now);

        /** Shifts the start of an active step forward once if its first display frame stalled. */
        abstract void commitFirstFrame(double now, double rate);

        /** Earliest finite end time in seconds for this step, or NaN when endless. */
        abstract double deadline(double now);

        /** Releases the values it moves. */
        abstract void stop(Animator a);

        /** Gives the leaves their run, so an interruption ends it. */
        abstract void bind(Run r);

        /** Lists the values the step moves, for loops to reset. */
        abstract void values(List<Integer> out);
    }

    private Step build(Spec an) {
        switch (an.kind) {
            case TIMING:
            case SPRING:
            case DECAY:
                return new Leaf(an);
            case DELAY:
                return new Wait(seconds(an.delay));
            case SEQUENCE: {
                Seq s = new Seq();
                for (Spec c : an.steps) s.steps.add(build(c));
                return s;
            }
            case PARALLEL:
            case STAGGER: {
                Par p = new Par();
                for (int i = 0; i < an.steps.length; i++) {
                    Step st = build(an.steps[i]);
                    if (an.kind == STAGGER && i > 0) {
                        Seq s = new Seq();
                        s.steps.add(new Wait(seconds(an.delay) * i));
                        s.steps.add(st);
                        st = s;
                    }
                    p.steps.add(st);
                }
                return p;
            }
            case LOOP: {
                Loop l = new Loop(an.iterations, an.noReset);
                if (an.steps.length > 0) l.body = build(an.steps[0]);
                return l;
            }
            default:
                return new Wait(0);
        }
    }

    /** Moves one value. */
    private static final class Leaf extends Step {
        final Spec spec;
        Run run;
        ANode node;
        double from;
        double vel; // initial velocity, units per second
        double t0;
        boolean started; // has its start time
        boolean firstFrame;
        // Decay segments: a bounce starts a new one at a bound.
        double segFrom, segVel, segT0;
        boolean done;

        Leaf(Spec spec) {
            this.spec = spec;
        }

        @Override
        void bind(Run r) {
            run = r;
        }

        @Override
        void values(List<Integer> out) {
            out.add(spec.value);
        }

        @Override
        void start(Animator a, double at) {
            ANode n = a.value(spec.value);
            node = n;
            done = false;
            if (n == null) {
                done = true;
                return;
            }
            if (n.driver != null && n.driver != this) a.interrupt(n);
            n.driver = this;
            from = n.value;
            vel = n.vel;
            if (spec.kind == SPRING && spec.springVelocity != 0) vel = spec.springVelocity;
            if (spec.kind == DECAY && spec.decayVelocity != 0) vel = spec.decayVelocity;
            t0 = at;
            started = at >= 0;
            firstFrame = false;
            segFrom = from;
            segVel = vel;
            segT0 = at;
        }

        @Override
        void commitFirstFrame(double now, double rate) {
            if (!firstFrame || !started || done || now <= t0) return;
            firstFrame = false;
            double shift = firstFrameShift(t0, now, rate);
            if (shift > 0) {
                t0 += shift;
                segT0 += shift;
            }
        }

        @Override
        double deadline(double now) {
            if (done || node == null || !started) return now;
            switch (spec.kind) {
                case TIMING:
                    return t0 + seconds(spec.timingDelay) + seconds(spec.duration);
                case SPRING:
                    return now + CHECK_SECONDS;
                case DECAY: {
                    if (spec.clamp) return now + CHECK_SECONDS;
                    double k = 1 - spec.deceleration;
                    double v = Math.abs(segVel) / 1000;
                    final double restSpeed = 0.0005;
                    if (k <= 0 || v < restSpeed) return now;
                    double dt = Math.log(v / restSpeed) / k / 1000;
                    double endAt = segT0 + Math.min(Math.max(dt, 0), 60);
                    return Math.max(endAt, now);
                }
                default:
                    return now;
            }
        }

        @Override
        void stop(Animator a) {
            if (node != null && node.driver == this) {
                node.driver = null;
                node.vel = 0;
            }
        }

        @Override
        boolean step(Animator a, double now) {
            ANode n = node;
            if (done || n == null || n.driver != this) {
                // Something else took the value: the run was ended already.
                end = now;
                return true;
            }
            if (!started) {
                t0 = now;
                segT0 = now;
                started = true;
                firstFrame = true;
            } else if (now > t0) {
                firstFrame = false;
            }
            double[] r;
            switch (spec.kind) {
                case TIMING:
                    r = timing(now);
                    break;
                case SPRING:
                    r = spring(now);
                    break;
                default:
                    r = decay(now);
                    break;
            }
            boolean finished = r[2] != 0;
            end = spec.kind == TIMING ? r[3] : now;
            n.value = r[0];
            n.vel = r[1];
            a.touchNode(n.id);
            if (finished) {
                done = true;
                n.driver = null;
                n.vel = 0;
            }
            return finished;
        }

        /** Value, velocity, done (1) and end. */
        private double[] timing(double now) {
            double d = seconds(spec.duration), delay = seconds(spec.timingDelay);
            double end = t0 + delay + d;
            // Steps of a composite start at exact ends; a nanosecond's
            // slack keeps float error from costing a frame.
            if (now >= end - 1e-9) return new double[] {spec.to, 0, 1, end};
            double x = 1;
            if (d > 0) x = (now - t0 - delay) / d;
            if (x <= 0) return new double[] {from, 0, 0, end};
            return new double[] {from + (spec.to - from) * spec.easing.at(x), 0, 0, end};
        }

        /** React Native's closed-form damped spring. */
        private double[] spring(double now) {
            double k = spec.stiffness, damp = spec.damping, m = spec.mass;
            double to = spec.to;
            double t = now - t0;
            double v0 = -vel;
            double zeta = damp / (2 * Math.sqrt(k * m));
            double w0 = Math.sqrt(k / m);
            double x0 = to - from;
            double pos, v;
            if (zeta < 1) {
                double w1 = w0 * Math.sqrt(1 - zeta * zeta);
                double env = Math.exp(-zeta * w0 * t);
                double sin = Math.sin(w1 * t), cos = Math.cos(w1 * t);
                pos = to - env * ((v0 + zeta * w0 * x0) / w1 * sin + x0 * cos);
                v = zeta * w0 * env * (sin * (v0 + zeta * w0 * x0) / w1 + x0 * cos)
                        - env * (cos * (v0 + zeta * w0 * x0) - w1 * x0 * sin);
            } else {
                double env = Math.exp(-w0 * t);
                pos = to - env * (x0 + (v0 + w0 * x0) * t);
                v = env * (v0 * (t * w0 - 1) + t * x0 * w0 * w0);
            }
            final double rest = 0.001;
            if (Math.abs(v) <= rest && Math.abs(to - pos) <= rest || t > 60) return new double[] {to, 0, 1};
            return new double[] {pos, v, 0};
        }

        /** Slows the value exponentially, bouncing off or stopping at its bounds. */
        private double[] decay(double now) {
            double k = 1 - spec.deceleration; // per millisecond
            final double restSpeed = 0.0005; // units per millisecond
            double pos = 0;
            for (int i = 0; i < 16; i++) {
                double t = (now - segT0) * 1000;
                double v = segVel / 1000;
                pos = segFrom + v / k * (1 - Math.exp(-k * t));
                double speed = v * Math.exp(-k * t);
                if (spec.clamp && (pos < spec.min || pos > spec.max)) {
                    double bound = pos < spec.min ? spec.min : spec.max;
                    // When it got there: x(t) = bound.
                    double f = 1 - (bound - segFrom) * k / v;
                    if (f <= 0 || f >= 1 || spec.bounce <= 0) return new double[] {bound, 0, 1};
                    double tb = -Math.log(f) / k;
                    double hit = v * Math.exp(-k * tb);
                    segFrom = bound;
                    segVel = -hit * spec.bounce * 1000;
                    segT0 = segT0 + tb / 1000;
                    continue;
                }
                if (Math.abs(speed) < restSpeed) return new double[] {pos, 0, 1};
                return new double[] {pos, speed * 1000, 0};
            }
            return new double[] {pos, 0, 1};
        }
    }

    /** Waits. */
    private static final class Wait extends Step {
        final double d;
        double t0;
        boolean started;
        boolean firstFrame;

        Wait(double d) {
            this.d = d;
        }

        @Override
        void start(Animator a, double at) {
            t0 = at;
            started = at >= 0;
            firstFrame = false;
        }

        @Override
        void commitFirstFrame(double now, double rate) {
            if (!firstFrame || !started || now <= t0) return;
            firstFrame = false;
            double shift = firstFrameShift(t0, now, rate);
            if (shift > 0) t0 += shift;
        }

        @Override
        double deadline(double now) {
            return !started ? now : t0 + d;
        }

        @Override
        void stop(Animator a) {}

        @Override
        void bind(Run r) {}

        @Override
        void values(List<Integer> out) {}

        @Override
        boolean step(Animator a, double now) {
            if (!started) {
                t0 = now;
                started = true;
                firstFrame = true;
            } else if (now > t0) {
                firstFrame = false;
            }
            end = t0 + d;
            return now >= end - 1e-9;
        }
    }

    /** Runs its steps in turn, each from the exact end of the last. */
    private static final class Seq extends Step {
        final List<Step> steps = new ArrayList<>();
        int i;

        @Override
        void start(Animator a, double at) {
            i = 0;
            if (!steps.isEmpty()) steps.get(0).start(a, at);
        }

        @Override
        void commitFirstFrame(double now, double rate) {
            if (i < steps.size()) steps.get(i).commitFirstFrame(now, rate);
        }

        @Override
        double deadline(double now) {
            return i >= steps.size() ? now : steps.get(i).deadline(now);
        }

        @Override
        void stop(Animator a) {
            if (i < steps.size()) steps.get(i).stop(a);
        }

        @Override
        void bind(Run r) {
            for (Step st : steps) st.bind(r);
        }

        @Override
        void values(List<Integer> out) {
            for (Step st : steps) st.values(out);
        }

        @Override
        boolean step(Animator a, double now) {
            double e = now;
            while (i < steps.size()) {
                Step st = steps.get(i);
                if (!st.step(a, now)) return false;
                e = st.end;
                i++;
                if (i < steps.size()) steps.get(i).start(a, e);
            }
            end = e;
            return true;
        }
    }

    /** Runs its steps at once. */
    private static final class Par extends Step {
        final List<Step> steps = new ArrayList<>();
        boolean[] done;

        @Override
        void start(Animator a, double at) {
            done = new boolean[steps.size()];
            for (Step st : steps) st.start(a, at);
        }

        @Override
        void commitFirstFrame(double now, double rate) {
            for (int i = 0; i < steps.size(); i++) {
                if (done != null && i < done.length && !done[i]) {
                    steps.get(i).commitFirstFrame(now, rate);
                }
            }
        }

        @Override
        double deadline(double now) {
            double best = Double.NaN;
            for (int i = 0; i < steps.size(); i++) {
                if (done != null && i < done.length && done[i]) continue;
                double at = steps.get(i).deadline(now);
                if (!Double.isNaN(at) && (Double.isNaN(best) || at < best)) {
                    best = at;
                }
            }
            return best;
        }

        @Override
        void stop(Animator a) {
            for (int i = 0; i < steps.size(); i++) {
                if (!done[i]) steps.get(i).stop(a);
            }
        }

        @Override
        void bind(Run r) {
            for (Step st : steps) st.bind(r);
        }

        @Override
        void values(List<Integer> out) {
            for (Step st : steps) st.values(out);
        }

        @Override
        boolean step(Animator a, double now) {
            boolean all = true;
            double e = 0;
            for (int i = 0; i < steps.size(); i++) {
                if (done[i]) continue;
                Step st = steps.get(i);
                if (st.step(a, now)) {
                    done[i] = true;
                    e = Math.max(e, st.end);
                } else {
                    all = false;
                }
            }
            if (!all) return false;
            if (e == 0) e = now;
            end = e;
            return true;
        }
    }

    /** Runs its body again, its values put back where they started. */
    private static final class Loop extends Step {
        Step body;
        final int n;
        final boolean noReset;
        int i;
        final List<Integer> ids = new ArrayList<>();
        final List<Double> initial = new ArrayList<>();

        Loop(int n, boolean noReset) {
            this.n = n;
            this.noReset = noReset;
        }

        private void startAt(Animator a, double at) {
            if (!noReset) {
                for (int k = 0; k < ids.size(); k++) {
                    int id = ids.get(k);
                    ANode v = a.value(id);
                    if (v != null) {
                        v.value = initial.get(k);
                        a.touchNode(id);
                    }
                }
            }
            body.start(a, at);
        }

        @Override
        void commitFirstFrame(double now, double rate) {
            if (body != null) body.commitFirstFrame(now, rate);
        }

        @Override
        double deadline(double now) {
            if (n == 0 || body == null) return Double.NaN;
            return body.deadline(now);
        }

        @Override
        void start(Animator a, double at) {
            i = 0;
            if (body == null) return;
            ids.clear();
            body.values(ids);
            initial.clear();
            for (int id : ids) {
                ANode v = a.value(id);
                initial.add(v != null ? v.value : 0.0);
            }
            body.start(a, at);
        }

        @Override
        void stop(Animator a) {
            if (body != null) body.stop(a);
        }

        @Override
        void bind(Run r) {
            if (body != null) body.bind(r);
        }

        @Override
        void values(List<Integer> out) {
            if (body != null) body.values(out);
        }

        @Override
        boolean step(Animator a, double now) {
            if (body == null) {
                end = now;
                return true;
            }
            // A body that ends within this frame starts again at its end,
            // up to a bound so a zero-length body cannot spin.
            for (int k = 0; k < 64; k++) {
                if (!body.step(a, now)) return false;
                double e = body.end;
                i++;
                if (n > 0 && i >= n) {
                    end = e;
                    return true;
                }
                startAt(a, e);
                if (e >= now) return false;
            }
            return false;
        }
    }
}
