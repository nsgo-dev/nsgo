package android.view.inputmethod;

public interface InputConnection {
    boolean setComposingText(CharSequence text, int newCursorPosition);
    boolean setComposingRegion(int start, int end);
    boolean finishComposingText();
    boolean commitText(CharSequence text, int newCursorPosition);
    boolean deleteSurroundingText(int beforeLength, int afterLength);
    boolean deleteSurroundingTextInCodePoints(int beforeLength, int afterLength);
    boolean endBatchEdit();
    default boolean setComposingText(CharSequence text, int newCursorPosition, TextAttribute attribute) { return setComposingText(text, newCursorPosition); }
    default boolean setComposingRegion(int start, int end, TextAttribute attribute) { return setComposingRegion(start, end); }
    default boolean commitText(CharSequence text, int newCursorPosition, TextAttribute attribute) { return commitText(text, newCursorPosition); }
    void closeConnection();
}
