package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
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

type closure_env_main_0 struct {}

type closure_env_main_1 struct {}

type closure_env_main_2 struct {}

type closure_env_main_3 struct {}

type closure_env_main_4 struct {}

type closure_env_main_5 struct {}

type closure_env_main_6 struct {}

type closure_env_main_7 struct {}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

type _goml_Result__isize__string struct {
    _p1 string
    _p0 int
    _tag uint8
}

type _goml_Result__isize__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

func main0() struct{} {
    var some _goml_Option__isize = _goml_Option__isize{
        _p0: 3,
        _tag: 1,
    }
    var t0 closure_env_main_0 = closure_env_main_0{}
    var t1 func(int) string = func(p0 int) string {
        return closure_main_0_apply(t0, p0)
    }
    var mapped _goml_Option__string = _goml_Option_isize_map(some, t1)
    var t2 string = _goml_Option_string_unwrap_or(mapped, "missing")
    println__T_string(t2)
    var t3 closure_env_main_1 = closure_env_main_1{}
    var t4 func(int) string = func(p0 int) string {
        return closure_main_1_apply(t3, p0)
    }
    var static_mapped _goml_Option__string = _goml_Option_isize_map(some, t4)
    var t5 string = _goml_Option_string_unwrap_or(static_mapped, "missing")
    println__T_string(t5)
    var t6 closure_env_main_2 = closure_env_main_2{}
    var t7 func(int) _goml_Option__string = func(p0 int) _goml_Option__string {
        return closure_main_2_apply(t6, p0)
    }
    var chained _goml_Option__string = _goml_Option_isize_and_then(some, t7)
    var t8 string = _goml_Option_string_unwrap_or(chained, "missing")
    println__T_string(t8)
    var none _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    var converted _goml_Result__isize__string = _goml_Option_isize_ok_or(none, "none")
    var t9 closure_env_main_3 = closure_env_main_3{}
    var t10 func(string) int = func(p0 string) int {
        return closure_main_3_apply(t9, p0)
    }
    var t11 int = _goml_Result_isize_string_unwrap_or_else(converted, t10)
    println__T_isize(t11)
    var ok _goml_Result__isize__string = _goml_Result__isize__string{
        _p0: 5,
        _tag: 0,
    }
    var t12 closure_env_main_4 = closure_env_main_4{}
    var t13 func(int) int = func(p0 int) int {
        return closure_main_4_apply(t12, p0)
    }
    var t14 _goml_Result__isize__string = _goml_Result_isize_string_map(ok, t13)
    var t15 int
    var fallback_1 int = 0
    switch t14._tag {
    case 0:
        var t39 int = t14._p0
        t15 = t39
    case 1:
        t15 = fallback_1
    default:
        panic("non-exhaustive match")
    }
    var t37 string = _goml_ToString_isize_to_string(t15)
    _goml_runtime_core_string_println(t37)
    var t16 closure_env_main_5 = closure_env_main_5{}
    var t17 func(string) int = func(p0 string) int {
        return closure_main_5_apply(t16, p0)
    }
    var mapped_error _goml_Result__isize__isize
    var t34 string = "bad"
    var t35 int = t17(t34)
    var t36 _goml_Result__isize__isize = _goml_Result__isize__isize{
        _p0: t35,
        _tag: 1,
    }
    mapped_error = t36
    var t18 closure_env_main_6 = closure_env_main_6{}
    var t19 func(int) int = func(p0 int) int {
        return closure_main_6_apply(t18, p0)
    }
    var t20 int
    switch mapped_error._tag {
    case 0:
        var t31 int = mapped_error._p0
        t20 = t31
    case 1:
        var t32 int = mapped_error._p0
        var t33 int = t19(t32)
        t20 = t33
    default:
        panic("non-exhaustive match")
    }
    var t29 string = _goml_ToString_isize_to_string(t20)
    _goml_runtime_core_string_println(t29)
    var t21 closure_env_main_7 = closure_env_main_7{}
    var t22 func(int) _goml_Result__string__string = func(p0 int) _goml_Result__string__string {
        return closure_main_7_apply(t21, p0)
    }
    var next _goml_Result__string__string
    var t27 int = 5
    var t28 _goml_Result__string__string = t22(t27)
    next = t28
    var t23 string
    var fallback string = "missing"
    switch next._tag {
    case 0:
        var t26 string = next._p0
        t23 = t26
    case 1:
        t23 = fallback
    default:
        panic("non-exhaustive match")
    }
    var t24 string = _goml_ToString_string_to_string(t23)
    _goml_runtime_core_string_println(t24)
    return struct{}{}
}

func _goml_Option_isize_map(self _goml_Option__isize, map_fn func(int) string) _goml_Option__string {
    switch self._tag {
    case 0:
        return _goml_Option__string{
            _tag: 0,
        }
    case 1:
        var t0 int = self._p0
        var t1 string = map_fn(t0)
        var t2 _goml_Option__string = _goml_Option__string{
            _p0: t1,
            _tag: 1,
        }
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Option_string_unwrap_or(self _goml_Option__string, fallback string) string {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 string = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Option_isize_and_then(self _goml_Option__isize, next func(int) _goml_Option__string) _goml_Option__string {
    switch self._tag {
    case 0:
        return _goml_Option__string{
            _tag: 0,
        }
    case 1:
        var t0 int = self._p0
        var t1 _goml_Option__string = next(t0)
        return t1
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Option_isize_ok_or(self _goml_Option__isize, error_ string) _goml_Result__isize__string {
    switch self._tag {
    case 0:
        var t0 _goml_Result__isize__string = _goml_Result__isize__string{
            _p1: error_,
            _tag: 1,
        }
        return t0
    case 1:
        var t1 int = self._p0
        var t2 _goml_Result__isize__string = _goml_Result__isize__string{
            _p0: t1,
            _tag: 0,
        }
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Result_isize_string_unwrap_or_else(self _goml_Result__isize__string, fallback func(string) int) int {
    switch self._tag {
    case 0:
        var t0 int = self._p0
        return t0
    case 1:
        var t1 string = self._p1
        var t2 int = fallback(t1)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Result_isize_string_map(self _goml_Result__isize__string, map_fn func(int) int) _goml_Result__isize__string {
    switch self._tag {
    case 0:
        var t0 int = self._p0
        var t1 int = map_fn(t0)
        var t2 _goml_Result__isize__string = _goml_Result__isize__string{
            _p0: t1,
            _tag: 0,
        }
        return t2
    case 1:
        var t3 string = self._p1
        var t4 _goml_Result__isize__string = _goml_Result__isize__string{
            _p1: t3,
            _tag: 1,
        }
        return t4
    default:
        panic("non-exhaustive match")
    }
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

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_main_0_apply(env closure_env_main_0, value int) string {
    var t0 string = __goml_builtin_int_to_string(value)
    return t0
}

func closure_main_1_apply(env closure_env_main_1, value int) string {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    var t1 string = "static:" + t0
    return t1
}

func closure_main_2_apply(env closure_env_main_2, value int) _goml_Option__string {
    var t0 string
    var t3 string = __goml_builtin_int_to_string(value)
    t0 = t3
    var t1 string = "value:" + t0
    var t2 _goml_Option__string = _goml_Option__string{
        _p0: t1,
        _tag: 1,
    }
    return t2
}

func closure_main_3_apply(env closure_env_main_3, error_ string) int {
    var t0 int = _goml_runtime_core_string_len(error_)
    return t0
}

func closure_main_4_apply(env closure_env_main_4, value int) int {
    var t0 int = value + 2
    return t0
}

func closure_main_5_apply(env closure_env_main_5, value string) int {
    var t0 int = _goml_runtime_core_string_len(value)
    return t0
}

func closure_main_6_apply(env closure_env_main_6, value int) int {
    return value
}

func closure_main_7_apply(env closure_env_main_7, value int) _goml_Result__string__string {
    var t0 string
    var t3 string = __goml_builtin_int_to_string(value)
    t0 = t3
    var t1 string = "next:" + t0
    var t2 _goml_Result__string__string = _goml_Result__string__string{
        _p0: t1,
        _tag: 0,
    }
    return t2
}

func main() {
    main0()
}
