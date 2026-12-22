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

func _goml_runtime_core_string_print(s string) struct{} {
    _goml_os.Stdout.WriteString(s)
    return struct{}{}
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

type _goml_ref_bool struct {
    value bool
}

func ref__bool(value bool) *_goml_ref_bool {
    return &_goml_ref_bool{
        value: value,
    }
}

func ref_get__bool(reference *_goml_ref_bool) bool {
    return reference.value
}

func ref_set__bool(reference *_goml_ref_bool, value bool) struct{} {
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

func sum_to(limit int32) int32 {
    var acc *_goml_ref_int32
    var value_1 int32 = 0
    acc = ref__int32(value_1)
    var i *_goml_ref_int32
    var value int32 = 0
    i = ref__int32(value)
    Loop_loop0:
    for {
        var t1 int32 = ref_get__int32(i)
        if t1 < limit {
            var current int32 = ref_get__int32(i)
            var t3 int32 = ref_get__int32(acc)
            var t4 int32 = t3 + current
            ref_set__int32(acc, t4)
            var t6 int32 = current + 1
            ref_set__int32(i, t6)
            continue
        } else {
            break Loop_loop0
        }
    }
    return ref_get__int32(acc)
}

func sum_even(limit int32) int32 {
    var acc *_goml_ref_int32
    var value_2 int32 = 0
    acc = ref__int32(value_2)
    var i *_goml_ref_int32
    var value_1 int32 = 0
    i = ref__int32(value_1)
    var is_even *_goml_ref_bool
    var value bool = true
    is_even = ref__bool(value)
    Loop_loop0:
    for {
        var t1 int32 = ref_get__int32(i)
        if t1 < limit {
            var current int32 = ref_get__int32(i)
            var t3 int32 = current + 1
            ref_set__int32(i, t3)
            var add_now bool = ref_get__bool(is_even)
            var t5 bool = !add_now
            ref_set__bool(is_even, t5)
            if add_now {
                var t7 int32 = ref_get__int32(acc)
                var t8 int32 = t7 + current
                ref_set__int32(acc, t8)
                continue
            } else {
                continue
            }
        } else {
            break Loop_loop0
        }
    }
    return ref_get__int32(acc)
}

func main0() struct{} {
    var first int32 = sum_to(5)
    var evens int32 = sum_even(6)
    var value_1 string = "sum_to(5)="
    var t9 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_print(t9)
    var t7 string = _goml_ToString_i32_to_string(first)
    _goml_runtime_core_string_println(t7)
    var value string = "sum_even(6)="
    var t5 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_print(t5)
    var t3 string = _goml_ToString_i32_to_string(evens)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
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
