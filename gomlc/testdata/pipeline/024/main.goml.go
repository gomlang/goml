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

type _goml_Line struct {
    from _goml_Point
    to _goml_Point
    color _goml_Color
}

type _goml_Ordering uint8

type _goml_Color uint8

const (
    _goml_Red _goml_Color = 0
    _goml_Green _goml_Color = 1
    _goml_Blue _goml_Color = 2
)

func line_to_string(l _goml_Line) string {
    var t0 _goml_Point = l.from
    var t1 _goml_Point = l.to
    var t2 _goml_Color = l.color
    var t3 string
    var t20 int32 = t0.x
    var t21 int32 = t0.y
    var t22 string = i32_to_string(t20)
    var t23 string = "Point { x: " + t22
    var t24 string = t23 + ", y: "
    var t25 string = i32_to_string(t21)
    var t26 string = t24 + t25
    var t27 string = t26 + " }"
    t3 = t27
    var t4 string = "Line { from: " + t3
    var t5 string = t4 + ", to: "
    var t6 string
    var t12 int32 = t1.x
    var t13 int32 = t1.y
    var t14 string = i32_to_string(t12)
    var t15 string = "Point { x: " + t14
    var t16 string = t15 + ", y: "
    var t17 string = i32_to_string(t13)
    var t18 string = t16 + t17
    var t19 string = t18 + " }"
    t6 = t19
    var t7 string = t5 + t6
    var t8 string = t7 + ", color: "
    var t9 string
    switch t2 {
    case _goml_Red:
        t9 = "Red"
    case _goml_Green:
        t9 = "Green"
    case _goml_Blue:
        t9 = "Blue"
    default:
        panic("non-exhaustive match")
    }
    var t10 string = t8 + t9
    var t11 string = t10 + " }"
    return t11
}

func main0() struct{} {
    var p0_ _goml_Point = _goml_Point{
        x: 0,
        y: 0,
    }
    var t0 string
    var t7 int32 = 0
    var t8 int32 = 0
    switch t7 {
    case 0:
        switch t8 {
        case 0:
            t0 = "origin"
        case 1:
            t0 = "up"
        default:
            var t9 bool = 0 < t8
            switch t9 {
            case true:
                t0 = "above"
            case false:
                t0 = "below"
            default:
                panic("non-exhaustive match")
            }
        }
    case 1:
        switch t8 {
        case 0:
            t0 = "right"
        default:
            t0 = "unknown"
        }
    default:
        t0 = "unknown"
    }
    var t5 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t5)
    var p1_ _goml_Point = _goml_Point{
        x: 10,
        y: 10,
    }
    var line _goml_Line = _goml_Line{
        from: p0_,
        to: p1_,
        color: _goml_Red,
    }
    var t2 string = line_to_string(line)
    var t3 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t3)
    return struct{}{}
}

func i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
