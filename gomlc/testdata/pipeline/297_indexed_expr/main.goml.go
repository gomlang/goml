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

func _goml_runtime_core_string_from_utf8(bytes *_goml_vec_uint8) Tuple2_4bool_6string {
    return Tuple2_4bool_6string{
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

func vec_with_capacity__Vec_5uint8(capacity int) *_goml_vec_uint8 {
    return &_goml_vec_uint8{
        items: make([]uint8, 0, capacity),
    }
}

func vec_push__Vec_5uint8(vec *_goml_vec_uint8, elem uint8) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__Vec_5uint8(vec *_goml_vec_uint8, index int) uint8 {
    return vec.items[index]
}

func vec_len__Vec_5uint8(vec *_goml_vec_uint8) int {
    return int(len(vec.items))
}

type _goml_vec_uint32 struct {
    items []uint32
}

type Tuple2_5int32_4bool struct {
    _0 int32
    _1 bool
}

type Tuple2_4bool_6string struct {
    _0 bool
    _1 string
}

type FloatNatural struct {
    words *_goml_vec_uint32
}

type ParsedFloat struct {
    valid bool
    negative bool
    special int
    numerator FloatNatural
    decimal_exponent int
    binary_exponent int
    hexadecimal bool
    significant_digits int
}

type Ordering uint8

type _goml_m_Expr_____o_i32_c_bool_q_ struct {
    _node *_goml_m_Expr_____o_i32_c_bool_q__node
}

type _goml_m_Expr_____o_i32_c_bool_q__node struct {
    _p0 Expr__i32
    _p1 Expr__bool
    _p2 _goml_m_Expr_____o_i32_c_bool_q_
    _p3 _goml_m_Expr_____o_i32_c_bool_q_
    _tag uint8
}

func _goml_enum_tag__goml_m_Expr_____o_i32_c_bool_q_(value _goml_m_Expr_____o_i32_c_bool_q_) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type Expr__i32 struct {
    _node *Expr__i32_node
}

type Expr__i32_node struct {
    _p1 Expr__i32
    _p2 Expr__i32
    _p3 Expr__bool
    _p0 int32
    _tag uint8
}

func _goml_enum_tag_Expr__i32(value Expr__i32) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

type Expr__bool struct {
    _node *Expr__bool_node
}

type Expr__bool_node struct {
    _p1 Expr__bool
    _p2 Expr__bool
    _p3 Expr__bool
    _p0 bool
    _tag uint8
}

func _goml_enum_tag_Expr__bool(value Expr__bool) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

func main0() struct{} {
    var t0 Expr__bool = Expr__bool{
        _node: &Expr__bool_node{
            _p0: true,
            _tag: 0,
        },
    }
    var t1 Expr__i32 = Expr__i32{
        _node: &Expr__i32_node{
            _p0: 40,
            _tag: 0,
        },
    }
    var t2 Expr__i32 = Expr__i32{
        _node: &Expr__i32_node{
            _p0: 2,
            _tag: 0,
        },
    }
    var t3 Expr__i32 = Expr__i32{
        _node: &Expr__i32_node{
            _p1: t1,
            _p2: t2,
            _tag: 1,
        },
    }
    var t4 Expr__i32 = Expr__i32{
        _node: &Expr__i32_node{
            _p0: 0,
            _tag: 0,
        },
    }
    var t5 Expr__i32 = Expr__i32{
        _node: &Expr__i32_node{
            _p3: t0,
            _p1: t3,
            _p2: t4,
            _tag: 2,
        },
    }
    var t6 Expr__bool = Expr__bool{
        _node: &Expr__bool_node{
            _p0: false,
            _tag: 0,
        },
    }
    var expr__0 _goml_m_Expr_____o_i32_c_bool_q_ = _goml_m_Expr_____o_i32_c_bool_q_{
        _node: &_goml_m_Expr_____o_i32_c_bool_q__node{
            _p0: t5,
            _p1: t6,
            _tag: 0,
        },
    }
    var value__0 Tuple2_5int32_4bool = _goml_m_eval____T___o_i32_c_bool_q_(expr__0)
    var t7 int32 = value__0._0
    var inline2 string = _goml_m_trait__impl_i_ToString_i_i32_i_to__string(t7)
    _goml_runtime_core_string_println(inline2)
    var t8 bool = value__0._1
    var inline0 string = _goml_m_trait__impl_i_ToString_i_bool_i_to__string(t8)
    _goml_runtime_core_string_println(inline0)
    return struct{}{}
}

func _goml_m_eval____T___o_i32_c_bool_q_(expr__0 _goml_m_Expr_____o_i32_c_bool_q_) Tuple2_5int32_4bool {
    switch _goml_enum_tag__goml_m_Expr_____o_i32_c_bool_q_(expr__0) {
    case 0:
        var l__0 Expr__i32 = expr__0._node._p0
        var r__0 Expr__bool = expr__0._node._p1
        var t0 int32 = eval__T_i32(l__0)
        var t1 bool = eval__T_bool(r__0)
        var t2 Tuple2_5int32_4bool = Tuple2_5int32_4bool{
            _0: t0,
            _1: t1,
        }
        return t2
    default:
        switch _goml_enum_tag__goml_m_Expr_____o_i32_c_bool_q_(expr__0) {
        case 1:
            var cond__0 Expr__bool = expr__0._node._p1
            var yes__0 _goml_m_Expr_____o_i32_c_bool_q_ = expr__0._node._p2
            var no__0 _goml_m_Expr_____o_i32_c_bool_q_ = expr__0._node._p3
            var t3 bool = eval__T_bool(cond__0)
            if t3 {
                var t4 Tuple2_5int32_4bool = _goml_m_eval____T___o_i32_c_bool_q_(yes__0)
                return t4
            } else {
                var t5 Tuple2_5int32_4bool = _goml_m_eval____T___o_i32_c_bool_q_(no__0)
                return t5
            }
        default:
            panic("non-exhaustive match")
        }
    }
}

func eval__T_i32(expr__0 Expr__i32) int32 {
    switch _goml_enum_tag_Expr__i32(expr__0) {
    case 0:
        var n__0 int32 = expr__0._node._p0
        return n__0
    default:
        switch _goml_enum_tag_Expr__i32(expr__0) {
        case 1:
            var l__0 Expr__i32 = expr__0._node._p1
            var r__0 Expr__i32 = expr__0._node._p2
            var t0 int32 = eval__T_i32(l__0)
            var t1 int32 = eval__T_i32(r__0)
            var t2 int32 = t0 + t1
            return t2
        default:
            switch _goml_enum_tag_Expr__i32(expr__0) {
            case 2:
                var cond__0 Expr__bool = expr__0._node._p3
                var yes__0 Expr__i32 = expr__0._node._p1
                var no__0 Expr__i32 = expr__0._node._p2
                var t3 bool = eval__T_bool(cond__0)
                if t3 {
                    var t4 int32 = eval__T_i32(yes__0)
                    return t4
                } else {
                    var t5 int32 = eval__T_i32(no__0)
                    return t5
                }
            default:
                panic("non-exhaustive match")
            }
        }
    }
}

func eval__T_bool(expr__0 Expr__bool) bool {
    switch _goml_enum_tag_Expr__bool(expr__0) {
    case 0:
        var b__0 bool = expr__0._node._p0
        return b__0
    default:
        switch _goml_enum_tag_Expr__bool(expr__0) {
        case 1:
            var cond__0 Expr__bool = expr__0._node._p1
            var yes__0 Expr__bool = expr__0._node._p2
            var no__0 Expr__bool = expr__0._node._p3
            var t0 bool = eval__T_bool(cond__0)
            if t0 {
                var t1 bool = eval__T_bool(yes__0)
                return t1
            } else {
                var t2 bool = eval__T_bool(no__0)
                return t2
            }
        default:
            panic("non-exhaustive match")
        }
    }
}

func _goml_m_trait__impl_i_ToString_i_i32_i_to__string(self__0 int32) string {
    var inline0 int64 = int64(int32(self__0))
    var inline1 string = signed_decimal_string(inline0)
    return inline1
}

func _goml_m_trait__impl_i_ToString_i_bool_i_to__string(self__0 bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self__0)
    return t0
}

func signed_decimal_string(value__0 int64) string {
    var t0 bool = value__0 < 0
    if t0 {
        var t1 uint64 = uint64(int64(value__0))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        var t4 string = "-" + t3
        return t4
    } else {
        var t5 uint64 = uint64(int64(value__0))
        var t6 string = decimal_string(t5)
        return t6
    }
}

func decimal_string(value__0 uint64) string {
    var t0 bool = value__0 == 0
    if t0 {
        return "0"
    } else {}
    var reversed__0 *_goml_vec_uint8 = vec_with_capacity__Vec_5uint8(20)
    var remaining__0 uint64 = value__0
    Loop_loop0:
    for {
        var t10 bool = remaining__0 > 0
        if t10 {
            var t11 uint64 = remaining__0 % 10
            var t12 uint8 = uint8(uint64(t11))
            var t13 uint8 = t12 + 48
            vec_push__Vec_5uint8(reversed__0, t13)
            var compound_old1 uint64 = remaining__0
            var compound_value1 uint64 = 10
            var t14 uint64 = compound_old1 / compound_value1
            remaining__0 = t14
            continue
        } else {
            break Loop_loop0
        }
    }
    var t1 int
    var inline3 int = vec_len__Vec_5uint8(reversed__0)
    t1 = inline3
    var bytes__0 *_goml_vec_uint8 = vec_with_capacity__Vec_5uint8(t1)
    var offset__0 int = 0
    Loop_loop1:
    for {
        var t2 int
        var inline2 int = vec_len__Vec_5uint8(reversed__0)
        t2 = inline2
        var t3 bool = offset__0 < t2
        if t3 {
            var t4 int
            var inline1 int = vec_len__Vec_5uint8(reversed__0)
            t4 = inline1
            var t5 int = t4 - offset__0
            var t6 int = t5 - 1
            var t7 uint8 = vec_get__Vec_5uint8(reversed__0, t6)
            vec_push__Vec_5uint8(bytes__0, t7)
            var compound_old0 int = offset__0
            var compound_value0 int = 1
            var t8 int = compound_old0 + compound_value0
            offset__0 = t8
            continue
        } else {
            break Loop_loop1
        }
    }
    var mtmp0 Tuple2_4bool_6string = _goml_runtime_core_string_from_utf8(bytes__0)
    var x0 string = mtmp0._1
    return x0
}

func main() {
    main0()
}
