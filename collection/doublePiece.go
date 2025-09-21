// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package collection

//***************************************************************************
//* DoublePiece
//*
//* Create by 18lii 2022-4-16
//*
//* Implementation of multi-thread Binary-Search algorithm.
//* Slightly funny, for learning experiments^_^!!!
//***************************************************************************

import "sync"

// DoublePiece is a search algorithm that wastes performance, utilizing
// a set of fast search algorithms with go features to reduce search
// time complexity.
//
// It's written for fun, not so good or fast...
func DoublePiece[T IComparer[T]](t []T, predicate func(T) bool) (i []int, e []T) {
	r := make(chan int)
	c := make(chan struct{})
	h := len(t) / 2        /* 对切片长度进行整除，后边以此值对切片进行切割 */
	w := &sync.WaitGroup{} /* 完成等待句柄 */
	w.Add(4)               /* 二分数组，并从首尾搜索，故为四个任务 */

	go entry(t[:h], w, predicate, r, 0) /* 输入数组前半部分元素，起始索引为0 */
	go entry(t[h:], w, predicate, r, h) /* 输入数组后半部分元素，起始索引为切片长度除2 */

	go complete(w, c)
	for {
		select {
		case index := <-r:
			i = append(i, index)
			e = append(e, t[index])
		case <-c:
			return
		}
	}
}

func entry[T any](p []T, w *sync.WaitGroup, predicate func(T) bool, result chan int, index int) {
	//如果数组中只有一个元素，则直接返回此元素的搜索结果
	if len(p) == 1 && predicate(p[0]) {
		result <- 0 /* 推送索引至通道 */
		w.Done()    /* 完成任务通知 */
		w.Done()
	} else {
		size := len(p) /* 取切片长度 */
		//正向搜索方法，搜索长度为切片长度被2整除
		go positive(p, size, w, predicate, result, index)
		//反向搜索方法，搜索长度为切片长度1/2再减1
		go negative(p, size, w, predicate, result, index)
	}
}

// 正向搜索
func positive[T any](p []T, size int, w *sync.WaitGroup, predicate func(T) bool, r chan int, index int) {
	if size == 0 {
		w.Done()
		return
	} /* 数组为空时，直接返回 */
	for i := 0; i < size/2; i++ {
		if predicate(p[i]) {
			r <- index + i
		} /* 正向搜索时，元素索引index与i同步增加 */
	}
	w.Done()
}

// 逆向搜索
func negative[T any](p []T, size int, w *sync.WaitGroup, predicate func(T) bool, r chan int, index int) {
	if size == 0 {
		w.Done()
		return
	}
	//从切片最后一个元素的索引开始，递减，边界为整个数组长度整除2再减1，即数组2分处的前一个元素索引
	for i := size - 1; i > (size/2)-1; i-- {
		if predicate(p[i]) {
			r <- index + i
		} /* 反向搜索时，因是递减循环，所以index的值仍可与i同步增加 */
	}
	w.Done()
}

func complete(w *sync.WaitGroup, c chan struct{}) {
	w.Wait()
	c <- struct{}{}
}
