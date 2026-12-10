# GO-NETCORE 集合组件

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/collection.svg)](https://pkg.go.dev/github.com/go-netcore/core/collection)

中文 | [English](README_EN.md)

## 文档

* [API 参考](https://pkg.go.dev/github.com/go-netcore/core/collection)

## 规范与实现

* `IEnumerable[T]`、`IEnumerator[T]`：集合遍历规范。
* `ICollection[T]`、`IList[T]`：可变集合规范。
* `IComparer[T]`：元素自身的比较与哈希规范。
* `IEqualityComparer[T]`：第三人称相等比较规范。
* `List[T]`：基于切片的 `IList[T]` 默认实现，提供添加、删除、筛选、排序和集合运算。
* `ReadonlyCollection[T]`：只读视图；`List.AsReadOnly()` 会复制元素，避免外部修改影响列表。

`List[T]` 优先提供统一的集合接口，不是所有场景都比原生切片更快。高频、热点路径应通过基准测试决定是否直接使用切片。

### btree 可用性

`collection/btree` 当前为**受控可用**，尚非生产 GA。AVL `LinksTree` 与只读 `SliceTree` 已通过随机差分、100K 布局、竞态和全量回归测试，可用于内部组件或受控生产中的有序内存索引。

- `LinksTree` 不提供并发保护；共享读写必须由调用方同步。
- 遍历回调和 `LinksTree` 枚举器返回借用值视图，不得修改或跨迭代保留；`Search`、`ToArray`、`ToValues` 返回副本。
- 当前没有区间查询 API；重复调用 `GetSliceTree` 会重新序列化。
- 仅需要升序平坦结果时应使用 `ToValues`，避免 `ToArray` 的完整稀疏数组分配。

## 自定义比较器

```go
type Example struct {
    _id   int
    _name string
}

func (t *Example) Ctor() {}

func (t *Example) Name() string { return t._name }

func (t *Example) CompareTo(target *Example) int {
    return t._id - target._id
}

func (t *Example) GetHashCode() uint32 { return uint32(t._id) }

func (t *Example) ToString() string {
    return core.TypeOf[*Example]().FullName()
}

type ExampleEqualityComparer struct{}

func (t *ExampleEqualityComparer) Equals(source, target *Example) bool {
    return source.Name() == target.Name()
}

func (t *ExampleEqualityComparer) GetHashCode(value *Example) uint32 {
    var hash uint32
    for _, r := range value.Name() {
        hash = hash*31 + uint32(r)
    }
    return hash
}

var list collection.List[*Example]
for i := 1; i <= 100; i++ {
    name := strconv.Itoa(i)
    if i%2 == 0 {
        name = "double"
    }
    list.Add(&Example{_id: i, _name: name})
}

distinct := list.Distinct(&ExampleEqualityComparer{})
```

> `List[T]` 不提供并发写入保护。多个 goroutine 并发修改同一实例时，必须由调用方加锁。
