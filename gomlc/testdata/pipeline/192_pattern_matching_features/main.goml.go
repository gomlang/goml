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
        var t14 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        switch t14 {
        case 0, 1:
            t0 = "small"
        case 2, 3, 4:
            t0 = "middle"
        default:
            if t14 > 10 {
                t0 = "large"
            } else {
                t0 = "other"
            }
        }
    } else {
        t0 = "none"
    }
    var length int = vec_len__int32(numbers)
    var t1 string
    if length == 0 {
        t1 = "empty"
    } else {
        var tail []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
            var view []int32 = p0.items[p1:p2]
            if p2 > len(p0.items) {
                panic("slice bounds out of range")
            }
            return view
        }(numbers, 1, length)
        var first_1 int32 = vec_get__int32(numbers, 0)
        var t10 int = len(tail)
        var t11 int32 = int32(int(t10))
        if first_1 == t11 {
            t1 = "balanced"
        } else {
            t1 = "nonempty"
        }
    }
    var length_1 int = len(view)
    var t2 bool = length_1 >= 2
    var t3 string
    if t2 {
        var t8 int = length_1 - 1
        var last int32 = view[t8]
        var first int32 = view[0]
        if first == last {
            t3 = "same ends"
        } else {
            t3 = "different ends"
        }
    } else {
        t3 = "different ends"
    }
    return t0 + "/" + t1 + "/" + t3
}

func main0() struct{} {
    var t0 int32 = 3
    var values [4]int = [4]int{1, 2, 3, 1}
    var t1 int = array_get__4_int(values, 1)
    var t2 int = array_get__4_int(values, 2)
    var middle [2]int = [2]int{t1, t2}
    var last int = array_get__4_int(values, 3)
    var first int = array_get__4_int(values, 0)
    println__T_i32(t0)
    var t3 int = array_get__2_int(middle, 0)
    var t4 int = first + t3
    var t5 int = t4 + last
    println__T_isize(t5)
    var numbers *_goml_vec_int32 = vec_new__int32()
    vec_push__int32(numbers, 1)
    vec_push__int32(numbers, 8)
    var t6 int = vec_len__int32(numbers)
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
    var t41 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t41)
    var t10 _goml_Maybe = _goml_Maybe(uint64(int64(7) + 2147483648) + 1)
    var state *_goml_ref_Maybe = ref__Maybe(t10)
    Loop_loop0:
    for {
        var t34 _goml_Maybe = ref_get__Maybe(state)
        if t34 != _goml_Maybe(0) {
            var t35 int32 = int32(int64(uint64(t34) - 1) - 2147483648)
            var t37 string = _goml_ToString_i32_to_string(t35)
            _goml_runtime_core_string_println(t37)
            ref_set__Maybe(state, _goml_Maybe(0))
            continue
        } else {
            break Loop_loop0
        }
    }
    var t31 int32 = 6
    var t32 string = _goml_ToString_i32_to_string(t31)
    _goml_runtime_core_string_println(t32)
    var t11 int32
    var t27 int32 = 5
    var t28 int32
    var t30 int32 = 5
    t28 = t30
    t11 = t27 + t28
    var t25 string = _goml_ToString_i32_to_string(t11)
    _goml_runtime_core_string_println(t25)
    var t12 int32
    var t21 int32
    var t24 int32 = 11
    t21 = t24
    var t22 int32 = 1
    t12 = t21 + t22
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
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string = __goml_builtin_int_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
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

func main() {
    main0()
}
