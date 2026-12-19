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

func missing__int32(s string) int32 {
    _goml_intrinsic_missing(s)
    var ret int32
    return ret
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

func unwrap_either(value _goml_Either) int32 {
    switch value._tag {
    case 0:
        var shared int32 = value._p0
        var t0 int32
        switch value._tag {
        case 0:
            t0 = 0
        case 1:
            t0 = 1
        default:
            panic("non-exhaustive match")
        }
        var t1 int32 = shared + t0
        return t1
    default:
        switch value._tag {
        case 1:
            var shared int32 = value._p0
            var t2 int32
            switch value._tag {
            case 0:
                t2 = 0
            case 1:
                t2 = 1
            default:
                panic("non-exhaustive match")
            }
            var t3 int32 = shared + t2
            return t3
        default:
            var t4 int32 = missing__int32("")
            return t4
        }
    }
}

func describe(value _goml_Maybe, numbers *_goml_vec_int32, view []int32) string {
    var t0 string
    switch value != _goml_Maybe(0) {
    case true:
        var t28 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        var t29 bool = t28 == 0
        if t29 {
            t0 = "small"
        } else {
            var t30 bool = t28 == 1
            if t30 {
                t0 = "small"
            } else {
                var t31 bool = t28 >= 2
                if t31 {
                    var t32 bool = t28 <= 4
                    if t32 {
                        t0 = "middle"
                    } else {
                        var t33 bool = t28 > 10
                        if t33 {
                            t0 = "large"
                        } else {
                            t0 = "other"
                        }
                    }
                } else {
                    var t34 bool = t28 > 10
                    if t34 {
                        t0 = "large"
                    } else {
                        t0 = "other"
                    }
                }
            }
        }
    default:
        t0 = "none"
    }
    var t1 int = vec_len__int32(numbers)
    var t2 bool = t1 == 0
    var t3 string
    if t2 {
        t3 = "empty"
    } else {
        var t15 int = vec_len__int32(numbers)
        var t16 bool = t15 >= 1
        if t16 {
            var first_1 int32 = vec_get__int32(numbers, 0)
            var t17 int = vec_len__int32(numbers)
            var tail []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
                var view []int32 = p0.items[p1:p2]
                if p2 > len(p0.items) {
                    panic("slice bounds out of range")
                }
                return view
            }(numbers, 1, t17)
            var t18 int
            var t24 int = len(tail)
            t18 = t24
            var t19 int32 = int32(int(t18))
            var t20 bool = first_1 == t19
            if t20 {
                t3 = "balanced"
            } else {
                var t21 int = vec_len__int32(numbers)
                var t22 bool = t21 >= 1
                if t22 {
                    t3 = "nonempty"
                } else {
                    var t23 string = missing__string("")
                    t3 = t23
                }
            }
        } else {
            var t25 int = vec_len__int32(numbers)
            var t26 bool = t25 >= 1
            if t26 {
                t3 = "nonempty"
            } else {
                var t27 string = missing__string("")
                t3 = t27
            }
        }
    }
    var t4 int = len(view)
    var t5 bool = t4 >= 2
    var t6 string
    if t5 {
        var first int32 = view[0]
        var t11 int = len(view)
        var t12 int = t11 - 1
        var t13 int = t12 + 0
        var last int32 = view[t13]
        var t14 bool = first == last
        if t14 {
            t6 = "same ends"
        } else {
            t6 = "different ends"
        }
    } else {
        t6 = "different ends"
    }
    var t7 string = t0 + "/"
    var t8 string = t7 + t3
    var t9 string = t8 + "/"
    var t10 string = t9 + t6
    return t10
}

func main0() struct{} {
    var t0 int32 = 3
    var values [4]int = [4]int{1, 2, 3, 1}
    var first int = array_get__4_int(values, 0)
    var last int = array_get__4_int(values, 3)
    var t1 int = array_get__4_int(values, 1)
    var t2 int = array_get__4_int(values, 2)
    var middle [2]int = [2]int{t1, t2}
    var t43 string = _goml_ToString_i32_to_string(t0)
    _goml_runtime_core_string_println(t43)
    var t3 int = array_get__2_int(middle, 0)
    var t4 int = first + t3
    var t5 int = t4 + last
    var t41 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t41)
    var numbers *_goml_vec_int32 = vec_new__int32()
    vec_push__int32(numbers, 1)
    vec_push__int32(numbers, 8)
    var t6 int
    var t40 int = vec_len__int32(numbers)
    t6 = t40
    var view []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(numbers, 0, t6)
    var t7 _goml_Maybe = _goml_Maybe(uint64(int64(3) + 2147483648) + 1)
    var t8 string = describe(t7, numbers, view)
    var t38 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t38)
    var empty *_goml_vec_int32 = vec_new__int32()
    var empty_view []int32 = func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(empty, 0, 0)
    var t9 string = describe(_goml_Maybe(0), empty, empty_view)
    var t36 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t36)
    var t10 _goml_Maybe = _goml_Maybe(uint64(int64(7) + 2147483648) + 1)
    var state *_goml_ref_Maybe
    var t35 *_goml_ref_Maybe = ref__Maybe(t10)
    state = t35
    Loop_loop0:
    for {
        var t29 _goml_Maybe
        var t34 _goml_Maybe = ref_get__Maybe(state)
        t29 = t34
        switch t29 != _goml_Maybe(0) {
        case true:
            var t30 int32 = int32(int64(uint64(t29) - 1) - 2147483648)
            var t32 string = _goml_ToString_i32_to_string(t30)
            _goml_runtime_core_string_println(t32)
            ref_set__Maybe(state, _goml_Maybe(0))
            continue
        default:
            break Loop_loop0
        }
    }
    var t26 int32 = 6
    var t27 string = _goml_ToString_i32_to_string(t26)
    _goml_runtime_core_string_println(t27)
    var t11 int32
    var value int32 = 5
    var t23 int32
    var t25 int32 = 5
    t23 = t25
    var t24 int32 = value + t23
    t11 = t24
    var t21 string = _goml_ToString_i32_to_string(t11)
    _goml_runtime_core_string_println(t21)
    var t12 _goml_Either = _goml_Either{
        _p0: 11,
        _tag: 1,
    }
    var t13 int32 = unwrap_either(t12)
    var t19 string = _goml_ToString_i32_to_string(t13)
    _goml_runtime_core_string_println(t19)
    var t14 string
    var value_1 rune = 98
    var t17 bool = value_1 >= 97
    if t17 {
        var t18 bool = value_1 <= 99
        if t18 {
            t14 = "abc"
        } else {
            t14 = "other"
        }
    } else {
        t14 = "other"
    }
    var t15 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t15)
    return struct{}{}
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
