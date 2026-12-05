// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package core

import (
	"reflect"
	"strings"
)

type MemberTypes int

const (
	Field       MemberTypes = 1
	Prop        MemberTypes = 2
	Method      MemberTypes = 4
	Constructor MemberTypes = 8
)

// The MemberInfo is encapsulation type, representing the reflection
// information of any member in an object, such as fields, methods,
// properties(special member, see comments on Property relate interface
// for details), etc.
type MemberInfo interface {
	Name() string
	MemberType() MemberTypes
	DeclaringType() Type
}
type _memberInfo struct {
	name          string
	memberType    MemberTypes
	declaringType Type
}

func (m *_memberInfo) Name() string {
	return m.name
}

func (m *_memberInfo) MemberType() MemberTypes {
	return m.memberType
}

func (m *_memberInfo) DeclaringType() Type {
	return m.declaringType
}

// CtorInfo represents the information of the struct constructor
// (The method with the prefix 'Ctor' in the names of struct).
type CtorInfo interface {
	MethodInfo
	// ReferenceType obtain the reference type of the object to which
	// the current constructor belongs
	ReferenceType() Type

	// Invoke the construction method represented by the current
	// constructor information instance through reflection.
	//
	// The 'args' index 0 must be an instance of the type object
	// to which this constructor belongs, and [1:] is the parameter list.
	Invoke(args []any)
}

type _ctorInfo struct {
	MethodInfo
	referenceType Type
}

func (ctor *_ctorInfo) ReferenceType() Type {
	return ctor.referenceType
}

func (ctor *_ctorInfo) Invoke(args []any) {
	ctor.Call(args[0], args[1:])
}

// FieldInfo represents the information of a public field contained within an object.
type FieldInfo interface {
	MemberInfo
	// Name is read-only property, represents field name.
	Name() string
	// Tag is read-only property, represents field tag.
	Tag() reflect.StructTag
	// FieldType is read-only property, represents field type.
	FieldType() Type

	// GetValue retrieve filed value
	//
	// Parameter 'obj' must be an instance of object of the type to
	// which this field belongs.
	GetValue(obj any) any

	// SetValue set filed value.
	//
	// Parameter 'obj' must be an instance of this object of the
	// type to which this field belongs. Parameter 'val' is the
	// value to be set, and the actual type must be consistent
	// with the field type, otherwise an exception will be thrown.
	SetValue(obj any, val any)

	// GetMemberInfo retrieve member information for this field
	GetMemberInfo() MemberInfo
}

type _fieldInfo struct {
	MemberInfo
	name      string
	tag       reflect.StructTag
	fieldType Type
}

func (f *_fieldInfo) Name() string {
	return f.name
}

func (f *_fieldInfo) Tag() reflect.StructTag {
	return f.tag
}

func (f *_fieldInfo) FieldType() Type {
	return f.fieldType
}

func (f *_fieldInfo) GetValue(target any) any {
	typ := reflect.ValueOf(target)
	rkind := typ.Kind()
	if rkind == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.FieldByName(f.name).Interface()
}

func (f *_fieldInfo) SetValue(target any, value any) {
	typ := GetType(target)
	var a any
	nor := GetType(&a)
	if typ.Equals(f.DeclaringType()) || typ.Equals(nor) {
		vtype := GetType(value)
		if vtype.ReflectionReference().AssignableTo(f.fieldType.ReflectionReference()) {
			if reflect.ValueOf(target).Kind() != reflect.Pointer {
				goto ERR
			}
			field := reflect.ValueOf(target).Elem().FieldByName(f.name)
			field.Set(reflect.ValueOf(value))
			return
		}
		panic("cannot assign to field [" + f.name + "], type not match")
	}
	panic("target type [" + typ.Name() + "] not match ")
ERR:
	panic("argument 'target' is not pointer, take address before use it")
}

func (f *_fieldInfo) GetMemberInfo() MemberInfo { return f.MemberInfo }

// MethodInfo represents information about a method (function) contained within an object.
type MethodInfo interface {
	// Name is read-only property, method name.
	Name() string
	// IsConstructor is read-only property, represent whether it is a constructor or not.
	IsConstructor() bool
	// RuntimeMethodHandle is read-only property, provide the reflect.Method
	// object of the native package 'reflect'.
	RuntimeMethodHandle() reflect.Method
	// ReturnType is read-only property, represents list of type information for the return value of the current method
	ReturnType() []Type
	// GetParameters get the parameter array provided by this method information,
	// which does not include the receiver.
	//
	// The parameter 'pos' stands for direction symbol:
	//
	// true: get input parameters,
	//
	// false: get output parameters.
	GetParameters(pos bool) []ParameterInfo
	// GetMemberInfo retrieve member information for this method.
	GetMemberInfo() MemberInfo
	// ArgsNum get the number of input/output parameters for this method.
	//
	// The parameter 'pos' stands for direction symbol:
	//
	// true: get input parameters,
	//
	// false: get output parameters.
	ArgsNum(pos bool) int
	// Call method, 'obj' is an instance of the object to which this method
	// belongs, 'args' is parameter list.
	Call(obj any, args []any) []any
}

type _methodInfo struct {
	MemberInfo
	name                string
	isConstructor       bool
	runtimeMethodHandle reflect.Method
	returnType          []Type
}

func (m *_methodInfo) Name() string {
	return m.name
}

func (m *_methodInfo) IsConstructor() bool {
	return m.isConstructor
}

func (m *_methodInfo) RuntimeMethodHandle() reflect.Method {
	return m.runtimeMethodHandle
}
func (m *_methodInfo) ReturnType() []Type {
	return m.returnType
}

func (m *_methodInfo) GetMemberInfo() MemberInfo {
	return m.MemberInfo
}

func (m *_methodInfo) Call(instance any, args []any) []any {
	params := make([]reflect.Value, len(args)+1)
	params[0] = reflect.ValueOf(instance) /* 将receiver参数添加至索引[0] */
	for i := 1; i < len(params); i++ {
		params[i] = reflect.ValueOf(args[i-1]) /* 获取反射值并添加至参数数组 */
	}
	valueArr := m.RuntimeMethodHandle().Func.Call(params) /* 调用方法 */
	result := make([]interface{}, len(valueArr))
	if len(valueArr) > 0 { /* 判断返回值数量是否大于0 */
		for i, v := range valueArr {
			result[i] = v.Interface() /* 结果写入返回值集合 */
		}
	}
	return result
}

func (m *_methodInfo) GetReceiver() Type {
	return _typeof(m.RuntimeMethodHandle().Type.In(0), &_type{})
}

func (m *_methodInfo) GetParameters(position bool) []ParameterInfo {
	n := m.ArgsNum(position) /* 获取方法的参数数量 */
	params := make([]ParameterInfo, n)

	for i := 0; i < n; i++ {
		p := m.get_arg(position, i)
		param := _parameterInfo{}
		param.isIn = position
		param.isOut = !position
		param.position = i
		param.parameterType = _typeof(p, &_type{})
		params[i] = &param
	}
	return params
}

func (m *_methodInfo) ArgsNum(kind bool) int {
	if kind {
		return m.RuntimeMethodHandle().Type.NumIn() - 1 /*排除receiver*/
	} else {
		return m.RuntimeMethodHandle().Type.NumOut()
	}
}

func (m *_methodInfo) get_arg(kind bool, index int) reflect.Type {
	if kind {
		return m.RuntimeMethodHandle().Type.In(index + 1)
	} else {
		return m.RuntimeMethodHandle().Type.Out(index)
	}
}

// ParameterInfo represents parameter information of method.
type ParameterInfo interface {
	// IsIn is read-only property, represents whether it is an input parameter or not.
	IsIn() bool
	// IsOut is read-only property, represent whether it is an output parameter or not.
	IsOut() bool
	// Position is read-only property, position index of parameters in method parameter list.
	Position() int
	// ParameterType is read-only property, type information of parameter.
	ParameterType() Type
}

type _parameterInfo struct {
	isIn          bool
	isOut         bool
	position      int
	parameterType Type
}

func (p *_parameterInfo) IsIn() bool {
	return p.isIn
}

func (p *_parameterInfo) IsOut() bool {
	return p.isOut
}

func (p *_parameterInfo) Position() int {
	return p.position
}

func (p *_parameterInfo) ParameterType() Type {
	return p.parameterType
}

// PropertyInfo represents the property information of an object.
//
// The methods encapsulated by the Property[T] interface are treated as property.
//
// Create by 2022-3-17
type PropertyInfo interface {
	GetMemberInfo() MemberInfo
	Name() string
	// PropertyType retrieve type information of property value.
	//
	// CAUTION: poor performance, use with caution!!!
	PropertyType() Type
	// GetValue retrieve property value
	//
	// Parameter 'obj' must be an instance of this object of the type to which this field belongs.
	GetValue(obj any) any
	// SetValue set filed value.
	//
	// Parameter 'obj' must be an instance of this object of the type to which this property belongs;
	// Parameter 'val' is the value to be set, and the actual type must be consistent with the property
	// type, otherwise an exception will be thrown.
	SetValue(obj any, val any)
}

const (
	read  = "Get"
	write = "Set"
)

type _propertyInfo struct {
	MemberInfo
	name         string /* 属性名称 */
	propertyType Type   /* 属性类型 */
}

func (t *_propertyInfo) Name() string {
	return t.name
}

func (t *_propertyInfo) PropertyType() Type {
	return t.propertyType
}

func (t *_propertyInfo) GetValue(obj any) any {
	method, fv := t.accessor(obj, true)
	return method.Call(fv, nil)[0]
}

func (t *_propertyInfo) SetValue(obj any, value any) {
	method, fv := t.accessor(obj, false)
	method.Call(fv, []any{value})
}

func (t *_propertyInfo) GetMemberInfo() MemberInfo {
	return t.MemberInfo
}

/*
私有方法，重复代码封装，获取属性的Get或Set访问器；
参数obj为要获取属性信息的对象，
参数flag为访问器标识，true:getter,false:setter；
返回访问器方法信息及字段值
*/
func (t *_propertyInfo) accessor(obj any, flag bool) (MethodInfo, any) {
	typ := GetType(obj)
	if !typ.Equals(t.DeclaringType()) {
		goto NOTMATCH
	}
	if method, ok := typ.GetMethod(t.name); ok {
		returns := method.Call(obj, nil)
		selector, name := t.visitor(flag)
		if accessor, ok := GetType(returns[0]).GetMethod(selector); ok {
			return accessor, returns[0]
		}
		panic("not found property " + name)
	}
NOTMATCH:
	panic("instance type not match property declare type")
}

/*
私有方法，访问器选择；
参数flag为访问器标识，true:getter,false:setter；
第一个返回值为访问器方法名，第二个返回值为访问器通用名称，抛异常用
*/
func (t *_propertyInfo) visitor(flag bool) (string, string) {
	if flag {
		return read, "getter"
	} else {
		return write, "setter"
	}
}

const __package = "github.com/go-netcore/core/Property"

func build2property(typ *_type, method MethodInfo) (PropertyInfo, bool) {
	name := method.ReturnType()[0].FullName()
	if strings.HasPrefix(name, __package) { /* 检查字段类型信息是否与属性的规定匹配 */
		return &_propertyInfo{
			MemberInfo:   &_memberInfo{name: method.Name(), memberType: Prop, declaringType: typ}, /* 创建成员信息 */
			name:         method.Name(),
			propertyType: method.ReturnType()[0],
		}, true
	}
	return nil, false
}
