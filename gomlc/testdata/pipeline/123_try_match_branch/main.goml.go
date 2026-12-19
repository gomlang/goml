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
    Shared_k0:
    for {
        switch choice._tag {
        case 0:
            var t2 bool = choice._p0
            var t3 int32
            var t4 string
            Shared_commute_arm0:
            for {
                Shared_commute_arm1:
                for {
                    if t2 {
                        t3 = 10
                        break Shared_commute_arm0
                    } else {
                        t4 = "left failed"
                        break Shared_commute_arm1
                    }
                }
                var t5 _goml_Result__i32__string = _goml_Result__i32__string{
                    _p1: t4,
                    _tag: 1,
                }
                return t5
            }
            t0 = t3
            break Shared_k0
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
                var t10 int32 = t7._p0
                t8 = t10
            case 1:
                var t11 string = t7._p1
                var t12 _goml_Result__i32__string = _goml_Result__i32__string{
                    _p1: t11,
                    _tag: 1,
                }
                return t12
            default:
                panic("non-exhaustive match")
            }
            var t9 int32 = t8 + 1
            t0 = t9
            break Shared_k0
        case 2:
            var t15 int32 = choice._p1
            t0 = t15
            break Shared_k0
        default:
            panic("non-exhaustive match")
        }
    }
    var t1 _goml_Result__i32__string = _goml_Result__i32__string{
        _p0: t0,
        _tag: 0,
    }
    return t1
}

func show(res _goml_Result__i32__string) string {
    switch res._tag {
    case 0:
        var t0 int32 = res._p0
        var t1 string
        var t3 string = __goml_builtin_int32_to_string(t0)
        t1 = t3
        var t2 string = "ok " + t1
        return t2
    case 1:
        var t4 string = res._p1
        var t5 string = "err " + t4
        return t5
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
        var t33 string = "ok " + t32
        t8 = t33
    case 1:
        var t34 string = t7._p1
        var t35 string = "err " + t34
        t8 = t35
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
        var t26 string = "ok " + t25
        t11 = t26
    case 1:
        var t27 string = t10._p1
        var t28 string = "err " + t27
        t11 = t28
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
        var t19 string = "ok " + t18
        t14 = t19
    case 1:
        var t20 string = t13._p1
        var t21 string = "err " + t20
        t14 = t21
    default:
        panic("non-exhaustive match")
    }
    var t15 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t15)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
