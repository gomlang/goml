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
    _p0 string
    _p1 int32
    _tag uint8
}

func parse(flag bool) _goml_Result__i32__string {
    if flag {
        return _goml_Result__i32__string{
            _p1: 41,
            _tag: 1,
        }
    } else {
        return _goml_Result__i32__string{
            _p0: "bad",
            _tag: 0,
        }
    }
}

func compute(flag bool) _goml_Result__i32__string {
    var t0 _goml_Result__i32__string
    if flag {
        var t7 _goml_Result__i32__string = _goml_Result__i32__string{
            _p1: 41,
            _tag: 1,
        }
        t0 = t7
    } else {
        var t8 _goml_Result__i32__string = _goml_Result__i32__string{
            _p0: "bad",
            _tag: 0,
        }
        t0 = t8
    }
    var t1 int32
    switch t0._tag {
    case 0:
        var t4 string = t0._p0
        return _goml_Result__i32__string{
            _p0: t4,
            _tag: 0,
        }
    case 1:
        t1 = t0._p1
    default:
        panic("non-exhaustive match")
    }
    var t2 int32 = t1 + 1
    return _goml_Result__i32__string{
        _p1: t2,
        _tag: 1,
    }
}

func main0() struct{} {
    var t0 _goml_Result__i32__string = compute(true)
    var t1 string
    switch t0._tag {
    case 0:
        t1 = t0._p0
    case 1:
        var t19 int32 = t0._p1
        t1 = i32_to_string(t19)
    default:
        panic("non-exhaustive match")
    }
    var t16 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t16)
    var t2 _goml_Result__i32__string
    var flag bool = false
    var t9 _goml_Result__i32__string = parse(flag)
    var t10 int32
    Shared_inline_cont2:
    for {
        switch t9._tag {
        case 0:
            var t13 string = t9._p0
            t2 = _goml_Result__i32__string{
                _p0: t13,
                _tag: 0,
            }
            break Shared_inline_cont2
        case 1:
            t10 = t9._p1
        default:
            panic("non-exhaustive match")
        }
        var t11 int32 = t10 + 1
        var t12 _goml_Result__i32__string = _goml_Result__i32__string{
            _p1: t11,
            _tag: 1,
        }
        t2 = t12
        break Shared_inline_cont2
    }
    var t3 string
    switch t2._tag {
    case 0:
        t3 = t2._p0
    case 1:
        var t7 int32 = t2._p1
        t3 = i32_to_string(t7)
    default:
        panic("non-exhaustive match")
    }
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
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
