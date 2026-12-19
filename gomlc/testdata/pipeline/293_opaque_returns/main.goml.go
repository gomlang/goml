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

type _goml_vec_int struct {
    items []int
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

type _goml_Factory struct {}

type _goml_Box__isize struct {
    value int
}

type _goml_FnIterator__isize struct {
    next_fn func() _goml_Option__isize
}

type _goml_Box__string struct {
    value string
}

type closure_env_Vec_isize_iter_0 struct {
    index *_goml_ref_int
    len int
    self *_goml_vec_int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type dyn__Label_plus_Source_of_Item_is_isize_vtable struct {
    _goml_Source__get func(any) int
    _goml_Label__label func(any) string
}

type dyn__Label_plus_Source_of_Item_is_isize struct {
    data any
    vtable *dyn__Label_plus_Source_of_Item_is_isize_vtable
}

func dyn__Label_plus_Source_of_Item_is_isize__wrap__Box__isize__Source_get(self any) int {
    return _goml_Source_Box_isize_get(self.(_goml_Box__isize))
}

func dyn__Label_plus_Source_of_Item_is_isize__wrap__Box__isize__Label_label(self any) string {
    return _goml_Label_Box_isize_label(self.(_goml_Box__isize))
}

func dyn__Label_plus_Source_of_Item_is_isize__vtable__Box__isize() *dyn__Label_plus_Source_of_Item_is_isize_vtable {
    return &dyn__Label_plus_Source_of_Item_is_isize_vtable{
        _goml_Source__get: dyn__Label_plus_Source_of_Item_is_isize__wrap__Box__isize__Source_get,
        _goml_Label__label: dyn__Label_plus_Source_of_Item_is_isize__wrap__Box__isize__Label_label,
    }
}

func forward() _goml_Box__isize {
    var value int = 12
    var t0 _goml_Box__isize = make__T_isize(value)
    return t0
}

func _goml_Factory_wrapped(self _goml_Factory) _goml_Box__isize {
    var t0 _goml_Box__isize = _goml_Box__isize{
        value: 21,
    }
    return t0
}

func choose(flag bool) _goml_Box__isize {
    if flag {
        var t1 _goml_Box__isize = _goml_Box__isize{
            value: 31,
        }
        return t1
    } else {}
    var t0 _goml_Box__isize = _goml_Box__isize{
        value: 32,
    }
    return t0
}

func numbers() _goml_FnIterator__isize {
    var t0 [3]int = [3]int{1, 2, 3}
    var t1 *_goml_vec_int = func(values [3]int) *_goml_vec_int {
        var storage struct {
            vector _goml_vec_int
            values [3]int
        }
        storage.values = values
        storage.vector.items = storage.values[0:len(storage.values)]
        return &storage.vector
    }(t0)
    var t2 _goml_FnIterator__isize = _goml_Vec_isize_iter(t1)
    return t2
}

func main0() struct{} {
    var number _goml_Box__isize = make__T_isize(42)
    var text _goml_Box__string = make__T_string("ok")
    var t0 int = _goml_Source_Box_isize_get(number)
    println__T_isize(t0)
    var t1 string = _goml_Source_Box_string_get(text)
    println__T_string(t1)
    var t2 string = _goml_Label_Box_isize_label(number)
    println__T_string(t2)
    var t3 _goml_Box__isize = forward()
    var t4 int = _goml_Source_Box_isize_get(t3)
    println__T_isize(t4)
    var dynamic dyn__Label_plus_Source_of_Item_is_isize = dyn__Label_plus_Source_of_Item_is_isize{
        data: number,
        vtable: dyn__Label_plus_Source_of_Item_is_isize__vtable__Box__isize(),
    }
    var t5 int = dynamic.vtable._goml_Source__get(dynamic.data)
    println__T_isize(t5)
    var t6 string = dynamic.vtable._goml_Label__label(dynamic.data)
    println__T_string(t6)
    var t7 _goml_Box__string = _goml_Box__string{
        value: "method",
    }
    var t8 _goml_Box__string = _goml_Box_string_wrapped(t7)
    var t9 string = _goml_Source_Box_string_get(t8)
    println__T_string(t9)
    var t10 _goml_Factory = _goml_Factory{}
    var t11 _goml_Box__isize = _goml_Factory_wrapped(t10)
    var t12 int = _goml_Source_Box_isize_get(t11)
    println__T_isize(t12)
    var t13 _goml_Box__isize = choose(true)
    var t14 int = _goml_Source_Box_isize_get(t13)
    println__T_isize(t14)
    var t15 _goml_Box__isize = choose(false)
    var t16 int
    var t49 int = t15.value
    t16 = t49
    println__T_isize(t16)
    var iterator _goml_FnIterator__isize = numbers()
    var t17 _goml_Option__isize = _goml_Iterator_FnIterator_isize_next(iterator)
    var t18 int = _goml_Option_isize_unwrap_or(t17, 0)
    var t47 string = _goml_ToString_isize_to_string(t18)
    _goml_runtime_core_string_println(t47)
    var t19 _goml_Option__isize
    var t45 func() _goml_Option__isize = iterator.next_fn
    var t46 _goml_Option__isize = t45()
    t19 = t46
    var t20 int
    var fallback_2 int = 0
    switch t19._tag {
    case 0:
        t20 = fallback_2
    case 1:
        var t44 int = t19._p0
        t20 = t44
    default:
        panic("non-exhaustive match")
    }
    var t42 string = _goml_ToString_isize_to_string(t20)
    _goml_runtime_core_string_println(t42)
    var t21 _goml_Option__isize
    var t40 func() _goml_Option__isize = iterator.next_fn
    var t41 _goml_Option__isize = t40()
    t21 = t41
    var t22 int
    var fallback_1 int = 0
    switch t21._tag {
    case 0:
        t22 = fallback_1
    case 1:
        var t39 int = t21._p0
        t22 = t39
    default:
        panic("non-exhaustive match")
    }
    var t37 string = _goml_ToString_isize_to_string(t22)
    _goml_runtime_core_string_println(t37)
    var t23 _goml_Option__isize
    var t35 func() _goml_Option__isize = iterator.next_fn
    var t36 _goml_Option__isize = t35()
    t23 = t36
    var t24 int
    var fallback int = 0
    switch t23._tag {
    case 0:
        t24 = fallback
    case 1:
        var t34 int = t23._p0
        t24 = t34
    default:
        panic("non-exhaustive match")
    }
    var t32 string = _goml_ToString_isize_to_string(t24)
    _goml_runtime_core_string_println(t32)
    var t25 int
    var value_1 int = 17
    t25 = value_1
    var t29 string = _goml_ToString_isize_to_string(t25)
    _goml_runtime_core_string_println(t29)
    var t26 string
    var value string = "generic"
    t26 = value
    var t27 string = _goml_ToString_string_to_string(t26)
    _goml_runtime_core_string_println(t27)
    return struct{}{}
}

func make__T_isize(value int) _goml_Box__isize {
    var t0 _goml_Box__isize = _goml_Box__isize{
        value: value,
    }
    return t0
}

func make__T_string(value string) _goml_Box__string {
    var t0 _goml_Box__string = _goml_Box__string{
        value: value,
    }
    return t0
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Source_Box_isize_get(self _goml_Box__isize) int {
    var t0 int = self.value
    return t0
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Source_Box_string_get(self _goml_Box__string) string {
    var t0 string = self.value
    return t0
}

func _goml_Label_Box_isize_label(self _goml_Box__isize) string {
    return "box"
}

func _goml_Box_string_wrapped(self _goml_Box__string) _goml_Box__string {
    return self
}

func _goml_Iterator_FnIterator_isize_next(self _goml_FnIterator__isize) _goml_Option__isize {
    var t0 func() _goml_Option__isize = self.next_fn
    var t1 _goml_Option__isize = t0()
    return t1
}

func _goml_Option_isize_unwrap_or(self _goml_Option__isize, fallback int) int {
    switch self._tag {
    case 0:
        return fallback
    case 1:
        var t0 int = self._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Vec_isize_iter(self *_goml_vec_int) _goml_FnIterator__isize {
    var index *_goml_ref_int = ref__int(0)
    var len_ int
    var t3 int = vec_len__int(self)
    len_ = t3
    var t0 closure_env_Vec_isize_iter_0 = closure_env_Vec_isize_iter_0{
        index: index,
        len: len_,
        self: self,
    }
    var t1 func() _goml_Option__isize = func() _goml_Option__isize {
        return closure_Vec_isize_iter_0_apply(t0)
    }
    var t2 _goml_FnIterator__isize = _goml_FnIterator__isize{
        next_fn: t1,
    }
    return t2
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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

func closure_Vec_isize_iter_0_apply(env closure_env_Vec_isize_iter_0) _goml_Option__isize {
    var index *_goml_ref_int = env.index
    var len_ int = env.len
    var self *_goml_vec_int = env.self
    var current int = ref_get__int(index)
    var t0 bool = current < len_
    if t0 {
        var value int = vec_get__int(self, current)
        var t1 int = current + 1
        ref_set__int(index, t1)
        var t2 _goml_Option__isize = _goml_Option__isize{
            _p0: value,
            _tag: 1,
        }
        return t2
    } else {
        return _goml_Option__isize{
            _tag: 0,
        }
    }
}

func main() {
    main0()
}
