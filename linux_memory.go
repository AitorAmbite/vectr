//go:build linux

package main

import "os"

func init() {
	// Keep RAM footprint as low as possible on Linux (GTK4 + WebKitGTK):
	// 1. Avoid loading the full Vulkan/OpenGL/LLVM GPU driver stack for a flat 2D UI.
	setDefaultEnv("GSK_RENDERER", "cairo")
	setDefaultEnv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
	setDefaultEnv("WEBKIT_DISABLE_COMPOSITING_MODE", "1")
	// 2. Disable WebKit's bmalloc arenas and JSC JIT pools (LLInt is plenty fast for a 47 KB Vue app).
	setDefaultEnv("Malloc", "1")
	setDefaultEnv("JSC_useJIT", "0")
	// 3. Cap glibc per-thread malloc arenas on high-core-count CPUs.
	setDefaultEnv("MALLOC_ARENA_MAX", "2")
}

func setDefaultEnv(key, val string) {
	if _, exists := os.LookupEnv(key); !exists {
		_ = os.Setenv(key, val)
	}
}
