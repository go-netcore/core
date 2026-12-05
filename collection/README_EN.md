# GO-NETCORE collection components

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/core/collection.svg)](https://pkg.go.dev/github.com/go-netcore/core/collection)

[中文](README.md) | English

## Documentation

* [API Reference](https://pkg.go.dev/github.com/go-netcore/core/collection)

## Contracts and implementations

* `IEnumerable[T]` and `IEnumerator[T]`: collection iteration contracts.
* `ICollection[T]` and `IList[T]`: mutable collection contracts.
* `IComparer[T]`: comparison and hash contract implemented by an element type.
* `IEqualityComparer[T]`: third-party equality comparison contract.
* `List[T]`: default slice-backed `IList[T]` implementation with insertion, removal, filtering, sorting, and set operations.
* `ReadonlyCollection[T]`: read-only view. `List.AsReadOnly()` copies elements so external mutation cannot change the list.

`List[T]` prioritizes a uniform collection API over raw slice performance. Benchmark hot paths before choosing it over a native slice. `collection/btree` is experimental and must not be used as a production dependency.

## Custom comparer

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

> `List[T]` does not guard concurrent writes. Callers must synchronize access when multiple goroutines mutate the same instance.
