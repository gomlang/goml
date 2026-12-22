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

func main0() struct{} {
    var start8 uint8 = 200
    var add8 uint8 = 55
    var sum8 uint8 = start8 + add8
    var neg8 uint8 = 0 - start8
    var start16 uint16 = 50000
    var add16 uint16 = 12000
    var sum16 uint16 = start16 + add16
    var diff16 uint16 = sum16 - start16
    var add32 uint32 = 123456789
    var neg32 uint32 = 0 - add32
    var start64 uint64 = 6000000000
    var add64 uint64 = 4000000000
    var sum64 uint64 = start64 + add64
    var diff64 uint64 = sum64 - add64
    var t0 string = __goml_builtin_uint8_to_string(sum8)
    var t1 string = t0 + ", "
    var t2 string = __goml_builtin_uint8_to_string(neg8)
    var t4 string = t1 + t2 + "; "
    var t5 string = __goml_builtin_uint16_to_string(diff16)
    var t7 string = t4 + t5 + "; "
    var t8 string = __goml_builtin_uint32_to_string(neg32)
    var t10 string = t7 + t8 + "; "
    var t11 string = __goml_builtin_uint64_to_string(diff64)
    var message string = t10 + t11
    var t12 string = _goml_ToString_string_to_string(message)
    _goml_runtime_core_string_println(t12)
    return struct{}{}
}

func __goml_builtin_uint8_to_string(value uint8) string {
    var t0 uint64 = uint64(uint8(value))
    return decimal_string(t0)
}

func __goml_builtin_uint16_to_string(value uint16) string {
    var t0 uint64 = uint64(uint16(value))
    return decimal_string(t0)
}

func __goml_builtin_uint32_to_string(value uint32) string {
    var t0 uint64 = uint64(uint32(value))
    return decimal_string(t0)
}

func __goml_builtin_uint64_to_string(value uint64) string {
    return decimal_string(value)
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
