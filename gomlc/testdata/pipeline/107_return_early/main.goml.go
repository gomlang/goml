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

func _goml_runtime_core_string_print(s string) struct{} {
    _goml_os.Stdout.WriteString(s)
    return struct{}{}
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

type closure_env_closure_early_f_0 struct {}

type _goml_Ordering uint8

func early(x int32) int32 {
    if x < 0 {
        return 0
    }
    if x == 0 {
        return 1
    }
    return x + 2
}

func main0() struct{} {
    print__T_string("e-1: ")
    var t1 int32 = early(-1)
    println__T_i32(t1)
    var value_3 string = "e0: "
    var t35 string = _goml_ToString_string_to_string(value_3)
    _goml_runtime_core_string_print(t35)
    var t4 int32 = early(0)
    var t33 string = _goml_ToString_i32_to_string(t4)
    _goml_runtime_core_string_println(t33)
    var value_2 string = "e3: "
    var t31 string = _goml_ToString_string_to_string(value_2)
    _goml_runtime_core_string_print(t31)
    var t7 int32 = early(3)
    var t29 string = _goml_ToString_i32_to_string(t7)
    _goml_runtime_core_string_println(t29)
    var value_1 string = "c7: "
    var t27 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_print(t27)
    var t10 int32
    var x_1 int32 = 7
    var t25 closure_env_closure_early_f_0 = closure_env_closure_early_f_0{}
    var f_1 func(int32) int32 = func(p0 int32) int32 {
        return closure_closure_early_f_0_apply(t25, p0)
    }
    t10 = f_1(x_1)
    var t23 string = _goml_ToString_i32_to_string(t10)
    _goml_runtime_core_string_println(t23)
    var value string = "c2: "
    var t21 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_print(t21)
    var t13 int32
    var x int32 = 2
    var t19 closure_env_closure_early_f_0 = closure_env_closure_early_f_0{}
    var f func(int32) int32 = func(p0 int32) int32 {
        return closure_closure_early_f_0_apply(t19, p0)
    }
    t13 = f(x)
    var t17 string = _goml_ToString_i32_to_string(t13)
    _goml_runtime_core_string_println(t17)
    var flag_1 bool = true
    Shared_inline_cont10:
    for {
        if flag_1 {
            break Shared_inline_cont10
        }
        println__T_string("after")
        break Shared_inline_cont10
    }
    if false {
        return struct{}{}
    }
    println__T_string("after")
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func print__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_print(t0)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
    }
}

func signed_decimal_string(value int64) string {
    if value < 0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        return "-" + t3
    } else {
        var t5 uint64 = uint64(int64(value))
        return decimal_string(t5)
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

func closure_closure_early_f_0_apply(env closure_env_closure_early_f_0, y int32) int32 {
    if y > 5 {
        return y
    }
    return y + 10
}

func main() {
    main0()
}
