//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

// Send independent prepares first. The reader can shape those texts concurrently, then execute dependent measures or layouts in their original order. Old runtimes execute the same operations sequentially.
func (s *surface) pageText(measures []driver.TextMeasureRequest, layouts []driver.TextLayoutRequest, sizes []driver.Size, results []driver.TextLayout) int {
	if !s.textBatchCap.Load() || s.textCache == nil {
		return 0
	}
	// Leave room for prepare records and keep both encoding cost and one reply's latency within the per-request budget.
	const chunk = 32
	total := len(measures) + len(layouts)
	for start := 0; start < total; start += chunk {
		end := min(start+chunk, total)
		seen := make(map[*preparedCacheEntry]bool)
		var pending, work []preparedText
		var indexes []int
		var prep, ops []textBatchOp
		var laid []*textLayout
		payload := 0
		for i := start; i < end; i++ {
			var text driver.PreparedText
			if measures != nil {
				text = measures[i].Prepared
			} else {
				text = layouts[i].Prepared
			}
			p, ok := text.(preparedText)
			if !ok || p.s != s || !p.ready || p.entry == nil || p.entryFailed() || (layouts != nil && p.cut) {
				if measures != nil {
					end = i
					break
				}
				continue
			}
			if measures != nil {
				if size, found := s.textCache.lookupMeasure(p.entry, measures[i].MaxWidth); found {
					sizes[i] = size
					continue
				}
			}
			id := p.entryID()
			if !seen[p.entry] && p.entryNeedsPrepare() {
				if payload+len(p.entry.key) > maxMessage/2 {
					end = i
					break
				}
				payload += len(p.entry.key)
				seen[p.entry] = true
				pending = append(pending, p)
				prep = append(prep, textBatchOp{kind: textPrepare, body: encodePrepareOpBody(id, p.entry.key)})
			}
			work = append(work, p)
			indexes = append(indexes, i)
			if measures != nil {
				ops = append(ops, textBatchOp{kind: textMeasure, body: encodeMeasureOpBody(id, measures[i].MaxWidth, p.owner)})
			} else {
				l := &textLayout{s: s, id: s.ids.Add(1), owner: p.owner}
				laid = append(laid, l)
				ops = append(ops, textBatchOp{kind: textLayoutOp, body: encodeLayoutOpBody(id, l.id, layouts[i].Size.Width, p.owner)})
			}
		}
		if len(ops) == 0 {
			if end < min(start+chunk, total) {
				return end
			}
			continue
		}
		replies, err := s.requestTextBatch(append(prep, ops...))
		if err != nil {
			if isTransientTextError(err) {
				s.textCache.mu.Lock()
				for _, p := range pending {
					p.entry.maybeOnJava = true
				}
				s.textCache.mu.Unlock()
			}
			return start
		}
		for i, p := range pending {
			if replies[i].err == nil {
				s.releaseTargets(s.textCache.commitPrepared(p.entry))
			} else {
				s.textCache.mu.Lock()
				p.entry.failed = true
				s.textCache.mu.Unlock()
			}
		}
		for j, p := range work {
			i, reply := indexes[j], replies[len(prep)+j]
			if layouts != nil {
				if reply.err == nil {
					p.fillLayoutReply(laid[j], reply.bytes())
					results[i] = laid[j]
				}
				continue
			}
			if reply.err != nil {
				return i
			}
			size, ok := parseMeasureSize(reply.bytes())
			if !ok {
				return i
			}
			sizes[i] = size
			s.textCache.recordMeasure(p.entry, measures[i].MaxWidth, size)
		}
		if end < min(start+chunk, total) {
			return end
		}
	}
	return total
}

func (s *surface) MeasureBatch(reqs []driver.TextMeasureRequest) ([]driver.Size, int) {
	sizes := make([]driver.Size, len(reqs))
	return sizes, s.pageText(reqs, nil, sizes, nil)
}

func (s *surface) LayoutBatch(reqs []driver.TextLayoutRequest) []driver.TextLayout {
	out := make([]driver.TextLayout, len(reqs))
	s.pageText(nil, reqs, nil, out)
	return out
}

func (o *overlay) MeasureBatch(reqs []driver.TextMeasureRequest) ([]driver.Size, int) {
	return o.s.MeasureBatch(reqs)
}

func (o *overlay) LayoutBatch(reqs []driver.TextLayoutRequest) []driver.TextLayout {
	return o.s.LayoutBatch(reqs)
}
