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

type _goml_Tuple2_int32_bool struct {
    _0 int32
    _1 bool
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

type _goml_Point struct {
    x int32
    y int32
}

type _goml_Ordering uint8

type _goml_Color struct {
    _p0 int32
    _tag uint8
}

type _goml_Tag__i32 struct{}

type _goml_Tag__bool struct{}

type _goml_Tag__u8 struct{}

type _goml_Tag__char struct{}

type _goml_Tag__string struct{}

type _goml_Tag__tuple_i32_and_bool struct{}

type _goml_Tag__Point struct{}

type _goml_Tag__Color struct{}

type _goml_Option__i32 uint64

type _goml_Tag__Option__i32 struct{}

type _goml_Option__bool uint8

func _goml_enum_pack_Option__bool(value bool) _goml_Option__bool {
    if value {
        return _goml_Option__bool(2)
    } else {
        return _goml_Option__bool(1)
    }
}

type _goml_Tag__Option__bool struct{}

type _goml_Option__Option__i32 struct {
    _p0 _goml_Option__i32
    _tag uint8
}

type _goml_Tag__Option__Option__i32 struct{}

func main0() struct{} {
    both__T_i32(42, _goml_Tag__i32{})
    both__T_i32(3, _goml_Tag__i32{})
    both__T_i32(9, _goml_Tag__i32{})
    both__T_bool(true, _goml_Tag__bool{})
    both__T_bool(false, _goml_Tag__bool{})
    both__T_u8(99, _goml_Tag__u8{})
    var t0_source int = 9
    var t0 uint8 = uint8(int(t0_source))
    both__T_u8(t0, _goml_Tag__u8{})
    var t1_source int = 200
    var t1 uint8 = uint8(int(t1_source))
    both__T_u8(t1, _goml_Tag__u8{})
    both__T_char(120, _goml_Tag__char{})
    both__T_char(99, _goml_Tag__char{})
    both__T_char(122, _goml_Tag__char{})
    both__T_string("hi", _goml_Tag__string{})
    both__T_string("ho", _goml_Tag__string{})
    var t2 _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
        _0: 1,
        _1: true,
    }
    both_T_i32_bool(t2, _goml_Tag__tuple_i32_and_bool{})
    var t3 _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
        _0: 1,
        _1: false,
    }
    both_T_i32_bool(t3, _goml_Tag__tuple_i32_and_bool{})
    var t4 _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
        _0: 2,
        _1: true,
    }
    both_T_i32_bool(t4, _goml_Tag__tuple_i32_and_bool{})
    var t5 _goml_Point = _goml_Point{
        x: 0,
        y: 77,
    }
    both__T_Point(t5, _goml_Tag__Point{})
    var t6 _goml_Point = _goml_Point{
        x: 5,
        y: 3,
    }
    both__T_Point(t6, _goml_Tag__Point{})
    var t7 _goml_Point = _goml_Point{
        x: 4,
        y: 3,
    }
    both__T_Point(t7, _goml_Tag__Point{})
    both__T_Color(_goml_Color{
        _tag: 0,
    }, _goml_Tag__Color{})
    var t8 _goml_Color = _goml_Color{
        _p0: 3,
        _tag: 2,
    }
    both__T_Color(t8, _goml_Tag__Color{})
    var t9 _goml_Color = _goml_Color{
        _p0: 4,
        _tag: 2,
    }
    both__T_Color(t9, _goml_Tag__Color{})
    var t52 int32 = a__T_Color(_goml_Color{
        _tag: 1,
    }, _goml_Tag__Color{})
    var t53 string = _goml_ToString_i32_to_string(t52)
    var t55 string = t53 + " "
    var t56 int32 = b__T_Color(_goml_Color{
        _tag: 1,
    }, _goml_Tag__Color{})
    var t57 string = _goml_ToString_i32_to_string(t56)
    var t58 string = t55 + t57
    println__T_string(t58)
    var t10 _goml_Option__i32 = _goml_Option__i32(uint64(int64(42) + 2147483648) + 1)
    var t11 _goml_Tag__Option__i32 = _goml_Tag__Option__i32{}
    var t44 int32 = a_T_Option_i32(t10, t11)
    var t45 string = _goml_ToString_i32_to_string(t44)
    var t47 string = t45 + " "
    var t48 int32 = b_T_Option_i32(t10, t11)
    var t49 string = _goml_ToString_i32_to_string(t48)
    var t50 string = t47 + t49
    println__T_string(t50)
    var t12 _goml_Option__i32 = _goml_Option__i32(uint64(int64(4) + 2147483648) + 1)
    var t13 _goml_Tag__Option__i32 = _goml_Tag__Option__i32{}
    var t36 int32 = a_T_Option_i32(t12, t13)
    var t37 string = _goml_ToString_i32_to_string(t36)
    var t39 string = t37 + " "
    var t40 int32 = b_T_Option_i32(t12, t13)
    var t41 string = _goml_ToString_i32_to_string(t40)
    var t42 string = t39 + t41
    println__T_string(t42)
    var t14 _goml_Option__bool = _goml_enum_pack_Option__bool(true)
    var t15 _goml_Tag__Option__bool = _goml_Tag__Option__bool{}
    var t28 int32 = a_T_Option_bool(t14, t15)
    var t29 string = _goml_ToString_i32_to_string(t28)
    var t31 string = t29 + " "
    var t32 int32 = b_T_Option_bool(t14, t15)
    var t33 string = _goml_ToString_i32_to_string(t32)
    var t34 string = t31 + t33
    println__T_string(t34)
    var t16 _goml_Option__i32 = _goml_Option__i32(uint64(int64(42) + 2147483648) + 1)
    var t17 _goml_Option__Option__i32 = _goml_Option__Option__i32{
        _p0: t16,
        _tag: 1,
    }
    var t19 _goml_Tag__Option__Option__i32 = _goml_Tag__Option__Option__i32{}
    var t20 int32 = a_T_Option_Option_i32(t17, t19)
    var t21 string = _goml_ToString_i32_to_string(t20)
    var t23 string = t21 + " "
    var t24 int32 = b_T_Option_Option_i32(t17, t19)
    var t25 string = _goml_ToString_i32_to_string(t24)
    var t26 string = t23 + t25
    println__T_string(t26)
    return struct{}{}
}

func both__T_i32(value int32, tag _goml_Tag__i32) struct{} {
    var t0 int32
    Shared_inline_cont0:
    for {
        if value == 42 {
            t0 = 1
            break Shared_inline_cont0
        }
        if value >= 1 && value <= 5 {
            t0 = 2
            break Shared_inline_cont0
        } else {
            t0 = 3
            break Shared_inline_cont0
        }
    }
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    switch value {
    case 42:
        t4 = 1
    case 1, 2, 3, 4, 5:
        t4 = 2
    default:
        t4 = 3
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both__T_bool(value bool, tag _goml_Tag__bool) struct{} {
    var t0 int32 = a__T_bool(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    if value {
        t4 = 4
    } else {
        t4 = 5
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both__T_u8(value uint8, tag _goml_Tag__u8) struct{} {
    var t0 int32 = a__T_u8(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    if value >= 97 && value <= 122 {
        t4 = 6
    } else {
        if value == 7 || value == 9 {
            t4 = 7
        } else {
            t4 = 8
        }
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both__T_char(value rune, tag _goml_Tag__char) struct{} {
    var t0 int32 = a__T_char(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    if value == 120 {
        t4 = 9
    } else {
        if value >= 97 && value <= 102 {
            t4 = 10
        } else {
            t4 = 11
        }
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both__T_string(value string, tag _goml_Tag__string) struct{} {
    var t0 int32 = a__T_string(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    if value == "hi" {
        t4 = 12
    } else {
        t4 = 13
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both_T_i32_bool(value _goml_Tuple2_int32_bool, tag _goml_Tag__tuple_i32_and_bool) struct{} {
    var t0 int32 = a_T_i32_bool(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    var t10 int32 = value._0
    if value._1 {
        if t10 == 1 {
            t4 = 14
        } else {
            t4 = 15
        }
    } else {
        t4 = t10 + 100
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both__T_Point(value _goml_Point, tag _goml_Tag__Point) struct{} {
    var t0 int32 = a__T_Point(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    var t10 int32 = value.x
    var t11 int32 = value.y
    if t10 == 0 {
        t4 = t11
    } else {
        if t11 == 3 {
            if t10 > 4 {
                t4 = t10
            } else {
                t4 = 16
            }
        } else {
            t4 = 16
        }
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
    return struct{}{}
}

func both__T_Color(value _goml_Color, tag _goml_Tag__Color) struct{} {
    var t0 int32 = a__T_Color(value, tag)
    var t1 string = __goml_builtin_int32_to_string(t0)
    var t3 string = t1 + " "
    var t4 int32
    switch value._tag {
    case 0:
        t4 = 17
    case 2:
        var t10 int32 = value._p0
        if t10 == 3 {
            t4 = 17
        } else {
            t4 = t10 + 200
        }
    default:
        t4 = 18
    }
    var t5 string = __goml_builtin_int32_to_string(t4)
    var t6 string = t3 + t5
    var t7 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t7)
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

func a__T_bool(value bool, tag _goml_Tag__bool) int32 {
    if value {
        return 4
    }
    if !value {
        return 5
    }
    panic("non-exhaustive match")
}

func a__T_u8(value uint8, tag _goml_Tag__u8) int32 {
    if value >= 97 && value <= 122 {
        return 6
    }
    if value == 7 || value == 9 {
        return 7
    } else {
        return 8
    }
}

func a__T_char(value rune, tag _goml_Tag__char) int32 {
    if value == 120 {
        return 9
    }
    if value >= 97 && value <= 102 {
        return 10
    } else {
        return 11
    }
}

func a__T_string(value string, tag _goml_Tag__string) int32 {
    if value == "hi" {
        return 12
    } else {
        return 13
    }
}

func a_T_i32_bool(value _goml_Tuple2_int32_bool, tag _goml_Tag__tuple_i32_and_bool) int32 {
    var t3 int32 = value._0
    if value._1 {
        if t3 == 1 {
            return 14
        }
    }
    var t0 int32 = value._0
    if value._1 {
        return 15
    } else {
        return t0 + 100
    }
}

func a__T_Point(value _goml_Point, tag _goml_Tag__Point) int32 {
    var t3 int32 = value.x
    var t4 int32 = value.y
    if t3 == 0 {
        return t4
    }
    var t0 int32 = value.x
    var t1 int32 = value.y
    if t1 != 3 {
        return 16
    }
    if t0 > 4 {
        return t0
    } else {
        return 16
    }
}

func a__T_Color(value _goml_Color, tag _goml_Tag__Color) int32 {
    switch value._tag {
    case 0:
        return 17
    case 2:
        var t2 int32 = value._p0
        if t2 == 3 {
            return 17
        }
    default:
    }
    if value._tag == 2 {
        var t0 int32 = value._p0
        return t0 + 200
    } else {
        return 18
    }
}

func b__T_Color(value _goml_Color, tag _goml_Tag__Color) int32 {
    switch value._tag {
    case 0:
        return 17
    case 2:
        var t0 int32 = value._p0
        if t0 == 3 {
            return 17
        } else {
            return t0 + 200
        }
    default:
        return 18
    }
}

func a_T_Option_i32(value _goml_Option__i32, tag _goml_Tag__Option__i32) int32 {
    if value != _goml_Option__i32(0) {
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        if t0 == 42 {
            return 23
        }
    }
    if value != _goml_Option__i32(0) {
        return 1000
    } else {
        return 24
    }
}

func b_T_Option_i32(value _goml_Option__i32, tag _goml_Tag__Option__i32) int32 {
    if value != _goml_Option__i32(0) {
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        if t0 == 42 {
            return 23
        }
    }
    if value != _goml_Option__i32(0) {
        return 1000
    } else {
        return 24
    }
}

func a_T_Option_bool(value _goml_Option__bool, tag _goml_Tag__Option__bool) int32 {
    if value != _goml_Option__bool(0) {
        return 1000
    } else {
        return 24
    }
}

func b_T_Option_bool(value _goml_Option__bool, tag _goml_Tag__Option__bool) int32 {
    if value != _goml_Option__bool(0) {
        return 1000
    } else {
        return 24
    }
}

func a_T_Option_Option_i32(value _goml_Option__Option__i32, tag _goml_Tag__Option__Option__i32) int32 {
    if value._tag == 1 {
        return 1000
    } else {
        return 24
    }
}

func b_T_Option_Option_i32(value _goml_Option__Option__i32, tag _goml_Tag__Option__Option__i32) int32 {
    switch value._tag {
    case 0:
        return 24
    case 1:
        return 1000
    default:
        panic("non-exhaustive match")
    }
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
