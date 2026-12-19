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

func main0() struct{} {
    var v *_goml_vec_int32 = _goml_Vec_i32_new()
    var elem_3 int32 = 10
    vec_push__int32(v, elem_3)
    var elem_2 int32 = 20
    vec_push__int32(v, elem_2)
    var elem_1 int32 = 30
    vec_push__int32(v, elem_1)
    var elem int32 = 40
    vec_push__int32(v, elem)
    var s []int32
    var start_1 int = 1
    var end_1 int = 4
    var t29 []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(v, start_1, end_1)
    s = t29
    var t0 int
    var t28 int = len(s)
    t0 = t28
    var t26 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t26)
    var t1 int32
    var index_4 int = 0
    var t25 int32 = s[index_4]
    t1 = t25
    var t23 string = _goml_ToString_i32_to_string(t1)
    _goml_runtime_core_string_println(t23)
    var t2 int32
    var index_3 int = 1
    var t22 int32 = s[index_3]
    t2 = t22
    var t20 string = _goml_ToString_i32_to_string(t2)
    _goml_runtime_core_string_println(t20)
    var t3 int32
    var index_2 int = 2
    var t19 int32 = s[index_2]
    t3 = t19
    var t17 string = _goml_ToString_i32_to_string(t3)
    _goml_runtime_core_string_println(t17)
    var t []int32
    var start int = 1
    var end int = 3
    var t16 []int32 = func(p0 []int32, p1 int, p2 int) []int32 {
        var view []int32 = p0[p1:p2]
        if p2 > len(p0) {
            panic("slice bounds out of range")
        }
        return view
    }(s, start, end)
    t = t16
    var t4 int
    var t15 int = len(t)
    t4 = t15
    var t13 string = _goml_ToString_isize_to_string(t4)
    _goml_runtime_core_string_println(t13)
    var t5 int32
    var index_1 int = 0
    var t12 int32 = t[index_1]
    t5 = t12
    var t10 string = _goml_ToString_i32_to_string(t5)
    _goml_runtime_core_string_println(t10)
    var t6 int32
    var index int = 1
    var t9 int32 = t[index]
    t6 = t9
    var t7 string = _goml_ToString_i32_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func _goml_Vec_i32_new() *_goml_vec_int32 {
    var t0 *_goml_vec_int32 = vec_new__int32()
    return t0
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
