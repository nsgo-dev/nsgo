package android.view.accessibility;

public class AccessibilityNodeInfo {
    public static final class RangeInfo {
        public static final int RANGE_TYPE_FLOAT = 1;
        public final int type;
        public final float min, max, current;

        private RangeInfo(int type, float min, float max, float current) {
            this.type = type; this.min = min; this.max = max; this.current = current;
        }

        public static RangeInfo obtain(int type, float min, float max, float current) {
            return new RangeInfo(type, min, max, current);
        }
    }

    public static final class CollectionInfo {
        public static final int SELECTION_MODE_SINGLE = 1;
        public final int rowCount, columnCount, selectionMode;
        public final boolean hierarchical;

        private CollectionInfo(int rowCount, int columnCount, boolean hierarchical, int selectionMode) {
            this.rowCount = rowCount; this.columnCount = columnCount;
            this.hierarchical = hierarchical; this.selectionMode = selectionMode;
        }

        public static CollectionInfo obtain(int rowCount, int columnCount, boolean hierarchical, int selectionMode) {
            return new CollectionInfo(rowCount, columnCount, hierarchical, selectionMode);
        }
    }

    public static final class CollectionItemInfo {
        public final int rowIndex, rowSpan, columnIndex, columnSpan;
        public final boolean heading, selected;

        private CollectionItemInfo(int rowIndex, int rowSpan, int columnIndex, int columnSpan, boolean heading, boolean selected) {
            this.rowIndex = rowIndex; this.rowSpan = rowSpan;
            this.columnIndex = columnIndex; this.columnSpan = columnSpan;
            this.heading = heading; this.selected = selected;
        }

        public static CollectionItemInfo obtain(int rowIndex, int rowSpan, int columnIndex, int columnSpan, boolean heading, boolean selected) {
            return new CollectionItemInfo(rowIndex, rowSpan, columnIndex, columnSpan, heading, selected);
        }
    }

    private CharSequence className;
    private CharSequence text;
    private CharSequence stateDescription;
    private boolean checkable;
    private boolean checked;
    private boolean selected;
    private boolean enabled = true;
    private boolean clickable;
    private RangeInfo rangeInfo;
    private CollectionInfo collectionInfo;
    private CollectionItemInfo collectionItemInfo;

    public void setClassName(CharSequence c) { className = c; }
    public CharSequence getClassName() { return className; }
    public void setText(CharSequence t) { text = t; }
    public CharSequence getText() { return text; }
    public void setStateDescription(CharSequence s) { stateDescription = s; }
    public CharSequence getStateDescription() { return stateDescription; }
    public void setCheckable(boolean v) { checkable = v; }
    public boolean isCheckable() { return checkable; }
    public void setChecked(boolean v) { checked = v; }
    public boolean isChecked() { return checked; }
    public void setSelected(boolean v) { selected = v; }
    public boolean isSelected() { return selected; }
    public void setEnabled(boolean v) { enabled = v; }
    public boolean isEnabled() { return enabled; }
    public void setClickable(boolean v) { clickable = v; }
    public boolean isClickable() { return clickable; }
    public void setRangeInfo(RangeInfo r) { rangeInfo = r; }
    public RangeInfo getRangeInfo() { return rangeInfo; }
    public void setCollectionInfo(CollectionInfo c) { collectionInfo = c; }
    public CollectionInfo getCollectionInfo() { return collectionInfo; }
    public void setCollectionItemInfo(CollectionItemInfo c) { collectionItemInfo = c; }
    public CollectionItemInfo getCollectionItemInfo() { return collectionItemInfo; }
}
