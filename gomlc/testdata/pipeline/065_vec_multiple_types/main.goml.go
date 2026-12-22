package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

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

func vec_get__int32(vec *_goml_vec_int32, index int) int32 {
    return vec.items[index]
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
}

type _goml_vec_string struct {
    items []string
}

func vec_new__string() *_goml_vec_string {
    return &_goml_vec_string{
        items: nil,
    }
}

func vec_push__string(vec *_goml_vec_string, elem string) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
    return int(len(vec.items))
}

type _goml_vec_bool struct {
    items []bool
}

func vec_new__bool() *_goml_vec_bool {
    return &_goml_vec_bool{
        items: nil,
    }
}

func vec_push__bool(vec *_goml_vec_bool, elem bool) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__bool(vec *_goml_vec_bool, index int) bool {
    return vec.items[index]
}

func vec_len__bool(vec *_goml_vec_bool) int {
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

type _goml_Ordering uint8

func main0() struct{} {
    var vi *_goml_vec_int32 = _goml_Vec_i32_new()
    var elem_4 int32 = 42
    vec_push__int32(vi, elem_4)
    var val_i int32 = vec_get__int32(vi, 0)
    var len_i int = vec_len__int32(vi)
    var vs *_goml_vec_string = vec_new__string()
    var elem_3 string = "hello"
    vec_push__string(vs, elem_3)
    var elem_2 string = "world"
    vec_push__string(vs, elem_2)
    var val_s string = vec_get__string(vs, 1)
    var len_s int = vec_len__string(vs)
    var vb *_goml_vec_bool = vec_new__bool()
    var elem_1 bool = true
    vec_push__bool(vb, elem_1)
    var elem bool = false
    vec_push__bool(vb, elem)
    var val_b bool = vec_get__bool(vb, 0)
    var len_b int = vec_len__bool(vb)
    var t0 string = __goml_builtin_int32_to_string(val_i)
    var t24 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t24)
    var t2 string = __goml_builtin_int_to_string(len_i)
    var t21 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t21)
    var t19 string = _goml_ToString_string_to_string(val_s)
    _goml_runtime_core_string_println(t19)
    var t5 string = __goml_builtin_int_to_string(len_s)
    var t16 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t16)
    var t7 string = _goml_runtime_core_bool_to_string(val_b)
    var t13 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t13)
    var t9 string = __goml_builtin_int_to_string(len_b)
    var t10 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t10)
    return struct{}{}
}

func _goml_Vec_i32_new() *_goml_vec_int32 {
    return vec_new__int32()
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
    }
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
    }
}

func decimal_string(value uint64) string {
    if value == 0 {
        return "0"
    }
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    for remaining > 0 {
        var t17 uint64 = remaining % 10
        var t18 uint8 = uint8(uint64(t17))
        var t19 uint8 = t18 + 48
        vec_push__uint8(reversed, t19)
        var compound_old_1 uint64 = remaining
        var compound_value_1 uint64 = 10
        remaining = compound_old_1 / compound_value_1
    }
    var t1 int = vec_len__uint8(reversed)
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t2._1
}

func main() {
    main0()
}
