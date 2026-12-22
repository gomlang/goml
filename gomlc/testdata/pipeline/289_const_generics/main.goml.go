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

func array_get__6_int32(arr [6]int32, index int) int32 {
    return arr[index]
}

func array_get__3_int32(arr [3]int32, index int) int32 {
    return arr[index]
}

func array_get__3_uint8(arr [3]uint8, index int) uint8 {
    return arr[index]
}

func array_get__2_int32(arr [2]int32, index int) int32 {
    return arr[index]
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

type _goml_Token struct {}

type _goml_Buffer__const_3 struct {
    data [3]int32
}

type _goml_Ordering uint8

type _goml_Storage__i32__const_2 struct {
    _p0 [2]int32
    _tag uint8
}

func main0() struct{} {
    var values [6]int32 = [6]int32{1, 2, 3, 4, 5, 6}
    var t0 int32 = first_N_6(values)
    println__T_i32(t0)
    var t1 uint = 6
    println__T_usize(t1)
    var t2 [3]int32 = [3]int32{7, 8, 9}
    var t3 int32 = array_get__3_int32(t2, 0)
    var t40 string = _goml_ToString_i32_to_string(t3)
    _goml_runtime_core_string_println(t40)
    var t4 uint = 3
    var t38 string = _goml_ToString_usize_to_string(t4)
    _goml_runtime_core_string_println(t38)
    var t5 uint = 3
    var t36 string = _goml_ToString_usize_to_string(t5)
    _goml_runtime_core_string_println(t36)
    var t6 uint = 6
    var t34 string = _goml_ToString_usize_to_string(t6)
    _goml_runtime_core_string_println(t34)
    var t7 [3]int32 = [3]int32{9, 8, 7}
    var t8 int32 = array_get__3_int32(t7, 0)
    var t31 string = _goml_ToString_i32_to_string(t8)
    _goml_runtime_core_string_println(t31)
    var t9 [3]int32
    var result [3]int32 = t2
    var t24 int = 0
    var t25 int32 = result[t24]
    var t26 int32 = 1
    var t28 int32 = t25 + t26
    result[t24] = t28
    t9 = result
    var t10 int32 = total_N_3(t9)
    var t22 string = _goml_ToString_i32_to_string(t10)
    _goml_runtime_core_string_println(t22)
    var t11 [3]uint8 = [3]uint8{97, 98, 99}
    var bytes [3]uint8 = t11
    var t12 uint8 = array_get__3_uint8(bytes, 1)
    var t20 string = _goml_ToString_u8_to_string(t12)
    _goml_runtime_core_string_println(t20)
    var t13 [2]int32 = [2]int32{1, 2}
    var t17 int32 = array_get__2_int32(t13, 1)
    var t18 string = _goml_ToString_i32_to_string(t17)
    _goml_runtime_core_string_println(t18)
    var t14 uint = 3
    var t15 string = _goml_ToString_usize_to_string(t14)
    _goml_runtime_core_string_println(t15)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func first_N_6(values [6]int32) int32 {
    return array_get__6_int32(values, 0)
}

func println__T_usize(value uint) struct{} {
    var t0 string = __goml_builtin_uint_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func total_N_3(values [3]int32) int32 {
    var result int32 = 0
    var for_limit_source uint = 3
    var for_limit int = int(uint(for_limit_source))
    for for_index := 0; for_index < for_limit; for_index++ {
        var for_item int32 = values[for_index]
        result = result + for_item
    }
    return result
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_usize_to_string(self uint) string {
    var t0 uint64 = uint64(uint(self))
    return decimal_string(t0)
}

func _goml_ToString_u8_to_string(self uint8) string {
    var t0 uint64 = uint64(uint8(self))
    return decimal_string(t0)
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

func __goml_builtin_uint_to_string(value uint) string {
    var t0 uint64 = uint64(uint(value))
    return decimal_string(t0)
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
