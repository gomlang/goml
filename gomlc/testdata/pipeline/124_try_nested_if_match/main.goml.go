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

type _goml_Ordering uint8

type _goml_Mode uint8

const (
    _goml_Take _goml_Mode = 0
    _goml_Skip _goml_Mode = 1
)

type _goml_Option__i32 uint64

func nested(top bool, mode _goml_Mode, inner_flag bool) _goml_Option__i32 {
    var t0 int32
    if top {
        switch mode {
        case _goml_Take:
            var t2 _goml_Option__i32
            if inner_flag {
                var t6 _goml_Option__i32 = _goml_Option__i32(uint64(int64(8) + 2147483648) + 1)
                t2 = t6
            } else {
                t2 = _goml_Option__i32(0)
            }
            var t3 int32
            switch t2 != _goml_Option__i32(0) {
            case false:
                return _goml_Option__i32(0)
            case true:
                var t5 int32 = int32(int64(uint64(t2) - 1) - 2147483648)
                t3 = t5
            default:
                panic("non-exhaustive match")
            }
            var t4 int32 = t3 + 1
            t0 = t4
        case _goml_Skip:
            t0 = 20
        default:
            panic("non-exhaustive match")
        }
    } else {
        var t7 _goml_Option__i32
        if inner_flag {
            var t11 _goml_Option__i32 = _goml_Option__i32(uint64(int64(8) + 2147483648) + 1)
            t7 = t11
        } else {
            t7 = _goml_Option__i32(0)
        }
        var t8 int32
        switch t7 != _goml_Option__i32(0) {
        case false:
            return _goml_Option__i32(0)
        case true:
            var t10 int32 = int32(int64(uint64(t7) - 1) - 2147483648)
            t8 = t10
        default:
            panic("non-exhaustive match")
        }
        var t9 int32 = t8 + 2
        t0 = t9
    }
    var t1 _goml_Option__i32 = _goml_Option__i32(uint64(int64(t0) + 2147483648) + 1)
    return t1
}

func main0() struct{} {
    var t0 _goml_Option__i32 = nested(true, _goml_Take, true)
    var t1 string
    switch t0 != _goml_Option__i32(0) {
    case false:
        t1 = "none"
    case true:
        var t18 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
        var t19 string = i32_to_string(t18)
        var t20 string = "some=" + t19
        t1 = t20
    default:
        panic("non-exhaustive match")
    }
    var t16 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t16)
    var t2 _goml_Option__i32 = nested(true, _goml_Skip, false)
    var t3 string
    switch t2 != _goml_Option__i32(0) {
    case false:
        t3 = "none"
    case true:
        var t13 int32 = int32(int64(uint64(t2) - 1) - 2147483648)
        var t14 string = i32_to_string(t13)
        var t15 string = "some=" + t14
        t3 = t15
    default:
        panic("non-exhaustive match")
    }
    var t11 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t11)
    var t4 _goml_Option__i32 = nested(false, _goml_Take, false)
    var t5 string
    switch t4 != _goml_Option__i32(0) {
    case false:
        t5 = "none"
    case true:
        var t8 int32 = int32(int64(uint64(t4) - 1) - 2147483648)
        var t9 string = i32_to_string(t8)
        var t10 string = "some=" + t9
        t5 = t10
    default:
        panic("non-exhaustive match")
    }
    var t6 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t6)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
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
