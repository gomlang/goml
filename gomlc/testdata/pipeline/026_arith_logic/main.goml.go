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
    var base int32 = 10
    var sum int32 = base + 5
    var diff int32 = sum - 3
    var prod int32 = diff * 2
    var quot int32 = prod / 4
    var label_7 string = "sum="
    var t43 string = i32_to_string(sum)
    var t44 string = label_7 + t43
    println__T_string(t44)
    var label_6 string = "diff="
    var t40 string = i32_to_string(diff)
    var t41 string = label_6 + t40
    println__T_string(t41)
    var label_5 string = "prod="
    var t37 string = i32_to_string(prod)
    var t38 string = label_5 + t37
    println__T_string(t38)
    var label_4 string = "quot="
    var t34 string = i32_to_string(quot)
    var t35 string = label_4 + t34
    println__T_string(t35)
    var t4 bool
    t4 = false
    var t5 bool
    t5 = true
    var not_result bool = !false
    var t6 bool = !t4
    var t7 bool
    if t6 {
        var t30 int32 = prod * base
        var t31 int32 = sum + t30
        var t32 int32 = prod / 2
        var t33 int32 = t31 - t32
        switch t33 {
        case 0:
            t7 = false
        default:
            t7 = true
        }
    } else {
        t7 = false
    }
    var t8 bool
    if t7 {
        t8 = true
    } else {
        var t24 int32 = diff - quot
        var t25 int32 = t24 + base
        var t26 int32 = sum / 2
        var t27 int32 = t25 - t26
        var t28 bool
        switch t27 {
        case 0:
            t28 = false
        default:
            t28 = true
        }
        var t29 bool = !t28
        t8 = t29
    }
    var label_3 string = "and="
    var t21 string = _goml_ToString_bool_to_string(t4)
    var t22 string = label_3 + t21
    println__T_string(t22)
    var label_2 string = "or="
    var t18 string = _goml_ToString_bool_to_string(t5)
    var t19 string = label_2 + t18
    println__T_string(t19)
    var label_1 string = "not="
    var t15 string = _goml_ToString_bool_to_string(not_result)
    var t16 string = label_1 + t15
    println__T_string(t16)
    var label string = "mixed="
    var t12 string = _goml_ToString_bool_to_string(t8)
    var t13 string = label + t12
    println__T_string(t13)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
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
