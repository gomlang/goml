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

type _goml_Ordering uint8

type _goml_IntList struct {
    _node *_goml_IntList_node
}

type _goml_IntList_node struct {
    _p1 _goml_IntList
    _p0 int32
    _tag uint8
}

func _goml_enum_tag_IntList(value _goml_IntList) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

func print_int_list(xs _goml_IntList) struct{} {
    switch _goml_enum_tag_IntList(xs) {
    case 0:
        var value string = "Nil"
        var t0 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t0)
        return struct{}{}
    case 1:
        var t2 int32 = xs._node._p0
        var t3 _goml_IntList = xs._node._p1
        var value_4 string = "Cons"
        var t19 string = _goml_ToString_string_to_string(value_4)
        _goml_runtime_core_string_println(t19)
        var value_3 string = "("
        var t17 string = _goml_ToString_string_to_string(value_3)
        _goml_runtime_core_string_println(t17)
        var t6 string
        var t16 string = __goml_builtin_int32_to_string(t2)
        t6 = t16
        var t14 string = _goml_ToString_string_to_string(t6)
        _goml_runtime_core_string_println(t14)
        var value_2 string = ", "
        var t12 string = _goml_ToString_string_to_string(value_2)
        _goml_runtime_core_string_println(t12)
        print_int_list(t3)
        var value_1 string = ")"
        var t10 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t10)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func int_list_rev_aux(xs _goml_IntList, acc _goml_IntList) _goml_IntList {
    switch _goml_enum_tag_IntList(xs) {
    case 0:
        return acc
    case 1:
        var t0 int32 = xs._node._p0
        var t1 _goml_IntList = xs._node._p1
        var t2 _goml_IntList = _goml_IntList{
            _node: &_goml_IntList_node{
                _p0: t0,
                _p1: acc,
                _tag: 1,
            },
        }
        var t3 _goml_IntList = int_list_rev_aux(t1, t2)
        return t3
    default:
        panic("non-exhaustive match")
    }
}

func int_list_length(xs _goml_IntList) int32 {
    switch _goml_enum_tag_IntList(xs) {
    case 0:
        return 0
    case 1:
        var t0 _goml_IntList = xs._node._p1
        var t1 int32 = int_list_length(t0)
        var t2 int32 = 1 + t1
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var x _goml_IntList = _goml_IntList{}
    print_int_list(x)
    var value_3 string = ""
    var t31 string = _goml_ToString_string_to_string(value_3)
    _goml_runtime_core_string_println(t31)
    println__T_string("Length: ")
    var t28 int32 = int_list_length(x)
    var t29 string = i32_to_string(t28)
    println__T_string(t29)
    var x_1 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 1,
            _p1: _goml_IntList{},
            _tag: 1,
        },
    }
    print_int_list(x_1)
    var value_2 string = ""
    var t25 string = _goml_ToString_string_to_string(value_2)
    _goml_runtime_core_string_println(t25)
    println__T_string("Length: ")
    var t22 int32 = int_list_length(x_1)
    var t23 string = i32_to_string(t22)
    println__T_string(t23)
    var t6 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 3,
            _p1: _goml_IntList{},
            _tag: 1,
        },
    }
    var t7 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 2,
            _p1: t6,
            _tag: 1,
        },
    }
    var x_2 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 1,
            _p1: t7,
            _tag: 1,
        },
    }
    print_int_list(x_2)
    var value_1 string = ""
    var t19 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_println(t19)
    println__T_string("Length: ")
    var t16 int32 = int_list_length(x_2)
    var t17 string = i32_to_string(t16)
    println__T_string(t17)
    var y _goml_IntList
    var t14 _goml_IntList = int_list_rev_aux(x_2, _goml_IntList{})
    y = t14
    print_int_list(y)
    var value string = ""
    var t12 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t12)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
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
