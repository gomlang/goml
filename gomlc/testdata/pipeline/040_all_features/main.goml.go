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

func array_get__2_TFunc1_int32_ret_int32(arr [2]func(int32) int32, index int) func(int32) int32 {
    return arr[index]
}

func array_get__2_int32(arr [2]int32, index int) int32 {
    return arr[index]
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

type _goml_Tuple2_string_string struct {
    _0 string
    _1 string
}

type _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0 struct {
    _0 _goml_Tracker
    _1 func() _goml_Record__i32
    _2 func(int32) _goml_Record__i32
    _3 func() _goml_Record__string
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

type _goml_Tracker struct {
    label string
    count *_goml_ref_int32
    toggled *_goml_ref_bool
}

type closure_env_build_counter_snapshot_0 struct {
    count *_goml_ref_int32
}

type closure_env_build_counter_bump_0 struct {
    count *_goml_ref_int32
}

type closure_env_build_counter_flip_0 struct {
    toggled *_goml_ref_bool
}

type _goml_Ordering uint8

type _goml_Record__i32 struct {
    _p0 int32
    _p1 int32
    _tag uint8
}

type _goml_Record__string interface {
    isRecord__string()
}

type _goml_Record__string_Value struct {
    _0 string
}

func (_ _goml_Record__string_Value) isRecord__string() {}

type _goml_Record__string_Pair struct {
    _0 string
    _1 string
}

func (_ _goml_Record__string_Pair) isRecord__string() {}

type _goml_Record__string_Empty struct {}

func (_ _goml_Record__string_Empty) isRecord__string() {}

type _goml_Maybe__i32 uint64

type _goml_Maybe__string struct {
    _p0 string
    _tag uint8
}

func _goml_Describe_Tracker_describe(self _goml_Tracker) string {
    var t0 string = self.label
    var t1 *_goml_ref_int32 = self.count
    var t2 *_goml_ref_bool = self.toggled
    var current int32 = ref_get__int32(t1)
    var flag bool = ref_get__bool(t2)
    var with_count_label string = "Tracker(" + t0 + ", count: "
    var t3 string = __goml_builtin_int32_to_string(current)
    var with_flag_label string = with_count_label + t3 + ", toggled: "
    var t4 string = _goml_runtime_core_bool_to_string(flag)
    return with_flag_label + t4 + ")"
}

func _goml_Describe_Record_i32_describe(self _goml_Record__i32) string {
    switch self._tag {
    case 0:
        var t0 int32 = self._p0
        var t1 string = __goml_builtin_int32_to_string(t0)
        return "Value(" + t1 + ")"
    case 1:
        var t5 int32 = self._p0
        var t6 int32 = self._p1
        var t7 string = __goml_builtin_int32_to_string(t5)
        var t8 string = "Pair(" + t7 + ", "
        var t9 string = __goml_builtin_int32_to_string(t6)
        return t8 + t9 + ")"
    case 2:
        return "Empty"
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Describe_Record_string_describe(self _goml_Record__string) string {
    switch matched := self.(type) {
    case _goml_Record__string_Value:
        var t0 string = matched._0
        return "Value(" + t0 + ")"
    case _goml_Record__string_Pair:
        var t3 string = matched._0
        var t4 string = matched._1
        return "Pair(" + t3 + ", " + t4 + ")"
    case _goml_Record__string_Empty:
        return "Empty"
    default:
        panic("non-exhaustive match")
    }
}

func format_total(total int32) string {
    var t0 string = __goml_builtin_int32_to_string(total)
    return "total: " + t0
}

func increment(value int32) int32 {
    return value + 1
}

func triple(value int32) int32 {
    return value * 3
}

func gather(record _goml_Record__i32) _goml_Maybe__i32 {
    switch record._tag {
    case 0:
        var t0 int32 = record._p0
        return _goml_Maybe__i32(uint64(int64(t0) + 2147483648) + 1)
    case 1:
        var t2 int32 = record._p1
        return _goml_Maybe__i32(uint64(int64(t2) + 2147483648) + 1)
    case 2:
        return _goml_Maybe__i32(0)
    default:
        panic("non-exhaustive match")
    }
}

func build_counter(label string, start int32) _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0 {
    var count *_goml_ref_int32 = ref__int32(start)
    var toggled *_goml_ref_bool
    var value bool = false
    toggled = ref__bool(value)
    var tracker _goml_Tracker = _goml_Tracker{
        label: label,
        count: count,
        toggled: toggled,
    }
    var t0 closure_env_build_counter_snapshot_0 = closure_env_build_counter_snapshot_0{
        count: count,
    }
    var snapshot func() _goml_Record__i32 = func() _goml_Record__i32 {
        return closure_build_counter_snapshot_0_apply(t0)
    }
    var t1 closure_env_build_counter_bump_0 = closure_env_build_counter_bump_0{
        count: count,
    }
    var bump func(int32) _goml_Record__i32 = func(p0 int32) _goml_Record__i32 {
        return closure_build_counter_bump_0_apply(t1, p0)
    }
    var t2 closure_env_build_counter_flip_0 = closure_env_build_counter_flip_0{
        toggled: toggled,
    }
    var flip func() _goml_Record__string = func() _goml_Record__string {
        return closure_build_counter_flip_0_apply(t2)
    }
    return _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0{
        _0: tracker,
        _1: snapshot,
        _2: bump,
        _3: flip,
    }
}

func main0() struct{} {
    var t0 _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0 = build_counter("goml", 2)
    var t1 _goml_Tracker = t0._0
    var t2 func() _goml_Record__i32 = t0._1
    var t3 func(int32) _goml_Record__i32 = t0._2
    var t4 func() _goml_Record__string = t0._3
    var tracker_info string = _goml_Describe_Tracker_describe(t1)
    var first_record _goml_Record__i32 = t2()
    var bumped_record _goml_Record__i32 = t3(5)
    var flipped_record _goml_Record__string = t4()
    var maybe_first _goml_Maybe__i32 = gather(first_record)
    var maybe_second _goml_Maybe__i32 = gather(bumped_record)
    var chosen _goml_Maybe__i32 = choose_T_Maybe_i32(true, maybe_second, maybe_first)
    var stringified _goml_Maybe__string = map_maybe__T_i32__U_string(chosen, format_total)
    var transforms [2]func(int32) int32 = [2]func(int32) int32{increment, triple}
    var results [2]int32
    var value int32 = 4
    var first func(int32) int32 = array_get__2_TFunc1_int32_ret_int32(transforms, 0)
    var second func(int32) int32 = array_get__2_TFunc1_int32_ret_int32(transforms, 1)
    var first_result_1 int32 = first(value)
    var second_result_1 int32 = second(first_result_1)
    var results_1 [2]int32 = [2]int32{first_result_1, value}
    var t37 int = 1
    results_1[t37] = second_result_1
    results = results_1
    var first_result int32 = array_get__2_int32(results, 0)
    var second_result int32 = array_get__2_int32(results, 1)
    var t5 bool = first_result < second_result
    var t6 bool
    if t5 {
        t6 = true
    } else {
        t6 = false
    }
    var first_text string = _goml_Describe_Record_i32_describe(first_record)
    var bumped_text string = _goml_Describe_Record_i32_describe(bumped_record)
    var flipped_text string = _goml_Describe_Record_string_describe(flipped_record)
    var t7 string
    switch stringified._tag {
    case 0:
        var t35 string = stringified._p0
        t7 = "Snapshot: " + t35
    case 1:
        t7 = "Snapshot: none"
    default:
        panic("non-exhaustive match")
    }
    var t8 string = __goml_builtin_int32_to_string(first_result)
    var t9 string = __goml_builtin_int32_to_string(second_result)
    var pair_text string = t8 + " -> " + t9
    var bool_text string = _goml_runtime_core_bool_to_string(t6)
    var t28 string = _goml_ToString_string_to_string(tracker_info)
    _goml_runtime_core_string_println(t28)
    var t26 string = _goml_ToString_string_to_string(first_text)
    _goml_runtime_core_string_println(t26)
    var t24 string = _goml_ToString_string_to_string(bumped_text)
    _goml_runtime_core_string_println(t24)
    var t22 string = _goml_ToString_string_to_string(flipped_text)
    _goml_runtime_core_string_println(t22)
    var t20 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t20)
    var t18 string = _goml_ToString_string_to_string(pair_text)
    _goml_runtime_core_string_println(t18)
    var t16 string = _goml_ToString_string_to_string(bool_text)
    _goml_runtime_core_string_println(t16)
    return struct{}{}
}

func choose_T_Maybe_i32(flag bool, when_true _goml_Maybe__i32, when_false _goml_Maybe__i32) _goml_Maybe__i32 {
    if flag {
        return when_true
    } else {
        return when_false
    }
}

func map_maybe__T_i32__U_string(value _goml_Maybe__i32, f func(int32) string) _goml_Maybe__string {
    if value != _goml_Maybe__i32(0) {
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        var t1 string = f(t0)
        return _goml_Maybe__string{
            _p0: t1,
            _tag: 0,
        }
    } else {
        return _goml_Maybe__string{
            _tag: 1,
        }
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

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_build_counter_snapshot_0_apply(env closure_env_build_counter_snapshot_0) _goml_Record__i32 {
    var count *_goml_ref_int32 = env.count
    var t0 int32 = ref_get__int32(count)
    return _goml_Record__i32{
        _p0: t0,
        _tag: 0,
    }
}

func closure_build_counter_bump_0_apply(env closure_env_build_counter_bump_0, delta int32) _goml_Record__i32 {
    var count *_goml_ref_int32 = env.count
    var before int32 = ref_get__int32(count)
    var t0 int32 = before + delta
    ref_set__int32(count, t0)
    var t2 int32 = ref_get__int32(count)
    return _goml_Record__i32{
        _p0: before,
        _p1: t2,
        _tag: 1,
    }
}

func closure_build_counter_flip_0_apply(env closure_env_build_counter_flip_0) _goml_Record__string {
    var toggled *_goml_ref_bool = env.toggled
    var before bool = ref_get__bool(toggled)
    var t0 bool = !before
    ref_set__bool(toggled, t0)
    var after bool = ref_get__bool(toggled)
    var t2 string = _goml_runtime_core_bool_to_string(before)
    var t3 string = _goml_runtime_core_bool_to_string(after)
    return _goml_Record__string_Pair{
        _0: t2,
        _1: t3,
    }
}

func main() {
    main0()
}
