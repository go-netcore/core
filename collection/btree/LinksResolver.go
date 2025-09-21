// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package btree

//***************************************************************************
//* linksResolver
//*
//* Create by 18lii 2022-4-22
//*
//* Implementation of binary tree manager(search, attach, detach and rotate)
//
//***************************************************************************

import "github.com/go-netcore/core/collection"

const (
	attach selector = 100 /* 选择子：添加 */
	detach selector = 200 /* 选择子：移除 */
	search selector = 300 /* 选择子：搜索 */
	rotate selector = 2   /* 选择子：旋转 */
)

type linksResolver[T collection.IComparer[T]] struct {
	*visitor[T, ILinksNode[T], *arg4links[T]]
}

func (t *linksResolver[T]) Ctor(count int) {
	t.visitor = &visitor[T, ILinksNode[T], *arg4links[T]]{}
	t.visitor.Ctor()
	t.selectors[attach] = t.attach
	t.selectors[detach] = t.detach
	t.selectors[rotate] = t.rotate
	t.selectors[search] = t.search /* 绑定查询选择子委托 */
}

// Resolve 入口方法
func (t *linksResolver[T]) Resolve(context *site[T, ILinksNode[T]], data ILinksNode[T]) ILinksNode[T] {
	return t.visit(context, &arg4links[T]{data})
}

// 添加节点方法
func (t *linksResolver[T]) attach(context *site[T, ILinksNode[T]], arg *arg4links[T]) ILinksNode[T] {
	if context.root == nil {
		return arg.get()
	} else {
		pos := location(arg.get().Value()[0].CompareTo(context.root.Value()[0]))                                   /* 比较结果作为路由值 */
		ctx := &site[T, ILinksNode[T]]{pos, attach, t.visit(&site[T, ILinksNode[T]]{pos, get, context.root}, nil)} /* 声明参数，路由访问相应边的值并递归 */
		side := t.selector(ctx, arg)
		context.pos = pos
		context.act = selector(pos << 3)
		t.visit(context, &arg4links[T]{side}) /* 对当前根节点的路由方向赋值并设置其父节点 */
		side.set4parent(context.root)
		bf := context.root.get4BF()
		context.pos = location(bf >> 1)
		context.act = selector(bf ^ (bf >> 31) - (bf >> 31))
		return t.selector(context, &arg4links[T]{&node4links[T]{_value: ValueCollection[T]{}}}) /* 取平衡因子的绝对值并调用相应的委托 */
	}
}

// 移除节点方法
func (t *linksResolver[T]) detach(context *site[T, ILinksNode[T]], arg *arg4links[T]) ILinksNode[T] {
	if context.root == nil || arg == nil {
		panic("")
	}
	if arg._data.get4layer() < 0 { /* 判断参数携带的是否为移除节点 */
		side := t.visit(context, nil)
		if side == nil || context.pos == 0 { /* 搜索替换节点树的子节点为空或移除节点为叶子节点 */
			d_pos := location(context.root.Value()[0].CompareTo(context.root.Parent().Value()[0])) /* 获取要移除节点位于其父节点的方向 */
			if context.root.Parent() != nil {                                                      /* 判断替换节点是否为根节点 */
				t.visit(&site[T, ILinksNode[T]]{ /* 从替换节点的父节点中移除替换节点 */
					d_pos,
					selector(d_pos << 3),
					context.root.Parent()}, &arg4links[T]{nil})
				return context.root
			}
		} else {
			// 递归查找替换节点
			arg._data = t.detach(&site[T, ILinksNode[T]]{context.pos, get, side}, arg)
		}
	} else {
		cmp := arg._data.Value()[0].CompareTo(context.root.Value()[0]) /* 比较结果若相等，则当前context.root为要移除的节点 */
		if cmp != 0 {
			// 按比较结果访问子树
			next := t.visit(&site[T, ILinksNode[T]]{location(cmp), get, context.root}, nil)
			if next == nil {
				return nil
			} /* 返回结果为空时，节点查找失败 */
			// 返回结果不为空时，递归
			if t.detach(&site[T, ILinksNode[T]]{0, get, next}, arg) == nil {
				return nil
			}
		} else {
			s_site := &site[T, ILinksNode[T]]{0, get, context.root}
			if context.root.get4saturation() == 2 { /* 判断是否为饱和节点，饱和时，取层级最大的边 */
				if context.root.get4BF() == 0 { /* 判断两侧是否层级相同 */
					s_site.pos = -1 /* 两侧层级相同则取左侧，以满足完全二叉树的需要 */
				} else {
					s_site.pos = location(^context.root.get4BF() + 1) /* 两侧层级不同，则取层级较大的一侧 */
				}
			} else {
				s_site.pos = location(context.root.get4saturation()) /* 饱和度0即叶子节点取本身，-1为仅有左节点，1为仅有右节点 */
			}
			pos := location(^s_site.pos + 1) /* 取移除节点搜索替换值的子树方向的相反方向，即左树最大值或右树最小值 */
			p_tree := t.visit(s_site, nil)
			context.root.set4layer(-1) /* 设置为删除节点 */
			p_arg := &arg4links[T]{context.root}
			t.detach(&site[T, ILinksNode[T]]{pos, get, p_tree}, p_arg)
			p_si := location(context.root.Value()[0].CompareTo(context.root.Parent().Value()[0])) /* 取搜索替换值的开始节点的反方向 */
			if p_arg._data.Parent() != context.root {                                             /* 判断替换节点是否为移除节点的子节点 */
				p_arg._data.set4less(context.root.Less()) /* 接管移除节点的左树 */
				p_arg._data.set4more(context.root.More()) /* 接管移除节点的右树 */
				p_arg._data.correct()
				if context.root.Parent() != nil { /* 移除节点的父节点不为空，即不是根节点 */
					t.visit(&site[T, ILinksNode[T]]{ /* 将替换节点赋值给移除节点的父节点 */
						p_si, selector(p_si << 3),
						context.root.Parent()}, &arg4links[T]{p_arg._data})
				}
			} else {
				context.pos = location(^(p_arg._data.Value()[0].CompareTo(context.root.Value()[0])) + 1) /* 获取替换节点位于移除节点的反方向 */
				context.act = get
				// 获取移除节点另一侧的值并赋值给替换节点的同侧
				t.visit(&site[T, ILinksNode[T]]{
					context.pos,
					selector(context.pos << 3),
					p_arg._data}, &arg4links[T]{t.visit(context, nil)})
			}
			p_arg._data.set4parent(context.root.Parent()) /* 设置替换节点的父节点 */
			context.root = p_arg._data                    /* 将当前上下文从移除节点更改为替换节点 */
		}
	}

	bf := context.root.get4BF()     /* 获取当前上下文的平衡因子 */
	context.pos = location(bf >> 1) /* 计算选择子 */
	context.act = selector(bf ^ (bf >> 31) - (bf >> 31))
	// 访问选择器
	return t.selector(context, &arg4links[T]{&node4links[T]{_value: ValueCollection[T]{}}})
}

// 节点搜索访问方法
func (t *linksResolver[T]) search(context *site[T, ILinksNode[T]], arg *arg4links[T]) ILinksNode[T] {
	if context.root == nil {
		return context.root
	}
	pos := location(arg._data.Value()[0].CompareTo(context.root.Value()[0]))
	if pos == equals {
		return context.root
	}
	context.root = t.visit(&site[T, ILinksNode[T]]{pos, get, context.root}, arg)
	return t.visit(context, arg)
}

// 旋转节点方法
func (t *linksResolver[T]) rotate(context *site[T, ILinksNode[T]], arg *arg4links[T]) ILinksNode[T] {
	o_r := context.root          /* 旧节点，即要旋转的节点 */
	prt := context.root.Parent() /* 旧节点的父节点 */
	// 异边上下文，即与site.pos值相反的边
	d_site := &site[T, ILinksNode[T]]{^context.pos + 1, get, o_r}
	n_r := t.visit(d_site, arg)                                               /* 新节点，即与方向值相反的节点，左旋取右，右旋取左 */
	if ((^o_r.get4BF())+1)>>1 > 0 && n_r.get4BF() == ((^o_r.get4BF())+1)>>1 { /* 判新节点是否为LR、RL类型，是则旋转 */
		n_r = t.rotate(&site[T, ILinksNode[T]]{location((^o_r.get4BF() + 1) >> 1), get, n_r}, &arg4links[T]{})
	}
	if prt != nil { /* 判断父节点是否为空 */
		pos := location(o_r.Value()[0].CompareTo(prt.Value()[0]))
		// 确定旧节点处于其父节点的哪一侧，以确定新节点处于父节点的哪一侧
		site := &site[T, ILinksNode[T]]{pos, selector(pos << 3), prt}
		t.visit(site, &arg4links[T]{n_r})
	}
	n_r.set4parent(prt) /* 为新节点添加父节点 */
	// 同边上下文，即与site.pos值相同的边
	s_site := &site[T, ILinksNode[T]]{context.pos, get, n_r} /*  */
	arg._data = t.visit(s_site, arg)                         /* 访问同边侧节点，并写入arg中 */
	d_site.act = selector(d_site.pos << 3)                   /* 置位选择子：赋值 */
	d_side := t.visit(d_site, arg)                           /* 为旧节点异边赋值，即交换新旧节点的左右边，左旋：old.L= new.R；右旋：old.R = new.L */
	if d_side != nil {
		d_side.set4parent(d_site.root) /* 异边不为nil时，赋值其父节点 */
	}
	s_site.act = get            /* 置位选择子：取值 */
	n_s := t.visit(s_site, arg) /* 获取新节点的同边值 */
	if n_s != nil {             /* 判断新节点的同边是否为空 */
		n_s.set4parent(o_r) /* 新旧节点交换分支后，新节点的同边父节点等于旧节点 */
	}
	s_site.act = selector(s_site.pos << 3) /* 置位选择子：赋值 */
	arg.set_data(o_r)                      /* 值写入上下文 */
	t.visit(s_site, arg)                   /* 为新节点的同边节点赋值 */
	o_r.set4parent(n_r)
	return n_r
}
