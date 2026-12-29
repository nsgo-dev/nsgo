package engine

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// encodeStringMap encodes entries as a JSON object with sorted keys.
func encodeStringMap(entries map[string]string) []byte {
	if len(entries) == 0 {
		return []byte("{}")
	}
	b, _ := json.Marshal(entries)
	return b
}

// appendChange appends c to b as a line of the storage log: a JSON array,
// ["set", key, value], ["remove", key] or ["clear"], and a line feed, which
// no JSON string holds raw.
func appendChange(b []byte, c driver.StorageChange) []byte {
	var raw []byte
	switch c.Op {
	case driver.StorageSet:
		raw, _ = json.Marshal([3]string{"set", c.Key, c.Value})
	case driver.StorageRemove:
		raw, _ = json.Marshal([2]string{"remove", c.Key})
	case driver.StorageClear:
		raw = []byte(`["clear"]`)
	default:
		return b
	}
	b = append(b, raw...)
	return append(b, '\n')
}

// decodeChange returns the change a line of the storage log holds, without
// its line feed, and false when it holds none.
func decodeChange(line []byte) (driver.StorageChange, bool) {
	var fields []*string
	if err := json.Unmarshal(line, &fields); err != nil || len(fields) == 0 || fields[0] == nil {
		return driver.StorageChange{}, false
	}
	switch *fields[0] {
	case "clear":
		if len(fields) != 1 {
			return driver.StorageChange{}, false
		}
		return driver.StorageChange{Op: driver.StorageClear}, true
	case "remove":
		if len(fields) != 2 || fields[1] == nil {
			return driver.StorageChange{}, false
		}
		return driver.StorageChange{Op: driver.StorageRemove, Key: *fields[1]}, true
	case "set":
		if len(fields) != 3 || fields[1] == nil || fields[2] == nil {
			return driver.StorageChange{}, false
		}
		return driver.StorageChange{Op: driver.StorageSet, Key: *fields[1], Value: *fields[2]}, true
	default:
		return driver.StorageChange{}, false
	}
}

// replayLog applies the whole changes log holds to entries, when not nil,
// skipping a complete line that is not a whole change and stopping at a
// final line without its line feed, a torn append. It returns the bytes of
// the log through its last complete line and whether a complete line was
// not a whole change.
func replayLog(entries map[string]string, log []byte) (int64, bool) {
	var end int64
	damaged := false
	for {
		i := bytes.IndexByte(log[end:], '\n')
		if i < 0 {
			break
		}
		next := end + int64(i) + 1
		c, ok := decodeChange(log[end : end+int64(i)])
		if !ok {
			damaged = true
		} else if entries != nil {
			applyChange(entries, c)
		}
		end = next
	}
	return end, damaged
}

// wholeLogLines returns log's complete lines that are whole changes,
// dropping any damaged line and a trailing torn line.
func wholeLogLines(log []byte) []byte {
	var valid []byte
	for start := 0; ; {
		i := bytes.IndexByte(log[start:], '\n')
		if i < 0 {
			return valid
		}
		end := start + i + 1
		if _, ok := decodeChange(log[start : end-1]); ok {
			valid = append(valid, log[start:end]...)
		}
		start = end
	}
}

func applyChange(entries map[string]string, c driver.StorageChange) {
	switch c.Op {
	case driver.StorageSet:
		entries[c.Key] = c.Value
	case driver.StorageRemove:
		delete(entries, c.Key)
	case driver.StorageClear:
		clear(entries)
	}
}

var errInvalidStorageJSON = errors.New("invalid storage JSON")

// decodeStringMap decodes a JSON object (or null) of string values into a map.
func decodeStringMap(data []byte) (map[string]string, error) {
	var raw map[string]*string
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if v == nil {
			return nil, errInvalidStorageJSON
		}
		out[k] = *v
	}
	return out, nil
}
