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

func array_get__16_int(arr [16]int, index int) int {
    return arr[index]
}

type _goml_vec_Outer struct {
    items []_goml_Outer
}

func vec_get__Outer(vec *_goml_vec_Outer, index int) _goml_Outer {
    return vec.items[index]
}

func vec_set__Outer(vec *_goml_vec_Outer, index int, value _goml_Outer) struct{} {
    vec.items[index] = value
    return struct{}{}
}

type _goml_vec_TFunc0_ret_int struct {
    items []func() int
}

func vec_new__TFunc0_ret_int() *_goml_vec_TFunc0_ret_int {
    return &_goml_vec_TFunc0_ret_int{
        items: nil,
    }
}

func vec_push__TFunc0_ret_int(vec *_goml_vec_TFunc0_ret_int, elem func() int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__TFunc0_ret_int(vec *_goml_vec_TFunc0_ret_int, index int) func() int {
    return vec.items[index]
}

func vec_len__TFunc0_ret_int(vec *_goml_vec_TFunc0_ret_int) int {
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

type _goml_ref_Outer struct {
    value _goml_Outer
}

func ref__Outer(value _goml_Outer) *_goml_ref_Outer {
    return &_goml_ref_Outer{
        value: value,
    }
}

func ref_get__Outer(reference *_goml_ref_Outer) _goml_Outer {
    return reference.value
}

func ref_set__Outer(reference *_goml_ref_Outer, value _goml_Outer) struct{} {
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

type _goml_Large struct {
    values [16]int
    shared *_goml_ref_int
}

type _goml_Outer struct {
    inner _goml_Large
}

type closure_env_captured_0 struct {
    field _goml_Large
}

type closure_env_main_0 struct {
    value _goml_Large
}

type _goml_Ordering uint8

func make_(value int) _goml_Outer {
    var t0 [16]int = func(value int) [16]int {
        var result [16]int
        for index := range result {
            result[index] = value
        }
        return result
    }(value)
    var t1 *_goml_ref_int
    var t4 *_goml_ref_int = ref__int(value)
    t1 = t4
    var t2 _goml_Large = _goml_Large{
        values: t0,
        shared: t1,
    }
    var t3 _goml_Outer = _goml_Outer{
        inner: t2,
    }
    return t3
}

func read(value *_goml_Large) int {
    var t0 *[16]int = &(*value).values
    var t1 int = array_get__16_int(*t0, 0)
    var t2 *[16]int = &(*value).values
    var t3 int = array_get__16_int(*t2, 15)
    var t4 int = t1 + t3
    var t5 *_goml_ref_int = (*value).shared
    var t6 int
    var t8 int = ref_get__int(t5)
    t6 = t8
    var t7 int = t4 + t6
    return t7
}

func replace(value *_goml_Large, next *_goml_Large) int {
    var local _goml_Large
    local = *next
    var t0 [16]int = local.values
    var t1 int = array_get__16_int(t0, 0)
    var t2 [16]int = local.values
    var t3 int = array_get__16_int(t2, 15)
    var t4 int = t1 + t3
    var t5 *_goml_ref_int = local.shared
    var t6 int = _goml_Ref_isize_get(t5)
    var t7 int = t4 + t6
    return t7
}

func returned(value *_goml_Outer) _goml_Large {
    var t0 *_goml_Large = &(*value).inner
    return *t0
}

func captured(value *_goml_Outer) func() int {
    var field *_goml_Large = &(*value).inner
    var t0 closure_env_captured_0 = closure_env_captured_0{
        field: *field,
    }
    var t1 func() int = func() int {
        return closure_captured_0_apply(t0)
    }
    return t1
}

func main0() struct{} {
    var first _goml_Outer = make_(1)
    var field *_goml_Large = &first.inner
    var t0 *_goml_ref_int = (*field).shared
    _goml_Ref_isize_set(t0, 3)
    var t1 *_goml_Large = &first.inner
    var t2 int = read(t1)
    println__T_isize(t2)
    var t3 _goml_Outer = make_(2)
    var t4 *_goml_Large = &t3.inner
    var t5 int = replace(field, t4)
    println__T_isize(t5)
    var t6 int = read(field)
    println__T_isize(t6)
    var t7 _goml_Large = returned(&first)
    var t8 int = read(&t7)
    println__T_isize(t8)
    var t9 func() int = captured(&first)
    var t10 int = t9()
    println__T_isize(t10)
    var current _goml_Outer = make_(4)
    var snapshot _goml_Large = current.inner
    var t11 _goml_Outer = make_(5)
    current = t11
    var t12 int = read(&snapshot)
    println__T_isize(t12)
    var t13 _goml_Large = current.inner
    var t14 int = read(&t13)
    println__T_isize(t14)
    var t15 _goml_Outer = make_(6)
    var cell *_goml_ref_Outer = _goml_Ref_Outer_new(&t15)
    var t16 _goml_Outer = _goml_Ref_Outer_get(cell)
    var from_ref *_goml_Large = &t16.inner
    var t17 _goml_Outer = make_(7)
    _goml_Ref_Outer_set(cell, &t17)
    var t18 int = read(from_ref)
    println__T_isize(t18)
    var t19 _goml_Outer = _goml_Ref_Outer_get(cell)
    var t20 *_goml_Large = &t19.inner
    var t21 int = read(t20)
    println__T_isize(t21)
    var t22 _goml_Outer = make_(8)
    var t23 _goml_Outer = make_(9)
    var t24 [2]_goml_Outer = [2]_goml_Outer{t22, t23}
    var values *_goml_vec_Outer = func(values [2]_goml_Outer) *_goml_vec_Outer {
        var storage struct {
            vector _goml_vec_Outer
            values [2]_goml_Outer
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t24)
    var t25 _goml_Outer = vec_get__Outer(values, 0)
    var from_vector *_goml_Large = &t25.inner
    var index int = 0
    vec_get__Outer(values, index)
    var value_2 _goml_Outer = make_(10)
    vec_set__Outer(values, index, value_2)
    var t27 int = read(from_vector)
    println__T_isize(t27)
    var t28 _goml_Outer = vec_get__Outer(values, 0)
    var t29 *_goml_Large = &t28.inner
    var t30 int = read(t29)
    println__T_isize(t30)
    var closures *_goml_vec_TFunc0_ret_int
    var t85 *_goml_vec_TFunc0_ret_int = vec_new__TFunc0_ret_int()
    closures = t85
    var for_index int = 0
    var for_limit int = 3
    Loop_loop0:
    for {
        var t76 bool = for_index < for_limit
        if t76 {
            var for_item_2 int = for_index
            var t77 int = for_index + 1
            for_index = t77
            var t81 [16]int = func(value int) [16]int {
                var result [16]int
                for index := range result {
                    result[index] = value
                }
                return result
            }(for_item_2)
            var t82 *_goml_ref_int = _goml_Ref_isize_new(for_item_2)
            var t83 _goml_Large = _goml_Large{
                values: t81,
                shared: t82,
            }
            var t84 _goml_Outer = _goml_Outer{
                inner: t83,
            }
            var value _goml_Large = t84.inner
            var t78 closure_env_main_0 = closure_env_main_0{
                value: value,
            }
            var t79 func() int = func() int {
                return closure_main_0_apply(t78)
            }
            vec_push__TFunc0_ret_int(closures, t79)
            continue
        } else {
            break Loop_loop0
        }
    }
    var for_limit_1 int = vec_len__TFunc0_ret_int(closures)
    var for_index_1 int = 0
    Loop_loop1:
    for {
        var t71 bool = for_index_1 < for_limit_1
        if t71 {
            var for_item_1 func() int = vec_get__TFunc0_ret_int(closures, for_index_1)
            var t72 int = for_index_1 + 1
            for_index_1 = t72
            var t73 int = for_item_1()
            var t74 string = _goml_ToString_isize_to_string(t73)
            _goml_runtime_core_string_println(t74)
            continue
        } else {
            break Loop_loop1
        }
    }
    var loop_value _goml_Outer = make_(11)
    var for_index_2 int = 0
    var for_limit_2 int = 3
    Loop_loop2:
    for {
        var t53 bool = for_index_2 < for_limit_2
        if t53 {
            var for_item int = for_index_2
            var t54 int = for_index_2 + 1
            for_index_2 = t54
            var previous _goml_Large = loop_value.inner
            var t55 _goml_Outer
            var t67 [16]int = func(value int) [16]int {
                var result [16]int
                for index := range result {
                    result[index] = value
                }
                return result
            }(for_item)
            var t68 *_goml_ref_int = _goml_Ref_isize_new(for_item)
            var t69 _goml_Large = _goml_Large{
                values: t67,
                shared: t68,
            }
            var t70 _goml_Outer = _goml_Outer{
                inner: t69,
            }
            t55 = t70
            loop_value = t55
            var t56 int
            var t59 *[16]int = &previous.values
            var t60 int = array_get__16_int(*t59, 0)
            var t61 *[16]int = &previous.values
            var t62 int = array_get__16_int(*t61, 15)
            var t63 int = t60 + t62
            var t64 *_goml_ref_int = previous.shared
            var t65 int = _goml_Ref_isize_get(t64)
            var t66 int = t63 + t65
            t56 = t66
            var t57 string = _goml_ToString_isize_to_string(t56)
            _goml_runtime_core_string_println(t57)
            continue
        } else {
            break Loop_loop2
        }
    }
    var t32 *_goml_ref_int = first.inner.shared
    var t33 int
    var t52 int = ref_get__int(t32)
    t33 = t52
    var t34 bool = t33 == 3
    var t35 _goml_Outer
    if t34 {
        t35 = first
    } else {
        var value_1 int = 12
        var t48 [16]int = func(value int) [16]int {
            var result [16]int
            for index := range result {
                result[index] = value
            }
            return result
        }(value_1)
        var t49 *_goml_ref_int = _goml_Ref_isize_new(value_1)
        var t50 _goml_Large = _goml_Large{
            values: t48,
            shared: t49,
        }
        var t51 _goml_Outer = _goml_Outer{
            inner: t50,
        }
        t35 = t51
    }
    var t36 _goml_Large = t35.inner
    var t37 int
    var t40 *[16]int = &t36.values
    var t41 int = array_get__16_int(*t40, 0)
    var t42 *[16]int = &t36.values
    var t43 int = array_get__16_int(*t42, 15)
    var t44 int = t41 + t43
    var t45 *_goml_ref_int = t36.shared
    var t46 int = _goml_Ref_isize_get(t45)
    var t47 int = t44 + t46
    t37 = t47
    var t38 string = _goml_ToString_isize_to_string(t37)
    _goml_runtime_core_string_println(t38)
    return struct{}{}
}

func _goml_Ref_isize_new(value int) *_goml_ref_int {
    var t0 *_goml_ref_int = ref__int(value)
    return t0
}

func _goml_Ref_isize_get(self *_goml_ref_int) int {
    var t0 int = ref_get__int(self)
    return t0
}

func _goml_Ref_isize_set(self *_goml_ref_int, value int) struct{} {
    ref_set__int(self, value)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Ref_Outer_new(value *_goml_Outer) *_goml_ref_Outer {
    var t0 *_goml_ref_Outer = ref__Outer(*value)
    return t0
}

func _goml_Ref_Outer_get(self *_goml_ref_Outer) _goml_Outer {
    var t0 _goml_Outer = ref_get__Outer(self)
    return t0
}

func _goml_Ref_Outer_set(self *_goml_ref_Outer, value *_goml_Outer) struct{} {
    ref_set__Outer(self, *value)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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

func closure_captured_0_apply(env closure_env_captured_0) int {
    var field *_goml_Large = &env.field
    var t0 *[16]int = &(*field).values
    var t1 int = array_get__16_int(*t0, 0)
    var t2 *[16]int = &(*field).values
    var t3 int = array_get__16_int(*t2, 15)
    var t4 int = t1 + t3
    var t5 *_goml_ref_int = (*field).shared
    var t6 int = _goml_Ref_isize_get(t5)
    var t7 int = t4 + t6
    return t7
}

func closure_main_0_apply(env closure_env_main_0) int {
    var value *_goml_Large = &env.value
    var t0 *[16]int = &(*value).values
    var t1 int = array_get__16_int(*t0, 0)
    var t2 *[16]int = &(*value).values
    var t3 int = array_get__16_int(*t2, 15)
    var t4 int = t1 + t3
    var t5 *_goml_ref_int = (*value).shared
    var t6 int = _goml_Ref_isize_get(t5)
    var t7 int = t4 + t6
    return t7
}

func main() {
    main0()
}
