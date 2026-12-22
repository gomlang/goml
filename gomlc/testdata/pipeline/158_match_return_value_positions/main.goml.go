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

type closure_env_closure_after_match_f_0 struct {}

type _goml_Ordering uint8

func add_after_match(flag bool) int32 {
    var t0 int32
    if flag {
        return 5
    }
    t0 = 7
    return t0 + 1
}

func main0() struct{} {
    var t0 int32 = add_after_match(false)
    var t26 string = _goml_ToString_i32_to_string(t0)
    _goml_runtime_core_string_println(t26)
    var t1 int32
    var flag_4 bool = true
    var t24 int32
    Shared_inline_cont1:
    for {
        if flag_4 {
            t1 = 5
            break Shared_inline_cont1
        } else {
            t24 = 7
        }
        t1 = t24 + 1
        break Shared_inline_cont1
    }
    var t22 string = _goml_ToString_i32_to_string(t1)
    _goml_runtime_core_string_println(t22)
    var t2 string
    var flag_3 bool = false
    var t20 int
    Shared_inline_cont3:
    for {
        if flag_3 {
            t2 = "early"
            break Shared_inline_cont3
        } else {
            t20 = 7
        }
        t2 = isize_to_string(t20)
        break Shared_inline_cont3
    }
    var t18 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t18)
    var t3 string
    var flag_2 bool = true
    var t16 int
    Shared_inline_cont5:
    for {
        if flag_2 {
            t3 = "early"
            break Shared_inline_cont5
        } else {
            t16 = 7
        }
        t3 = isize_to_string(t16)
        break Shared_inline_cont5
    }
    var t14 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t14)
    var t4 int32
    var flag_1 bool = false
    var t12 closure_env_closure_after_match_f_0 = closure_env_closure_after_match_f_0{}
    var f_1 func(bool) int32 = func(p0 bool) int32 {
        return closure_closure_after_match_f_0_apply(t12, p0)
    }
    t4 = f_1(flag_1)
    var t10 string = _goml_ToString_i32_to_string(t4)
    _goml_runtime_core_string_println(t10)
    var t5 int32
    var flag bool = true
    var t8 closure_env_closure_after_match_f_0 = closure_env_closure_after_match_f_0{}
    var f func(bool) int32 = func(p0 bool) int32 {
        return closure_closure_after_match_f_0_apply(t8, p0)
    }
    t5 = f(flag)
    var t6 string = _goml_ToString_i32_to_string(t5)
    _goml_runtime_core_string_println(t6)
    return struct{}{}
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_closure_after_match_f_0_apply(env closure_env_closure_after_match_f_0, inner bool) int32 {
    var t0 int32
    if inner {
        return 2
    }
    t0 = 4
    return t0 + 3
}

func main() {
    main0()
}
