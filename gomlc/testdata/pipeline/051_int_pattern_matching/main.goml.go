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

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
}

type _goml_Tuple2_int8_int16 struct {
    _0 int8
    _1 int16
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

type _goml_PairData struct {
    head int32
    tail int64
}

type _goml_Ordering uint8

func is_special8(value int8) bool {
    switch value {
    case 5:
        return true
    case 7:
        return true
    default:
        return false
    }
}

func match_tuple(values _goml_Tuple2_int8_int16) bool {
    var t0 int8 = values._0
    var t1 int16 = values._1
    switch t1 {
    case 2:
        switch t0 {
        case 1:
            return true
        default:
            return false
        }
    default:
        return false
    }
}

func match_struct(pair _goml_PairData) bool {
    var t0 int32 = pair.head
    var t1 int64 = pair.tail
    switch t1 {
    case 200:
        switch t0 {
        case 100:
            return true
        default:
            return false
        }
    case 300:
        return true
    default:
        return false
    }
}

func main0() struct{} {
    var tuple_first int8 = 1
    var tuple_second int16 = 2
    var t0 _goml_Tuple2_int8_int16 = _goml_Tuple2_int8_int16{
        _0: tuple_first,
        _1: tuple_second,
    }
    var tuple_result_hit bool = match_tuple(t0)
    var t1 _goml_Tuple2_int8_int16 = _goml_Tuple2_int8_int16{
        _0: 3,
        _1: 4,
    }
    var tuple_result_miss bool = match_tuple(t1)
    var t2 _goml_PairData = _goml_PairData{
        head: 100,
        tail: 200,
    }
    var pair_first bool = match_struct(t2)
    var t3 _goml_PairData = _goml_PairData{
        head: 10,
        tail: 300,
    }
    var pair_second bool = match_struct(t3)
    var t4 bool = is_special8(5)
    var part1 string
    var label_8 string = "i8="
    var t34 string = _goml_ToString_bool_to_string(t4)
    var t35 string = label_8 + t34
    part1 = t35
    var t5 bool
    var value_3 int16 = 1024
    switch value_3 {
    case 1024:
        t5 = true
    case 2048:
        t5 = true
    default:
        t5 = false
    }
    var part2 string
    var label_7 string = ",i16="
    var t32 string = _goml_ToString_bool_to_string(t5)
    var t33 string = label_7 + t32
    part2 = t33
    var t6 bool
    var value_2 int32 = 8192
    switch value_2 {
    case 4096:
        t6 = true
    case 8192:
        t6 = true
    default:
        t6 = false
    }
    var part3 string
    var label_6 string = ",i32="
    var t30 string = _goml_ToString_bool_to_string(t6)
    var t31 string = label_6 + t30
    part3 = t31
    var t7 bool
    var value_1 int64 = 16384
    switch value_1 {
    case 16384:
        t7 = true
    case 32768:
        t7 = true
    default:
        t7 = false
    }
    var part4 string
    var label_5 string = ",int64_a="
    var t28 string = _goml_ToString_bool_to_string(t7)
    var t29 string = label_5 + t28
    part4 = t29
    var t8 bool
    var value int64 = 32768
    switch value {
    case 16384:
        t8 = true
    case 32768:
        t8 = true
    default:
        t8 = false
    }
    var part5 string
    var label_4 string = ",int64_b="
    var t26 string = _goml_ToString_bool_to_string(t8)
    var t27 string = label_4 + t26
    part5 = t27
    var part6 string
    var label_3 string = ",tuple_hit="
    var t24 string = _goml_ToString_bool_to_string(tuple_result_hit)
    var t25 string = label_3 + t24
    part6 = t25
    var part7 string
    var label_2 string = ",tuple_miss="
    var t22 string = _goml_ToString_bool_to_string(tuple_result_miss)
    var t23 string = label_2 + t22
    part7 = t23
    var part8 string
    var label_1 string = ",struct_first="
    var t20 string = _goml_ToString_bool_to_string(pair_first)
    var t21 string = label_1 + t20
    part8 = t21
    var part9 string
    var label string = ",struct_second="
    var t18 string = _goml_ToString_bool_to_string(pair_second)
    var t19 string = label + t18
    part9 = t19
    var t9 string = part1 + part2
    var t10 string = t9 + part3
    var t11 string = t10 + part4
    var t12 string = t11 + part5
    var t13 string = t12 + part6
    var t14 string = t13 + part7
    var t15 string = t14 + part8
    var message string = t15 + part9
    var t16 string = _goml_ToString_string_to_string(message)
    _goml_runtime_core_string_println(t16)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
