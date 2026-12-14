### Added

- Run `gpu` compute pipelines on OpenGL 4.3+ and OpenGL ES 3.1+ on Linux (`GtkGLArea` and `gpu.NewHardwareRenderer`) and Android (`GpuView.java`), with GLSL workgroup memory zeroing, storage buffers and images, atomics, `Dispatch` and `DispatchIndirect`, `glMemoryBarrier` ordering, and `Device.ReadBuffer` (#4621 by @oneo-me).
