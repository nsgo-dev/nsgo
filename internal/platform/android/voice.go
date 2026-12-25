package android

import "strconv"

// voiceUnavailableReply synthesizes an error report for a control message sent
// to an Android runtime that cannot accept EXT_VOICE, preventing Open/Start/
// SetOutputRoute from blocking indefinitely while keeping encoding/json out of
// minimal Android binaries.
func voiceUnavailableReply(msg []byte) []byte {
	if len(msg) < 2 || msg[0] != 0x00 {
		return nil
	}
	var op string
	var id, req uint64
	p := wireJSONParser{s: string(msg[1:])}
	if !p.parseObject(func(key string) bool {
		switch key {
		case "op":
			v, ok := p.parseString()
			if ok {
				op = v
			}
			return ok
		case "id":
			v, ok := p.parseUint64()
			if ok {
				id = v
			}
			return ok
		case "req":
			v, ok := p.parseUint64()
			if ok {
				req = v
			}
			return ok
		default:
			return p.skipValue()
		}
	}) {
		return nil
	}

	var typ string
	switch op {
	case "open":
		typ = "opened"
	case "start":
		typ = "started"
	case "route":
		typ = "route_reply"
	default:
		return nil
	}

	out := make([]byte, 0, 128)
	out = append(out, 0x00)
	out = append(out, `{"type":`...)
	out = appendWireJSONString(out, typ)
	out = append(out, `,"id":`...)
	out = strconv.AppendUint(out, id, 10)
	if op == "route" {
		out = append(out, `,"req":`...)
		out = strconv.AppendUint(out, req, 10)
	}
	out = append(out, `,"error":"unavailable","detail":"Android runtime does not support EXT_VOICE"}`...)
	return out
}
