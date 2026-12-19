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

type _goml_Tuple1_Event struct {
    _0 _goml_Event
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

type _goml_Signal int8

const (
    _goml_Low _goml_Signal = -128
    _goml_Normal _goml_Signal = -127
    _goml_High _goml_Signal = 64
)

type _goml_Event struct {
    _p1 *_goml_Tuple1_Event
    _p0 _goml_Signal
    _tag uint8
}

type _goml_Option__Signal struct {
    _p0 _goml_Signal
    _tag uint8
}

const (
    _goml_m_Signal_d_discriminant_d_0 int8 = -128
    _goml_m_Signal_d_discriminant_d_1 int8 = -127
    _goml_m_Signal_d_discriminant_d_2 int8 = 64
)

func _goml_Signal_from_value(value int8) _goml_Option__Signal {
    var t0 bool = value == _goml_m_Signal_d_discriminant_d_0
    if t0 {
        var t5 _goml_Option__Signal = _goml_Option__Signal{
            _p0: _goml_Low,
            _tag: 1,
        }
        return t5
    } else {}
    var t1 bool = value == _goml_m_Signal_d_discriminant_d_1
    if t1 {
        var t4 _goml_Option__Signal = _goml_Option__Signal{
            _p0: _goml_Normal,
            _tag: 1,
        }
        return t4
    } else {}
    var t2 bool = value == _goml_m_Signal_d_discriminant_d_2
    if t2 {
        var t3 _goml_Option__Signal = _goml_Option__Signal{
            _p0: _goml_High,
            _tag: 1,
        }
        return t3
    } else {}
    return _goml_Option__Signal{
        _tag: 0,
    }
}

func signal(event _goml_Event) _goml_Signal {
    switch event._tag {
    case 0:
        var t0 _goml_Signal = event._p0
        return t0
    case 1:
        var t1 _goml_Event = event._p1._0
        var t2 _goml_Signal = signal(t1)
        return t2
    default:
        panic("non-exhaustive match")
    }
}

func main0() struct{} {
    var normal _goml_Signal
    normal = _goml_Normal
    var t0 _goml_Event = _goml_Event{
        _p0: normal,
        _tag: 0,
    }
    var event _goml_Event = _goml_Event{
        _p1: &_goml_Tuple1_Event{
            _0: t0,
        },
        _tag: 1,
    }
    var t1 _goml_Signal = signal(event)
    var t2 int8
    switch t1 {
    case _goml_Low:
        t2 = _goml_m_Signal_d_discriminant_d_0
    case _goml_Normal:
        t2 = _goml_m_Signal_d_discriminant_d_1
    case _goml_High:
        t2 = _goml_m_Signal_d_discriminant_d_2
    default:
        panic("non-exhaustive match")
    }
    var t9 string = _goml_ToString_i8_to_string(t2)
    _goml_runtime_core_string_println(t9)
    var t3 _goml_Option__Signal = _goml_Signal_from_value(64)
    var t4 _goml_Signal
    switch t3._tag {
    case 0:
        t4 = _goml_Low
    case 1:
        var t8 _goml_Signal = t3._p0
        t4 = t8
    default:
        panic("non-exhaustive match")
    }
    var t5 int8
    switch t4 {
    case _goml_Low:
        t5 = _goml_m_Signal_d_discriminant_d_0
    case _goml_Normal:
        t5 = _goml_m_Signal_d_discriminant_d_1
    case _goml_High:
        t5 = _goml_m_Signal_d_discriminant_d_2
    default:
        panic("non-exhaustive match")
    }
    var t6 string = _goml_ToString_i8_to_string(t5)
    _goml_runtime_core_string_println(t6)
    return struct{}{}
}

func _goml_ToString_i8_to_string(self int8) string {
    var t0 int64 = int64(int8(self))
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
