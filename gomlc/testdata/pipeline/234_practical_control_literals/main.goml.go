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

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func unwrap_or_negative(value _goml_Option__isize) int {
    switch value._tag {
    case 1:
        var t0 int = value._p0
        return t0
    default:
        return -1
    }
}

func count_to(limit int) int {
    var counter *_goml_ref_int
    var value int = 0
    var t5 *_goml_ref_int = ref__int(value)
    counter = t5
    var t0 int
    Loop_loop_expr0:
    for {
        var current int
        var t4 int = ref_get__int(counter)
        current = t4
        var t1 bool = current >= limit
        Shared_k0:
        for {
            if t1 {
                t0 = current
                break Loop_loop_expr0
            } else {
                break Shared_k0
            }
        }
        var t2 int = current + 1
        ref_set__int(counter, t2)
        continue
    }
    return t0
}

func loop_option(value _goml_Option__isize) int {
    var t0 int
    switch value._tag {
    case 1:
        var t1 int = value._p0
        t0 = t1
        return t0
    default:
        t0 = -2
        return t0
    }
}

func nested_loop_value() int {
    var t0 int
    t0 = 7
    return t0
}

func main0() struct{} {
    println__T_string("C:\\tmp\\\"quoted\\\"")
    var t0 string = "" + "}"
    var t38 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t38)
    var t1 _goml_Option__isize = _goml_Option__isize{
        _p0: 11,
        _tag: 1,
    }
    var t2 int = unwrap_or_negative(t1)
    var t3 string
    var t37 string = __goml_builtin_int_to_string(t2)
    t3 = t37
    var t35 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t35)
    var t4 int
    t4 = -1
    var t5 string
    var t34 string = __goml_builtin_int_to_string(t4)
    t5 = t34
    var t32 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t32)
    var t6 int = count_to(4)
    var t7 string
    var t31 string = __goml_builtin_int_to_string(t6)
    t7 = t31
    var t29 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t29)
    var t8 _goml_Option__isize = _goml_Option__isize{
        _p0: 9,
        _tag: 1,
    }
    var t9 int = loop_option(t8)
    var t10 string
    var t28 string = __goml_builtin_int_to_string(t9)
    t10 = t28
    var t26 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t26)
    var t11 int = loop_option(_goml_Option__isize{
        _tag: 0,
    })
    var t12 string
    var t25 string = __goml_builtin_int_to_string(t11)
    t12 = t25
    var t23 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t23)
    var t13 int = nested_loop_value()
    var t14 string
    var t22 string = __goml_builtin_int_to_string(t13)
    t14 = t22
    var t20 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t20)
    var t15 bool
    var value string = "C:\\tmp"
    switch value {
    case "C:\\tmp":
        t15 = true
    default:
        t15 = false
    }
    var t16 string
    var t19 string = _goml_runtime_core_bool_to_string(t15)
    t16 = t19
    var t17 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t17)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
