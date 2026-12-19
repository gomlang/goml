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

func array_set__2_int32(arr [2]int32, index int, value int32) [2]int32 {
    arr[index] = value
    return arr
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
    var current int32
    var t10 int32 = ref_get__int32(t1)
    current = t10
    var flag bool
    var t9 bool = ref_get__bool(t2)
    flag = t9
    var with_label string = "Tracker(" + t0
    var with_count_label string = with_label + ", count: "
    var t3 string
    var t8 string = __goml_builtin_int32_to_string(current)
    t3 = t8
    var with_count string = with_count_label + t3
    var with_flag_label string = with_count + ", toggled: "
    var t4 string
    var t7 string = _goml_runtime_core_bool_to_string(flag)
    t4 = t7
    var t5 string = with_flag_label + t4
    var t6 string = t5 + ")"
    return t6
}

func _goml_Describe_Record_i32_describe(self _goml_Record__i32) string {
    switch self._tag {
    case 0:
        var t0 int32 = self._p0
        var t1 string
        var t4 string = __goml_builtin_int32_to_string(t0)
        t1 = t4
        var t2 string = "Value(" + t1
        var t3 string = t2 + ")"
        return t3
    case 1:
        var t5 int32 = self._p0
        var t6 int32 = self._p1
        var t7 string
        var t13 string = __goml_builtin_int32_to_string(t5)
        t7 = t13
        var prefix string = "Pair(" + t7
        var t8 string = prefix + ", "
        var t9 string
        var t12 string = __goml_builtin_int32_to_string(t6)
        t9 = t12
        var t10 string = t8 + t9
        var t11 string = t10 + ")"
        return t11
    case 2:
        return "Empty"
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Describe_Record_string_describe(self _goml_Record__string) string {
    switch self.(type) {
    case _goml_Record__string_Value:
        var t0 string = self.(_goml_Record__string_Value)._0
        var t1 string = "Value(" + t0
        var t2 string = t1 + ")"
        return t2
    case _goml_Record__string_Pair:
        var t3 string = self.(_goml_Record__string_Pair)._0
        var t4 string = self.(_goml_Record__string_Pair)._1
        var prefix string = "Pair(" + t3
        var t5 string = prefix + ", "
        var t6 string = t5 + t4
        var t7 string = t6 + ")"
        return t7
    case _goml_Record__string_Empty:
        return "Empty"
    default:
        panic("non-exhaustive match")
    }
}

func format_total(total int32) string {
    var t0 string
    var t2 string = __goml_builtin_int32_to_string(total)
    t0 = t2
    var t1 string = "total: " + t0
    return t1
}

func increment(value int32) int32 {
    var t0 int32 = value + 1
    return t0
}

func triple(value int32) int32 {
    var t0 int32 = value * 3
    return t0
}

func gather(record _goml_Record__i32) _goml_Maybe__i32 {
    switch record._tag {
    case 0:
        var t0 int32 = record._p0
        var t1 _goml_Maybe__i32 = _goml_Maybe__i32(uint64(int64(t0) + 2147483648) + 1)
        return t1
    case 1:
        var t2 int32 = record._p1
        var t3 _goml_Maybe__i32 = _goml_Maybe__i32(uint64(int64(t2) + 2147483648) + 1)
        return t3
    case 2:
        return _goml_Maybe__i32(0)
    default:
        panic("non-exhaustive match")
    }
}

func build_counter(label string, start int32) _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0 {
    var count *_goml_ref_int32
    var t5 *_goml_ref_int32 = ref__int32(start)
    count = t5
    var toggled *_goml_ref_bool
    var value bool = false
    var t4 *_goml_ref_bool = ref__bool(value)
    toggled = t4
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
    var t3 _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0 = _goml_Tuple4_Tracker_22TFunc_i32_TFunc0_ret_Record__string_h1abe3e9af81323e8eeb0{
        _0: tracker,
        _1: snapshot,
        _2: bump,
        _3: flip,
    }
    return t3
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
    _ = results_1[t37]
    var t39 [2]int32 = results_1
    var t40 [2]int32 = array_set__2_int32(t39, t37, second_result_1)
    results_1 = t40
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
        var t36 string = "Snapshot: " + t35
        t7 = t36
    case 1:
        t7 = "Snapshot: none"
    default:
        panic("non-exhaustive match")
    }
    var t8 string
    var t34 string = __goml_builtin_int32_to_string(first_result)
    t8 = t34
    var t9 string
    var t33 string = __goml_builtin_int32_to_string(second_result)
    t9 = t33
    var pair_text string
    var t31 string = t8 + " -> "
    var t32 string = t31 + t9
    pair_text = t32
    var bool_text string
    var t30 string = _goml_runtime_core_bool_to_string(t6)
    bool_text = t30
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
    switch value != _goml_Maybe__i32(0) {
    case true:
        var t0 int32 = int32(int64(uint64(value) - 1) - 2147483648)
        var t1 string = f(t0)
        var t2 _goml_Maybe__string = _goml_Maybe__string{
            _p0: t1,
            _tag: 0,
        }
        return t2
    case false:
        return _goml_Maybe__string{
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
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

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_build_counter_snapshot_0_apply(env closure_env_build_counter_snapshot_0) _goml_Record__i32 {
    var count *_goml_ref_int32 = env.count
    var t0 int32
    var t2 int32 = ref_get__int32(count)
    t0 = t2
    var t1 _goml_Record__i32 = _goml_Record__i32{
        _p0: t0,
        _tag: 0,
    }
    return t1
}

func closure_build_counter_bump_0_apply(env closure_env_build_counter_bump_0, delta int32) _goml_Record__i32 {
    var count *_goml_ref_int32 = env.count
    var before int32
    var t6 int32 = ref_get__int32(count)
    before = t6
    var t0 int32 = before + delta
    ref_set__int32(count, t0)
    var t2 int32
    var t4 int32 = ref_get__int32(count)
    t2 = t4
    var t3 _goml_Record__i32 = _goml_Record__i32{
        _p0: before,
        _p1: t2,
        _tag: 1,
    }
    return t3
}

func closure_build_counter_flip_0_apply(env closure_env_build_counter_flip_0) _goml_Record__string {
    var toggled *_goml_ref_bool = env.toggled
    var before bool
    var t9 bool = ref_get__bool(toggled)
    before = t9
    var t0 bool = !before
    ref_set__bool(toggled, t0)
    var after bool
    var t7 bool = ref_get__bool(toggled)
    after = t7
    var t2 string
    var t6 string = _goml_runtime_core_bool_to_string(before)
    t2 = t6
    var t3 string
    var t5 string = _goml_runtime_core_bool_to_string(after)
    t3 = t5
    var t4 _goml_Record__string = _goml_Record__string_Pair{
        _0: t2,
        _1: t3,
    }
    return t4
}

func main() {
    main0()
}
