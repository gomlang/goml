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

type _goml_vec_int32 struct {
    items []int32
}

func vec_new__int32() *_goml_vec_int32 {
    return &_goml_vec_int32{
        items: nil,
    }
}

func vec_push__int32(vec *_goml_vec_int32, elem int32) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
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

type _goml_Numbers struct {
    values *_goml_vec_int32
}

type _goml_FnIterator__i32 struct {
    next_fn func() _goml_Option__i32
}

type closure_env_Vec_i32_iter_0 struct {
    index *_goml_ref_int
    len int
    self *_goml_vec_int32
}

type _goml_Ordering uint8

type _goml_Option__i32 uint64

func main0() struct{} {
    var values *_goml_vec_int32
    var t7 *_goml_vec_int32 = vec_new__int32()
    values = t7
    var elem_2 int32 = 10
    vec_push__int32(values, elem_2)
    var elem_1 int32 = 20
    vec_push__int32(values, elem_1)
    var elem int32 = 30
    vec_push__int32(values, elem)
    var t0 _goml_Numbers = _goml_Numbers{
        values: values,
    }
    var t1 int32 = count__B_Numbers(t0)
    var t2 string = _goml_ToString_i32_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func count__B_Numbers(batch _goml_Numbers) int32 {
    var total *_goml_ref_int32
    var value int32 = 0
    var t10 *_goml_ref_int32 = ref__int32(value)
    total = t10
    var t0 *_goml_vec_int32
    var t9 *_goml_vec_int32 = batch.values
    t0 = t9
    var for_iter _goml_FnIterator__i32
    var t8 _goml_FnIterator__i32 = _goml_Vec_i32_iter(t0)
    for_iter = t8
    Loop_loop0:
    for {
        var for_next _goml_Option__i32
        var t6 func() _goml_Option__i32 = for_iter.next_fn
        var t7 _goml_Option__i32 = t6()
        for_next = t7
        switch for_next != _goml_Option__i32(0) {
        case false:
            break Loop_loop0
        case true:
            var t2 int32
            var t5 int32 = ref_get__int32(total)
            t2 = t5
            var t3 int32 = t2 + 1
            ref_set__int32(total, t3)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t1 int32 = ref_get__int32(total)
    return t1
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_Vec_i32_iter(self *_goml_vec_int32) _goml_FnIterator__i32 {
    var index *_goml_ref_int = ref__int(0)
    var len_ int
    var t3 int = vec_len__int32(self)
    len_ = t3
    var t0 closure_env_Vec_i32_iter_0 = closure_env_Vec_i32_iter_0{
        index: index,
        len: len_,
        self: self,
    }
    var t1 func() _goml_Option__i32 = func() _goml_Option__i32 {
        return closure_Vec_i32_iter_0_apply(t0)
    }
    var t2 _goml_FnIterator__i32 = _goml_FnIterator__i32{
        next_fn: t1,
    }
    return t2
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

func closure_Vec_i32_iter_0_apply(env closure_env_Vec_i32_iter_0) _goml_Option__i32 {
    var index *_goml_ref_int = env.index
    var len_ int = env.len
    var self *_goml_vec_int32 = env.self
    var current int = ref_get__int(index)
    var t0 bool = current < len_
    if t0 {
        var value int32 = vec_get__int32(self, current)
        var t1 int = current + 1
        ref_set__int(index, t1)
        var t2 _goml_Option__i32 = _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
        return t2
    } else {
        return _goml_Option__i32(0)
    }
}

func main() {
    main0()
}
