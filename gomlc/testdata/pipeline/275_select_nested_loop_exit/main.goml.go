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

type _goml_ref_int struct {
    value int
}

func ref__int(value int) *_goml_ref_int {
    return &_goml_ref_int{
        value: value,
    }
}

func ref_get__int(reference *_goml_ref_int) int {
    return reference.value
}

func ref_set__int(reference *_goml_ref_int, value int) struct{} {
    reference.value = value
    return struct{}{}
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

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func default_break_outer_continue() int {
    var rounds *_goml_ref_int
    var value_1 int = 0
    var t6 *_goml_ref_int = ref__int(value_1)
    rounds = t6
    var channel chan int
    var capacity int = 0
    var t5 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    channel = t5
    var t0 int
    Loop_loop_expr0:
    for {
        var t1 int
        var t4 int = ref_get__int(rounds)
        t1 = t4
        var t2 bool = t1 == 0
        if t2 {
            var value int = 1
            ref_set__int(rounds, value)
            Loop_loop_expr1:
            for {
                var ignored_open bool
                select {
                case _, ignored_open = <-channel:
                    if ignored_open {}
                    continue
                default:
                    break Loop_loop_expr1
                }
            }
            continue
        } else {
            t0 = 11
            break Loop_loop_expr0
        }
    }
    return t0
}

func default_break_outer_break() int {
    var channel chan int
    var capacity int = 0
    var t1 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    channel = t1
    var t0 int
    Loop_loop_expr1:
    for {
        var ignored_open bool
        select {
        case _, ignored_open = <-channel:
            if ignored_open {}
            continue
        default:
            break Loop_loop_expr1
        }
    }
    t0 = 12
    return t0
}

func arm_break_outer_continue() int {
    var rounds *_goml_ref_int
    var value_2 int = 0
    var t7 *_goml_ref_int = ref__int(value_2)
    rounds = t7
    var channel chan int
    var capacity int = 1
    var t6 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    channel = t6
    var value_1 int = 1
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(channel, value_1)
    var t0 int
    Loop_loop_expr0:
    for {
        var t1 int
        var t4 int = ref_get__int(rounds)
        t1 = t4
        var t2 bool = t1 == 0
        if t2 {
            var value int = 1
            ref_set__int(rounds, value)
            Loop_loop_expr1:
            for {
                var ignored_open bool
                select {
                case _, ignored_open = <-channel:
                    if ignored_open {}
                    break Loop_loop_expr1
                default:
                    continue
                }
            }
            continue
        } else {
            t0 = 13
            break Loop_loop_expr0
        }
    }
    return t0
}

func arm_break_outer_break() int {
    var channel chan int
    var capacity int = 1
    var t2 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    channel = t2
    var value int = 1
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(channel, value)
    var t0 int
    Loop_loop_expr1:
    for {
        var ignored_open bool
        select {
        case _, ignored_open = <-channel:
            if ignored_open {}
            break Loop_loop_expr1
        default:
            continue
        }
    }
    t0 = 14
    return t0
}

func main0() struct{} {
    var t0 int = default_break_outer_continue()
    var t10 string = _goml_ToString_isize_to_string(t0)
    _goml_runtime_core_string_println(t10)
    var t1 int = default_break_outer_break()
    var t8 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t8)
    var t2 int = arm_break_outer_continue()
    var t6 string = _goml_ToString_isize_to_string(t2)
    _goml_runtime_core_string_println(t6)
    var t3 int = arm_break_outer_break()
    var t4 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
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
