// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* Implementation of binary tree visitor
//*
//* Create by 18lii 2022-4-29
//*
//***************************************************************************

import "github.com/go-netcore/core/collection"

type location int

const (
	less   location = -1 /* 路由：小于 */
	equals location = 0  /* 路由：等于 */
	more   location = 1  /* 路由：大于 */
)

type selector int

const (
	get        selector = 4  /* 选择子：取值*/
	set_less   selector = -8 /* 选择子：赋值 */
	set_more   selector = 8
	set_equals selector = 0
	max        selector = 16
	min        selector = -16
)

type argument[T any] interface {
	get() T
}

type site[T collection.IComparer[T], TRoot INode[T, TRoot]] struct {
	pos  location
	act  selector
	root TRoot
}

type visitor[T collection.IComparer[T], TResult INode[T, TResult], TArg argument[TResult]] struct {
	locations map[location]func(*site[T, TResult], TArg) TResult /* 路由器 */
	selectors map[selector]func(*site[T, TResult], TArg) TResult /* 选择器 */
	root      TResult
}

func (t *visitor[T, TResult, TArg]) Ctor() {
	t.locations = make(map[location]func(*site[T, TResult], TArg) TResult, 3) /* 初始化路由器 */
	t.selectors = make(map[selector]func(*site[T, TResult], TArg) TResult, 8) /* 初始化选择器 */
	t.locations[less] = t.less                                                /* 绑定左树路由委托 */
	t.locations[more] = t.more                                                /* 绑定右树路由委托 */
	t.locations[equals] = t.equals                                            /* 绑定相等路由委托 */
	t.selectors[get] = t.get                                                  /* 绑定取值选择子委托 */
	t.selectors[set_less] = t.set2less                                        /* 绑定左赋值选择子委托 */
	t.selectors[set_more] = t.set2more                                        /* 绑定右赋值选择子委托 */
	t.selectors[set_equals] = t.set2equals                                    /* 绑定等赋值选择子委托 */
}

/*
<title>选择器访问方法</title>

<param name="slice">要构建为二叉树的切片</param>

<param name="arg">访问参数</param>

<returns>TResult</returns>

<description>访问site中act字段所对应的选择子委托</description>
*/
func (t *visitor[T, TResult, TArg]) visit(context *site[T, TResult], arg TArg) TResult {
	if fn, ok := t.locations[context.pos]; ok {
		return fn(context, arg)
	}
	panic("location error")
}

/*
<title>路由访问方法</title>

<param name="site">访问对象节点信息</param>

<param name="arg">访问参数</param>

<returns>TResult</returns>

<description>对左、右树的访问</description>
*/
func (t *visitor[T, TResult, TArg]) selector(context *site[T, TResult], arg TArg) TResult {
	if fn, ok := t.selectors[context.act]; ok {
		return fn(context, arg)
	}
	return context.root
}

/*
<title>左树访问方法</title>

<param name="site">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问左树，并执行site信息中的selector委托，返回site.root._less</description>
*/
func (t *visitor[T, TResult, TArg]) less(context *site[T, TResult], arg TArg) TResult {
	return t.selector(context, arg).Less() /* 返回左树 */
}

/*
<title>左树访问方法</title>

<param name="site">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问左树，并执行site信息中的selector委托，返回site.root._less</description>
*/
func (t *visitor[T, TResult, TArg]) more(context *site[T, TResult], arg TArg) TResult {
	return t.selector(context, arg).More() /* 返回右树 */
}

/*
<title>相等访问方法</title>

<param name="context">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问当前节点，并在arg参数中携带的index不为-1时，对当前节点的元素索引数组添加一个元素</description>
*/
func (t *visitor[T, TResult, TArg]) equals(context *site[T, TResult], arg TArg) TResult {
	return t.selector(context, arg) /* 返回自身 */
}

/*
<title>相等访问方法</title>

<param name="context">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问上下文中节点的值</description>
*/
func (t *visitor[T, TResult, TArg]) get(context *site[T, TResult], arg TArg) TResult {
	return context.root /* 返回自身 */
}

/*
<title>赋值访问方法</title>

<param name="context">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问参数携带的值</description>
*/
func (t *visitor[T, TResult, TArg]) set2less(context *site[T, TResult], arg TArg) TResult {
	context.root.set4less(arg.get()) /* 返回自身 */
	return context.root
}

/*
<title>赋值访问方法</title>

<param name="context">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问参数携带的值</description>
*/
func (t *visitor[T, TResult, TArg]) set2more(context *site[T, TResult], arg TArg) TResult {
	context.root.set4more(arg.get()) /* 返回自身 */
	context.root.correct()
	return context.root
}

/*
<title>赋值访问方法</title>

<param name="context">访问对象节点信息</param>

<param name="arg">参数</param>

<returns>ILinksNode[T]</returns>

<description>访问参数携带的值</description>
*/
func (t *visitor[T, TResult, TArg]) set2equals(context *site[T, TResult], arg TArg) TResult {
	if len(arg.get().Value()) > 0 {
		context.root.set4equals(arg.get().Value()[0])
	}
	return context.root
}
