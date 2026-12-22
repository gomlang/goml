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

type _goml_Result__i32__string struct {
    _p1 string
    _p0 int32
    _tag uint8
}

func use_try(counter *_goml_ref_int32, ok bool) _goml_Result__i32__string {
    var t0 _goml_Result__i32__string
    var t9 int32 = _goml_Ref_i32_get(counter)
    var t10 int32 = t9 + 1
    _goml_Ref_i32_set(counter, t10)
    if ok {
        var t12 int32 = _goml_Ref_i32_get(counter)
        var t13 _goml_Result__i32__string = _goml_Result__i32__string{
            _p0: t12,
            _tag: 0,
        }
        t0 = t13
    } else {
        var t14 _goml_Result__i32__string = _goml_Result__i32__string{
            _p1: "bump failed",
            _tag: 1,
        }
        t0 = t14
    }
    var t1 int32
    switch t0._tag {
    case 0:
        t1 = t0._p0
    case 1:
        var t7 string = t0._p1
        return _goml_Result__i32__string{
            _p1: t7,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
    var t2 int32 = ref_get__int32(counter)
    var t3 int32 = t1 + t2
    return _goml_Result__i32__string{
        _p0: t3,
        _tag: 0,
    }
}

func show(res _goml_Result__i32__string) string {
    switch res._tag {
    case 0:
        var t0 int32 = res._p0
        var t1 string = __goml_builtin_int32_to_string(t0)
        return "ok " + t1
    case 1:
        var t4 string = res._p1
        return "err " + t4
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 string
    var ok_1 bool = true
    var counter_1 *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var result_1 _goml_Result__i32__string = use_try(counter_1, ok_1)
    var t11 string = show(result_1)
    var t12 string = t11 + " count="
    var t13 int32 = _goml_Ref_i32_get(counter_1)
    var t14 string = i32_to_string(t13)
    t0 = t12 + t14
    var t9 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t9)
    var t1 string
    var ok bool = false
    var counter *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var result _goml_Result__i32__string = use_try(counter, ok)
    var t4 string = show(result)
    var t5 string = t4 + " count="
    var t6 int32 = _goml_Ref_i32_get(counter)
    var t7 string = i32_to_string(t6)
    t1 = t5 + t7
    var t2 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_Ref_i32_get(self *_goml_ref_int32) int32 {
    return ref_get__int32(self)
}

func _goml_Ref_i32_set(self *_goml_ref_int32, value int32) struct{} {
    ref_set__int32(self, value)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_Ref_i32_new(value int32) *_goml_ref_int32 {
    return ref__int32(value)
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
