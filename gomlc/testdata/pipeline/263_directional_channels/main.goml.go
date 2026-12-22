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

type _goml_Tuple2_10Sender_int_Receiver_int struct {
    _0 chan<- int
    _1 <-chan int
}

type _goml_Tuple2_int_bool struct {
    _0 int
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

type _goml_Option__isize struct {
    _p0 int
    _tag uint8
}

func main0() struct{} {
    var channel chan int
    var capacity_1 int = 2
    channel = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity_1)
    var t0 _goml_Tuple2_10Sender_int_Receiver_int = func(p0 chan int) _goml_Tuple2_10Sender_int_Receiver_int {
        return _goml_Tuple2_10Sender_int_Receiver_int{
            _0: p0,
            _1: p0,
        }
    }(channel)
    var t1 chan<- int = t0._0
    var t2 <-chan int = t0._1
    var value_3 int = 7
    func(p0 chan<- int, p1 int) struct{} {
        p0 <- p1
        return struct{}{}
    }(t1, value_3)
    var value_value int
    var value_open bool
    var value _goml_Option__isize = _goml_Option__isize{
        _tag: 0,
    }
    select {
    case value_value, value_open = <-t2:
        if value_open {
            value = _goml_Option__isize{
                _p0: value_value,
                _tag: 1,
            }
        }
        var t17 int
        var fallback_1 int = 0
        switch value._tag {
        case 0:
            t17 = fallback_1
        case 1:
            t17 = value._p0
        default:
            panic("non-exhaustive match")
        }
        var t18 string = _goml_ToString_isize_to_string(t17)
        _goml_runtime_core_string_println(t18)
    default:
        var value_2 int = 1
        var t21 string = _goml_ToString_isize_to_string(value_2)
        _goml_runtime_core_string_println(t21)
    }
    var channel_1 chan int
    var capacity int = 1
    channel_1 = func(p0 int) chan int {
        return make(chan int, p0)
    }(capacity)
    var sender chan<- int = func(p0 chan int) chan<- int {
        return p0
    }(channel_1)
    var receiver <-chan int = func(p0 chan int) <-chan int {
        return p0
    }(channel_1)
    select {
    case sender <- 9:
        var t3 _goml_Option__isize
        var t8 _goml_Tuple2_int_bool = func(p0 <-chan int) _goml_Tuple2_int_bool {
            var value int
            var ok bool
            value, ok = <-p0
            return _goml_Tuple2_int_bool{
                _0: value,
                _1: ok,
            }
        }(receiver)
        var t9 int = t8._0
        if t8._1 {
            var t11 _goml_Option__isize = _goml_Option__isize{
                _p0: t9,
                _tag: 1,
            }
            t3 = t11
        } else {
            t3 = _goml_Option__isize{
                _tag: 0,
            }
        }
        var t4 int
        var fallback int = 0
        switch t3._tag {
        case 0:
            t4 = fallback
        case 1:
            t4 = t3._p0
        default:
            panic("non-exhaustive match")
        }
        var t5 string = _goml_ToString_isize_to_string(t4)
        _goml_runtime_core_string_println(t5)
        return struct{}{}
    default:
        var value_1 int = 2
        var t12 string = _goml_ToString_isize_to_string(value_1)
        _goml_runtime_core_string_println(t12)
        return struct{}{}
    }
}

func _goml_ToString_isize_to_string(self int) string {
    var t0 int64 = int64(int(self))
    return signed_decimal_string(t0)
}

func signed_decimal_string(value int64) string {
    if value < 0 {
        var t1 uint64 = uint64(int64(value))
        var t2 uint64 = 0 - t1
        var t3 string = decimal_string(t2)
        return "-" + t3
    } else {
        var t5 uint64 = uint64(int64(value))
        return decimal_string(t5)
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
