// The Android list frame-pacing case on NSH: the same 1,000 variable-height rows and look as the NSGo app (../nsgo/main.go).
import { List, mount, Text, View } from "nsh";
import { Window } from "nsh/desktop";

const clauses = [
  "Recycled rows change line count dynamically as items scroll into the viewport.",
  "Fast flings and immediate direction reversals stress layout measurement, text shaping, and native view reuse.",
  "Android 60 Hz and 120 Hz frame pacing depends on keeping Go commits, pipe IPC, Java UI work, and GPU submission within one vsync.",
  "Variable-height text paragraphs avoid uniform slot geometry and require accurate prefix-sum height updates.",
  "Comparing NSGo against native RecyclerView and NSH isolates engine, IPC, and platform rendering overhead.",
  "Consistent datasets allow reproducible P50, P95, and P99 frame-interval and jank checks across hardware profiles.",
];

// Row i's paragraph: 1 to 6 clauses, rotating through the list.
function body(i: number): string {
  const n = (i % clauses.length) + 1;
  const parts: string[] = [];
  for (let j = 0; j < n; j++) parts.push(clauses[(i + j) % clauses.length]);
  return parts.join(" ");
}

const rows = Array.from({ length: 1000 }, (_, i) => i);

function App() {
  return (
    <List
      each={rows}
      estimatedItemSize={88}
      contentStyle={{ paddingHorizontal: 16, paddingVertical: 12, gap: 8 }}
      style={{ flex: 1, backgroundColor: "#f8fafc" }}
    >
      {(row) => (
        <View
          style={{
            padding: 12,
            gap: 4,
            borderRadius: 10,
            backgroundColor: "#ffffff",
            borderWidth: 1,
            borderColor: "#e2e8f0",
          }}
        >
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
            <Text style={{ fontSize: 15, fontWeight: "600", color: "#0f172a" }}>Row {row()}</Text>
            <Text style={{ fontSize: 12, color: "#64748b" }}>{(row() % clauses.length) + 1} clauses</Text>
          </View>
          <Text style={{ fontSize: 14, lineHeight: 20, color: "#334155" }}>{body(row())}</Text>
        </View>
      )}
    </List>
  );
}

mount(() => <Window id="main">{App}</Window>);
