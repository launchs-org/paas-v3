// Package model は、ワークロード(アプリ)の値と規則(名前、大きさ、台数、Spec の変更、状態の説明)を持つ。
package model

import (
	"errors"
	"math"
	"regexp"
)

// InstanceType は、選べる大きさの種類。自由な数字は受け付けない。
type InstanceType struct {
	// Name は、種類の名前。
	Name string
	// CPUMillis は、CPU(1000 = 1 コア)。
	CPUMillis int
	// MemoryMB は、メモリ(MB)。
	MemoryMB int
}

// InstanceTypes は、選べる大きさ。画面の選択肢(frontend の SizePicker)と合わせる。
var InstanceTypes = []InstanceType{
	{Name: "small", CPUMillis: 250, MemoryMB: 256},
	{Name: "medium", CPUMillis: 500, MemoryMB: 512},
	{Name: "large", CPUMillis: 1000, MemoryMB: 1024},
}

// FindInstanceType は、名前から大きさを引く。
func FindInstanceType(name string) (InstanceType, bool) {
	for _, item := range InstanceTypes {
		if item.Name == name {
			return item, true
		}
	}
	return InstanceType{}, false
}

// 台数の範囲と、省いたときの大きさ。
const (
	MaxCount = 5

	// DefaultCPUMillis と DefaultMemoryMB は、省いたときの大きさ(0.25 コア、256 MB)。
	DefaultCPUMillis = 250
	DefaultMemoryMB  = 256
)

// 入力の誤り。文は利用者にそのまま見せる。
var (
	// ErrName は、名前の形が正しくないとき。
	ErrName = errors.New("名前は英小文字で始まり、英小文字・数字・- だけの 63 文字以内にしてください")
	// ErrSize は、大きさが、どの種類にも当たらないとき。
	ErrSize = errors.New("大きさは small(0.25 コア・256 MB)、medium(0.5 コア・512 MB)、large(1 コア・1024 MB)から選んでください")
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

// ValidateSize は、大きさが、選べる種類のどれかかを確かめる。
func ValidateSize(cpuMillis int, memoryMB int) error {
	for _, item := range InstanceTypes {
		if item.CPUMillis == cpuMillis && item.MemoryMB == memoryMB {
			return nil
		}
	}
	return ErrSize
}

// ValidateCount は、台数の範囲を確かめる。
func ValidateCount(count int) error {
	if count < 0 || count > MaxCount {
		return ErrCount
	}
	return nil
}

// NewShape は、大きさの種類と台数を確かめて Shape を作る。
func NewShape(cpuMillis int, memoryMB int, count int) (Shape, error) {
	if sizeError := ValidateSize(cpuMillis, memoryMB); sizeError != nil {
		return Shape{}, sizeError
	}
	if countError := ValidateCount(count); countError != nil {
		return Shape{}, countError
	}
	return Shape{CPUMillis: cpuMillis, MemoryMB: memoryMB, Count: count}, nil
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
