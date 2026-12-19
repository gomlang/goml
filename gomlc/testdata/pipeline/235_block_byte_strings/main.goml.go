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

func array_get__3_uint8(arr [3]uint8, index int) uint8 {
    return arr[index]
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

func answer() int {
    var base int = 40
    var t0 int = base + 2
    return t0
}

func loop_answer() int {
    var t0 int
    var base int = 6
    var t1 int = base * 7
    t0 = t1
    return t0
}

func main0() struct{} {
    var plain *_goml_vec_uint8 = &_goml_vec_uint8{
        items: []uint8{65, 10, 66},
    }
    var empty *_goml_vec_uint8 = &_goml_vec_uint8{
        items: []uint8{},
    }
    var raw *_goml_vec_uint8 = &_goml_vec_uint8{
        items: []uint8{114, 97, 119, 32, 92, 110, 32, 98, 121, 116, 101, 115},
    }
    var quoted *_goml_vec_uint8 = &_goml_vec_uint8{
        items: []uint8{113, 117, 111, 116, 101, 100, 32, 34, 116, 101, 120, 116, 34, 32, 97, 110, 100, 32, 35},
    }
    var fixed [3]uint8 = [3]uint8{65, 66, 67}
    var value int = answer()
    var t0 int = loop_answer()
    var t1 int = value + t0
    var t2 int = _goml_Vec_u8_len(plain)
    var t3 string = isize_to_string(t2)
    println__T_string(t3)
    var t4 int = _goml_Vec_u8_len(empty)
    var t5 string = isize_to_string(t4)
    println__T_string(t5)
    var t6 uint8
    var index_2 int = 0
    var t50 uint8 = vec_get__uint8(plain, index_2)
    t6 = t50
    var t7 int = int(uint8(t6))
    var t8 string
    var t49 string = __goml_builtin_int_to_string(t7)
    t8 = t49
    var t47 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t47)
    var t9 uint8
    var index_1 int = 1
    var t46 uint8 = vec_get__uint8(plain, index_1)
    t9 = t46
    var t10 int = int(uint8(t9))
    var t11 string
    var t45 string = __goml_builtin_int_to_string(t10)
    t11 = t45
    var t43 string = _goml_ToString_string_to_string(t11)
    _goml_runtime_core_string_println(t43)
    var t12 uint8
    var index int = 2
    var t42 uint8 = vec_get__uint8(plain, index)
    t12 = t42
    var t13 int = int(uint8(t12))
    var t14 string
    var t41 string = __goml_builtin_int_to_string(t13)
    t14 = t41
    var t39 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t39)
    var t15 int
    var t38 int = vec_len__uint8(raw)
    t15 = t38
    var t16 string
    var t37 string = __goml_builtin_int_to_string(t15)
    t16 = t37
    var t35 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t35)
    var t17 int
    var t34 int = vec_len__uint8(quoted)
    t17 = t34
    var t18 string
    var t33 string = __goml_builtin_int_to_string(t17)
    t18 = t33
    var t31 string = _goml_ToString_string_to_string(t18)
    _goml_runtime_core_string_println(t31)
    var t19 uint8 = array_get__3_uint8(fixed, 2)
    var t20 int = int(uint8(t19))
    var t21 string
    var t30 string = __goml_builtin_int_to_string(t20)
    t21 = t30
    var t28 string = _goml_ToString_string_to_string(t21)
    _goml_runtime_core_string_println(t28)
    var t22 string
    var t27 string = __goml_builtin_int_to_string(t1)
    t22 = t27
    var t25 string = _goml_ToString_string_to_string(t22)
    _goml_runtime_core_string_println(t25)
    var value_1 string = "block condition"
    var t23 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_println(t23)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_u8_len(self *_goml_vec_uint8) int {
    var t0 int = vec_len__uint8(self)
    return t0
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
