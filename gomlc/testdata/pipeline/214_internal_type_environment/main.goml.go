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

type _goml_Node struct {
    value int32
    next _goml_List
}

type _goml_Wrapper__i32 struct {
    value int32
}

type closure_env_add_0 struct {
    offset int32
}

type closure_env_wrap_T_i32_id_0 struct {}

type _goml_Ordering uint8

type _goml_List struct {
    _node *_goml_List_node
}

type _goml_List_node struct {
    _p0 _goml_Node
    _tag uint8
}

func _goml_enum_tag_List(value _goml_List) uint8 {
    if value._node == nil {
        return 1
    }
    return value._node._tag
}

type _goml_Shape__i32 struct {
    _p0 _goml_Point
    _p1 _goml_Wrapper__i32
    _tag uint8
}

func list_value(value _goml_List) int32 {
    switch _goml_enum_tag_List(value) {
    case 0:
        var t0 _goml_Node = value._node._p0
        var t1 int32 = t0.value
        var t2 _goml_List = t0.next
        var t3 int32 = list_value(t2)
        var t4 int32 = t1 + t3
        return t4
    case 1:
        return 0
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var offset int32 = 1
    var t0 closure_env_add_0 = closure_env_add_0{
        offset: offset,
    }
    var add func(int32) int32 = func(p0 int32) int32 {
        return closure_add_0_apply(t0, p0)
    }
    var t1 int32 = add(1)
    var point _goml_Point
    var y int32 = 3
    var t26 _goml_Point = _goml_Point{
        x: t1,
        y: y,
    }
    point = t26
    var t2 _goml_Point
    var t25 _goml_Point = _goml_Point{
        x: 0,
        y: 0,
    }
    t2 = t25
    var combined _goml_Point
    var t18 int32 = point.x
    var t19 int32 = t2.x
    var t20 int32 = t18 + t19
    var t21 int32 = point.y
    var t22 int32 = t2.y
    var t23 int32 = t21 + t22
    var t24 _goml_Point = _goml_Point{
        x: t20,
        y: t23,
    }
    combined = t24
    var t3 int32
    var value int32 = 4
    var t16 closure_env_wrap_T_i32_id_0 = closure_env_wrap_T_i32_id_0{}
    var id func(int32) int32 = func(p0 int32) int32 {
        return closure_wrap_T_i32_id_0_apply(t16, p0)
    }
    var t17 int32 = id(value)
    t3 = t17
    var t4 _goml_Node = _goml_Node{
        value: 5,
        next: _goml_List{},
    }
    var list _goml_List = _goml_List{
        _node: &_goml_List_node{
            _p0: t4,
            _tag: 0,
        },
    }
    var t5 int32 = combined.x
    var t6 int32 = combined.y
    var t7 int32 = t5 + t6
    var t8 int32
    t8 = t3
    var t9 int32 = t7 + t8
    var t10 int32 = list_value(list)
    var t11 int32 = t9 + t10
    var t12 string
    var t15 string = __goml_builtin_int32_to_string(t11)
    t12 = t15
    var t13 string = _goml_ToString_string_to_string(t12)
    _goml_runtime_core_string_println(t13)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_add_0_apply(env closure_env_add_0, value int32) int32 {
    var offset int32 = env.offset
    var t0 int32 = value + offset
    return t0
}

func closure_wrap_T_i32_id_0_apply(env closure_env_wrap_T_i32_id_0, item int32) int32 {
    return item
}

func main() {
    main0()
}
