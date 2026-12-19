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

func maybe_value(flag bool) _goml_Option__i32 {
    if flag {
        var t0 _goml_Option__i32 = _goml_Option__i32(uint64(int64(4) + 2147483648) + 1)
        return t0
    } else {
        return _goml_Option__i32(0)
    }
}

func add(a int32, b int32) int32 {
    var t0 int32 = a + b
    return t0
}

func main0() struct{} {
    var t0 _goml_Option__i32
    var flag_1 bool = true
    var t19 _goml_Option__i32 = maybe_value(flag_1)
    var t20 int32
    Shared_inline_cont0:
    for {
        Shared_inline_join0:
        for {
            switch t19 != _goml_Option__i32(0) {
            case false:
                t0 = _goml_Option__i32(0)
                break Shared_inline_cont0
            case true:
                var t23 int32 = int32(int64(uint64(t19) - 1) - 2147483648)
                t20 = t23
                break Shared_inline_join0
            default:
                panic("non-exhaustive match")
            }
        }
        var t21 int32 = add(t20, 2)
        var t22 _goml_Option__i32 = _goml_Option__i32(uint64(int64(t21) + 2147483648) + 1)
        t0 = t22
        break Shared_inline_cont0
    }
    var t1 string
    switch t0 != _goml_Option__i32(0) {
    case false:
        t1 = "none"
    case true:
        var t16 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
        var t17 string = i32_to_string(t16)
        var t18 string = "some=" + t17
        t1 = t18
    default:
        panic("non-exhaustive match")
    }
    var t14 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t14)
    var t2 _goml_Option__i32
    var flag bool = false
    var t9 _goml_Option__i32 = maybe_value(flag)
    var t10 int32
    Shared_inline_cont3:
    for {
        Shared_inline_join1:
        for {
            switch t9 != _goml_Option__i32(0) {
            case false:
                t2 = _goml_Option__i32(0)
                break Shared_inline_cont3
            case true:
                var t13 int32 = int32(int64(uint64(t9) - 1) - 2147483648)
                t10 = t13
                break Shared_inline_join1
            default:
                panic("non-exhaustive match")
            }
        }
        var t11 int32 = add(t10, 2)
        var t12 _goml_Option__i32 = _goml_Option__i32(uint64(int64(t11) + 2147483648) + 1)
        t2 = t12
        break Shared_inline_cont3
    }
    var t3 string
    switch t2 != _goml_Option__i32(0) {
    case false:
        t3 = "none"
    case true:
        var t6 int32 = int32(int64(uint64(t2) - 1) - 2147483648)
        var t7 string = i32_to_string(t6)
        var t8 string = "some=" + t7
        t3 = t8
    default:
        panic("non-exhaustive match")
    }
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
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
