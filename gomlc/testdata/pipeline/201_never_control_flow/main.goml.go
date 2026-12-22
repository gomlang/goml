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

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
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

func continue_branch() struct{} {
    var count *_goml_ref_int
    var value int = 0
    count = ref__int(value)
    Loop_loop0:
    for {
        var t0 int = ref_get__int(count)
        if t0 < 2 {
            var t2 int = ref_get__int(count)
            var t3 int = t2 + 1
            ref_set__int(count, t3)
            var t4 int = ref_get__int(count)
            var t5 bool = t4 == 1
            var t6 int
            if t5 {
                continue Loop_loop0
            } else {
                t6 = 7
            }
            var t7 string = _goml_ToString_isize_to_string(t6)
            _goml_runtime_core_string_println(t7)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func break_branch(stop bool) struct{} {
    var t0 int
    if stop {
        return struct{}{}
    } else {
        t0 = 9
    }
    var t1 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t1)
    return struct{}{}
}

func main0() struct{} {
    var t0 int32
    var flag_1 bool = false
    var t9 int32
    Shared_inline_cont0:
    for {
        if flag_1 {
            t0 = 10
            break Shared_inline_cont0
        } else {
            t9 = 20
        }
        t0 = t9 + 1
        break Shared_inline_cont0
    }
    var t7 string = _goml_ToString_i32_to_string(t0)
    _goml_runtime_core_string_println(t7)
    var t1 int32
    var flag bool = true
    var t5 int32
    Shared_inline_cont2:
    for {
        if flag {
            t1 = 10
            break Shared_inline_cont2
        } else {
            t5 = 20
        }
        t1 = t5 + 1
        break Shared_inline_cont2
    }
    var t3 string = _goml_ToString_i32_to_string(t1)
    _goml_runtime_core_string_println(t3)
    continue_branch()
    break_branch(false)
    break_branch(true)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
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
