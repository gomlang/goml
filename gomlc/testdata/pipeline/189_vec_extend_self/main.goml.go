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

func vec_reserve__int32(vec *_goml_vec_int32, additional int) struct{} {
    if additional < 0 {
        panic("negative vector capacity")
    }
    var length int = len(vec.items)
    var required int = length + additional
    if required < length {
        panic("vector capacity overflow")
    }
    if required > cap(vec.items) {
        var next_capacity int = cap(vec.items) * 2
        if next_capacity < required {
            next_capacity = required
        }
        var next_items []int32 = make([]int32, length, next_capacity)
        copy(next_items, vec.items)
        vec.items = next_items
    }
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

func print_values(values *_goml_vec_int32) struct{} {
    var t0 int
    var t7 int = vec_len__int32(values)
    t0 = t7
    var t5 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t5)
    var for_limit int = vec_len__int32(values)
    var for_index int = 0
    Loop_loop0:
    for {
        var t1 bool = for_index < for_limit
        if t1 {
            var for_item int32 = vec_get__int32(values, for_index)
            var t2 int = for_index + 1
            for_index = t2
            var t3 string = _goml_ToString_i32_to_string(for_item)
            _goml_runtime_core_string_println(t3)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func main0() struct{} {
    var values *_goml_vec_int32
    var t8 *_goml_vec_int32 = vec_new__int32()
    values = t8
    var elem_4 int32 = 1
    vec_push__int32(values, elem_4)
    var elem_3 int32 = 2
    vec_push__int32(values, elem_3)
    var elem_2 int32 = 3
    vec_push__int32(values, elem_2)
    _goml_Vec_i32_extend(values, values)
    print_values(values)
    var aliased *_goml_vec_int32
    var t4 *_goml_vec_int32 = vec_new__int32()
    aliased = t4
    var elem_1 int32 = 4
    vec_push__int32(aliased, elem_1)
    var elem int32 = 5
    vec_push__int32(aliased, elem)
    _goml_Vec_i32_extend(aliased, aliased)
    print_values(aliased)
    var empty *_goml_vec_int32
    var t1 *_goml_vec_int32 = vec_new__int32()
    empty = t1
    _goml_Vec_i32_extend(empty, empty)
    print_values(empty)
    return struct{}{}
}

func _goml_Vec_i32_extend(self *_goml_vec_int32, other *_goml_vec_int32) struct{} {
    var len_ int
    var t6 int = vec_len__int32(other)
    len_ = t6
    vec_reserve__int32(self, len_)
    var index int = 0
    Loop_loop0:
    for {
        var t0 bool = index < len_
        if t0 {
            var t1 int32 = vec_get__int32(other, index)
            vec_push__int32(self, t1)
            var compound_old int = index
            var compound_value int = 1
            var t2 int = compound_old + compound_value
            index = t2
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
