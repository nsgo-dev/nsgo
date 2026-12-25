### Changed

- Breaking: Make `gpu.Device.WriteTexture` take over its bytes without copying, so streamed frames skip a copy. (#4870)
