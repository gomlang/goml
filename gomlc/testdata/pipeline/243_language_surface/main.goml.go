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

type _goml_vec_int struct {
    items []int
}

func vec_new__int() *_goml_vec_int {
    return &_goml_vec_int{
        items: nil,
    }
}

func vec_push__int(vec *_goml_vec_int, elem int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_len__int(vec *_goml_vec_int) int {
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

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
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

type _goml_NumberSource struct {
    value int
}

type closure_env_labeled_cleanup_0 struct {}

type closure_env_labeled_cleanup_1 struct {}

type closure_env_increment_0 struct {
    captured *_goml_ref_int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type dyn__Source_of_Item_is_isize_vtable struct {
    _goml_Source__get func(any) int
}

type dyn__Source_of_Item_is_isize struct {
    data any
    vtable *dyn__Source_of_Item_is_isize_vtable
}

func dyn__Source_of_Item_is_isize__wrap__NumberSource__Source_get(self any) int {
    return _goml_Source_NumberSource_get(self.(_goml_NumberSource))
}

func dyn__Source_of_Item_is_isize__vtable__NumberSource() *dyn__Source_of_Item_is_isize_vtable {
    return &dyn__Source_of_Item_is_isize_vtable{
        _goml_Source__get: dyn__Source_of_Item_is_isize__wrap__NumberSource__Source_get,
    }
}

func _goml_Source_NumberSource_get(self _goml_NumberSource) int {
    var t0 int = self.value
    return t0
}

func labeled_cleanup() struct{} {
    var _goml_defer_stack _goml_defer_state
    defer _goml_defer_drain(&_goml_defer_stack)
    var t0 closure_env_labeled_cleanup_0 = closure_env_labeled_cleanup_0{}
    var t1 func() struct{} = func() struct{} {
        return closure_labeled_cleanup_0_apply(t0)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t1)
    var t2 closure_env_labeled_cleanup_1 = closure_env_labeled_cleanup_1{}
    var t3 func() struct{} = func() struct{} {
        return closure_labeled_cleanup_1_apply(t2)
    }
    _goml_runtime_core_defer_push(&_goml_defer_stack, t3)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    _goml_runtime_core_defer_pop(&_goml_defer_stack)
    return struct{}{}
}

func main0() struct{} {
    var t0 _goml_NumberSource = _goml_NumberSource{
        value: 11,
    }
    var t1 dyn__Source_of_Item_is_isize = dyn__Source_of_Item_is_isize{
        data: t0,
        vtable: dyn__Source_of_Item_is_isize__vtable__NumberSource(),
    }
    var t2 int
    var t67 int = t1.vtable._goml_Source__get(t1.data)
    t2 = t67
    var t65 string = _goml_ToString_isize_to_string(t2)
    _goml_runtime_core_string_println(t65)
    var t3 int = 1
    var t4 int = 2
    var index int = t3
    var compound_old int = index
    var t5 int = compound_old + t4
    index = t5
    var t63 string = _goml_ToString_isize_to_string(index)
    _goml_runtime_core_string_println(t63)
    var t7 int = 3
    var captured *_goml_ref_int = ref__int(t7)
    var t8 closure_env_increment_0 = closure_env_increment_0{
        captured: captured,
    }
    var increment func() struct{} = func() struct{} {
        return closure_increment_0_apply(t8)
    }
    increment()
    var t9 int = ref_get__int(captured)
    var t61 string = _goml_ToString_isize_to_string(t9)
    _goml_runtime_core_string_println(t61)
    var t56 int = 4
    var count int = t56
    var compound_old_5 int = count
    var compound_value_2 int = 1
    var t57 int = compound_old_5 + compound_value_2
    count = t57
    var t59 string = _goml_ToString_isize_to_string(count)
    _goml_runtime_core_string_println(t59)
    var values *_goml_vec_int
    var t55 *_goml_vec_int = vec_new__int()
    values = t55
    var elem int = 6
    vec_push__int(values, elem)
    var for_limit int = vec_len__int(values)
    var for_index int = 0
    Loop_loop0:
    for {
        var t48 bool = for_index < for_limit
        if t48 {
            var for_item_2 int = vec_get__int(values, for_index)
            var t49 int = for_index + 1
            for_index = t49
            var item int = for_item_2
            var compound_old_4 int = item
            var compound_value_1 int = 1
            var t50 int = compound_old_4 + compound_value_1
            item = t50
            var t52 string = _goml_ToString_isize_to_string(item)
            _goml_runtime_core_string_println(t52)
            continue
        } else {
            break Loop_loop0
        }
    }
    var tuple _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: 8,
        _1: 9,
    }
    var compound_old_1 int = tuple._0
    var value_1 int = 1
    var place_parent _goml_Tuple2_int_int = tuple
    var t10 int = compound_old_1 + value_1
    var t11 int = place_parent._1
    var t12 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: t10,
        _1: t11,
    }
    tuple = t12
    var compound_old_2 int = tuple._1
    var value_2 int = 1
    var t14 int = tuple._0
    var t15 int = compound_old_2 + value_2
    var t16 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: t14,
        _1: t15,
    }
    tuple = t16
    var t18 int = tuple._0
    var t19 int = tuple._1
    var t20 int = t18 + t19
    var t46 string = _goml_ToString_isize_to_string(t20)
    _goml_runtime_core_string_println(t46)
    var steps int = 0
    Loop_loop1:
    for {
        var t43 bool = steps < 3
        if t43 {
            var compound_old_3 int = steps
            var compound_value int = 1
            var t44 int = compound_old_3 + compound_value
            steps = t44
            continue
        } else {
            break Loop_loop1
        }
    }
    var t41 string = _goml_ToString_isize_to_string(steps)
    _goml_runtime_core_string_println(t41)
    var seen *_goml_ref_int
    var value int = 0
    var t40 *_goml_ref_int = ref__int(value)
    seen = t40
    var for_index_1 int = 0
    var for_limit_1 int = 3
    Loop_loop2:
    for {
        var t29 bool = for_index_1 < for_limit_1
        if t29 {
            var for_item int = for_index_1
            var t30 int = for_index_1 + 1
            for_index_1 = t30
            var for_index_2 int = 0
            var for_limit_2 int = 3
            var t31 bool = for_item == 1
            Loop_loop3:
            for {
                var t32 bool = for_index_2 < for_limit_2
                if t32 {
                    var for_item_1 int = for_index_2
                    var t33 int = for_index_2 + 1
                    for_index_2 = t33
                    var t34 int
                    var t39 int = ref_get__int(seen)
                    t34 = t39
                    var t35 int = t34 + 1
                    ref_set__int(seen, t35)
                    var t36 bool
                    if t31 {
                        var t37 bool = for_item_1 == 1
                        t36 = t37
                    } else {
                        t36 = false
                    }
                    if t36 {
                        var t21 int
                        var t28 int = ref_get__int(seen)
                        t21 = t28
                        var t26 string = _goml_ToString_isize_to_string(t21)
                        _goml_runtime_core_string_println(t26)
                        var t22 int
                        t22 = 42
                        var t24 string = _goml_ToString_isize_to_string(t22)
                        _goml_runtime_core_string_println(t24)
                        labeled_cleanup()
                        return struct{}{}
                    } else {
                        continue
                    }
                } else {
                    break Loop_loop3
                }
            }
            continue
        } else {
            break Loop_loop2
        }
    }
    var t21 int
    var t28 int = ref_get__int(seen)
    t21 = t28
    var t26 string = _goml_ToString_isize_to_string(t21)
    _goml_runtime_core_string_println(t26)
    var t22 int
    t22 = 42
    var t24 string = _goml_ToString_isize_to_string(t22)
    _goml_runtime_core_string_println(t24)
    labeled_cleanup()
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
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

func closure_labeled_cleanup_0_apply(env closure_env_labeled_cleanup_0) struct{} {
    var value string = "outer cleanup"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_labeled_cleanup_1_apply(env closure_env_labeled_cleanup_1) struct{} {
    var value string = "inner cleanup"
    var t0 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func closure_increment_0_apply(env closure_env_increment_0) struct{} {
    var captured *_goml_ref_int = env.captured
    var compound_old int = ref_get__int(captured)
    var compound_value int = 1
    var t0 int = compound_old + compound_value
    ref_set__int(captured, t0)
    return struct{}{}
}

func main() {
    main0()
}
