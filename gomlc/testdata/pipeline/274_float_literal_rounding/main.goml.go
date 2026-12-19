package main

import (
    _goml_import_math "math"
)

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

func _goml_ffi_math_Float32bits(arg0 float32) uint32 {
    return _goml_import_math.Float32bits(arg0)
}

func _goml_ffi_math_Float32frombits(arg0 uint32) float32 {
    return _goml_import_math.Float32frombits(arg0)
}

func _goml_ffi_math_Float64bits(arg0 float64) uint64 {
    return _goml_import_math.Float64bits(arg0)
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
    var below float32 = 1
    var midpoint float32 = 1
    var above float32 = 1.0000001
    var t0 uint32
    var t36 uint32 = __goml_builtin_float32_to_bits(below)
    t0 = t36
    println__T_u32(t0)
    var t1 uint32
    var t35 uint32 = __goml_builtin_float32_to_bits(midpoint)
    t1 = t35
    var t33 string = _goml_ToString_u32_to_string(t1)
    _goml_runtime_core_string_println(t33)
    var t2 uint32
    var t32 uint32 = __goml_builtin_float32_to_bits(above)
    t2 = t32
    var t30 string = _goml_ToString_u32_to_string(t2)
    _goml_runtime_core_string_println(t30)
    var generic float32
    var value_1 float32 = 1.0000001
    generic = value_1
    var t3 uint32
    var t29 uint32 = __goml_builtin_float32_to_bits(generic)
    t3 = t29
    var t27 string = _goml_ToString_u32_to_string(t3)
    _goml_runtime_core_string_println(t27)
    var t4 float32
    var value uint32 = 1065353217
    var t26 float32 = __goml_builtin_float32_from_bits(value)
    t4 = t26
    var t5 int
    switch t4 {
    case 1.0000001:
        t5 = 1
    default:
        t5 = 0
    }
    var t6 string
    var t25 string = __goml_builtin_int_to_string(t5)
    t6 = t25
    var t23 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t23)
    var tiny32 float32 = 0
    var tiny64 float64 = 0
    var t7 uint32
    var t22 uint32 = __goml_builtin_float32_to_bits(tiny32)
    t7 = t22
    var t20 string = _goml_ToString_u32_to_string(t7)
    _goml_runtime_core_string_println(t20)
    var t8 uint64
    var t19 uint64 = __goml_builtin_float64_to_bits(tiny64)
    t8 = t19
    var t17 string = _goml_ToString_u64_to_string(t8)
    _goml_runtime_core_string_println(t17)
    var maximum32 float32 = 340282350000000000000000000000000000000
    var maximum64 float64 = 17976931348623157e292
    var t9 uint32
    var t16 uint32 = __goml_builtin_float32_to_bits(maximum32)
    t9 = t16
    var t14 string = _goml_ToString_u32_to_string(t9)
    _goml_runtime_core_string_println(t14)
    var t10 uint64
    var t13 uint64 = __goml_builtin_float64_to_bits(maximum64)
    t10 = t13
    var t11 string = _goml_ToString_u64_to_string(t10)
    _goml_runtime_core_string_println(t11)
    return struct{}{}
}

func println__T_u32(value uint32) struct{} {
    var t0 string
    var t2 string = __goml_builtin_uint32_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_u32_to_string(self uint32) string {
    var t0 uint64 = uint64(uint32(self))
    var t1 string = decimal_string(t0)
    return t1
}

func __goml_builtin_float32_to_bits(value float32) uint32 {
    var t0 uint32 = _goml_ffi_math_Float32bits(value)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_float32_from_bits(value uint32) float32 {
    var t0 float32 = _goml_ffi_math_Float32frombits(value)
    return t0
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

func _goml_ToString_u64_to_string(self uint64) string {
    var t0 string = decimal_string(self)
    return t0
}

func __goml_builtin_float64_to_bits(value float64) uint64 {
    var t0 uint64 = _goml_ffi_math_Float64bits(value)
    return t0
}

func __goml_builtin_uint32_to_string(value uint32) string {
    var t0 uint64 = uint64(uint32(value))
    var t1 string = decimal_string(t0)
    return t1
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
