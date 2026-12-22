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

func main0() struct{} {
    var sum *_goml_ref_int
    var value_5 int = 0
    sum = ref__int(value_5)
    var i *_goml_ref_int
    var value_4 int = 1
    i = ref__int(value_4)
    Loop_loop0:
    for {
        var t30 int = ref_get__int(i)
        if t30 <= 100 {
            var t32 int = ref_get__int(i)
            if t32 == 50 {
                break Loop_loop0
            }
            var t34 int = ref_get__int(sum)
            var t35 int = ref_get__int(i)
            var t36 int = t34 + t35
            ref_set__int(sum, t36)
            var t37 int = ref_get__int(i)
            var t38 int = t37 + 1
            ref_set__int(i, t38)
            continue
        } else {
            break Loop_loop0
        }
    }
    var value_3 string = "sum up to break: "
    var t28 string = _goml_ToString_string_to_string(value_3)
    _goml_runtime_core_string_print(t28)
    var t1 int = ref_get__int(sum)
    var t25 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t25)
    var even_sum *_goml_ref_int
    var value_2 int = 0
    even_sum = ref__int(value_2)
    var j *_goml_ref_int
    var value_1 int = 1
    j = ref__int(value_1)
    Loop_loop1:
    for {
        var t10 int = ref_get__int(j)
        if t10 <= 10 {
            var cur int = ref_get__int(j)
            var t12 int = cur + 1
            ref_set__int(j, t12)
            var t13 int = cur / 2
            var t14 int = t13 * 2
            if cur == t14 {
                var t16 int = ref_get__int(even_sum)
                var t17 int = t16 + cur
                ref_set__int(even_sum, t17)
                continue Loop_loop1
            }
            continue
        } else {
            break Loop_loop1
        }
    }
    var value string = "even sum: "
    var t8 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_print(t8)
    var t4 int = ref_get__int(even_sum)
    var t5 string = _goml_ToString_isize_to_string(t4)
    _goml_runtime_core_string_println(t5)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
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
