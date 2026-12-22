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
        return _goml_Result__string__string{
            _p0: t11,
            _tag: 1,
        }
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
        t2 = t1._p0
    case 1:
        var t7 string = t1._p0
        return _goml_Result__string__string{
            _p0: t7,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
    var t3 string = "duration=" + t2
    return _goml_Result__string__string{
        _p0: t3,
        _tag: 0,
    }
}

func main0() struct{} {
    var t0 _goml_Result__string__string = configure_and_format(true, true)
    var t1 string
    switch t0._tag {
    case 0:
        var t20 string = t0._p0
        t1 = "ok " + t20
    case 1:
        var t22 string = t0._p0
        t1 = "err " + t22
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
        t3 = "ok " + t14
    case 1:
        var t16 string = t2._p0
        t3 = "err " + t16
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
        t5 = "ok " + t8
    case 1:
        var t10 string = t4._p0
        t5 = "err " + t10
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
