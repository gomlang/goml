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

type _goml_Result__i32__string struct {
    _p1 string
    _p0 int32
    _tag uint8
}

func parse(flag bool) _goml_Result__i32__string {
    if flag {
        var t0 _goml_Result__i32__string = _goml_Result__i32__string{
            _p0: 5,
            _tag: 0,
        }
        return t0
    } else {
        var t1 _goml_Result__i32__string = _goml_Result__i32__string{
            _p1: "bad-branch",
            _tag: 1,
        }
        return t1
    }
}

func bump(flag bool, fallback bool) _goml_Result__i32__string {
    var t0 int32
    Shared_k0:
    for {
        if flag {
            var t3 int32
            var t4 string
            Shared_commute_arm0:
            for {
                Shared_commute_arm1:
                for {
                    if fallback {
                        t3 = 5
                        break Shared_commute_arm0
                    } else {
                        t4 = "bad-branch"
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
        } else {
            t0 = 10
            break Shared_k0
        }
    }
    var t1 int32 = t0 + 1
    var t2 _goml_Result__i32__string = _goml_Result__i32__string{
        _p0: t1,
        _tag: 0,
    }
    return t2
}

func show(res _goml_Result__i32__string) string {
    switch res._tag {
    case 0:
        var t0 int32 = res._p0
        var t1 string
        var t3 string = __goml_builtin_int32_to_string(t0)
        t1 = t3
        var t2 string = "ok=" + t1
        return t2
    case 1:
        var t4 string = res._p1
        var t5 string = "err=" + t4
        return t5
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Result__i32__string = bump(true, true)
    var t1 string = show(t0)
    var t27 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t27)
    var t2 _goml_Result__i32__string = bump(true, false)
    var t3 string
    switch t2._tag {
    case 0:
        var t22 int32 = t2._p0
        var t23 string = i32_to_string(t22)
        var t24 string = "ok=" + t23
        t3 = t24
    case 1:
        var t25 string = t2._p1
        var t26 string = "err=" + t25
        t3 = t26
    default:
        panic("non-exhaustive match")
    }
    var t20 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t20)
    var t4 _goml_Result__i32__string
    var flag bool = false
    var fallback bool = false
    var t13 int32
    Shared_inline_cont3:
    for {
        Shared_inline_join0:
        for {
            if flag {
                var t16 _goml_Result__i32__string = parse(fallback)
                switch t16._tag {
                case 0:
                    var t17 int32 = t16._p0
                    t13 = t17
                    break Shared_inline_join0
                case 1:
                    var t18 string = t16._p1
                    var t19 _goml_Result__i32__string = _goml_Result__i32__string{
                        _p1: t18,
                        _tag: 1,
                    }
                    t4 = t19
                    break Shared_inline_cont3
                default:
                    panic("non-exhaustive match")
                }
            } else {
                t13 = 10
                break Shared_inline_join0
            }
        }
        var t14 int32 = t13 + 1
        var t15 _goml_Result__i32__string = _goml_Result__i32__string{
            _p0: t14,
            _tag: 0,
        }
        t4 = t15
        break Shared_inline_cont3
    }
    var t5 string
    switch t4._tag {
    case 0:
        var t8 int32 = t4._p0
        var t9 string = i32_to_string(t8)
        var t10 string = "ok=" + t9
        t5 = t10
    case 1:
        var t11 string = t4._p1
        var t12 string = "err=" + t11
        t5 = t12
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
