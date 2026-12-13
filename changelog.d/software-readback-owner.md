### Breaking

- Deliver pipelined software GPU readbacks and texture loads on the caller instead of the GPU worker (#4312 by @J4ck1e2000): after `SetPipelined(true)`, call `renderer.WaitIdle()` to receive callbacks rather than waiting on a channel for the worker.
