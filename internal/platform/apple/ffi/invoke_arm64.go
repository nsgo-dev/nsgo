//go:build darwin && arm64

package ffi

import (
	"math"
	"unsafe"
)

// The invoke callbacks, one per Kind (invoke.go). Each takes every
// argument register and the first 16 words of the caller's stack.

//c0:callback conv=c target=invokeWord
type invokeWordCB func(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) uintptr

func invokeWord(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) uintptr {
	r := hookOf(g0)(Args{g: [8]uintptr{g0, g1, g2, g3, g4, g5, g6, g7}, f: [8]float64{f0, f1, f2, f3, f4, f5, f6, f7}, s: [16]uintptr{s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15}, gi: 1, ng: 8})
	return r.w[0]
}

//c0:callback conv=c target=invokePair
type invokePairCB func(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) wordPair

func invokePair(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) wordPair {
	r := hookOf(g0)(Args{g: [8]uintptr{g0, g1, g2, g3, g4, g5, g6, g7}, f: [8]float64{f0, f1, f2, f3, f4, f5, f6, f7}, s: [16]uintptr{s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15}, gi: 1, ng: 8})
	return wordPair{A: r.w[0], B: r.w[1]}
}

//c0:callback conv=c target=invokeFloats
type invokeFloatsCB func(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) doublePair

func invokeFloats(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) doublePair {
	r := hookOf(g0)(Args{g: [8]uintptr{g0, g1, g2, g3, g4, g5, g6, g7}, f: [8]float64{f0, f1, f2, f3, f4, f5, f6, f7}, s: [16]uintptr{s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15}, gi: 1, ng: 8})
	return doublePair{A: math.Float64frombits(uint64(r.w[0])), B: math.Float64frombits(uint64(r.w[1]))}
}

//c0:callback conv=c target=invokeRect
type invokeRectCB func(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) CGRect

func invokeRect(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) CGRect {
	r := hookOf(g0)(Args{g: [8]uintptr{g0, g1, g2, g3, g4, g5, g6, g7}, f: [8]float64{f0, f1, f2, f3, f4, f5, f6, f7}, s: [16]uintptr{s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15}, gi: 1, ng: 8})
	return *(*CGRect)(unsafe.Pointer(&r.w))
}

//c0:callback conv=c target=invokeMemory6
type invokeMemory6CB func(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) words6

func invokeMemory6(g0, g1, g2, g3, g4, g5, g6, g7 uintptr, f0, f1, f2, f3, f4, f5, f6, f7 float64, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15 uintptr) words6 {
	r := hookOf(g0)(Args{g: [8]uintptr{g0, g1, g2, g3, g4, g5, g6, g7}, f: [8]float64{f0, f1, f2, f3, f4, f5, f6, f7}, s: [16]uintptr{s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, s10, s11, s12, s13, s14, s15}, gi: 1, ng: 8})
	return *(*words6)(unsafe.Pointer(&r.w))
}

// invokeAddr returns the invoke callback of kind.
func invokeAddr(kind Kind) uintptr {
	switch kind {
	case KindPair:
		return invokePairCBAddr()
	case KindFloats:
		return invokeFloatsCBAddr()
	case KindRect:
		return invokeRectCBAddr()
	case KindMemory6:
		return invokeMemory6CBAddr()
	}
	return invokeWordCBAddr()
}
