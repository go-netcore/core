// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package btree

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

var treeBenchmarkSink uint64

func benchmarkTreeValues(size int) []linksTreeItem {
	values := make([]linksTreeItem, size)
	for index := range values {
		values[index] = linksTreeItem(index)
	}
	random := rand.New(rand.NewSource(int64(size) + 20261210))
	random.Shuffle(len(values), func(i, j int) {
		values[i], values[j] = values[j], values[i]
	})
	return values
}

func benchmarkTreePair(values []linksTreeItem) (ILinksTree[linksTreeItem], ISliceTree[linksTreeItem]) {
	builder := BinaryTreeBuilder[linksTreeItem]()
	builder.AddRange(values)
	provider := builder.Build()
	return provider.GetLinksTree(), provider.GetSliceTree()
}

func BenchmarkTreeBuild(b *testing.B) {
	for _, size := range []int{1_000, 10_000, 100_000} {
		values := benchmarkTreeValues(size)
		b.Run(fmt.Sprintf("size=%d/LinksTree", size), func(b *testing.B) {
			b.ReportAllocs()
			for iteration := 0; iteration < b.N; iteration++ {
				builder := BinaryTreeBuilder[linksTreeItem]()
				builder.AddRange(values)
				treeBenchmarkSink += uint64(builder.Build().GetLinksTree().Count())
			}
		})
		b.Run(fmt.Sprintf("size=%d/SliceTree", size), func(b *testing.B) {
			b.ReportAllocs()
			for iteration := 0; iteration < b.N; iteration++ {
				builder := BinaryTreeBuilder[linksTreeItem]()
				builder.AddRange(values)
				treeBenchmarkSink += uint64(builder.Build().GetSliceTree().Count())
			}
		})
	}
}

func BenchmarkTreeSearch100K(b *testing.B) {
	const size = 100_000
	values := benchmarkTreeValues(size)
	links, slice := benchmarkTreePair(values)
	nativeMap := make(map[linksTreeItem]struct{}, size)
	for _, value := range values {
		nativeMap[value] = struct{}{}
	}
	sorted := append([]linksTreeItem(nil), values...)
	slices.Sort(sorted)
	random := rand.New(rand.NewSource(size + 7))
	keys := make([]linksTreeItem, 4096)
	for index := range keys {
		keys[index] = values[random.Intn(len(values))]
	}

	b.Run("LinksTree.Contains", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			if links.Contains(keys[iteration&(len(keys)-1)]) {
				treeBenchmarkSink++
			}
		}
	})
	b.Run("SliceTree.Contains", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			if slice.Contains(keys[iteration&(len(keys)-1)]) {
				treeBenchmarkSink++
			}
		}
	})
	b.Run("SliceTree.IndexOf", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			index := slice.IndexOf(keys[iteration&(len(keys)-1)])
			if index >= 0 {
				treeBenchmarkSink += uint64(index + 1)
			}
		}
	})
	b.Run("SliceTree.Search", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			treeBenchmarkSink += uint64(len(slice.Search(keys[iteration&(len(keys)-1)])))
		}
	})
	b.Run("NativeMap", func(b *testing.B) {
		for iteration := 0; iteration < b.N; iteration++ {
			if _, ok := nativeMap[keys[iteration&(len(keys)-1)]]; ok {
				treeBenchmarkSink++
			}
		}
	})
	b.Run("SortedSlice", func(b *testing.B) {
		for iteration := 0; iteration < b.N; iteration++ {
			if _, ok := slices.BinarySearch(sorted, keys[iteration&(len(keys)-1)]); ok {
				treeBenchmarkSink++
			}
		}
	})
}

func BenchmarkTreeGetSliceTree100K(b *testing.B) {
	const size = 100_000
	values := benchmarkTreeValues(size)
	builder := BinaryTreeBuilder[linksTreeItem]()
	builder.AddRange(values)
	provider := builder.Build()
	provider.GetLinksTree()

	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		treeBenchmarkSink += uint64(provider.GetSliceTree().Count())
	}
}

func BenchmarkTreeMutation100K(b *testing.B) {
	const size = 100_000
	values := benchmarkTreeValues(size)

	b.Run("LinksTree.AddRemove", func(b *testing.B) {
		links, _ := benchmarkTreePair(values)
		b.ReportAllocs()
		b.ResetTimer()
		for iteration := 0; iteration < b.N; iteration++ {
			value := linksTreeItem(size + iteration%1024)
			links.Add(value)
			if !links.Remove(value) {
				b.Fatalf("failed to remove value %d", value)
			}
		}
	})
	b.Run("NativeMap.AddDelete", func(b *testing.B) {
		nativeMap := make(map[linksTreeItem]struct{}, size)
		for _, value := range values {
			nativeMap[value] = struct{}{}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for iteration := 0; iteration < b.N; iteration++ {
			value := linksTreeItem(size + iteration%1024)
			nativeMap[value] = struct{}{}
			delete(nativeMap, value)
		}
	})
}

func BenchmarkTreeTraversal100K(b *testing.B) {
	const size = 100_000
	values := benchmarkTreeValues(size)
	links, slice := benchmarkTreePair(values)

	b.Run("LinksTree.ToArray", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			treeBenchmarkSink += uint64(len(links.ToArray()))
		}
	})
	b.Run("SliceTree.ToArray", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			treeBenchmarkSink += uint64(len(slice.ToArray()))
		}
	})
	b.Run("LinksTree.ToValues", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			treeBenchmarkSink += uint64(len(links.ToValues()))
		}
	})
	b.Run("SliceTree.ToValues", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			treeBenchmarkSink += uint64(len(slice.ToValues()))
		}
	})
	b.Run("LinksTree.Enumerator", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			enumerator := links.GetEnumerator()
			for enumerator.MoveNext() {
				treeBenchmarkSink += uint64(len(enumerator.Current()))
			}
		}
	})
	b.Run("SliceTree.Enumerator", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			enumerator := slice.GetEnumerator()
			for enumerator.MoveNext() {
				treeBenchmarkSink += uint64(len(enumerator.Current()))
			}
		}
	})
}
