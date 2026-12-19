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
    var t59 _goml_Tuple2_bool_float64 = __goml_builtin_string_parse_float64(value_4)
    t12 = t59
    var t13 bool = t12._0
    var t14 float64 = t12._1
    var t57 string = _goml_ToString_bool_to_string(t13)
    _goml_runtime_core_string_println(t57)
    var t15 uint64
    var t56 uint64 = __goml_builtin_float64_to_bits(t14)
    t15 = t56
    var t54 string = _goml_ToString_u64_to_string(t15)
    _goml_runtime_core_string_println(t54)
    var t16 _goml_Tuple2_bool_float64
    var value_3 string = "5e-324"
    var t53 _goml_Tuple2_bool_float64 = __goml_builtin_string_parse_float64(value_3)
    t16 = t53
    var t17 bool = t16._0
    var t18 float64 = t16._1
    var t51 string = _goml_ToString_bool_to_string(t17)
    _goml_runtime_core_string_println(t51)
    var t19 uint64
    var t50 uint64 = __goml_builtin_float64_to_bits(t18)
    t19 = t50
    var t48 string = _goml_ToString_u64_to_string(t19)
    _goml_runtime_core_string_println(t48)
    var t20 _goml_Tuple2_bool_float64
    var value_2 string = "3.4028235e38"
    var t47 _goml_Tuple2_bool_float64 = __goml_builtin_string_parse_float32(value_2)
    t20 = t47
    var t21 bool = t20._0
    var t22 float64 = t20._1
    var t45 string = _goml_ToString_bool_to_string(t21)
    _goml_runtime_core_string_println(t45)
    var t23 float32
    var t44 float32 = __goml_builtin_float64_to_float32(t22)
    t23 = t44
    var t24 uint32
    var t43 uint32 = __goml_builtin_float32_to_bits(t23)
    t24 = t43
    var t41 string = _goml_ToString_u32_to_string(t24)
    _goml_runtime_core_string_println(t41)
    var t25 _goml_Tuple2_bool_float64
    var value_1 string = "1e309"
    var t40 _goml_Tuple2_bool_float64 = __goml_builtin_string_parse_float64(value_1)
    t25 = t40
    var t26 bool = t25._0
    var t27 float64 = t25._1
    var t38 string = _goml_ToString_bool_to_string(t26)
    _goml_runtime_core_string_println(t38)
    var t36 string = _goml_ToString_f64_to_string(t27)
    _goml_runtime_core_string_println(t36)
    var t28 _goml_Tuple2_bool_float64
    var value string = "1e-400"
    var t35 _goml_Tuple2_bool_float64 = __goml_builtin_string_parse_float64(value)
    t28 = t35
    var t29 bool = t28._0
    var t30 float64 = t28._1
    var t33 string = _goml_ToString_bool_to_string(t29)
    _goml_runtime_core_string_println(t33)
    var t31 string = _goml_ToString_f64_to_string(t30)
    _goml_runtime_core_string_println(t31)
    return struct{}{}
}

func println__T_u32(value uint32) struct{} {
    var t0 string
    var t2 string = __goml_builtin_uint32_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func f32_to_bits(self float32) uint32 {
    var t0 uint32 = _goml_ffi_math_Float32bits(self)
    return t0
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func float32_from_bits(value uint32) float32 {
    var t0 float32 = _goml_ffi_math_Float32frombits(value)
    return t0
}

func _goml_ToString_f32_to_string(self float32) string {
    var t0 uint32 = _goml_ffi_math_Float32bits(self)
    var t1 uint64 = uint64(uint32(t0))
    var t2 string = format_float_bits(t1, 23, 8, 127)
    return t2
}

func println__T_u64(value uint64) struct{} {
    var t0 string
    var t2 string = __goml_builtin_uint64_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func f32_to_f64(self float32) float64 {
    var t0 uint32 = _goml_ffi_math_Float32bits(self)
    var t1 uint64 = float32_bits_to_float64_bits(t0)
    var t2 float64 = _goml_ffi_math_Float64frombits(t1)
    return t2
}

func f64_to_bits(self float64) uint64 {
    var t0 uint64 = _goml_ffi_math_Float64bits(self)
    return t0
}

func f64_to_f32(self float64) float32 {
    var t0 uint64 = _goml_ffi_math_Float64bits(self)
    var t1 uint32 = float64_bits_to_float32_bits(t0)
    var t2 float32 = _goml_ffi_math_Float32frombits(t1)
    return t2
}

func float64_from_bits(value uint64) float64 {
    var t0 float64 = _goml_ffi_math_Float64frombits(value)
    return t0
}

func _goml_ToString_f64_to_string(self float64) string {
    var t0 uint64 = _goml_ffi_math_Float64bits(self)
    var t1 string = format_float_bits(t0, 52, 11, 1023)
    return t1
}

func string_parse_float64(value string) _goml_Tuple2_bool_float64 {
    var t0 _goml_Tuple2_bool_uint64 = parsed_float_bits(value, 52, 1023)
    var t1 bool = t0._0
    var t2 uint64 = t0._1
    var t3 float64 = _goml_ffi_math_Float64frombits(t2)
    var t4 _goml_Tuple2_bool_float64 = _goml_Tuple2_bool_float64{
        _0: t1,
        _1: t3,
    }
    return t4
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_f64(value float64) struct{} {
    var t0 string
    var t2 string = __goml_builtin_float64_to_string(value)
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

func _goml_ToString_u64_to_string(self uint64) string {
    var t0 string = decimal_string(self)
    return t0
}

func __goml_builtin_float64_to_bits(value float64) uint64 {
    var t0 uint64 = _goml_ffi_math_Float64bits(value)
    return t0
}

func __goml_builtin_float64_to_float32(value float64) float32 {
    var t0 uint64 = _goml_ffi_math_Float64bits(value)
    var t1 uint32 = float64_bits_to_float32_bits(t0)
    var t2 float32 = _goml_ffi_math_Float32frombits(t1)
    return t2
}

func __goml_builtin_float64_to_string(value float64) string {
    var t0 uint64 = _goml_ffi_math_Float64bits(value)
    var t1 string = format_float_bits(t0, 52, 11, 1023)
    return t1
}

func __goml_builtin_string_parse_float64(value string) _goml_Tuple2_bool_float64 {
    var t0 _goml_Tuple2_bool_uint64 = parsed_float_bits(value, 52, 1023)
    var t1 bool = t0._0
    var t2 uint64 = t0._1
    var t3 float64 = _goml_ffi_math_Float64frombits(t2)
    var t4 _goml_Tuple2_bool_float64 = _goml_Tuple2_bool_float64{
        _0: t1,
        _1: t3,
    }
    return t4
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func __goml_builtin_string_parse_float32(value string) _goml_Tuple2_bool_float64 {
    var t0 _goml_Tuple2_bool_uint64 = parsed_float_bits(value, 23, 127)
    var t1 bool = t0._0
    var t2 uint64 = t0._1
    var t3 uint32 = uint32(uint64(t2))
    var t4 uint64 = float32_bits_to_float64_bits(t3)
    var t5 float64 = _goml_ffi_math_Float64frombits(t4)
    var t6 _goml_Tuple2_bool_float64 = _goml_Tuple2_bool_float64{
        _0: t1,
        _1: t5,
    }
    return t6
}

func __goml_builtin_uint32_to_string(value uint32) string {
    var t0 uint64 = uint64(uint32(value))
    var t1 string = decimal_string(t0)
    return t1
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
    var t6 bool = exponent == exponent_mask
    if t6 {
        var t66 bool = fraction == 0
        if t66 {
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
            var t69 bool = fraction == 0
            t68 = t69
        } else {
            t68 = false
        }
        if t68 {
            if negative {
                return "-0"
            } else {
                return "0"
            }
        } else {}
    }
    var t7 bool = exponent == 0
    var t8 uint64
    if t7 {
        t8 = fraction
    } else {
        var t64 uint64 = 1 << mantissa_bits
        var t65 uint64 = fraction | t64
        t8 = t65
    }
    var t9 bool = exponent == 0
    var t10 int
    if t9 {
        var t59 int = 1 - exponent_bias
        var t60 int = t59 - mantissa_bits
        t10 = t60
    } else {
        var t61 int = int(uint64(exponent))
        var t62 int = t61 - exponent_bias
        var t63 int = t62 - mantissa_bits
        t10 = t63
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
            var t17 int
            var t34 int = _goml_runtime_core_string_len(digits)
            t17 = t34
            var t18 bool = t17 < t16
            var t19 int
            if t18 {
                var t33 int = _goml_runtime_core_string_len(digits)
                t19 = t33
            } else {
                t19 = t16
            }
            var count int = 1
            Loop_loop0:
            for {
                var t21 bool = count <= t19
                if t21 {
                    var t22 _goml_Tuple2_string_bool = rounded_float_digits(digits, count)
                    var t23 string = t22._0
                    var t24 bool = t22._1
                    var rounded string = trim_float_digits(t23)
                    var t25 int
                    var t32 int = _goml_runtime_core_string_len(digits)
                    t25 = t32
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
                    var t29 bool = t28 == bits
                    if t29 {
                        return candidate
                    } else {}
                    var compound_old int = count
                    var compound_value int = 1
                    var t30 int = compound_old + compound_value
                    count = t30
                    continue Loop_loop0
                } else {
                    break Loop_loop0
                }
            }
            var t20 int = _goml_runtime_core_string_len(digits)
            t12 = t20
            break Shared_k3
        } else {
            var count_1 int = 0
            var t55 int = 0 - t10
            Loop_loop1:
            for {
                var t56 bool = count_1 < t55
                if t56 {
                    float_natural_multiply_small(exact_value, 5)
                    var compound_old_2 int = count_1
                    var compound_value_2 int = 1
                    var t57 int = compound_old_2 + compound_value_2
                    count_1 = t57
                    continue Loop_loop1
                } else {
                    break Loop_loop1
                }
            }
            var digits_1 string = float_natural_decimal(exact_value)
            var t35 int
            var t54 int = _goml_runtime_core_string_len(digits_1)
            t35 = t54
            var point_1 int = t35 + t10
            var t36 bool = mantissa_bits == 23
            var t37 int
            if t36 {
                t37 = 9
            } else {
                t37 = 17
            }
            var t38 int
            var t53 int = _goml_runtime_core_string_len(digits_1)
            t38 = t53
            var t39 bool = t38 < t37
            var t40 int
            if t39 {
                var t52 int = _goml_runtime_core_string_len(digits_1)
                t40 = t52
            } else {
                t40 = t37
            }
            count_1 = 1
            Loop_loop2:
            for {
                var t41 bool = count_1 <= t40
                if t41 {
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
                    var t49 bool = t48 == bits
                    if t49 {
                        return candidate_1
                    } else {}
                    var compound_old_1 int = count_1
                    var compound_value_1 int = 1
                    var t50 int = compound_old_1 + compound_value_1
                    count_1 = t50
                    continue Loop_loop2
                } else {
                    break Loop_loop2
                }
            }
            t12 = point_1
            break Shared_k3
        }
    }
    var t13 string = float_natural_decimal(exact_value)
    var t14 string = fixed_float_text(t13, t12, negative)
    return t14
}

func __goml_builtin_uint64_to_string(value uint64) string {
    var t0 string = decimal_string(value)
    return t0
}

func float32_bits_to_float64_bits(value uint32) uint64 {
    var t0 uint64 = uint64(uint32(value))
    var t1 uint64 = t0 & 2147483648
    var sign uint64 = t1 << 32
    var t2 uint32 = value >> 23
    var exponent uint32 = t2 & 255
    var fraction uint32 = value & 8388607
    var t3 bool = exponent == 255
    if t3 {
        var t4 bool = fraction == 0
        if t4 {
            var t5 uint64 = sign | 9218868437227405312
            return t5
        } else {
            return 9221120237041090560
        }
    } else {
        var t6 bool = exponent == 0
        if t6 {
            var t7 bool = fraction == 0
            if t7 {
                return sign
            } else {
                var high int = 0
                var remaining uint32 = fraction
                Loop_loop0:
                for {
                    var t18 bool = remaining > 1
                    if t18 {
                        var compound_old uint32 = remaining
                        var compound_value int = 1
                        var t19 uint32 = compound_old >> compound_value
                        remaining = t19
                        var compound_old_1 int = high
                        var compound_value_1 int = 1
                        var t21 int = compound_old_1 + compound_value_1
                        high = t21
                        continue
                    } else {
                        break Loop_loop0
                    }
                }
                var unbiased int = high - 149
                var t8 int = unbiased + 1023
                var t9 uint64 = uint64(int(t8))
                var t10 uint64 = t9 << 52
                var t11 uint64 = sign | t10
                var t12 uint64 = uint64(uint32(fraction))
                var t13 uint64 = 1 << high
                var t14 uint64 = t12 - t13
                var t15 int = 52 - high
                var t16 uint64 = t14 << t15
                var t17 uint64 = t11 | t16
                return t17
            }
        } else {
            var t23 int = int(uint32(exponent))
            var t24 int = t23 - 127
            var t25 int = t24 + 1023
            var t26 uint64 = uint64(int(t25))
            var t27 uint64 = t26 << 52
            var t28 uint64 = sign | t27
            var t29 uint64 = uint64(uint32(fraction))
            var t30 uint64 = t29 << 29
            var t31 uint64 = t28 | t30
            return t31
        }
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
        var t34 bool = fraction != 0
        t6 = t34
    } else {
        t6 = false
    }
    if t6 {
        return 2143289344
    } else {
        var t31 bool = exponent > 127
        if t31 {
            var t32 uint32 = sign | 2139095040
            return t32
        } else {
            var t33 bool = exponent < -150
            if t33 {
                return sign
            } else {}
        }
    }
    var t7_lhs uint64 = 1
    var t7_rhs int = 52
    var t7 uint64 = t7_lhs << t7_rhs
    var mantissa uint64 = fraction | t7
    var t8 bool = exponent < -126
    var t9 int
    if t8 {
        var t29 int = -126 - exponent
        var t30 int = 29 + t29
        t9 = t30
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
        var t26 bool = discarded == halfway
        if t26 {
            var t27 uint64 = retained & 1
            var t28 bool = t27 != 0
            t15 = t28
        } else {
            t15 = false
        }
    }
    var t16 uint64
    if t15 {
        var t25 uint64 = retained + 1
        t16 = t25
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
        var t24 uint32 = t23 << 23
        t18 = t24
    }
    var t19 uint32 = uint32(uint64(t16))
    var t20 uint32 = t18 + t19
    var t21 uint32 = sign | t20
    return t21
}

func parsed_float_bits(value string, mantissa_bits int, exponent_bias int) _goml_Tuple2_bool_uint64 {
    var parsed _goml_ParsedFloat = parse_float_text(value)
    var t0 bool = parsed.valid
    var t1 bool = !t0
    if t1 {
        var t76 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
            _0: false,
            _1: 0,
        }
        return t76
    } else {}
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
        var t75 uint64 = 1 << t74
        t3 = t75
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
    var t9 bool = t8 == 1
    if t9 {
        var t56 uint64 = t3 | exponent_mask
        var t57 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
            _0: true,
            _1: t56,
        }
        return t57
    } else {
        var t58 int = parsed.special
        var t59 bool = t58 == 2
        if t59 {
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
            var t66 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
                _0: true,
                _1: t65,
            }
            return t66
        } else {
            var t67 _goml_FloatNatural = parsed.numerator
            var t68 bool
            var t70 *_goml_vec_uint32 = t67.words
            var t71 bool = _goml_Vec_u32_is_empty(t70)
            t68 = t71
            if t68 {
                var t69 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
                    _0: true,
                    _1: t3,
                }
                return t69
            } else {}
        }
    }
    var t10 bool = parsed.hexadecimal
    var t11 bool = !t10
    if t11 {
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
        var t51 bool = decimal_position > t48
        if t51 {
            var t52 uint64 = t3 | exponent_mask
            var t53 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
                _0: false,
                _1: t52,
            }
            return t53
        } else {
            var t54 bool = decimal_position < t50
            if t54 {
                var t55 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
                    _0: true,
                    _1: t3,
                }
                return t55
            } else {}
        }
    } else {}
    var t12 bool = parsed.hexadecimal
    var t13 bool = !t12
    var t14 bool
    if t13 {
        var t43 int = parsed.decimal_exponent
        var t44 bool = t43 < 0
        t14 = t44
    } else {
        t14 = false
    }
    var t15 _goml_FloatNatural
    if t14 {
        var t38 int = parsed.decimal_exponent
        var t39 int = 0 - t38
        var t40 _goml_FloatNatural = float_natural_power5(t39)
        t15 = t40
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
        var t37 bool = t36 > 0
        t18 = t37
    } else {
        t18 = false
    }
    var t19 _goml_FloatNatural
    Shared_k8:
    for {
        if t18 {
            var t30 _goml_FloatNatural = parsed.numerator
            var result _goml_FloatNatural = float_natural_copy(t30)
            var count int = 0
            Loop_loop0:
            for {
                var t31 int = parsed.decimal_exponent
                var t32 bool = count < t31
                if t32 {
                    float_natural_multiply_small(result, 5)
                    var compound_old int = count
                    var compound_value int = 1
                    var t33 int = compound_old + compound_value
                    count = t33
                    continue Loop_loop0
                } else {
                    break Loop_loop0
                }
            }
            t19 = result
            break Shared_k8
        } else {
            var t35 _goml_FloatNatural = parsed.numerator
            t19 = t35
            break Shared_k8
        }
    }
    var t20 bool = parsed.hexadecimal
    var t21 int
    if t20 {
        var t28 int = parsed.binary_exponent
        t21 = t28
    } else {
        var t29 int = parsed.decimal_exponent
        t21 = t29
    }
    var t22 _goml_Tuple2_uint64_bool = float_rational_bits(t19, t15, t21, mantissa_bits, exponent_bias)
    var t23 uint64 = t22._0
    var t24 bool = t22._1
    var t25 bool = !t24
    var t26 uint64 = t3 | t23
    var t27 _goml_Tuple2_bool_uint64 = _goml_Tuple2_bool_uint64{
        _0: t25,
        _1: t26,
    }
    return t27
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

func float_natural_from_u64(value uint64) _goml_FloatNatural {
    var result _goml_FloatNatural
    var t8 *_goml_vec_uint32 = vec_new__uint32()
    var t9 _goml_FloatNatural = _goml_FloatNatural{
        words: t8,
    }
    result = t9
    var t0 bool = value != 0
    if t0 {
        var t1 *_goml_vec_uint32 = result.words
        var t2 uint32 = uint32(uint64(value))
        vec_push__uint32(t1, t2)
        var t3 uint64 = value >> 32
        var high uint32 = uint32(uint64(t3))
        var t4 bool = high != 0
        if t4 {
            var t5 *_goml_vec_uint32 = result.words
            vec_push__uint32(t5, high)
        } else {}
    } else {}
    return result
}

func float_natural_shift_left(value _goml_FloatNatural, bits int) _goml_FloatNatural {
    var t0 bool
    var t29 *_goml_vec_uint32 = value.words
    var t30 bool = _goml_Vec_u32_is_empty(t29)
    t0 = t30
    if t0 {
        var t25 *_goml_vec_uint32 = vec_new__uint32()
        var t26 _goml_FloatNatural = _goml_FloatNatural{
            words: t25,
        }
        return t26
    } else {
        var t27 bool = bits == 0
        if t27 {
            var t28 _goml_FloatNatural = float_natural_copy(value)
            return t28
        } else {}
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
    Loop_loop0:
    for {
        var t18 bool = index < word_shift
        if t18 {
            var t19 *_goml_vec_uint32 = result.words
            var elem uint32 = 0
            vec_push__uint32(t19, elem)
            var compound_old_1 int = index
            var compound_value_1 int = 1
            var t20 int = compound_old_1 + compound_value_1
            index = t20
            continue
        } else {
            break Loop_loop0
        }
    }
    var carry uint64 = 0
    index = 0
    Loop_loop1:
    for {
        var t5 *_goml_vec_uint32 = value.words
        var t6 int
        var t17 int = vec_len__uint32(t5)
        t6 = t17
        var t7 bool = index < t6
        if t7 {
            var t8 *_goml_vec_uint32 = value.words
            var word uint32 = vec_get__uint32(t8, index)
            var t9 uint64 = uint64(uint32(word))
            var t10 uint64 = t9 << bit_shift
            var shifted uint64 = t10 | carry
            var t11 *_goml_vec_uint32 = result.words
            var t12 uint32 = uint32(uint64(shifted))
            vec_push__uint32(t11, t12)
            var t13 uint64 = shifted >> 32
            carry = t13
            var compound_old int = index
            var compound_value int = 1
            var t14 int = compound_old + compound_value
            index = t14
            continue
        } else {
            break Loop_loop1
        }
    }
    var t1 bool = carry != 0
    if t1 {
        var t2 *_goml_vec_uint32 = result.words
        var t3 uint32 = uint32(uint64(carry))
        vec_push__uint32(t2, t3)
    } else {}
    return result
}

func float_natural_decimal(value _goml_FloatNatural) string {
    var t0 bool
    var t24 *_goml_vec_uint32 = value.words
    var t25 bool = _goml_Vec_u32_is_empty(t24)
    t0 = t25
    if t0 {
        return "0"
    } else {}
    var current _goml_FloatNatural = float_natural_copy(value)
    var reversed *_goml_vec_uint8 = vec_new__uint8()
    Loop_loop0:
    for {
        var t16 bool
        var t22 *_goml_vec_uint32 = current.words
        var t23 bool = _goml_Vec_u32_is_empty(t22)
        t16 = t23
        var t17 bool = !t16
        if t17 {
            var t18 uint32 = float_natural_divide_small(current, 10)
            var t19 uint8 = uint8(uint32(t18))
            var t20 uint8 = t19 + 48
            vec_push__uint8(reversed, t20)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t15 int = vec_len__uint8(reversed)
    t1 = t15
    var output *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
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
            vec_push__uint8(output, t9)
            var compound_old int = offset
            var compound_value int = 1
            var t10 int = compound_old + compound_value
            offset = t10
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
    var t3 string = t2._1
    return t3
}

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func rounded_float_digits(exact string, count int) _goml_Tuple2_string_bool {
    var t0 int = count + 1
    var output *_goml_vec_uint8 = vec_with_capacity__uint8(t0)
    var index int = 0
    Loop_loop0:
    for {
        var t56 bool = index < count
        if t56 {
            var t57 uint8
            var t61 uint8 = _goml_runtime_core_string_byte_get(exact, index)
            t57 = t61
            vec_push__uint8(output, t57)
            var compound_old_3 int = index
            var compound_value_3 int = 1
            var t58 int = compound_old_3 + compound_value_3
            index = t58
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var t55 int = _goml_runtime_core_string_len(exact)
    t1 = t55
    var t2 bool = count == t1
    if t2 {
        var t52 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
        var t53 string = t52._1
        var t54 _goml_Tuple2_string_bool = _goml_Tuple2_string_bool{
            _0: t53,
            _1: false,
        }
        return t54
    } else {}
    var next uint8
    var t51 uint8 = _goml_runtime_core_string_byte_get(exact, count)
    next = t51
    var trailing bool = false
    var t3 int = count + 1
    index = t3
    Loop_loop1:
    for {
        var t43 int
        var t50 int = _goml_runtime_core_string_len(exact)
        t43 = t50
        var t44 bool = index < t43
        if t44 {
            var t45 uint8
            var t49 uint8 = _goml_runtime_core_string_byte_get(exact, index)
            t45 = t49
            var t46 bool = t45 != 48
            if t46 {
                trailing = true
            } else {}
            var compound_old_2 int = index
            var compound_value_2 int = 1
            var t47 int = compound_old_2 + compound_value_2
            index = t47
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
        var t35 bool = next == 53
        if t35 {
            if trailing {
                t5 = true
            } else {
                var t36 int
                var t42 int = vec_len__uint8(output)
                t36 = t42
                var t37 int = t36 - 1
                var t38 uint8 = vec_get__uint8(output, t37)
                var t39 uint8 = t38 - 48
                var t40 uint8 = t39 % 2
                var t41 bool = t40 == 1
                t5 = t41
            }
        } else {
            t5 = false
        }
    }
    if t5 {
        var index_1 int
        var t31 int = vec_len__uint8(output)
        index_1 = t31
        Loop_loop2:
        for {
            var t20 bool = index_1 > 0
            if t20 {
                var compound_old_1 int = index_1
                var compound_value_1 int = 1
                var t21 int = compound_old_1 - compound_value_1
                index_1 = t21
                var t23 uint8 = vec_get__uint8(output, index_1)
                var t24 bool = t23 < 57
                if t24 {
                    var index_2 int = index_1
                    var place uint8 = vec_get__uint8(output, index_2)
                    var value uint8 = 1
                    var t25 uint8 = place + value
                    vec_set__uint8(output, index_2, t25)
                    var t27 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
                    var t28 string = t27._1
                    var t29 _goml_Tuple2_string_bool = _goml_Tuple2_string_bool{
                        _0: t28,
                        _1: false,
                    }
                    return t29
                } else {
                    var index_3 int = index_1
                    vec_get__uint8(output, index_3)
                    var value_1 uint8 = 48
                    vec_set__uint8(output, index_3, value_1)
                    continue
                }
            } else {
                break Loop_loop2
            }
        }
        var t6 int
        var t19 int = vec_len__uint8(output)
        t6 = t19
        var t7 int = t6 + 1
        var carried *_goml_vec_uint8 = vec_with_capacity__uint8(t7)
        var elem uint8 = 49
        vec_push__uint8(carried, elem)
        index_1 = 0
        Loop_loop3:
        for {
            var t11 int
            var t17 int = vec_len__uint8(output)
            t11 = t17
            var t12 bool = index_1 < t11
            if t12 {
                var t13 uint8 = vec_get__uint8(output, index_1)
                vec_push__uint8(carried, t13)
                var compound_old int = index_1
                var compound_value int = 1
                var t14 int = compound_old + compound_value
                index_1 = t14
                continue
            } else {
                break Loop_loop3
            }
        }
        var t8 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(carried)
        var t9 string = t8._1
        var t10 _goml_Tuple2_string_bool = _goml_Tuple2_string_bool{
            _0: t9,
            _1: true,
        }
        return t10
    } else {
        var t32 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(output)
        var t33 string = t32._1
        var t34 _goml_Tuple2_string_bool = _goml_Tuple2_string_bool{
            _0: t33,
            _1: false,
        }
        return t34
    }
}

func trim_float_digits(value string) string {
    var length int
    var t9 int = _goml_runtime_core_string_len(value)
    length = t9
    Loop_loop0:
    for {
        var t1 bool = length > 1
        var t2 bool
        if t1 {
            var t5 int = length - 1
            var t6 uint8
            var t8 uint8 = _goml_runtime_core_string_byte_get(value, t5)
            t6 = t8
            var t7 bool = t6 == 48
            t2 = t7
        } else {
            t2 = false
        }
        if t2 {
            var compound_old int = length
            var compound_value int = 1
            var t3 int = compound_old - compound_value
            length = t3
            continue
        } else {
            break Loop_loop0
        }
    }
    var start int = 0
    var t0 string = string_byte_slice_1(value, start, length)
    return t0
}

func fixed_float_text(digits string, decimal_point int, negative bool) string {
    var bytes *_goml_vec_uint8 = vec_new__uint8()
    if negative {
        var elem_5 uint8 = 45
        vec_push__uint8(bytes, elem_5)
    } else {}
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
            Loop_loop0:
            for {
                var t12 bool = index < t11
                if t12 {
                    var elem uint8 = 48
                    vec_push__uint8(bytes, elem)
                    var compound_old_1 int = index
                    var compound_value_1 int = 1
                    var t13 int = compound_old_1 + compound_value_1
                    index = t13
                    continue Loop_loop0
                } else {
                    break Loop_loop0
                }
            }
            index = 0
            Loop_loop1:
            for {
                var t3 int
                var t10 int = _goml_runtime_core_string_len(digits)
                t3 = t10
                var t4 bool = index < t3
                if t4 {
                    var t5 uint8
                    var t9 uint8 = _goml_runtime_core_string_byte_get(digits, index)
                    t5 = t9
                    vec_push__uint8(bytes, t5)
                    var compound_old int = index
                    var compound_value int = 1
                    var t6 int = compound_old + compound_value
                    index = t6
                    continue Loop_loop1
                } else {
                    break Loop_loop1
                }
            }
            break Shared_k1
        } else {
            var t18 int
            var t47 int = _goml_runtime_core_string_len(digits)
            t18 = t47
            var t19 bool = decimal_point >= t18
            if t19 {
                var index_1 int = 0
                Loop_loop2:
                for {
                    var t24 int
                    var t31 int = _goml_runtime_core_string_len(digits)
                    t24 = t31
                    var t25 bool = index_1 < t24
                    if t25 {
                        var t26 uint8
                        var t30 uint8 = _goml_runtime_core_string_byte_get(digits, index_1)
                        t26 = t30
                        vec_push__uint8(bytes, t26)
                        var compound_old_3 int = index_1
                        var compound_value_3 int = 1
                        var t27 int = compound_old_3 + compound_value_3
                        index_1 = t27
                        continue Loop_loop2
                    } else {
                        break Loop_loop2
                    }
                }
                Loop_loop3:
                for {
                    var t20 bool = index_1 < decimal_point
                    if t20 {
                        var elem_3 uint8 = 48
                        vec_push__uint8(bytes, elem_3)
                        var compound_old_2 int = index_1
                        var compound_value_2 int = 1
                        var t21 int = compound_old_2 + compound_value_2
                        index_1 = t21
                        continue Loop_loop3
                    } else {
                        break Loop_loop3
                    }
                }
                break Shared_k1
            } else {
                var index_2 int = 0
                Loop_loop4:
                for {
                    var t41 bool = index_2 < decimal_point
                    if t41 {
                        var t42 uint8
                        var t46 uint8 = _goml_runtime_core_string_byte_get(digits, index_2)
                        t42 = t46
                        vec_push__uint8(bytes, t42)
                        var compound_old_5 int = index_2
                        var compound_value_5 int = 1
                        var t43 int = compound_old_5 + compound_value_5
                        index_2 = t43
                        continue Loop_loop4
                    } else {
                        break Loop_loop4
                    }
                }
                var elem_4 uint8 = 46
                vec_push__uint8(bytes, elem_4)
                Loop_loop5:
                for {
                    var t32 int
                    var t39 int = _goml_runtime_core_string_len(digits)
                    t32 = t39
                    var t33 bool = index_2 < t32
                    if t33 {
                        var t34 uint8
                        var t38 uint8 = _goml_runtime_core_string_byte_get(digits, index_2)
                        t34 = t38
                        vec_push__uint8(bytes, t34)
                        var compound_old_4 int = index_2
                        var compound_value_4 int = 1
                        var t35 int = compound_old_4 + compound_value_4
                        index_2 = t35
                        continue Loop_loop5
                    } else {
                        break Loop_loop5
                    }
                }
                break Shared_k1
            }
        }
    }
    var t1 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t2 string = t1._1
    return t2
}

func float_natural_multiply_small(value _goml_FloatNatural, factor uint32) struct{} {
    var t0 bool = factor == 0
    if t0 {
        var t18 *_goml_vec_uint32 = value.words
        _goml_Vec_u32_truncate(t18, 0)
        return struct{}{}
    } else {}
    var carry uint64 = 0
    var index int = 0
    var t5 uint64 = uint64(uint32(factor))
    Loop_loop0:
    for {
        var t6 *_goml_vec_uint32 = value.words
        var t7 int
        var t17 int = vec_len__uint32(t6)
        t7 = t17
        var t8 bool = index < t7
        if t8 {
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
            var t14 uint64 = product >> 32
            carry = t14
            var compound_old int = index
            var compound_value int = 1
            var t15 int = compound_old + compound_value
            index = t15
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 bool = carry != 0
    if t1 {
        var t2 *_goml_vec_uint32 = value.words
        var t3 uint32 = uint32(uint64(carry))
        vec_push__uint32(t2, t3)
        return struct{}{}
    } else {
        return struct{}{}
    }
}

func parse_float_text(value string) _goml_ParsedFloat {
    var t0 bool = string_equals_ascii_case(value, "nan")
    if t0 {
        var t169 _goml_FloatNatural
        var t171 *_goml_vec_uint32 = vec_new__uint32()
        var t172 _goml_FloatNatural = _goml_FloatNatural{
            words: t171,
        }
        t169 = t172
        var t170 _goml_ParsedFloat = _goml_ParsedFloat{
            valid: true,
            negative: false,
            special: 2,
            numerator: t169,
            decimal_exponent: 0,
            binary_exponent: 0,
            hexadecimal: false,
            significant_digits: 0,
        }
        return t170
    } else {}
    var index int = 0
    var negative bool = false
    var t1 int = string_byte_len(value)
    var t2 bool = index < t1
    var t3 bool
    if t2 {
        var t163 uint8
        var t168 uint8 = _goml_runtime_core_string_byte_get(value, index)
        t163 = t168
        var t164 bool = t163 == 43
        if t164 {
            t3 = true
        } else {
            var t165 uint8
            var t167 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t165 = t167
            var t166 bool = t165 == 45
            t3 = t166
        }
    } else {
        t3 = false
    }
    if t3 {
        var t158 uint8
        var t162 uint8 = _goml_runtime_core_string_byte_get(value, index)
        t158 = t162
        var t159 bool = t158 == 45
        negative = t159
        var compound_old_10 int = index
        var compound_value_10 int = 1
        var t160 int = compound_old_10 + compound_value_10
        index = t160
    } else {}
    var t4 int = string_byte_len(value)
    var special_text string = string_byte_slice(value, index, t4)
    var t5 bool = string_equals_ascii_case(special_text, "inf")
    var t6 bool
    if t5 {
        t6 = true
    } else {
        var t157 bool = string_equals_ascii_case(special_text, "infinity")
        t6 = t157
    }
    if t6 {
        var t153 _goml_FloatNatural
        var t155 *_goml_vec_uint32 = vec_new__uint32()
        var t156 _goml_FloatNatural = _goml_FloatNatural{
            words: t155,
        }
        t153 = t156
        var t154 _goml_ParsedFloat = _goml_ParsedFloat{
            valid: true,
            negative: negative,
            special: 1,
            numerator: t153,
            decimal_exponent: 0,
            binary_exponent: 0,
            hexadecimal: false,
            significant_digits: 0,
        }
        return t154
    } else {}
    var t7 int = index + 2
    var t8 int = string_byte_len(value)
    var t9 bool = t7 <= t8
    var t10 bool
    if t9 {
        var t150 uint8
        var t152 uint8 = _goml_runtime_core_string_byte_get(value, index)
        t150 = t152
        var t151 bool = t150 == 48
        t10 = t151
    } else {
        t10 = false
    }
    var t11 bool
    Shared_k6:
    for {
        if t10 {
            var t140 int = index + 1
            var t141 uint8
            var t149 uint8 = _goml_runtime_core_string_byte_get(value, t140)
            t141 = t149
            var t142 uint8
            var t144 bool = t141 >= 65
            var t145 bool
            if t144 {
                var t148 bool = t141 <= 90
                t145 = t148
            } else {
                t145 = false
            }
            if t145 {
                var t146_lhs uint8 = 97
                var t146_rhs uint8 = 65
                var t146 uint8 = t146_lhs - t146_rhs
                var t147 uint8 = t141 + t146
                t142 = t147
                var t143 bool = t142 == 120
                t11 = t143
                break Shared_k6
            } else {
                t142 = t141
                var t143 bool = t142 == 120
                t11 = t143
                break Shared_k6
            }
        } else {
            t11 = false
            break Shared_k6
        }
    }
    if t11 {
        var compound_old_9 int = index
        var compound_value_9 int = 2
        var t138 int = compound_old_9 + compound_value_9
        index = t138
    } else {}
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
        var t91 int
        var t137 int = _goml_runtime_core_string_len(value)
        t91 = t137
        var t92 bool = index < t91
        if t92 {
            var current_1 uint8
            var t136 uint8 = _goml_runtime_core_string_byte_get(value, index)
            current_1 = t136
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
                    var t104 int = compound_old_6 + compound_value_6
                    fraction_digits = t104
                } else {}
                var t97 bool = significant_digits > 0
                var t98 bool
                if t97 {
                    t98 = true
                } else {
                    var t103 bool = t95 != 0
                    t98 = t103
                }
                if t98 {
                    var compound_old_5 int = significant_digits
                    var compound_value_5 int = 1
                    var t101 int = compound_old_5 + compound_value_5
                    significant_digits = t101
                } else {}
                var compound_old_4 int = index
                var compound_value_4 int = 1
                var t99 int = compound_old_4 + compound_value_4
                index = t99
                continue
            } else {
                var t106 bool = current_1 == 95
                if t106 {
                    var t107 int = index + 1
                    var t108 int
                    var t130 int = _goml_runtime_core_string_len(value)
                    t108 = t130
                    var t109 bool = t107 >= t108
                    if t109 {
                        var t128 _goml_FloatNatural = float_natural_zero()
                        var t129 _goml_ParsedFloat = _goml_ParsedFloat{
                            valid: false,
                            negative: false,
                            special: 0,
                            numerator: t128,
                            decimal_exponent: 0,
                            binary_exponent: 0,
                            hexadecimal: false,
                            significant_digits: 0,
                        }
                        return t129
                    } else {}
                    var t110 int = index + 1
                    var t111 uint8
                    var t127 uint8 = _goml_runtime_core_string_byte_get(value, t110)
                    t111 = t127
                    var t112 _goml_Tuple2_bool_int = float_digit(t111, t12)
                    var t113 bool = t112._0
                    var t114 bool
                    if t11 {
                        var t126 bool = !saw_digit
                        t114 = t126
                    } else {
                        t114 = false
                    }
                    var t115 bool
                    if t114 {
                        var t125 bool = index == mantissa_start
                        t115 = t125
                    } else {
                        t115 = false
                    }
                    var t116 bool = !previous_digit
                    var t117 bool
                    if t116 {
                        var t124 bool = !t115
                        t117 = t124
                    } else {
                        t117 = false
                    }
                    var t118 bool
                    if t117 {
                        t118 = true
                    } else {
                        var t123 bool = !t113
                        t118 = t123
                    }
                    if t118 {
                        var t121 _goml_FloatNatural = float_natural_zero()
                        var t122 _goml_ParsedFloat = _goml_ParsedFloat{
                            valid: false,
                            negative: false,
                            special: 0,
                            numerator: t121,
                            decimal_exponent: 0,
                            binary_exponent: 0,
                            hexadecimal: false,
                            significant_digits: 0,
                        }
                        return t122
                    } else {}
                    previous_digit = false
                    var compound_old_7 int = index
                    var compound_value_7 int = 1
                    var t119 int = compound_old_7 + compound_value_7
                    index = t119
                    continue
                } else {
                    var t131 bool = current_1 == 46
                    var t132 bool
                    if t131 {
                        var t135 bool = !saw_dot
                        t132 = t135
                    } else {
                        t132 = false
                    }
                    if t132 {
                        saw_dot = true
                        previous_digit = false
                        var compound_old_8 int = index
                        var compound_value_8 int = 1
                        var t133 int = compound_old_8 + compound_value_8
                        index = t133
                        continue
                    } else {
                        break Loop_loop0
                    }
                }
            }
        } else {
            break Loop_loop0
        }
    }
    var t13 bool = !saw_digit
    if t13 {
        var t88 _goml_FloatNatural = float_natural_zero()
        var t89 _goml_ParsedFloat = _goml_ParsedFloat{
            valid: false,
            negative: false,
            special: 0,
            numerator: t88,
            decimal_exponent: 0,
            binary_exponent: 0,
            hexadecimal: false,
            significant_digits: 0,
        }
        return t89
    } else {}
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
        var t84 int
        var t87 int = _goml_runtime_core_string_len(value)
        t84 = t87
        var t85 int = t84 * 4
        var t86 int = t85 + 2048
        t19 = t86
    } else {
        t19 = 9223372036854775807
    }
    var exponent int = 0
    var exponent_negative bool = false
    var t20 int = string_byte_len(value)
    var t21 bool = index < t20
    var t22 bool
    if t21 {
        var t80 uint8
        var t83 uint8 = _goml_runtime_core_string_byte_get(value, index)
        t80 = t83
        var t81 uint8 = ascii_lower(t80)
        var t82 bool = t81 == t14
        t22 = t82
    } else {
        t22 = false
    }
    Shared_k13:
    for {
        if t22 {
            var compound_old int = index
            var compound_value int = 1
            var t33 int = compound_old + compound_value
            index = t33
            var t35 int = string_byte_len(value)
            var t36 bool = index < t35
            var t37 bool
            if t36 {
                var t75 uint8 = string_byte_get(value, index)
                var t76 bool = t75 == 43
                if t76 {
                    t37 = true
                } else {
                    var t77 uint8 = string_byte_get(value, index)
                    var t78 bool = t77 == 45
                    t37 = t78
                }
            } else {
                t37 = false
            }
            if t37 {
                var t71 uint8 = string_byte_get(value, index)
                var t72 bool = t71 == 45
                exponent_negative = t72
                var compound_old_3 int = index
                var compound_value_3 int = 1
                var t73 int = compound_old_3 + compound_value_3
                index = t73
            } else {}
            var exponent_digits bool = false
            previous_digit = false
            Loop_loop1:
            for {
                var t40 int = string_byte_len(value)
                var t41 bool = index < t40
                if t41 {
                    var current uint8 = string_byte_get(value, index)
                    var t42 bool = current >= 48
                    var t43 bool
                    if t42 {
                        var t70 bool = current <= 57
                        t43 = t70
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
                            var t52 int = t51 + digit
                            t48 = t52
                        }
                        exponent = t48
                        var compound_old_1 int = index
                        var compound_value_1 int = 1
                        var t49 int = compound_old_1 + compound_value_1
                        index = t49
                        continue Loop_loop1
                    } else {
                        var t53 bool = current == 95
                        if t53 {
                            var t54 bool = !previous_digit
                            var t55 bool
                            if t54 {
                                t55 = true
                            } else {
                                var t67 int = index + 1
                                var t68 int = string_byte_len(value)
                                var t69 bool = t67 >= t68
                                t55 = t69
                            }
                            var t56 bool
                            if t55 {
                                t56 = true
                            } else {
                                var t64 int = index + 1
                                var t65 uint8 = string_byte_get(value, t64)
                                var t66 bool = t65 < 48
                                t56 = t66
                            }
                            var t57 bool
                            if t56 {
                                t57 = true
                            } else {
                                var t61 int = index + 1
                                var t62 uint8 = string_byte_get(value, t61)
                                var t63 bool = t62 > 57
                                t57 = t63
                            }
                            if t57 {
                                var t60 _goml_ParsedFloat = invalid_parsed_float()
                                return t60
                            } else {}
                            previous_digit = false
                            var compound_old_2 int = index
                            var compound_value_2 int = 1
                            var t58 int = compound_old_2 + compound_value_2
                            index = t58
                            continue Loop_loop1
                        } else {
                            break Loop_loop1
                        }
                    }
                } else {
                    break Loop_loop1
                }
            }
            var t38 bool = !exponent_digits
            if t38 {
                var t39 _goml_ParsedFloat = invalid_parsed_float()
                return t39
            } else {
                break Shared_k13
            }
        } else {
            if t11 {
                var t79 _goml_ParsedFloat = invalid_parsed_float()
                return t79
            } else {
                break Shared_k13
            }
        }
    }
    var t23 int = string_byte_len(value)
    var t24 bool = index != t23
    if t24 {
        var t32 _goml_ParsedFloat = invalid_parsed_float()
        return t32
    } else {}
    if exponent_negative {
        var t31 int = 0 - exponent
        exponent = t31
    } else {}
    var t25 int
    if t11 {
        t25 = 0
    } else {
        var t30 int = exponent - fraction_digits
        t25 = t30
    }
    var t26 int
    if t11 {
        var t28 int = fraction_digits * 4
        var t29 int = exponent - t28
        t26 = t29
    } else {
        t26 = 0
    }
    var t27 _goml_ParsedFloat = _goml_ParsedFloat{
        valid: true,
        negative: negative,
        special: 0,
        numerator: numerator,
        decimal_exponent: t25,
        binary_exponent: t26,
        hexadecimal: t11,
        significant_digits: significant_digits,
    }
    return t27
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
    Loop_loop0:
    for {
        var t0 bool = count < exponent
        if t0 {
            float_natural_multiply_small(result, 5)
            var compound_old int = count
            var compound_value int = 1
            var t1 int = compound_old + compound_value
            count = t1
            continue
        } else {
            break Loop_loop0
        }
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
        var t1 int
        var t9 int = vec_len__uint32(t0)
        t1 = t9
        var t2 bool = index < t1
        if t2 {
            var t3 *_goml_vec_uint32 = result.words
            var t4 *_goml_vec_uint32 = value.words
            var t5 uint32 = vec_get__uint32(t4, index)
            vec_push__uint32(t3, t5)
            var compound_old int = index
            var compound_value int = 1
            var t6 int = compound_old + compound_value
            index = t6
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
    var t81 bool = _goml_Vec_u32_is_empty(t80)
    t0 = t81
    if t0 {
        var t79 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
            _0: 0,
            _1: false,
        }
        return t79
    } else {}
    var minimum_exponent int = 1 - exponent_bias
    var t1 int = float_natural_bit_length(numerator)
    var t2 int = float_natural_bit_length(denominator)
    var t3 int = t1 - t2
    var estimated_exponent int = t3 + binary_shift
    var t4 int = exponent_bias + 1
    var t5 bool = estimated_exponent > t4
    if t5 {
        var t74 int = exponent_bias + exponent_bias
        var t75 int = t74 + 1
        var t76 uint64 = uint64(int(t75))
        var t77 uint64 = t76 << mantissa_bits
        var t78 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
            _0: t77,
            _1: true,
        }
        return t78
    } else {}
    var t6 int = minimum_exponent - mantissa_bits
    var t7 int = t6 - 1
    var t8 bool = estimated_exponent < t7
    if t8 {
        var t73 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
            _0: 0,
            _1: false,
        }
        return t73
    } else {}
    var t9 bool = binary_shift >= 0
    var t10 _goml_FloatNatural
    if t9 {
        var t71 _goml_FloatNatural = float_natural_shift_left(numerator, binary_shift)
        t10 = t71
    } else {
        var t72 _goml_FloatNatural = float_natural_copy(numerator)
        t10 = t72
    }
    var t11 bool = binary_shift >= 0
    var t12 _goml_FloatNatural
    if t11 {
        var t68 _goml_FloatNatural = float_natural_copy(denominator)
        t12 = t68
    } else {
        var t69 int = 0 - binary_shift
        var t70 _goml_FloatNatural = float_natural_shift_left(denominator, t69)
        t12 = t70
    }
    var t13 int = float_natural_bit_length(t10)
    var t14 int = float_natural_bit_length(t12)
    var exponent int = t13 - t14
    var t15 bool = exponent >= 0
    var t16 int
    if t15 {
        var t63 _goml_FloatNatural = float_natural_shift_left(t12, exponent)
        var t64 int = float_natural_compare(t10, t63)
        t16 = t64
    } else {
        var t65 int = 0 - exponent
        var t66 _goml_FloatNatural = float_natural_shift_left(t10, t65)
        var t67 int = float_natural_compare(t66, t12)
        t16 = t67
    }
    var t17 bool = t16 < 0
    if t17 {
        var compound_old_2 int = exponent
        var compound_value_2 int = 1
        var t61 int = compound_old_2 - compound_value_2
        exponent = t61
    } else {}
    var t18 bool = exponent > exponent_bias
    if t18 {
        var t56 int = exponent_bias + exponent_bias
        var t57 int = t56 + 1
        var t58 uint64 = uint64(int(t57))
        var t59 uint64 = t58 << mantissa_bits
        var t60 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
            _0: t59,
            _1: true,
        }
        return t60
    } else {}
    var t19 bool = exponent < minimum_exponent
    var t20 uint64
    if t19 {
        var t52 int = mantissa_bits - minimum_exponent
        var t53 uint64 = float_rational_quotient(t10, t12, t52)
        t20 = t53
    } else {
        var t54 int = mantissa_bits - exponent
        var t55 uint64 = float_rational_quotient(t10, t12, t54)
        t20 = t55
    }
    var mantissa uint64 = t20
    var t21 bool = exponent < minimum_exponent
    if t21 {
        var t22 bool = mantissa == 0
        if t22 {
            var t23 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
                _0: 0,
                _1: false,
            }
            return t23
        } else {
            var t24 uint64 = 1 << mantissa_bits
            var t25 bool = mantissa >= t24
            if t25 {
                var t26 uint64 = 1 << mantissa_bits
                var t27 uint64 = 1 << mantissa_bits
                var t28 uint64 = mantissa - t27
                var t29 uint64 = t26 | t28
                var t30 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
                    _0: t29,
                    _1: false,
                }
                return t30
            } else {
                var t31 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
                    _0: mantissa,
                    _1: false,
                }
                return t31
            }
        }
    } else {
        var t32 int = mantissa_bits + 1
        var t33 uint64 = 1 << t32
        var t34 bool = mantissa >= t33
        if t34 {
            var compound_old uint64 = mantissa
            var compound_value int = 1
            var t48 uint64 = compound_old >> compound_value
            mantissa = t48
            var compound_old_1 int = exponent
            var compound_value_1 int = 1
            var t50 int = compound_old_1 + compound_value_1
            exponent = t50
        } else {}
        var t35 bool = exponent > exponent_bias
        if t35 {
            var t36 int = exponent_bias + exponent_bias
            var t37 int = t36 + 1
            var t38 uint64 = uint64(int(t37))
            var t39 uint64 = t38 << mantissa_bits
            var t40 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
                _0: t39,
                _1: true,
            }
            return t40
        } else {
            var t41 int = exponent + exponent_bias
            var t42 uint64 = uint64(int(t41))
            var t43 uint64 = t42 << mantissa_bits
            var t44 uint64 = 1 << mantissa_bits
            var t45 uint64 = mantissa - t44
            var t46 uint64 = t43 | t45
            var t47 _goml_Tuple2_uint64_bool = _goml_Tuple2_uint64_bool{
                _0: t46,
                _1: false,
            }
            return t47
        }
    }
}

func float_natural_zero() _goml_FloatNatural {
    var t0 *_goml_vec_uint32 = vec_new__uint32()
    var t1 _goml_FloatNatural = _goml_FloatNatural{
        words: t0,
    }
    return t1
}

func float_natural_divide_small(value _goml_FloatNatural, divisor uint32) uint32 {
    var remainder uint64 = 0
    var t0 *_goml_vec_uint32 = value.words
    var index int
    var t14 int = vec_len__uint32(t0)
    index = t14
    var t2 uint64 = uint64(uint32(divisor))
    var t3 uint64 = uint64(uint32(divisor))
    Loop_loop0:
    for {
        var t4 bool = index > 0
        if t4 {
            var compound_old int = index
            var compound_value int = 1
            var t5 int = compound_old - compound_value
            index = t5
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
            var t13 uint64 = current % t3
            remainder = t13
            continue
        } else {
            break Loop_loop0
        }
    }
    float_natural_trim(value)
    var t1 uint32 = uint32(uint64(remainder))
    return t1
}

func string_byte_get(self string, index int) uint8 {
    var t0 uint8 = _goml_runtime_core_string_byte_get(self, index)
    return t0
}

func string_byte_slice(self string, start int, end int) string {
    var t0 bool = string_is_char_boundary(self, start)
    var t1 bool
    if t0 {
        var t4 bool = string_is_char_boundary(self, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(self, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(self, -1, -1)
        return t3
    }
}

func string_equals_ascii_case(value string, expected string) bool {
    var t0 int
    var t20 int = _goml_runtime_core_string_len(value)
    t0 = t20
    var t1 int
    var t19 int = _goml_runtime_core_string_len(expected)
    t1 = t19
    var t2 bool = t0 != t1
    if t2 {
        return false
    } else {}
    var index int = 0
    var t3_lhs uint8 = 97
    var t3_rhs uint8 = 65
    var t3 uint8 = t3_lhs - t3_rhs
    Loop_loop0:
    for {
        var t4 int
        var t18 int = _goml_runtime_core_string_len(value)
        t4 = t18
        var t5 bool = index < t4
        if t5 {
            var t6 uint8
            var t17 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t6 = t17
            var t7 uint8
            var t13 bool = t6 >= 65
            var t14 bool
            if t13 {
                var t16 bool = t6 <= 90
                t14 = t16
            } else {
                t14 = false
            }
            if t14 {
                var t15 uint8 = t6 + t3
                t7 = t15
                var t8 uint8
                var t12 uint8 = _goml_runtime_core_string_byte_get(expected, index)
                t8 = t12
                var t9 bool = t7 != t8
                if t9 {
                    return false
                } else {}
                var compound_old int = index
                var compound_value int = 1
                var t10 int = compound_old + compound_value
                index = t10
                continue
            } else {
                t7 = t6
                var t8 uint8
                var t12 uint8 = _goml_runtime_core_string_byte_get(expected, index)
                t8 = t12
                var t9 bool = t7 != t8
                if t9 {
                    return false
                } else {}
                var compound_old int = index
                var compound_value int = 1
                var t10 int = compound_old + compound_value
                index = t10
                continue
            }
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
        var t4 bool = value <= 90
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2_lhs uint8 = 97
        var t2_rhs uint8 = 65
        var t2 uint8 = t2_lhs - t2_rhs
        var t3 uint8 = value + t2
        return t3
    } else {
        return value
    }
}

func float_digit(value uint8, base int) _goml_Tuple2_bool_int {
    var t0 bool = value >= 48
    var t1 bool
    if t0 {
        var t33 bool = value <= 57
        t1 = t33
    } else {
        t1 = false
    }
    var t2 int
    Shared_k1:
    for {
        if t1 {
            var t6 uint8 = value - 48
            var t7 int = int(uint8(t6))
            t2 = t7
            break Shared_k1
        } else {
            var t8 uint8
            var t28 bool = value >= 65
            var t29 bool
            if t28 {
                var t32 bool = value <= 90
                t29 = t32
            } else {
                t29 = false
            }
            if t29 {
                var t30_lhs uint8 = 97
                var t30_rhs uint8 = 65
                var t30 uint8 = t30_lhs - t30_rhs
                var t31 uint8 = value + t30
                t8 = t31
                var t9 bool = t8 >= 97
                var t10 bool
                Shared_k2:
                for {
                    if t9 {
                        var t21 uint8
                        var t23 bool = value >= 65
                        var t24 bool
                        if t23 {
                            var t27 bool = value <= 90
                            t24 = t27
                        } else {
                            t24 = false
                        }
                        if t24 {
                            var t25_lhs uint8 = 97
                            var t25_rhs uint8 = 65
                            var t25 uint8 = t25_lhs - t25_rhs
                            var t26 uint8 = value + t25
                            t21 = t26
                            var t22 bool = t21 <= 102
                            t10 = t22
                            break Shared_k2
                        } else {
                            t21 = value
                            var t22 bool = t21 <= 102
                            t10 = t22
                            break Shared_k2
                        }
                    } else {
                        t10 = false
                        break Shared_k2
                    }
                }
                if t10 {
                    var t11 uint8
                    var t15 bool = value >= 65
                    var t16 bool
                    if t15 {
                        var t19 bool = value <= 90
                        t16 = t19
                    } else {
                        t16 = false
                    }
                    if t16 {
                        var t17_lhs uint8 = 97
                        var t17_rhs uint8 = 65
                        var t17 uint8 = t17_lhs - t17_rhs
                        var t18 uint8 = value + t17
                        t11 = t18
                        var t12 uint8 = t11 - 97
                        var t13 uint8 = t12 + 10
                        var t14 int = int(uint8(t13))
                        t2 = t14
                        break Shared_k1
                    } else {
                        t11 = value
                        var t12 uint8 = t11 - 97
                        var t13 uint8 = t12 + 10
                        var t14 int = int(uint8(t13))
                        t2 = t14
                        break Shared_k1
                    }
                } else {
                    var t20 _goml_Tuple2_bool_int = _goml_Tuple2_bool_int{
                        _0: false,
                        _1: 0,
                    }
                    return t20
                }
            } else {
                t8 = value
                var t9 bool = t8 >= 97
                var t10 bool
                Shared_k2__2:
                for {
                    if t9 {
                        var t21 uint8
                        var t23 bool = value >= 65
                        var t24 bool
                        if t23 {
                            var t27 bool = value <= 90
                            t24 = t27
                        } else {
                            t24 = false
                        }
                        if t24 {
                            var t25_lhs_1 uint8 = 97
                            var t25_rhs_1 uint8 = 65
                            var t25 uint8 = t25_lhs_1 - t25_rhs_1
                            var t26 uint8 = value + t25
                            t21 = t26
                            var t22 bool = t21 <= 102
                            t10 = t22
                            break Shared_k2__2
                        } else {
                            t21 = value
                            var t22 bool = t21 <= 102
                            t10 = t22
                            break Shared_k2__2
                        }
                    } else {
                        t10 = false
                        break Shared_k2__2
                    }
                }
                if t10 {
                    var t11 uint8
                    var t15 bool = value >= 65
                    var t16 bool
                    if t15 {
                        var t19 bool = value <= 90
                        t16 = t19
                    } else {
                        t16 = false
                    }
                    if t16 {
                        var t17_lhs_1 uint8 = 97
                        var t17_rhs_1 uint8 = 65
                        var t17 uint8 = t17_lhs_1 - t17_rhs_1
                        var t18 uint8 = value + t17
                        t11 = t18
                        var t12 uint8 = t11 - 97
                        var t13 uint8 = t12 + 10
                        var t14 int = int(uint8(t13))
                        t2 = t14
                        break Shared_k1
                    } else {
                        t11 = value
                        var t12 uint8 = t11 - 97
                        var t13 uint8 = t12 + 10
                        var t14 int = int(uint8(t13))
                        t2 = t14
                        break Shared_k1
                    }
                } else {
                    var t20 _goml_Tuple2_bool_int = _goml_Tuple2_bool_int{
                        _0: false,
                        _1: 0,
                    }
                    return t20
                }
            }
        }
    }
    var t3 bool = t2 < base
    if t3 {
        var t4 _goml_Tuple2_bool_int = _goml_Tuple2_bool_int{
            _0: true,
            _1: t2,
        }
        return t4
    } else {
        var t5 _goml_Tuple2_bool_int = _goml_Tuple2_bool_int{
            _0: false,
            _1: 0,
        }
        return t5
    }
}

func float_natural_add_small(value _goml_FloatNatural, addition uint32) struct{} {
    var carry uint64 = uint64(uint32(addition))
    var index int = 0
    Loop_loop0:
    for {
        var t0 bool = carry != 0
        if t0 {
            var t1 *_goml_vec_uint32 = value.words
            var t2 int
            var t13 int = vec_len__uint32(t1)
            t2 = t13
            var t3 bool = index == t2
            if t3 {
                var t11 *_goml_vec_uint32 = value.words
                var elem uint32 = 0
                vec_push__uint32(t11, elem)
            } else {}
            var t4 *_goml_vec_uint32 = value.words
            var t5 uint32 = vec_get__uint32(t4, index)
            var t6 uint64 = uint64(uint32(t5))
            var sum uint64 = t6 + carry
            var place_container *_goml_vec_uint32 = value.words
            var index_1 int = index
            vec_get__uint32(place_container, index_1)
            var value_1 uint32 = uint32(uint64(sum))
            vec_set__uint32(place_container, index_1, value_1)
            var t8 uint64 = sum >> 32
            carry = t8
            var compound_old int = index
            var compound_value int = 1
            var t9 int = compound_old + compound_value
            index = t9
            continue
        } else {
            break Loop_loop0
        }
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
    var t1 _goml_ParsedFloat = _goml_ParsedFloat{
        valid: false,
        negative: false,
        special: 0,
        numerator: t0,
        decimal_exponent: 0,
        binary_exponent: 0,
        hexadecimal: false,
        significant_digits: 0,
    }
    return t1
}

func _goml_Vec_u32_is_empty(self *_goml_vec_uint32) bool {
    var t0 int = vec_len__uint32(self)
    var t1 bool = t0 == 0
    return t1
}

func float_natural_bit_length(value _goml_FloatNatural) int {
    var t0 *_goml_vec_uint32 = value.words
    var t1 bool
    var t18 int = vec_len__uint32(t0)
    var t19 bool = t18 == 0
    t1 = t19
    if t1 {
        return 0
    } else {}
    var t2 *_goml_vec_uint32 = value.words
    var t3 *_goml_vec_uint32 = value.words
    var t4 int
    var t17 int = vec_len__uint32(t3)
    t4 = t17
    var t5 int = t4 - 1
    var high uint32 = vec_get__uint32(t2, t5)
    var bits int = 0
    Loop_loop0:
    for {
        var t12 bool = high != 0
        if t12 {
            var compound_old uint32 = high
            var compound_value int = 1
            var t13 uint32 = compound_old >> compound_value
            high = t13
            var compound_old_1 int = bits
            var compound_value_1 int = 1
            var t15 int = compound_old_1 + compound_value_1
            bits = t15
            continue
        } else {
            break Loop_loop0
        }
    }
    var t6 *_goml_vec_uint32 = value.words
    var t7 int
    var t11 int = vec_len__uint32(t6)
    t7 = t11
    var t8 int = t7 - 1
    var t9 int = t8 * 32
    var t10 int = t9 + bits
    return t10
}

func float_natural_compare(left _goml_FloatNatural, right _goml_FloatNatural) int {
    var t0 *_goml_vec_uint32 = left.words
    var t1 int
    var t28 int = vec_len__uint32(t0)
    t1 = t28
    var t2 *_goml_vec_uint32 = right.words
    var t3 int
    var t27 int = vec_len__uint32(t2)
    t3 = t27
    var t4 bool = t1 < t3
    if t4 {
        return -1
    } else {
        var t20 *_goml_vec_uint32 = left.words
        var t21 int
        var t26 int = vec_len__uint32(t20)
        t21 = t26
        var t22 *_goml_vec_uint32 = right.words
        var t23 int
        var t25 int = vec_len__uint32(t22)
        t23 = t25
        var t24 bool = t21 > t23
        if t24 {
            return 1
        } else {}
    }
    var t5 *_goml_vec_uint32 = left.words
    var index int
    var t19 int = vec_len__uint32(t5)
    index = t19
    Loop_loop0:
    for {
        var t6 bool = index > 0
        if t6 {
            var compound_old int = index
            var compound_value int = 1
            var t7 int = compound_old - compound_value
            index = t7
            var t9 *_goml_vec_uint32 = left.words
            var t10 uint32 = vec_get__uint32(t9, index)
            var t11 *_goml_vec_uint32 = right.words
            var t12 uint32 = vec_get__uint32(t11, index)
            var t13 bool = t10 < t12
            if t13 {
                return -1
            } else {
                var t14 *_goml_vec_uint32 = left.words
                var t15 uint32 = vec_get__uint32(t14, index)
                var t16 *_goml_vec_uint32 = right.words
                var t17 uint32 = vec_get__uint32(t16, index)
                var t18 bool = t15 > t17
                if t18 {
                    return 1
                } else {
                    continue
                }
            }
        } else {
            break Loop_loop0
        }
    }
    return 0
}

func float_rational_quotient(numerator _goml_FloatNatural, denominator _goml_FloatNatural, shift int) uint64 {
    var t0 bool = shift >= 0
    var t1 _goml_FloatNatural
    if t0 {
        var t25 _goml_FloatNatural = float_natural_shift_left(numerator, shift)
        t1 = t25
    } else {
        var t26 _goml_FloatNatural = float_natural_copy(numerator)
        t1 = t26
    }
    var t2 bool = shift >= 0
    var t3 _goml_FloatNatural
    if t2 {
        var t22 _goml_FloatNatural = float_natural_copy(denominator)
        t3 = t22
    } else {
        var t23 int = 0 - shift
        var t24 _goml_FloatNatural = float_natural_shift_left(denominator, t23)
        t3 = t24
    }
    var quotient uint64 = 0
    Loop_loop0:
    for {
        var t11 int = float_natural_compare(t1, t3)
        var t12 bool = t11 >= 0
        if t12 {
            var t13 int = float_natural_bit_length(t1)
            var t14 int = float_natural_bit_length(t3)
            var offset int = t13 - t14
            var part _goml_FloatNatural = float_natural_shift_left(t3, offset)
            var t15 int = float_natural_compare(t1, part)
            var t16 bool = t15 < 0
            if t16 {
                var compound_old_2 int = offset
                var compound_value_2 int = 1
                var t19 int = compound_old_2 - compound_value_2
                offset = t19
                var t21 _goml_FloatNatural = float_natural_shift_left(t3, offset)
                part = t21
            } else {}
            float_natural_subtract(t1, part)
            var compound_old_1 uint64 = quotient
            var compound_value_1 uint64 = 1 << offset
            var t17 uint64 = compound_old_1 | compound_value_1
            quotient = t17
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
        var t8 bool = rounding == 0
        if t8 {
            var t9 uint64 = quotient & 1
            var t10 bool = t9 == 1
            t5 = t10
        } else {
            t5 = false
        }
    }
    if t5 {
        var compound_old uint64 = quotient
        var compound_value uint64 = 1
        var t6 uint64 = compound_old + compound_value
        quotient = t6
    } else {}
    return quotient
}

func float_natural_trim(value _goml_FloatNatural) struct{} {
    Loop_loop0:
    for {
        var t0 *_goml_vec_uint32 = value.words
        var t1 bool
        var t17 int = vec_len__uint32(t0)
        var t18 bool = t17 == 0
        t1 = t18
        var t2 bool = !t1
        var t3 bool
        if t2 {
            var t10 *_goml_vec_uint32 = value.words
            var t11 *_goml_vec_uint32 = value.words
            var t12 int
            var t16 int = vec_len__uint32(t11)
            t12 = t16
            var t13 int = t12 - 1
            var t14 uint32 = vec_get__uint32(t10, t13)
            var t15 bool = t14 == 0
            t3 = t15
        } else {
            t3 = false
        }
        if t3 {
            var t4 *_goml_vec_uint32 = value.words
            var t5 *_goml_vec_uint32 = value.words
            var t6 int
            var t9 int = vec_len__uint32(t5)
            t6 = t9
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
        var t4 bool = string_is_char_boundary(value, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(value, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(value, -1, -1)
        return t3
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
        var t2 int
        var t22 int = vec_len__uint32(t1)
        t2 = t22
        var t3 bool = index < t2
        if t3 {
            var t4 *_goml_vec_uint32 = other.words
            var t5 int
            var t21 int = vec_len__uint32(t4)
            t5 = t21
            var t6 bool = index < t5
            var t7 uint64
            if t6 {
                var t18 *_goml_vec_uint32 = other.words
                var t19 uint32 = vec_get__uint32(t18, index)
                var t20 uint64 = uint64(uint32(t19))
                t7 = t20
            } else {
                t7 = 0
            }
            var right uint64 = t7 + borrow
            var t8 *_goml_vec_uint32 = value.words
            var t9 uint32 = vec_get__uint32(t8, index)
            var left uint64 = uint64(uint32(t9))
            var t10 bool = left >= right
            if t10 {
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
            var t11 int = compound_old + compound_value
            index = t11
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
        var t9 int
        var t11 int = _goml_runtime_core_string_len(value)
        t9 = t11
        var t10 bool = index > t9
        t1 = t10
    }
    if t1 {
        return false
    } else {
        var t2 int
        var t8 int = _goml_runtime_core_string_len(value)
        t2 = t8
        var t3 bool = index == t2
        if t3 {
            return true
        } else {
            var t4 uint8
            var t7 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t4 = t7
            var t5 uint8 = t4 & 192
            var t6 bool = t5 != 128
            return t6
        }
    }
}

func main() {
    main0()
}
