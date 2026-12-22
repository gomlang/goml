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

type _goml_Choice struct {
    _p1 int32
    _p0 bool
    _tag uint8
}

type _goml_Result__i32__string struct {
    _p1 string
    _p0 int32
    _tag uint8
}

func choose(choice _goml_Choice) _goml_Result__i32__string {
    var t0 int32
    switch choice._tag {
    case 0:
        var t2 bool = choice._p0
        var t3 int32
        var t4 string
        Shared_commute_arm0:
        for {
            if t2 {
                t3 = 10
                break Shared_commute_arm0
            } else {
                t4 = "left failed"
            }
            return _goml_Result__i32__string{
                _p1: t4,
                _tag: 1,
            }
        }
        t0 = t3
    case 1:
        var t6 bool = choice._p0
        var t7 _goml_Result__i32__string
        if t6 {
            var t13 _goml_Result__i32__string = _goml_Result__i32__string{
                _p0: 20,
                _tag: 0,
            }
            t7 = t13
        } else {
            var t14 _goml_Result__i32__string = _goml_Result__i32__string{
                _p1: "right failed",
                _tag: 1,
            }
            t7 = t14
        }
        var t8 int32
        switch t7._tag {
        case 0:
            t8 = t7._p0
        case 1:
            var t11 string = t7._p1
            return _goml_Result__i32__string{
                _p1: t11,
                _tag: 1,
            }
        default:
            panic("non-exhaustive match")
        }
        t0 = t8 + 1
    case 2:
        t0 = choice._p1
    default:
        panic("non-exhaustive match")
    }
    return _goml_Result__i32__string{
        _p0: t0,
        _tag: 0,
    }
}

func show(res _goml_Result__i32__string) string {
    switch res._tag {
    case 0:
        var t0 int32 = res._p0
        var t1 string = __goml_builtin_int32_to_string(t0)
        return "ok " + t1
    case 1:
        var t4 string = res._p1
        return "err " + t4
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Choice = _goml_Choice{
        _p0: true,
        _tag: 0,
    }
    var t1 _goml_Result__i32__string = choose(t0)
    var t2 string = show(t1)
    var t38 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t38)
    var t3 _goml_Choice = _goml_Choice{
        _p0: true,
        _tag: 1,
    }
    var t4 _goml_Result__i32__string = choose(t3)
    var t5 string = show(t4)
    var t36 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t36)
    var t6 _goml_Choice = _goml_Choice{
        _p1: 5,
        _tag: 2,
    }
    var t7 _goml_Result__i32__string = choose(t6)
    var t8 string
    switch t7._tag {
    case 0:
        var t31 int32 = t7._p0
        var t32 string = i32_to_string(t31)
        t8 = "ok " + t32
    case 1:
        var t34 string = t7._p1
        t8 = "err " + t34
    default:
        panic("non-exhaustive match")
    }
    var t29 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t29)
    var t9 _goml_Choice = _goml_Choice{
        _p0: false,
        _tag: 0,
    }
    var t10 _goml_Result__i32__string = choose(t9)
    var t11 string
    switch t10._tag {
    case 0:
        var t24 int32 = t10._p0
        var t25 string = i32_to_string(t24)
        t11 = "ok " + t25
    case 1:
        var t27 string = t10._p1
        t11 = "err " + t27
    default:
        panic("non-exhaustive match")
    }
    var t22 string = _goml_ToString_string_to_string(t11)
    _goml_runtime_core_string_println(t22)
    var t12 _goml_Choice = _goml_Choice{
        _p0: false,
        _tag: 1,
    }
    var t13 _goml_Result__i32__string = choose(t12)
    var t14 string
    switch t13._tag {
    case 0:
        var t17 int32 = t13._p0
        var t18 string = i32_to_string(t17)
        t14 = "ok " + t18
    case 1:
        var t20 string = t13._p1
        t14 = "err " + t20
    default:
        panic("non-exhaustive match")
    }
    var t15 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t15)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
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

func main() {
    main0()
}
