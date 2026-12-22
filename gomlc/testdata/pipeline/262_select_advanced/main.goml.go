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

type _goml_ref_string struct {
    value string
}

func ref__string(value string) *_goml_ref_string {
    return &_goml_ref_string{
        value: value,
    }
}

func ref_get__string(reference *_goml_ref_string) string {
    return reference.value
}

func ref_set__string(reference *_goml_ref_string, value string) struct{} {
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

func main0() struct{} {
    var log *_goml_ref_string = _goml_Ref_string_new("")
    var disabled chan int = _goml_Channel_isize_new(1)
    _goml_Channel_isize_close(disabled)
    var t0 chan int
    var mark_2 string = "c"
    var t34 string = _goml_Ref_string_get(log)
    var t35 string = t34 + mark_2
    _goml_Ref_string_set(log, t35)
    t0 = disabled
    var t1 int
    var mark_1 string = "v"
    var value_6 int = 1
    var t31 string = _goml_Ref_string_get(log)
    var t32 string = t31 + mark_1
    _goml_Ref_string_set(log, t32)
    t1 = value_6
    var t2 bool
    var mark string = "g"
    var value_5 bool = false
    var t28 string = _goml_Ref_string_get(log)
    var t29 string = t28 + mark
    _goml_Ref_string_set(log, t29)
    t2 = value_5
    var t3 string
    var select_channel_0_0 chan int
    if t2 {
        select_channel_0_0 = t0
    }
    select {
    case select_channel_0_0 <- t1:
        t3 = "sent"
    default:
        t3 = "default"
    }
    var t4 string
    var t27 string = ref_get__string(log)
    t4 = t27
    var t25 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t25)
    var t23 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var first chan int
    var capacity_2 int = 1
    var t22 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity_2)
    first = t22
    var second chan int
    var capacity_1 int = 1
    var t21 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity_1)
    second = t21
    var value_4 int = 10
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(first, value_4)
    var value_3 int = 20
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(second, value_3)
    var t5 int
    var ignored_open bool
    var select_channel_1_0 chan int
    if false {
        select_channel_1_0 = second
    }
    var value_value int
    var value_open bool
    var value _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    var select_channel_1_1 chan int
    if true {
        select_channel_1_1 = first
    }
    var value_1_value int
    var value_1_open bool
    var value_1 _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    var select_channel_1_2 chan int
    if true {
        select_channel_1_2 = second
    }
    var selected_1 int
    Priority_1:
    for {
        select {
        case _, ignored_open = <-select_channel_1_0:
            selected_1 = 1
            break Priority_1
        default:
        }
        select {
        case value_value, value_open = <-select_channel_1_1:
            selected_1 = 2
            break Priority_1
        default:
        }
        select {
        case value_1_value, value_1_open = <-select_channel_1_2:
            selected_1 = 3
            break Priority_1
        default:
        }
        break
    }
    switch selected_1 {
    case 1:
        if ignored_open {}
        t5 = -2
    case 2:
        if value_open {
            value = _goml_Option__isize{
                _p0: value_value,
                _tag: 1,
            }
        }
        var fallback int = -1
        switch value._tag {
        case 0:
            t5 = fallback
        case 1:
            var t17 int = value._p0
            t5 = t17
        default:
            panic("non-exhaustive match")
        }
    case 3:
        if value_1_open {
            value_1 = _goml_Option__isize{
                _p0: value_1_value,
                _tag: 1,
            }
        }
        var fallback_1 int = -1
        switch value_1._tag {
        case 0:
            t5 = fallback_1
        case 1:
            var t18 int = value_1._p0
            t5 = t18
        default:
            panic("non-exhaustive match")
        }
    default:
        t5 = 0
    }
    var t15 string = _goml_ToString_isize_to_string(t5)
    _goml_runtime_core_string_println(t15)
    var events chan int
    var capacity int = 1
    var t14 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    events = t14
    var value_2 int = 7
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(events, value_2)
    var t6_lhs int = 1
    var t6_rhs int = 1
    var t6 int = t6_lhs + t6_rhs
    var t7 bool = t6 == 2
    var t8 int
    var received_value int
    var received_open bool
    var received _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    var select_channel_2_0 chan int
    if t7 {
        select_channel_2_0 = events
    }
    select {
    case received_value, received_open = <-select_channel_2_0:
        if received_open {
            received = _goml_Option__isize{
                _p0: received_value,
                _tag: 1,
            }
        }
        switch received._tag {
        case 0:
            t8 = 0
        case 1:
            var t11 int = received._p0
            var t12 int = t11 + 1
            t8 = t12
        default:
            panic("non-exhaustive match")
        }
    default:
        t8 = -1
    }
    var t9 string = _goml_ToString_isize_to_string(t8)
    _goml_runtime_core_string_println(t9)
    return struct{}{}
}

func _goml_Ref_string_get(self *_goml_ref_string) string {
    var t0 string = ref_get__string(self)
    return t0
}

func _goml_Ref_string_set(self *_goml_ref_string, value string) struct{} {
    ref_set__string(self, value)
    return struct{}{}
}

func _goml_Ref_string_new(value string) *_goml_ref_string {
    var t0 *_goml_ref_string = ref__string(value)
    return t0
}

func _goml_Channel_isize_new(capacity int) chan int {
    var t0 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    return t0
}

func _goml_Channel_isize_close(self chan int) struct{} {
    func(p0 chan int) struct{} {
        close(p0)
        return struct{}{}
    }(self)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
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
