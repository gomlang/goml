package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_len(s string) int {
    return int(len(s))
}

func _goml_runtime_core_string_byte_get(s string, i int) uint8 {
    return s[i]
}

func _goml_runtime_core_string_byte_slice(s string, start int, end int) string {
    return s[start:end]
}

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

type _goml_vec_string struct {
    items []string
}

func vec_new__string() *_goml_vec_string {
    return &_goml_vec_string{
        items: nil,
    }
}

func vec_push__string(vec *_goml_vec_string, elem string) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
    return int(len(vec.items))
}

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
}

func vec_get__int32(vec *_goml_vec_int32, index int) int32 {
    return vec.items[index]
}

func vec_len__int32(vec *_goml_vec_int32) int {
    return int(len(vec.items))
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

type _goml_Tuple3_int32_11Option__i32_Vec_int32 struct {
    _0 int32
    _1 _goml_Option__i32
    _2 *_goml_vec_int32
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

type _goml_Op struct {
    _p0 int32
    _tag uint8
}

type _goml_Option__i32 uint64

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func vec_from_array__2_int32(values [2]int32) *_goml_vec_int32 {
    var storage struct {
        vector _goml_vec_int32
        values [2]int32
    }
    storage.values = values
    storage.vector.items = storage.values[0:len(storage.values)]
    return &storage.vector
}

func prec(a _goml_Op, b _goml_Op) int32 {
    var p int32
    Shared_j0:
    for {
        switch b._tag {
        case 0, 1:
            switch a._tag {
            case 2, 3:
                var value_2 string = "high"
                var t16 string = _goml_ToString_string_to_string(value_2)
                _goml_runtime_core_string_println(t16)
                var t12 int32
                var x_1 int32 = 2
                println__T_string("work")
                t12 = x_1 * 7
                return t12 + 3
            case 4:
                p = a._p0
            default:
                break Shared_j0
            }
        case 2, 3:
            switch a._tag {
            case 0, 1:
                var value_3 string = "low"
                var t23 string = _goml_ToString_string_to_string(value_3)
                _goml_runtime_core_string_println(t23)
                var t19 int32
                var x_2 int32 = 1
                println__T_string("work")
                t19 = x_2 * 7
                return t19 + 2
            case 4:
                p = a._p0
            default:
                break Shared_j0
            }
        case 4:
            var t26 int32 = b._p0
            if a._tag == 4 {
                p = a._p0
            } else {
                p = t26
            }
        default:
            panic("non-exhaustive match")
        }
        var value_1 string = "neg"
        var t10 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t10)
        var t6 int32
        println__T_string("work")
        t6 = p * 7
        return t6 + p
    }
    var value string = "same"
    var t4 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t4)
    var t0 int32
    var x int32 = 4
    println__T_string("work")
    t0 = x * 7
    return t0 + 5
}

func guarded(a _goml_Op, k int32) int32 {
    Shared_j0:
    for {
        Shared_j1:
        for {
            switch a._tag {
            case 0, 1:
                var t8 int32
                println__T_string("work")
                t8 = k * 7
                if t8 > 3 {
                    break Shared_j1
                } else {
                    break Shared_j0
                }
            case 4:
                var t12 int32 = a._p0
                Shared_j2:
                for {
                    if t12 != 1 {
                        break Shared_j2
                    }
                    var t18 int32
                    println__T_string("work")
                    t18 = k * 7
                    if t18 > 3 {
                        break Shared_j1
                    } else {
                        break Shared_j2
                    }
                }
                if t12 > k {
                    var value_2 string = "two"
                    var t16 string = _goml_ToString_string_to_string(value_2)
                    _goml_runtime_core_string_println(t16)
                    println__T_string("work")
                    return t12 * 7
                } else {
                    break Shared_j0
                }
            default:
                break Shared_j0
            }
        }
        var value_1 string = "one"
        var t6 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t6)
        println__T_string("work")
        return k * 7
    }
    var value string = "three"
    var t2 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t2)
    var x int32 = 9
    println__T_string("work")
    return x * 7
}

func lex(c rune) int32 {
    if c >= 97 && c <= 122 || c >= 65 && c <= 90 || c == 95 {
        var value string = "ident"
        var t9 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t9)
        return 1
    }
    if c >= 48 && c <= 57 {
        var value_1 string = "digit"
        var t14 string = _goml_ToString_string_to_string(value_1)
        _goml_runtime_core_string_println(t14)
        return 2
    }
    switch c {
    case 43, 45, 42, 47:
        var value_2 string = "op"
        var t16 string = _goml_ToString_string_to_string(value_2)
        _goml_runtime_core_string_println(t16)
        return 3
    case 32, 10, 9:
        return 4
    default:
        return 0
    }
}

func _goml_user_byte(b uint8) int32 {
    if b <= 127 {
        return 1
    }
    if b <= 191 {
        return 2
    } else {
        return 3
    }
}

func stmt(a _goml_Op, b _goml_Op) int32 {
    var n int32 = 0
    var p int32
    Shared_k0:
    for {
        switch a._tag {
        case 0:
            if b._tag == 4 {
                p = b._p0
            } else {
                n = 5
                var value_1 string = "miss"
                var t7 string = _goml_ToString_string_to_string(value_1)
                _goml_runtime_core_string_println(t7)
                break Shared_k0
            }
        case 1:
            n = 5
            var value_2 string = "miss"
            var t9 string = _goml_ToString_string_to_string(value_2)
            _goml_runtime_core_string_println(t9)
            break Shared_k0
        case 4:
            var t11 int32 = a._p0
            if b._tag == 1 {
                p = t11
            } else {
                break Shared_k0
            }
        default:
            break Shared_k0
        }
        n = n + p
        var value string = "hit"
        var t4 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t4)
        n = n * 2
        break Shared_k0
    }
    return n + 1
}

func segments(parts *_goml_vec_string, limit int) string {
    var length int = vec_len__string(parts)
    var p string
    Shared_j0:
    for {
        switch length {
        case 2:
            var t1 string = vec_get__string(parts, 0)
            switch t1 {
            case "get":
                var key string = vec_get__string(parts, 1)
                var t2 int = _goml_runtime_core_string_len(key)
                if t2 > limit {
                    return "long " + key
                } else {
                    var key_1 string = vec_get__string(parts, 1)
                    return "get " + key_1
                }
            case "fetch":
                var key_1 string = vec_get__string(parts, 1)
                return "get " + key_1
            case "set":
                var t8 bool
                var prefix string = "x"
                var t9 int = string_byte_len(prefix)
                var t10 int = string_byte_len(t1)
                var t11 bool = t9 <= t10
                var t12 bool
                if t11 {
                    var t16 int = string_byte_len(prefix)
                    t12 = string_is_char_boundary(t1, t16)
                } else {
                    t12 = false
                }
                if t12 {
                    var t13 int = string_byte_len(prefix)
                    var t14 string = string_byte_slice(t1, 0, t13)
                    t8 = t14 == prefix
                    if t8 {
                        p = t1
                        break Shared_j0
                    } else {
                        return "usage"
                    }
                } else {
                    t8 = false
                    if t8 {
                        p = t1
                        break Shared_j0
                    } else {
                        return "usage"
                    }
                }
            default:
                var t18 bool
                var prefix_1 string = "x"
                var t20 int = string_byte_len(prefix_1)
                var t21 int = string_byte_len(t1)
                var t22 bool = t20 <= t21
                var t23 bool
                if t22 {
                    var t27 int = string_byte_len(prefix_1)
                    t23 = string_is_char_boundary(t1, t27)
                } else {
                    t23 = false
                }
                if t23 {
                    var t24 int = string_byte_len(prefix_1)
                    var t25 string = string_byte_slice(t1, 0, t24)
                    t18 = t25 == prefix_1
                    if t18 {
                        p = t1
                        break Shared_j0
                    } else {
                        return "unknown " + t1
                    }
                } else {
                    t18 = false
                    if t18 {
                        p = t1
                        break Shared_j0
                    } else {
                        return "unknown " + t1
                    }
                }
            }
        case 3:
            var t29 string = vec_get__string(parts, 0)
            switch t29 {
            case "set":
                var value string = vec_get__string(parts, 2)
                var key_2 string = vec_get__string(parts, 1)
                return key_2 + "=" + value
            case "get", "fetch":
                var t32 bool
                var prefix_2 string = "x"
                var t33 int = string_byte_len(prefix_2)
                var t34 int = string_byte_len(t29)
                var t35 bool = t33 <= t34
                var t36 bool
                if t35 {
                    var t40 int = string_byte_len(prefix_2)
                    t36 = string_is_char_boundary(t29, t40)
                } else {
                    t36 = false
                }
                if t36 {
                    var t37 int = string_byte_len(prefix_2)
                    var t38 string = string_byte_slice(t29, 0, t37)
                    t32 = t38 == prefix_2
                    if t32 {
                        p = t29
                        break Shared_j0
                    } else {
                        return "usage"
                    }
                } else {
                    t32 = false
                    if t32 {
                        p = t29
                        break Shared_j0
                    } else {
                        return "usage"
                    }
                }
            default:
                if string_starts_with(t29, "x") {
                    p = t29
                    break Shared_j0
                } else {
                    return "unknown " + t29
                }
            }
        case 0:
            return "empty"
        default:
            var command string = vec_get__string(parts, 0)
            if string_starts_with(command, "x") {
                p = command
                break Shared_j0
            }
            var t45 string = vec_get__string(parts, 0)
            switch t45 {
            case "get", "set", "fetch":
                return "usage"
            default:
                return "unknown " + t45
            }
        }
    }
    return "custom " + p
}

func mixed(value _goml_Tuple3_int32_11Option__i32_Vec_int32) int32 {
    var t0 int32 = value._0
    var t1 _goml_Option__i32 = value._1
    var t2 *_goml_vec_int32 = value._2
    var length int = vec_len__int32(t2)
    var p int32
    if length >= 1 {
        if t1 != _goml_Option__i32(0) {
            var t6 int32 = int32(int64(uint64(t1) - 1) - 2147483648)
            if t0 >= 0 && t0 <= 9 {
                var first int32 = vec_get__int32(t2, 0)
                var t10 int32
                println__T_string("work")
                t10 = t6 * 7
                return t10 + first
            }
            if t0 >= 100 && t0 <= 199 {
                if length == 2 {
                    var x int32 = vec_get__int32(t2, 0)
                    var t17 int32
                    println__T_string("work")
                    t17 = x * 7
                    return t17 + t6
                }
                p = t6
            } else {
                if t0 >= 0 && t0 <= 12 {
                    var t24 int = length - 1
                    return vec_get__int32(t2, t24)
                } else {
                    p = t6
                }
            }
        } else {
            if t0 >= 0 && t0 <= 12 {
                var t28 int = length - 1
                return vec_get__int32(t2, t28)
            } else {
                return -1
            }
        }
    } else {
        if t1 != _goml_Option__i32(0) {
            p = int32(int64(uint64(t1) - 1) - 2147483648)
        } else {
            if t0 >= 5 && t0 <= 12 {
                return 1
            } else {
                return -1
            }
        }
    }
    println__T_string("work")
    return p * 7
}

func ordered(value int32) int32 {
    if value >= 50 && value <= 60 || value >= 1 && value <= 3 {
        return 1
    }
    if value == 10 || value >= 55 && value <= 70 {
        return 2
    }
    if value >= 2 && value <= 52 {
        return 3
    } else {
        return 4
    }
}

func main0() struct{} {
    var t0 int32 = prec(_goml_Op{
        _tag: 0,
    }, _goml_Op{
        _tag: 2,
    })
    println__T_i32(t0)
    var t1 int32 = prec(_goml_Op{
        _tag: 3,
    }, _goml_Op{
        _tag: 1,
    })
    println__T_i32(t1)
    var t2 _goml_Op = _goml_Op{
        _p0: 2,
        _tag: 4,
    }
    var t3 int32 = prec(t2, _goml_Op{
        _tag: 0,
    })
    println__T_i32(t3)
    var t4 _goml_Op = _goml_Op{
        _p0: 3,
        _tag: 4,
    }
    var t5 int32 = prec(_goml_Op{
        _tag: 0,
    }, t4)
    println__T_i32(t5)
    var t6 int32 = prec(_goml_Op{
        _tag: 2,
    }, _goml_Op{
        _tag: 3,
    })
    println__T_i32(t6)
    var t7 int32 = guarded(_goml_Op{
        _tag: 1,
    }, 3)
    println__T_i32(t7)
    var t8 _goml_Op = _goml_Op{
        _p0: 9,
        _tag: 4,
    }
    var t9 int32 = guarded(t8, 0)
    println__T_i32(t9)
    var t10 _goml_Op = _goml_Op{
        _p0: 1,
        _tag: 4,
    }
    var t11 int32 = guarded(t10, 0)
    println__T_i32(t11)
    var t12 int32 = guarded(_goml_Op{
        _tag: 2,
    }, 1)
    println__T_i32(t12)
    var t13 int32 = lex(113)
    var t14 int32 = lex(55)
    var t15 int32 = t14 * 10
    var t16 int32 = t13 + t15
    var t17 int32 = lex(42)
    var t18 int32 = t17 * 100
    var t19 int32 = t16 + t18
    var t20 int32 = lex(32)
    var t21 int32 = t20 * 1000
    var t22 int32 = t19 + t21
    var t23 int32 = lex(63)
    var t24 int32 = t23 * 10000
    var t25 int32 = t22 + t24
    println__T_i32(t25)
    var t26 int32 = _goml_user_byte(5)
    var t27 int32 = _goml_user_byte(130)
    var t28 int32 = t27 * 10
    var t29 int32 = t26 + t28
    var t30 int32
    var b uint8 = 200
    if b <= 127 {
        t30 = 1
    } else {
        if b <= 191 {
            t30 = 2
        } else {
            t30 = 3
        }
    }
    var t31 int32 = t30 * 100
    var t32 int32 = t29 + t31
    var t101 string = _goml_ToString_i32_to_string(t32)
    _goml_runtime_core_string_println(t101)
    var t33 _goml_Op = _goml_Op{
        _p0: 4,
        _tag: 4,
    }
    var t34 int32 = stmt(_goml_Op{
        _tag: 0,
    }, t33)
    var t35 _goml_Op = _goml_Op{
        _p0: 3,
        _tag: 4,
    }
    var t36 int32 = stmt(t35, _goml_Op{
        _tag: 1,
    })
    var t37 int32 = t36 * 100
    var t38 int32 = t34 + t37
    var t39 int32 = stmt(_goml_Op{
        _tag: 1,
    }, _goml_Op{
        _tag: 2,
    })
    var t40 int32 = t39 * 10000
    var t41 int32 = t38 + t40
    var t42 int32 = stmt(_goml_Op{
        _tag: 2,
    }, _goml_Op{
        _tag: 2,
    })
    var t43 int32 = t41 + t42
    var t99 string = _goml_ToString_i32_to_string(t43)
    _goml_runtime_core_string_println(t99)
    var for_source [8]string = [8]string{"get|abc", "get|abcdef", "fetch|abcdef", "set|a|b", "xyz|1", "set|a", "get", "other"}
    var for_limit int = 8
    for for_index := 0; for_index < for_limit; for_index++ {
        var for_item_1 string = for_source[for_index]
        var t95 *_goml_vec_string = string_split(for_item_1, "|")
        var t96 string = segments(t95, 4)
        var t97 string = _goml_ToString_string_to_string(t96)
        _goml_runtime_core_string_println(t97)
    }
    var t44 *_goml_vec_string = vec_new__string()
    var t45 string = segments(t44, 4)
    var t90 string = _goml_ToString_string_to_string(t45)
    _goml_runtime_core_string_println(t90)
    var t46 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t47 [2]int32 = [2]int32{7, 8}
    var t48 *_goml_vec_int32 = vec_from_array__2_int32(t47)
    var t49 _goml_Tuple3_int32_11Option__i32_Vec_int32 = _goml_Tuple3_int32_11Option__i32_Vec_int32{
        _0: 3,
        _1: t46,
        _2: t48,
    }
    var t50 int32 = mixed(t49)
    var t88 string = _goml_ToString_i32_to_string(t50)
    _goml_runtime_core_string_println(t88)
    var t51 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t52 [2]int32 = [2]int32{7, 8}
    var t53 *_goml_vec_int32 = vec_from_array__2_int32(t52)
    var t54 _goml_Tuple3_int32_11Option__i32_Vec_int32 = _goml_Tuple3_int32_11Option__i32_Vec_int32{
        _0: 150,
        _1: t51,
        _2: t53,
    }
    var t55 int32 = mixed(t54)
    var t86 string = _goml_ToString_i32_to_string(t55)
    _goml_runtime_core_string_println(t86)
    var t56 _goml_Option__i32 = _goml_Option__i32(uint64(int64(2) + 2147483648) + 1)
    var t57 [3]int32 = [3]int32{7, 8, 9}
    var t58 *_goml_vec_int32 = func(values [3]int32) *_goml_vec_int32 {
        var storage struct {
            vector _goml_vec_int32
            values [3]int32
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t57)
    var t59 _goml_Tuple3_int32_11Option__i32_Vec_int32 = _goml_Tuple3_int32_11Option__i32_Vec_int32{
        _0: 150,
        _1: t56,
        _2: t58,
    }
    var t60 int32 = mixed(t59)
    var t84 string = _goml_ToString_i32_to_string(t60)
    _goml_runtime_core_string_println(t84)
    var t61 *_goml_vec_int32 = vec_new__int32()
    var t62 _goml_Tuple3_int32_11Option__i32_Vec_int32 = _goml_Tuple3_int32_11Option__i32_Vec_int32{
        _0: 6,
        _1: _goml_Option__i32(0),
        _2: t61,
    }
    var t63 int32 = mixed(t62)
    var t81 string = _goml_ToString_i32_to_string(t63)
    _goml_runtime_core_string_println(t81)
    var t64 [2]int32 = [2]int32{4, 5}
    var t65 *_goml_vec_int32 = vec_from_array__2_int32(t64)
    var t66 _goml_Tuple3_int32_11Option__i32_Vec_int32 = _goml_Tuple3_int32_11Option__i32_Vec_int32{
        _0: 11,
        _1: _goml_Option__i32(0),
        _2: t65,
    }
    var t67 int32 = mixed(t66)
    var t79 string = _goml_ToString_i32_to_string(t67)
    _goml_runtime_core_string_println(t79)
    var t68 *_goml_vec_int32 = vec_new__int32()
    var t69 _goml_Tuple3_int32_11Option__i32_Vec_int32 = _goml_Tuple3_int32_11Option__i32_Vec_int32{
        _0: 13,
        _1: _goml_Option__i32(0),
        _2: t68,
    }
    var t70 int32 = mixed(t69)
    var t76 string = _goml_ToString_i32_to_string(t70)
    _goml_runtime_core_string_println(t76)
    var for_source_1 [11]int32 = [11]int32{0, 1, 3, 4, 10, 52, 55, 60, 61, 70, 71}
    var for_limit_1 int = 11
    for for_index_1 := 0; for_index_1 < for_limit_1; for_index_1++ {
        var for_item int32 = for_source_1[for_index_1]
        var t73 int32 = ordered(for_item)
        var t74 string = _goml_ToString_i32_to_string(t73)
        _goml_runtime_core_string_println(t74)
    }
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_byte_len(self string) int {
    return _goml_runtime_core_string_len(self)
}

func string_starts_with(self string, prefix string) bool {
    var t0 int = _goml_runtime_core_string_len(prefix)
    var t1 int = _goml_runtime_core_string_len(self)
    var t2 bool = t0 <= t1
    var t3 bool
    if t2 {
        var t9 int = _goml_runtime_core_string_len(prefix)
        t3 = string_is_char_boundary_1(self, t9)
    } else {
        t3 = false
    }
    if t3 {
        var t4 int = _goml_runtime_core_string_len(prefix)
        var t5 string
        var start int = 0
        t5 = string_byte_slice_1(self, start, t4)
        return t5 == prefix
    } else {
        return false
    }
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func string_split(self string, separator string) *_goml_vec_string {
    var result *_goml_vec_string = vec_new__string()
    var separator_len int = _goml_runtime_core_string_len(separator)
    var value_len int = _goml_runtime_core_string_len(self)
    if separator_len == 0 {
        vec_push__string(result, self)
        return result
    }
    var start int = 0
    Loop_loop_expr0:
    for {
        var t1 _goml_Option__isize = string_find_from(self, separator, start)
        switch t1._tag {
        case 0:
            var t2 string = string_byte_slice_1(self, start, value_len)
            vec_push__string(result, t2)
            break Loop_loop_expr0
        case 1:
            var t5 int = t1._p0
            var t6 string = string_byte_slice_1(self, start, t5)
            vec_push__string(result, t6)
            start = t5 + separator_len
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return result
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func string_is_char_boundary(self string, index int) bool {
    return string_is_char_boundary_1(self, index)
}

func string_byte_slice(self string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(self, start)
    var t1 bool
    if t0 {
        t1 = string_is_char_boundary_1(self, end)
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_string_byte_slice(self, start, end)
    } else {
        return _goml_runtime_core_string_byte_slice(self, -1, -1)
    }
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func string_find_from(value string, expected string, start int) _goml_Option__isize {
    var value_len int = _goml_runtime_core_string_len(value)
    var expected_len int = _goml_runtime_core_string_len(expected)
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = start > value_len
    }
    if t1 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    if expected_len == 0 {
        return _goml_Option__isize{
            _p0: start,
            _tag: 1,
        }
    }
    var t4 int = value_len - start
    if expected_len > t4 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var limit int = value_len - expected_len
    var index int = start
    for index <= limit {
        if string_starts_with_at(value, index, expected) {
            return _goml_Option__isize{
                _p0: index,
                _tag: 1,
            }
        } else {
            var compound_old int = index
            var compound_value int = 1
            index = compound_old + compound_value
            continue
        }
    }
    return _goml_Option__isize{
        _tag: 0,
    }
}

func string_is_char_boundary_1(value string, index int) bool {
    var t0 bool = index < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t9 int = _goml_runtime_core_string_len(value)
        t1 = index > t9
    }
    if t1 {
        return false
    }
    var t2 int = _goml_runtime_core_string_len(value)
    if index == t2 {
        return true
    } else {
        var t4 uint8 = _goml_runtime_core_string_byte_get(value, index)
        var t5 uint8 = t4 & 192
        return t5 != 128
    }
}

func string_byte_slice_1(value string, start int, end int) string {
    var t0 bool = string_is_char_boundary_1(value, start)
    var t1 bool
    if t0 {
        t1 = string_is_char_boundary_1(value, end)
    } else {
        t1 = false
    }
    if t1 {
        return _goml_runtime_core_string_byte_slice(value, start, end)
    } else {
        return _goml_runtime_core_string_byte_slice(value, -1, -1)
    }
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

func string_starts_with_at(self string, start int, prefix string) bool {
    var value_len int = _goml_runtime_core_string_len(self)
    var prefix_len int = _goml_runtime_core_string_len(prefix)
    var t0 bool = start < 0
    var t1 bool
    if t0 {
        t1 = true
    } else {
        t1 = start > value_len
    }
    var t2 bool
    if t1 {
        t2 = true
    } else {
        var t10 int = value_len - start
        t2 = prefix_len > t10
    }
    if t2 {
        return false
    }
    var end int = start + prefix_len
    var t3 bool = string_is_char_boundary_1(self, start)
    var t4 bool
    if t3 {
        t4 = string_is_char_boundary_1(self, end)
    } else {
        t4 = false
    }
    if t4 {
        var t5 string = string_byte_slice_1(self, start, end)
        return t5 == prefix
    } else {
        return false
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
