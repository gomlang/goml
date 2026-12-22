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

func vec_with_capacity__int32(capacity int) *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: make([]int32, 0, capacity),
    }
}

func vec_push__int32(vec *_goml_vec_int32, elem int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int32(vec *_goml_vec_int32, index int) int32 {
    return vec.items[index]
}

func vec_set__int32(vec *_goml_vec_int32, index int, value int32) struct{} {
    vec.items[index] = value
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

type _goml_Ordering uint8

func main0() struct{} {
    var t0 string
    var value int32 = 7
    t0 = __goml_builtin_int32_to_string(value)
    var t26 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t26)
    var get func(*_goml_vec_int32, int) int32 = vec_get__int32
    var push func(*_goml_vec_int32, int32) struct{} = vec_push__int32
    var values *_goml_vec_int32 = vec_new__int32()
    push(values, 11)
    push(values, 22)
    var t1 int32 = get(values, 1)
    var t23 string = _goml_ToString_i32_to_string(t1)
    _goml_runtime_core_string_println(t23)
    var make_slice func(*_goml_vec_int32, int, int) []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }
    var slice_get_value func([]int32, int) int32 = func(p0 []int32, p1 int) int32 {
        return p0[p1]
    }
    var view []int32 = make_slice(values, 0, 2)
    var t2 int32 = slice_get_value(view, 0)
    var t21 string = _goml_ToString_i32_to_string(t2)
    _goml_runtime_core_string_println(t21)
    var elem_1 int32 = 33
    vec_push__int32(values, elem_1)
    var t3 int = vec_len__int32(values)
    var t17 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t17)
    var index_1 int = 0
    var elem int32 = 44
    vec_set__int32(values, index_1, elem)
    var t4 int32
    var index int = 0
    t4 = vec_get__int32(values, index)
    var t13 string = _goml_ToString_i32_to_string(t4)
    _goml_runtime_core_string_println(t13)
    var copied *_goml_vec_int32 = _goml_Vec_i32_pushed(values, 55)
    var t5 int = vec_len__int32(values)
    var t10 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t10)
    var t6 int = vec_len__int32(copied)
    var t7 string = _goml_ToString_isize_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func _goml_Vec_i32_pushed(self *_goml_vec_int32, elem int32) *_goml_vec_int32 {
    var t0 int = vec_len__int32(self)
    var t1 int = t0 + 1
    var result *_goml_vec_int32 = vec_with_capacity__int32(t1)
    var index int = 0
    Loop_loop0:
    for {
        var t3 int = vec_len__int32(self)
        if index < t3 {
            var t5 int32 = vec_get__int32(self, index)
            vec_push__int32(result, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    vec_push__int32(result, elem)
    return result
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

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func signed_decimal_string(value int64) string {
    if value < 0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        return "-" + t3
    } else {
        var t5 uint64 = uint64(int64(value))
        return decimal_string(t5)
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
