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

type _goml_Handle struct {
    name string
}

type _goml_Ordering uint8

type _goml_Result__Handle__string struct {
    _p0 _goml_Handle
    _p1 string
    _tag uint8
}

type _goml_Result__unit__string struct {
    _p0 string
    _tag uint8
}

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

func use_handle(open_ok bool, close_ok bool) _goml_Result__string__string {
    var t0 _goml_Result__Handle__string
    if open_ok {
        var t14 _goml_Handle = _goml_Handle{
            name: "config",
        }
        var t15 _goml_Result__Handle__string = _goml_Result__Handle__string{
            _p0: t14,
            _tag: 0,
        }
        t0 = t15
    } else {
        var t16 _goml_Result__Handle__string = _goml_Result__Handle__string{
            _p1: "open failed",
            _tag: 1,
        }
        t0 = t16
    }
    var t1 _goml_Handle
    switch t0._tag {
    case 0:
        t1 = t0._p0
    case 1:
        var t12 string = t0._p1
        return _goml_Result__string__string{
            _p0: t12,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
    var name string = t1.name
    var t2 _goml_Result__unit__string
    if close_ok {
        var t7 _goml_Result__unit__string = _goml_Result__unit__string{
            _tag: 0,
        }
        t2 = t7
    } else {
        var t8 string = t1.name
        var t9 string = "close failed for " + t8
        var t10 _goml_Result__unit__string = _goml_Result__unit__string{
            _p0: t9,
            _tag: 1,
        }
        t2 = t10
    }
    switch t2._tag {
    case 0:
    case 1:
        var t5 string = t2._p0
        return _goml_Result__string__string{
            _p0: t5,
            _tag: 1,
        }
    default:
        panic("non-exhaustive match")
    }
    var t3 string = "closed " + name
    return _goml_Result__string__string{
        _p0: t3,
        _tag: 0,
    }
}

func main0() struct{} {
    var t0 _goml_Result__string__string = use_handle(true, true)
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
    var t2 _goml_Result__string__string = use_handle(false, true)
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
    var t4 _goml_Result__string__string = use_handle(true, false)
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
