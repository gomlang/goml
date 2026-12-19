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

func _goml_intrinsic_missing(s string) struct{} {
    println("missing: " + s)
    panic("")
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

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
}

func missing__string(s string) string {
    _goml_intrinsic_missing(s)
    var ret string
    return ret
}

type _goml_Tuple2_int_uint8 struct {
    _0 int
    _1 uint8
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
    _goml_RATIO float64 = 1.5
    _goml_COMPUTED_ENABLED bool = true
    _goml_CLASSIFIED_AT_COMPILE_TIME int = 1
)

func classify(value int) string {
    switch value {
    case 42:
        return "known"
    case 7:
        return "known"
    default:
        return "other"
    }
}

func classify_bool(value bool) string {
    switch value {
    case true:
        return "enabled"
    case false:
        return "disabled"
    default:
        panic("non-exhaustive match")
    }
}

func classify_computed_bool(value bool) string {
    var t0 bool = value == _goml_COMPUTED_ENABLED
    if t0 {
        return "enabled"
    } else {
        var t1 bool = value == false
        if t1 {
            return "disabled"
        } else {
            var t2 string = missing__string("")
            return t2
        }
    }
}

func classify_comptime_guard(value bool) string {
    var t0 bool = value == true
    var t1 string
    if t0 {
        t1 = "enabled"
    } else {
        var t2 bool = value == false
        if t2 {
            t1 = "disabled"
        } else {
            var t3 string = missing__string("")
            t1 = t3
        }
    }
    return t1
}

func classify_pair(value _goml_Tuple2_int_uint8) bool {
    var t0 int = value._0
    var t1 uint8 = value._1
    switch t1 {
    case 65:
        switch t0 {
        case 42:
            return true
        default:
            return false
        }
    default:
        return false
    }
}

func classify_string(value string) bool {
    switch value {
    case "hello":
        return true
    default:
        return false
    }
}

func classify_float(value float64) bool {
    var t0 bool = value == _goml_RATIO
    return t0
}

func for_binding() int {
    var total *_goml_ref_int
    var value int = 0
    var t7 *_goml_ref_int = ref__int(value)
    total = t7
    var for_source [2]int = [2]int{1, 2}
    var for_limit int = 2
    var for_index int = 0
    Loop_loop0:
    for {
        var t1 bool = for_index < for_limit
        if t1 {
            var for_item int = for_source[for_index]
            var t2 int = for_index + 1
            for_index = t2
            var t3 int
            var t6 int = ref_get__int(total)
            t3 = t6
            var t4 int = t3 + for_item
            ref_set__int(total, t4)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int = ref_get__int(total)
    return t0
}

func main0() struct{} {
    var t0 string = classify(42)
    println__T_string(t0)
    var t1 string = classify(7)
    println__T_string(t1)
    var t2 string = classify(0)
    println__T_string(t2)
    var t3 string = classify_bool(true)
    println__T_string(t3)
    var t4 string = classify_bool(false)
    println__T_string(t4)
    var t5 string = classify_computed_bool(true)
    println__T_string(t5)
    var t6 string = classify_computed_bool(false)
    println__T_string(t6)
    var t7 string = classify_comptime_guard(true)
    println__T_string(t7)
    var t8 string = classify_comptime_guard(false)
    println__T_string(t8)
    var t9 _goml_Tuple2_int_uint8 = _goml_Tuple2_int_uint8{
        _0: 42,
        _1: 65,
    }
    var t10 bool = classify_pair(t9)
    println__T_bool(t10)
    var t11 _goml_Tuple2_int_uint8 = _goml_Tuple2_int_uint8{
        _0: 42,
        _1: 66,
    }
    var t12 bool = classify_pair(t11)
    println__T_bool(t12)
    var t13 bool = classify_string("hello")
    println__T_bool(t13)
    var t14 bool = classify_float(1.5)
    var t38 string = _goml_ToString_bool_to_string(t14)
    _goml_runtime_core_string_println(t38)
    var t15 int
    var answer int = 9
    t15 = answer
    var t36 string = _goml_ToString_isize_to_string(t15)
    _goml_runtime_core_string_println(t36)
    var t16 int
    var value_4 int = 11
    t16 = value_4
    var t34 string = _goml_ToString_isize_to_string(t16)
    _goml_runtime_core_string_println(t34)
    var t17 bool
    var value_3 int = 42
    switch value_3 {
    case 42:
        t17 = true
    default:
        t17 = false
    }
    var t32 string = _goml_ToString_bool_to_string(t17)
    _goml_runtime_core_string_println(t32)
    var t18 bool
    var value_2 int = 41
    switch value_2 {
    case 42:
        t18 = true
    default:
        t18 = false
    }
    var t30 string = _goml_ToString_bool_to_string(t18)
    _goml_runtime_core_string_println(t30)
    var t19 bool
    var value_1 int = 42
    switch value_1 {
    case 42:
        t19 = true
    default:
        t19 = false
    }
    var t28 string = _goml_ToString_bool_to_string(t19)
    _goml_runtime_core_string_println(t28)
    var t20 bool
    var value int = 41
    switch value {
    case 42:
        t20 = true
    default:
        t20 = false
    }
    var t26 string = _goml_ToString_bool_to_string(t20)
    _goml_runtime_core_string_println(t26)
    var t21 int = for_binding()
    var t24 string = _goml_ToString_isize_to_string(t21)
    _goml_runtime_core_string_println(t24)
    var t22 string = _goml_ToString_isize_to_string(_goml_CLASSIFIED_AT_COMPILE_TIME)
    _goml_runtime_core_string_println(t22)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func signed_decimal_string(value int64) string {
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
