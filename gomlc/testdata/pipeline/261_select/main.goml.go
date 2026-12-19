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

type _goml_Tuple2_string_bool struct {
    _0 string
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

type closure_env_read_0 struct {
    value _goml_Option__isize
}

type _goml_Ordering uint8

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func main0() struct{} {
    var received chan int = _goml_Channel_isize_new(1)
    _goml_Channel_isize_send(received, 7)
    var t0 int
    var value_1_value int
    var value_1_open bool
    var value_1 _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    select {
    case value_1_value, value_1_open = <-received:
        if value_1_open {
            value_1 = _goml_Option__isize{
                _p0: value_1_value,
                _tag: 1,
            }
        }
        var t40 closure_env_read_0 = closure_env_read_0{
            value: value_1,
        }
        var read func() int = func() int {
            return closure_read_0_apply(t40)
        }
        var t41 int = read()
        t0 = t41
    default:
        t0 = 0
    }
    println__T_isize(t0)
    var sent chan string = _goml_Channel_string_new(1)
    var t1 string
    select {
    case sent <- "ready":
        t1 = "sent"
    default:
        t1 = "blocked"
    }
    var t38 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t38)
    var t2 _goml_Option__string = _goml_Channel_string_recv(sent)
    var t3 string
    var fallback string = "missing"
    switch t2._tag {
    case 0:
        t3 = fallback
    case 1:
        var t37 string = t2._p0
        t3 = t37
    default:
        panic("non-exhaustive match")
    }
    var t35 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t35)
    var empty chan int
    var capacity_2 int = 0
    var t34 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity_2)
    empty = t34
    var t4 int
    var ignored_open bool
    select {
    case _, ignored_open = <-empty:
        if ignored_open {}
        t4 = -1
    default:
        t4 = 42
    }
    var t32 string = _goml_ToString_isize_to_string(t4)
    _goml_runtime_core_string_println(t32)
    var log *_goml_ref_string
    var value_4 string = ""
    var t31 *_goml_ref_string = ref__string(value_4)
    log = t31
    var left chan int
    var capacity_1 int = 0
    var t30 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity_1)
    left = t30
    var right chan int
    var capacity int = 0
    var t29 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    right = t29
    var t5 chan int
    var mark_3 string = "a"
    var t26 string = _goml_Ref_string_get(log)
    var t27 string = t26 + mark_3
    _goml_Ref_string_set(log, t27)
    t5 = left
    var t6 int
    var mark_2 string = "1"
    var value_3 int = 1
    var t23 string = _goml_Ref_string_get(log)
    var t24 string = t23 + mark_2
    _goml_Ref_string_set(log, t24)
    t6 = value_3
    var t7 chan int
    var mark_1 string = "b"
    var t20 string = _goml_Ref_string_get(log)
    var t21 string = t20 + mark_1
    _goml_Ref_string_set(log, t21)
    t7 = right
    var t8 int
    var mark string = "2"
    var value_2 int = 2
    var t17 string = _goml_Ref_string_get(log)
    var t18 string = t17 + mark
    _goml_Ref_string_set(log, t18)
    t8 = value_2
    select {
    case t5 <- t6:
    case t7 <- t8:
    default:
    }
    var t9 string
    var t16 string = ref_get__string(log)
    t9 = t16
    var t14 string = _goml_ToString_string_to_string(t9)
    _goml_runtime_core_string_println(t14)
    func(p0 chan int) struct{} {
        close(p0)
        return struct{}{}
    }(received)
    var t10 string
    var value_value int
    var value_open bool
    var value _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    select {
    case value_value, value_open = <-received:
        if value_open {
            value = _goml_Option__isize{
                _p0: value_value,
                _tag: 1,
            }
        }
        switch value._tag {
        case 0:
            t10 = "closed"
        case 1:
            t10 = "open"
        default:
            panic("non-exhaustive match")
        }
    }
    var t11 string = _goml_ToString_string_to_string(t10)
    _goml_runtime_core_string_println(t11)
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

func _goml_Channel_isize_new(capacity int) chan int {
    var t0 chan int = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    return t0
}

func _goml_Channel_isize_send(self chan int, value int) struct{} {
    func(p0 chan int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(self, value)
    return struct{}{}
}

func println__T_isize(value int) struct{} {
    var t0 string
    var t2 string = __goml_builtin_int_to_string(value)
    t0 = t2
    _goml_runtime_core_string_println(t0)
    return struct{}{}
}

func _goml_Channel_string_new(capacity int) chan string {
    var t0 chan string = func(p0 int) chan string {
        return make(chan string, p0)
    }(capacity)
    return t0
}

func _goml_Channel_string_recv(self chan string) _goml_Option__string {
    var t0 _goml_Tuple2_string_bool = func(p0 chan string) _goml_Tuple2_string_bool {
        var value string
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_string_bool{
            _0: value,
            _1: ok,
        }
    }(self)
    var t1 string = t0._0
    var t2 bool = t0._1
    if t2 {
        var t3 _goml_Option__string = _goml_Option__string{
            _p0: t1,
            _tag: 1,
        }
        return t3
    } else {
        return _goml_Option__string{
            _tag: 0,
        }
    }
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func __goml_builtin_int_to_string(value int) string {
    var t0 int64 = int64(int(value))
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

func closure_read_0_apply(env closure_env_read_0) int {
    var value _goml_Option__isize = env.value
    var fallback int = -1
    switch value._tag {
    case 0:
        return fallback
    case 1:
        var t0 int = value._p0
        return t0
    default:
        panic("non-exhaustive match")
    }
}

func main() {
    main0()
}
