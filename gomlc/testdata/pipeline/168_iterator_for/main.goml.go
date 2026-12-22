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

type _goml_vec_Tuple2_int32_string struct {
    items []_goml_Tuple2_int32_string
}

func vec_new__Tuple2_int32_string() *_goml_vec_Tuple2_int32_string {
    return &_goml_vec_Tuple2_int32_string{
        items: nil,
    }
}

func vec_push__Tuple2_int32_string(vec *_goml_vec_Tuple2_int32_string, elem _goml_Tuple2_int32_string) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Tuple2_int32_string(vec *_goml_vec_Tuple2_int32_string, index int) _goml_Tuple2_int32_string {
    return vec.items[index]
}

func vec_len__Tuple2_int32_string(vec *_goml_vec_Tuple2_int32_string) int {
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

type _goml_Tuple2_int32_string struct {
    _0 int32
    _1 string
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

type _goml_FnIterator__i32 struct {
    next_fn func() _goml_Option__i32
}

type _goml_FnIterator__isize struct {
    next_fn func() _goml_Option__isize
}

type closure_env_countdown_0 struct {
    current *_goml_ref_int32
}

type closure_env_goml_builtin_range_0 struct {
    current *_goml_ref_int
    end int
}

type _goml_Ordering uint8

type _goml_Option__i32 uint64

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func counted_range(calls *_goml_ref_int32) _goml_FnIterator__isize {
    var t0 int32 = ref_get__int32(calls)
    var t1 int32 = t0 + 1
    ref_set__int32(calls, t1)
    var start int = 1
    var end int = 5
    return __goml_builtin_range(start, end)
}

func first_even(values _goml_FnIterator__isize) int {
    var for_iter _goml_FnIterator__isize = values
    Loop_loop0:
    for {
        var for_next _goml_Option__isize
        var t4 func() _goml_Option__isize = for_iter.next_fn
        for_next = t4()
        switch for_next._tag {
        case 0:
            break Loop_loop0
        case 1:
            var t0 int = for_next._p0
            var t1 int = t0 / 2
            var t2 int = t1 * 2
            if t2 == t0 {
                return t0
            }
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    return -1
}

func main0() struct{} {
    var values *_goml_vec_int32 = _goml_Vec_i32_new()
    _goml_Vec_i32_push(values, 10)
    _goml_Vec_i32_push(values, 20)
    _goml_Vec_i32_push(values, 30)
    var sum *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var for_limit int = vec_len__int32(values)
    var for_index int = 0
    Loop_loop0:
    for for_index < for_limit {
        var for_item_2 int32 = vec_get__int32(values, for_index)
        for_index = for_index + 1
        if for_item_2 == 20 {
            continue Loop_loop0
        }
        var t53 int32 = ref_get__int32(sum)
        var t54 int32 = t53 + for_item_2
        ref_set__int32(sum, t54)
    }
    var t0 int32 = _goml_Ref_i32_get(sum)
    println__T_i32(t0)
    var pairs *_goml_vec_Tuple2_int32_string = _goml_Vec_i32_string_new()
    var t1 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 1,
        _1: "a",
    }
    _goml_Vec_i32_string_push(pairs, t1)
    var t2 _goml_Tuple2_int32_string = _goml_Tuple2_int32_string{
        _0: 2,
        _1: "b",
    }
    _goml_Vec_i32_string_push(pairs, t2)
    var for_limit_1 int = vec_len__Tuple2_int32_string(pairs)
    for for_index_1 := 0; for_index_1 < for_limit_1; for_index_1++ {
        var for_item_1 _goml_Tuple2_int32_string = vec_get__Tuple2_int32_string(pairs, for_index_1)
        var t43 int32 = for_item_1._0
        var t44 string = for_item_1._1
        var t45 string = __goml_builtin_int32_to_string(t43)
        var t46 string = t45 + t44
        var t47 string = _goml_ToString_string_to_string(t46)
        _goml_runtime_core_string_println(t47)
    }
    var calls *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var range_sum *_goml_ref_int = _goml_Ref_isize_new(0)
    var t3 _goml_FnIterator__isize = counted_range(calls)
    var for_iter _goml_FnIterator__isize = _goml_IntoIterator_FnIterator_isize_into_iter(t3)
    Loop_loop2:
    for {
        var for_next_2 _goml_Option__isize
        var t39 func() _goml_Option__isize = for_iter.next_fn
        for_next_2 = t39()
        switch for_next_2._tag {
        case 0:
            break Loop_loop2
        case 1:
            var t34 int = for_next_2._p0
            var t35 int = ref_get__int(range_sum)
            var t36 int = t35 + t34
            ref_set__int(range_sum, t36)
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t4 int32 = _goml_Ref_i32_get(calls)
    println__T_i32(t4)
    var t5 int = _goml_Ref_isize_get(range_sum)
    println__T_isize(t5)
    var slice_sum *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var for_source []int32 = _goml_Vec_i32_slice(values, 1, 3)
    var for_limit_2 int = len(for_source)
    for for_index_2 := 0; for_index_2 < for_limit_2; for_index_2++ {
        var for_item int32 = for_source[for_index_2]
        var t30 int32 = ref_get__int32(slice_sum)
        var t31 int32 = t30 + for_item
        ref_set__int32(slice_sum, t31)
    }
    var t6 int32 = ref_get__int32(slice_sum)
    println__T_i32(t6)
    var t7 _goml_FnIterator__i32
    var start_2 int32 = 4
    var current *_goml_ref_int32 = _goml_Ref_i32_new(start_2)
    var t24 closure_env_countdown_0 = closure_env_countdown_0{
        current: current,
    }
    var t25 func() _goml_Option__i32 = func() _goml_Option__i32 {
        return closure_countdown_0_apply(t24)
    }
    t7 = _goml_FnIterator_i32_from_fn(t25)
    var for_iter_1 _goml_FnIterator__i32 = t7
    Loop_loop4:
    for {
        var for_next_1 _goml_Option__i32
        var t22 func() _goml_Option__i32 = for_iter_1.next_fn
        for_next_1 = t22()
        if for_next_1 != _goml_Option__i32(0) {
            var t18 int32 = int32(int64(uint64(for_next_1) - 1) - 2147483648)
            if t18 == 2 {
                break Loop_loop4
            } else {
                var t20 string = _goml_ToString_i32_to_string(t18)
                _goml_runtime_core_string_println(t20)
            }
            continue
        } else {
            break Loop_loop4
        }
    }
    var empty _goml_FnIterator__isize
    var start_1 int = 0
    var end_1 int = 0
    empty = __goml_builtin_range(start_1, end_1)
    var for_iter_2 _goml_FnIterator__isize = empty
    Loop_loop5:
    for {
        var for_next _goml_Option__isize
        var t15 func() _goml_Option__isize = for_iter_2.next_fn
        for_next = t15()
        switch for_next._tag {
        case 0:
            break Loop_loop5
        case 1:
            continue
        default:
            panic("non-exhaustive match")
        }
    }
    var t8 _goml_FnIterator__isize
    var start int = 3
    var end int = 8
    t8 = __goml_builtin_range(start, end)
    var t9 int = first_even(t8)
    var t12 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t12)
    var value string = "done"
    var t10 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t10)
    return struct{}{}
}

func _goml_Ref_i32_new(value int32) *_goml_ref_int32 {
    return ref__int32(value)
}

func _goml_Ref_i32_get(self *_goml_ref_int32) int32 {
    return ref_get__int32(self)
}

func _goml_FnIterator_i32_from_fn(next_fn func() _goml_Option__i32) _goml_FnIterator__i32 {
    return _goml_FnIterator__i32{
        next_fn: next_fn,
    }
}

func _goml_IntoIterator_FnIterator_isize_into_iter(self _goml_FnIterator__isize) _goml_FnIterator__isize {
    return self
}

func _goml_Vec_i32_new() *_goml_vec_int32 {
    return vec_new__int32()
}

func _goml_Vec_i32_push(self *_goml_vec_int32, elem int32) struct{} {
    vec_push__int32(self, elem)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_i32_string_new() *_goml_vec_Tuple2_int32_string {
    return vec_new__Tuple2_int32_string()
}

func _goml_Vec_i32_string_push(self *_goml_vec_Tuple2_int32_string, elem _goml_Tuple2_int32_string) struct{} {
    vec_push__Tuple2_int32_string(self, elem)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    return ref__int(value)
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    return ref_get__int(self)
}

func println__T_isize(value int) struct{} {
    var t0 string = __goml_builtin_int_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Vec_i32_slice(self *_goml_vec_int32, start int, end int) []int32 {
    return func(p0 *_goml_vec_int32, p1 int, p2 int) []int32 {
        var view []int32 = p0.items[p1:p2]
        if p2 > len(p0.items) {
            panic("slice bounds out of range")
        }
        return view
    }(self, start, end)
}

func __goml_builtin_range(start int, end int) _goml_FnIterator__isize {
    var current *_goml_ref_int = ref__int(start)
    var t0 closure_env_goml_builtin_range_0 = closure_env_goml_builtin_range_0{
        current: current,
        end: end,
    }
    var t1 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_goml_builtin_range_0_apply(t0)
    }
    return _goml_FnIterator__isize{
        next_fn: t1,
    }
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_string_to_string(self string) string {
    return self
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

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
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

func closure_countdown_0_apply(env closure_env_countdown_0) _goml_Option__i32 {
    var current *_goml_ref_int32 = env.current
    var value int32 = ref_get__int32(current)
    if value > 0 {
        var t1 int32 = value - 1
        ref_set__int32(current, t1)
        return _goml_Option__i32(uint64(int64(value) + 2147483648) + 1)
    } else {
        return _goml_Option__i32(0)
    }
}

func closure_goml_builtin_range_0_apply(env closure_env_goml_builtin_range_0) _goml_Option__isize {
    var current *_goml_ref_int = env.current
    var end int = env.end
    var value int = ref_get__int(current)
    if value < end {
        var t1 int = value + 1
        ref_set__int(current, t1)
        return _goml_Option__isize{
            _p0: value,
            _tag: 1,
        }
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func main() {
    main0()
}
