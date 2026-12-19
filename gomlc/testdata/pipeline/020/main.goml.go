package main

import (
    _goml_os "os"
)

func _goml_runtime_core_unit_to_string(x struct{}) string {
    return "()"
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

type _goml_Wrapper__unit struct {
    value struct{}
}

type _goml_Ordering uint8

type _goml_Shape__i32 struct {
    _p0 _goml_Point
    _p1 _goml_Wrapper__i32
    _tag uint8
}

type _goml_Shape__unit struct {
    _p0 _goml_Point
    _tag uint8
}

func bounce_int(shape _goml_Shape__i32) _goml_Shape__i32 {
    switch shape._tag {
    case 0:
        var t0 _goml_Point = shape._p0
        var t1 _goml_Shape__i32 = _goml_Shape__i32{
            _p0: t0,
            _tag: 0,
        }
        return t1
    case 1:
        var t2 _goml_Wrapper__i32 = shape._p1
        var t3 _goml_Shape__i32 = _goml_Shape__i32{
            _p1: t2,
            _tag: 1,
        }
        return t3
    case 2:
        return _goml_Shape__i32{
            _tag: 2,
        }
    default:
        panic("non-exhaustive match")
    }
}

func point32_to_string(point _goml_Point) string {
    var t0 int32 = point.x
    var t1 int32 = point.y
    var t2 string
    var t6 string = __goml_builtin_int32_to_string(t0)
    t2 = t6
    var with_x string = "Point { x: " + t2
    var with_y_label string = with_x + ", y: "
    var t3 string
    var t5 string = __goml_builtin_int32_to_string(t1)
    t3 = t5
    var with_y string = with_y_label + t3
    var t4 string = with_y + " }"
    return t4
}

func wrapper_int32_to_string(wrapper _goml_Wrapper__i32) string {
    var t0 int32 = wrapper.value
    var t1 string
    var t3 string = __goml_builtin_int32_to_string(t0)
    t1 = t3
    var prefix string = "Wrapper[i32] { value: " + t1
    var t2 string = prefix + " }"
    return t2
}

func wrapper_unit_to_string(wrapper _goml_Wrapper__unit) string {
    var t0 struct{} = wrapper.value
    var t1 string
    var t3 string = _goml_runtime_core_unit_to_string(t0)
    t1 = t3
    var prefix string = "Wrapper[()] { value: " + t1
    var t2 string = prefix + " }"
    return t2
}

func shape_int32_to_string(shape _goml_Shape__i32) string {
    switch shape._tag {
    case 0:
        var t0 _goml_Point = shape._p0
        var t1 string
        var t3 int32 = t0.x
        var t4 int32 = t0.y
        var t5 string = i32_to_string(t3)
        var with_x string = "Point { x: " + t5
        var with_y_label string = with_x + ", y: "
        var t6 string = i32_to_string(t4)
        var with_y string = with_y_label + t6
        var t7 string = with_y + " }"
        t1 = t7
        var prefix string = "Shape::Dot(" + t1
        var t2 string = prefix + ")"
        return t2
    case 1:
        var t8 _goml_Wrapper__i32 = shape._p1
        var t9 string
        var t11 int32 = t8.value
        var t12 string = i32_to_string(t11)
        var prefix_2 string = "Wrapper[i32] { value: " + t12
        var t13 string = prefix_2 + " }"
        t9 = t13
        var prefix_1 string = "Shape::Wrapped(" + t9
        var t10 string = prefix_1 + ")"
        return t10
    case 2:
        return "Shape::Origin"
    default:
        panic("non-exhaustive match")
    }
}

func shape_unit_to_string(shape _goml_Shape__unit) string {
    switch shape._tag {
    case 0:
        var t0 _goml_Point = shape._p0
        var t1 string
        var t3 int32 = t0.x
        var t4 int32 = t0.y
        var t5 string = i32_to_string(t3)
        var with_x string = "Point { x: " + t5
        var with_y_label string = with_x + ", y: "
        var t6 string = i32_to_string(t4)
        var with_y string = with_y_label + t6
        var t7 string = with_y + " }"
        t1 = t7
        var prefix string = "Shape::Dot(" + t1
        var t2 string = prefix + ")"
        return t2
    case 1:
        var t8 _goml_Wrapper__unit = _goml_Wrapper__unit{}
        var t9 string
        var t11 struct{} = t8.value
        var t12 string = _goml_ToString_unit_to_string(t11)
        var prefix_2 string = "Wrapper[()] { value: " + t12
        var t13 string = prefix_2 + " }"
        t9 = t13
        var prefix_1 string = "Shape::Wrapped(" + t9
        var t10 string = prefix_1 + ")"
        return t10
    case 2:
        return "Shape::Origin"
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var t0 _goml_Point = _goml_Point{
        x: 3,
        y: 4,
    }
    var t1 string = point32_to_string(t0)
    println__T_string(t1)
    var t3 _goml_Wrapper__i32 = _goml_Wrapper__i32{
        value: 7,
    }
    var t4 string = wrapper_int32_to_string(t3)
    println__T_string(t4)
    var t6 _goml_Wrapper__unit = _goml_Wrapper__unit{
        value: struct{}{},
    }
    var t7 string = wrapper_unit_to_string(t6)
    println__T_string(t7)
    var bounced_origin _goml_Shape__i32 = bounce_int(_goml_Shape__i32{
        _tag: 2,
    })
    var t9 _goml_Point = _goml_Point{
        x: 3,
        y: 4,
    }
    var t10 _goml_Shape__i32 = _goml_Shape__i32{
        _p0: t9,
        _tag: 0,
    }
    var t11 string = shape_int32_to_string(t10)
    println__T_string(t11)
    var t13 _goml_Wrapper__i32 = _goml_Wrapper__i32{
        value: 7,
    }
    var t14 _goml_Shape__i32 = _goml_Shape__i32{
        _p1: t13,
        _tag: 1,
    }
    var t15 string = shape_int32_to_string(t14)
    var t41 string = _goml_ToString_string_to_string(t15)
    _goml_runtime_core_string_println(t41)
    var t17 string = shape_int32_to_string(bounced_origin)
    var t39 string = _goml_ToString_string_to_string(t17)
    _goml_runtime_core_string_println(t39)
    var t19 _goml_Point = _goml_Point{
        x: 3,
        y: 4,
    }
    var t20 _goml_Shape__unit = _goml_Shape__unit{
        _p0: t19,
        _tag: 0,
    }
    var t21 string = shape_unit_to_string(t20)
    var t37 string = _goml_ToString_string_to_string(t21)
    _goml_runtime_core_string_println(t37)
    var t24 _goml_Shape__unit = _goml_Shape__unit{
        _tag: 1,
    }
    var t25 string = shape_unit_to_string(t24)
    var t35 string = _goml_ToString_string_to_string(t25)
    _goml_runtime_core_string_println(t35)
    var t27 string
    t27 = "Shape::Origin"
    var t33 string = _goml_ToString_string_to_string(t27)
    _goml_runtime_core_string_println(t33)
    var t29 _goml_Shape__i32
    t29 = _goml_Shape__i32{
        _tag: 2,
    }
    switch t29._tag {
    case 0:
    case 1:
    case 2:
    default:
        panic("non-exhaustive match")
    }
    var value string = "struct enums!"
    var t31 string = _goml_ToString_string_to_string(value)
    _goml_runtime_core_string_println(t31)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_unit_to_string(self struct{}) string {
    var t0 string = _goml_runtime_core_unit_to_string(self)
    return t0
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
