// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

#include "textflag.h"
#include "funcdata.h"

//#define GOARCH amd64

//***************************************************************************
//* _ptr(any) uintptr
//*
//* Create by 18lii 2021-12-04
//*
//* Get pointer for any instance
//*
//***************************************************************************
TEXT ·_ptr(SB), NOSPLIT, $0-24
    MOVQ    obj+8(FP), AX
    MOVQ    AX, ret+16(FP)
    RET


//***************************************************************************
//* _typeof(reflect.Type, *_type) *_type
//*
//* Create by 18lii 2021-12-04
//*
//* Convert the 'reflect.Type' interface instance to a local 'Type' interface
//* instance
//*
//***************************************************************************
#define KIND_MASK 0x1f
#define POINTER 0x16
#define STRUCT 0x19
#define ARRAY 0x11
#define INTERFACE 0x14
#define MAP 0x15
#define CHAN 0x12
#define SLICE 0x17
#define FUNC 0x13


DATA    ·panic_nil<>+0(SB)/8, $"cannot g"
DATA    ·panic_nil<>+8(SB)/8, $"et type "
DATA    ·panic_nil<>+16(SB)/8, $"informat"
DATA    ·panic_nil<>+24(SB)/8, $"ion by n"
DATA    ·panic_nil<>+32(SB)/2, $"il"
GLOBL   ·panic_nil<>(SB),NOPTR,$34

TEXT ·_typeof(SB), $56-32
    NO_LOCAL_POINTERS
    MOVQ    $0, ret+24(FP)
    MOVQ    r+8(FP), BX
    CMPQ    BX, $0
    JEQ     panic_nil
    MOVL    23(BX), DX
    ANDQ    $KIND_MASK, DX
    MOVQ    r+16(FP), AX
    MOVQ    DX, 24(AX)
    MOVQ    r+0(FP), CX
    MOVQ    CX, 64(AX)
    MOVQ    CX, 80(AX)
    MOVQ    r+8(FP), CX
    MOVQ    CX, 72(AX)
    MOVQ    CX, 88(AX)
    MOVQ    16(BX), CX
    MOVL    CX, 4(AX)
    CMPB    DL, $POINTER
    JE      is_pointer
    CMPB    DL, $STRUCT
    JE      is_struct
    CMPB    DL, $ARRAY
    JE      is_array
    CMPB    DL, $INTERFACE
    JE      is_interface
    CMPB    DL, $MAP
    JE      is_map
    CMPB    DL, $CHAN
    JE      is_chan
    CMPB    DL, $SLICE
    JE      is_slice
    CMPB    DL, $FUNC
    JE      is_func
    JMP     normal

is_func:
    MOVQ    r+16(FP), CX
    MOVQ    16(CX), BX
    CMPQ    BX, $0                                                                                                      // is ptr 0
    JE      set_func
    MOVQ    (BX), AX
    MOVQ    AX, 0(SP)
    CALL    ·__func(SB)
    MOVQ    r+16(FP), CX
    MOVQ    AX, 32(CX)
    MOVQ    BX, 40(CX)
    MOVQ    AX, 48(CX)
    MOVQ    BX, 56(CX)
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·MurmurHash(SB)
    MOVQ    r+16(FP), CX
    MOVL    AX, 0(CX)
    NOP
set_func:
    MOVB    $1, 15(CX)
    MOVQ    CX, ret+24(FP)
    NOP
    RET
is_pointer:
    MOVQ    r+16(FP), CX
    MOVQ    64(CX), AX
    MOVQ    72(CX), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__elem(SB)
    NOP
    MOVQ    r+16(FP), CX
    MOVQ    BX, 72(CX)
    MOVL    23(BX), AX
    ANDQ    $KIND_MASK, AX
    MOVQ    AX, 24(CX)
    MOVB    $1, 10(CX)
    CMPB    AL, $STRUCT
    JE      is_struct
    CMPB    AL, $ARRAY
    JE      is_array
    CMPB    AL, $INTERFACE
    JE      is_interface
    CMPB    AL, $MAP
    JE      is_map
    CMPB    AL, $CHAN
    JE      is_chan
    CMPB    AL, $SLICE
    JE      is_slice
    CMPB    AL, $FUNC
    JE      is_func
    JMP     normal
is_struct:
    MOVQ    r+16(FP), AX
    MOVB    $1, 8(AX)
    JMP     normal
is_interface:
    MOVQ    r+16(FP), AX
    MOVB    $1, 11(AX)
    JMP     normal
normal:
    MOVQ    r+16(FP), CX
    MOVQ    64(CX), AX
    MOVQ    72(CX), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__name(SB)
    NOP
    MOVQ    r+16(FP), CX
    MOVQ    AX, 32(CX)
    MOVQ    BX, 40(CX)
    MOVQ    AX, 16(SP)
    MOVQ    BX, 24(SP)
    MOVQ    64(CX), AX
    MOVQ    72(CX), BX
    MOVQ    CX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__full(SB)
    NOP
    MOVQ    r+16(FP), CX
    MOVQ    AX, 48(CX)
    MOVQ    BX, 56(CX)
    MOVQ    CX, 0(SP)
    //CALL    ·__flag(SB)
    //NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·MurmurHash(SB)
    NOP
    MOVQ    r+16(FP), CX
    MOVL    AX, 0(CX)
    MOVQ    CX, ret+24(FP)
    NOP
    RET
is_array:
    MOVQ    r+16(FP), CX
    MOVB    $1, 9(CX)
    JMP     collection
is_map:
    MOVQ    r+16(FP), CX
    MOVB    $1, 12(CX)
    JMP     collection
is_chan:
    MOVQ    r+16(FP), CX
    MOVB    $1, 13(CX)
    JMP     collection
is_slice:
    MOVQ    r+16(FP), CX
    MOVB    $1, 14(CX)
    JMP     collection
collection:
    MOVQ    64(CX), AX
    MOVQ    72(CX), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__elem(SB)
    NOP
    MOVQ    r+16(FP), CX
    MOVQ    AX, 64(CX)
    MOVQ    BX, 72(CX)
    MOVL    23(BX), AX
    ANDQ    $KIND_MASK, AX
    CMPB    AL, $POINTER
    JE      collection
    MOVQ    AX, 24(CX)
    MOVQ    80(CX), AX
    MOVQ    88(CX), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__string(SB)
    MOVQ    r+16(FP), CX
    MOVQ    AX, 32(CX)
    MOVQ    BX, 40(CX)
    MOVQ    AX, 48(CX)
    MOVQ    BX, 56(CX)
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·MurmurHash(SB)
    NOP
    MOVQ    r+16(FP), CX
    MOVL    AX, 0(CX)
    MOVQ    CX, ret+24(FP)
    RET
panic_nil:
    CALL    ·__panic(SB)
    RET


//***************************************************************************
//* _create(Type, ...any) any
//*
//* Create by 18lii 2021-12-23
//*
//* Dynamically create struct type instances and initialize the instances
//* using default parameterless constructors.
//* Only supports struct.
//***************************************************************************

TEXT ·_create(SB), $64-56
    NO_LOCAL_POINTERS
    MOVQ    $0, ret+40(FP)
    MOVQ    $0, ret+48(FP)
    MOVQ    r+8(FP), CX
    CMPQ    CX, $0
    JE      panic_nil
    MOVQ    8(CX), BX
    MOVQ    10(CX), BX
    CMPB    BL, $1
    JE      pointer
    MOVQ    r+8(FP), DX
    MOVQ    80(DX), AX
    MOVQ    88(DX), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__new(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    MOVQ    r+16(FP), AX
    MOVQ    r+24(FP), BX
    MOVQ    r+32(FP), CX
    MOVQ    AX, 24(SP)
    MOVQ    BX, 32(SP)
    MOVQ    CX, 40(SP)
    CALL    ·__ctor(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    CALL    ·__ref(SB)
    NOP
    MOVQ    AX, ret+40(FP)
    MOVQ    BX, ret+48(FP)
    RET
pointer:
    MOVQ    r+8(FP), DX
    MOVQ    11(DX), AX
    MOVQ    80(DX), AX
    MOVQ    88(DX), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__elem(SB)
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__new(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    MOVQ    r+16(FP), AX
    MOVQ    r+24(FP), BX
    MOVQ    r+32(FP), CX
    MOVQ    AX, 24(SP)
    MOVQ    BX, 32(SP)
    MOVQ    CX, 40(SP)
    CALL    ·__ctor(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    CALL    ·__val(SB)
    NOP
    MOVQ    AX, ret+40(FP)
    MOVQ    BX, ret+48(FP)
    NOP
    RET
panic_nil:
    CALL    ·__panic(SB)
    RET


//***************************************************************************
//* _new(reflect.Type, []any) any
//*
//* Create by 18lii 2021-12-23
//*
//* Dynamically create any type of instance and initialize the instance
//* using the default parameterless constructor.
//*
//***************************************************************************
TEXT ·_new(SB), $64-56
    NO_LOCAL_POINTERS
    MOVQ    $0, ret+40(FP)
    MOVQ    $0, ret+48(FP)
    MOVQ    r+8(FP), AX
    CMPQ    AX, $0
    JE      panic_nil
    MOVL    23(AX), BX
    ANDQ    $KIND_MASK, BX
    CMPB    BL, $POINTER
    JE      pointer
    MOVQ    r+0(FP), AX
    MOVQ    r+8(FP), BX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__new(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    MOVQ    r+16(FP), AX
    MOVQ    r+24(FP), BX
    MOVQ    r+32(FP), CX
    MOVQ    AX, 24(SP)
    MOVQ    BX, 32(SP)
    MOVQ    CX, 40(SP)
    CALL    ·__ctor(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    CALL    ·__ref(SB)
    NOP
    MOVQ    AX, ret+40(FP)
    MOVQ    BX, ret+48(FP)
    RET
pointer:
    MOVQ    r+0(FP), AX
    MOVQ    r+8(FP), BX
    MOVQ    11(BX), CX
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__elem(SB)
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    CALL    ·__new(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX, 16(SP)
    MOVQ    r+16(FP), AX
    MOVQ    r+24(FP), BX
    MOVQ    r+32(FP), CX
    MOVQ    AX, 24(SP)
    MOVQ    BX, 32(SP)
    MOVQ    CX, 40(SP)
    CALL    ·__ctor(SB)
    NOP
    MOVQ    AX, 0(SP)
    MOVQ    BX, 8(SP)
    MOVQ    CX,16(SP)
    CALL    ·__val(SB)
    NOP
    MOVQ    AX, ret+40(FP)
    MOVQ    BX, ret+48(FP)
    RET
panic_nil:
    CALL    ·__panic(SB)
    RET

// Constructor name prefix
GLOBL ·__ctor_prefix_data<>(SB),RODATA,$8
DATA  ·__ctor_prefix_data<>+0x00(SB)/8,$0x726f7443
GLOBL ·__ctor_(SB),NOPTR,$16
DATA  ·__ctor_+0(SB)/8,$·__ctor_prefix_data<>(SB)
DATA  ·__ctor_+8(SB)/8,$4

//0x5f5f524f5443