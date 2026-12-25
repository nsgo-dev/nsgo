package camera

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

// Android binary wire protocol shared between camera_androidruntime.go and
// internal/platform/android/java/dev/oneo/nsgo/CameraStream.java.
// Kept in a portable file so codec round-trips are unit-tested on every OS.
const (
	// Commands (Go -> Java over Protocol.EXT_CAMERA).
	androidCamCmdList   byte = 1
	androidCamCmdStart  byte = 2
	androidCamCmdStop   byte = 3
	androidCamCmdCredit byte = 4

	// Reports (Java -> Go over Protocol.CAMERA_REPORT).
	androidCamRepDevices byte = 1
	androidCamRepStarted byte = 2
	androidCamRepFrame   byte = 3
	androidCamRepEnded   byte = 4

	// Error codes in Android reports.
	androidCamErrOK          byte = 0
	androidCamErrUnsupported byte = 1
	androidCamErrDenied      byte = 2
	androidCamErrNotFound    byte = 3
	androidCamErrInterrupted byte = 4
	androidCamErrInvalid     byte = 5
	androidCamErrFailed      byte = 6
)

func encodeAndroidListCmd(reqID uint32) []byte {
	buf := make([]byte, 5)
	buf[0] = androidCamCmdList
	binary.BigEndian.PutUint32(buf[1:5], reqID)
	return buf
}

func encodeAndroidStartCmd(streamID, reqID uint32, o Options) []byte {
	idBytes := []byte(o.Device)
	buf := make([]byte, 0, 1+4+4+4+len(idBytes)+1+4+4+4+1)
	buf = append(buf, androidCamCmdStart)
	buf = binary.BigEndian.AppendUint32(buf, streamID)
	buf = binary.BigEndian.AppendUint32(buf, reqID)
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(idBytes)))
	buf = append(buf, idBytes...)
	buf = append(buf, byte(o.Facing))
	buf = binary.BigEndian.AppendUint32(buf, uint32(o.Width))
	buf = binary.BigEndian.AppendUint32(buf, uint32(o.Height))
	buf = binary.BigEndian.AppendUint32(buf, uint32(o.FPS))
	buf = append(buf, byte(o.Format))
	return buf
}

func encodeAndroidStopCmd(streamID uint32) []byte {
	buf := make([]byte, 5)
	buf[0] = androidCamCmdStop
	binary.BigEndian.PutUint32(buf[1:5], streamID)
	return buf
}

func encodeAndroidCreditCmd(streamID, credits uint32) []byte {
	buf := make([]byte, 9)
	buf[0] = androidCamCmdCredit
	binary.BigEndian.PutUint32(buf[1:5], streamID)
	binary.BigEndian.PutUint32(buf[5:9], credits)
	return buf
}

func mapAndroidCamError(code byte, msg string) error {
	switch code {
	case androidCamErrOK:
		return nil
	case androidCamErrUnsupported:
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrUnsupported, msg)
		}
		return ErrUnsupported
	case androidCamErrDenied:
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrDenied, msg)
		}
		return ErrDenied
	case androidCamErrNotFound:
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrNotFound, msg)
		}
		return ErrNotFound
	case androidCamErrInterrupted:
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrInterrupted, msg)
		}
		return ErrInterrupted
	case androidCamErrInvalid:
		if msg != "" {
			return fmt.Errorf("%w: %s", ErrInvalidOptions, msg)
		}
		return ErrInvalidOptions
	default:
		if msg == "" {
			msg = "camera stream failed"
		}
		return errors.New("camera: " + msg)
	}
}

type androidWireReader struct {
	b []byte
}

func (r *androidWireReader) byte() (byte, bool) {
	if len(r.b) < 1 {
		return 0, false
	}
	v := r.b[0]
	r.b = r.b[1:]
	return v, true
}

func (r *androidWireReader) u16() (uint16, bool) {
	if len(r.b) < 2 {
		return 0, false
	}
	v := binary.BigEndian.Uint16(r.b[:2])
	r.b = r.b[2:]
	return v, true
}

func (r *androidWireReader) u32() (uint32, bool) {
	if len(r.b) < 4 {
		return 0, false
	}
	v := binary.BigEndian.Uint32(r.b[:4])
	r.b = r.b[4:]
	return v, true
}

func (r *androidWireReader) u64() (uint64, bool) {
	if len(r.b) < 8 {
		return 0, false
	}
	v := binary.BigEndian.Uint64(r.b[:8])
	r.b = r.b[8:]
	return v, true
}

func (r *androidWireReader) str() (string, bool) {
	n, ok := r.u32()
	if !ok || uint64(n) > uint64(len(r.b)) {
		return "", false
	}
	s := string(r.b[:n])
	r.b = r.b[n:]
	return s, true
}

type androidDevicesReport struct {
	reqID   uint32
	errCode byte
	errMsg  string
	devices []Device
}

func decodeAndroidDevicesReport(payload []byte) (androidDevicesReport, bool) {
	r := androidWireReader{b: payload}
	op, ok := r.byte()
	if !ok || op != androidCamRepDevices {
		return androidDevicesReport{}, false
	}
	reqID, ok := r.u32()
	if !ok {
		return androidDevicesReport{}, false
	}
	errCode, ok := r.byte()
	if !ok {
		return androidDevicesReport{}, false
	}
	errMsg, ok := r.str()
	if !ok {
		return androidDevicesReport{}, false
	}
	count, ok := r.u32()
	if !ok || count > 256 {
		return androidDevicesReport{}, false
	}
	devs := make([]Device, 0, count)
	for range count {
		id, ok := r.str()
		if !ok {
			return androidDevicesReport{}, false
		}
		name, ok := r.str()
		if !ok {
			return androidDevicesReport{}, false
		}
		facing, ok := r.byte()
		if !ok {
			return androidDevicesReport{}, false
		}
		def, ok := r.byte()
		if !ok {
			return androidDevicesReport{}, false
		}
		devs = append(devs, Device{
			ID:      DeviceID(id),
			Name:    name,
			Facing:  Facing(facing),
			Default: def != 0,
		})
	}
	return androidDevicesReport{reqID: reqID, errCode: errCode, errMsg: errMsg, devices: devs}, true
}

type androidStartedReport struct {
	streamID uint32
	reqID    uint32
	errCode  byte
	errMsg   string
}

func decodeAndroidStartedReport(payload []byte) (androidStartedReport, bool) {
	r := androidWireReader{b: payload}
	op, ok := r.byte()
	if !ok || op != androidCamRepStarted {
		return androidStartedReport{}, false
	}
	streamID, ok := r.u32()
	if !ok {
		return androidStartedReport{}, false
	}
	reqID, ok := r.u32()
	if !ok {
		return androidStartedReport{}, false
	}
	errCode, ok := r.byte()
	if !ok {
		return androidStartedReport{}, false
	}
	errMsg, ok := r.str()
	if !ok {
		return androidStartedReport{}, false
	}
	return androidStartedReport{streamID: streamID, reqID: reqID, errCode: errCode, errMsg: errMsg}, true
}

type androidEndedReport struct {
	streamID uint32
	errCode  byte
	errMsg   string
}

func decodeAndroidEndedReport(payload []byte) (androidEndedReport, bool) {
	r := androidWireReader{b: payload}
	op, ok := r.byte()
	if !ok || op != androidCamRepEnded {
		return androidEndedReport{}, false
	}
	streamID, ok := r.u32()
	if !ok {
		return androidEndedReport{}, false
	}
	errCode, ok := r.byte()
	if !ok {
		return androidEndedReport{}, false
	}
	errMsg, ok := r.str()
	if !ok {
		return androidEndedReport{}, false
	}
	return androidEndedReport{streamID: streamID, errCode: errCode, errMsg: errMsg}, true
}

type androidFrameReport struct {
	streamID uint32
	frame    Frame
}

func decodeAndroidFrameReport(payload []byte) (androidFrameReport, bool) {
	r := androidWireReader{b: payload}
	op, ok := r.byte()
	if !ok || op != androidCamRepFrame {
		return androidFrameReport{}, false
	}
	streamID, ok := r.u32()
	if !ok {
		return androidFrameReport{}, false
	}
	fmtByte, ok := r.byte()
	if !ok {
		return androidFrameReport{}, false
	}
	width, ok := r.u32()
	if !ok || width == 0 || width > 65536 {
		return androidFrameReport{}, false
	}
	height, ok := r.u32()
	if !ok || height == 0 || height > 65536 {
		return androidFrameReport{}, false
	}
	rotation, ok := r.u16()
	if !ok {
		return androidFrameReport{}, false
	}
	mirrored, ok := r.byte()
	if !ok {
		return androidFrameReport{}, false
	}
	tsNs, ok := r.u64()
	if !ok {
		return androidFrameReport{}, false
	}
	planeCount, ok := r.byte()
	if !ok || planeCount > 4 {
		return androidFrameReport{}, false
	}
	planes := make([]Plane, 0, planeCount)
	for range planeCount {
		off, ok := r.u32()
		if !ok {
			return androidFrameReport{}, false
		}
		stride, ok := r.u32()
		if !ok {
			return androidFrameReport{}, false
		}
		rows, ok := r.u32()
		if !ok {
			return androidFrameReport{}, false
		}
		planes = append(planes, Plane{Offset: int(off), Stride: int(stride), Rows: int(rows)})
	}
	dataLen, ok := r.u32()
	if !ok || uint64(dataLen) > uint64(len(r.b)) {
		return androidFrameReport{}, false
	}
	data := make([]byte, dataLen)
	copy(data, r.b[:dataLen])
	stride := 0
	if len(planes) > 0 {
		stride = planes[0].Stride
	}
	return androidFrameReport{
		streamID: streamID,
		frame: Frame{
			Data:      data,
			Format:    PixelFormat(fmtByte),
			Width:     int(width),
			Height:    int(height),
			Stride:    stride,
			Planes:    planes,
			Timestamp: time.Duration(tsNs),
			Rotation:  normalizeRotation(int(rotation)),
			Mirrored:  mirrored != 0,
		},
	}, true
}
