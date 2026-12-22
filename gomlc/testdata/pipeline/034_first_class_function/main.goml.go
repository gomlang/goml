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

type closure_env_closure_apply_0 struct {}

type closure_env_global_invoker_0 struct {}

type closure_env_composer_closure_0 struct {}

type _goml_Ordering uint8

func double(x int32) int32 {
    return x * 2
}

func increment(x int32) int32 {
    return x + 1
}

func main0() struct{} {
    var first int32
    var value int32 = 4
    first = double(value)
    var composed int32
    var t22 int32 = increment(first)
    composed = double(t22)
    var t0 closure_env_closure_apply_0 = closure_env_closure_apply_0{}
    var closure_apply func(int32) int32 = func(p0 int32) int32 {
        return closure_closure_apply_0_apply(t0, p0)
    }
    var closure_result int32 = closure_apply(composed)
    var t1 closure_env_global_invoker_0 = closure_env_global_invoker_0{}
    var global_invoker func(func(int32) int32, int32) int32 = func(p0 func(int32) int32, p1 int32) int32 {
        return closure_global_invoker_0_apply(t1, p0, p1)
    }
    var invoked_with_global int32 = global_invoker(double, 3)
    var t2 closure_env_composer_closure_0 = closure_env_composer_closure_0{}
    var composer_closure func(int32) int32 = func(p0 int32) int32 {
        return closure_composer_closure_0_apply(t2, p0)
    }
    var composed_by_closure int32 = composer_closure(5)
    var t3 string = __goml_builtin_int32_to_string(composed)
    var t19 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t19)
    var t5 string = __goml_builtin_int32_to_string(closure_result)
    var t16 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t16)
    var t7 string = __goml_builtin_int32_to_string(invoked_with_global)
    var t13 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t13)
    var t9 string = __goml_builtin_int32_to_string(composed_by_closure)
    var t10 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t10)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_closure_apply_0_apply(env closure_env_closure_apply_0, value int32) int32 {
    return increment(value)
}

func closure_global_invoker_0_apply(env closure_env_global_invoker_0, func_to_call func(int32) int32, value int32) int32 {
    return func_to_call(value)
}

func closure_composer_closure_0_apply(env closure_env_composer_closure_0, value int32) int32 {
    var t0 int32 = increment(value)
    return double(t0)
}

func main() {
    main0()
}
