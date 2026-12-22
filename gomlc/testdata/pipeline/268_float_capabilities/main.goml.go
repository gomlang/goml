package main

import (
    _goml_import_math "math"
)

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

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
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

func _goml_ffi_math_Float32bits(arg0 float32) uint32 {
    return _goml_import_math.Float32bits(arg0)
}

func _goml_ffi_math_Float32frombits(arg0 uint32) float32 {
    return _goml_import_math.Float32frombits(arg0)
}

func _goml_ffi_math_Float64frombits(arg0 uint64) float64 {
    return _goml_import_math.Float64frombits(arg0)
}

func _goml_ffi_math_Float64bits(arg0 float64) uint64 {
    return _goml_import_math.Float64bits(arg0)
}

type _goml_vec_uint32 struct {
    items []uint32
}

func vec_new__uint32() *_goml_vec_uint32 {
    return &_goml_vec_uint32{
        items: nil,
    }
}

func vec_push__uint32(vec *_goml_vec_uint32, elem uint32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__uint32(vec *_goml_vec_uint32, index int) uint32 {
    return vec.items[index]
}

func vec_set__uint32(vec *_goml_vec_uint32, index int, value uint32) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__uint32(vec *_goml_vec_uint32) int {
    return int(len(vec.items))
}

func vec_truncate__uint32(vec *_goml_vec_uint32, new_len int) struct{} {
    if new_len < 0 {
        panic("negative vector length")
    }
    if new_len < int(len(vec.items)) {
        clear(vec.items[new_len:int(len(vec.items))])
        vec.items = vec.items[0:new_len]
    }
    return struct{}{}
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_new__uint8() *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: nil,
    }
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

func vec_set__uint8(vec *_goml_vec_uint8, index int, value uint8) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
}

type _goml_Tuple2_bool_float64 struct {
    _0 bool
    _1 float64
}

type _goml_Tuple2_bool_uint64 struct {
    _0 bool
    _1 uint64
}

type _goml_Tuple2_string_bool struct {
    _0 string
    _1 bool
}

type _goml_Tuple2_uint64_bool struct {
    _0 uint64
    _1 bool
}

type _goml_Tuple2_bool_string struct {
    _0 bool
    _1 string
}

type _goml_Tuple2_bool_int struct {
    _0 bool
    _1 int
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
    var single float32 = 1.5
    var t0 uint32 = f32_to_bits(single)
    println__T_u32(t0)
    var t1 float32 = float32_from_bits(1069547520)
    var t2 string = _goml_ToString_f32_to_string(t1)
    println__T_string(t2)
    var t3 float64 = f32_to_f64(single)
    var t4 uint64 = f64_to_bits(t3)
    println__T_u64(t4)
    var t5 float32 = f64_to_f32(16777217)
    var t6 string = _goml_ToString_f32_to_string(t5)
    println__T_string(t6)
    var t7 float64 = float64_from_bits(4607182418800017408)
    var t8 string = _goml_ToString_f64_to_string(t7)
    println__T_string(t8)
    var t9 _goml_Tuple2_bool_float64 = string_parse_float64("0x1.8p+1")
    var t10 bool = t9._0
    var t11 float64 = t9._1
    println__T_bool(t10)
    println__T_f64(t11)
    var t12 _goml_Tuple2_bool_float64
    var value_4 string = "1.7976931348623157e308"
    t12 = __goml_builtin_string_parse_float64(value_4)
    var t13 bool = t12._0
    var t14 float64 = t12._1
    var t57 string = _goml_ToString_bool_to_string(t13)
    _goml_runtime_core_string_println(t57)
    var t15 uint64 = __goml_builtin_float64_to_bits(t14)
    var t54 string = _goml_ToString_u64_to_string(t15)
    _goml_runtime_core_string_println(t54)
    var t16 _goml_Tuple2_bool_float64
    var value_3 string = "5e-324"
    t16 = __goml_builtin_string_parse_float64(value_3)
    var t17 bool = t16._0
    var t18 float64 = t16._1
    var t51 string = _goml_ToString_bool_to_string(t17)
    _goml_runtime_core_string_println(t51)
    var t19 uint64 = __goml_builtin_float64_to_bits(t18)
    var t48 string = _goml_ToString_u64_to_string(t19)
    _goml_runtime_core_string_println(t48)
    var t20 _goml_Tuple2_bool_float64
    var value_2 string = "3.4028235e38"
    t20 = __goml_builtin_string_parse_float32(value_2)
    var t21 bool = t20._0
    var t22 float64 = t20._1
    var t45 string = _goml_ToString_bool_to_string(t21)
    _goml_runtime_core_string_println(t45)
    var t23 float32 = __goml_builtin_float64_to_float32(t22)
    var t24 uint32 = __goml_builtin_float32_to_bits(t23)
    var t41 string = _goml_ToString_u32_to_string(t24)
    _goml_runtime_core_string_println(t41)
    var t25 _goml_Tuple2_bool_float64
    var value_1 string = "1e309"
    t25 = __goml_builtin_string_parse_float64(value_1)
    var t26 bool = t25._0
    var t27 float64 = t25._1
    var t38 string = _goml_ToString_bool_to_string(t26)
    _goml_runtime_core_string_println(t38)
    var t36 string = _goml_ToString_f64_to_string(t27)
    _goml_runtime_core_string_println(t36)
    var t28 _goml_Tuple2_bool_float64
    var value string = "1e-400"
    t28 = __goml_builtin_string_parse_float64(value)
    var t29 bool = t28._0
    var t30 float64 = t28._1
    var t33 string = _goml_ToString_bool_to_string(t29)
    _goml_runtime_core_string_println(t33)
    var t31 string = _goml_ToString_f64_to_string(t30)
    _goml_runtime_core_string_println(t31)
    return struct{}{}
}

func println__T_u32(value uint32) struct{} {
    var t0 string = __goml_builtin_uint32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func f32_to_bits(self float32) uint32 {
    return _goml_ffi_math_Float32bits(self)
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func float32_from_bits(value uint32) float32 {
    return _goml_ffi_math_Float32frombits(value)
}

func _goml_ToString_f32_to_string(self float32) string {
    var t0 uint32 = _goml_ffi_math_Float32bits(self)
    var t1 uint64 = uint64(uint32(t0))
    return format_float_bits(t1, 23, 8, 127)
}

func println__T_u64(value uint64) struct{} {
    var t0 string = __goml_builtin_uint64_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func f32_to_f64(self float32) float64 {
    var t0 uint32 = _goml_ffi_math_Float32bits(self)
    var t1 uint64 = float32_bits_to_float64_bits(t0)
    return _goml_ffi_math_Float64frombits(t1)
}

func f64_to_bits(self float64) uint64 {
    return _goml_ffi_math_Float64bits(self)
}

func f64_to_f32(self float64) float32 {
    var t0 uint64 = _goml_ffi_math_Float64bits(self)
    var t1 uint32 = float64_bits_to_float32_bits(t0)
    return _goml_ffi_math_Float32frombits(t1)
}

func float64_from_bits(value uint64) float64 {
    return _goml_ffi_math_Float64frombits(value)
}

func _goml_ToString_f64_to_string(self float64) string {
    var t0 uint64 = _goml_ffi_math_Float64bits(self)
    return format_float_bits(t0, 52, 11, 1023)
}

func string_parse_float64(value string) _goml_Tuple2_bool_float64 {
    var t0 _goml_Tuple2_bool_uint64 = parsed_float_bits(value, 52, 1023)
    var t1 bool = t0._0
    var t2 uint64 = t0._1
    var t3 float64 = _goml_ffi_math_Float64frombits(t2)
    return _goml_Tuple2_bool_float64{
        _0: t1,
        _1: t3,
    }
}

func println__T_bool(value bool) struct{} {
    var t0 string = _goml_runtime_core_bool_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_f64(value float64) struct{} {
    var t0 string = __goml_builtin_float64_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_u32_to_string(self uint32) string {
    var t0 uint64 = uint64(uint32(self))
    return decimal_string(t0)
}

func __goml_builtin_float32_to_bits(value float32) uint32 {
    return _goml_ffi_math_Float32bits(value)
}

func _goml_ToString_u64_to_string(self uint64) string {
    return decimal_string(self)
}

func __goml_builtin_float64_to_bits(value float64) uint64 {
    return _goml_ffi_math_Float64bits(value)
}

func __goml_builtin_float64_to_float32(value float64) float32 {
    var t0 uint64 = _goml_ffi_math_Float64bits(value)
    var t1 uint32 = float64_bits_to_float32_bits(t0)
    return _goml_ffi_math_Float32frombits(t1)
}

func __goml_builtin_float64_to_string(value float64) string {
    var t0 uint64 = _goml_ffi_math_Float64bits(value)
    return format_float_bits(t0, 52, 11, 1023)
}

func __goml_builtin_string_parse_float64(value string) _goml_Tuple2_bool_float64 {
    var t0 _goml_Tuple2_bool_uint64 = parsed_float_bits(value, 52, 1023)
    var t1 bool = t0._0
    var t2 uint64 = t0._1
    var t3 float64 = _goml_ffi_math_Float64frombits(t2)
    return _goml_Tuple2_bool_float64{
        _0: t1,
        _1: t3,
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func __goml_builtin_string_parse_float32(value string) _goml_Tuple2_bool_float64 {
    var t0 _goml_Tuple2_bool_uint64 = parsed_float_bits(value, 23, 127)
    var t1 bool = t0._0
    var t2 uint64 = t0._1
    var t3 uint32 = uint32(uint64(t2))
    var t4 uint64 = float32_bits_to_float64_bits(t3)
    var t5 float64 = _goml_ffi_math_Float64frombits(t4)
    return _goml_Tuple2_bool_float64{
        _0: t1,
        _1: t5,
    }
}

func __goml_builtin_uint32_to_string(value uint32) string {
    var t0 uint64 = uint64(uint32(value))
    return decimal_string(t0)
}

func format_float_bits(bits uint64, mantissa_bits int, exponent_bits int, exponent_bias int) string {
    var t0 int = mantissa_bits + exponent_bits
    var sign_mask uint64 = 1 << t0
    var t1 uint64 = bits & sign_mask
    var negative bool = t1 != 0
    var t2 uint64 = 1 << exponent_bits
    var exponent_mask uint64 = t2 - 1
    var t3 uint64 = bits >> mantissa_bits
    var exponent uint64 = t3 & exponent_mask
    var t4 uint64 = 1 << mantissa_bits
    var t5 uint64 = t4 - 1
    var fraction uint64 = bits & t5
    if exponent == exponent_mask {
        if fraction == 0 {
            if negative {
                return "-inf"
            } else {
                return "inf"
            }
        } else {
            return "NaN"
        }
    } else {
        var t67 bool = exponent == 0
        var t68 bool
        if t67 {
            t68 = fraction == 0
        } else {
            t68 = false
        }
        if t68 {
            if negative {
                return "-0"
            } else {
                return "0"
            }
        }
    }
    var t7 bool = exponent == 0
    var t8 uint64
    if t7 {
        t8 = fraction
    } else {
        var t64 uint64 = 1 << mantissa_bits
        t8 = fraction | t64
    }
    var t9 bool = exponent == 0
    var t10 int
    if t9 {
        var t59 int = 1 - exponent_bias
        t10 = t59 - mantissa_bits
    } else {
        var t61 int = int(uint64(exponent))
        var t62 int = t61 - exponent_bias
        t10 = t62 - mantissa_bits
    }
    var exact_value _goml_FloatNatural = float_natural_from_u64(t8)
    var t11 bool = t10 >= 0
    var t12 int
    Shared_k3:
    for {
        if t11 {
            var shifted _goml_FloatNatural = float_natural_shift_left(exact_value, t10)
            var digits string = float_natural_decimal(shifted)
            var t15 bool = mantissa_bits == 23
            var t16 int
            if t15 {
                t16 = 9
            } else {
                t16 = 17
            }
            var t17 int = _goml_runtime_core_string_len(digits)
            var t18 bool = t17 < t16
            var t19 int
            if t18 {
                t19 = _goml_runtime_core_string_len(digits)
            } else {
                t19 = t16
            }
            var count int = 1
            for count <= t19 {
                var t22 _goml_Tuple2_string_bool = rounded_float_digits(digits, count)
                var t23 string = t22._0
                var t24 bool = t22._1
                var rounded string = trim_float_digits(t23)
                var t25 int = _goml_runtime_core_string_len(digits)
                var t26 int
                if t24 {
                    t26 = 1
                } else {
                    t26 = 0
                }
                var point int = t25 + t26
                var candidate string = fixed_float_text(rounded, point, negative)
                var t27 _goml_Tuple2_bool_uint64 = parsed_float_bits(candidate, mantissa_bits, exponent_bias)
                var t28 uint64 = t27._1
                if t28 == bits {
                    return candidate
                }
                var compound_old int = count
                var compound_value int = 1
                count = compound_old + compound_value
            }
            t12 = _goml_runtime_core_string_len(digits)
            break Shared_k3
        }
        var count_1 int = 0
        var t55 int = 0 - t10
        for count_1 < t55 {
            float_natural_multiply_small(exact_value, 5)
            var compound_old_2 int = count_1
            var compound_value_2 int = 1
            count_1 = compound_old_2 + compound_value_2
        }
        var digits_1 string = float_natural_decimal(exact_value)
        var t35 int = _goml_runtime_core_string_len(digits_1)
        var point_1 int = t35 + t10
        var t36 bool = mantissa_bits == 23
        var t37 int
        if t36 {
            t37 = 9
        } else {
            t37 = 17
        }
        var t38 int = _goml_runtime_core_string_len(digits_1)
        var t39 bool = t38 < t37
        var t40 int
        if t39 {
            t40 = _goml_runtime_core_string_len(digits_1)
        } else {
            t40 = t37
        }
        count_1 = 1
        for count_1 <= t40 {
            var t42 _goml_Tuple2_string_bool = rounded_float_digits(digits_1, count_1)
            var t43 string = t42._0
            var t44 bool = t42._1
            var rounded_1 string = trim_float_digits(t43)
            var t45 int
            if t44 {
                t45 = 1
            } else {
                t45 = 0
            }
            var t46 int = point_1 + t45
            var candidate_1 string = fixed_float_text(rounded_1, t46, negative)
            var t47 _goml_Tuple2_bool_uint64 = parsed_float_bits(candidate_1, mantissa_bits, exponent_bias)
            var t48 uint64 = t47._1
            if t48 == bits {
                return candidate_1
            }
            var compound_old_1 int = count_1
            var compound_value_1 int = 1
            count_1 = compound_old_1 + compound_value_1
        }
        t12 = point_1
        break Shared_k3
    }
    var t13 string = float_natural_decimal(exact_value)
    return fixed_float_text(t13, t12, negative)
}

func __goml_builtin_uint64_to_string(value uint64) string {
    return decimal_string(value)
}

func float32_bits_to_float64_bits(value uint32) uint64 {
    var t0 uint64 = uint64(uint32(value))
    var t1 uint64 = t0 & 2147483648
    var sign uint64 = t1 << 32
    var t2 uint32 = value >> 23
    var exponent uint32 = t2 & 255
    var fraction uint32 = value & 8388607
    switch exponent {
    case 255:
        if fraction == 0 {
            return sign | 9218868437227405312
        } else {
            return 9221120237041090560
        }
    case 0:
        if fraction == 0 {
            return sign
        }
        var high int = 0
        var remaining uint32 = fraction
        for remaining > 1 {
            var compound_old uint32 = remaining
            var compound_value int = 1
            remaining = compound_old >> compound_value
            var compound_old_1 int = high
            var compound_value_1 int = 1
            high = compound_old_1 + compound_value_1
        }
        var unbiased int = high - 149
        var t6 int = unbiased + 1023
        var t7 uint64 = uint64(int(t6))
        var t8 uint64 = t7 << 52
        var t9 uint64 = sign | t8
        var t10 uint64 = uint64(uint32(fraction))
        var t11 uint64 = 1 << high
        var t12 uint64 = t10 - t11
        var t13 int = 52 - high
        var t14 uint64 = t12 << t13
        return t9 | t14
    default:
        var t21 int = int(uint32(exponent))
        var t22 int = t21 - 127
        var t23 int = t22 + 1023
        var t24 uint64 = uint64(int(t23))
        var t25 uint64 = t24 << 52
        var t26 uint64 = sign | t25
        var t27 uint64 = uint64(uint32(fraction))
        var t28 uint64 = t27 << 29
        return t26 | t28
    }
}

func float64_bits_to_float32_bits(value uint64) uint32 {
    var t0 uint64 = value >> 32
    var t1 uint64 = t0 & 2147483648
    var sign uint32 = uint32(uint64(t1))
    var t2 uint64 = value >> 52
    var t3 uint64 = t2 & 2047
    var t4 int = int(uint64(t3))
    var exponent int = t4 - 1023
    var fraction uint64 = value & 4503599627370495
    var t5 bool = exponent == 1024
    var t6 bool
    if t5 {
        t6 = fraction != 0
    } else {
        t6 = false
    }
    if t6 {
        return 2143289344
    }
    if exponent > 127 {
        return sign | 2139095040
    }
    if exponent < -150 {
        return sign
    }
    var t7_lhs uint64 = 1
    var t7_rhs int = 52
    var t7 uint64 = t7_lhs << t7_rhs
    var mantissa uint64 = fraction | t7
    var t8 bool = exponent < -126
    var t9 int
    if t8 {
        var t29 int = -126 - exponent
        t9 = 29 + t29
    } else {
        t9 = 29
    }
    var retained uint64 = mantissa >> t9
    var t10_source int = 1
    var t10 uint64 = uint64(int(t10_source))
    var t11 int = t9 - 1
    var halfway uint64 = t10 << t11
    var t12 uint64 = halfway << 1
    var t13 uint64 = t12 - 1
    var discarded uint64 = mantissa & t13
    var t14 bool = discarded > halfway
    var t15 bool
    if t14 {
        t15 = true
    } else {
        if discarded == halfway {
            var t27 uint64 = retained & 1
            t15 = t27 != 0
        } else {
            t15 = false
        }
    }
    var t16 uint64
    if t15 {
        t16 = retained + 1
    } else {
        t16 = retained
    }
    var t17 bool = exponent < -126
    var t18 uint32
    if t17 {
        t18 = 0
    } else {
        var t22 int = exponent + 126
        var t23 uint32 = uint32(int(t22))
        t18 = t23 << 23
    }
    var t19 uint32 = uint32(uint64(t16))
    var t20 uint32 = t18 + t19
    return sign | t20
}

func parsed_float_bits(value string, mantissa_bits int, exponent_bias int) _goml_Tuple2_bool_uint64 {
    var parsed _goml_ParsedFloat = parse_float_text(value)
    var t0 bool = parsed.valid
    if !t0 {
        return _goml_Tuple2_bool_uint64{
            _0: false,
            _1: 0,
        }
    }
    var t2 bool = parsed.negative
    var t3 uint64
    if t2 {
        var t72 bool = mantissa_bits == 23
        var t73 int
        if t72 {
            t73 = 8
        } else {
            t73 = 11
        }
        var t74 int = mantissa_bits + t73
        t3 = 1 << t74
    } else {
        t3 = 0
    }
    var t4 bool = mantissa_bits == 23
    var t5 int
    if t4 {
        t5 = 8
    } else {
        t5 = 11
    }
    var t6 uint64 = 1 << t5
    var t7 uint64 = t6 - 1
    var exponent_mask uint64 = t7 << mantissa_bits
    var t8 int = parsed.special
    if t8 == 1 {
        var t56 uint64 = t3 | exponent_mask
        return _goml_Tuple2_bool_uint64{
            _0: true,
            _1: t56,
        }
    }
    var t58 int = parsed.special
    if t58 == 2 {
        var t60 int = mantissa_bits - 1
        var t61 uint64 = 1 << t60
        var t62 uint64 = exponent_mask | t61
        var t63 bool = mantissa_bits == 52
        var t64 uint64
        if t63 {
            t64 = 1
        } else {
            t64 = 0
        }
        var t65 uint64 = t62 | t64
        return _goml_Tuple2_bool_uint64{
            _0: true,
            _1: t65,
        }
    }
    var t67 _goml_FloatNatural = parsed.numerator
    var t68 bool
    var t70 *_goml_vec_uint32 = t67.words
    t68 = _goml_Vec_u32_is_empty(t70)
    if t68 {
        return _goml_Tuple2_bool_uint64{
            _0: true,
            _1: t3,
        }
    }
    var t10 bool = parsed.hexadecimal
    if !t10 {
        var t45 int = parsed.significant_digits
        var t46 int = parsed.decimal_exponent
        var decimal_position int = t45 + t46
        var t47 bool = mantissa_bits == 23
        var t48 int
        if t47 {
            t48 = 40
        } else {
            t48 = 310
        }
        var t49 bool = mantissa_bits == 23
        var t50 int
        if t49 {
            t50 = -46
        } else {
            t50 = -325
        }
        if decimal_position > t48 {
            var t52 uint64 = t3 | exponent_mask
            return _goml_Tuple2_bool_uint64{
                _0: false,
                _1: t52,
            }
        }
        if decimal_position < t50 {
            return _goml_Tuple2_bool_uint64{
                _0: true,
                _1: t3,
            }
        }
    }
    var t12 bool = parsed.hexadecimal
    var t13 bool = !t12
    var t14 bool
    if t13 {
        var t43 int = parsed.decimal_exponent
        t14 = t43 < 0
    } else {
        t14 = false
    }
    var t15 _goml_FloatNatural
    if t14 {
        var t38 int = parsed.decimal_exponent
        var t39 int = 0 - t38
        t15 = float_natural_power5(t39)
    } else {
        var words *_goml_vec_uint32 = vec_new__uint32()
        vec_push__uint32(words, 1)
        var t42 _goml_FloatNatural = _goml_FloatNatural{
            words: words,
        }
        t15 = t42
    }
    var t16 bool = parsed.hexadecimal
    var t17 bool = !t16
    var t18 bool
    if t17 {
        var t36 int = parsed.decimal_exponent
        t18 = t36 > 0
    } else {
        t18 = false
    }
    var t19 _goml_FloatNatural
    if t18 {
        var t30 _goml_FloatNatural = parsed.numerator
        var result _goml_FloatNatural = float_natural_copy(t30)
        var count int = 0
        Loop_loop0:
        for {
            var t31 int = parsed.decimal_exponent
            if count < t31 {
                float_natural_multiply_small(result, 5)
                var compound_old int = count
                var compound_value int = 1
                count = compound_old + compound_value
                continue Loop_loop0
            } else {
                break Loop_loop0
            }
        }
        t19 = result
    } else {
        t19 = parsed.numerator
    }
    var t20 bool = parsed.hexadecimal
    var t21 int
    if t20 {
        t21 = parsed.binary_exponent
    } else {
        t21 = parsed.decimal_exponent
    }
    var t22 _goml_Tuple2_uint64_bool = float_rational_bits(t19, t15, t21, mantissa_bits, exponent_bias)
    var t23 uint64 = t22._0
    var t24 bool = t22._1
    var t25 bool = !t24
    var t26 uint64 = t3 | t23
    return _goml_Tuple2_bool_uint64{
        _0: t25,
        _1: t26,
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

func float_natural_from_u64(value uint64) _goml_FloatNatural {
    var result _goml_FloatNatural
    var t8 *_goml_vec_uint32 = vec_new__uint32()
    var t9 _goml_FloatNatural = _goml_FloatNatural{
        words: t8,
    }
    result = t9
    if value != 0 {
        var t1 *_goml_vec_uint32 = result.words
        var t2 uint32 = uint32(uint64(value))
        vec_push__uint32(t1, t2)
        var t3 uint64 = value >> 32
        var high uint32 = uint32(uint64(t3))
        if high != 0 {
            var t5 *_goml_vec_uint32 = result.words
            vec_push__uint32(t5, high)
        }
    }
    return result
}

func float_natural_shift_left(value _goml_FloatNatural, bits int) _goml_FloatNatural {
    var t0 bool
    var t29 *_goml_vec_uint32 = value.words
    t0 = _goml_Vec_u32_is_empty(t29)
    if t0 {
        var t25 *_goml_vec_uint32 = vec_new__uint32()
        return _goml_FloatNatural{
            words: t25,
        }
    }
    if bits == 0 {
        return float_natural_copy(value)
    }
    var result _goml_FloatNatural
    var t23 *_goml_vec_uint32 = vec_new__uint32()
    var t24 _goml_FloatNatural = _goml_FloatNatural{
        words: t23,
    }
    result = t24
    var word_shift int = bits / 32
    var bit_shift int = bits % 32
    var index int = 0
    for index < word_shift {
        var t19 *_goml_vec_uint32 = result.words
        var elem uint32 = 0
        vec_push__uint32(t19, elem)
        var compound_old_1 int = index
        var compound_value_1 int = 1
        index = compound_old_1 + compound_value_1
    }
    var carry uint64 = 0
    index = 0
    Loop_loop1:
    for {
        var t5 *_goml_vec_uint32 = value.words
        var t6 int = vec_len__uint32(t5)
        if index < t6 {
            var t8 *_goml_vec_uint32 = value.words
            var word uint32 = vec_get__uint32(t8, index)
            var t9 uint64 = uint64(uint32(word))
            var t10 uint64 = t9 << bit_shift
            var shifted uint64 = t10 | carry
            var t11 *_goml_vec_uint32 = result.words
            var t12 uint32 = uint32(uint64(shifted))
            vec_push__uint32(t11, t12)
            carry = shifted >> 32
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    if carry != 0 {
        var t2 *_goml_vec_uint32 = result.words
        var t3 uint32 = uint32(uint64(carry))
        vec_push__uint32(t2, t3)
    }
    return result
}

func float_natural_decimal(value _goml_FloatNatural) string {
    var t0 bool
    var t24 *_goml_vec_uint32 = value.words
    t0 = _goml_Vec_u32_is_empty(t24)
    if t0 {
        return "0"
    }
    var current _goml_FloatNatural = float_natural_copy(value)
    var reversed *_goml_vec_uint8 = vec_new__uint8()
    Loop_loop0:
    for {
        var t16 bool
        var t22 *_goml_vec_uint32 = current.words
        t16 = _goml_Vec_u32_is_empty(t22)
        if !t16 {
            var t18 uint32 = float_natural_divide_small(current, 10)
            var t19 uint8 = uint8(uint32(t18))
            var t20 uint8 = t19 + 48
            vec_push__uint8(reversed, t20)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int = vec_len__uint8(reversed)
    var output *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(output, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
    return t2._1
}

func string_byte_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func rounded_float_digits(exact string, count int) _goml_Tuple2_string_bool {
    var t0 int = count + 1
    var output *_goml_vec_uint8 = vec_with_capacity__uint8(t0)
    var index int = 0
    for index < count {
        var t57 uint8 = _goml_runtime_core_string_byte_get(exact, index)
        vec_push__uint8(output, t57)
        var compound_old_3 int = index
        var compound_value_3 int = 1
        index = compound_old_3 + compound_value_3
    }
    var t1 int = _goml_runtime_core_string_len(exact)
    if count == t1 {
        var t52 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
        var t53 string = t52._1
        return _goml_Tuple2_string_bool{
            _0: t53,
            _1: false,
        }
    }
    var next uint8 = _goml_runtime_core_string_byte_get(exact, count)
    var trailing bool = false
    index = count + 1
    Loop_loop1:
    for {
        var t43 int = _goml_runtime_core_string_len(exact)
        if index < t43 {
            var t45 uint8 = _goml_runtime_core_string_byte_get(exact, index)
            if t45 != 48 {
                trailing = true
            }
            var compound_old_2 int = index
            var compound_value_2 int = 1
            index = compound_old_2 + compound_value_2
            continue
        } else {
            break Loop_loop1
        }
    }
    var t4 bool = next > 53
    var t5 bool
    if t4 {
        t5 = true
    } else {
        if next == 53 {
            if trailing {
                t5 = true
            } else {
                var t36 int = vec_len__uint8(output)
                var t37 int = t36 - 1
                var t38 uint8 = vec_get__uint8(output, t37)
                var t39 uint8 = t38 - 48
                var t40 uint8 = t39 % 2
                t5 = t40 == 1
            }
        } else {
            t5 = false
        }
    }
    if t5 {
        var index_1 int = vec_len__uint8(output)
        for index_1 > 0 {
            var compound_old_1 int = index_1
            var compound_value_1 int = 1
            index_1 = compound_old_1 - compound_value_1
            var t23 uint8 = vec_get__uint8(output, index_1)
            if t23 < 57 {
                var index_2 int = index_1
                var place uint8 = vec_get__uint8(output, index_2)
                var value uint8 = 1
                var t25 uint8 = place + value
                vec_set__uint8(output, index_2, t25)
                var t27 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
                var t28 string = t27._1
                return _goml_Tuple2_string_bool{
                    _0: t28,
                    _1: false,
                }
            } else {
                var index_3 int = index_1
                vec_get__uint8(output, index_3)
                var value_1 uint8 = 48
                vec_set__uint8(output, index_3, value_1)
                continue
            }
        }
        var t6 int = vec_len__uint8(output)
        var t7 int = t6 + 1
        var carried *_goml_vec_uint8 = vec_with_capacity__uint8(t7)
        var elem uint8 = 49
        vec_push__uint8(carried, elem)
        index_1 = 0
        Loop_loop3:
        for {
            var t11 int = vec_len__uint8(output)
            if index_1 < t11 {
                var t13 uint8 = vec_get__uint8(output, index_1)
                vec_push__uint8(carried, t13)
                var compound_old int = index_1
                var compound_value int = 1
                index_1 = compound_old + compound_value
                continue
            } else {
                break Loop_loop3
            }
        }
        var t8 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(carried)
        var t9 string = t8._1
        return _goml_Tuple2_string_bool{
            _0: t9,
            _1: true,
        }
    } else {
        var t32 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
        var t33 string = t32._1
        return _goml_Tuple2_string_bool{
            _0: t33,
            _1: false,
        }
    }
}

func trim_float_digits(value string) string {
    var length int = _goml_runtime_core_string_len(value)
    Loop_loop0:
    for {
        var t1 bool = length > 1
        var t2 bool
        if t1 {
            var t5 int = length - 1
            var t6 uint8 = _goml_runtime_core_string_byte_get(value, t5)
            t2 = t6 == 48
        } else {
            t2 = false
        }
        if t2 {
            var compound_old int = length
            var compound_value int = 1
            length = compound_old - compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    var start int = 0
    return string_byte_slice_1(value, start, length)
}

func fixed_float_text(digits string, decimal_point int, negative bool) string {
    var bytes *_goml_vec_uint8 = vec_new__uint8()
    if negative {
        var elem_5 uint8 = 45
        vec_push__uint8(bytes, elem_5)
    }
    var t0 bool = decimal_point <= 0
    Shared_k1:
    for {
        if t0 {
            var elem_2 uint8 = 48
            vec_push__uint8(bytes, elem_2)
            var elem_1 uint8 = 46
            vec_push__uint8(bytes, elem_1)
            var index int = 0
            var t11 int = 0 - decimal_point
            for index < t11 {
                var elem uint8 = 48
                vec_push__uint8(bytes, elem)
                var compound_old_1 int = index
                var compound_value_1 int = 1
                index = compound_old_1 + compound_value_1
            }
            index = 0
            Loop_loop1:
            for {
                var t3 int = _goml_runtime_core_string_len(digits)
                if index < t3 {
                    var t5 uint8 = _goml_runtime_core_string_byte_get(digits, index)
                    vec_push__uint8(bytes, t5)
                    var compound_old int = index
                    var compound_value int = 1
                    index = compound_old + compound_value
                    continue Loop_loop1
                } else {
                    break Loop_loop1
                }
            }
            break Shared_k1
        }
        var t18 int = _goml_runtime_core_string_len(digits)
        if decimal_point >= t18 {
            var index_1 int = 0
            Loop_loop2:
            for {
                var t24 int = _goml_runtime_core_string_len(digits)
                if index_1 < t24 {
                    var t26 uint8 = _goml_runtime_core_string_byte_get(digits, index_1)
                    vec_push__uint8(bytes, t26)
                    var compound_old_3 int = index_1
                    var compound_value_3 int = 1
                    index_1 = compound_old_3 + compound_value_3
                    continue Loop_loop2
                } else {
                    break Loop_loop2
                }
            }
            for index_1 < decimal_point {
                var elem_3 uint8 = 48
                vec_push__uint8(bytes, elem_3)
                var compound_old_2 int = index_1
                var compound_value_2 int = 1
                index_1 = compound_old_2 + compound_value_2
            }
            break Shared_k1
        }
        var index_2 int = 0
        for index_2 < decimal_point {
            var t42 uint8 = _goml_runtime_core_string_byte_get(digits, index_2)
            vec_push__uint8(bytes, t42)
            var compound_old_5 int = index_2
            var compound_value_5 int = 1
            index_2 = compound_old_5 + compound_value_5
        }
        var elem_4 uint8 = 46
        vec_push__uint8(bytes, elem_4)
        Loop_loop5:
        for {
            var t32 int = _goml_runtime_core_string_len(digits)
            if index_2 < t32 {
                var t34 uint8 = _goml_runtime_core_string_byte_get(digits, index_2)
                vec_push__uint8(bytes, t34)
                var compound_old_4 int = index_2
                var compound_value_4 int = 1
                index_2 = compound_old_4 + compound_value_4
                continue Loop_loop5
            } else {
                break Loop_loop5
            }
        }
        break Shared_k1
    }
    var t1 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t1._1
}

func float_natural_multiply_small(value _goml_FloatNatural, factor uint32) struct{} {
    if factor == 0 {
        var t18 *_goml_vec_uint32 = value.words
        _goml_Vec_u32_truncate(t18, 0)
        return struct{}{}
    }
    var carry uint64 = 0
    var index int = 0
    var t5 uint64 = uint64(uint32(factor))
    Loop_loop0:
    for {
        var t6 *_goml_vec_uint32 = value.words
        var t7 int = vec_len__uint32(t6)
        if index < t7 {
            var t9 *_goml_vec_uint32 = value.words
            var t10 uint32 = vec_get__uint32(t9, index)
            var t11 uint64 = uint64(uint32(t10))
            var t12 uint64 = t11 * t5
            var product uint64 = t12 + carry
            var place_container *_goml_vec_uint32 = value.words
            var index_1 int = index
            vec_get__uint32(place_container, index_1)
            var value_1 uint32 = uint32(uint64(product))
            vec_set__uint32(place_container, index_1, value_1)
            carry = product >> 32
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    if carry != 0 {
        var t2 *_goml_vec_uint32 = value.words
        var t3 uint32 = uint32(uint64(carry))
        vec_push__uint32(t2, t3)
        return struct{}{}
    } else {
        return struct{}{}
    }
}

func parse_float_text(value string) _goml_ParsedFloat {
    if string_equals_ascii_case(value, "nan") {
        var t169 _goml_FloatNatural
        var t171 *_goml_vec_uint32 = vec_new__uint32()
        var t172 _goml_FloatNatural = _goml_FloatNatural{
            words: t171,
        }
        t169 = t172
        return _goml_ParsedFloat{
            valid: true,
            negative: false,
            special: 2,
            numerator: t169,
            decimal_exponent: 0,
            binary_exponent: 0,
            hexadecimal: false,
            significant_digits: 0,
        }
    }
    var index int = 0
    var negative bool = false
    var t1 int = string_byte_len(value)
    var t2 bool = index < t1
    var t3 bool
    if t2 {
        var t163 uint8 = _goml_runtime_core_string_byte_get(value, index)
        if t163 == 43 {
            t3 = true
        } else {
            var t165 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t3 = t165 == 45
        }
    } else {
        t3 = false
    }
    if t3 {
        var t158 uint8 = _goml_runtime_core_string_byte_get(value, index)
        negative = t158 == 45
        var compound_old_10 int = index
        var compound_value_10 int = 1
        index = compound_old_10 + compound_value_10
    }
    var t4 int = string_byte_len(value)
    var special_text string = string_byte_slice(value, index, t4)
    var t5 bool = string_equals_ascii_case(special_text, "inf")
    var t6 bool
    if t5 {
        t6 = true
    } else {
        t6 = string_equals_ascii_case(special_text, "infinity")
    }
    if t6 {
        var t153 _goml_FloatNatural
        var t155 *_goml_vec_uint32 = vec_new__uint32()
        var t156 _goml_FloatNatural = _goml_FloatNatural{
            words: t155,
        }
        t153 = t156
        return _goml_ParsedFloat{
            valid: true,
            negative: negative,
            special: 1,
            numerator: t153,
            decimal_exponent: 0,
            binary_exponent: 0,
            hexadecimal: false,
            significant_digits: 0,
        }
    }
    var t7 int = index + 2
    var t8 int = string_byte_len(value)
    var t9 bool = t7 <= t8
    var t10 bool
    if t9 {
        var t150 uint8 = _goml_runtime_core_string_byte_get(value, index)
        t10 = t150 == 48
    } else {
        t10 = false
    }
    var t11 bool
    if t10 {
        var t140 int = index + 1
        var t141 uint8 = _goml_runtime_core_string_byte_get(value, t140)
        var t142 uint8
        var t144 bool = t141 >= 65
        var t145 bool
        if t144 {
            t145 = t141 <= 90
        } else {
            t145 = false
        }
        if t145 {
            var t146_lhs uint8 = 97
            var t146_rhs uint8 = 65
            var t146 uint8 = t146_lhs - t146_rhs
            t142 = t141 + t146
            t11 = t142 == 120
        } else {
            t142 = t141
            t11 = t142 == 120
        }
    } else {
        t11 = false
    }
    if t11 {
        var compound_old_9 int = index
        var compound_value_9 int = 2
        index = compound_old_9 + compound_value_9
    }
    var mantissa_start int = index
    var t12 int
    if t11 {
        t12 = 16
    } else {
        t12 = 10
    }
    var numerator _goml_FloatNatural = float_natural_zero()
    var saw_digit bool = false
    var saw_dot bool = false
    var fraction_digits int = 0
    var significant_digits int = 0
    var previous_digit bool = false
    var t90 uint32 = uint32(int(t12))
    Loop_loop0:
    for {
        var t91 int = _goml_runtime_core_string_len(value)
        if index < t91 {
            var current_1 uint8 = _goml_runtime_core_string_byte_get(value, index)
            var t93 _goml_Tuple2_bool_int = float_digit(current_1, t12)
            var t94 bool = t93._0
            var t95 int = t93._1
            if t94 {
                float_natural_multiply_small(numerator, t90)
                var t96 uint32 = uint32(int(t95))
                float_natural_add_small(numerator, t96)
                saw_digit = true
                previous_digit = true
                if saw_dot {
                    var compound_old_6 int = fraction_digits
                    var compound_value_6 int = 1
                    fraction_digits = compound_old_6 + compound_value_6
                }
                var t97 bool = significant_digits > 0
                var t98 bool
                if t97 {
                    t98 = true
                } else {
                    t98 = t95 != 0
                }
                if t98 {
                    var compound_old_5 int = significant_digits
                    var compound_value_5 int = 1
                    significant_digits = compound_old_5 + compound_value_5
                }
                var compound_old_4 int = index
                var compound_value_4 int = 1
                index = compound_old_4 + compound_value_4
                continue
            }
            if current_1 == 95 {
                var t107 int = index + 1
                var t108 int = _goml_runtime_core_string_len(value)
                if t107 >= t108 {
                    var t128 _goml_FloatNatural = float_natural_zero()
                    return _goml_ParsedFloat{
                        valid: false,
                        negative: false,
                        special: 0,
                        numerator: t128,
                        decimal_exponent: 0,
                        binary_exponent: 0,
                        hexadecimal: false,
                        significant_digits: 0,
                    }
                }
                var t110 int = index + 1
                var t111 uint8 = _goml_runtime_core_string_byte_get(value, t110)
                var t112 _goml_Tuple2_bool_int = float_digit(t111, t12)
                var t113 bool = t112._0
                var t114 bool
                if t11 {
                    t114 = !saw_digit
                } else {
                    t114 = false
                }
                var t115 bool
                if t114 {
                    t115 = index == mantissa_start
                } else {
                    t115 = false
                }
                var t116 bool = !previous_digit
                var t117 bool
                if t116 {
                    t117 = !t115
                } else {
                    t117 = false
                }
                var t118 bool
                if t117 {
                    t118 = true
                } else {
                    t118 = !t113
                }
                if t118 {
                    var t121 _goml_FloatNatural = float_natural_zero()
                    return _goml_ParsedFloat{
                        valid: false,
                        negative: false,
                        special: 0,
                        numerator: t121,
                        decimal_exponent: 0,
                        binary_exponent: 0,
                        hexadecimal: false,
                        significant_digits: 0,
                    }
                }
                previous_digit = false
                var compound_old_7 int = index
                var compound_value_7 int = 1
                index = compound_old_7 + compound_value_7
                continue
            }
            var t131 bool = current_1 == 46
            var t132 bool
            if t131 {
                t132 = !saw_dot
            } else {
                t132 = false
            }
            if t132 {
                saw_dot = true
                previous_digit = false
                var compound_old_8 int = index
                var compound_value_8 int = 1
                index = compound_old_8 + compound_value_8
                continue
            } else {
                break Loop_loop0
            }
        } else {
            break Loop_loop0
        }
    }
    if !saw_digit {
        var t88 _goml_FloatNatural = float_natural_zero()
        return _goml_ParsedFloat{
            valid: false,
            negative: false,
            special: 0,
            numerator: t88,
            decimal_exponent: 0,
            binary_exponent: 0,
            hexadecimal: false,
            significant_digits: 0,
        }
    }
    var t14 uint8
    if t11 {
        t14 = 112
    } else {
        t14 = 101
    }
    var t15 int = string_byte_len(value)
    var t16_lhs int = 9223372036854775807
    var t16_rhs int = 2048
    var t16 int = t16_lhs - t16_rhs
    var t17 int = t16 / 4
    var t18 bool = t15 <= t17
    var t19 int
    if t18 {
        var t84 int = _goml_runtime_core_string_len(value)
        var t85 int = t84 * 4
        t19 = t85 + 2048
    } else {
        t19 = 9223372036854775807
    }
    var exponent int = 0
    var exponent_negative bool = false
    var t20 int = string_byte_len(value)
    var t21 bool = index < t20
    var t22 bool
    if t21 {
        var t80 uint8 = _goml_runtime_core_string_byte_get(value, index)
        var t81 uint8 = ascii_lower(t80)
        t22 = t81 == t14
    } else {
        t22 = false
    }
    if t22 {
        var compound_old int = index
        var compound_value int = 1
        index = compound_old + compound_value
        var t35 int = string_byte_len(value)
        var t36 bool = index < t35
        var t37 bool
        if t36 {
            var t75 uint8 = string_byte_get(value, index)
            if t75 == 43 {
                t37 = true
            } else {
                var t77 uint8 = string_byte_get(value, index)
                t37 = t77 == 45
            }
        } else {
            t37 = false
        }
        if t37 {
            var t71 uint8 = string_byte_get(value, index)
            exponent_negative = t71 == 45
            var compound_old_3 int = index
            var compound_value_3 int = 1
            index = compound_old_3 + compound_value_3
        }
        var exponent_digits bool = false
        previous_digit = false
        Loop_loop1:
        for {
            var t40 int = string_byte_len(value)
            if index < t40 {
                var current uint8 = string_byte_get(value, index)
                var t42 bool = current >= 48
                var t43 bool
                if t42 {
                    t43 = current <= 57
                } else {
                    t43 = false
                }
                if t43 {
                    exponent_digits = true
                    previous_digit = true
                    var t44 uint8 = current - 48
                    var digit int = int(uint8(t44))
                    var t45 int = t19 - digit
                    var t46 int = t45 / 10
                    var t47 bool = exponent > t46
                    var t48 int
                    if t47 {
                        t48 = t19
                    } else {
                        var t51 int = exponent * 10
                        t48 = t51 + digit
                    }
                    exponent = t48
                    var compound_old_1 int = index
                    var compound_value_1 int = 1
                    index = compound_old_1 + compound_value_1
                    continue Loop_loop1
                }
                if current == 95 {
                    var t54 bool = !previous_digit
                    var t55 bool
                    if t54 {
                        t55 = true
                    } else {
                        var t67 int = index + 1
                        var t68 int = string_byte_len(value)
                        t55 = t67 >= t68
                    }
                    var t56 bool
                    if t55 {
                        t56 = true
                    } else {
                        var t64 int = index + 1
                        var t65 uint8 = string_byte_get(value, t64)
                        t56 = t65 < 48
                    }
                    var t57 bool
                    if t56 {
                        t57 = true
                    } else {
                        var t61 int = index + 1
                        var t62 uint8 = string_byte_get(value, t61)
                        t57 = t62 > 57
                    }
                    if t57 {
                        return invalid_parsed_float()
                    }
                    previous_digit = false
                    var compound_old_2 int = index
                    var compound_value_2 int = 1
                    index = compound_old_2 + compound_value_2
                    continue Loop_loop1
                } else {
                    break Loop_loop1
                }
            } else {
                break Loop_loop1
            }
        }
        if !exponent_digits {
            return invalid_parsed_float()
        }
    } else {
        if t11 {
            return invalid_parsed_float()
        }
    }
    var t23 int = string_byte_len(value)
    if index != t23 {
        return invalid_parsed_float()
    }
    if exponent_negative {
        exponent = 0 - exponent
    }
    var t25 int
    if t11 {
        t25 = 0
    } else {
        t25 = exponent - fraction_digits
    }
    var t26 int
    if t11 {
        var t28 int = fraction_digits * 4
        t26 = exponent - t28
    } else {
        t26 = 0
    }
    return _goml_ParsedFloat{
        valid: true,
        negative: negative,
        special: 0,
        numerator: numerator,
        decimal_exponent: t25,
        binary_exponent: t26,
        hexadecimal: t11,
        significant_digits: significant_digits,
    }
}

func float_natural_power5(exponent int) _goml_FloatNatural {
    var result _goml_FloatNatural
    var words *_goml_vec_uint32 = vec_new__uint32()
    vec_push__uint32(words, 1)
    var t4 _goml_FloatNatural = _goml_FloatNatural{
        words: words,
    }
    result = t4
    var count int = 0
    for count < exponent {
        float_natural_multiply_small(result, 5)
        var compound_old int = count
        var compound_value int = 1
        count = compound_old + compound_value
    }
    return result
}

func float_natural_copy(value _goml_FloatNatural) _goml_FloatNatural {
    var result _goml_FloatNatural
    var t10 *_goml_vec_uint32 = vec_new__uint32()
    var t11 _goml_FloatNatural = _goml_FloatNatural{
        words: t10,
    }
    result = t11
    var index int = 0
    Loop_loop0:
    for {
        var t0 *_goml_vec_uint32 = value.words
        var t1 int = vec_len__uint32(t0)
        if index < t1 {
            var t3 *_goml_vec_uint32 = result.words
            var t4 *_goml_vec_uint32 = value.words
            var t5 uint32 = vec_get__uint32(t4, index)
            vec_push__uint32(t3, t5)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return result
}

func float_rational_bits(numerator _goml_FloatNatural, denominator _goml_FloatNatural, binary_shift int, mantissa_bits int, exponent_bias int) _goml_Tuple2_uint64_bool {
    var t0 bool
    var t80 *_goml_vec_uint32 = numerator.words
    t0 = _goml_Vec_u32_is_empty(t80)
    if t0 {
        return _goml_Tuple2_uint64_bool{
            _0: 0,
            _1: false,
        }
    }
    var minimum_exponent int = 1 - exponent_bias
    var t1 int = float_natural_bit_length(numerator)
    var t2 int = float_natural_bit_length(denominator)
    var t3 int = t1 - t2
    var estimated_exponent int = t3 + binary_shift
    var t4 int = exponent_bias + 1
    if estimated_exponent > t4 {
        var t74 int = exponent_bias + exponent_bias
        var t75 int = t74 + 1
        var t76 uint64 = uint64(int(t75))
        var t77 uint64 = t76 << mantissa_bits
        return _goml_Tuple2_uint64_bool{
            _0: t77,
            _1: true,
        }
    }
    var t6 int = minimum_exponent - mantissa_bits
    var t7 int = t6 - 1
    if estimated_exponent < t7 {
        return _goml_Tuple2_uint64_bool{
            _0: 0,
            _1: false,
        }
    }
    var t9 bool = binary_shift >= 0
    var t10 _goml_FloatNatural
    if t9 {
        t10 = float_natural_shift_left(numerator, binary_shift)
    } else {
        t10 = float_natural_copy(numerator)
    }
    var t11 bool = binary_shift >= 0
    var t12 _goml_FloatNatural
    if t11 {
        t12 = float_natural_copy(denominator)
    } else {
        var t69 int = 0 - binary_shift
        t12 = float_natural_shift_left(denominator, t69)
    }
    var t13 int = float_natural_bit_length(t10)
    var t14 int = float_natural_bit_length(t12)
    var exponent int = t13 - t14
    var t15 bool = exponent >= 0
    var t16 int
    if t15 {
        var t63 _goml_FloatNatural = float_natural_shift_left(t12, exponent)
        t16 = float_natural_compare(t10, t63)
    } else {
        var t65 int = 0 - exponent
        var t66 _goml_FloatNatural = float_natural_shift_left(t10, t65)
        t16 = float_natural_compare(t66, t12)
    }
    if t16 < 0 {
        var compound_old_2 int = exponent
        var compound_value_2 int = 1
        exponent = compound_old_2 - compound_value_2
    }
    if exponent > exponent_bias {
        var t56 int = exponent_bias + exponent_bias
        var t57 int = t56 + 1
        var t58 uint64 = uint64(int(t57))
        var t59 uint64 = t58 << mantissa_bits
        return _goml_Tuple2_uint64_bool{
            _0: t59,
            _1: true,
        }
    }
    var t19 bool = exponent < minimum_exponent
    var t20 uint64
    if t19 {
        var t52 int = mantissa_bits - minimum_exponent
        t20 = float_rational_quotient(t10, t12, t52)
    } else {
        var t54 int = mantissa_bits - exponent
        t20 = float_rational_quotient(t10, t12, t54)
    }
    var mantissa uint64 = t20
    if exponent < minimum_exponent {
        if mantissa == 0 {
            return _goml_Tuple2_uint64_bool{
                _0: 0,
                _1: false,
            }
        }
        var t24 uint64 = 1 << mantissa_bits
        if mantissa >= t24 {
            var t26 uint64 = 1 << mantissa_bits
            var t27 uint64 = 1 << mantissa_bits
            var t28 uint64 = mantissa - t27
            var t29 uint64 = t26 | t28
            return _goml_Tuple2_uint64_bool{
                _0: t29,
                _1: false,
            }
        } else {
            return _goml_Tuple2_uint64_bool{
                _0: mantissa,
                _1: false,
            }
        }
    } else {
        var t32 int = mantissa_bits + 1
        var t33 uint64 = 1 << t32
        if mantissa >= t33 {
            var compound_old uint64 = mantissa
            var compound_value int = 1
            mantissa = compound_old >> compound_value
            var compound_old_1 int = exponent
            var compound_value_1 int = 1
            exponent = compound_old_1 + compound_value_1
        }
        if exponent > exponent_bias {
            var t36 int = exponent_bias + exponent_bias
            var t37 int = t36 + 1
            var t38 uint64 = uint64(int(t37))
            var t39 uint64 = t38 << mantissa_bits
            return _goml_Tuple2_uint64_bool{
                _0: t39,
                _1: true,
            }
        } else {
            var t41 int = exponent + exponent_bias
            var t42 uint64 = uint64(int(t41))
            var t43 uint64 = t42 << mantissa_bits
            var t44 uint64 = 1 << mantissa_bits
            var t45 uint64 = mantissa - t44
            var t46 uint64 = t43 | t45
            return _goml_Tuple2_uint64_bool{
                _0: t46,
                _1: false,
            }
        }
    }
}

func float_natural_zero() _goml_FloatNatural {
    var t0 *_goml_vec_uint32 = vec_new__uint32()
    return _goml_FloatNatural{
        words: t0,
    }
}

func float_natural_divide_small(value _goml_FloatNatural, divisor uint32) uint32 {
    var remainder uint64 = 0
    var t0 *_goml_vec_uint32 = value.words
    var index int = vec_len__uint32(t0)
    var t2 uint64 = uint64(uint32(divisor))
    var t3 uint64 = uint64(uint32(divisor))
    for index > 0 {
        var compound_old int = index
        var compound_value int = 1
        index = compound_old - compound_value
        var t7 uint64 = remainder << 32
        var t8 *_goml_vec_uint32 = value.words
        var t9 uint32 = vec_get__uint32(t8, index)
        var t10 uint64 = uint64(uint32(t9))
        var current uint64 = t7 | t10
        var place_container *_goml_vec_uint32 = value.words
        var index_1 int = index
        vec_get__uint32(place_container, index_1)
        var t11 uint64 = current / t2
        var value_1 uint32 = uint32(uint64(t11))
        vec_set__uint32(place_container, index_1, value_1)
        remainder = current % t3
    }
    float_natural_trim(value)
    return uint32(uint64(remainder))
}

func string_byte_get(self string, index int) uint8 {
    return _goml_runtime_core_string_byte_get(self, index)
}

func string_byte_slice(self string, start int, end int) string {
    var t0 bool = string_is_char_boundary(self, start)
    var t1 bool
    if t0 {
        t1 = string_is_char_boundary(self, end)
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_string_byte_slice(self, start, end)
    } else {
        return _goml_runtime_core_string_byte_slice(self, -1, -1)
    }
}

func string_equals_ascii_case(value string, expected string) bool {
    var t0 int = _goml_runtime_core_string_len(value)
    var t1 int = _goml_runtime_core_string_len(expected)
    if t0 != t1 {
        return false
    }
    var index int = 0
    var t3_lhs uint8 = 97
    var t3_rhs uint8 = 65
    var t3 uint8 = t3_lhs - t3_rhs
    Loop_loop0:
    for {
        var t4 int = _goml_runtime_core_string_len(value)
        if index < t4 {
            var t6 uint8 = _goml_runtime_core_string_byte_get(value, index)
            var t7 uint8
            var t13 bool = t6 >= 65
            var t14 bool
            if t13 {
                t14 = t6 <= 90
            } else {
                t14 = false
            }
            if t14 {
                t7 = t6 + t3
                var t8 uint8 = _goml_runtime_core_string_byte_get(expected, index)
                if t7 != t8 {
                    return false
                }
                var compound_old int = index
                var compound_value int = 1
                index = compound_old + compound_value
                continue
            }
            t7 = t6
            var t8 uint8 = _goml_runtime_core_string_byte_get(expected, index)
            if t7 != t8 {
                return false
            }
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    return true
}

func ascii_lower(value uint8) uint8 {
    var t0 bool = value >= 65
    var t1 bool
    if t0 {
        t1 = value <= 90
    } else {
        t1 = false
    }
    if t1 {
        var t2_lhs uint8 = 97
        var t2_rhs uint8 = 65
        var t2 uint8 = t2_lhs - t2_rhs
        return value + t2
    } else {
        return value
    }
}

func float_digit(value uint8, base int) _goml_Tuple2_bool_int {
    var t0 bool = value >= 48
    var t1 bool
    if t0 {
        t1 = value <= 57
    } else {
        t1 = false
    }
    var t2 int
    Shared_k1:
    for {
        if t1 {
            var t6 uint8 = value - 48
            t2 = int(uint8(t6))
            break Shared_k1
        }
        var t8 uint8
        var t28 bool = value >= 65
        var t29 bool
        if t28 {
            t29 = value <= 90
        } else {
            t29 = false
        }
        if t29 {
            var t30_lhs uint8 = 97
            var t30_rhs uint8 = 65
            var t30 uint8 = t30_lhs - t30_rhs
            t8 = value + t30
            var t9 bool = t8 >= 97
            var t10 bool
            if t9 {
                var t21 uint8
                var t23 bool = value >= 65
                var t24 bool
                if t23 {
                    t24 = value <= 90
                } else {
                    t24 = false
                }
                if t24 {
                    var t25_lhs uint8 = 97
                    var t25_rhs uint8 = 65
                    var t25 uint8 = t25_lhs - t25_rhs
                    t21 = value + t25
                    t10 = t21 <= 102
                } else {
                    t21 = value
                    t10 = t21 <= 102
                }
            } else {
                t10 = false
            }
            if t10 {
                var t11 uint8
                var t15 bool = value >= 65
                var t16 bool
                if t15 {
                    t16 = value <= 90
                } else {
                    t16 = false
                }
                if t16 {
                    var t17_lhs uint8 = 97
                    var t17_rhs uint8 = 65
                    var t17 uint8 = t17_lhs - t17_rhs
                    t11 = value + t17
                    var t12 uint8 = t11 - 97
                    var t13 uint8 = t12 + 10
                    t2 = int(uint8(t13))
                    break Shared_k1
                } else {
                    t11 = value
                    var t12 uint8 = t11 - 97
                    var t13 uint8 = t12 + 10
                    t2 = int(uint8(t13))
                    break Shared_k1
                }
            } else {
                return _goml_Tuple2_bool_int{
                    _0: false,
                    _1: 0,
                }
            }
        } else {
            t8 = value
            var t9 bool = t8 >= 97
            var t10 bool
            if t9 {
                var t21 uint8
                var t23 bool = value >= 65
                var t24 bool
                if t23 {
                    t24 = value <= 90
                } else {
                    t24 = false
                }
                if t24 {
                    var t25_lhs_1 uint8 = 97
                    var t25_rhs_1 uint8 = 65
                    var t25 uint8 = t25_lhs_1 - t25_rhs_1
                    t21 = value + t25
                    t10 = t21 <= 102
                } else {
                    t21 = value
                    t10 = t21 <= 102
                }
            } else {
                t10 = false
            }
            if t10 {
                var t11 uint8
                var t15 bool = value >= 65
                var t16 bool
                if t15 {
                    t16 = value <= 90
                } else {
                    t16 = false
                }
                if t16 {
                    var t17_lhs_1 uint8 = 97
                    var t17_rhs_1 uint8 = 65
                    var t17 uint8 = t17_lhs_1 - t17_rhs_1
                    t11 = value + t17
                    var t12 uint8 = t11 - 97
                    var t13 uint8 = t12 + 10
                    t2 = int(uint8(t13))
                    break Shared_k1
                } else {
                    t11 = value
                    var t12 uint8 = t11 - 97
                    var t13 uint8 = t12 + 10
                    t2 = int(uint8(t13))
                    break Shared_k1
                }
            } else {
                return _goml_Tuple2_bool_int{
                    _0: false,
                    _1: 0,
                }
            }
        }
    }
    if t2 < base {
        return _goml_Tuple2_bool_int{
            _0: true,
            _1: t2,
        }
    } else {
        return _goml_Tuple2_bool_int{
            _0: false,
            _1: 0,
        }
    }
}

func float_natural_add_small(value _goml_FloatNatural, addition uint32) struct{} {
    var carry uint64 = uint64(uint32(addition))
    var index int = 0
    for carry != 0 {
        var t1 *_goml_vec_uint32 = value.words
        var t2 int = vec_len__uint32(t1)
        if index == t2 {
            var t11 *_goml_vec_uint32 = value.words
            var elem uint32 = 0
            vec_push__uint32(t11, elem)
        }
        var t4 *_goml_vec_uint32 = value.words
        var t5 uint32 = vec_get__uint32(t4, index)
        var t6 uint64 = uint64(uint32(t5))
        var sum uint64 = t6 + carry
        var place_container *_goml_vec_uint32 = value.words
        var index_1 int = index
        vec_get__uint32(place_container, index_1)
        var value_1 uint32 = uint32(uint64(sum))
        vec_set__uint32(place_container, index_1, value_1)
        carry = sum >> 32
        var compound_old int = index
        var compound_value int = 1
        index = compound_old + compound_value
    }
    return struct{}{}
}

func invalid_parsed_float() _goml_ParsedFloat {
    var t0 _goml_FloatNatural
    var t2 *_goml_vec_uint32 = vec_new__uint32()
    var t3 _goml_FloatNatural = _goml_FloatNatural{
        words: t2,
    }
    t0 = t3
    return _goml_ParsedFloat{
        valid: false,
        negative: false,
        special: 0,
        numerator: t0,
        decimal_exponent: 0,
        binary_exponent: 0,
        hexadecimal: false,
        significant_digits: 0,
    }
}

func _goml_Vec_u32_is_empty(self *_goml_vec_uint32) bool {
    var t0 int = vec_len__uint32(self)
    return t0 == 0
}

func float_natural_bit_length(value _goml_FloatNatural) int {
    var t0 *_goml_vec_uint32 = value.words
    var t1 bool
    var t18 int = vec_len__uint32(t0)
    t1 = t18 == 0
    if t1 {
        return 0
    }
    var t2 *_goml_vec_uint32 = value.words
    var t3 *_goml_vec_uint32 = value.words
    var t4 int = vec_len__uint32(t3)
    var t5 int = t4 - 1
    var high uint32 = vec_get__uint32(t2, t5)
    var bits int = 0
    for high != 0 {
        var compound_old uint32 = high
        var compound_value int = 1
        high = compound_old >> compound_value
        var compound_old_1 int = bits
        var compound_value_1 int = 1
        bits = compound_old_1 + compound_value_1
    }
    var t6 *_goml_vec_uint32 = value.words
    var t7 int = vec_len__uint32(t6)
    var t8 int = t7 - 1
    var t9 int = t8 * 32
    return t9 + bits
}

func float_natural_compare(left _goml_FloatNatural, right _goml_FloatNatural) int {
    var t0 *_goml_vec_uint32 = left.words
    var t1 int = vec_len__uint32(t0)
    var t2 *_goml_vec_uint32 = right.words
    var t3 int = vec_len__uint32(t2)
    if t1 < t3 {
        return -1
    }
    var t20 *_goml_vec_uint32 = left.words
    var t21 int = vec_len__uint32(t20)
    var t22 *_goml_vec_uint32 = right.words
    var t23 int = vec_len__uint32(t22)
    if t21 > t23 {
        return 1
    }
    var t5 *_goml_vec_uint32 = left.words
    var index int = vec_len__uint32(t5)
    for index > 0 {
        var compound_old int = index
        var compound_value int = 1
        index = compound_old - compound_value
        var t9 *_goml_vec_uint32 = left.words
        var t10 uint32 = vec_get__uint32(t9, index)
        var t11 *_goml_vec_uint32 = right.words
        var t12 uint32 = vec_get__uint32(t11, index)
        if t10 < t12 {
            return -1
        }
        var t14 *_goml_vec_uint32 = left.words
        var t15 uint32 = vec_get__uint32(t14, index)
        var t16 *_goml_vec_uint32 = right.words
        var t17 uint32 = vec_get__uint32(t16, index)
        if t15 > t17 {
            return 1
        } else {
            continue
        }
    }
    return 0
}

func float_rational_quotient(numerator _goml_FloatNatural, denominator _goml_FloatNatural, shift int) uint64 {
    var t0 bool = shift >= 0
    var t1 _goml_FloatNatural
    if t0 {
        t1 = float_natural_shift_left(numerator, shift)
    } else {
        t1 = float_natural_copy(numerator)
    }
    var t2 bool = shift >= 0
    var t3 _goml_FloatNatural
    if t2 {
        t3 = float_natural_copy(denominator)
    } else {
        var t23 int = 0 - shift
        t3 = float_natural_shift_left(denominator, t23)
    }
    var quotient uint64 = 0
    Loop_loop0:
    for {
        var t11 int = float_natural_compare(t1, t3)
        if t11 >= 0 {
            var t13 int = float_natural_bit_length(t1)
            var t14 int = float_natural_bit_length(t3)
            var offset int = t13 - t14
            var part _goml_FloatNatural = float_natural_shift_left(t3, offset)
            var t15 int = float_natural_compare(t1, part)
            if t15 < 0 {
                var compound_old_2 int = offset
                var compound_value_2 int = 1
                offset = compound_old_2 - compound_value_2
                part = float_natural_shift_left(t3, offset)
            }
            float_natural_subtract(t1, part)
            var compound_old_1 uint64 = quotient
            var compound_value_1 uint64 = 1 << offset
            quotient = compound_old_1 | compound_value_1
            continue
        } else {
            break Loop_loop0
        }
    }
    var doubled _goml_FloatNatural = float_natural_shift_left(t1, 1)
    var rounding int = float_natural_compare(doubled, t3)
    var t4 bool = rounding > 0
    var t5 bool
    if t4 {
        t5 = true
    } else {
        if rounding == 0 {
            var t9 uint64 = quotient & 1
            t5 = t9 == 1
        } else {
            t5 = false
        }
    }
    if t5 {
        var compound_old uint64 = quotient
        var compound_value uint64 = 1
        quotient = compound_old + compound_value
    }
    return quotient
}

func float_natural_trim(value _goml_FloatNatural) struct{} {
    Loop_loop0:
    for {
        var t0 *_goml_vec_uint32 = value.words
        var t1 bool
        var t17 int = vec_len__uint32(t0)
        t1 = t17 == 0
        var t2 bool = !t1
        var t3 bool
        if t2 {
            var t10 *_goml_vec_uint32 = value.words
            var t11 *_goml_vec_uint32 = value.words
            var t12 int = vec_len__uint32(t11)
            var t13 int = t12 - 1
            var t14 uint32 = vec_get__uint32(t10, t13)
            t3 = t14 == 0
        } else {
            t3 = false
        }
        if t3 {
            var t4 *_goml_vec_uint32 = value.words
            var t5 *_goml_vec_uint32 = value.words
            var t6 int = vec_len__uint32(t5)
            var t7 int = t6 - 1
            vec_truncate__uint32(t4, t7)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func string_byte_slice_1(value string, start int, end int) string {
    var t0 bool = string_is_char_boundary(value, start)
    var t1 bool
    if t0 {
        t1 = string_is_char_boundary(value, end)
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_string_byte_slice(value, start, end)
    } else {
        return _goml_runtime_core_string_byte_slice(value, -1, -1)
    }
}

func _goml_Vec_u32_truncate(self *_goml_vec_uint32, len_ int) struct{} {
    vec_truncate__uint32(self, len_)
    return struct{}{}
}

func float_natural_subtract(value _goml_FloatNatural, other _goml_FloatNatural) struct{} {
    var base uint64 = 4294967296
    var borrow uint64 = 0
    var index int = 0
    Loop_loop0:
    for {
        var t1 *_goml_vec_uint32 = value.words
        var t2 int = vec_len__uint32(t1)
        if index < t2 {
            var t4 *_goml_vec_uint32 = other.words
            var t5 int = vec_len__uint32(t4)
            var t6 bool = index < t5
            var t7 uint64
            if t6 {
                var t18 *_goml_vec_uint32 = other.words
                var t19 uint32 = vec_get__uint32(t18, index)
                t7 = uint64(uint32(t19))
            } else {
                t7 = 0
            }
            var right uint64 = t7 + borrow
            var t8 *_goml_vec_uint32 = value.words
            var t9 uint32 = vec_get__uint32(t8, index)
            var left uint64 = uint64(uint32(t9))
            if left >= right {
                var place_container *_goml_vec_uint32 = value.words
                var index_1 int = index
                vec_get__uint32(place_container, index_1)
                var t13 uint64 = left - right
                var value_1 uint32 = uint32(uint64(t13))
                vec_set__uint32(place_container, index_1, value_1)
                borrow = 0
            } else {
                var place_container_1 *_goml_vec_uint32 = value.words
                var index_2 int = index
                vec_get__uint32(place_container_1, index_2)
                var t15 uint64 = base + left
                var t16 uint64 = t15 - right
                var value_2 uint32 = uint32(uint64(t16))
                vec_set__uint32(place_container_1, index_2, value_2)
                borrow = 1
            }
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    float_natural_trim(value)
    return struct{}{}
}

func string_is_char_boundary(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int = _goml_runtime_core_string_len(value)
        t1 = index > t9
    }
    if t1 {
        return false
    }
    var t2 int = _goml_runtime_core_string_len(value)
    if index == t2 {
        return true
    } else {
        var t4 uint8 = _goml_runtime_core_string_byte_get(value, index)
        var t5 uint8 = t4 & 192
        return t5 != 128
    }
}

func main() {
    main0()
}
