package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_get(s string, i int) rune {
    return rune(s[i])
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_to_string(x rune) string {
    return string(x)
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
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

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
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

type _goml_Option__char uint64

func show_scalar(value uint32) struct{} {
    var t0 _goml_Option__char
    var t7 _goml_Option__char = __goml_builtin_char_from_uint32(value)
    t0 = t7
    switch t0 != _goml_Option__char(0) {
    case false:
        var value_1 string = "none"
        var t1 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t1)
        return struct{}{}
    case true:
        var t3 rune = rune(uint64(t0) - 1)
        var t4 uint32 = uint32(rune(t3))
        var t5 string = _goml_ToString_u32_to_string(t4)
        _goml_runtime_core_string_println(t5)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    show_scalar(0)
    show_scalar(65)
    show_scalar(55295)
    show_scalar(55296)
    var value_5 uint32 = 57343
    var t24 _goml_Option__char = char_from_u32(value_5)
    switch t24 != _goml_Option__char(0) {
    case false:
        println__T_string("none")
    case true:
        var t26 rune = rune(uint64(t24) - 1)
        var t27 uint32 = uint32(rune(t26))
        println__T_u32(t27)
    default:
        panic("non-exhaustive match")
    }
    var value_4 uint32 = 57344
    var t19 _goml_Option__char = char_from_u32(value_4)
    switch t19 != _goml_Option__char(0) {
    case false:
        println__T_string("none")
    case true:
        var t21 rune = rune(uint64(t19) - 1)
        var t22 uint32 = uint32(rune(t21))
        println__T_u32(t22)
    default:
        panic("non-exhaustive match")
    }
    var value_3 uint32 = 1114111
    var t14 _goml_Option__char = char_from_u32(value_3)
    switch t14 != _goml_Option__char(0) {
    case false:
        println__T_string("none")
    case true:
        var t16 rune = rune(uint64(t14) - 1)
        var t17 uint32 = uint32(rune(t16))
        println__T_u32(t17)
    default:
        panic("non-exhaustive match")
    }
    var value_2 uint32 = 1114112
    var t9 _goml_Option__char = char_from_u32(value_2)
    switch t9 != _goml_Option__char(0) {
    case false:
        println__T_string("none")
    case true:
        var t11 rune = rune(uint64(t9) - 1)
        var t12 uint32 = uint32(rune(t11))
        println__T_u32(t12)
    default:
        panic("non-exhaustive match")
    }
    var t0 _goml_Option__char
    var value_1 uint32 = 128512
    var t8 _goml_Option__char = __goml_builtin_char_from_uint32(value_1)
    t0 = t8
    switch t0 != _goml_Option__char(0) {
    case false:
        var value string = "none"
        var t1 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t1)
        return struct{}{}
    case true:
        var t3 rune = rune(uint64(t0) - 1)
        var t4 string
        var t7 string = char_to_string_1(t3)
        t4 = t7
        var t5 string = _goml_ToString_string_to_string(t4)
        _goml_runtime_core_string_println(t5)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func char_from_u32(value uint32) _goml_Option__char {
    var t0 bool = utf8_valid_scalar(value)
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        var t3 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
        return t3
    } else {
        return _goml_Option__char(0)
    }
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_u32(value uint32) struct{} {
    var t0 string
    var t2 string = __goml_builtin_uint32_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    var t4 bool = value <= 1114111
    if t4 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            var t8 bool = value <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t0 = t7
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        var t3 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
        return t3
    } else {
        return _goml_Option__char(0)
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_u32_to_string(self uint32) string {
    var t0 uint64 = uint64(uint32(self))
    var t1 string = decimal_string(t0)
    return t1
}

func char_to_string_1(value rune) string {
    var t0 uint32 = uint32(rune(value))
    var t1 bool
    var t4 bool = t0 <= 1114111
    if t4 {
        var t5 bool = t0 >= 55296
        var t6 bool
        if t5 {
            var t8 bool = t0 <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t1 = t7
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_char_to_string(value)
        return t2
    } else {
        _goml_runtime_core_string_get("", -1)
        return ""
    }
}

func utf8_valid_scalar(value uint32) bool {
    var t0 bool = value <= 1114111
    if t0 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            var t4 bool = value <= 57343
            t2 = t4
        } else {
            t2 = false
        }
        var t3 bool = !t2
        return t3
    } else {
        return false
    }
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
