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
    color _goml_Color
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

type _goml_LineList struct {
    _node *_goml_LineList_node
}

type _goml_LineList_node struct {
    _p1 _goml_LineList
    _p0 _goml_Line
    _tag uint8
}

func _goml_enum_tag_LineList(value _goml_LineList) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

func _goml_ToString_Point_to_string(self _goml_Point) string {
    var t0 int32 = self.x
    var t1 int32 = self.y
    var t2 _goml_Color = self.color
    var t3 string = "Point { " + "x: "
    var t4 string
    var t16 string = __goml_builtin_int32_to_string(t0)
    t4 = t16
    var t5 string = t3 + t4
    var t6 string = t5 + ", "
    var t7 string = t6 + "y: "
    var t8 string
    var t15 string = __goml_builtin_int32_to_string(t1)
    t8 = t15
    var t9 string = t7 + t8
    var t10 string = t9 + ", "
    var t11 string = t10 + "color: "
    var t12 string
    switch t2 {
    case _goml_Red:
        t12 = "Color::Red"
    case _goml_Green:
        t12 = "Color::Green"
    case _goml_Blue:
        t12 = "Color::Blue"
    default:
        panic("non-exhaustive match")
    }
    var t13 string = t11 + t12
    var t14 string = t13 + " }"
    return t14
}

func _goml_ToString_Line_to_string(self _goml_Line) string {
    var t0 _goml_Point = self.from
    var t1 _goml_Point = self.to
    var t2 _goml_Color = self.color
    var t3 string = "Line { " + "from: "
    var t4 string = _goml_ToString_Point_to_string(t0)
    var t5 string = t3 + t4
    var t6 string = t5 + ", "
    var t7 string = t6 + "to: "
    var t8 string = _goml_ToString_Point_to_string(t1)
    var t9 string = t7 + t8
    var t10 string = t9 + ", "
    var t11 string = t10 + "color: "
    var t12 string
    switch t2 {
    case _goml_Red:
        t12 = "Color::Red"
    case _goml_Green:
        t12 = "Color::Green"
    case _goml_Blue:
        t12 = "Color::Blue"
    default:
        panic("non-exhaustive match")
    }
    var t13 string = t11 + t12
    var t14 string = t13 + " }"
    return t14
}

func _goml_ToString_LineList_to_string(self _goml_LineList) string {
    switch _goml_enum_tag_LineList(self) {
    case 0:
        return "LineList::Nil"
    case 1:
        var t0 _goml_Line = self._node._p0
        var t1 _goml_LineList = self._node._p1
        var t2 string = _goml_ToString_Line_to_string(t0)
        var t3 string = "LineList::Cons(" + t2
        var t4 string = t3 + ", "
        var t5 string = _goml_ToString_LineList_to_string(t1)
        var t6 string = t4 + t5
        var t7 string = t6 + ")"
        return t7
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var from _goml_Point
    var x_1 int32 = 10
    var y_1 int32 = 20
    var t5 _goml_Point = _goml_Point{
        x: x_1,
        y: y_1,
        color: _goml_Red,
    }
    from = t5
    var to _goml_Point
    var x int32 = 30
    var y int32 = 40
    var t4 _goml_Point = _goml_Point{
        x: x,
        y: y,
        color: _goml_Green,
    }
    to = t4
    var line _goml_Line
    var t3 _goml_Line = _goml_Line{
        from: from,
        to: to,
        color: _goml_Blue,
    }
    line = t3
    var lines _goml_LineList = _goml_LineList{
        _node: &_goml_LineList_node{
            _p0: line,
            _p1: _goml_LineList{},
            _tag: 1,
        },
    }
    var t0 string = _goml_ToString_LineList_to_string(lines)
    var t1 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t1)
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
