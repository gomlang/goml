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

type _goml_Tuple2_int_bool struct {
    _0 int
    _1 bool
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

type closure_env_roundtrip_T_string_0 struct {
    channel chan string
    value string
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
    var buffered chan int = _goml_Channel_isize_new(2)
    _goml_Channel_isize_send(buffered, 10)
    _goml_Channel_isize_send(buffered, 20)
    _goml_Channel_isize_close(buffered)
    var t0 _goml_Option__isize
    var t33 _goml_Tuple2_int_bool = func(p0 chan int) _goml_Tuple2_int_bool {
        var value int
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_int_bool{
            _0: value,
            _1: ok,
        }
    }(buffered)
    var t34 int = t33._0
    var t35 bool = t33._1
    if t35 {
        var t36 _goml_Option__isize = _goml_Option__isize{
            _p0: t34,
            _tag: 1,
        }
        t0 = t36
    } else {
        t0 = _goml_Option__isize{
            _tag: 0,
        }
    }
    var t1 int
    switch t0._tag {
    case 0:
        t1 = -1
    case 1:
        var t32 int = t0._p0
        t1 = t32
    default:
        panic("non-exhaustive match")
    }
    var t30 string = _goml_ToString_isize_to_string(t1)
    _goml_runtime_core_string_println(t30)
    var t2 _goml_Option__isize
    var t26 _goml_Tuple2_int_bool = func(p0 chan int) _goml_Tuple2_int_bool {
        var value int
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_int_bool{
            _0: value,
            _1: ok,
        }
    }(buffered)
    var t27 int = t26._0
    var t28 bool = t26._1
    if t28 {
        var t29 _goml_Option__isize = _goml_Option__isize{
            _p0: t27,
            _tag: 1,
        }
        t2 = t29
    } else {
        t2 = _goml_Option__isize{
            _tag: 0,
        }
    }
    var t3 int
    switch t2._tag {
    case 0:
        t3 = -1
    case 1:
        var t25 int = t2._p0
        t3 = t25
    default:
        panic("non-exhaustive match")
    }
    var t23 string = _goml_ToString_isize_to_string(t3)
    _goml_runtime_core_string_println(t23)
    var t4 _goml_Option__isize
    var t19 _goml_Tuple2_int_bool = func(p0 chan int) _goml_Tuple2_int_bool {
        var value int
        var ok bool
        value, ok = <-p0
        return _goml_Tuple2_int_bool{
            _0: value,
            _1: ok,
        }
    }(buffered)
    var t20 int = t19._0
    var t21 bool = t19._1
    if t21 {
        var t22 _goml_Option__isize = _goml_Option__isize{
            _p0: t20,
            _tag: 1,
        }
        t4 = t22
    } else {
        t4 = _goml_Option__isize{
            _tag: 0,
        }
    }
    var t5 string
    switch t4._tag {
    case 0:
        t5 = "closed"
    case 1:
        t5 = "open"
    default:
        panic("non-exhaustive match")
    }
    var t17 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t17)
    var unbuffered chan string
    var t16 chan string = _goml_Channel_string_new(0)
    unbuffered = t16
    var t6 _goml_Option__string
    var value string = "ready"
    var t12 closure_env_roundtrip_T_string_0 = closure_env_roundtrip_T_string_0{
        channel: unbuffered,
        value: value,
    }
    var t13 func() struct{} = func() struct{} {
        return closure_roundtrip_T_string_0_apply(t12)
    }
    go t13()
    var t15 _goml_Option__string = _goml_Channel_string_recv(unbuffered)
    t6 = t15
    var t7 string
    switch t6._tag {
    case 0:
        t7 = "closed"
    case 1:
        var t11 string = t6._p0
        t7 = t11
    default:
        panic("non-exhaustive match")
    }
    var t9 string = _goml_ToString_string_to_string(t7)
    _goml_runtime_core_string_println(t9)
    func(p0 chan string) struct{} {
        close(p0)
        return struct{}{}
    }(unbuffered)
    return struct{}{}
}

func _goml_Channel_string_new(capacity int) chan string {
    var t0 chan string = func(p0 int) chan string {
        return make(chan string, p0)
    }(capacity)
    return t0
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

func _goml_Channel_isize_close(self chan int) struct{} {
    func(p0 chan int) struct{} {
        close(p0)
        return struct{}{}
    }(self)
    return struct{}{}
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    var t1 string = signed_decimal_string(t0)
    return t1
}

func _goml_ToString_string_to_string(self string) string {
    return self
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

func closure_roundtrip_T_string_0_apply(env closure_env_roundtrip_T_string_0) struct{} {
    var channel chan string = env.channel
    var value string = env.value
    func(p0 chan string, p1 string) struct{} {
        p0 <- p1
        return struct{}{}
    }(channel, value)
    return struct{}{}
}

func main() {
    main0()
}
