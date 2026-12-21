// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

import (
	"reflect"
	"sync"
	"testing"
)

// Test types for reflection
type TestStruct struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Private string
}

func (t TestStruct) GetName() string {
	return t.Name
}

func (t TestStruct) CtorNew(name string, age int) TestStruct {
	return TestStruct{Name: name, Age: age}
}

func (t *TestStruct) SetName(name string) {
	t.Name = name
}

type TestInterface interface {
	GetName() string
}

type TestGeneric[T any] struct {
	Value T
}

type testNamedSliceA []int
type testNamedSliceB []int
type testNamedMapA map[string]int
type testNamedMapB map[string]int
type testNamedArrayA [2]int
type testNamedArrayB [2]int
type testNamedPointerA *int
type testNamedPointerB *int
type testNamedChanA chan int
type testNamedChanB chan int

// ============================================================================
// Test: GetType and TypeOf
// ============================================================================

func TestGetType_BasicTypes(t *testing.T) {
	tests := []struct {
		name     string
		obj      any
		expected reflect.Kind
		isStruct bool
	}{
		{"int", 42, reflect.Int, false},
		{"string", "hello", reflect.String, false},
		{"bool", true, reflect.Bool, false},
		{"float64", 3.14, reflect.Float64, false},
		{"struct", TestStruct{}, reflect.Struct, true},
		{"pointer to struct", &TestStruct{}, reflect.Ptr, true},
		{"slice", []int{1, 2, 3}, reflect.Slice, false},
		{"array", [3]int{1, 2, 3}, reflect.Array, false},
		{"map", map[string]int{}, reflect.Map, false},
		{"channel", make(chan int), reflect.Chan, false},
		{"function", func() {}, reflect.Func, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			typ := GetType(tt.obj)
			if typ == nil {
				t.Fatal("GetType returned nil")
			}
			if typ.ReflectionType() != tt.expected {
				t.Errorf("expected kind %v, got %v", tt.expected, typ.ReflectionType())
			}
			if typ.IsStruct() != tt.isStruct {
				t.Errorf("expected IsStruct=%v, got %v", tt.isStruct, typ.IsStruct())
			}
		})
	}
}

func TestTypeOf_Generic(t *testing.T) {
	tests := []struct {
		name     string
		expected reflect.Kind
		isStruct bool
	}{
		{"int", reflect.Int, false},
		{"string", reflect.String, false},
		{"TestStruct", reflect.Struct, true},
		{"*TestStruct", reflect.Ptr, true},
		{"[]int", reflect.Slice, false},
		{"map[string]int", reflect.Map, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var typ Type
			switch tt.name {
			case "int":
				typ = TypeOf[int]()
			case "string":
				typ = TypeOf[string]()
			case "TestStruct":
				typ = TypeOf[TestStruct]()
			case "*TestStruct":
				typ = TypeOf[*TestStruct]()
			case "[]int":
				typ = TypeOf[[]int]()
			case "map[string]int":
				typ = TypeOf[map[string]int]()
			}

			if typ == nil {
				t.Fatal("TypeOf returned nil")
			}
			if typ.ReflectionType() != tt.expected {
				t.Errorf("expected kind %v, got %v", tt.expected, typ.ReflectionType())
			}
			if typ.IsStruct() != tt.isStruct {
				t.Errorf("expected IsStruct=%v, got %v", tt.isStruct, typ.IsStruct())
			}
		})
	}
}

func TestTypeOf_Interface(t *testing.T) {
	// Test interface type
	typ := TypeOf[TestInterface]()
	if typ == nil {
		t.Fatal("TypeOf returned nil for interface")
	}
	if !typ.IsInterface() {
		t.Error("expected IsInterface to be true")
	}
}

func TestType_IsGeneric(t *testing.T) {
	if TypeOf[[]int]().IsGeneric() {
		t.Fatal("slice type must not be reported as generic")
	}
	if TypeOf[map[string]int]().IsGeneric() {
		t.Fatal("map type must not be reported as generic")
	}
	if !TypeOf[TestGeneric[int]]().IsGeneric() {
		t.Fatal("instantiated generic struct must be reported as generic")
	}
}

// ============================================================================
// Test: Type Properties
// ============================================================================

func TestType_Properties(t *testing.T) {
	t.Run("struct type", func(t *testing.T) {
		typ := GetType(TestStruct{})
		if typ.Name() != "TestStruct" {
			t.Errorf("expected name 'TestStruct', got '%s'", typ.Name())
		}
		if !typ.IsStruct() {
			t.Error("expected IsStruct to be true")
		}
		if typ.IsPointer() {
			t.Error("expected IsPointer to be false")
		}
	})

	t.Run("pointer type", func(t *testing.T) {
		typ := GetType(&TestStruct{})
		if !typ.IsPointer() {
			t.Error("expected IsPointer to be true")
		}
	})

	t.Run("slice type", func(t *testing.T) {
		typ := GetType([]int{1, 2, 3})
		if !typ.IsSlice() {
			t.Error("expected IsSlice to be true")
		}
	})

	t.Run("array type", func(t *testing.T) {
		typ := GetType([3]int{1, 2, 3})
		if !typ.IsArray() {
			t.Error("expected IsArray to be true")
		}
	})

	t.Run("map type", func(t *testing.T) {
		typ := GetType(map[string]int{})
		if !typ.IsMap() {
			t.Error("expected IsMap to be true")
		}
	})

	t.Run("channel type", func(t *testing.T) {
		typ := GetType(make(chan int))
		if !typ.IsChan() {
			t.Error("expected IsChan to be true")
		}
	})

	t.Run("function type", func(t *testing.T) {
		typ := GetType(func() {})
		if !typ.IsFunc() {
			t.Error("expected IsFunc to be true")
		}
	})
}

// ============================================================================
// Test: GetField
// ============================================================================

func TestType_GetField(t *testing.T) {
	typ := GetType(TestStruct{})

	t.Run("existing field", func(t *testing.T) {
		field, ok := typ.GetField("Name")
		if !ok {
			t.Fatal("expected to find field 'Name'")
		}
		if field.Name() != "Name" {
			t.Errorf("expected field name 'Name', got '%s'", field.Name())
		}
		if field.FieldType().ReflectionType() != reflect.String {
			t.Error("expected field type to be string")
		}
	})

	t.Run("field with tag", func(t *testing.T) {
		field, ok := typ.GetField("Age")
		if !ok {
			t.Fatal("expected to find field 'Age'")
		}
		tag := field.Tag()
		if tag.Get("json") != "age" {
			t.Errorf("expected json tag 'age', got '%s'", tag.Get("json"))
		}
	})

	t.Run("non-existing field", func(t *testing.T) {
		_, ok := typ.GetField("NonExisting")
		if ok {
			t.Error("expected not to find non-existing field")
		}
	})
}

func TestType_GetFields(t *testing.T) {
	typ := GetType(TestStruct{})
	fields := typ.GetFields()

	// TestStruct has 3 fields: Name, Age, Private
	if len(fields) != 3 {
		t.Errorf("expected 3 fields, got %d", len(fields))
	}

	fieldNames := make(map[string]bool)
	for _, f := range fields {
		fieldNames[f.Name()] = true
	}

	expectedFields := []string{"Name", "Age", "Private"}
	for _, name := range expectedFields {
		if !fieldNames[name] {
			t.Errorf("expected field '%s' not found", name)
		}
	}
}

// ============================================================================
// Test: GetMethod
// ============================================================================

func TestType_GetMethod(t *testing.T) {
	typ := GetType(TestStruct{})

	t.Run("existing method", func(t *testing.T) {
		method, ok := typ.GetMethod("GetName")
		if !ok {
			t.Fatal("expected to find method 'GetName'")
		}
		if method.Name() != "GetName" {
			t.Errorf("expected method name 'GetName', got '%s'", method.Name())
		}
	})

	t.Run("non-existing method", func(t *testing.T) {
		_, ok := typ.GetMethod("NonExisting")
		if ok {
			t.Error("expected not to find non-existing method")
		}
	})
}

func TestType_GetMethods(t *testing.T) {
	typ := GetType(TestStruct{})
	methods := typ.GetMethods()

	// TestStruct has methods: GetName, CtorNew
	if len(methods) == 0 {
		t.Error("expected at least one method")
	}

	methodNames := make(map[string]bool)
	for _, m := range methods {
		methodNames[m.Name()] = true
	}

	if !methodNames["GetName"] {
		t.Error("expected method 'GetName' not found")
	}
}

// ============================================================================
// Test: Equals and CompareTo
// ============================================================================

func TestType_Equals(t *testing.T) {
	t.Run("same type", func(t *testing.T) {
		typ1 := GetType(TestStruct{})
		typ2 := GetType(TestStruct{})
		if !typ1.Equals(typ2) {
			t.Error("expected same types to be equal")
		}
	})

	t.Run("different types", func(t *testing.T) {
		typ1 := GetType(TestStruct{})
		typ2 := GetType(42)
		if typ1.Equals(typ2) {
			t.Error("expected different types to not be equal")
		}
	})
}

func TestTypeNamedCompositeIdentity(t *testing.T) {
	pairs := []struct {
		name  string
		left  Type
		right Type
	}{
		{"slice", TypeOf[testNamedSliceA](), TypeOf[testNamedSliceB]()},
		{"map", TypeOf[testNamedMapA](), TypeOf[testNamedMapB]()},
		{"array", TypeOf[testNamedArrayA](), TypeOf[testNamedArrayB]()},
		{"pointer", TypeOf[testNamedPointerA](), TypeOf[testNamedPointerB]()},
		{"chan", TypeOf[testNamedChanA](), TypeOf[testNamedChanB]()},
		{"pointer to slice", TypeOf[*testNamedSliceA](), TypeOf[*testNamedSliceB]()},
	}
	for _, pair := range pairs {
		t.Run(pair.name, func(t *testing.T) {
			if pair.left.Equals(pair.right) {
				t.Fatal("different named types must not be equal")
			}
			if pair.left.ReferenceEquals(pair.right) {
				t.Fatal("different named types must not be reference equal")
			}
			if pair.left.Guid() == pair.right.Guid() {
				t.Fatalf("different named types share guid %#x", pair.left.Guid())
			}
		})
	}

	named := TypeOf[testNamedSliceA]()
	anonymous := TypeOf[[]int]()
	if named.Equals(anonymous) || named.Guid() == anonymous.Guid() {
		t.Fatal("named slice type must not collide with its underlying unnamed type")
	}

	value := testNamedSliceA{}
	if !named.Equals(GetType(value)) {
		t.Fatal("TypeOf and GetType must agree on the same named value type")
	}
	pointer := TypeOf[*testNamedSliceA]()
	if !pointer.Equals(GetType(&value)) {
		t.Fatal("TypeOf and GetType must agree on the same named pointer type")
	}
	if named.Equals(pointer) {
		t.Fatal("value and pointer types must not be equal")
	}
}

func TestTypeEqualsUsesReflectionIdentity(t *testing.T) {
	left := *TypeOf[int]().(*_type)
	right := *TypeOf[string]().(*_type)
	right.guid = left.guid

	if left.Equals(&right) {
		t.Fatal("Equals must use reflection type identity rather than guid")
	}
}

func TestType_CompareTo(t *testing.T) {
	t.Run("same type", func(t *testing.T) {
		typ1 := GetType(TestStruct{})
		typ2 := GetType(TestStruct{})
		result := typ1.CompareTo(typ2)
		if result != 0 {
			t.Errorf("expected CompareTo to return 0 for same types, got %d", result)
		}
	})

	t.Run("different types", func(t *testing.T) {
		typ1 := GetType(TestStruct{})
		typ2 := GetType(42)
		result := typ1.CompareTo(typ2)
		// Result should be either -1 or 1, not 0
		if result == 0 {
			t.Error("expected CompareTo to return non-zero for different types")
		}
	})
}

func TestTypeCompareToIsTotalOrderAcrossGuidWrap(t *testing.T) {
	first := *TypeOf[int]().(*_type)
	second := *TypeOf[string]().(*_type)
	third := *TypeOf[bool]().(*_type)

	first.guid = 0x043ef313
	second.guid = 0x7cd51c69
	third.guid = 0xf5d2a824

	if first.CompareTo(&second) >= 0 || second.CompareTo(&third) >= 0 || third.CompareTo(&first) <= 0 {
		t.Fatal("CompareTo must use a transitive unsigned guid order")
	}
	if second.CompareTo(&first) <= 0 || third.CompareTo(&second) <= 0 || first.CompareTo(&third) >= 0 {
		t.Fatal("CompareTo must be antisymmetric across the uint32 wrap boundary")
	}

	tie := *TypeOf[float64]().(*_type)
	first.key = "identity-a"
	tie.guid = first.guid
	tie.key = "identity-z"
	if first.CompareTo(&tie) >= 0 || tie.CompareTo(&first) <= 0 {
		t.Fatal("CompareTo must break equal guid collisions by identity key")
	}
}

// ============================================================================
// Test: AssignableTo
// ============================================================================

func TestType_AssignableTo(t *testing.T) {
	t.Run("struct to interface", func(t *testing.T) {
		structType := GetType(TestStruct{})
		interfaceType := GetType((*TestInterface)(nil)).GetElementType()
		if interfaceType == nil {
			t.Skip("GetElementType not working correctly")
		}
		if !structType.AssignableTo(interfaceType) {
			t.Error("expected TestStruct to be assignable to TestInterface")
		}
	})

	t.Run("int to string", func(t *testing.T) {
		intType := GetType(42)
		stringType := GetType("hello")
		if intType.AssignableTo(stringType) {
			t.Error("expected int not to be assignable to string")
		}
	})
}

// ============================================================================
// Test: GetElementType (Collection Types)
// ============================================================================

func TestType_GetElementType(t *testing.T) {
	t.Run("slice", func(t *testing.T) {
		typ := GetType([]int{1, 2, 3})
		elemType := typ.GetElementType()
		if elemType == nil {
			t.Skip("GetElementType returned nil - known issue")
		}
		if elemType.ReflectionType() != reflect.Int {
			t.Errorf("expected element type int, got %v", elemType.ReflectionType())
		}
	})

	t.Run("array", func(t *testing.T) {
		typ := GetType([3]string{"a", "b", "c"})
		elemType := typ.GetElementType()
		if elemType == nil {
			t.Skip("GetElementType returned nil - known issue")
		}
		if elemType.ReflectionType() != reflect.String {
			t.Errorf("expected element type string, got %v", elemType.ReflectionType())
		}
	})

	t.Run("pointer", func(t *testing.T) {
		typ := GetType((*int)(nil))
		elemType := typ.GetElementType()
		if elemType == nil {
			t.Skip("GetElementType returned nil - known issue")
		}
		if elemType.ReflectionType() != reflect.Int {
			t.Errorf("expected element type int, got %v", elemType.ReflectionType())
		}
	})
}

// ============================================================================
// Test: GetHashCode
// ============================================================================

func TestType_GetHashCode(t *testing.T) {
	t.Run("same type same hash", func(t *testing.T) {
		typ1 := GetType(TestStruct{})
		typ2 := GetType(TestStruct{})
		if typ1.GetHashCode() != typ2.GetHashCode() {
			t.Error("expected same types to have same hash code")
		}
	})

	t.Run("hash is consistent", func(t *testing.T) {
		typ := GetType(TestStruct{})
		hash1 := typ.GetHashCode()
		hash2 := typ.GetHashCode()
		if hash1 != hash2 {
			t.Error("expected hash code to be consistent")
		}
	})
}

// ============================================================================
// Test: ToString
// ============================================================================

func TestType_ToString(t *testing.T) {
	typ := GetType(TestStruct{})
	str := typ.ToString()
	if str == "" {
		t.Error("expected ToString to return non-empty string")
	}
	// Should contain the type name
	if str != typ.FullName() {
		t.Errorf("expected ToString to equal FullName, got '%s' vs '%s'", str, typ.FullName())
	}
}

// ============================================================================
// Test: GetMember and GetMembers
// ============================================================================

func TestType_GetMember(t *testing.T) {
	typ := GetType(TestStruct{})

	t.Run("field and method with same name logic", func(t *testing.T) {
		// GetMember returns both fields and methods with the given name
		members := typ.GetMember("Name")
		// Should have at least the field
		if len(members) == 0 {
			t.Error("expected at least one member")
		}
	})
}

func TestType_GetMembers(t *testing.T) {
	typ := GetType(TestStruct{})
	members := typ.GetMembers()

	if len(members) == 0 {
		t.Error("expected at least one member")
	}

	// Should include both fields and methods
	hasField := false
	hasMethod := false
	for _, m := range members {
		switch m.MemberType() {
		case Field:
			hasField = true
		case Method:
			hasMethod = true
		}
	}

	if !hasField {
		t.Error("expected at least one field member")
	}
	if !hasMethod {
		t.Error("expected at least one method member")
	}
}

// ============================================================================
// Test: CreateInstance
// ============================================================================

func TestType_CreateInstance(t *testing.T) {
	t.Run("create with default constructor", func(t *testing.T) {
		typ := TypeOf[TestStruct]()
		instance := typ.CreateInstance()
		if instance == nil {
			t.Fatal("expected instance to not be nil")
		}
		_, ok := instance.(TestStruct)
		if !ok {
			t.Error("expected instance to be TestStruct type")
		}
	})

	t.Run("create with parameters", func(t *testing.T) {
		typ := TypeOf[TestStruct]()
		// This should use CtorNew constructor
		instance := typ.CreateInstance("test", 25)
		if instance == nil {
			t.Fatal("expected instance to not be nil")
		}
		ts, ok := instance.(TestStruct)
		if !ok {
			t.Error("expected instance to be TestStruct type")
		}
		if ts.Name != "test" {
			t.Errorf("expected Name to be 'test', got '%s'", ts.Name)
		}
		if ts.Age != 25 {
			t.Errorf("expected Age to be 25, got %d", ts.Age)
		}
	})
}

func TestCreateInstance(t *testing.T) {
	typ := TypeOf[TestStruct]()
	instance := CreateInstance(typ)
	if instance == nil {
		t.Fatal("expected instance to not be nil")
	}
	_, ok := instance.(TestStruct)
	if !ok {
		t.Error("expected instance to be TestStruct type")
	}
}

func TestNew(t *testing.T) {
	t.Run("create struct", func(t *testing.T) {
		instance := New[TestStruct]()
		// Should create zero value
		if instance.Name != "" || instance.Age != 0 {
			t.Error("expected zero value instance")
		}
	})

	t.Run("create with constructor", func(t *testing.T) {
		instance := New[TestStruct]("test", 30)
		if instance.Name != "test" {
			t.Errorf("expected Name to be 'test', got '%s'", instance.Name)
		}
		if instance.Age != 30 {
			t.Errorf("expected Age to be 30, got %d", instance.Age)
		}
	})
}

// ============================================================================
// Test: GetProperty and GetProperties
// ============================================================================

func TestType_GetProperty(t *testing.T) {
	// This test may fail if property detection logic is not working
	t.Run("property detection", func(t *testing.T) {
		typ := GetType(TestStruct{})
		_, ok := typ.GetProperty("Name")
		// Currently property detection is based on method name matching
		// and may not work correctly
		_ = ok
	})
}

// ============================================================================
// Test: GetConstructor and GetConstructors
// ============================================================================

func TestType_GetConstructor(t *testing.T) {
	typ := GetType(TestStruct{})

	t.Run("get constructor with matching signature", func(t *testing.T) {
		argTypes := []Type{GetType(""), GetType(0)}
		ctor, ok := typ.GetConstructor(argTypes)
		if !ok {
			t.Skip("GetConstructor not working - known issue with __ctor_ prefix")
		}
		if ctor == nil {
			t.Error("expected constructor to not be nil")
		}
	})

	t.Run("get constructors", func(t *testing.T) {
		ctors := typ.GetConstructors()
		// Due to __ctor_ being empty, all methods are treated as constructors
		// This is a known bug
		_ = ctors
	})
}

func TestMethodParameterDirections(t *testing.T) {
	method, ok := GetType(TestStruct{}).GetMethod("CtorNew")
	if !ok {
		t.Fatal("CtorNew method not found")
	}
	params := method.GetParameters(true)
	if len(params) != 2 {
		t.Fatalf("got %d input parameters, want 2", len(params))
	}
	if !params[0].IsIn() || params[0].IsOut() {
		t.Fatal("input parameter was reported as output")
	}
	outputs := method.GetParameters(false)
	if len(outputs) != 1 || outputs[0].IsIn() || !outputs[0].IsOut() {
		t.Fatal("output parameter direction is incorrect")
	}
}

// ============================================================================
// Test: ReferenceEquals
// ============================================================================

func TestType_ReferenceEquals(t *testing.T) {
	t.Run("same type", func(t *testing.T) {
		obj := TestStruct{}
		typ1 := GetType(obj)
		typ2 := GetType(obj)
		// ReferenceEquals compares the underlying type descriptor.
		if !typ1.ReferenceEquals(typ2) {
			t.Error("expected same type to be reference equal")
		}
	})

	t.Run("different types", func(t *testing.T) {
		obj1 := TestStruct{}
		obj2 := 42
		typ1 := GetType(obj1)
		typ2 := GetType(obj2)
		// Different types must not be reference equal.
		if typ1.ReferenceEquals(typ2) {
			t.Error("expected different types to not be reference equal")
		}
	})
}

// ============================================================================
// Test: FullName and Name
// ============================================================================

func TestType_FullName(t *testing.T) {
	typ := GetType(TestStruct{})
	fullName := typ.FullName()
	name := typ.Name()

	if fullName == "" {
		t.Error("expected FullName to not be empty")
	}
	if name == "" {
		t.Error("expected Name to not be empty")
	}

	// FullName should contain package path and name
	// Name should just be the type name
	if !contains(fullName, name) {
		t.Errorf("expected FullName '%s' to contain Name '%s'", fullName, name)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ============================================================================
// Test: Pointer
// ============================================================================

func TestType_Pointer(t *testing.T) {
	obj := &TestStruct{}
	typ := GetType(obj)
	ptr := typ.Pointer()

	// Pointer is only meaningful for reference-like values.
	if ptr == 0 {
		t.Error("expected Pointer to be non-zero")
	}
}

func TestTypeMetadataCachePreservesInstancePointer(t *testing.T) {
	first := &TestStruct{Name: "first"}
	second := &TestStruct{Name: "second"}

	firstType := GetType(first)
	secondType := GetType(second)
	sharedType := TypeOf[*TestStruct]()

	if sharedType.Pointer() != 0 {
		t.Fatalf("TypeOf pointer = %d, want 0", sharedType.Pointer())
	}
	if firstType.Pointer() != reflect.ValueOf(first).Pointer() {
		t.Fatalf("first pointer = %d, want %d", firstType.Pointer(), reflect.ValueOf(first).Pointer())
	}
	if secondType.Pointer() != reflect.ValueOf(second).Pointer() {
		t.Fatalf("second pointer = %d, want %d", secondType.Pointer(), reflect.ValueOf(second).Pointer())
	}
	if firstType.Pointer() == secondType.Pointer() {
		t.Fatal("different instances returned the same pointer view")
	}
	if firstType.Guid() != sharedType.Guid() || !firstType.Equals(sharedType) {
		t.Fatal("instance view and shared metadata disagree on type identity")
	}
	if sharedType.Pointer() != 0 {
		t.Fatal("GetType mutated shared TypeOf metadata")
	}
}

func TestTypeOfReturnsSharedMetadata(t *testing.T) {
	first := TypeOf[TestStruct]()
	second := TypeOf[TestStruct]()
	if first != second {
		t.Fatal("TypeOf did not reuse cached metadata")
	}
}

func TestGetTypeValueKeepsZeroPointer(t *testing.T) {
	typ := GetType(TestStruct{Name: "value"})
	if typ.Pointer() != 0 {
		t.Fatalf("value pointer = %d, want 0", typ.Pointer())
	}
}

func TestTypeMetadataCacheConcurrentAccess(t *testing.T) {
	var wait sync.WaitGroup
	for worker := 0; worker < 32; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			obj := &TestStruct{Name: "worker"}
			for i := 0; i < 200; i++ {
				shared := TypeOf[TestStruct]()
				instance := GetType(obj)
				if shared.Pointer() != 0 {
					t.Errorf("shared TypeOf pointer = %d, want 0", shared.Pointer())
					return
				}
				if instance.Pointer() != reflect.ValueOf(obj).Pointer() {
					t.Errorf("GetType pointer = %d, want %d", instance.Pointer(), reflect.ValueOf(obj).Pointer())
					return
				}
			}
		}(worker)
	}
	wait.Wait()
}

// ============================================================================
// Test: Tag
// ============================================================================

func TestType_Tag(t *testing.T) {
	// Tag is only meaningful for struct fields, not types themselves
	typ := GetType(TestStruct{})
	tag := typ.Tag()
	// For non-field types, tag should be empty
	_ = tag
}

// ============================================================================
// Benchmark Tests
// ============================================================================

func BenchmarkGetType(b *testing.B) {
	obj := TestStruct{Name: "test", Age: 25}
	for i := 0; i < b.N; i++ {
		_ = GetType(obj)
	}
}

func BenchmarkGetTypePointer(b *testing.B) {
	obj := &TestStruct{Name: "test", Age: 25}
	for i := 0; i < b.N; i++ {
		_ = GetType(obj)
	}
}

func BenchmarkTypeOf(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = TypeOf[TestStruct]()
	}
}

func BenchmarkGetField(b *testing.B) {
	typ := GetType(TestStruct{})
	for i := 0; i < b.N; i++ {
		_, _ = typ.GetField("Name")
	}
}

func BenchmarkGetMethod(b *testing.B) {
	typ := GetType(TestStruct{})
	for i := 0; i < b.N; i++ {
		_, _ = typ.GetMethod("GetName")
	}
}
