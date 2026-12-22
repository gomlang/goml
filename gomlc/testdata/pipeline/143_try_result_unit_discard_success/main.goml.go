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

func step(ok bool) _goml_Result__unit__string {
    if ok {
        return _goml_Result__unit__string{
            _tag: 0,
        }
    } else {
        return _goml_Result__unit__string{
            _p0: "step failed",
            _tag: 1,
        }
    }
}

func main0() struct{} {
    var t0 _goml_Result__unit__string
    var ok_1 bool = true
    var t18 _goml_Result__unit__string = step(ok_1)
    Shared_inline_cont0:
    for {
        switch t18._tag {
        case 0:
        case 1:
            var t20 string = t18._p0
            t0 = _goml_Result__unit__string{
                _p0: t20,
                _tag: 1,
            }
            break Shared_inline_cont0
        default:
            panic("non-exhaustive match")
        }
        var t19 _goml_Result__unit__string = _goml_Result__unit__string{
            _tag: 0,
        }
        t0 = t19
        break Shared_inline_cont0
    }
    var t1 string
    switch t0._tag {
    case 0:
        t1 = "ok ()"
    case 1:
        var t16 string = t0._p0
        t1 = "err " + t16
    default:
        panic("non-exhaustive match")
    }
    var t13 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t13)
    var t2 _goml_Result__unit__string
    var ok bool = false
    var t9 _goml_Result__unit__string = step(ok)
    Shared_inline_cont3:
    for {
        switch t9._tag {
        case 0:
        case 1:
            var t11 string = t9._p0
            t2 = _goml_Result__unit__string{
                _p0: t11,
                _tag: 1,
            }
            break Shared_inline_cont3
        default:
            panic("non-exhaustive match")
        }
        var t10 _goml_Result__unit__string = _goml_Result__unit__string{
            _tag: 0,
        }
        t2 = t10
        break Shared_inline_cont3
    }
    var t3 string
    switch t2._tag {
    case 0:
        t3 = "ok ()"
    case 1:
        var t7 string = t2._p0
        t3 = "err " + t7
    default:
        panic("non-exhaustive match")
    }
    var t4 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t4)
    return struct{}{}
}

func _goml_ToString_string_to_string(self string) string {
    return self
}

func main() {
    main0()
}
