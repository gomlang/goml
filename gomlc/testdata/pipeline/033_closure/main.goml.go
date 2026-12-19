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

type closure_env_test_f_0 struct {
    y int32
    z int32
}

type closure_env_add_base_0 struct {
    base int32
}

type closure_env_printer_0 struct {}

type closure_env_no_capture_0 struct {}

type closure_env_play_list_and_point_0 struct {
    list123 _goml_IntList
    point _goml_Point
}

type _goml_Ordering uint8

type _goml_IntList struct {
    _node *_goml_IntList_node
}

type _goml_IntList_node struct {
    _p1 _goml_IntList
    _p0 int32
    _tag uint8
}

func _goml_enum_tag_IntList(value _goml_IntList) uint8 {
    if value._node == nil {
        return 0
    }
    return value._node._tag
}

func main0() struct{} {
    var base int32 = 5
    var t0 closure_env_add_base_0 = closure_env_add_base_0{
        base: base,
    }
    var add_base func(int32) int32 = func(p0 int32) int32 {
        return closure_add_base_0_apply(t0, p0)
    }
    var result int32 = add_base(7)
    var t1 closure_env_printer_0 = closure_env_printer_0{}
    var printer func(string, int32) struct{} = func(p0 string, p1 int32) struct{} {
        return closure_printer_0_apply(t1, p0, p1)
    }
    printer("result: ", result)
    var t3 closure_env_no_capture_0 = closure_env_no_capture_0{}
    var no_capture func(int32) int32 = func(p0 int32) int32 {
        return closure_no_capture_0_apply(t3, p0)
    }
    var doubled int32 = no_capture(3)
    var t4 string
    var t20 string = __goml_builtin_int32_to_string(doubled)
    t4 = t20
    var t18 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t18)
    var y int32 = 3
    var z int32 = 5
    var t11 closure_env_test_f_0 = closure_env_test_f_0{
        y: y,
        z: z,
    }
    var f func(int32) int32 = func(p0 int32) int32 {
        return closure_test_f_0_apply(t11, p0)
    }
    var t12 int32 = f(2)
    var t13 string = i32_to_string(t12)
    println__T_string(t13)
    var t15 int32 = f(3)
    var t16 string = i32_to_string(t15)
    println__T_string(t16)
    var t7 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 3,
            _p1: _goml_IntList{},
            _tag: 1,
        },
    }
    var t8 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 2,
            _p1: t7,
            _tag: 1,
        },
    }
    var list123 _goml_IntList = _goml_IntList{
        _node: &_goml_IntList_node{
            _p0: 1,
            _p1: t8,
            _tag: 1,
        },
    }
    var point _goml_Point = _goml_Point{
        x: 10,
        y: 20,
    }
    var t9 closure_env_play_list_and_point_0 = closure_env_play_list_and_point_0{
        list123: list123,
        point: point,
    }
    var play_list_and_point func() struct{} = func() struct{} {
        return closure_play_list_and_point_0_apply(t9)
    }
    play_list_and_point()
    return struct{}{}
}

func println__T_string(value string) struct{} {
    var t0 string
    t0 = value
    _goml_runtime_core_string_println(t0)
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

func closure_test_f_0_apply(env closure_env_test_f_0, x int32) int32 {
    var y int32 = env.y
    var z int32 = env.z
    var t0 int32 = x * y
    var t1 int32 = t0 * z
    return t1
}

func closure_add_base_0_apply(env closure_env_add_base_0, x int32) int32 {
    var base int32 = env.base
    var t0 int32 = x + base
    return t0
}

func closure_printer_0_apply(env closure_env_printer_0, prefix string, value int32) struct{} {
    var t0 string
    var t3 string = __goml_builtin_int32_to_string(value)
    t0 = t3
    var message string = prefix + t0
    var t1 string = _goml_ToString_string_to_string(message)
    _goml_runtime_core_string_println(t1)
    return struct{}{}
}

func closure_no_capture_0_apply(env closure_env_no_capture_0, z int32) int32 {
    var t0 int32 = z * 2
    return t0
}

func closure_play_list_and_point_0_apply(env closure_env_play_list_and_point_0) struct{} {
    var list123 _goml_IntList = env.list123
    var point _goml_Point = env.point
    switch _goml_enum_tag_IntList(list123) {
    case 0:
        var value string = "Empty list"
        var t0 string = _goml_ToString_string_to_string(value)
        _goml_runtime_core_string_println(t0)
        return struct{}{}
    case 1:
        var t2 int32 = list123._node._p0
        var t3 string
        var t19 string = __goml_builtin_int32_to_string(t2)
        t3 = t19
        var t17 string = _goml_ToString_string_to_string(t3)
        _goml_runtime_core_string_println(t17)
        var t5 int32 = point.x
        var t6 int32 = point.y
        var t7 string
        var t16 string = __goml_builtin_int32_to_string(t5)
        t7 = t16
        var t8 string = "Point: (" + t7
        var t9 string = t8 + ", "
        var t10 string
        var t15 string = __goml_builtin_int32_to_string(t6)
        t10 = t15
        var t11 string = t9 + t10
        var t12 string = t11 + ")"
        var t13 string = _goml_ToString_string_to_string(t12)
        _goml_runtime_core_string_println(t13)
        return struct{}{}
    default:
        panic("non-exhaustive match")
    }
}

func main() {
    main0()
}
