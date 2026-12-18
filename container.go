// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package core

//***************************************************************************
//* Dependency injection service provider
//*
//* Create by 18lii 2022-3-9
//*
//* Provide a basic abstraction for dependency injection containers,
//* implemented by external extensions.
//*
//***************************************************************************

// IServiceProvider provides mechanism for retrieving a service object to support
// dependency injection.
type IServiceProvider interface {
	// GetService get a service instance and returns a generic
	// value. The returned value can be converted to the target
	// type using type assertions.
	//
	// Returns nil if the service instance cannot be resolved.
	GetService(serviceType Type) any
	// GetRequiredService get a necessary service instances and
	// returns a generic value. The returned value can be converted
	// to the target type using type assertions.
	//
	// Throw an exception if the service instance cannot be resolved.
	GetRequiredService(serviceType Type) any
	// CreateScope create a scope service container, return the
	// instance of IServiceScope interface.
	CreateScope() IServiceScope
	// CreateInstance create instances of any type with container.
	//
	// 'typ': target type;
	//
	// 'args': arguments for constructor of target type.
	CreateInstance(serviceType Type, args ...any) any
}

// IServiceScope provides a DI container that acts on the current scope.
type IServiceScope interface {
	// ServiceProvider represents an IServiceProvider instance of current scope.
	ServiceProvider() IServiceProvider
}

// IServiceScopeFactory provides a method for creating scope.
type IServiceScopeFactory interface {
	// CreateScope create scope container.
	CreateScope() IServiceScope
}
