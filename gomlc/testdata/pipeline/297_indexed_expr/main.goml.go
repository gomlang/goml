package main

import (
    _goml_os "os"
)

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

type _goml_Tuple2_int32_bool struct {
    _0 int32
    _1 bool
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

type _goml_Ordering uint8

type _goml_Expr__tuple_i32_and_bool struct {
    _node *_goml_Expr__tuple_i32_and_bool_node
}

type _goml_Expr__tuple_i32_and_bool_node struct {
    _p0 _goml_Expr__i32
    _p1 _goml_Expr__bool
    _p2 _goml_Expr__tuple_i32_and_bool
    _p3 _goml_Expr__tuple_i32_and_bool
    _tag uint8
}

func _goml_enum_tag_Expr__tuple_i32_and_bool(value _goml_Expr__tuple_i32_and_bool) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Expr__i32 struct {
    _node *_goml_Expr__i32_node
}

type _goml_Expr__i32_node struct {
    _p1 _goml_Expr__i32
    _p2 _goml_Expr__i32
    _p3 _goml_Expr__bool
    _p0 int32
    _tag uint8
}

func _goml_enum_tag_Expr__i32(value _goml_Expr__i32) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type _goml_Expr__bool struct {
    _node *_goml_Expr__bool_node
}

type _goml_Expr__bool_node struct {
    _p1 _goml_Expr__bool
    _p2 _goml_Expr__bool
    _p3 _goml_Expr__bool
    _p0 bool
    _tag uint8
}

func _goml_enum_tag_Expr__bool(value _goml_Expr__bool) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

func main0() struct{} {
    var t0 _goml_Expr__bool = _goml_Expr__bool{
        _node: &_goml_Expr__bool_node{
            _p0: true,
            _tag: 0,
        },
    }
    var t1 _goml_Expr__i32 = _goml_Expr__i32{
        _node: &_goml_Expr__i32_node{
            _p0: 40,
            _tag: 0,
        },
    }
    var t2 _goml_Expr__i32 = _goml_Expr__i32{
        _node: &_goml_Expr__i32_node{
            _p0: 2,
            _tag: 0,
        },
    }
    var t3 _goml_Expr__i32 = _goml_Expr__i32{
        _node: &_goml_Expr__i32_node{
            _p1: t1,
            _p2: t2,
            _tag: 1,
        },
    }
    var t4 _goml_Expr__i32 = _goml_Expr__i32{
        _node: &_goml_Expr__i32_node{
            _p0: 0,
            _tag: 0,
        },
    }
    var t5 _goml_Expr__i32 = _goml_Expr__i32{
        _node: &_goml_Expr__i32_node{
            _p3: t0,
            _p1: t3,
            _p2: t4,
            _tag: 2,
        },
    }
    var t6 _goml_Expr__bool = _goml_Expr__bool{
        _node: &_goml_Expr__bool_node{
            _p0: false,
            _tag: 0,
        },
    }
    var expr _goml_Expr__tuple_i32_and_bool = _goml_Expr__tuple_i32_and_bool{
        _node: &_goml_Expr__tuple_i32_and_bool_node{
            _p0: t5,
            _p1: t6,
            _tag: 0,
        },
    }
    var value _goml_Tuple2_int32_bool = eval_T_i32_bool(expr)
    var t7 int32 = value._0
    var t11 string = _goml_ToString_i32_to_string(t7)
    _goml_runtime_core_string_println(t11)
    var t8 bool = value._1
    var t9 string = _goml_ToString_bool_to_string(t8)
    _goml_runtime_core_string_println(t9)
    return struct{}{}
}

func eval_T_i32_bool(expr _goml_Expr__tuple_i32_and_bool) _goml_Tuple2_int32_bool {
    switch _goml_enum_tag_Expr__tuple_i32_and_bool(expr) {
    case 0:
        var l _goml_Expr__i32 = expr._node._p0
        var r _goml_Expr__bool = expr._node._p1
        var t0 int32 = eval__T_i32(l)
        var t1 bool = eval__T_bool(r)
        var t2 _goml_Tuple2_int32_bool = _goml_Tuple2_int32_bool{
            _0: t0,
            _1: t1,
        }
        return t2
    default:
        var cond _goml_Expr__bool = expr._node._p1
        var yes _goml_Expr__tuple_i32_and_bool = expr._node._p2
        var no _goml_Expr__tuple_i32_and_bool = expr._node._p3
        var t3 bool = eval__T_bool(cond)
        if t3 {
            var t4 _goml_Tuple2_int32_bool = eval_T_i32_bool(yes)
            return t4
        } else {
            var t5 _goml_Tuple2_int32_bool = eval_T_i32_bool(no)
            return t5
        }
    }
}

func eval__T_i32(expr _goml_Expr__i32) int32 {
    switch _goml_enum_tag_Expr__i32(expr) {
    case 0:
        var n int32 = expr._node._p0
        return n
    default:
        switch _goml_enum_tag_Expr__i32(expr) {
        case 1:
            var l _goml_Expr__i32 = expr._node._p1
            var r _goml_Expr__i32 = expr._node._p2
            var t0 int32 = eval__T_i32(l)
            var t1 int32 = eval__T_i32(r)
            var t2 int32 = t0 + t1
            return t2
        default:
            var cond _goml_Expr__bool = expr._node._p3
            var yes _goml_Expr__i32 = expr._node._p1
            var no _goml_Expr__i32 = expr._node._p2
            var t3 bool = eval__T_bool(cond)
            if t3 {
                var t4 int32 = eval__T_i32(yes)
                return t4
            } else {
                var t5 int32 = eval__T_i32(no)
                return t5
            }
        }
    }
}

func eval__T_bool(expr _goml_Expr__bool) bool {
    switch _goml_enum_tag_Expr__bool(expr) {
    case 0:
        var b bool = expr._node._p0
        return b
    default:
        var cond _goml_Expr__bool = expr._node._p1
        var yes _goml_Expr__bool = expr._node._p2
        var no _goml_Expr__bool = expr._node._p3
        var t0 bool = eval__T_bool(cond)
        if t0 {
            var t1 bool = eval__T_bool(yes)
            return t1
        } else {
            var t2 bool = eval__T_bool(no)
            return t2
        }
    }
}

func _goml_ToString_i32_to_string(self int32) string {
    var t0 int64 = int64(int32(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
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
