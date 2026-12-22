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

func array_get__4_int(arr [4]int, index int) int {
    return arr[index]
}

func array_get__3_int(arr [3]int, index int) int {
    return arr[index]
}

func array_get__2_Ptr_int(arr [2]*_goml_ref_int, index int) *_goml_ref_int {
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

type closure_env_constructor_0 struct {}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Result__isize__string struct {
    _p1 string
    _p0 int
    _tag uint8
}

type _goml_Option__Result__isize__string struct {
    _p0 _goml_Result__isize__string
    _tag uint8
}

type _goml_Message__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Message__string struct {
    _p0 string
    _tag uint8
}

var _goml_REPEATED [4]int = [4]int{7, 7, 7, 7}

func count(counter *_goml_ref_int) int {
    var t0 int = ref_get__int(counter)
    var t1 int = t0 + 1
    ref_set__int(counter, t1)
    return ref_get__int(counter)
}

func choose(value _goml_Option__isize) _goml_Result__isize__string {
    var x int = 90
    if value._tag != 1 {
        return _goml_Result__isize__string{
            _p0: x,
            _tag: 0,
        }
    }
    var t0 int = value._p0
    if t0 > 2 {
        var t2 int = t0 + 1
        var t3 int = t0 + t2
        return _goml_Result__isize__string{
            _p0: t3,
            _tag: 0,
        }
    } else {
        return _goml_Result__isize__string{
            _p0: x,
            _tag: 0,
        }
    }
}

func main0() struct{} {
    var _eq_rhs [4]int = [4]int{7, 7, 7, 7}
    var t0 int = array_get__4_int(_goml_REPEATED, 0)
    var t1 int = array_get__4_int(_eq_rhs, 0)
    var t2 bool = _goml_PartialEq_isize_eq(t0, t1)
    var t3 bool
    if t2 {
        var t91 int = array_get__4_int(_goml_REPEATED, 1)
        var t92 int = array_get__4_int(_eq_rhs, 1)
        var t93 bool = t91 == t92
        if t93 {
            var t94 int = array_get__4_int(_goml_REPEATED, 2)
            var t95 int = array_get__4_int(_eq_rhs, 2)
            var t96 bool = t94 == t95
            if t96 {
                var t97 int = array_get__4_int(_goml_REPEATED, 3)
                var t98 int = array_get__4_int(_eq_rhs, 3)
                t3 = t97 == t98
            } else {
                t3 = false
            }
        } else {
            t3 = false
        }
    } else {
        t3 = false
    }
    println__T_bool(t3)
    var t4 [3]int = [3]int{1, 1, 1}
    var _eq_rhs_1 [3]int = [3]int{1, 1, 1}
    var t5 int = array_get__3_int(t4, 0)
    var t6 int = array_get__3_int(_eq_rhs_1, 0)
    var t7 bool = _goml_PartialEq_isize_eq(t5, t6)
    var t8 bool
    if t7 {
        var t84 int = array_get__3_int(t4, 1)
        var t85 int = array_get__3_int(_eq_rhs_1, 1)
        var t86 bool = t84 == t85
        if t86 {
            var t87 int = array_get__3_int(t4, 2)
            var t88 int = array_get__3_int(_eq_rhs_1, 2)
            t8 = t87 == t88
        } else {
            t8 = false
        }
    } else {
        t8 = false
    }
    println__T_bool(t8)
    var t9 int = 2
    println__T_isize(t9)
    println__T_bool(true)
    var counter *_goml_ref_int = _goml_Ref_isize_new(0)
    var t10 int = count(counter)
    var values [3]int = func(value int) [3]int {
        var result [3]int
        for index := range result {
            result[index] = value
        }
        return result
    }(t10)
    var _eq_rhs_2 [3]int = [3]int{1, 1, 1}
    var t11 int = array_get__3_int(values, 0)
    var t12 int = array_get__3_int(_eq_rhs_2, 0)
    var t13 bool = _goml_PartialEq_isize_eq(t11, t12)
    var t14 bool
    if t13 {
        var t77 int = array_get__3_int(values, 1)
        var t78 int = array_get__3_int(_eq_rhs_2, 1)
        var t79 bool = t77 == t78
        if t79 {
            var t80 int = array_get__3_int(values, 2)
            var t81 int = array_get__3_int(_eq_rhs_2, 2)
            t14 = t80 == t81
        } else {
            t14 = false
        }
    } else {
        t14 = false
    }
    println__T_bool(t14)
    var t15 int = count(counter)
    func(value int) [0]int {
        var result [0]int
        for index := range result {
            result[index] = value
        }
        return result
    }(t15)
    println__T_bool(true)
    var t16 int = _goml_Ref_isize_get(counter)
    println__T_isize(t16)
    var shared [2]*_goml_ref_int = repeated_N_2_T_Ref_isize(counter)
    var t17 *_goml_ref_int = array_get__2_Ptr_int(shared, 0)
    _goml_Ref_isize_set(t17, 7)
    var t18 *_goml_ref_int = array_get__2_Ptr_int(shared, 1)
    var t19 int = _goml_Ref_isize_get(t18)
    println__T_isize(t19)
    var _eq_lhs [4]int = repeated_N_4_T_isize(5)
    var _eq_rhs_3 [4]int = [4]int{5, 5, 5, 5}
    var t20 int = array_get__4_int(_eq_lhs, 0)
    var t21 int = array_get__4_int(_eq_rhs_3, 0)
    var t22 bool = t20 == t21
    var t23 bool
    if t22 {
        var t65 int = array_get__4_int(_eq_lhs, 1)
        var t66 int = array_get__4_int(_eq_rhs_3, 1)
        var t67 bool = t65 == t66
        if t67 {
            var t68 int = array_get__4_int(_eq_lhs, 2)
            var t69 int = array_get__4_int(_eq_rhs_3, 2)
            var t70 bool = t68 == t69
            if t70 {
                var t71 int = array_get__4_int(_eq_lhs, 3)
                var t72 int = array_get__4_int(_eq_rhs_3, 3)
                t23 = t71 == t72
            } else {
                t23 = false
            }
        } else {
            t23 = false
        }
    } else {
        t23 = false
    }
    println__T_bool(t23)
    var t24 _goml_Option__isize = _goml_Option__isize{
        _p0: 3,
        _tag: 1,
    }
    var t25 _goml_Result__isize__string = choose(t24)
    var t26 int = _goml_Result_isize_string_unwrap_or(t25, -1)
    println__T_isize(t26)
    var t27 _goml_Option__isize = _goml_Option__isize{
        _p0: 1,
        _tag: 1,
    }
    var t28 _goml_Result__isize__string = choose(t27)
    var t29 int = _goml_Result_isize_string_unwrap_or(t28, -1)
    println__T_isize(t29)
    var t30 _goml_Result__isize__string = choose(_goml_Option__isize{
        _tag: 0,
    })
    var t31 int = _goml_Result_isize_string_unwrap_or(t30, -1)
    var t63 string = _goml_ToString_isize_to_string(t31)
    _goml_runtime_core_string_println(t63)
    var t32 _goml_Result__isize__string = _goml_Result__isize__string{
        _p0: 8,
        _tag: 0,
    }
    var nested _goml_Option__Result__isize__string = _goml_Option__Result__isize__string{
        _p0: t32,
        _tag: 1,
    }
    var t33 _goml_Result__isize__string = _goml_Result__isize__string{
        _p0: 8,
        _tag: 0,
    }
    var t34 _goml_Option__Result__isize__string = _goml_Option__Result__isize__string{
        _p0: t33,
        _tag: 1,
    }
    var t35 bool = _goml_PartialEq_Option_Result_isize_string_eq(nested, t34)
    var t61 string = _goml_ToString_bool_to_string(t35)
    _goml_runtime_core_string_println(t61)
    var t36 closure_env_constructor_0 = closure_env_constructor_0{}
    var constructor func(int) _goml_Message__isize = func(p0 int) _goml_Message__isize {
        return closure_constructor_0_apply(t36, p0)
    }
    var t37 _goml_Message__isize = constructor(9)
    var t38 string = _goml_Debug_Message_isize_debug(t37)
    var t59 string = _goml_ToString_string_to_string(t38)
    _goml_runtime_core_string_println(t59)
    var named _goml_Message__string = _goml_Message__string{
        _p0: "named",
        _tag: 2,
    }
    var t39 string = _goml_Debug_Message_string_debug(named)
    var t57 string = _goml_ToString_string_to_string(t39)
    _goml_runtime_core_string_println(t57)
    var empty_message _goml_Message__isize = _goml_Message__isize{
        _tag: 0,
    }
    var t40 string = _goml_Debug_Message_isize_debug(empty_message)
    var t55 string = _goml_ToString_string_to_string(t40)
    _goml_runtime_core_string_println(t55)
    var index int = 0
    Loop_loop0:
    for index < 3 {
        var t48 _goml_Option__isize = _goml_Option__isize{
            _p0: index,
            _tag: 1,
        }
        if t48._tag != 1 {
            break Loop_loop0
        }
        var t49 int = t48._p0
        if t49 < 2 {
            var t53 string = _goml_ToString_isize_to_string(t49)
            _goml_runtime_core_string_println(t53)
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        } else {
            break Loop_loop0
        }
    }
    var t45 string = _goml_ToString_isize_to_string(index)
    _goml_runtime_core_string_println(t45)
    var t41 int = ref_get__int(counter)
    var t42 string = _goml_ToString_isize_to_string(t41)
    _goml_runtime_core_string_println(t42)
    return struct{}{}
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    return ref_get__int(self)
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func println__T_bool(value bool) struct{} {
    var t0 string = _goml_runtime_core_bool_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_PartialEq_isize_eq(self int, other int) bool {
    return self == other
}

func println__T_isize(value int) struct{} {
    var t0 string = __goml_builtin_int_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    return ref__int(value)
}

func repeated_N_2_T_Ref_isize(value *_goml_ref_int) [2]*_goml_ref_int {
    return func(value *_goml_ref_int) [2]*_goml_ref_int {
        var result [2]*_goml_ref_int
        for index := range result {
            result[index] = value
        }
        return result
    }(value)
}

func repeated_N_4_T_isize(value int) [4]int {
    return func(value int) [4]int {
        var result [4]int
        for index := range result {
            result[index] = value
        }
        return result
    }(value)
}

func _goml_Result_isize_string_unwrap_or(self _goml_Result__isize__string, fallback int) int {
    switch self._tag {
    case 0:
        return self._p0
    case 1:
        return fallback
    default:
        panic("non-exhaustive match")
    }
}

func _goml_PartialEq_Option_Result_isize_string_eq(self _goml_Option__Result__isize__string, other _goml_Option__Result__isize__string) bool {
    switch other._tag {
    case 0:
        return self._tag == 0
    case 1:
        var t0 _goml_Result__isize__string = other._p0
        if self._tag == 1 {
            var t1 _goml_Result__isize__string = self._p0
            return _goml_PartialEq_Result_isize_string_eq(t1, t0)
        } else {
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Debug_Message_isize_debug(self _goml_Message__isize) string {
    switch self._tag {
    case 0:
        return "Message::Empty"
    case 1:
        var t0 int = self._p0
        var t1 string = _goml_ToString_isize_to_string(t0)
        return "Message::Value(" + t1 + ")"
    case 2:
        var t5 int = self._p0
        var t6 string = "Message::Named { " + "value: "
        var t7 string = _goml_ToString_isize_to_string(t5)
        return t6 + t7 + " }"
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Debug_Message_string_debug(self _goml_Message__string) string {
    switch self._tag {
    case 0:
        return "Message::Empty"
    case 1:
        var t0 string = self._p0
        var t1 string = _goml_ToString_string_to_string(t0)
        return "Message::Value(" + t1 + ")"
    case 2:
        var t5 string = self._p0
        var t6 string = "Message::Named { " + "value: "
        var t7 string = _goml_ToString_string_to_string(t5)
        return t6 + t7 + " }"
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    return _goml_runtime_core_bool_to_string(self)
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_PartialEq_Result_isize_string_eq(self _goml_Result__isize__string, other _goml_Result__isize__string) bool {
    switch other._tag {
    case 0:
        var t0 int = other._p0
        if self._tag == 0 {
            var t1 int = self._p0
            return t1 == t0
        } else {
            return false
        }
    case 1:
        var t3 string = other._p1
        if self._tag == 1 {
            var t4 string = self._p1
            return t4 == t3
        } else {
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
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

func closure_constructor_0_apply(env closure_env_constructor_0, ctor_arg_ int) _goml_Message__isize {
    return _goml_Message__isize{
        _p0: ctor_arg_,
        _tag: 1,
    }
}

func main() {
    main0()
}
