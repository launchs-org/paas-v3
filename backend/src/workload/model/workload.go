// Package model は、ワークロード(アプリ)の値と規則(名前、大きさ、台数、Spec の変更、状態の説明)を持つ。
package model

import (
	"errors"
	"math"
	"regexp"
)

// 大きさと台数の範囲(画面の見本と同じ)。
const (
	MinCPUMillis = 50
	MaxCPUMillis = 4000
	MinMemoryMB  = 64
	MaxMemoryMB  = 8192
	MaxCount     = 5

	// DefaultCPUMillis と DefaultMemoryMB は、省いたときの大きさ(0.25 コア、256 MB)。
	DefaultCPUMillis = 250
	DefaultMemoryMB  = 256
)

// 入力の誤り。文は利用者にそのまま見せる。
var (
	// ErrName は、名前の形が正しくないとき。
	ErrName = errors.New("名前は英小文字で始まり、英小文字・数字・- だけの 63 文字以内にしてください")
	// ErrCPU は、CPU の範囲外。
	ErrCPU = errors.New("CPU は 0.05 〜 4 コアにしてください")
	// ErrMemory は、メモリの範囲外。
	ErrMemory = errors.New("メモリは 64 〜 8192 MB にしてください")
	// ErrCount は、台数の範囲外。
	ErrCount = errors.New("台数は 0 〜 5 にしてください")
	// ErrImage は、イメージが空のとき。
	ErrImage = errors.New("イメージの名前を入れてください")
)

// ValidateName は、ワークロードなどの名前(DNS の名前の形)を確かめる。runtime と同じ決まり。
func ValidateName(name string) error {
	if len(name) > 63 || !regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`).MatchString(name) {
		return ErrName
	}
	return nil
}

// Shape は、ワークロードの大きさと台数。
type Shape struct {
	// CPUMillis は、CPU(1000 = 1 コア)。
	CPUMillis int
	// MemoryMB は、メモリ(MB)。
	MemoryMB int
	// Count は、台数。
	Count int
}

// NewShape は、範囲を確かめて Shape を作る。
func NewShape(cpuMillis int, memoryMB int, count int) (Shape, error) {
	switch {
	case cpuMillis < MinCPUMillis || cpuMillis > MaxCPUMillis:
		return Shape{}, ErrCPU
	case memoryMB < MinMemoryMB || memoryMB > MaxMemoryMB:
		return Shape{}, ErrMemory
	case count < 0 || count > MaxCount:
		return Shape{}, ErrCount
	default:
		return Shape{CPUMillis: cpuMillis, MemoryMB: memoryMB, Count: count}, nil
	}
}

// CoresToMillis は、コアの数(0.25 など)を、ミリコアにする。
func CoresToMillis(cores float64) int { return int(math.Round(cores * 1000)) }

// MillisToCores は、ミリコアを、コアの数にする。
func MillisToCores(millis int) float64 { return float64(millis) / 1000 }

// DisplayStatus は、runtime の状態を、画面に出す状態にする。
// preparing(準備中)、running(動いている)、problem(うまく動いていない)、stopped(止まっている)、deleting(削除中)。
func DisplayStatus(runtimeStatus string) string {
	switch runtimeStatus {
	case "progressing":
		return "preparing"
	case "running", "succeeded":
		return "running"
	case "degraded", "failed":
		return "problem"
	case "stopped":
		return "stopped"
	case "deleting":
		return "deleting"
	default:
		return runtimeStatus
	}
}
