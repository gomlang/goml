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

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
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

type _goml_FnIterator__isize struct {
    next_fn func() _goml_Option__isize
}

type closure_env_goml_builtin_range_0 struct {
    current *_goml_ref_int
    end int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var value string = "a你好z"
    var t0 bool = string_starts_with(value, "a你")
    var t40 string = _goml_ToString_bool_to_string(t0)
    _goml_runtime_core_string_println(t40)
    var t1 bool = string_starts_with(value, "你")
    var t38 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t38)
    var t2 bool = string_starts_with(value, "")
    var t36 string = _goml_ToString_bool_to_string(t2)
    _goml_runtime_core_string_println(t36)
    var t3 bool = string_ends_with(value, "好z")
    var t34 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t34)
    var t4 bool = string_ends_with(value, "你好")
    var t32 string = _goml_ToString_bool_to_string(t4)
    _goml_runtime_core_string_println(t32)
    var t5 bool
    var suffix string = ""
    var t23 int = string_byte_len(suffix)
    var t24 int = string_byte_len(value)
    var t25 bool = t23 > t24
    if t25 {
        t5 = false
    } else {
        var t26 int = string_byte_len(value)
        var t27 int = string_byte_len(suffix)
        var start int = t26 - t27
        var t28 bool = string_is_char_boundary(value, start)
        if t28 {
            var t29 int = string_byte_len(value)
            var t30 string = string_byte_slice(value, start, t29)
            var t31 bool = t30 == suffix
            t5 = t31
        } else {
            t5 = false
        }
    }
    var t21 string = _goml_ToString_bool_to_string(t5)
    _goml_runtime_core_string_println(t21)
    var t6 bool = string_contains(value, "你好")
    var t19 string = _goml_ToString_bool_to_string(t6)
    _goml_runtime_core_string_println(t19)
    var t7 bool = string_contains(value, "好z")
    var t17 string = _goml_ToString_bool_to_string(t7)
    _goml_runtime_core_string_println(t17)
    var t8 bool = string_contains(value, "你z")
    var t15 string = _goml_ToString_bool_to_string(t8)
    _goml_runtime_core_string_println(t15)
    var t9 bool = string_contains(value, "")
    var t13 string = _goml_ToString_bool_to_string(t9)
    _goml_runtime_core_string_println(t13)
    var t10 bool = string_contains(value, "a你好z!")
    var t11 string = _goml_ToString_bool_to_string(t10)
    _goml_runtime_core_string_println(t11)
    return struct{}{}
}

func string_starts_with(self string, prefix string) bool {
    var t0 int
    var t13 int = _goml_runtime_core_string_len(prefix)
    t0 = t13
    var t1 int
    var t12 int = _goml_runtime_core_string_len(self)
    t1 = t12
    var t2 bool = t0 <= t1
    var t3 bool
    if t2 {
        var t9 int
        var t11 int = _goml_runtime_core_string_len(prefix)
        t9 = t11
        var t10 bool = string_is_char_boundary_1(self, t9)
        t3 = t10
    } else {
        t3 = false
    }
    if t3 {
        var t4 int
        var t8 int = _goml_runtime_core_string_len(prefix)
        t4 = t8
        var t5 string
        var start int = 0
        var t7 string = string_byte_slice_1(self, start, t4)
        t5 = t7
        var t6 bool = t5 == prefix
        return t6
    } else {
        return false
    }
}

func string_ends_with(self string, suffix string) bool {
    var t0 int
    var t15 int = _goml_runtime_core_string_len(suffix)
    t0 = t15
    var t1 int
    var t14 int = _goml_runtime_core_string_len(self)
    t1 = t14
    var t2 bool = t0 > t1
    if t2 {
        return false
    } else {
        var t3 int
        var t13 int = _goml_runtime_core_string_len(self)
        t3 = t13
        var t4 int
        var t12 int = _goml_runtime_core_string_len(suffix)
        t4 = t12
        var start int = t3 - t4
        var t5 bool
        var t11 bool = string_is_char_boundary_1(self, start)
        t5 = t11
        if t5 {
            var t6 int
            var t10 int = _goml_runtime_core_string_len(self)
            t6 = t10
            var t7 string
            var t9 string = string_byte_slice_1(self, start, t6)
            t7 = t9
            var t8 bool = t7 == suffix
            return t8
        } else {
            return false
        }
    }
}

func string_contains(self string, expected string) bool {
    var t0 int
    var t30 int = _goml_runtime_core_string_len(expected)
    t0 = t30
    var t1 bool = t0 == 0
    if t1 {
        return true
    } else {
        var t2 int
        var t29 int = _goml_runtime_core_string_len(expected)
        t2 = t29
        var t3 int
        var t28 int = _goml_runtime_core_string_len(self)
        t3 = t28
        var t4 bool = t2 > t3
        if t4 {
            return false
        } else {
            var t5 int
            var t27 int = _goml_runtime_core_string_len(self)
            t5 = t27
            var t6 int
            var t26 int = _goml_runtime_core_string_len(expected)
            t6 = t26
            var t7 int = t5 - t6
            var t8 int = t7 + 1
            var t9 _goml_FnIterator__isize
            var start int = 0
            var current *_goml_ref_int = ref__int(start)
            var t23 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
                current: current,
                end: t8,
            }
            var t24 func() _goml_Option__isize = func() _goml_Option__isize {
                return closure_goml_builtin_range_0_apply(t23)
            }
            var t25 _goml_FnIterator__isize = _goml_FnIterator_isize_from_fn(t24)
            t9 = t25
            var for_iter _goml_FnIterator__isize
            for_iter = t9
            Loop_loop0:
            for {
                var for_next _goml_Option__isize
                var t21 func() _goml_Option__isize = for_iter.next_fn
                var t22 _goml_Option__isize = t21()
                for_next = t22
                switch for_next._tag {
                case 0:
                    break Loop_loop0
                case 1:
                    var t10 int = for_next._p0
                    var t11 int
                    var t20 int = _goml_runtime_core_string_len(expected)
                    t11 = t20
                    var end int = t10 + t11
                    var t12 bool
                    var t19 bool = string_is_char_boundary_1(self, t10)
                    t12 = t19
                    var t13 bool
                    if t12 {
                        var t18 bool = string_is_char_boundary_1(self, end)
                        t13 = t18
                    } else {
                        t13 = false
                    }
                    var t14 bool
                    if t13 {
                        var t15 string
                        var t17 string = string_byte_slice_1(self, t10, end)
                        t15 = t17
                        var t16 bool = t15 == expected
                        t14 = t16
                    } else {
                        t14 = false
                    }
                    if t14 {
                        return true
                    } else {
                        continue
                    }
                default:
                    panic("non-exhaustive match")
                }
            }
            return false
        }
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func string_is_char_boundary(self string, index int) bool {
    var t0 bool = string_is_char_boundary_1(self, index)
    return t0
}

func string_byte_slice(self string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(self, start)
    var t1 bool
    if t0 {
        var t4 bool = string_is_char_boundary_1(self, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(self, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(self, -1, -1)
        return t3
    }
}

func string_is_char_boundary_1(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int
        var t11 int = _goml_runtime_core_string_len(value)
        t9 = t11
        var t10 bool = index > t9
        t1 = t10
    }
    if t1 {
        return false
    } else {
        var t2 int
        var t8 int = _goml_runtime_core_string_len(value)
        t2 = t8
        var t3 bool = index == t2
        if t3 {
            return true
        } else {
            var t4 uint8
            var t7 uint8 = _goml_runtime_core_string_byte_get(value, index)
            t4 = t7
            var t5 uint8 = t4 & 192
            var t6 bool = t5 != 128
            return t6
        }
    }
}

func string_byte_slice_1(value string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(value, start)
    var t1 bool
    if t0 {
        var t4 bool = string_is_char_boundary_1(value, end)
        t1 = t4
    } else {
        t1 = false
    }
    if t1 {
        var t2 string = _goml_runtime_core_string_byte_slice(value, start, end)
        return t2
    } else {
        var t3 string = _goml_runtime_core_string_byte_slice(value, -1, -1)
        return t3
    }
}

func _goml_FnIterator_isize_from_fn(next_fn func() _goml_Option__isize) _goml_FnIterator__isize {
    var t0 _goml_FnIterator__isize = _goml_FnIterator__isize{
        next_fn: next_fn,
    }
    return t0
}

func closure_goml_builtin_range_0_apply(env closure_env_goml_builtin_range_0) _goml_Option__isize {
    var current *_goml_ref_int = env.current
    var end int = env.end
    var value int = ref_get__int(current)
    var t0 bool = value < end
    if t0 {
        var t1 int = value + 1
        ref_set__int(current, t1)
        var t2 _goml_Option__isize = _goml_Option__isize{
            _p0: value,
            _tag: 1,
        }
        return t2
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func main() {
    main0()
}
