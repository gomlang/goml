package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
}

func vec_push__int32(vec *_goml_vec_int32, elem int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_with_capacity__uint8(capacity int) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: make([]uint8, 0, capacity),
    }
}

func vec_push__uint8(vec *_goml_vec_uint8, elem uint8) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__uint8(vec *_goml_vec_uint8, index int) uint8 {
    return vec.items[index]
}

func vec_len__uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_FloatNatural struct {
    words *_goml_vec_uint32
}

type _goml_ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator _goml_FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type _goml_Marker struct {}

type _goml_Ordering uint8

type _goml_Shared struct {
    _p1 uint16
    _p0 uint8
    _tag uint8
}

type _goml_ZeroSized uint8

type _goml_MaybeByte uint16

type _goml_MaybeSigned uint64

type _goml_MaybeVec struct {
    _value *_goml_vec_int32
}

type _goml_Outer struct {
    _p0 _goml_Inner
    _tag uint8
}

type _goml_Inner struct {
    _p0 uint8
    _tag uint8
}

type _goml_List struct {
    _node *_goml_List_node
}

type _goml_List_node struct {
    _p1 _goml_List
    _p0 int32
    _tag uint8
}

func _goml_enum_tag_List(value _goml_List) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

func shared_value(value _goml_Shared) int {
    switch value._tag {
    case 0:
        var t0 uint8 = value._p0
        var t1 int = int(uint8(t0))
        return t1
    case 1:
        var t2 uint8 = value._p0
        var t3 int = int(uint8(t2))
        var t4 int = t3 + 10
        return t4
    case 2:
        var t5 uint16 = value._p1
        var t6 int = int(uint16(t5))
        var t7 int = t6 + 20
        return t7
    case 3:
        return 0
    default:
        panic("non-exhaustive match")
    }
}

func maybe_byte(value _goml_MaybeByte) int {
    switch value != _goml_MaybeByte(0) {
    case false:
        return 0
    case true:
        var t0 uint8 = uint8(uint16(value) - 1)
        var t1 int = int(uint8(t0))
        return t1
    default:
        panic("non-exhaustive match")
    }
}

func maybe_signed(value _goml_MaybeSigned) int32 {
    switch value != _goml_MaybeSigned(0) {
    case false:
        return 0
    case true:
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func list_sum(value _goml_List) int32 {
    switch _goml_enum_tag_List(value) {
    case 0:
        return 0
    case 1:
        var t0 int32 = value._node._p0
        var t1 _goml_List = value._node._p1
        var t2 int32 = list_sum(t1)
        var t3 int32 = t0 + t2
        return t3
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Shared = _goml_Shared{
        _p0: 3,
        _tag: 0,
    }
    var t1 int = shared_value(t0)
    println__T_isize(t1)
    var t2 _goml_Shared = _goml_Shared{
        _p0: 4,
        _tag: 1,
    }
    var t3 int = shared_value(t2)
    println__T_isize(t3)
    var t4 _goml_Shared = _goml_Shared{
        _p1: 5,
        _tag: 2,
    }
    var t5 int = shared_value(t4)
    println__T_isize(t5)
    var t6 _goml_MaybeByte = _goml_MaybeByte(uint16(uint8(255)) + 1)
    var t7 int = maybe_byte(t6)
    println__T_isize(t7)
    var t8 _goml_MaybeSigned = _goml_MaybeSigned(uint64(int64(-7) + 2147483648) + 1)
    var t9 int32 = maybe_signed(t8)
    var t33 string = _goml_ToString_i32_to_string(t9)
    _goml_runtime_core_string_println(t33)
    var t10 int32
    var t32 int32 = -2147483648
    t10 = t32
    var t30 string = _goml_ToString_i32_to_string(t10)
    _goml_runtime_core_string_println(t30)
    var values *_goml_vec_int32
    var t29 *_goml_vec_int32 = vec_new__int32()
    values = t29
    var elem int32 = 7
    vec_push__int32(values, elem)
    var t11 int
    var t27 int = _goml_Vec_i32_len(values)
    t11 = t27
    var t25 string = _goml_ToString_isize_to_string(t11)
    _goml_runtime_core_string_println(t25)
    var t12 int
    var t22 uint8 = 8
    var t23 int = int(uint8(t22))
    var t24 int = t23 + 1
    t12 = t24
    var t20 string = _goml_ToString_isize_to_string(t12)
    _goml_runtime_core_string_println(t20)
    var t13 _goml_List = _goml_List{
        _node: &_goml_List_node{
            _p0: 2,
            _p1: _goml_List{},
            _tag: 1,
        },
    }
    var t14 _goml_List = _goml_List{
        _node: &_goml_List_node{
            _p0: 1,
            _p1: t13,
            _tag: 1,
        },
    }
    var t15 int32 = list_sum(t14)
    var t18 string = _goml_ToString_i32_to_string(t15)
    _goml_runtime_core_string_println(t18)
    var value int = 1
    var t16 string = _goml_ToString_isize_to_string(value)
    _goml_runtime_core_string_println(t16)
    return struct{}{}
}

func _goml_Vec_i32_len(self *_goml_vec_int32) int {
    var t0 int = vec_len__int32(self)
    return t0
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    var t1 bool = t0 < 0
    if t1 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        var t5 string = "-" + t4
        return t5
    } else {
        var t6 uint64 = uint64(int64(t0))
        var t7 string = decimal_string(t6)
        return t7
    }
}

func signed_decimal_string(value int64) string {
    var t0 bool = value < 0
    if t0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        var t4 string = "-" + t3
        return t4
    } else {
        var t5 uint64 = uint64(int64(value))
        var t6 string = decimal_string(t5)
        return t6
    }
}

func decimal_string(value uint64) string {
    var t0 bool = value == 0
    if t0 {
        return "0"
    } else {}
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    Loop_loop0:
    for {
        var t16 bool = remaining > 0
        if t16 {
            var t17 uint64 = remaining % 10
            var t18 uint8 = uint8(uint64(t17))
            var t19 uint8 = t18 + 48
            vec_push__uint8(reversed, t19)
            var compound_old_1 uint64 = remaining
            var compound_value_1 uint64 = 10
            var t20 uint64 = compound_old_1 / compound_value_1
            remaining = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t15 int = vec_len__uint8(reversed)
    t1 = t15
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int
        var t14 int = vec_len__uint8(reversed)
        t4 = t14
        var t5 bool = offset < t4
        if t5 {
            var t6 int
            var t13 int = vec_len__uint8(reversed)
            t6 = t13
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            var t10 int = compound_old + compound_value
            offset = t10
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t3 string = t2._1
    return t3
}

func main() {
    main0()
}
