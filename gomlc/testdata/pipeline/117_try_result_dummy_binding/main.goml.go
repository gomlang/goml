package main

import (
    _goml_os "os"
)

func _goml_runtime_core_string_println(s string) struct{} {
    _goml_os.Stdout.WriteString(s + "\n")
    return struct{}{}
}

type _goml_vec_uint32 struct {
    items []uint32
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

type _goml_Result__unit__string struct {
    _p0 string
    _tag uint8
}

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

func configure_and_format(config_ok bool, read_ok bool) _goml_Result__string__string {
    var t0 _goml_Result__unit__string
    if config_ok {
        var t13 _goml_Result__unit__string = _goml_Result__unit__string{
            _tag: 0,
        }
        t0 = t13
    } else {
        var t14 _goml_Result__unit__string = _goml_Result__unit__string{
            _p0: "config failed",
            _tag: 1,
        }
        t0 = t14
    }
    switch t0._tag {
    case 0:
    case 1:
        var t11 string = t0._p0
        var t12 _goml_Result__string__string = _goml_Result__string__string{
            _p0: t11,
            _tag: 1,
        }
        return t12
    default:
        panic("non-exhaustive match")
    }
    var t1 _goml_Result__string__string
    if read_ok {
        var t9 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "2s",
            _tag: 0,
        }
        t1 = t9
    } else {
        var t10 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "duration failed",
            _tag: 1,
        }
        t1 = t10
    }
    var t2 string
    switch t1._tag {
    case 0:
        var t6 string = t1._p0
        t2 = t6
    case 1:
        var t7 string = t1._p0
        var t8 _goml_Result__string__string = _goml_Result__string__string{
            _p0: t7,
            _tag: 1,
        }
        return t8
    default:
        panic("non-exhaustive match")
    }
    var t3 string
    var t5 string = "duration=" + t2
    t3 = t5
    var t4 _goml_Result__string__string = _goml_Result__string__string{
        _p0: t3,
        _tag: 0,
    }
    return t4
}

func main0() struct{} {
    var t0 _goml_Result__string__string = configure_and_format(true, true)
    var t1 string
    switch t0._tag {
    case 0:
        var t20 string = t0._p0
        var t21 string = "ok " + t20
        t1 = t21
    case 1:
        var t22 string = t0._p0
        var t23 string = "err " + t22
        t1 = t23
    default:
        panic("non-exhaustive match")
    }
    var t18 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t18)
    var t2 _goml_Result__string__string = configure_and_format(true, false)
    var t3 string
    switch t2._tag {
    case 0:
        var t14 string = t2._p0
        var t15 string = "ok " + t14
        t3 = t15
    case 1:
        var t16 string = t2._p0
        var t17 string = "err " + t16
        t3 = t17
    default:
        panic("non-exhaustive match")
    }
    var t12 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t12)
    var t4 _goml_Result__string__string = configure_and_format(false, true)
    var t5 string
    switch t4._tag {
    case 0:
        var t8 string = t4._p0
        var t9 string = "ok " + t8
        t5 = t9
    case 1:
        var t10 string = t4._p0
        var t11 string = "err " + t10
        t5 = t11
    default:
        panic("non-exhaustive match")
    }
    var t6 string = _goml_ToString_string_to_string(t5)
    _goml_runtime_core_string_println(t6)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
