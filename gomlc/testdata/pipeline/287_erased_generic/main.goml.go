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

type _goml_Tuple2_int_string struct {
    _0 int
    _1 string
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

type _goml_First struct {}

type _goml_Second struct {}

type _goml_Token__First struct {
    value int
}

type _goml_Token__Second struct {
    value int
}

type _goml_Ordering uint8

func _goml_Creator_First_token() _goml_Token__First {
    var t0 _goml_Token__First = _goml_Token__First{
        value: 42,
    }
    return t0
}

func _goml_Creator_Second_token() _goml_Token__Second {
    var t0 _goml_Token__Second = _goml_Token__Second{
        value: 7,
    }
    return t0
}

func main0() struct{} {
    var t0 int
    var token_1 _goml_Token__First = _goml_Creator_First_token()
    var t24 int = token_1.value
    t0 = t24
    var t22 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t22)
    var t1 int
    var token _goml_Token__Second = _goml_Creator_Second_token()
    var t21 int = token.value
    t1 = t21
    var t19 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t19)
    var t2 int
    var delta int = 3
    var t17 int = erased__T_First()
    var t18 int = t17 + delta
    t2 = t18
    var t15 string = _goml_ToString_isize_to_string(t2)
    _goml_runtime_core_string_println(t15)
    var callback func() int = erased__T_Second
    var t3 int = callback()
    var t13 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t13)
    var t4 _goml_Tuple2_int_string
    var value string = "done"
    var t11 int = erased__T_First()
    var t12 _goml_Tuple2_int_string = _goml_Tuple2_int_string{
        _0: t11,
        _1: value,
    }
    t4 = t12
    var t5 int = t4._0
    var t6 string = t4._1
    var t9 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t9)
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func erased__T_First() int {
    var t1 _goml_Token__First = _goml_Token__First{
        value: 42,
    }
    var t0 int = t1.value
    return t0
}

func erased__T_Second() int {
    var t1 _goml_Token__Second = _goml_Token__Second{
        value: 7,
    }
    var t0 int = t1.value
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
