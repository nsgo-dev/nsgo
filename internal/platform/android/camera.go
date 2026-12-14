package android

import "encoding/binary"

// cameraUnavailableReply synthesizes an unsupported camera report matching
// camera/android_wire.go when an older Android runtime lacks extCamera or the
// pipe write fails, so package camera callers never hang waiting for a reply.
func cameraUnavailableReply(cmd []byte) []byte {
	const (
		cmdList        byte = 1
		cmdStart       byte = 2
		repDevices     byte = 1
		repStarted     byte = 2
		errUnsupported byte = 1
	)
	if len(cmd) < 5 {
		return nil
	}
	const reason = "Android runtime does not support camera frame streaming"
	switch cmd[0] {
	case cmdList:
		reqID := binary.BigEndian.Uint32(cmd[1:5])
		buf := make([]byte, 0, 1+4+1+4+len(reason)+4)
		buf = append(buf, repDevices)
		buf = binary.BigEndian.AppendUint32(buf, reqID)
		buf = append(buf, errUnsupported)
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(reason)))
		buf = append(buf, reason...)
		buf = binary.BigEndian.AppendUint32(buf, 0)
		return buf
	case cmdStart:
		if len(cmd) < 9 {
			return nil
		}
		streamID := binary.BigEndian.Uint32(cmd[1:5])
		reqID := binary.BigEndian.Uint32(cmd[5:9])
		buf := make([]byte, 0, 1+4+4+1+4+len(reason))
		buf = append(buf, repStarted)
		buf = binary.BigEndian.AppendUint32(buf, streamID)
		buf = binary.BigEndian.AppendUint32(buf, reqID)
		buf = append(buf, errUnsupported)
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(reason)))
		buf = append(buf, reason...)
		return buf
	default:
		return nil
	}
}
