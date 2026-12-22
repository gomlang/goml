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

type _goml_ref_string struct {
    value string
}

func ref__string(value string) *_goml_ref_string {
    return &_goml_ref_string{
        value: value,
    }
}

func ref_get__string(reference *_goml_ref_string) string {
    return reference.value
}

func ref_set__string(reference *_goml_ref_string, value string) struct{} {
    reference.value = value
    return struct{}{}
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

type _goml_Key struct {
    _p0 int
    _p1 int
    _tag uint8
}

func choose(key _goml_Key, log *_goml_ref_string) int {
    switch key._tag {
    case 0:
        var t0 int = key._p0
        var t1 int = key._p1
        switch t0 {
        case 0:
            var t2 bool
            var t11 string = _goml_Ref_string_get(log)
            var t12 string = isize_to_string(t1)
            var t13 string = t11 + t12
            _goml_Ref_string_set(log, t13)
            var t15 bool = t1 > 1
            t2 = t15
            if t2 {
                return t1
            }
            var t3 int = t0 + 1
            var t4 bool
            var t6 string = _goml_Ref_string_get(log)
            var t7 string = isize_to_string(t3)
            var t8 string = t6 + t7
            _goml_Ref_string_set(log, t8)
            var t10 bool = t3 > 1
            t4 = t10
            if t4 {
                var t5 int = t0 + 10
                return t5
            } else {
                return -1
            }
        default:
            switch t1 {
            case 0:
                var t16 bool
                var t25 string = _goml_Ref_string_get(log)
                var t26 string = isize_to_string(t0)
                var t27 string = t25 + t26
                _goml_Ref_string_set(log, t27)
                var t29 bool = t0 > 1
                t16 = t29
                if t16 {
                    return t0
                }
                var t17 int = t0 + 1
                var t18 bool
                var t20 string = _goml_Ref_string_get(log)
                var t21 string = isize_to_string(t17)
                var t22 string = t20 + t21
                _goml_Ref_string_set(log, t22)
                var t24 bool = t17 > 1
                t18 = t24
                if t18 {
                    var t19 int = t0 + 10
                    return t19
                } else {
                    return -1
                }
            default:
                var t30 int = t0 + 1
                var t31 bool
                var t33 string = _goml_Ref_string_get(log)
                var t34 string = isize_to_string(t30)
                var t35 string = t33 + t34
                _goml_Ref_string_set(log, t35)
                var t37 bool = t30 > 1
                t31 = t37
                if t31 {
                    var t32 int = t0 + 10
                    return t32
                } else {
                    return -1
                }
            }
        }
    case 1:
        return -2
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var log *_goml_ref_string
    var value string = ""
    var t19 *_goml_ref_string = ref__string(value)
    log = t19
    var t0 _goml_Key = _goml_Key{
        _p0: 0,
        _p1: 0,
        _tag: 0,
    }
    var t1 int = choose(t0, log)
    var t17 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t17)
    var t2 _goml_Key = _goml_Key{
        _p0: 1,
        _p1: 0,
        _tag: 0,
    }
    var t3 int = choose(t2, log)
    var t15 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t15)
    var t4 _goml_Key = _goml_Key{
        _p0: 0,
        _p1: 3,
        _tag: 0,
    }
    var t5 int = choose(t4, log)
    var t13 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t13)
    var t6 int = choose(_goml_Key{
        _tag: 1,
    }, log)
    var t11 string = _goml_ToString_isize_to_string(t6)
    _goml_runtime_core_string_println(t11)
    var t7 string
    var t10 string = ref_get__string(log)
    t7 = t10
    var t8 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t8)
    return struct{}{}
}

func _goml_Ref_string_get(self *_goml_ref_string) string {
    var t0 string = ref_get__string(self)
    return t0
}

func isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Ref_string_set(self *_goml_ref_string, value string) struct{} {
    ref_set__string(self, value)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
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
