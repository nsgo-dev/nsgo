### Fixed

- Allow `gpu.NewSoftwareRenderer` pipelines with storage buffers or storage textures and an attached `PipelineCache` to compile on Linux, Android and other targets whose linked shader translators target GLSL 3.30 or GLSL ES 3.00 (#3686 by @houko).
