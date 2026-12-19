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

const (
    _goml_WRAPPED_I8 int8 = -128
    _goml_WRAPPED_U8 uint8 = 255
    _goml_WRAPPED_PRODUCT uint8 = 0
    _goml_WRAPPED_DIVISION int8 = -128
    _goml_WRAPPED_NEGATION int8 = -128
    _goml_FORWARD_WRAPPED int8 = -128
    _goml_MAX_I8 int8 = 127
    _goml_NEGATIVE_ONE_I16 int16 = -1
    _goml_PREFIX string = "fixed"
)

func main0() struct{} {
    var t0_lhs int8 = 127
    var t0_rhs int8 = 1
    var t0 int8 = t0_lhs + t0_rhs
    println__T_i8(t0)
    var t1_lhs uint8 = 0
    var t1_rhs uint8 = 1
    var t1 uint8 = t1_lhs - t1_rhs
    println__T_u8(t1)
    var t2_lhs uint8 = 128
    var t2_rhs uint8 = 2
    var t2 uint8 = t2_lhs * t2_rhs
    println__T_u8(t2)
    var t3_lhs int8 = -128
    var t3_rhs int8 = -1
    var t3 int8 = t3_lhs / t3_rhs
    println__T_i8(t3)
    var t4_operand int8 = -128
    var t4 int8 = -t4_operand
    println__T_i8(t4)
    var t5_lhs int64 = 9223372036854775807
    var t5_rhs int64 = 1
    var t5 int64 = t5_lhs + t5_rhs
    println__T_i64(t5)
    var t6_lhs uint64 = 18446744073709551615
    var t6_rhs uint64 = 1
    var t6 uint64 = t6_lhs + t6_rhs
    println__T_u64(t6)
    println__T_i8(_goml_WRAPPED_I8)
    println__T_u8(_goml_WRAPPED_U8)
    println__T_u8(_goml_WRAPPED_PRODUCT)
    println__T_i8(_goml_WRAPPED_DIVISION)
    println__T_i8(_goml_WRAPPED_NEGATION)
    println__T_i8(_goml_FORWARD_WRAPPED)
    var t7_lhs int8 = _goml_MAX_I8
    var t7_rhs int8 = 1
    var t7 int8 = t7_lhs + t7_rhs
    println__T_i8(t7)
    var t8_lhs int8 = _goml_WRAPPED_I8
    var t8_rhs int8 = -1
    var t8 int8 = t8_lhs / t8_rhs
    println__T_i8(t8)
    var t9_operand int8 = _goml_WRAPPED_I8
    var t9 int8 = -t9_operand
    println__T_i8(t9)
    var converted_source int16 = _goml_NEGATIVE_ONE_I16
    var converted uint8 = uint8(int16(converted_source))
    println__T_u8(converted)
    var runtime_value int8 = 127
    var t10 int8 = runtime_value + 1
    println__T_i8(t10)
    var t11 string = _goml_PREFIX + " width"
    var t12 string = _goml_ToString_string_to_string(t11)
    _goml_runtime_core_string_println(t12)
    return struct{}{}
}

func println__T_i8(value int8) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int8_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_u8(value uint8) struct{} {
    var t0 string
    var t2 string = __goml_builtin_uint8_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_i64(value int64) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int64_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_u64(value uint64) struct{} {
    var t0 string
    var t2 string = __goml_builtin_uint64_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int8_to_string(value int8) string {
    var t0 int64 = int64(int8(value))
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

func __goml_builtin_uint8_to_string(value uint8) string {
    var t0 uint64 = uint64(uint8(value))
    var t1 string = decimal_string(t0)
    return t1
}

func __goml_builtin_int64_to_string(value int64) string {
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

func __goml_builtin_uint64_to_string(value uint64) string {
    var t0 string = decimal_string(value)
    return t0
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
