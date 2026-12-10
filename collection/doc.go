// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

// Package collection provides encapsulation for collection operations.
//
// The package is a collection operation module, that mainly defines
// standardized implementation specifications of collection and
// implements some common collection classes.
//
// # Structure
//
//	collection\        # definition and implementation of collection related interfaces
//	  │── btree\       # ordered in-memory tree (controlled use; not yet production GA)
//	  │── generic\     # some general utility classes
//	  └── go.mod
//
// # Implementation specifications for collections
//
// The IComparer, IEqualityComparer, IEnumerable, IEnumerator, ICollection,
// and IList interfaces represent fundamental abstractions for collections,
// with increasing levels of specialization to address diverse requirements.
//
// # List[T]
//
// The List[T] is slice operation class encapsulated by slice, which
// implements indexing, querying, adding, removing, iterating, and
// other complex operations. see comment of List for details. Compared
// to slice, the performance loss is greater, so use with caution.
//
// # Core Object
//
// IComparer,
// IEqualityComparer,
// IEnumerable,
// IEnumerator,
// ICollection,
// IList,
// List
package collection

// @ Create by 18lii 2022-4-17
//   collection\        # definition and implementation of collection related interfaces
//     │── btree\    # ordered in-memory tree (controlled use; not yet production GA)
//     │── generic\  # thread safe dictionary (encapsulation of 'sync.Map')
//     └── go.mod
