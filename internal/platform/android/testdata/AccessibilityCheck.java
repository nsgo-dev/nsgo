package dev.oneo.nsgo;

import java.io.DataInputStream;
import java.io.IOException;
import java.util.Objects;

/** Verifies Accessibility.describe on the JVM using the exact spoken word arrays encoded by Go's writeDirection for English and Simplified Chinese. */
public final class AccessibilityCheck {
    public static void main(String[] args) throws IOException {
        DataInputStream in = new DataInputStream(System.in);
        String[] en = readDirectionWords(in);
        String[] zh = readDirectionWords(in);

        // 1. All 11 NSH 0.4.0 roles in English and Simplified Chinese.
        checkRole(Protocol.ROLE_LISTBOX, false, null, "list box", false, false, en);
        checkRole(Protocol.ROLE_LISTBOX, false, null, "列表框", false, false, zh);

        checkRole(Protocol.ROLE_OPTION, false, null, "option", false, false, en);
        checkRole(Protocol.ROLE_OPTION, false, null, "选项", false, false, zh);

        // Combobox: view trigger vs editable InputField.
        checkRole(Protocol.ROLE_COMBOBOX, false, null, "combo box", false, false, en);
        checkRole(Protocol.ROLE_COMBOBOX, false, null, "组合框", false, false, zh);
        checkRole(Protocol.ROLE_COMBOBOX, true, "android.widget.EditText", "combo box", false, false, en);
        checkRole(Protocol.ROLE_COMBOBOX, true, "android.widget.EditText", "组合框", false, false, zh);

        checkRole(Protocol.ROLE_GROUP, false, null, "group", false, false, en);
        checkRole(Protocol.ROLE_GROUP, false, null, "分组", false, false, zh);

        checkRole(Protocol.ROLE_REGION, false, null, "region", false, false, en);
        checkRole(Protocol.ROLE_REGION, false, null, "区域", false, false, zh);

        checkRole(Protocol.ROLE_NAVIGATION, false, null, "navigation", false, false, en);
        checkRole(Protocol.ROLE_NAVIGATION, false, null, "导航", false, false, zh);

        checkRole(Protocol.ROLE_TREE, false, null, "tree", false, false, en);
        checkRole(Protocol.ROLE_TREE, false, null, "树形视图", false, false, zh);

        checkRole(Protocol.ROLE_TREE_ITEM, false, null, "tree item", false, false, en);
        checkRole(Protocol.ROLE_TREE_ITEM, false, null, "树形项", false, false, zh);

        checkRole(Protocol.ROLE_TOOLBAR, false, null, "toolbar", false, false, en);
        checkRole(Protocol.ROLE_TOOLBAR, false, null, "工具栏", false, false, zh);

        // Checkable menu items keep CheckBox/RadioButton classes and localized "menu item" role descriptions.
        checkRole(Protocol.ROLE_MENU_ITEM_CHECKBOX, false, "android.widget.CheckBox", "menu item", false, true, en);
        checkRole(Protocol.ROLE_MENU_ITEM_CHECKBOX, false, "android.widget.CheckBox", "菜单项", false, true, zh);
        checkRole(Protocol.ROLE_MENU_ITEM_RADIO, false, "android.widget.RadioButton", "menu item", false, true, en);
        checkRole(Protocol.ROLE_MENU_ITEM_RADIO, false, "android.widget.RadioButton", "菜单项", false, true, zh);

        // 2. Checked, unchecked, and mixed states on menuitemcheckbox and menuitemradio.
        Accessibility.Description cbChecked = describe(
                Protocol.ROLE_MENU_ITEM_CHECKBOX, false, true, false, false, false, false, false, "", en);
        assertEq("cbChecked.checkable", true, cbChecked.checkable);
        assertEq("cbChecked.checked", true, cbChecked.checked);
        assertEq("cbChecked.state", null, cbChecked.stateDescription);

        Accessibility.Description cbMixedEn = describe(
                Protocol.ROLE_MENU_ITEM_CHECKBOX, false, true, true, false, false, false, false, "", en);
        assertEq("cbMixedEn.checked", false, cbMixedEn.checked);
        assertEq("cbMixedEn.state", "partially checked", cbMixedEn.stateDescription);

        Accessibility.Description cbMixedZh = describe(
                Protocol.ROLE_MENU_ITEM_CHECKBOX, false, true, true, false, false, false, false, "", zh);
        assertEq("cbMixedZh.state", "部分选中", cbMixedZh.stateDescription);

        Accessibility.Description radioChecked = describe(
                Protocol.ROLE_MENU_ITEM_RADIO, false, true, false, false, false, false, false, "", en);
        assertEq("radioChecked.checkable", true, radioChecked.checkable);
        assertEq("radioChecked.checked", true, radioChecked.checked);

        Accessibility.Description radioUnchecked = describe(
                Protocol.ROLE_MENU_ITEM_RADIO, false, false, false, false, false, false, false, "", en);
        assertEq("radioUnchecked.checkable", true, radioUnchecked.checkable);
        assertEq("radioUnchecked.checked", false, radioUnchecked.checked);

        // 3. Pressed and Busy states individually and combined.
        Accessibility.Description pressedEn = describe(
                Protocol.ROLE_BUTTON, false, false, false, true, false, false, false, "", en);
        assertEq("pressedEn.className", "android.widget.Button", pressedEn.className);
        assertEq("pressedEn.state", "pressed", pressedEn.stateDescription);

        Accessibility.Description pressedZh = describe(
                Protocol.ROLE_BUTTON, false, false, false, true, false, false, false, "", zh);
        assertEq("pressedZh.state", "已按下", pressedZh.stateDescription);

        Accessibility.Description notPressed = describe(
                Protocol.ROLE_BUTTON, false, false, false, false, false, false, false, "", en);
        assertEq("notPressed.state", null, notPressed.stateDescription);

        Accessibility.Description busyEn = describe(
                Protocol.ROLE_REGION, false, false, false, false, true, false, false, "", en);
        assertEq("busyEn.role", "region", busyEn.roleDescription);
        assertEq("busyEn.state", "busy", busyEn.stateDescription);

        Accessibility.Description busyZh = describe(
                Protocol.ROLE_REGION, false, false, false, false, true, false, false, "", zh);
        assertEq("busyZh.role", "区域", busyZh.roleDescription);
        assertEq("busyZh.state", "忙碌", busyZh.stateDescription);

        Accessibility.Description combinedEn = describe(
                Protocol.ROLE_COMBOBOX, false, false, false, true, true, true, true, "Apple", en);
        assertEq("combinedEn.role", "combo box", combinedEn.roleDescription);
        assertEq("combinedEn.state", "pressed, expanded, busy, Apple", combinedEn.stateDescription);

        Accessibility.Description combinedZh = describe(
                Protocol.ROLE_COMBOBOX, false, false, false, true, true, true, false, "苹果", zh);
        assertEq("combinedZh.role", "组合框", combinedZh.roleDescription);
        assertEq("combinedZh.state", "已按下，已收起，忙碌，苹果", combinedZh.stateDescription);

        // 4. Main's spin button, heading level and nested level, folded into describe.
        checkRole(Protocol.ROLE_SPIN_BUTTON, false, null, "spin button", false, false, en);
        checkRole(Protocol.ROLE_SPIN_BUTTON, true, "android.widget.EditText", "微调按钮", false, false, zh);
        Accessibility.Description spin = Accessibility.describe(
                Protocol.ROLE_SPIN_BUTTON, true, "3", false, false, false, false, false, false, 0, "3", en);
        assertEq("spin.state", null, spin.stateDescription);
        Accessibility.Description spinText = Accessibility.describe(
                Protocol.ROLE_SPIN_BUTTON, true, "3", false, false, false, false, false, false, 0, "3 of 10", en);
        assertEq("spinText.state", "3 of 10", spinText.stateDescription);

        Accessibility.Description headingEn = Accessibility.describe(
                Protocol.ROLE_HEADER, false, null, false, false, false, false, false, false, 2, "", en);
        assertEq("headingEn.heading", true, headingEn.heading);
        assertEq("headingEn.role", "heading level 2", headingEn.roleDescription);
        assertEq("headingEn.state", null, headingEn.stateDescription);
        Accessibility.Description headingZh = Accessibility.describe(
                Protocol.ROLE_HEADER, false, null, false, false, false, false, false, false, 3, "", zh);
        assertEq("headingZh.role", "3 级标题", headingZh.roleDescription);
        Accessibility.Description plainHeading = Accessibility.describe(
                Protocol.ROLE_HEADER, false, null, false, false, false, false, false, false, 0, "", en);
        assertEq("plainHeading.role", null, plainHeading.roleDescription);

        Accessibility.Description treeItem = Accessibility.describe(
                Protocol.ROLE_TREE_ITEM, false, null, false, false, false, false, true, true, 2, "", en);
        assertEq("treeItem.role", "tree item", treeItem.roleDescription);
        assertEq("treeItem.state", "level 2, expanded", treeItem.stateDescription);
        Accessibility.Description treeItemZh = Accessibility.describe(
                Protocol.ROLE_TREE_ITEM, false, null, false, false, true, false, true, false, 1, "", zh);
        assertEq("treeItemZh.state", "已按下，第 1 级，已收起", treeItemZh.stateDescription);

        // 5. AccessibilityCurrent states individually and combined with other states.
        int[] currentKinds = {
            Protocol.CURRENT_TRUE, Protocol.CURRENT_PAGE, Protocol.CURRENT_STEP,
            Protocol.CURRENT_LOCATION, Protocol.CURRENT_DATE, Protocol.CURRENT_TIME,
        };
        String[] wantCurrentEn = {
            "current", "current page", "current step", "current location", "current date", "current time",
        };
        String[] wantCurrentZh = {
            "当前", "当前页面", "当前步骤", "当前位置", "当前日期", "当前时间",
        };
        for (int i = 0; i < currentKinds.length; i++) {
            Accessibility.Description curEn = Accessibility.describe(
                    Protocol.ROLE_LINK, false, null, false, false, false, false, false, false, 0, currentKinds[i], "", en);
            assertEq("curEn[" + i + "].role", "link", curEn.roleDescription);
            assertEq("curEn[" + i + "].state", wantCurrentEn[i], curEn.stateDescription);

            Accessibility.Description curZh = Accessibility.describe(
                    Protocol.ROLE_LINK, false, null, false, false, false, false, false, false, 0, currentKinds[i], "", zh);
            assertEq("curZh[" + i + "].role", "链接", curZh.roleDescription);
            assertEq("curZh[" + i + "].state", wantCurrentZh[i], curZh.stateDescription);
        }
        Accessibility.Description curWithValue = Accessibility.describe(
                Protocol.ROLE_BUTTON, false, null, false, false, false, true, false, false, 0, Protocol.CURRENT_STEP, "Step 2 of 4", en);
        assertEq("curWithValue.state", "busy, current step, Step 2 of 4", curWithValue.stateDescription);

        // 6. Empty spoken array (before ItemDirection arrives) stays null-safe.
        Accessibility.Description beforeDirection = Accessibility.describe(
                Protocol.ROLE_TREE_ITEM, false, null, false, false, true, true, true, true, 0, Protocol.CURRENT_PAGE, "", new String[0]);
        assertEq("beforeDirection.role", null, beforeDirection.roleDescription);
        assertEq("beforeDirection.state", null, beforeDirection.stateDescription);

        // 7. CollectionInfo and CollectionItemInfo mapping from ViewProps.Position.
        Accessibility.Collection treeGrid = Accessibility.collection(Protocol.ROLE_TREE_GRID, 42, 0, 3);
        assertEq("treeGrid.rowCount", 42, treeGrid.rowCount);
        assertEq("treeGrid.columnCount", 3, treeGrid.columnCount);
        assertEq("treeGrid.hierarchical", true, treeGrid.hierarchical);

        Accessibility.Collection plainTable = Accessibility.collection(Protocol.ROLE_TABLE, 10, 0, 0);
        assertEq("plainTable.rowCount", 10, plainTable.rowCount);
        assertEq("plainTable.columnCount", 1, plainTable.columnCount);
        assertEq("plainTable.hierarchical", false, plainTable.hierarchical);

        Accessibility.Collection listboxInferred = Accessibility.collection(Protocol.ROLE_LISTBOX, 0, 8, 1);
        assertEq("listboxInferred.rowCount", 8, listboxInferred.rowCount);
        assertEq("listboxInferred.columnCount", 1, listboxInferred.columnCount);
        assertEq("listboxInferred.hierarchical", false, listboxInferred.hierarchical);

        Accessibility.Collection treeInferred = Accessibility.collection(Protocol.ROLE_TREE, 0, 5, 1);
        assertEq("treeInferred.rowCount", 5, treeInferred.rowCount);
        assertEq("treeInferred.hierarchical", true, treeInferred.hierarchical);

        assertEq("no collection when unset", null, Accessibility.collection(Protocol.ROLE_TABLE, 0, 0, 2));
        assertEq("non-collection ignores inferred setSize", null, Accessibility.collection(Protocol.ROLE_GROUP, 0, 5, 1));

        Accessibility.CollectionItem rowItem = Accessibility.collectionItem(Protocol.ROLE_ROW, 5, 0, 2, 2, true);
        assertEq("rowItem.rowIndex", 4, rowItem.rowIndex);
        assertEq("rowItem.columnIndex", 0, rowItem.columnIndex);
        assertEq("rowItem.heading", false, rowItem.heading);
        assertEq("rowItem.selected", true, rowItem.selected);

        Accessibility.CollectionItem rowHeader = Accessibility.collectionItem(Protocol.ROLE_ROW_HEADER, 0, 5, 0, 0, false);
        assertEq("rowHeader.rowIndex", 4, rowHeader.rowIndex);
        assertEq("rowHeader.columnIndex", 0, rowHeader.columnIndex);
        assertEq("rowHeader.heading", true, rowHeader.heading);

        Accessibility.CollectionItem dataCell = Accessibility.collectionItem(Protocol.ROLE_CELL, 0, 5, 2, 0, false);
        assertEq("dataCell.rowIndex", 4, dataCell.rowIndex);
        assertEq("dataCell.columnIndex", 2, dataCell.columnIndex);
        assertEq("dataCell.heading", false, dataCell.heading);

        Accessibility.CollectionItem optionItem = Accessibility.collectionItem(Protocol.ROLE_OPTION, 0, 0, 0, 3, true);
        assertEq("optionItem.rowIndex", 2, optionItem.rowIndex);
        assertEq("optionItem.columnIndex", 0, optionItem.columnIndex);
        assertEq("optionItem.selected", true, optionItem.selected);

        assertEq("unset item", null, Accessibility.collectionItem(Protocol.ROLE_CELL, 0, 0, 1, 0, false));
    }

    private static String[] readDirectionWords(DataInputStream in) throws IOException {
        in.readUnsignedByte(); // RTL flag
        int n = in.readInt();
        String[] words = new String[n];
        for (int i = 0; i < n; i++) {
            words[i] = Protocol.readString(in);
        }
        Protocol.readString(in); // forced language tag
        return words;
    }

    private static void checkRole(int role, boolean isField, String wantClass, String wantRole,
            boolean wantHeading, boolean wantCheckable, String[] spoken) {
        Accessibility.Description d = describe(role, isField, false, false, false, false, false, false, "", spoken);
        assertEq("role " + role + " className", wantClass, d.className);
        assertEq("role " + role + " roleDescription", wantRole, d.roleDescription);
        assertEq("role " + role + " heading", wantHeading, d.heading);
        assertEq("role " + role + " checkable", wantCheckable, d.checkable);
    }

    /** Describes a node with no input text and no level, as most roles are. */
    private static Accessibility.Description describe(int role, boolean isField, boolean checked, boolean mixed,
            boolean pressed, boolean busy, boolean expandable, boolean expanded, String valueText, String[] spoken) {
        return Accessibility.describe(role, isField, null, checked, mixed, pressed, busy, expandable, expanded, 0, valueText, spoken);
    }

    private static void assertEq(String label, Object want, Object got) {
        if (!Objects.equals(want, got)) {
            throw new AssertionError(label + ": got " + got + ", want " + want);
        }
    }
}
