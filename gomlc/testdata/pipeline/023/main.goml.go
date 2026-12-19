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

type _goml_Tuple2_int32_string struct {
    _0 int32
    _1 string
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

type _goml_Mixed struct {
    _p1 string
    _p0 int32
    _tag uint8
}

func match_mixed_pair(pair _goml_Tuple2_int32_string) int32 {
    var t0 int32 = pair._0
    var t1 string = pair._1
    switch t1 {
    case "zero":
        switch t0 {
        case 0:
            return 1
        default:
            return 4
        }
    case "one":
        switch t0 {
        case 0:
            return 2
        case 1:
            return 3
        default:
            return 5
        }
    default:
        switch t0 {
        case 0:
            return 2
        default:
            return 5
        }
    }
}

func match_mixed_enum(value _goml_Mixed) int32 {
    switch value._tag {
    case 0:
        var t0 int32 = value._p0
        switch t0 {
        case 0:
            return 6
        default:
            return 7
        }
    case 1:
        var t1 string = value._p1
        switch t1 {
        case "zero":
            return 8
        default:
            return 9
        }
    case 2:
        var t2 int32 = value._p0
        var t3 string = value._p1
        switch t3 {
        case "zero":
            switch t2 {
            case 0:
                return 10
            default:
                return 12
            }
        default:
            switch t2 {
            case 0:
                return 11
            default:
                return 13
            }
        }
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 0,
        _1: "zero",
    }
    var t1 int32 = match_mixed_pair(t0)
    var t2 string = i32_to_string(t1)
    println__T_string(t2)
    var t4 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 0,
        _1: "other",
    }
    var t5 int32 = match_mixed_pair(t4)
    var t6 string = i32_to_string(t5)
    println__T_string(t6)
    var t8 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 1,
        _1: "one",
    }
    var t9 int32 = match_mixed_pair(t8)
    var t10 string = i32_to_string(t9)
    println__T_string(t10)
    var t12 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 2,
        _1: "zero",
    }
    var t13 int32 = match_mixed_pair(t12)
    var t14 string = i32_to_string(t13)
    var t78 string = _goml_ToString_string_to_string(t14)
    _goml_runtime_core_string_println(t78)
    var t16 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 2,
        _1: "two",
    }
    var t17 int32 = match_mixed_pair(t16)
    var t18 string
    var t77 string = __goml_builtin_int32_to_string(t17)
    t18 = t77
    var t75 string = _goml_ToString_string_to_string(t18)
    _goml_runtime_core_string_println(t75)
    var t20 _goml_Mixed = _goml_Mixed{
        _p0: 0,
        _tag: 0,
    }
    var t21 int32 = match_mixed_enum(t20)
    var t22 string
    var t74 string = __goml_builtin_int32_to_string(t21)
    t22 = t74
    var t72 string = _goml_ToString_string_to_string(t22)
    _goml_runtime_core_string_println(t72)
    var t24 _goml_Mixed = _goml_Mixed{
        _p0: 5,
        _tag: 0,
    }
    var t25 int32 = match_mixed_enum(t24)
    var t26 string
    var t71 string = __goml_builtin_int32_to_string(t25)
    t26 = t71
    var t69 string = _goml_ToString_string_to_string(t26)
    _goml_runtime_core_string_println(t69)
    var t28 _goml_Mixed = _goml_Mixed{
        _p1: "zero",
        _tag: 1,
    }
    var t29 int32 = match_mixed_enum(t28)
    var t30 string
    var t68 string = __goml_builtin_int32_to_string(t29)
    t30 = t68
    var t66 string = _goml_ToString_string_to_string(t30)
    _goml_runtime_core_string_println(t66)
    var t32 _goml_Mixed = _goml_Mixed{
        _p1: "hello",
        _tag: 1,
    }
    var t33 int32 = match_mixed_enum(t32)
    var t34 string
    var t65 string = __goml_builtin_int32_to_string(t33)
    t34 = t65
    var t63 string = _goml_ToString_string_to_string(t34)
    _goml_runtime_core_string_println(t63)
    var t36 _goml_Mixed = _goml_Mixed{
        _p0: 0,
        _p1: "zero",
        _tag: 2,
    }
    var t37 int32 = match_mixed_enum(t36)
    var t38 string
    var t62 string = __goml_builtin_int32_to_string(t37)
    t38 = t62
    var t60 string = _goml_ToString_string_to_string(t38)
    _goml_runtime_core_string_println(t60)
    var t40 _goml_Mixed = _goml_Mixed{
        _p0: 0,
        _p1: "hello",
        _tag: 2,
    }
    var t41 int32 = match_mixed_enum(t40)
    var t42 string
    var t59 string = __goml_builtin_int32_to_string(t41)
    t42 = t59
    var t57 string = _goml_ToString_string_to_string(t42)
    _goml_runtime_core_string_println(t57)
    var t44 _goml_Mixed = _goml_Mixed{
        _p0: 2,
        _p1: "zero",
        _tag: 2,
    }
    var t45 int32 = match_mixed_enum(t44)
    var t46 string
    var t56 string = __goml_builtin_int32_to_string(t45)
    t46 = t56
    var t54 string = _goml_ToString_string_to_string(t46)
    _goml_runtime_core_string_println(t54)
    var t48 _goml_Mixed = _goml_Mixed{
        _p0: 3,
        _p1: "three",
        _tag: 2,
    }
    var t49 int32 = match_mixed_enum(t48)
    var t50 string
    var t53 string = __goml_builtin_int32_to_string(t49)
    t50 = t53
    var t51 string = _goml_ToString_string_to_string(t50)
    _goml_runtime_core_string_println(t51)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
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
