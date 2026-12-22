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

func _goml_intrinsic_missing(s string) struct{} {
    println("missing: " + s)
    panic("")
    return struct{}{}
}

func array_get__4_int(arr [4]int, index int) int {
    return arr[index]
}

func array_get__2_int(arr [2]int, index int) int {
    return arr[index]
}

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
}

func vec_push__int32(vec *_goml_vec_int32, elem int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int32(vec *_goml_vec_int32, index int) int32 {
    return vec.items[index]
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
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

type _goml_ref_Maybe struct {
    value _goml_Maybe
}

func ref__Maybe(value _goml_Maybe) *_goml_ref_Maybe {
    return &_goml_ref_Maybe{
        value: value,
    }
}

func ref_get__Maybe(reference *_goml_ref_Maybe) _goml_Maybe {
    return reference.value
}

func ref_set__Maybe(reference *_goml_ref_Maybe, value _goml_Maybe) struct{} {
    reference.value = value
    return struct{}{}
}

func missing__string(s string) string {
    _goml_intrinsic_missing(s)
    var ret string
    return ret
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

type _goml_Pair struct {
    left int32
    right int32
}

type _goml_Ordering uint8

type _goml_Maybe uint64

type _goml_Either struct {
    _p0 int32
    _tag uint8
}

func describe(value _goml_Maybe, numbers *_goml_vec_int32, view []int32) string {
    var t0 string
    if value != _goml_Maybe(0) {
        var t17 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        if t17 == 0 || t17 == 1 {
            t0 = "small"
        } else {
            if t17 >= 2 && t17 <= 4 {
                t0 = "middle"
            } else {
                var t24 bool = t17 > 10
                if t24 {
                    t0 = "large"
                } else {
                    t0 = "other"
                }
            }
        }
    } else {
        t0 = "none"
    }
    var length int = vec_len__int32(numbers)
    var t1 bool = length == 0
    var t2 string
    if t1 {
        t2 = "empty"
    } else {
        var first_1 int32 = vec_get__int32(numbers, 0)
        var tail []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
            var view []int32 = p0.items[p1:p2]
            if p2 > len(p0.items) {
                panic("slice bounds out of range")
            }
            return view
        }(numbers, 1, length)
        var t11 int
        var t16 int = len(tail)
        t11 = t16
        var t12 int32 = int32(int(t11))
        var t13 bool = first_1 == t12
        if t13 {
            t2 = "balanced"
        } else {
            var length_2 int = vec_len__int32(numbers)
            var t14 bool = length_2 >= 1
            if t14 {
                t2 = "nonempty"
            } else {
                var t15 string = missing__string("")
                t2 = t15
            }
        }
    }
    var length_1 int = len(view)
    var t3 bool = length_1 >= 2
    var t4 string
    if t3 {
        var first int32 = view[0]
        var t9 int = length_1 - 1
        var last int32 = view[t9]
        var t10 bool = first == last
        if t10 {
            t4 = "same ends"
        } else {
            t4 = "different ends"
        }
    } else {
        t4 = "different ends"
    }
    var t5 string = t0 + "/"
    var t6 string = t5 + t2
    var t7 string = t6 + "/"
    var t8 string = t7 + t4
    return t8
}

func main0() struct{} {
    var t0 int32 = 3
    var values [4]int = [4]int{1, 2, 3, 1}
    var first int = array_get__4_int(values, 0)
    var last int = array_get__4_int(values, 3)
    var t1 int = array_get__4_int(values, 1)
    var t2 int = array_get__4_int(values, 2)
    var middle [2]int = [2]int{t1, t2}
    println__T_i32(t0)
    var t3 int = array_get__2_int(middle, 0)
    var t4 int = first + t3
    var t5 int = t4 + last
    println__T_isize(t5)
    var numbers *_goml_vec_int32 = vec_new__int32()
    vec_push__int32(numbers, 1)
    vec_push__int32(numbers, 8)
    var t6 int = _goml_Vec_i32_len(numbers)
    var view []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(numbers, 0, t6)
    var t7 _goml_Maybe = _goml_Maybe(uint64(int64(3) + 2147483648) + 1)
    var t8 string = describe(t7, numbers, view)
    println__T_string(t8)
    var empty *_goml_vec_int32 = vec_new__int32()
    var empty_view []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(empty, 0, 0)
    var t9 string = describe(_goml_Maybe(0), empty, empty_view)
    var t40 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t40)
    var t10 _goml_Maybe = _goml_Maybe(uint64(int64(7) + 2147483648) + 1)
    var state *_goml_ref_Maybe
    var t39 *_goml_ref_Maybe = ref__Maybe(t10)
    state = t39
    Loop_loop0:
    for {
        var t33 _goml_Maybe
        var t38 _goml_Maybe = ref_get__Maybe(state)
        t33 = t38
        if t33 != _goml_Maybe(0) {
            var t34 int32 = int32(int64(uint64(t33) - 1) - 2147483648)
            var t36 string = _goml_ToString_i32_to_string(t34)
            _goml_runtime_core_string_println(t36)
            ref_set__Maybe(state, _goml_Maybe(0))
            continue
        } else {
            break Loop_loop0
        }
    }
    var t30 int32 = 6
    var t31 string = _goml_ToString_i32_to_string(t30)
    _goml_runtime_core_string_println(t31)
    var t11 int32
    var t26 int32 = 5
    var t27 int32
    var t29 int32 = 5
    t27 = t29
    var t28 int32 = t26 + t27
    t11 = t28
    var t24 string = _goml_ToString_i32_to_string(t11)
    _goml_runtime_core_string_println(t24)
    var t12 int32
    var t21 int32 = 11
    var t22 int32
    t22 = 1
    var t23 int32 = t21 + t22
    t12 = t23
    var t19 string = _goml_ToString_i32_to_string(t12)
    _goml_runtime_core_string_println(t19)
    var t13 string
    var value rune = 98
    if value >= 97 && value <= 99 {
        t13 = "abc"
    } else {
        t13 = "other"
    }
    var t14 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t14)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int32_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_i32_len(self *_goml_vec_int32) int {
    var t0 int = vec_len__int32(self)
    return t0
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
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
