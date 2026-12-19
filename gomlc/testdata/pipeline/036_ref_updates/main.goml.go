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

type _goml_ref_Ptr_int32 struct {
    value *_goml_ref_int32
}

func ref__Ptr_int32(value *_goml_ref_int32) *_goml_ref_Ptr_int32 {
    return &_goml_ref_Ptr_int32{
        value: value,
    }
}

func ref_get__Ptr_int32(reference *_goml_ref_Ptr_int32) *_goml_ref_int32 {
    return reference.value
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

func bump(cell *_goml_ref_int32) int32 {
    var t0 int32
    var t5 int32 = ref_get__int32(cell)
    t0 = t5
    var t1 int32 = t0 + 1
    ref_set__int32(cell, t1)
    var t3 int32 = ref_get__int32(cell)
    return t3
}

func flip(flag *_goml_ref_bool) bool {
    var current bool
    var t4 bool = ref_get__bool(flag)
    current = t4
    var t0 bool = !current
    ref_set__bool(flag, t0)
    var t2 bool = ref_get__bool(flag)
    return t2
}

func nested_total(cell *_goml_ref_Ptr_int32) int32 {
    var inner *_goml_ref_int32
    var t7 *_goml_ref_int32 = ref_get__Ptr_int32(cell)
    inner = t7
    var before int32
    var t6 int32 = ref_get__int32(inner)
    before = t6
    var t0 int32 = before + 2
    ref_set__int32(inner, t0)
    var t2 int32
    var t4 int32 = ref_get__int32(inner)
    t2 = t4
    var t3 int32 = before + t2
    return t3
}

func main0() struct{} {
    var counter *_goml_ref_int32 = _goml_Ref_i32_new(39)
    var toggler *_goml_ref_bool = _goml_Ref_bool_new(false)
    var t0 *_goml_ref_int32 = _goml_Ref_i32_new(3)
    var nested *_goml_ref_Ptr_int32 = _goml_Ref_Ref_i32_new(t0)
    var bumped int32 = bump(counter)
    var flipped bool = flip(toggler)
    var flipped_again bool = flip(toggler)
    var inner *_goml_ref_int32 = _goml_Ref_Ref_i32_get(nested)
    var t1 int32
    var t46 int32 = ref_get__int32(inner)
    t1 = t46
    var t2 int32 = t1 + bumped
    ref_set__int32(inner, t2)
    var nested_total_val int32 = nested_total(nested)
    var alias_total int32
    var t41 int32 = _goml_Ref_i32_get(counter)
    var t42 int32 = t41 + 5
    _goml_Ref_i32_set(counter, t42)
    var t44 int32 = _goml_Ref_i32_get(counter)
    alias_total = t44
    var pair_total int32
    var first *_goml_ref_int32 = _goml_Ref_i32_new(4)
    var second *_goml_ref_int32 = _goml_Ref_i32_new(6)
    var t34 int32 = _goml_Ref_i32_get(first)
    var t35 int32 = _goml_Ref_i32_get(second)
    var t36 int32 = t34 + t35
    _goml_Ref_i32_set(first, t36)
    var t38 int32 = _goml_Ref_i32_get(first)
    var t39 int32 = _goml_Ref_i32_get(second)
    var t40 int32 = t38 + t39
    pair_total = t40
    var reassigned int32
    var inner_1 *_goml_ref_int32 = _goml_Ref_Ref_i32_get(nested)
    var t30 int32 = _goml_Ref_i32_get(inner_1)
    var t31 int32 = t30 + 7
    _goml_Ref_i32_set(inner_1, t31)
    var t33 int32 = _goml_Ref_i32_get(inner_1)
    reassigned = t33
    var bool_check bool = !false
    var t4 int32
    var t29 int32 = ref_get__int32(counter)
    t4 = t29
    var t5 int32 = bumped + t4
    var t6 string
    var t28 string = __goml_builtin_int32_to_string(t5)
    t6 = t28
    var t26 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t26)
    var t8 int32 = nested_total_val + alias_total
    var t9 int32 = t8 + reassigned
    var t10 string
    var t25 string = __goml_builtin_int32_to_string(t9)
    t10 = t25
    var t23 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t23)
    var t12 string
    var t22 string = __goml_builtin_int32_to_string(pair_total)
    t12 = t22
    var t20 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t20)
    var t14 bool
    if flipped {
        t14 = flipped_again
    } else {
        t14 = false
    }
    var t15 bool
    if t14 {
        t15 = bool_check
    } else {
        t15 = false
    }
    var t16 string
    var t19 string = _goml_runtime_core_bool_to_string(t15)
    t16 = t19
    var t17 string = _goml_ToString_string_to_string(t16)
    _goml_runtime_core_string_println(t17)
    return struct{}{}
}

func _goml_Ref_i32_get(self *_goml_ref_int32) int32 {
    var t0 int32 = ref_get__int32(self)
    return t0
}

func _goml_Ref_i32_set(self *_goml_ref_int32, value int32) struct{} {
    ref_set__int32(self, value)
    return struct{}{}
}

func _goml_Ref_Ref_i32_get(self *_goml_ref_Ptr_int32) *_goml_ref_int32 {
    var t0 *_goml_ref_int32 = ref_get__Ptr_int32(self)
    return t0
}

func _goml_Ref_i32_new(value int32) *_goml_ref_int32 {
    var t0 *_goml_ref_int32 = ref__int32(value)
    return t0
}

func _goml_Ref_bool_new(value bool) *_goml_ref_bool {
    var t0 *_goml_ref_bool = ref__bool(value)
    return t0
}

func _goml_Ref_Ref_i32_new(value *_goml_ref_int32) *_goml_ref_Ptr_int32 {
    var t0 *_goml_ref_Ptr_int32 = ref__Ptr_int32(value)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int32_to_string(value int32) string {
    var t0 int64 = int64(int32(value))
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
