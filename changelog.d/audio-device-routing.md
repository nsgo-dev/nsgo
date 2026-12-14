### Added

- Enumerate, watch, and select microphone input devices on Windows (WASAPI), Linux (PulseAudio), Android (`AudioManager` / `AudioRecord.setPreferredDevice`), and the web (`navigator.mediaDevices`), and stream bounded real-time 16-bit mono PCM via `microphone.CaptureFrom` on Web (`AudioWorklet` with `ScriptProcessorNode` fallback) and Android (#4535).
- Add audio output device enumeration (`audio.OutputDevices`, `audio.OnOutputDevicesChange`), per-stream/engine output device selection (`audio.OutputConfig.Device`, `audio.SetOutputDevice`), `audio.OutputConfig.Session`, `core.AudioSessionVoiceChat`, and mobile voice-call routing (`audio.SetOutputRoute` for speaker, earpiece, and Bluetooth on iOS and Android), along with `nsgotest` fake coverage (#4535, #4236).
