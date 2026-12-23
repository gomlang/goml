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

func array_get__2_int(arr [2]int, index int) int {
    return arr[index]
}

func array_get__3_int(arr [3]int, index int) int {
    return arr[index]
}

type _goml_vec_int struct {
    items []int
}

func vec_push__int(vec *_goml_vec_int, elem int) struct{} {
    vec.items = append(vec.items, elem)
    return struct{}{}
}

func vec_get__int(vec *_goml_vec_int, index int) int {
    return vec.items[index]
}

func vec_set__int(vec *_goml_vec_int, index int, value int) struct{} {
    vec.items[index] = value
    return struct{}{}
}

func vec_len__int(vec *_goml_vec_int) int {
    return int(len(vec.items))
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

type _goml_Tuple2_int_int struct {
    _0 int
    _1 int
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
    x int
    y int
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func vec_from_array__2_int(values [2]int) *_goml_vec_int {
    var storage struct {
        vector _goml_vec_int
        values [2]int
    }
    storage.values = values
    storage.vector.items = storage.values[0:len(storage.values)]
    return &storage.vector
}

func add(value int) int {
    return value + 10
}

func double(value int) int {
    return value * 2
}

func after_branches(flag bool) struct{} {
    var a int = 1
    var b int = 2
    if flag {
        a = 3
    }
    var t0 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: b,
        _1: a,
    }
    var t1 int = t0._0
    var t2 int = t0._1
    a = t1
    b = t2
    var t3 string = "if "
    var t4 string = __goml_builtin_int_to_string(a)
    var t6 string = t3 + t4 + " "
    var t7 string = __goml_builtin_int_to_string(b)
    var t8 string = t6 + t7
    var t35 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t35)
    if flag {
        a = 4
    } else {
        b = 5
    }
    var t9 [2]int = [2]int{b, a}
    var _goml_m__d_assign__1 int = array_get__2_int(t9, 1)
    a = array_get__2_int(t9, 0)
    b = _goml_m__d_assign__1
    var t10 string = "else "
    var t11 string = __goml_builtin_int_to_string(a)
    var t13 string = t10 + t11 + " "
    var t14 string = __goml_builtin_int_to_string(b)
    var t15 string = t13 + t14
    var t31 string = _goml_ToString_string_to_string(t15)
    _goml_runtime_core_string_println(t31)
    if flag {
        var compound_old int = a
        var compound_value int = 1
        a = compound_old + compound_value
    }
    var t16 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: b,
        _1: a,
    }
    var t17 int = t16._0
    var t18 int = t16._1
    a = t17
    b = t18
    var t19 string = "match "
    var t20 string = __goml_builtin_int_to_string(a)
    var t22 string = t19 + t20 + " "
    var t23 string = __goml_builtin_int_to_string(b)
    var t24 string = t22 + t23
    var t25 string = _goml_ToString_string_to_string(t24)
    _goml_runtime_core_string_println(t25)
    return struct{}{}
}

func after_loops() struct{} {
    var a int = 1
    var b int = 9
    for a < 3 {
        var compound_old_1 int = a
        var compound_value int = 1
        a = compound_old_1 + compound_value
    }
    var t0 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: b,
        _1: a,
    }
    var t1 int = t0._0
    var t2 int = t0._1
    a = t1
    b = t2
    var t3 string = "while "
    var t4 string = __goml_builtin_int_to_string(a)
    var t6 string = t3 + t4 + " "
    var t7 string = __goml_builtin_int_to_string(b)
    var t8 string = t6 + t7
    var t50 string = _goml_ToString_string_to_string(t8)
    _goml_runtime_core_string_println(t50)
    var for_index int = 0
    var for_limit int = 3
    for for_index < for_limit {
        var for_item int = for_index
        for_index = for_index + 1
        b = b + for_item
    }
    var t9 [3]int = [3]int{b, a, 7}
    a = array_get__3_int(t9, 2)
    var t10 string = "for "
    var t11 string = __goml_builtin_int_to_string(a)
    var t13 string = t10 + t11 + " "
    var t14 string = __goml_builtin_int_to_string(b)
    var t15 string = t13 + t14
    var t42 string = _goml_ToString_string_to_string(t15)
    _goml_runtime_core_string_println(t42)
    var t16 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: b,
        _1: a,
    }
    a = t16._0
    var t18 string = "loop "
    var t19 string = __goml_builtin_int_to_string(a)
    var t21 string = t18 + t19 + " "
    var t22 string = __goml_builtin_int_to_string(b)
    var t23 string = t21 + t22
    var t38 string = _goml_ToString_string_to_string(t23)
    _goml_runtime_core_string_println(t38)
    var channel chan int
    var capacity int = 1
    channel = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    var ignored_open bool
    select {
    case _, ignored_open = <-channel:
        if ignored_open {}
    default:
        a = 1
    }
    var t24 _goml_Tuple2_int_int = _goml_Tuple2_int_int{
        _0: b,
        _1: a,
    }
    var t25 int = t24._0
    var t26 int = t24._1
    a = t25
    b = t26
    var t27 string = "select "
    var t28 string = __goml_builtin_int_to_string(a)
    var t30 string = t27 + t28 + " "
    var t31 string = __goml_builtin_int_to_string(b)
    var t32 string = t30 + t31
    var t33 string = _goml_ToString_string_to_string(t32)
    _goml_runtime_core_string_println(t33)
    return struct{}{}
}

func postfix(flag bool) int {
    var t0 [2]int = [2]int{1, 2}
    var xs *_goml_vec_int = vec_from_array__2_int(t0)
    var t1 [2]int = [2]int{3, 4}
    var ys *_goml_vec_int = vec_from_array__2_int(t1)
    var t2 *_goml_vec_int
    if flag {
        t2 = xs
    } else {
        t2 = ys
    }
    var index int = 0
    vec_get__int(t2, index)
    var value int = 8
    vec_set__int(t2, index, value)
    var t4 int = vec_get__int(xs, 0)
    var t5 int = vec_get__int(ys, 0)
    var point _goml_Point = _goml_Point{
        x: t4,
        y: t5,
    }
    var t6 *_goml_vec_int
    if flag {
        t6 = xs
    } else {
        t6 = ys
    }
    var elem int = 5
    vec_push__int(t6, elem)
    var t7 int = point.y
    var t8 int = point.x
    var t9 int = point.y
    var t10 _goml_Point = _goml_Point{
        x: t7,
        y: t9,
    }
    point = t10
    var t12 int = point.x
    var t13 _goml_Point = _goml_Point{
        x: t12,
        y: t8,
    }
    point = t13
    var t15 string = "postfix "
    var t16 int = point.x
    var t17 string = __goml_builtin_int_to_string(t16)
    var t19 string = t15 + t17 + " "
    var t20 int = point.y
    var t21 string = __goml_builtin_int_to_string(t20)
    var t23 string = t19 + t21 + " "
    var t24 int = vec_len__int(xs)
    var t25 string = __goml_builtin_int_to_string(t24)
    var t27 string = t23 + t25 + " "
    var t28 int = vec_len__int(ys)
    var t29 string = __goml_builtin_int_to_string(t28)
    var t30 string = t27 + t29
    var t34 string = _goml_ToString_string_to_string(t30)
    _goml_runtime_core_string_println(t34)
    var t31 func(int) int
    if flag {
        t31 = add
    } else {
        t31 = double
    }
    var t32 int = point.x
    return t31(t32)
}

func main0() struct{} {
    after_branches(true)
    after_branches(false)
    after_loops()
    var t0 int = postfix(true)
    var t1 string = __goml_builtin_int_to_string(t0)
    var t7 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t7)
    var t2 int = postfix(false)
    var t3 string = __goml_builtin_int_to_string(t2)
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
    if t0 < 0 {
        var t2 uint64 = uint64(int64(t0))
        var t3 uint64 = 0 - t2
        var t4 string = decimal_string(t3)
        return "-" + t4
    } else {
        var t6 uint64 = uint64(int64(t0))
        return decimal_string(t6)
    }
}

func decimal_string(value uint64) string {
    if value == 0 {
        return "0"
    }
    var reversed *_goml_vec_uint8 = vec_with_capacity__uint8(20)
    var remaining uint64 = value
    for remaining > 0 {
        var t17 uint64 = remaining % 10
        var t18 uint8 = uint8(uint64(t17))
        var t19 uint8 = t18 + 48
        vec_push__uint8(reversed, t19)
        var compound_old_1 uint64 = remaining
        var compound_value_1 uint64 = 10
        remaining = compound_old_1 / compound_value_1
    }
    var t1 int = vec_len__uint8(reversed)
    var bytes *_goml_vec_uint8 = vec_with_capacity__uint8(t1)
    var offset int = 0
    Loop_loop1:
    for {
        var t4 int = vec_len__uint8(reversed)
        if offset < t4 {
            var t6 int = vec_len__uint8(reversed)
            var t7 int = t6 - offset
            var t8 int = t7 - 1
            var t9 uint8 = vec_get__uint8(reversed, t8)
            vec_push__uint8(bytes, t9)
            var compound_old int = offset
            var compound_value int = 1
            offset = compound_old + compound_value
            continue
        } else {
            break Loop_loop1
        }
    }
    var t2 _goml_Tuple2_bool_string = _goml_runtime_core_string_from_utf8(bytes)
    return t2._1
}

func main() {
    main0()
}
