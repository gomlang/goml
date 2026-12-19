package main

import (
    _goml_os "os"
)

func _goml_runtime_core_unit_to_string(x struct{}) string {
    return "()"
}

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

func _goml_runtime_core_string_print(s string) struct{} {
    _goml_os.Stdout.WriteString(s)
    return struct{}{}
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

type _goml_S struct {
    value int32
}

type _goml_Ordering uint8

type dyn__ToString_vtable struct {
    to_string func(any) string
}

type dyn__ToString struct {
    data any
    vtable *dyn__ToString_vtable
}

func dyn__ToString__wrap__S__to_string(self any) string {
    return _goml_ToString_S_to_string(self.(_goml_S))
}

func dyn__ToString__vtable__S() *dyn__ToString_vtable {
    return &dyn__ToString_vtable{
        to_string: dyn__ToString__wrap__S__to_string,
    }
}

func _goml_ToString_S_to_string(self _goml_S) string {
    var t0 int32 = self.value
    var t1 string
    var t4 string = __goml_builtin_int32_to_string(t0)
    t1 = t4
    var t2 string = "S(" + t1
    var t3 string = t2 + ")"
    return t3
}

func main0() struct{} {
    var value_6 int = 1
    var t25 string = _goml_ToString_isize_to_string(value_6)
    _goml_runtime_core_string_println(t25)
    var value_5 bool = true
    var t23 string = _goml_ToString_bool_to_string(value_5)
    _goml_runtime_core_string_println(t23)
    var value_4 string = "hi"
    var t21 string = _goml_ToString_string_to_string(value_4)
    _goml_runtime_core_string_println(t21)
    var value_3 struct{} = struct{}{}
    var t19 string = _goml_ToString_unit_to_string(value_3)
    _goml_runtime_core_string_println(t19)
    var t0 string
    var self_1 int = 2
    var t18 string = __goml_builtin_int_to_string(self_1)
    t0 = t18
    var t16 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t16)
    var t1 string
    var self int = 2
    var t15 string = __goml_builtin_int_to_string(self)
    t1 = t15
    var t13 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t13)
    var s _goml_S = _goml_S{
        value: 9,
    }
    var t11 string = _goml_ToString_S_to_string(s)
    _goml_runtime_core_string_println(t11)
    var d dyn__ToString = dyn__ToString{
        data: s,
        vtable: dyn__ToString__vtable__S(),
    }
    var t9 string = d.vtable.to_string(d.data)
    _goml_runtime_core_string_println(t9)
    var r *_goml_ref_int
    var value_2 int = 5
    var t8 *_goml_ref_int = ref__int(value_2)
    r = t8
    var t6 string = _goml_ToString_Ref_isize_to_string(r)
    _goml_runtime_core_string_println(t6)
    var value_1 string = "no-newline"
    var t4 string = _goml_ToString_string_to_string(value_1)
    _goml_runtime_core_string_print(t4)
    var value string = "!"
    var t2 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t2)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func _goml_ToString_unit_to_string(self struct{}) string {
    var t0 string = _goml_runtime_core_unit_to_string(self)
    return t0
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

func _goml_ToString_Ref_isize_to_string(self *_goml_ref_int) string {
    var v int
    var t4 int = ref_get__int(self)
    v = t4
    var t0 string
    var t3 string = __goml_builtin_int_to_string(v)
    t0 = t3
    var t1 string = "ref(" + t0
    var t2 string = t1 + ")"
    return t2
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

func main() {
    main0()
}
