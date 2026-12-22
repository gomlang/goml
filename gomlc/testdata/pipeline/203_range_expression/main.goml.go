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

type _goml_FnIterator__isize struct {
    next_fn func() _goml_Option__isize
}

type closure_env_goml_builtin_range_inclusive_0 struct {
    finished *_goml_ref_bool
    current *_goml_ref_int
    end int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var for_index int = 1
    var for_limit int = 4
    for for_index < for_limit {
        var for_item_3 int = for_index
        for_index = for_index + 1
        var t49 string = _goml_ToString_isize_to_string(for_item_3)
        _goml_runtime_core_string_println(t49)
    }
    var calls *_goml_ref_int
    var value_3 int = 0
    calls = ref__int(value_3)
    var for_index_1 int
    var value_2 int = 4
    var t43 int = _goml_Ref_isize_get(calls)
    var t44 int = t43 + 1
    _goml_Ref_isize_set(calls, t44)
    for_index_1 = value_2
    var for_limit_1 int
    var value_1 int = 6
    var t40 int = _goml_Ref_isize_get(calls)
    var t41 int = t40 + 1
    _goml_Ref_isize_set(calls, t41)
    for_limit_1 = value_1
    var for_done bool = for_index_1 > for_limit_1
    for !for_done {
        var for_item_2 int = for_index_1
        if for_index_1 == for_limit_1 {
            for_done = true
        } else {
            for_index_1 = for_index_1 + 1
        }
        var t35 string = _goml_ToString_isize_to_string(for_item_2)
        _goml_runtime_core_string_println(t35)
    }
    var for_index_2 int = 3
    var for_limit_2 int = 1
    var for_done_1 bool = for_index_2 > for_limit_2
    for !for_done_1 {
        var for_item_1 int = for_index_2
        if for_index_2 == for_limit_2 {
            for_done_1 = true
        } else {
            for_index_2 = for_index_2 + 1
        }
        var t28 string = _goml_ToString_isize_to_string(for_item_1)
        _goml_runtime_core_string_println(t28)
    }
    var maximum int = 9223372036854775807
    var for_index_3 int = maximum
    var for_done_2 bool = for_index_3 > maximum
    for !for_done_2 {
        var for_item int = for_index_3
        if for_index_3 == maximum {
            for_done_2 = true
        } else {
            for_index_3 = for_index_3 + 1
        }
        var t21 string = _goml_ToString_isize_to_string(for_item)
        _goml_runtime_core_string_println(t21)
    }
    var iterator _goml_FnIterator__isize
    var start_1 int = 8
    var end_1 int = 8
    var current *_goml_ref_int = ref__int(start_1)
    var finished *_goml_ref_bool = ref__bool(false)
    var t16 closure_env_goml_builtin_range_inclusive_0 = closure_env_goml_builtin_range_inclusive_0{
        finished: finished,
        current: current,
        end: end_1,
    }
    var t17 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_inclusive_0_apply(t16)
    }
    iterator = _goml_FnIterator_isize_from_fn(t17)
    var t0 _goml_Option__isize
    var t14 func() _goml_Option__isize = iterator.next_fn
    t0 = t14()
    switch t0._tag {
    case 0:
        var value string = "missing"
        var t9 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t9)
    case 1:
        var t11 int = t0._p0
        var t12 string = _goml_ToString_isize_to_string(t11)
        _goml_runtime_core_string_println(t12)
    default:
        panic("non-exhaustive match")
    }
    var t1 int = ref_get__int(calls)
    var t6 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t6)
    var t2 int32
    var start int32 = 10
    var end int32 = 20
    t2 = start + end
    var t3 string = _goml_ToString_i32_to_string(t2)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    return ref_get__int(self)
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_FnIterator_isize_from_fn(next_fn func() _goml_Option__isize) _goml_FnIterator__isize {
    return _goml_FnIterator__isize{
        next_fn: next_fn,
    }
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

func closure_goml_builtin_range_inclusive_0_apply(env closure_env_goml_builtin_range_inclusive_0) _goml_Option__isize {
    var finished *_goml_ref_bool = env.finished
    var current *_goml_ref_int = env.current
    var end int = env.end
    var t0 bool = ref_get__bool(finished)
    var t1 bool
    if t0 {
        t1 = true
    } else {
        var t5 int = ref_get__int(current)
        t1 = t5 > end
    }
    if t1 {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
    var value int = ref_get__int(current)
    if value == end {
        ref_set__bool(finished, true)
    } else {
        var t4 int = value + 1
        ref_set__int(current, t4)
    }
    return _goml_Option__isize{
        _p0: value,
        _tag: 1,
    }
}

func main() {
    main0()
}
