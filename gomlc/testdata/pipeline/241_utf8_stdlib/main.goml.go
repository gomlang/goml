package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    return _goml_Tuple2_bool_string{
        _0: true,
        _1: string(bytes.items),
    }
}

func _goml_runtime_core_char_from_uint32(value uint32) _goml_Tuple2_bool_char {
    return _goml_Tuple2_bool_char{
        _0: true,
        _1: rune(value),
    }
}

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint8 struct {
    items []uint8
}

func vec_new__uint8() *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: nil,
    }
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

type _goml_Tuple2_char_int struct {
    _0 rune
    _1 int
}

type _goml_Tuple3_bool_char_int struct {
    _0 bool
    _1 rune
    _2 int
}

type _goml_Tuple2_bool_char struct {
    _0 bool
    _1 rune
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

type _goml_Option__tuple_char_and_isize struct {
    _p0 _goml_Tuple2_char_int
    _tag uint8
}

type _goml_Option__char uint64

func check_utf8(bytes *_goml_vec_uint8, expected bool) struct{} {
    var expected_length int
    var t14 int = vec_len__uint8(bytes)
    expected_length = t14
    var t0 _goml_Tuple2_bool_string = string_from_utf8(bytes)
    var t1 bool = t0._0
    var t2 string = t0._1
    var t3 bool = t1 == expected
    var t12 string = _goml_ToString_bool_to_string(t3)
    _goml_runtime_core_string_println(t12)
    if t1 {
        var t4 int
        var t8 int = _goml_runtime_core_string_len(t2)
        t4 = t8
        var t5 bool = t4 == expected_length
        var t6 string = _goml_ToString_bool_to_string(t5)
        _goml_runtime_core_string_println(t6)
        return struct{}{}
    } else {
        var t9 bool = t2 == ""
        var t10 string = _goml_ToString_bool_to_string(t9)
        _goml_runtime_core_string_println(t10)
        return struct{}{}
    }
}

func check_scalar(bytes *_goml_vec_uint8, expected uint32, expected_width int) struct{} {
    var t0 _goml_Tuple2_bool_string = string_from_utf8(bytes)
    var t1 bool = t0._0
    var t2 string = t0._1
    var t22 string = _goml_ToString_bool_to_string(t1)
    _goml_runtime_core_string_println(t22)
    var t7 _goml_Tuple2_char_int
    var index int = 0
    var t17 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t2, index)
    var t18 bool = t17._0
    var t19 rune = t17._1
    var t20 int = t17._2
    Shared_commute_arm0:
    for {
        Shared_commute_arm1:
        for {
            if t18 {
                var t21 _goml_Tuple2_char_int = _goml_Tuple2_char_int{
                    _0: t19,
                    _1: t20,
                }
                t7 = t21
                break Shared_commute_arm1
            } else {
                break Shared_commute_arm0
            }
        }
        var t8 rune = t7._0
        var t9 int = t7._1
        var t10 uint32 = uint32(rune(t8))
        var t11 bool = t10 == expected
        var t15 string = _goml_ToString_bool_to_string(t11)
        _goml_runtime_core_string_println(t15)
        var t12 bool = t9 == expected_width
        var t13 string = _goml_ToString_bool_to_string(t12)
        _goml_runtime_core_string_println(t13)
        return struct{}{}
    }
    var value_1 bool = false
    var t5 string = _goml_ToString_bool_to_string(value_1)
    _goml_runtime_core_string_println(t5)
    var value bool = false
    var t3 string = _goml_ToString_bool_to_string(value)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func main0() struct{} {
    var t0 *_goml_vec_uint8 = _goml_Vec_u8_new()
    check_utf8(t0, true)
    var t1 [1]uint8 = [1]uint8{0}
    var t2 *_goml_vec_uint8 = func(values [1]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [1]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t1)
    check_utf8(t2, true)
    var t3 [1]uint8 = [1]uint8{127}
    var t4 *_goml_vec_uint8 = func(values [1]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [1]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t3)
    check_utf8(t4, true)
    var t5 [2]uint8 = [2]uint8{194, 128}
    var t6 *_goml_vec_uint8 = func(values [2]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [2]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t5)
    check_scalar(t6, 128, 2)
    var t7 [2]uint8 = [2]uint8{223, 191}
    var t8 *_goml_vec_uint8 = func(values [2]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [2]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t7)
    check_scalar(t8, 2047, 2)
    var t9 [3]uint8 = [3]uint8{224, 160, 128}
    var t10 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t9)
    check_scalar(t10, 2048, 3)
    var t11 [3]uint8 = [3]uint8{237, 159, 191}
    var t12 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t11)
    check_scalar(t12, 55295, 3)
    var t13 [3]uint8 = [3]uint8{238, 128, 128}
    var t14 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t13)
    check_scalar(t14, 57344, 3)
    var t15 [3]uint8 = [3]uint8{239, 191, 189}
    var t16 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t15)
    check_scalar(t16, 65533, 3)
    var t17 [3]uint8 = [3]uint8{239, 191, 191}
    var t18 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t17)
    check_scalar(t18, 65535, 3)
    var t19 [4]uint8 = [4]uint8{240, 144, 128, 128}
    var t20 *_goml_vec_uint8 = func(values [4]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [4]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t19)
    check_scalar(t20, 65536, 4)
    var t21 [4]uint8 = [4]uint8{244, 143, 191, 191}
    var t22 *_goml_vec_uint8 = func(values [4]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [4]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t21)
    check_scalar(t22, 1114111, 4)
    var t23 [1]uint8 = [1]uint8{128}
    var t24 *_goml_vec_uint8 = func(values [1]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [1]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t23)
    check_utf8(t24, false)
    var t25 [1]uint8 = [1]uint8{191}
    var t26 *_goml_vec_uint8 = func(values [1]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [1]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t25)
    check_utf8(t26, false)
    var t27 [2]uint8 = [2]uint8{192, 128}
    var t28 *_goml_vec_uint8 = func(values [2]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [2]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t27)
    check_utf8(t28, false)
    var t29 [2]uint8 = [2]uint8{193, 191}
    var t30 *_goml_vec_uint8 = func(values [2]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [2]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t29)
    check_utf8(t30, false)
    var t31 [1]uint8 = [1]uint8{194}
    var t32 *_goml_vec_uint8 = func(values [1]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [1]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t31)
    check_utf8(t32, false)
    var t33 [2]uint8 = [2]uint8{194, 127}
    var t34 *_goml_vec_uint8 = func(values [2]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [2]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t33)
    check_utf8(t34, false)
    var t35 [3]uint8 = [3]uint8{224, 159, 191}
    var t36 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t35)
    check_utf8(t36, false)
    var t37 [2]uint8 = [2]uint8{225, 128}
    var t38 *_goml_vec_uint8 = func(values [2]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [2]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t37)
    check_utf8(t38, false)
    var t39 [3]uint8 = [3]uint8{225, 128, 127}
    var t40 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t39)
    check_utf8(t40, false)
    var t41 [3]uint8 = [3]uint8{237, 160, 128}
    var t42 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t41)
    check_utf8(t42, false)
    var t43 [4]uint8 = [4]uint8{240, 143, 191, 191}
    var t44 *_goml_vec_uint8 = func(values [4]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [4]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t43)
    check_utf8(t44, false)
    var t45 [3]uint8 = [3]uint8{240, 144, 128}
    var t46 *_goml_vec_uint8 = func(values [3]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [3]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t45)
    var expected_2 bool = false
    var expected_length_2 int = _goml_Vec_u8_len(t46)
    var t71 _goml_Tuple2_bool_string = string_from_utf8(t46)
    var t72 bool = t71._0
    var t73 string = t71._1
    var t74 bool = t72 == expected_2
    println__T_bool(t74)
    if t72 {
        var t76 int = string_byte_len(t73)
        var t77 bool = t76 == expected_length_2
        println__T_bool(t77)
    } else {
        var t79 bool = t73 == ""
        println__T_bool(t79)
    }
    var t47 [4]uint8 = [4]uint8{244, 144, 128, 128}
    var t48 *_goml_vec_uint8 = func(values [4]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [4]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t47)
    var expected_1 bool = false
    var expected_length_1 int = _goml_Vec_u8_len(t48)
    var t61 _goml_Tuple2_bool_string = string_from_utf8(t48)
    var t62 bool = t61._0
    var t63 string = t61._1
    var t64 bool = t62 == expected_1
    println__T_bool(t64)
    if t62 {
        var t66 int = string_byte_len(t63)
        var t67 bool = t66 == expected_length_1
        println__T_bool(t67)
    } else {
        var t69 bool = t63 == ""
        println__T_bool(t69)
    }
    var t49 [4]uint8 = [4]uint8{245, 128, 128, 128}
    var t50 *_goml_vec_uint8 = func(values [4]uint8) *_goml_vec_uint8 {
        var storage struct {
            vector _goml_vec_uint8
            values [4]uint8
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t49)
    var expected bool = false
    var expected_length int = _goml_Vec_u8_len(t50)
    var t51 _goml_Tuple2_bool_string = string_from_utf8(t50)
    var t52 bool = t51._0
    var t53 string = t51._1
    var t54 bool = t52 == expected
    println__T_bool(t54)
    if t52 {
        var t56 int = string_byte_len(t53)
        var t57 bool = t56 == expected_length
        println__T_bool(t57)
        return struct{}{}
    } else {
        var t59 bool = t53 == ""
        println__T_bool(t59)
        return struct{}{}
    }
}

func _goml_Vec_u8_len(self *_goml_vec_uint8) int {
    var t0 int = vec_len__uint8(self)
    return t0
}

func string_from_utf8(bytes *_goml_vec_uint8) _goml_Tuple2_bool_string {
    var t0 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    var t1 string = t0._1
    var index int = 0
    Loop_loop0:
    for {
        var t3 int
        var t11 int = _goml_runtime_core_string_len(t1)
        t3 = t11
        var t4 bool = index < t3
        if t4 {
            var t5 _goml_Tuple3_bool_char_int = string_decode_utf8_at(t1, index)
            var t6 bool = t5._0
            var t7 int = t5._2
            if t6 {
                var compound_old int = index
                var t8 int = compound_old + t7
                index = t8
                continue
            } else {
                var t10 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
                    _0: false,
                    _1: "",
                }
                return t10
            }
        } else {
            break Loop_loop0
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_Tuple2_bool_string{
        _0: true,
        _1: t1,
    }
    return t2
}

func println__T_bool(value bool) struct{} {
    var t0 string
    var t2 string = _goml_runtime_core_bool_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_byte_len(self string) int {
    var t0 int = _goml_runtime_core_string_len(self)
    return t0
}

func _goml_Vec_u8_new() *_goml_vec_uint8 {
    var t0 *_goml_vec_uint8 = vec_new__uint8()
    return t0
}

func string_decode_utf8_at(value string, index int) _goml_Tuple3_bool_char_int {
    var length int = string_byte_len(value)
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t94 bool = index >= length
        t1 = t94
    }
    if t1 {
        var t93 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
            _0: false,
            _1: 0,
            _2: 0,
        }
        return t93
    } else {}
    var t2 uint8 = string_byte_get(value, index)
    var first uint32 = uint32(uint8(t2))
    var t3 bool = first < 128
    if t3 {
        var width int = 1
        var t4 _goml_Option__char = __goml_builtin_char_from_uint32(first)
        switch t4 != _goml_Option__char(0) {
        case false:
            var t5 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
            return t5
        case true:
            var t6 rune = rune(uint64(t4) - 1)
            var t7 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                _0: true,
                _1: t6,
                _2: width,
            }
            return t7
        default:
            panic("non-exhaustive match")
        }
    } else {
        var t8 bool = first < 194
        if t8 {
            var t9 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                _0: false,
                _1: 0,
                _2: 0,
            }
            return t9
        } else {
            var t10 bool = first < 224
            if t10 {
                var t11 int = length - index
                var t12 bool = t11 < 2
                if t12 {
                    var t28 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                    return t28
                } else {}
                var t13 int = index + 1
                var t14 uint8
                var t27 uint8 = _goml_runtime_core_string_byte_get(value, t13)
                t14 = t27
                var second uint32 = uint32(uint8(t14))
                var t15 bool
                var t25 bool = second < 128
                if t25 {
                    t15 = true
                } else {
                    var t26 bool = second > 191
                    t15 = t26
                }
                if t15 {
                    var t16 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                        _0: false,
                        _1: 0,
                        _2: 0,
                    }
                    return t16
                } else {
                    var t17 uint32 = first & 31
                    var t18 uint32 = t17 << 6
                    var t19 uint32 = second & 63
                    var t20 uint32 = t18 | t19
                    var width_1 int = 2
                    var t21 _goml_Option__char = __goml_builtin_char_from_uint32(t20)
                    switch t21 != _goml_Option__char(0) {
                    case false:
                        var t22 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                        return t22
                    case true:
                        var t23 rune = rune(uint64(t21) - 1)
                        var t24 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: true,
                            _1: t23,
                            _2: width_1,
                        }
                        return t24
                    default:
                        panic("non-exhaustive match")
                    }
                }
            } else {
                var t29 bool = first < 240
                if t29 {
                    var t30 int = length - index
                    var t31 bool = t30 < 3
                    if t31 {
                        var t58 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: false,
                            _1: 0,
                            _2: 0,
                        }
                        return t58
                    } else {}
                    var t32 int = index + 1
                    var t33 uint8 = string_byte_get(value, t32)
                    var second_1 uint32 = uint32(uint8(t33))
                    var t34 int = index + 2
                    var t35 uint8 = string_byte_get(value, t34)
                    var third uint32 = uint32(uint8(t35))
                    var t36 bool = utf8_invalid_continuation(second_1)
                    var t37 bool
                    if t36 {
                        t37 = true
                    } else {
                        var t56 bool = third < 128
                        if t56 {
                            t37 = true
                        } else {
                            var t57 bool = third > 191
                            t37 = t57
                        }
                    }
                    var t38 bool
                    if t37 {
                        t38 = true
                    } else {
                        var t54 bool = first == 224
                        if t54 {
                            var t55 bool = second_1 < 160
                            t38 = t55
                        } else {
                            t38 = false
                        }
                    }
                    var t39 bool
                    if t38 {
                        t39 = true
                    } else {
                        var t52 bool = first == 237
                        if t52 {
                            var t53 bool = second_1 >= 160
                            t39 = t53
                        } else {
                            t39 = false
                        }
                    }
                    if t39 {
                        var t40 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                            _0: false,
                            _1: 0,
                            _2: 0,
                        }
                        return t40
                    } else {
                        var t41 uint32 = first & 15
                        var t42 uint32 = t41 << 12
                        var t43 uint32 = second_1 & 63
                        var t44 uint32 = t43 << 6
                        var t45 uint32 = t42 | t44
                        var t46 uint32 = third & 63
                        var t47 uint32 = t45 | t46
                        var width_2 int = 3
                        var t48 _goml_Option__char = __goml_builtin_char_from_uint32(t47)
                        switch t48 != _goml_Option__char(0) {
                        case false:
                            var t49 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t49
                        case true:
                            var t50 rune = rune(uint64(t48) - 1)
                            var t51 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
                                _0: true,
                                _1: t50,
                                _2: width_2,
                            }
                            return t51
                        default:
                            panic("non-exhaustive match")
                        }
                    }
                } else {
                    var t59 bool = first < 245
                    if t59 {
                        var t60 int = length - index
                        var t61 bool = t60 < 4
                        if t61 {
                            var t91 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t91
                        } else {}
                        var t62 int = index + 1
                        var t63 uint8 = string_byte_get(value, t62)
                        var second_2 uint32 = uint32(uint8(t63))
                        var t64 int = index + 2
                        var t65 uint8 = string_byte_get(value, t64)
                        var third_1 uint32 = uint32(uint8(t65))
                        var t66 int = index + 3
                        var t67 uint8 = string_byte_get(value, t66)
                        var fourth uint32 = uint32(uint8(t67))
                        var t68 bool = utf8_invalid_continuation(second_2)
                        var t69 bool
                        if t68 {
                            t69 = true
                        } else {
                            var t90 bool = utf8_invalid_continuation(third_1)
                            t69 = t90
                        }
                        var t70 bool
                        if t69 {
                            t70 = true
                        } else {
                            var t89 bool = utf8_invalid_continuation(fourth)
                            t70 = t89
                        }
                        var t71 bool
                        if t70 {
                            t71 = true
                        } else {
                            var t87 bool = first == 240
                            if t87 {
                                var t88 bool = second_2 < 144
                                t71 = t88
                            } else {
                                t71 = false
                            }
                        }
                        var t72 bool
                        if t71 {
                            t72 = true
                        } else {
                            var t85 bool = first == 244
                            if t85 {
                                var t86 bool = second_2 > 143
                                t72 = t86
                            } else {
                                t72 = false
                            }
                        }
                        if t72 {
                            var t73 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                            return t73
                        } else {
                            var t74 uint32 = first & 7
                            var t75 uint32 = t74 << 18
                            var t76 uint32 = second_2 & 63
                            var t77 uint32 = t76 << 12
                            var t78 uint32 = t75 | t77
                            var t79 uint32 = third_1 & 63
                            var t80 uint32 = t79 << 6
                            var t81 uint32 = t78 | t80
                            var t82 uint32 = fourth & 63
                            var t83 uint32 = t81 | t82
                            var t84 _goml_Tuple3_bool_char_int = utf8_valid_decode(t83, 4)
                            return t84
                        }
                    } else {
                        var t92 _goml_Tuple3_bool_char_int = utf8_invalid_decode()
                        return t92
                    }
                }
            }
        }
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func utf8_invalid_decode() _goml_Tuple3_bool_char_int {
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func string_byte_get(self string, index int) uint8 {
    var t0 uint8 = _goml_runtime_core_string_byte_get(self, index)
    return t0
}

func utf8_valid_decode(value uint32, width int) _goml_Tuple3_bool_char_int {
    var t1 rune
    var t3 bool = utf8_valid_scalar(value)
    Shared_commute_arm0:
    for {
        Shared_commute_arm1:
        for {
            if t3 {
                var t4 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
                var t5 rune = t4._1
                t1 = t5
                break Shared_commute_arm1
            } else {
                break Shared_commute_arm0
            }
        }
        var t2 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
            _0: true,
            _1: t1,
            _2: width,
        }
        return t2
    }
    var t0 _goml_Tuple3_bool_char_int = _goml_Tuple3_bool_char_int{
        _0: false,
        _1: 0,
        _2: 0,
    }
    return t0
}

func utf8_invalid_continuation(value uint32) bool {
    var t0 bool = value < 128
    if t0 {
        return true
    } else {
        var t1 bool = value > 191
        return t1
    }
}

func __goml_builtin_char_from_uint32(value uint32) _goml_Option__char {
    var t0 bool
    var t4 bool = value <= 1114111
    if t4 {
        var t5 bool = value >= 55296
        var t6 bool
        if t5 {
            var t8 bool = value <= 57343
            t6 = t8
        } else {
            t6 = false
        }
        var t7 bool = !t6
        t0 = t7
    } else {
        t0 = false
    }
    if t0 {
        var t1 _goml_Tuple2_bool_char = _goml_runtime_core_char_from_uint32(value)
        var t2 rune = t1._1
        var t3 _goml_Option__char = _goml_Option__char(uint64(uint32(t2)) + 1)
        return t3
    } else {
        return _goml_Option__char(0)
    }
}

func utf8_valid_scalar(value uint32) bool {
    var t0 bool = value <= 1114111
    if t0 {
        var t1 bool = value >= 55296
        var t2 bool
        if t1 {
            var t4 bool = value <= 57343
            t2 = t4
        } else {
            t2 = false
        }
        var t3 bool = !t2
        return t3
    } else {
        return false
    }
}

func main() {
    main0()
}
