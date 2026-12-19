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

type _goml_Point struct {
    x int32
    label string
}

type _goml_Ordering uint8

type _goml_State__i32 struct {
    _p0 int32
    _tag uint8
}

type _goml_State__Point interface {
    isState__Point()
}

type _goml_State__Point_Idle struct {}

func (_ _goml_State__Point_Idle) isState__Point() {}

type _goml_State__Point_Value struct {
    _0 _goml_Point
}

func (_ _goml_State__Point_Value) isState__Point() {}

type _goml_State__Point_Named struct {
    _0 _goml_Point
}

func (_ _goml_State__Point_Named) isState__Point() {}

type _goml_State__isize struct {
    _p0 int
    _tag uint8
}

type dyn__Debug_vtable struct {
    debug func(any) string
}

type dyn__Debug struct {
    data any
    vtable *dyn__Debug_vtable
}

func dyn__Debug__wrap__int__debug(self any) string {
    return _goml_Debug_isize_debug(self.(int))
}

func dyn__Debug__vtable__int() *dyn__Debug_vtable {
    return &dyn__Debug_vtable{
        debug: dyn__Debug__wrap__int__debug,
    }
}

func _goml_Debug_Point_debug(self _goml_Point) string {
    var t0 int32 = self.x
    var t1 string = self.label
    var t2 string = "Point { " + "x: "
    var t3 string
    var t11 string = _goml_ToString_i32_to_string(t0)
    t3 = t11
    var t4 string = t2 + t3
    var t5 string = t4 + ", "
    var t6 string = t5 + "label: "
    var t7 string
    var t10 string = _goml_ToString_string_to_string(t1)
    t7 = t10
    var t8 string = t6 + t7
    var t9 string = t8 + " }"
    return t9
}

func main0() struct{} {
    var point _goml_Point = _goml_Point{
        x: 3,
        label: "east",
    }
    var idle _goml_State__i32 = _goml_State__i32{
        _tag: 0,
    }
    var t0 string = _goml_Debug_Point_debug(point)
    var t23 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t23)
    var t1 string = _goml_Debug_State_i32_debug(idle)
    var t21 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t21)
    var t2 string
    var t18 string = _goml_Debug_Point_debug(point)
    var t19 string = "State::Value(" + t18
    var t20 string = t19 + ")"
    t2 = t20
    var t16 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t16)
    var t3 string
    var t11 int = 7
    var t12 string = "State::Named { " + "value: "
    var t13 string = _goml_Debug_isize_debug(t11)
    var t14 string = t12 + t13
    var t15 string = t14 + " }"
    t3 = t15
    var t9 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t9)
    var t4 dyn__Debug = dyn__Debug{
        data: int(9),
        vtable: dyn__Debug__vtable__int(),
    }
    var t5 string
    var t8 string = t4.vtable.debug(t4.data)
    t5 = t8
    var t6 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t6)
    return struct{}{}
}

func _goml_Debug_State_i32_debug(self _goml_State__i32) string {
    switch self._tag {
    case 0:
        return "State::Idle"
    case 1:
        var t0 int32 = self._p0
        var t1 string
        var t4 string = _goml_ToString_i32_to_string(t0)
        t1 = t4
        var t2 string = "State::Value(" + t1
        var t3 string = t2 + ")"
        return t3
    case 2:
        var t5 int32 = self._p0
        var t6 string = "State::Named { " + "value: "
        var t7 string
        var t10 string = _goml_ToString_i32_to_string(t5)
        t7 = t10
        var t8 string = t6 + t7
        var t9 string = t8 + " }"
        return t9
    default:
        panic("non-exhaustive match")
    }
}

func _goml_Debug_isize_debug(self int) string {
    var t0 string = __goml_builtin_int_to_string(self)
    return t0
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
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

func main() {
    main0()
}
