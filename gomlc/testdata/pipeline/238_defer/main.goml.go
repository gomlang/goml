package main

import (
    _goml_os "os"
)

type _goml_defer_state struct {
    actions []func() struct{}
}

func _goml_defer_take(stack *_goml_defer_state) func() struct{} {
    var index int = len(stack.actions) - 1
    var action func() struct{} = stack.actions[index]
    stack.actions[index] = nil
    stack.actions = stack.actions[0:index]
    return action
}

func _goml_defer_drain(stack *_goml_defer_state) {
    if len(stack.actions) != 0 {
        var action func() struct{} = _goml_defer_take(stack)
        defer _goml_defer_drain(stack)
        action()
    }
}

func _goml_runtime_core_defer_push(stack *_goml_defer_state, action func() struct{}) struct{} {
    stack.actions = append(stack.actions, action)
    return struct{}{}
}

func _goml_runtime_core_defer_pop(stack *_goml_defer_state) struct{} {
    var action func() struct{} = _goml_defer_take(stack)
    return action()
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

type _goml_ref_string struct {
    value string
}

func ref__string(value string) *_goml_ref_string {
    return &_goml_ref_string{
        value: value,
    }
}

func ref_get__string(reference *_goml_ref_string) string {
    return reference.value
}

func ref_set__string(reference *_goml_ref_string, value string) struct{} {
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

type closure_env_early_return_0 struct {}

type closure_env_early_return_1 struct {}

type closure_env_maybe_0 struct {}

type closure_env_loop_cleanup_0 struct {
    current int
}

type closure_env_observed_at_exit_0 struct {
    value *_goml_ref_string
}

type closure_env_pattern_cleanup_0 struct {}

type closure_env_closure_cleanup_0 struct {}

type closure_env_closure_cleanup_run_1 struct {}

type closure_env_closure_cleanup_run_0 struct {}

type closure_env_main_0 struct {}

type closure_env_main_1 struct {}

type closure_env_main_2 struct {}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func early_return() int {
    var _goml_defer_stack _goml_defer_state
    defer _goml_defer_drain(&_goml_defer_stack)
    var t0 closure_env_early_return_0 = closure_env_early_return_0{}
    var t1 func() struct{} = func() struct{} {
        return closure_early_return_0_apply(t0)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t1)
    var t2 closure_env_early_return_1 = closure_env_early_return_1{}
    var t3 func() struct{} = func() struct{} {
        return closure_early_return_1_apply(t2)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t3)
    var defer_return int = 7
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    return defer_return
}

func loop_cleanup() struct{} {
    var _goml_defer_stack _goml_defer_state
    defer _goml_defer_drain(&_goml_defer_stack)
    var index *_goml_ref_int
    var value int = 0
    var t10 *_goml_ref_int = ref__int(value)
    index = t10
    Loop_loop0:
    for {
        var t0 int
        var t9 int = ref_get__int(index)
        t0 = t9
        var t1 bool = t0 < 3
        if t1 {
            var current int
            var t8 int = ref_get__int(index)
            current = t8
            var t2 closure_env_loop_cleanup_0 = closure_env_loop_cleanup_0{
                current: current,
            }
            var t3 func() struct{} = func() struct{} {
                return closure_loop_cleanup_0_apply(t2)
            }
            _goml_runtime_core_defer_push(&_goml_defer_stack, t3)
            var t4 int = current + 1
            ref_set__int(index, t4)
            var t5 bool = current == 0
            Shared_k0:
            for {
                if t5 {
                    _goml_runtime_core_defer_pop(&_goml_defer_stack)
                    continue Loop_loop0
                } else {
                    var t6 bool = current == 1
                    if t6 {
                        _goml_runtime_core_defer_pop(&_goml_defer_stack)
                        break Loop_loop0
                    } else {
                        break Shared_k0
                    }
                }
            }
            _goml_runtime_core_defer_pop(&_goml_defer_stack)
            continue
        } else {
            break Loop_loop0
        }
    }
    return struct{}{}
}

func pattern_cleanup(value _goml_Option__isize) int {
    var _goml_defer_stack _goml_defer_state
    defer _goml_defer_drain(&_goml_defer_stack)
    var t0 closure_env_pattern_cleanup_0 = closure_env_pattern_cleanup_0{}
    var t1 func() struct{} = func() struct{} {
        return closure_pattern_cleanup_0_apply(t0)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t1)
    switch value._tag {
    case 1:
        var t2 int = value._p0
        var t3 int = 2
        var defer_tast_result int = t2 + t3
        _goml_runtime_core_defer_pop(&_goml_defer_stack)
        return defer_tast_result
    default:
        var defer_return int = 0
        _goml_runtime_core_defer_pop(&_goml_defer_stack)
        return defer_return
    }
}

func main0() struct{} {
    var _goml_defer_stack _goml_defer_state
    defer _goml_defer_drain(&_goml_defer_stack)
    var t0 closure_env_main_0 = closure_env_main_0{}
    var t1 func() struct{} = func() struct{} {
        return closure_main_0_apply(t0)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t1)
    var t2 closure_env_main_1 = closure_env_main_1{}
    var t3 func() struct{} = func() struct{} {
        return closure_main_1_apply(t2)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t3)
    var t4 closure_env_main_2 = closure_env_main_2{}
    var t5 func() struct{} = func() struct{} {
        return closure_main_2_apply(t4)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t5)
    println__T_string("body")
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    var t6 int = early_return()
    var t7 string
    var t39 string = __goml_builtin_int_to_string(t6)
    t7 = t39
    var t37 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t37)
    var t32 closure_env_maybe_0 = closure_env_maybe_0{}
    var t33 func() struct{} = func() struct{} {
        return closure_maybe_0_apply(t32)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t33)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    loop_cleanup()
    var value *_goml_ref_string = _goml_Ref_string_new("before")
    var t27 closure_env_observed_at_exit_0 = closure_env_observed_at_exit_0{
        value: value,
    }
    var t28 func() struct{} = func() struct{} {
        return closure_observed_at_exit_0_apply(t27)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t28)
    _goml_Ref_string_set(value, "after")
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    var t9 _goml_Option__isize = _goml_Option__isize{
        _p0: 3,
        _tag: 1,
    }
    var t10 int = pattern_cleanup(t9)
    var t11 string
    var t26 string = __goml_builtin_int_to_string(t10)
    t11 = t26
    var t24 string = _goml_ToString_string_to_string(t11)
    _goml_runtime_core_string_println(t24)
    var t12 int = pattern_cleanup(_goml_Option__isize{
        _tag: 0,
    })
    var t13 string
    var t23 string = __goml_builtin_int_to_string(t12)
    t13 = t23
    var t21 string = _goml_ToString_string_to_string(t13)
    _goml_runtime_core_string_println(t21)
    var t14 closure_env_closure_cleanup_0 = closure_env_closure_cleanup_0{}
    var t15 func() struct{} = func() struct{} {
        return closure_closure_cleanup_0_apply(t14)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t15)
    var t17 closure_env_closure_cleanup_run_0 = closure_env_closure_cleanup_run_0{}
    var run func() struct{} = func() struct{} {
        return closure_closure_cleanup_run_0_apply(t17)
    }
    run()
    println__T_string("closure:after")
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Ref_string_new(value string) *_goml_ref_string {
    var t0 *_goml_ref_string = ref__string(value)
    return t0
}

func _goml_Ref_string_set(self *_goml_ref_string, value string) struct{} {
    ref_set__string(self, value)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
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

func closure_early_return_0_apply(env closure_env_early_return_0) struct{} {
    var value string = "return:outer"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_early_return_1_apply(env closure_env_early_return_1) struct{} {
    var value string = "return:inner"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_maybe_0_apply(env closure_env_maybe_0) struct{} {
    var value string = "try:cleanup"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_loop_cleanup_0_apply(env closure_env_loop_cleanup_0) struct{} {
    var current int = env.current
    var t0 string
    var t4 string = __goml_builtin_int_to_string(current)
    t0 = t4
    var t1 string = "loop:" + t0
    var t2 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func closure_observed_at_exit_0_apply(env closure_env_observed_at_exit_0) struct{} {
    var value *_goml_ref_string = env.value
    var t0 string
    var t4 string = ref_get__string(value)
    t0 = t4
    var t1 string = "observed:" + t0
    var t2 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func closure_pattern_cleanup_0_apply(env closure_env_pattern_cleanup_0) struct{} {
    var value string = "pattern:cleanup"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_closure_cleanup_0_apply(env closure_env_closure_cleanup_0) struct{} {
    var value string = "closure:outer"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_closure_cleanup_run_1_apply(env closure_env_closure_cleanup_run_1) struct{} {
    var value string = "closure:inner"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_closure_cleanup_run_0_apply(env closure_env_closure_cleanup_run_0) struct{} {
    var _goml_defer_stack _goml_defer_state
    defer _goml_defer_drain(&_goml_defer_stack)
    var t0 closure_env_closure_cleanup_run_1 = closure_env_closure_cleanup_run_1{}
    var t1 func() struct{} = func() struct{} {
        return closure_closure_cleanup_run_1_apply(t0)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t1)
    var value string = "closure:body"
    var t2 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t2)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    return struct{}{}
}

func closure_main_0_apply(env closure_env_main_0) struct{} {
    var value string = "main:first"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_main_1_apply(env closure_env_main_1) struct{} {
    var value string = "main:second"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_main_2_apply(env closure_env_main_2) struct{} {
    var value string = "block"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func main() {
    main0()
}
