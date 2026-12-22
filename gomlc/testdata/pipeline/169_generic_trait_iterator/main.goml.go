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

type _goml_vec_string struct {
    items []string
}

func vec_new__string() *_goml_vec_string {
    return &_goml_vec_string{
        items: nil,
    }
}

func vec_push__string(vec *_goml_vec_string, elem string) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__string(vec *_goml_vec_string, index int) string {
    return vec.items[index]
}

func vec_len__string(vec *_goml_vec_string) int {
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

type _goml_Token struct {}

type _goml_Any struct {}

type _goml_Counter struct {
    current *_goml_ref_int32
    end int32
}

type _goml_FnIterator__i32 struct {
    next_fn func() _goml_Option__i32
}

type _goml_FnIterator__isize struct {
    next_fn func() _goml_Option__isize
}

type _goml_FnIterator__string struct {
    next_fn func() _goml_Option__string
}

type closure_env_main_0 struct {}

type closure_env_main_1 struct {}

type closure_env_main_2 struct {}

type closure_env_main_3 struct {}

type closure_env_std_iter_map_A_i32_B_i32_I_Counter_0 struct {
    iterator _goml_Counter
    map_fn func(int32) int32
}

type closure_env_std_iter_filter_I_FnIterator_i32_T_i32_0 struct {
    iterator _goml_FnIterator__i32
    predicate func(int32) bool
}

type closure_env_std_iter_take_I_FnIterator_i32_0 struct {
    remaining *_goml_ref_int
    iterator _goml_FnIterator__i32
}

type closure_env_std_iter_map_A_isize_B_string_I_FnIterator_isize_0 struct {
    iterator _goml_FnIterator__isize
    map_fn func(int) string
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

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func _goml_Convert_i32_Token_convert(self _goml_Token) int32 {
    return 7
}

func _goml_Convert_string_Token_convert(self _goml_Token) string {
    return "seven"
}

func main0() struct{} {
    var t0 _goml_Token = _goml_Token{}
    var t1 int32 = _goml_Convert_i32_Token_convert(t0)
    println__T_i32(t1)
    var t2 _goml_Token = _goml_Token{}
    var t3 string = _goml_Convert_string_Token_convert(t2)
    println__T_string(t3)
    var t4 _goml_Token = _goml_Token{}
    var converted int32 = convert_to__T_i32__V_Token(t4)
    println__T_i32(converted)
    var t5 string = "marked"
    println__T_string(t5)
    var t6 string = "marked"
    println__T_string(t6)
    var t7 string = "marked"
    var t49 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t49)
    var t8 _goml_Counter
    var start_2 int32 = 0
    var end_2 int32 = 8
    var t47 *_goml_ref_int32 = _goml_Ref_i32_new(start_2)
    var t48 _goml_Counter = _goml_Counter{
        current: t47,
        end: end_2,
    }
    t8 = t48
    var t9 closure_env_main_0 = closure_env_main_0{}
    var t10 func(int32) int32 = func(p0 int32) int32 {
        return closure_main_0_apply(t9, p0)
    }
    var mapped _goml_FnIterator__i32
    var t44 closure_env_std_iter_map_A_i32_B_i32_I_Counter_0 = closure_env_std_iter_map_A_i32_B_i32_I_Counter_0{
        iterator: t8,
        map_fn: t10,
    }
    var t45 func() _goml_Option__i32 = func() _goml_Option__i32 {
        return closure_std_iter_map_A_i32_B_i32_I_Counter_0_apply(t44)
    }
    mapped = _goml_FnIterator_i32_from_fn(t45)
    var t11 closure_env_main_1 = closure_env_main_1{}
    var t12 func(int32) bool = func(p0 int32) bool {
        return closure_main_1_apply(t11, p0)
    }
    var filtered _goml_FnIterator__i32
    var t41 closure_env_std_iter_filter_I_FnIterator_i32_T_i32_0 = closure_env_std_iter_filter_I_FnIterator_i32_T_i32_0{
        iterator: mapped,
        predicate: t12,
    }
    var t42 func() _goml_Option__i32 = func() _goml_Option__i32 {
        return closure_std_iter_filter_I_FnIterator_i32_T_i32_0_apply(t41)
    }
    filtered = _goml_FnIterator_i32_from_fn(t42)
    var limited _goml_FnIterator__i32
    var count int = 3
    var t36 bool = count > 0
    var t37 int
    if t36 {
        t37 = count
    } else {
        t37 = 0
    }
    var remaining *_goml_ref_int = _goml_Ref_isize_new(t37)
    var t38 closure_env_std_iter_take_I_FnIterator_i32_0 = closure_env_std_iter_take_I_FnIterator_i32_0{
        remaining: remaining,
        iterator: filtered,
    }
    var t39 func() _goml_Option__i32 = func() _goml_Option__i32 {
        return closure_std_iter_take_I_FnIterator_i32_0_apply(t38)
    }
    limited = _goml_FnIterator_i32_from_fn(t39)
    var for_iter _goml_FnIterator__i32 = limited
    Loop_loop0:
    for {
        var for_next _goml_Option__i32
        var t34 func() _goml_Option__i32 = for_iter.next_fn
        for_next = t34()
        if for_next != _goml_Option__i32(0) {
            var t31 int32 = int32(int64(uint64(for_next) - 1) - 2147483648)
            var t32 string = _goml_ToString_i32_to_string(t31)
            _goml_runtime_core_string_println(t32)
            continue
        } else {
            break Loop_loop0
        }
    }
    var t13 _goml_FnIterator__isize
    var start_1 int = 1
    var end_1 int = 5
    t13 = __goml_builtin_range(start_1, end_1)
    var t14 closure_env_main_2 = closure_env_main_2{}
    var t15 func(int, int) int = func(p0 int, p1 int) int {
        return closure_main_2_apply(t14, p0, p1)
    }
    var sum int = std_iter_fold_A_isize_I_FnIterator_isize_T_isize(t13, 0, t15)
    var t28 string = _goml_ToString_isize_to_string(sum)
    _goml_runtime_core_string_println(t28)
    var t16 _goml_FnIterator__isize
    var start int = 1
    var end int = 4
    t16 = __goml_builtin_range(start, end)
    var t17 closure_env_main_3 = closure_env_main_3{}
    var t18 func(int) string = func(p0 int) string {
        return closure_main_3_apply(t17, p0)
    }
    var t19 _goml_FnIterator__string
    var t24 closure_env_std_iter_map_A_isize_B_string_I_FnIterator_isize_0 = closure_env_std_iter_map_A_isize_B_string_I_FnIterator_isize_0{
        iterator: t16,
        map_fn: t18,
    }
    var t25 func() _goml_Option__string = func() _goml_Option__string {
        return closure_std_iter_map_A_isize_B_string_I_FnIterator_isize_0_apply(t24)
    }
    t19 = _goml_FnIterator_string_from_fn(t25)
    var texts *_goml_vec_string = std_iter_collect_I_FnIterator_string_T_string(t19)
    var for_limit int = vec_len__string(texts)
    for for_index := 0; for_index < for_limit; for_index++ {
        var for_item string = vec_get__string(texts, for_index)
        var t22 string = _goml_ToString_string_to_string(for_item)
        _goml_runtime_core_string_println(t22)
    }
    return struct{}{}
}

func _goml_Ref_i32_new(value int32) *_goml_ref_int32 {
    return ref__int32(value)
}

func _goml_Ref_i32_get(self *_goml_ref_int32) int32 {
    return ref_get__int32(self)
}

func _goml_Ref_i32_set(self *_goml_ref_int32, value int32) struct{} {
    ref_set__int32(self, value)
    return struct{}{}
}

func println__T_i32(value int32) struct{} {
    var t0 string = __goml_builtin_int32_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func convert_to__T_i32__V_Token(value _goml_Token) int32 {
    return 7
}

func std_iter_fold_A_isize_I_FnIterator_isize_T_isize(iterator _goml_FnIterator__isize, initial int, combine func(int, int) int) int {
    var accumulator int = initial
    Loop_loop0:
    for {
        var t0 _goml_Option__isize
        var t3 func() _goml_Option__isize = iterator.next_fn
        t0 = t3()
        if t0._tag == 1 {
            var t1 int = t0._p0
            accumulator = combine(accumulator, t1)
            continue
        } else {
            break Loop_loop0
        }
    }
    return accumulator
}

func std_iter_collect_I_FnIterator_string_T_string(iterator _goml_FnIterator__string) *_goml_vec_string {
    var values *_goml_vec_string = vec_new__string()
    Loop_loop0:
    for {
        var t0 _goml_Option__string
        var t3 func() _goml_Option__string = iterator.next_fn
        t0 = t3()
        if t0._tag == 1 {
            var t1 string = t0._p0
            vec_push__string(values, t1)
            continue
        } else {
            break Loop_loop0
        }
    }
    return values
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    return signed_decimal_string(t0)
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_FnIterator_i32_from_fn(next_fn func() _goml_Option__i32) _goml_FnIterator__i32 {
    return _goml_FnIterator__i32{
        next_fn: next_fn,
    }
}

func std_iter_find_I_FnIterator_i32_T_i32(iterator _goml_FnIterator__i32, predicate func(int32) bool) _goml_Option__i32 {
    Loop_loop0:
    for {
        var t0 _goml_Option__i32
        var t4 func() _goml_Option__i32 = iterator.next_fn
        t0 = t4()
        if t0 == _goml_Option__i32(0) {
            break Loop_loop0
        }
        var t1 int32 = int32(int64(uint64(t0) - 1) - 2147483648)
        if predicate(t1) {
            return _goml_Option__i32(uint64(int64(t1) + 2147483648) + 1)
        } else {
            continue
        }
    }
    return _goml_Option__i32(0)
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    return ref__int(value)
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

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func _goml_FnIterator_string_from_fn(next_fn func() _goml_Option__string) _goml_FnIterator__string {
    return _goml_FnIterator__string{
        next_fn: next_fn,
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

func closure_main_0_apply(env closure_env_main_0, value int32) int32 {
    return value * 2
}

func closure_main_1_apply(env closure_env_main_1, value int32) bool {
    return value > 4
}

func closure_main_2_apply(env closure_env_main_2, total int, value int) int {
    return total + value
}

func closure_main_3_apply(env closure_env_main_3, value int) string {
    var t0 string = __goml_builtin_int_to_string(value)
    return "v" + t0
}

func closure_std_iter_map_A_i32_B_i32_I_Counter_0_apply(env closure_env_std_iter_map_A_i32_B_i32_I_Counter_0) _goml_Option__i32 {
    var iterator _goml_Counter = env.iterator
    var map_fn func(int32) int32 = env.map_fn
    var t0 int32
    var t3 *_goml_ref_int32 = iterator.current
    var current int32 = _goml_Ref_i32_get(t3)
    var t4 int32 = iterator.end
    if current < t4 {
        var t6 *_goml_ref_int32 = iterator.current
        var t7 int32 = current + 1
        _goml_Ref_i32_set(t6, t7)
        t0 = current
    } else {
        return _goml_Option__i32(0)
    }
    var t1 int32 = map_fn(t0)
    return _goml_Option__i32(uint64(int64(t1) + 2147483648) + 1)
}

func closure_std_iter_filter_I_FnIterator_i32_T_i32_0_apply(env closure_env_std_iter_filter_I_FnIterator_i32_T_i32_0) _goml_Option__i32 {
    var iterator _goml_FnIterator__i32 = env.iterator
    var predicate func(int32) bool = env.predicate
    return std_iter_find_I_FnIterator_i32_T_i32(iterator, predicate)
}

func closure_std_iter_take_I_FnIterator_i32_0_apply(env closure_env_std_iter_take_I_FnIterator_i32_0) _goml_Option__i32 {
    var remaining *_goml_ref_int = env.remaining
    var iterator _goml_FnIterator__i32 = env.iterator
    var t0 int = ref_get__int(remaining)
    if t0 == 0 {
        return _goml_Option__i32(0)
    } else {
        var t2 int = ref_get__int(remaining)
        var t3 int = t2 - 1
        ref_set__int(remaining, t3)
        var t4 func() _goml_Option__i32 = iterator.next_fn
        return t4()
    }
}

func closure_std_iter_map_A_isize_B_string_I_FnIterator_isize_0_apply(env closure_env_std_iter_map_A_isize_B_string_I_FnIterator_isize_0) _goml_Option__string {
    var iterator _goml_FnIterator__isize = env.iterator
    var map_fn func(int) string = env.map_fn
    var t0 _goml_Option__isize
    var t4 func() _goml_Option__isize = iterator.next_fn
    t0 = t4()
    switch t0._tag {
    case 0:
        return _goml_Option__string{
            _tag: 0,
        }
    case 1:
        var t1 int = t0._p0
        var t2 string = map_fn(t1)
        return _goml_Option__string{
            _p0: t2,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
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
