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

type _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit struct {
    _0 func() int32
    _1 func() struct{}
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

type closure_env_make_counter_next_0 struct {
    cell *_goml_ref_int32
}

type closure_env_make_counter_reset_0 struct {
    cell *_goml_ref_int32
}

type _goml_Ordering uint8

func main0() struct{} {
    var counter _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit
    var cell_1 *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var t26 closure_env_make_counter_next_0 = closure_env_make_counter_next_0{
        cell: cell_1,
    }
    var next_1 func() int32 = func() int32 {
        return closure_make_counter_next_0_apply(t26)
    }
    var t27 closure_env_make_counter_reset_0 = closure_env_make_counter_reset_0{
        cell: cell_1,
    }
    var reset_1 func() struct{} = func() struct{} {
        return closure_make_counter_reset_0_apply(t27)
    }
    var t28 _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit = _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit{
        _0: next_1,
        _1: reset_1,
    }
    counter = t28
    var t0 func() int32 = counter._0
    var t1 func() struct{} = counter._1
    var first int32 = t0()
    var second int32 = t0()
    t1()
    var third int32 = t0()
    var new_counter _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit
    var cell *_goml_ref_int32 = _goml_Ref_i32_new(0)
    var t23 closure_env_make_counter_next_0 = closure_env_make_counter_next_0{
        cell: cell,
    }
    var next func() int32 = func() int32 {
        return closure_make_counter_next_0_apply(t23)
    }
    var t24 closure_env_make_counter_reset_0 = closure_env_make_counter_reset_0{
        cell: cell,
    }
    var reset func() struct{} = func() struct{} {
        return closure_make_counter_reset_0_apply(t24)
    }
    var t25 _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit = _goml_Tuple2_16TFunc0_ret_int32_TFunc0_ret_unit{
        _0: next,
        _1: reset,
    }
    new_counter = t25
    var t3 func() int32 = new_counter._0
    var fourth int32 = t3()
    var t4 string
    var t22 string = __goml_builtin_int32_to_string(first)
    t4 = t22
    var t20 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t20)
    var t6 string
    var t19 string = __goml_builtin_int32_to_string(second)
    t6 = t19
    var t17 string = _goml_ToString_string_to_string(t6)
    _goml_runtime_core_string_println(t17)
    var t8 string
    var t16 string = __goml_builtin_int32_to_string(third)
    t8 = t16
    var t14 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t14)
    var t10 string
    var t13 string = __goml_builtin_int32_to_string(fourth)
    t10 = t13
    var t11 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t11)
    return struct{}{}
}

func _goml_Ref_i32_new(value int32) *_goml_ref_int32 {
    var t0 *_goml_ref_int32 = ref__int32(value)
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

func closure_make_counter_next_0_apply(env closure_env_make_counter_next_0) int32 {
    var cell *_goml_ref_int32 = env.cell
    var t0 int32
    var t2 int32 = ref_get__int32(cell)
    t0 = t2
    var next int32 = t0 + 1
    ref_set__int32(cell, next)
    return next
}

func closure_make_counter_reset_0_apply(env closure_env_make_counter_reset_0) struct{} {
    var cell *_goml_ref_int32 = env.cell
    var value int32 = 0
    ref_set__int32(cell, value)
    return struct{}{}
}

func main() {
    main0()
}
