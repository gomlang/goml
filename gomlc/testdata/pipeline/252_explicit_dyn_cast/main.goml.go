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

type _goml_Number struct {
    value int
}

type _goml_Ordering uint8

type dyn__Display_vtable struct {
    display func(any) string
}

type dyn__Display struct {
    data any
    vtable *dyn__Display_vtable
}

type dyn__Source_of_Item_is_isize_vtable struct {
    _goml_Source__get func(any) int
}

type dyn__Source_of_Item_is_isize struct {
    data any
    vtable *dyn__Source_of_Item_is_isize_vtable
}

func dyn__Source_of_Item_is_isize__wrap__Number__Source_get(self any) int {
    return _goml_Source_Number_get(self.(_goml_Number))
}

func dyn__Source_of_Item_is_isize__vtable__Number() *dyn__Source_of_Item_is_isize_vtable {
    return &dyn__Source_of_Item_is_isize_vtable{
        _goml_Source__get: dyn__Source_of_Item_is_isize__wrap__Number__Source_get,
    }
}

func dyn__Display__wrap__Number__display(self any) string {
    return _goml_Display_Number_display(self.(_goml_Number))
}

func dyn__Display__vtable__Number() *dyn__Display_vtable {
    return &dyn__Display_vtable{
        display: dyn__Display__wrap__Number__display,
    }
}

func _goml_Display_Number_display(self _goml_Number) string {
    var t0 int = self.value
    return __goml_builtin_int_to_string(t0)
}

func _goml_Source_Number_get(self _goml_Number) int {
    return self.value
}

func main0() struct{} {
    var t0 _goml_Number = _goml_Number{
        value: 42,
    }
    var display dyn__Display = dyn__Display{
        data: t0,
        vtable: dyn__Display__vtable__Number(),
    }
    var t1 string = display.vtable.display(display.data)
    var t15 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t15)
    var t2 _goml_Number = _goml_Number{
        value: 7,
    }
    var erased dyn__Display
    var t14 dyn__Display = dyn__Display{
        data: t2,
        vtable: dyn__Display__vtable__Number(),
    }
    erased = t14
    var t3 string = erased.vtable.display(erased.data)
    var t12 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t12)
    var t4 _goml_Number = _goml_Number{
        value: 11,
    }
    var source dyn__Source_of_Item_is_isize = dyn__Source_of_Item_is_isize{
        data: t4,
        vtable: dyn__Source_of_Item_is_isize__vtable__Number(),
    }
    var t5 int = source.vtable._goml_Source__get(source.data)
    var t10 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t10)
    var t6 _goml_Number = _goml_Number{
        value: 13,
    }
    var same dyn__Display = dyn__Display{
        data: t6,
        vtable: dyn__Display__vtable__Number(),
    }
    var t7 string = same.vtable.display(same.data)
    var t8 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t8)
    return struct{}{}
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

func _goml_ToString_string_to_string(self string) string {
    return self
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

func main() {
    main0()
}
