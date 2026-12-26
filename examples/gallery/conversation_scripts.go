package main

import "github.com/nsgo-dev/nsgo/core"

// chatModel is one of the conversation's fictional models.
type chatModel string

// weather is what a weather tool call returned.
type weather struct {
	city            string
	temp, high, low int
	condition       string
	hours           []int
}

type fileRef struct{ name, size string }

// scenario is what a turn of the conversation holds: the user's prompt with
// its attachments, then what the reply thinks and says.
type scenario struct {
	prompt string
	model  chatModel
	image  core.ImageSource
	file   *fileRef
	think  string
	say    string
}

const chatPhoto = "https://picsum.photos/seed/harbor/640/480"

// chatPhotoFile is chatPhoto as a file the user attached.
var chatPhotoFile = fileRef{"harbor.jpg", "1.2 MB"}

const chatGuide = `## Rendering a long list
A list only keeps the rows **near the viewport** alive; the rest exist as *data*. Three ideas make it fast:

1. **Windowing**: rows outside the window are not built at all.
2. **Recycling**: a row that scrolls out is reused for the one scrolling in.
3. **Measuring once**: heights are cached per item, so scrolling never lays out twice.

### What it costs
| Approach | Views | Memory |
| --- | --- | --- |
| Plain scroll view | 10,000 | 412 MB |
| Windowed list | 24 | 18 MB |

Keep per-row state in your data, never inside the row:

` + "`" + `` + "`" + `` + "`" + `go
core.List{Count: count, EstimatedSize: 76,
	Row: func(cx *core.Scope, r core.ListRow) core.Node { return photoRow(r) }}
` + "`" + `` + "`" + `` + "`" + `

> A recycled row shows another item tomorrow. Anything it remembers on its own goes with it.

- Give the list a ` + "`" + `Key` + "`" + ` so rows keep their cells as items come and go.
- Prefer fixed heights for rows you can predict.`

// scenarios are the conversation's turns, by what each shows.
var scenarios = map[string]scenario{
	"guide": {model: "Swift", prompt: "How do recycled lists stay fast? Use a table and an example.", say: chatGuide},
	"reason": {model: "Deep", prompt: "A bat and a ball cost 1.10 in total. The bat costs 1.00 more than the ball. How much is the ball?",
		think: "The quick answer is 0.10, but let me check it. If the ball were 0.10, the bat would be 1.10 and the total 1.20, which is too much. Call the ball x. Then the bat is x + 1.00, so x + x + 1.00 = 1.10, which gives 2x = 0.10 and x = 0.05. Check: 0.05 + 1.05 = 1.10, and the difference is exactly 1.00. That works.",
		say:   "The ball costs **0.05**.\n\nIf the ball is *x*, the bat is *x* + 1.00, so 2*x* + 1.00 = 1.10 and *x* = 0.05. The intuitive answer, 0.10, would make the total 1.20."},
	"search": {model: "Swift", prompt: "What changed in the latest release of the Harbor runtime?",
		say: "Harbor **4.2** shipped last week. The highlights, from the release notes and two write-ups:\n\n- A new **work-stealing scheduler** that cuts tail latency by about 30 %.\n- Configuration moved to a single `harbor.toml`; the old flags still work for one more release.\n- Cold starts are roughly **2× faster** thanks to lazy module loading.\n\nThe benchmark post notes the gains are smallest on single-core machines."},
	"weather": {model: "Swift", prompt: "Do I need a jacket in Lisbon this evening?",
		say: "It's **21°** now and drops to about **16°** after sunset, with a breeze off the river. A light jacket is a good idea for the evening."},
	"vision": {model: "Vision", prompt: "What's in this photo? And summarize the attached notes.", image: core.Src(chatPhoto), file: &fileRef{"trip-notes.pdf", "2.4 MB"},
		say: "**The photo** shows a harbor at dusk: a few moored boats, low warm light on the water and a line of buildings along the far shore.\n\n**trip-notes.pdf** (4 pages) is an itinerary:\n- Day 1: arrive, walk the old town.\n- Day 2: boat tour of the harbor, the one in your photo.\n- Day 3: museum, then the evening train back."},
	"files": {model: "Swift", prompt: "Draft the launch plan and what goes with it.",
		say: "The launch plan is ready, with the checklist and the announcement beside it."},
	"error": {model: "Swift", prompt: "Summarize this week's meeting notes.",
		say: "Here's a summary of the four meetings this week. The planning session agreed on"},
	"offline": {model: "Swift", prompt: "Remind me what we decided about the launch date."},
}

// lisbon is what the "weather" turn's tool call returned.
var lisbon = weather{city: "Lisbon", temp: 21, condition: "Partly cloudy", high: 24, low: 16, hours: []int{22, 23, 24, 23, 21, 19, 17, 16}}
