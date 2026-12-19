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

type _goml_T struct {
    _p0 bool
    _p1 bool
    _tag uint8
}

func test(t _goml_T) struct{} {
    switch t._tag {
    case 0:
        var t0 string
        var self int = 1
        var t3 string = __goml_builtin_int_to_string(self)
        t0 = t3
        var t1 string = _goml_ToString_string_to_string(t0)
        _goml_runtime_core_string_println(t1)
        return struct{}{}
    case 1:
        var t4 bool = t._p0
        var t5 bool = t._p1
        switch t5 {
        case true:
            switch t4 {
            case true:
                var t6 string
                var self_1 int = 4
                var t9 string = __goml_builtin_int_to_string(self_1)
                t6 = t9
                var t7 string = _goml_ToString_string_to_string(t6)
                _goml_runtime_core_string_println(t7)
                return struct{}{}
            case false:
                var t10 string
                var self_2 int = 3
                var t13 string = __goml_builtin_int_to_string(self_2)
                t10 = t13
                var t11 string = _goml_ToString_string_to_string(t10)
                _goml_runtime_core_string_println(t11)
                return struct{}{}
            default:
                panic("non-exhaustive match")
            }
        case false:
            switch t4 {
            case true:
                var t14 string
                var self_3 int = 4
                var t17 string = __goml_builtin_int_to_string(self_3)
                t14 = t17
                var t15 string = _goml_ToString_string_to_string(t14)
                _goml_runtime_core_string_println(t15)
                return struct{}{}
            case false:
                var t18 string
                var self_4 int = 2
                var t21 string = __goml_builtin_int_to_string(self_4)
                t18 = t21
                var t19 string = _goml_ToString_string_to_string(t18)
                _goml_runtime_core_string_println(t19)
                return struct{}{}
            default:
                panic("non-exhaustive match")
            }
        default:
            panic("non-exhaustive match")
        }
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_T = _goml_T{
        _p0: true,
        _p1: true,
        _tag: 1,
    }
    test(t0)
    var t2 _goml_T = _goml_T{
        _p0: false,
        _p1: true,
        _tag: 1,
    }
    test(t2)
    var t4 _goml_T = _goml_T{
        _p0: false,
        _p1: false,
        _tag: 1,
    }
    test(t4)
    test(_goml_T{
        _tag: 0,
    })
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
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
