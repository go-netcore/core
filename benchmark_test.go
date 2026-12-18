// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

import "testing"

// benchmarkPointerTarget 用于比较泛型反射构造与直接构造的指针类型开销。
type benchmarkPointerTarget struct {
	number int
	text   string
}

func (t *benchmarkPointerTarget) Ctor_(number int, text string) {
	t.number = number
	t.text = text
}

// benchmarkValueTarget 用于比较值类型构造路径。
type benchmarkValueTarget struct {
	number int
}

func (t *benchmarkValueTarget) Ctor1(number int) {
	t.number = number
}

type benchmarkInterfaceArgument interface {
	benchmarkMarker()
}

type benchmarkInterfaceValue struct{}

func (*benchmarkInterfaceValue) benchmarkMarker() {}

// benchmarkInterfaceTarget 模拟迁移中常见的“构造器参数为接口”场景。
type benchmarkInterfaceTarget struct {
	value benchmarkInterfaceArgument
}

func (t *benchmarkInterfaceTarget) Ctor_(value benchmarkInterfaceArgument) {
	t.value = value
}

var (
	benchmarkPointerSink         *benchmarkPointerTarget
	benchmarkValueSink           benchmarkValueTarget
	benchmarkInterfaceSink       *benchmarkInterfaceTarget
	benchmarkInterfaceValueValue = &benchmarkInterfaceValue{}
)

func BenchmarkNewPointer(b *testing.B) {
	b.Run("reflection", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkPointerSink = New[*benchmarkPointerTarget](i, "value")
			if benchmarkPointerSink.number != i {
				b.Fatal("reflection constructor returned an unexpected value")
			}
		}
	})
	b.Run("direct", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			target := &benchmarkPointerTarget{}
			target.Ctor_(i, "value")
			benchmarkPointerSink = target
			if benchmarkPointerSink.number != i {
				b.Fatal("direct constructor returned an unexpected value")
			}
		}
	})
}

func BenchmarkNewValue(b *testing.B) {
	b.Run("reflection", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkValueSink = New[benchmarkValueTarget](i)
			if benchmarkValueSink.number != i {
				b.Fatal("reflection constructor returned an unexpected value")
			}
		}
	})
	b.Run("direct", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			target := benchmarkValueTarget{}
			target.Ctor1(i)
			benchmarkValueSink = target
			if benchmarkValueSink.number != i {
				b.Fatal("direct constructor returned an unexpected value")
			}
		}
	})
}

func BenchmarkNewInterfaceArgument(b *testing.B) {
	b.Run("reflection", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			benchmarkInterfaceSink = New[*benchmarkInterfaceTarget](benchmarkInterfaceValueValue)
			if benchmarkInterfaceSink.value != benchmarkInterfaceValueValue {
				b.Fatal("reflection constructor returned an unexpected value")
			}
		}
	})
	b.Run("direct", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			target := &benchmarkInterfaceTarget{}
			target.Ctor_(benchmarkInterfaceValueValue)
			benchmarkInterfaceSink = target
			if benchmarkInterfaceSink.value != benchmarkInterfaceValueValue {
				b.Fatal("direct constructor returned an unexpected value")
			}
		}
	})
}
