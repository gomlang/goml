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

type _goml_ref_int32 struct {
    value int32
}

func ref__int32(value int32) *_goml_ref_int32 {
    return &_goml_ref_int32{
        value: value,
    }
}

func ref_get__int32(reference *_goml_ref_int32) int32 {
    return reference.value
}

func ref_set__int32(reference *_goml_ref_int32, value int32) struct{} {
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

type _goml_Option__bool uint8

func _goml_enum_pack_Option__bool(value bool) _goml_Option__bool {
    if value {
        return _goml_Option__bool(2)
    } else {
        return _goml_Option__bool(1)
    }
}

type _goml_Option__i32 uint64

func run_some() _goml_Option__i32 {
    var i *_goml_ref_int32
    var value_1 int32 = 0
    var t22 *_goml_ref_int32 = ref__int32(value_1)
    i = t22
    var total *_goml_ref_int32
    var value int32 = 0
    var t21 *_goml_ref_int32 = ref__int32(value)
    total = t21
    Loop_loop0:
    for {
        var t3 int32
        var t20 int32 = ref_get__int32(i)
        t3 = t20
        var t4 _goml_Option__bool
        var t17 bool = t3 < 3
        if t17 {
            var t18 _goml_Option__bool = _goml_enum_pack_Option__bool(true)
            t4 = t18
        } else {
            var t19 _goml_Option__bool = _goml_enum_pack_Option__bool(false)
            t4 = t19
        }
        var t5 bool
        switch t4 != _goml_Option__bool(0) {
        case false:
            return _goml_Option__i32(0)
        case true:
            var t16 bool = t4 == _goml_Option__bool(2)
            t5 = t16
        default:
            panic("non-exhaustive match")
        }
        if t5 {
            var t6 int32
            var t15 int32 = ref_get__int32(total)
            t6 = t15
            var t7 int32
            var t14 int32 = ref_get__int32(i)
            t7 = t14
            var t8 int32 = t6 + t7
            ref_set__int32(total, t8)
            var t9 int32
            var t12 int32 = ref_get__int32(i)
            t9 = t12
            var t10 int32 = t9 + 1
            ref_set__int32(i, t10)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int32
    var t2 int32 = ref_get__int32(total)
    t0 = t2
    var t1 _goml_Option__i32 = _goml_Option__i32(uint64(int64(t0) + 2147483648) + 1)
    return t1
}

func run_none() _goml_Option__i32 {
    var i *_goml_ref_int32
    var value_1 int32 = 0
    var t21 *_goml_ref_int32 = ref__int32(value_1)
    i = t21
    var total *_goml_ref_int32
    var value int32 = 0
    var t20 *_goml_ref_int32 = ref__int32(value)
    total = t20
    Loop_loop0:
    for {
        var t3 int32
        var t19 int32 = ref_get__int32(i)
        t3 = t19
        var t4 _goml_Option__bool
        var t17 bool = t3 < 2
        if t17 {
            var t18 _goml_Option__bool = _goml_enum_pack_Option__bool(true)
            t4 = t18
        } else {
            t4 = _goml_Option__bool(0)
        }
        var t5 bool
        switch t4 != _goml_Option__bool(0) {
        case false:
            return _goml_Option__i32(0)
        case true:
            var t16 bool = t4 == _goml_Option__bool(2)
            t5 = t16
        default:
            panic("non-exhaustive match")
        }
        if t5 {
            var t6 int32
            var t15 int32 = ref_get__int32(total)
            t6 = t15
            var t7 int32
            var t14 int32 = ref_get__int32(i)
            t7 = t14
            var t8 int32 = t6 + t7
            ref_set__int32(total, t8)
            var t9 int32
            var t12 int32 = ref_get__int32(i)
            t9 = t12
            var t10 int32 = t9 + 1
            ref_set__int32(i, t10)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t0 int32
    var t2 int32 = ref_get__int32(total)
    t0 = t2
    var t1 _goml_Option__i32 = _goml_Option__i32(uint64(int64(t0) + 2147483648) + 1)
    return t1
}

func main0() struct{} {
    var t0 _goml_Option__i32 = run_some()
    var t1 string
    switch t0 != _goml_Option__i32(0) {
    case false:
        t1 = "none"
    case true:
        var t11 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
        var t12 string = i32_to_string(t11)
        var t13 string = "some=" + t12
        t1 = t13
    default:
        panic("non-exhaustive match")
    }
    var t9 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t9)
    var t2 _goml_Option__i32 = run_none()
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
