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
    y int32
}

type _goml_Wrapper__i32 struct {
    value int32
}

type _goml_Ordering uint8

func make_point() _goml_Point {
    var t0 _goml_Point = _goml_Point{
        x: 0,
        y: 0,
    }
    return t0
}

func flip(point _goml_Point) _goml_Point {
    var t0 int32 = point.x
    var t1 int32 = point.y
    var t2 _goml_Point = _goml_Point{
        x: t1,
        y: t0,
    }
    return t2
}

func wrap_int(x int32) _goml_Wrapper__i32 {
    var t0 _goml_Wrapper__i32 = _goml_Wrapper__i32{
        value: x,
    }
    return t0
}

func x_add_1(p _goml_Point) _goml_Point {
    var t0 int32 = p.x
    var t1 int32 = p.y
    var t2 int32 = t0 + 1
    var t3 _goml_Point = _goml_Point{
        x: t2,
        y: t1,
    }
    return t3
}

func point32_to_string(p _goml_Point) string {
    var t0 int32 = p.x
    var t1 int32 = p.y
    var t2 string
    var t9 string = __goml_builtin_int32_to_string(t0)
    t2 = t9
    var t3 string = "Point { x: " + t2
    var t4 string = t3 + ", y: "
    var t5 string
    var t8 string = __goml_builtin_int32_to_string(t1)
    t5 = t8
    var t6 string = t4 + t5
    var t7 string = t6 + "}"
    return t7
}

func point32_to_string2(p _goml_Point) string {
    var t0 int32 = p.x
    var t1 int32 = p.y
    var t2 string
    var t9 string = __goml_builtin_int32_to_string(t0)
    t2 = t9
    var t3 string = "Point { x: " + t2
    var t4 string = t3 + ", y: "
    var t5 string
    var t8 string = __goml_builtin_int32_to_string(t1)
    t5 = t8
    var t6 string = t4 + t5
    var t7 string = t6 + "}"
    return t7
}

func main0() struct{} {
    var start _goml_Point = make_point()
    var t0 string = point32_to_string(start)
    println__T_string(t0)
    var struct_literal_field int32 = 2
    var struct_literal_field_1 int32 = 1
    var t2 _goml_Point = _goml_Point{
        x: struct_literal_field_1,
        y: struct_literal_field,
    }
    var swapped _goml_Point = flip(t2)
    var t3 string = point32_to_string2(swapped)
    println__T_string(t3)
    wrap_int(3)
    var a _goml_Point = x_add_1(start)
    var t5 string
    var t28 int32 = a.x
    var t29 int32 = a.y
    var t30 string = i32_to_string(t28)
    var t31 string = "Point { x: " + t30
    var t32 string = t31 + ", y: "
    var t33 string = i32_to_string(t29)
    var t34 string = t32 + t33
    var t35 string = t34 + "}"
    t5 = t35
    var t26 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t26)
    var t7 _goml_Point
    var t22 int32 = start.x
    var t23 int32 = start.y
    var t24 int32 = t22 + 1
    var t25 _goml_Point = _goml_Point{
        x: t24,
        y: t23,
    }
    t7 = t25
    var a_1 _goml_Point
    var t19 int32 = t7.x
    var t20 int32 = t7.y
    var t21 _goml_Point = _goml_Point{
        x: t20,
        y: t19,
    }
    a_1 = t21
    var t8 string
    var t11 int32 = a_1.x
    var t12 int32 = a_1.y
    var t13 string = i32_to_string(t11)
    var t14 string = "Point { x: " + t13
    var t15 string = t14 + ", y: "
    var t16 string = i32_to_string(t12)
    var t17 string = t15 + t16
    var t18 string = t17 + "}"
    t8 = t18
    var t9 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t9)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
    return struct{}{}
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
