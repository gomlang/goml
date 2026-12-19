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

type _goml_Option__i32 uint64

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func mixed(primary bool, secondary bool) _goml_Option__string {
    var t0 _goml_Option__i32
    if primary {
        var t16 _goml_Option__i32 = _goml_Option__i32(uint64(int64(4) + 2147483648) + 1)
        t0 = t16
    } else {
        t0 = _goml_Option__i32(0)
    }
    var t1 int32
    switch t0 != _goml_Option__i32(0) {
    case false:
        return _goml_Option__string{
            _tag: 0,
        }
    case true:
        var t15 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
        t1 = t15
    default:
        panic("non-exhaustive match")
    }
    var t2 _goml_Option__i32
    if secondary {
        var t14 _goml_Option__i32 = _goml_Option__i32(uint64(int64(9) + 2147483648) + 1)
        t2 = t14
    } else {
        t2 = _goml_Option__i32(0)
    }
    var t3 string
    switch t2 != _goml_Option__i32(0) {
    case false:
        t3 = "extra=none"
    case true:
        var t10 int32 = int32(int64(uint64(t2) - 1) - 2147483648)
        var t11 string
        var t13 string = __goml_builtin_int32_to_string(t10)
        t11 = t13
        var t12 string = "extra=" + t11
        t3 = t12
    default:
        panic("non-exhaustive match")
    }
    var t4 string
    var t9 string = __goml_builtin_int32_to_string(t1)
    t4 = t9
    var t5 string = "value=" + t4
    var t6 string = t5 + ","
    var t7 string = t6 + t3
    var t8 _goml_Option__string = _goml_Option__string{
        _p0: t7,
        _tag: 1,
    }
    return t8
}

func main0() struct{} {
    var t0 _goml_Option__string = mixed(true, true)
    var t1 string
    switch t0._tag {
    case 0:
        t1 = "none"
    case 1:
        var t16 string = t0._p0
        var t17 string = "some=" + t16
        t1 = t17
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t14)
    var t2 _goml_Option__string = mixed(true, false)
    var t3 string
    switch t2._tag {
    case 0:
        t3 = "none"
    case 1:
        var t12 string = t2._p0
        var t13 string = "some=" + t12
        t3 = t13
    default:
        panic("non-exhaustive match")
    }
    var t10 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t10)
    var t4 _goml_Option__string = mixed(false, true)
    var t5 string
    switch t4._tag {
    case 0:
        t5 = "none"
    case 1:
        var t8 string = t4._p0
        var t9 string = "some=" + t8
        t5 = t9
    default:
        panic("non-exhaustive match")
    }
    var t6 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t6)
    return struct{}{}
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

func _goml_ToString_string_to_string(self string) string {
    return self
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
