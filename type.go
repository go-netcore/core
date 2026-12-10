// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package core

//***************************************************************************
//* Reflection base interface definition and implementation
//*
//* Create by 18lii 2021-11-12
//*
//* Description:
//* 1. Reflection base type and go native reflection encapsulation.
//* 2. Defined reflection information interface 'Type' to establish
//*    standards for type information.
//* 3. Various common operation for simplifying type reflections.
//*
//***************************************************************************

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"sync"
)

// The Type is object type information interface, contains basic information
// about go objects and corresponding reflection methods;
//
// This interface instance can only be obtained from either GetType() or
// TypeOf[T]() methods;
//
// CAUTION: Do not implement this interface unless there is a special need!!!
type Type interface {
	// Guid is read-only property, represents unique identifier of type.
	Guid() uint32
	// IsStruct is read-only property, represents whether it is a struct
	// or not.
	IsStruct() bool
	// IsArray is read-only property, represents whether it is an array
	// or not.
	IsArray() bool
	// IsPointer is read-only property, represents whether it is a pointer
	// or not
	IsPointer() bool
	// IsInterface is read-only property, represents whether it is an
	// interface or not.
	IsInterface() bool
	// IsMap is read-only property, represents whether it is a map or
	// not.
	IsMap() bool
	// IsChan is read-only property, represents whether it is a chan
	// or not.
	IsChan() bool
	// IsSlice is read-only property, represents whether it is a slice
	// or not
	IsSlice() bool
	// IsFunc is read-only property, represents whether it is a function
	// or not.
	IsFunc() bool
	// IsGeneric is read-only property, represents whether it is a generic
	// or not.
	IsGeneric() bool
	// FullName is read-only property, represents full name of type by
	// string.
	FullName() string
	// Name is read-only property, represents short name of type by string.
	Name() string
	// Pointer is read-only property, represents pointer to the reflected
	// object.
	Pointer() uintptr
	// Tag is read-only property, represents tag of type by native reflect.StructTag.
	Tag() reflect.StructTag
	// ReflectionType is read-only property, represents enum value by native
	// reflect.Kind.
	ReflectionType() reflect.Kind
	// DeclaringReference return the reflection information instance of the
	// declared type of object.
	DeclaringReference() reflect.Type
	// ReflectionReference return the true type of the object, regardless of
	// whether it is a pointer or not.
	ReflectionReference() reflect.Type
	// GetField get a field with a specified name, and the boolean in the
	// returns indicates whether the retrieval of the field was successful.
	//
	// The parameter 'name' is the name of the field to be obtained.
	GetField(name string) (FieldInfo, bool)
	//GetFields get all field.
	GetFields() []FieldInfo
	// GetMember get all members with a specified name.
	GetMember(name string) []MemberInfo
	// GetMembers get all members reflect information
	GetMembers() []MemberInfo
	// GetMethod get the reflection information of the method with the specified name,
	// and the boolean value in the returns indicates whether the method information was
	// successfully obtained.
	GetMethod(name string) (MethodInfo, bool)
	// GetMethods retrieve all reflection information of the method
	GetMethods() []MethodInfo
	// GetConstructor get the constructor for the specified parameter list, and the boolean
	// value in the return value indicates whether the constructor information was successfully.
	//
	// the formal parameter 'args' represents the slice of parameter types required by the constructor,
	// which requires order and must be consistent with the order of the constructor parameter list.
	GetConstructor(args []Type) (CtorInfo, bool)
	// GetConstructors get all constructor with the specified number
	// of parameters in the type;
	//
	// optional parameter 'n' is used to specify the number of parameters
	// for the constructor, and only index 0 valid.
	GetConstructors(n ...int) []CtorInfo
	// GetProperty get the property with the specified name, and the boolean
	// in the return value indicates whether the property retrieval was successful.
	GetProperty(name string) (PropertyInfo, bool)
	// GetProperties get all properties in the type.
	GetProperties() []PropertyInfo
	// CreateInstance create an instance of the type represented by the current reflection information.
	// When the ARG parameter is not empty, the constructor with the same parameter signature in that
	// type will be called during creation. If no matching constructor is found, an exception will be
	// thrown;
	//
	// When the ARG parameter is empty, the default parameterless constructor will be called.
	CreateInstance(args ...any) any
	// GetHashCode get the type hash code, which represents the unique hash code of this
	// instance, generate unsafe pointer from this instance, and use it to compare equal references;
	//
	// Implementation of the Comparer[T] interface.
	GetHashCode() uint32
	// CompareTo Implementation of the Comparer[T] interface.
	CompareTo(typ Type) int
	// Equals is equal comparison method, comparing whether two types are equal,
	// non reference; The return value boolean represents whether they are equal or not.
	Equals(typ Type) bool
	// ReferenceEquals is reference equality comparison method, comparing whether two types are equal,
	// reference, unreliable, experimental use; The return value boolean represents
	// whether they are equal or not.
	ReferenceEquals(typ Type) bool
	// AssignableTo check if the current type is an implementation of the target type
	AssignableTo(typ Type) bool
	// GetElementType get the element types of four collection types: Array, Slice, Chan and Map
	GetElementType() Type
	// ToString get the string representation of the type
	ToString() string
}

var __ctor_ = "Ctor"

type _type struct {
	guid                uint32
	hash                uint32
	isStruct            bool
	isArray             bool
	isPointer           bool
	isInterface         bool
	isMap               bool
	isChan              bool
	isSlice             bool
	isFunc              bool
	ptr                 uintptr
	reflectionType      reflect.Kind
	name                string
	fullName            string
	declaringReference  reflect.Type
	reflectionReference reflect.Type
	tag                 reflect.StructTag
	isGeneric           bool
}

func (t *_type) Guid() uint32                      { return t.guid }
func (t *_type) IsStruct() bool                    { return t.isStruct }
func (t *_type) IsArray() bool                     { return t.isArray }
func (t *_type) IsPointer() bool                   { return t.isPointer }
func (t *_type) IsInterface() bool                 { return t.isInterface }
func (t *_type) IsMap() bool                       { return t.isMap }
func (t *_type) IsChan() bool                      { return t.isChan }
func (t *_type) IsSlice() bool                     { return t.isSlice }
func (t *_type) IsFunc() bool                      { return t.isFunc }
func (t *_type) IsGeneric() bool                   { return t.isGeneric }
func (t *_type) FullName() string                  { return t.fullName }
func (t *_type) Name() string                      { return t.name }
func (t *_type) Pointer() uintptr                  { return t.ptr }
func (t *_type) ReflectionType() reflect.Kind      { return t.reflectionType }
func (t *_type) DeclaringReference() reflect.Type  { return t.declaringReference }
func (t *_type) ReflectionReference() reflect.Type { return t.reflectionReference }
func (t *_type) Tag() reflect.StructTag            { return t.tag }

func (t *_type) GetHashCode() uint32 { return t.hash }

func (t *_type) Equals(target Type) bool { return t.guid == target.Guid() }

func (t *_type) CompareTo(target Type) int {
	cpr := int32(t.guid - target.Guid())
	if cpr == 0 {
		return 0
	}
	return int((^((cpr ^ -0x80000000) >> 30)) | 1)
}

func (t *_type) ToString() string { return t.fullName }

func (t *_type) ReferenceEquals(target Type) bool {
	if target == nil {
		return false
	}
	return t.reflectionReference == target.ReflectionReference()
}

func (t *_type) GetField(name string) (FieldInfo, bool) {
	r := t.DeclaringReference()
	if field, ok := r.FieldByName(name); ok {
		fi := _fieldInfo{
			MemberInfo: &_memberInfo{name: name, memberType: Field, declaringType: t},
			name:       field.Name,
			tag:        field.Tag,
			fieldType:  _typeof(field.Type, nil),
		}
		return &fi, ok
	} else {
		return nil, ok
	}
}

func (t *_type) GetElementType() Type {
	typ := t.ReflectionReference()
	switch typ.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Chan, reflect.Map:
		return _typeof(typ.Elem(), nil)
	default:
		return nil
	}
}

func (t *_type) GetFields() []FieldInfo {
	rtyp := t.DeclaringReference()
	num := rtyp.NumField()
	fields := make([]FieldInfo, num)

	for i := 0; i < num; i++ {
		field, _ := t.GetField(rtyp.Field(i).Name)
		fields[i] = field
	}
	return fields
}

func (t *_type) GetMember(name string) []MemberInfo {
	member := make([]MemberInfo, 0)
	if field, ok := t.GetField(name); ok {
		member = append(member, field)
	}
	if method, ok := t.GetMethod(name); ok {
		member = append(member, method.GetMemberInfo())
	}
	return member
}

func (t *_type) GetMembers() []MemberInfo {
	members := make([]MemberInfo, 0)
	methods := t.GetMethods()
	for _, method := range methods {
		members = append(members, method.GetMemberInfo())
	}

	fields := t.GetFields()
	for _, field := range fields {
		members = append(members, field.GetMemberInfo())
	}
	return members
}

func (t *_type) GetMethod(name string) (MethodInfo, bool) {
	rtyp := t.ReflectionReference()
	if method, ok := rtyp.MethodByName(name); ok {
		num := method.Type.NumOut()
		retyp := make([]Type, num)
		for i := 0; i < num; i++ {
			retyp[i] = _typeof(method.Type.Out(i), nil)
		}
		isCtor := strings.HasPrefix(name, __ctor_)
		var member *_memberInfo
		if isCtor {
			member = &_memberInfo{name: name, memberType: Constructor, declaringType: t}
		} else {
			member = &_memberInfo{name: name, memberType: Method, declaringType: t}
		}
		mi := _methodInfo{
			MemberInfo:          member,
			name:                method.Name,
			runtimeMethodHandle: method,
			returnType:          retyp,
			isConstructor:       isCtor,
		}
		return &mi, ok
	} else {
		return nil, ok
	}
}

func (t *_type) GetMethods() []MethodInfo {
	rtyp := t.ReflectionReference()
	methnum := rtyp.NumMethod()
	methods := make([]MethodInfo, methnum)
	for i := 0; i < methnum; i++ {
		method, _ := t.GetMethod(rtyp.Method(i).Name)
		methods[i] = method
	}
	return methods
}

func (t *_type) GetConstructor(types []Type) (CtorInfo, bool) {
	typ := t.reflectionReference
	num := typ.NumMethod()
	cs := make([]CtorInfo, 0)
	for i := 0; i < num; i++ { /* 遍历方法索引 */
		m := typ.Method(i)
		if m.Type.NumIn()-1 == len(types) {
			if method, ok := t.GetMethod(m.Name); ok && method.IsConstructor() {
				cs = append(cs, &_ctorInfo{MethodInfo: method, referenceType: t})
			}
		}
	}
	if len(cs) > 0 { /* 判断此类型是否有构造器 */
		for _, ctor := range cs { /* 遍历构造器集合 */
			if ctor.ArgsNum(true) == len(types) { /* 先比较参数数量是否一致 */
				params := ctor.GetParameters(true)
				match := true
				for i, ptyp := range types {
					p := params[i].ParameterType() /* 获取构造器参数的类型 */
					match = ptyp.AssignableTo(p)   /* 比较引用类型是否一致 */
					if !match {
						break /* 不一致则跳出内层循环 */
					}
				}
				if !match {
					continue /* 当前构造器匹配不成功，迭代至下一个构造器 */
				}
				return ctor, true /* 参数签名一致，返回此构造器 */
			}
		}
	}
	return nil, false /* 此类型无构造器， 返回 */
}

func (t *_type) GetConstructors(n ...int) []CtorInfo {
	typ := t.reflectionReference
	num := typ.NumMethod()
	cs := make([]CtorInfo, 0)
	for i := 0; i < num; i++ { /* 遍历方法索引 */
		m := typ.Method(i)
		if len(n) > 0 {
			if m.Type.NumIn()-1 == n[0] {
				if method, ok := t.GetMethod(m.Name); ok && method.IsConstructor() { /* 判断是否为构造器 */
					cs = append(cs, &_ctorInfo{MethodInfo: method, referenceType: t}) /* 创建构造器信息 */
				}
			}
		} else {
			if method, ok := t.GetMethod(m.Name); ok && method.IsConstructor() { /* 判断是否为构造器 */
				cs = append(cs, &_ctorInfo{MethodInfo: method, referenceType: t}) /* 创建构造器信息 */
			}
		}
	}
	return cs
}

func (t *_type) GetProperty(name string) (PropertyInfo, bool) {
	if prop, ok := t.GetMethod(name); ok {
		if len(prop.ReturnType()) != 1 {
			return nil, false
		}
		return build2property(t, prop)
	}
	return nil, false
}

func (t *_type) GetProperties() []PropertyInfo {
	props := make([]PropertyInfo, 0)
	methods := t.GetMethods()
	for _, method := range methods {
		if len(method.ReturnType()) != 1 {
			continue
		}
		if prop, ok := build2property(t, method); ok {
			props = append(props, prop)
		}
	}
	return props
}

func (t *_type) AssignableTo(target Type) bool {
	return t.ReflectionReference().AssignableTo(target.ReflectionReference())
}

func (t *_type) CreateInstance(args ...any) any {
	return _create(t, args)
}

// GetHashCode retrieve the hash code of any instance object and return a uint32 type hash code.
func GetHashCode(obj any) uint32 {
	typ := reflect.TypeOf(obj)
	if typ == nil {
		__panic()
	}
	return _typeof(typ, nil).hash
}

// Get pointer to instances of any type
func _ptr(obj any) uintptr {
	if obj == nil {
		return 0
	}
	value := reflect.ValueOf(obj)
	switch value.Kind() {
	case reflect.Pointer, reflect.Chan, reflect.Func, reflect.Slice:
		return value.Pointer()
	default:
		return 0
	}
}

var __typeMetadataCache sync.Map // map[reflect.Type]*_type

// _typeof returns shared immutable type metadata. A per-instance view is
// created only when the caller supplies a pointer or tag value.
func _typeof(typ reflect.Type, result *_type) *_type {
	metadata := __typeMetadata(typ)
	if result == nil || (result.ptr == 0 && result.tag == "") {
		return metadata
	}
	instance := *metadata
	instance.ptr = result.ptr
	instance.tag = result.tag
	return &instance
}

// __typeMetadata loads or builds the immutable metadata for typ.
func __typeMetadata(typ reflect.Type) *_type {
	if typ == nil {
		__panic()
	}
	if cached, ok := __typeMetadataCache.Load(typ); ok {
		return cached.(*_type)
	}
	created := __buildTypeMetadata(typ)
	actual, _ := __typeMetadataCache.LoadOrStore(typ, created)
	return actual.(*_type)
}

// __buildTypeMetadata builds the immutable portion of type information.
func __buildTypeMetadata(typ reflect.Type) *_type {
	if typ == nil {
		__panic()
	}
	result := &_type{}

	result.declaringReference = typ
	result.reflectionReference = typ
	result.isStruct = false
	result.isArray = false
	result.isPointer = false
	result.isInterface = false
	result.isMap = false
	result.isChan = false
	result.isSlice = false
	result.isFunc = false

	reference := typ
	if typ.Kind() == reflect.Pointer {
		reference = typ.Elem()
		result.isPointer = true
		result.declaringReference = reference
	}

	result.reflectionType = typ.Kind()
	switch reference.Kind() {
	case reflect.Struct:
		result.isStruct = true
	case reflect.Array:
		result.isArray = true
	case reflect.Interface:
		result.isInterface = true
	case reflect.Map:
		result.isMap = true
	case reflect.Chan:
		result.isChan = true
	case reflect.Slice:
		result.isSlice = true
	case reflect.Func:
		result.isFunc = true
	}

	result.name = reference.Name()
	if result.name == "" {
		result.name = reference.String()
	}
	if pkgPath := reference.PkgPath(); pkgPath != "" {
		result.fullName = pkgPath + __separator + result.name
	} else {
		result.fullName = reference.String()
	}
	result.isGeneric = isGenericType(reference)
	result.guid = MurmurHash([]byte(typeKey(typ)))
	result.hash = result.guid
	return result
}

func isGenericType(typ reflect.Type) bool {
	switch typ.Kind() {
	case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice:
		return false
	}
	return strings.Contains(typ.String(), "[")
}

func typeKey(typ reflect.Type) string {
	if typ == nil {
		return ""
	}
	switch typ.Kind() {
	case reflect.Pointer:
		return "*" + typeKey(typ.Elem())
	case reflect.Slice:
		return "[]" + typeKey(typ.Elem())
	case reflect.Array:
		return fmt.Sprintf("[%d]%s", typ.Len(), typeKey(typ.Elem()))
	case reflect.Map:
		return "map[" + typeKey(typ.Key()) + "]" + typeKey(typ.Elem())
	case reflect.Chan:
		return typ.String()
	}
	if pkgPath := typ.PkgPath(); pkgPath != "" {
		return pkgPath + "." + typ.String()
	}
	return typ.String()
}

// Create any type instance corresponding to the Type interface type instance
func _create(typ Type, args []any) any {
	if typ == nil {
		__panic()
	}
	return createInstance(typ.ReflectionReference(), args)
}

// Create any type of instance
func _new(typ reflect.Type, args []any) any {
	return createInstance(typ, args)
}

func createInstance(typ reflect.Type, args []any) any {
	if typ == nil {
		__panic()
	}
	isPointer := typ.Kind() == reflect.Pointer
	if isPointer {
		typ = typ.Elem()
	}
	value := reflect.New(typ)
	__ctor(value, args)
	if isPointer {
		return value.Interface()
	}
	return value.Elem().Interface()
}

// Get reflect.Type sub type, reflect.Type.Elem()
func __elem(p reflect.Type) reflect.Type {
	return p.Elem()
}

// Get type name, function
func __func(ptr uintptr) string {
	return runtime.FuncForPC(ptr).Name()
}

// Get type name, reference
func __string(t reflect.Type) string {
	return t.String()
}

// Get type name，instance
func __name(t reflect.Type) string {
	return t.Name()
}

var __separator = "/"

// Build type full name
func __full(t *_type) string {
	return strings.TrimPrefix(t.declaringReference.PkgPath()+__separator+t.declaringReference.Name(), __separator)
}

// Build type full name
func __flag(t *_type) string {
	return strings.TrimPrefix(t.declaringReference.PkgPath()+__separator+t.reflectionReference.String(), __separator)
}

// When isPointer && isInterface = true, thrown exception.
func __panic() {
	panic("cannot get type information by nil")
}

// Get pointer to the object instance of reflect.Value reflect.Interface
func __new(t reflect.Type) reflect.Value {
	return reflect.New(t)
}

// Get generic instance of reflect.Value interface object, value type
func __ref(v reflect.Value) any {
	return v.Elem().Interface()
}

// Get generic instance of reflect.Value interface object, reference type
func __val(v reflect.Value) any {
	return v.Interface()
}

// Call the constructor that matches the specified instance with the parameter list
func __ctor(value reflect.Value, args []any) reflect.Value {
	ts := make([]Type, len(args))
	vs := make([]reflect.Value, len(args)+1)
	vs[0] = value
	for i, arg := range args {
		ts[i] = _typeof(reflect.TypeOf(arg), nil) /* 获取参数类型集合 */
		vs[i+1] = reflect.ValueOf(arg)            /* 获取参数值集合*/
	}
	if ctor, o := _typeof(value.Type(), &_type{ptr: value.Pointer()}).GetConstructor(ts); o { /* 获取此参数签名的构造器 */
		returns := ctor.RuntimeMethodHandle().Func.Call(vs) /* 调用方法 */
		if len(returns) > 0 {
			result := returns[0]
			switch {
			case value.Kind() == reflect.Pointer && result.Type().AssignableTo(value.Type().Elem()):
				value.Elem().Set(result)
			case result.Type().AssignableTo(value.Type()):
				return result
			}
		}
		return value
		//result := make([]interface{}, len(returns))
		//if len(returns) > 0 { /* 判断返回值数量是否大于0 */
		//	for i, v := range returns {
		//		result[i] = v.Interface() /* 结果写入返回值集合 */
		//	}
		//}
	} else if len(args) == 0 {
		return value
	} else {
		panic("arguments doesn't match any constructor or not have any constructor for " + value.Type().String()) /* 没有与参数列表匹配的构造器，抛出异常 */
	}

}

// GetType get the type information of any object instance and return an instance
// of the Type interface;
//
// One of the two methods to obtain Type interface instances.
func GetType(obj any) Type {
	return _typeof(reflect.TypeOf(obj), &_type{ptr: _ptr(obj)})
}

// TypeOf is the generic version of the GetType() method, get the type
// information of any object and returns an instance of the Type interface;
//
// One of the two methods to obtain Type interface instances.
func TypeOf[T any]() Type {
	var obj T
	typ := reflect.TypeOf(obj)
	if typ == nil {
		typ = reflect.TypeOf(&obj).Elem()
	}
	return _typeof(typ, nil)
}

/*
CreateInstance An instance creation method for any value type or reference type objects,
used to create an instance of a specified object.

The target type must contain at least one constructor. When no constructor's parameter list
matches the provided parameter set, an exception is thrown;
*/
func CreateInstance(typ Type, args ...any) any {
	return _create(typ, args)
}

/*
New is generic method, an instance creation method for any value type or reference type,
used to create instances of a specified type.

The target type must contain at least one constructor. When no constructor's
parameter list matches the provided parameter set, an exception is thrown;
*/
func New[T any](args ...any) T {
	var t T
	return _new(reflect.TypeOf(t), args).(T)
}
