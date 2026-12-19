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

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

func parse_text(ok bool) _goml_Result__string__string {
    if ok {
        var t0 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "ignored",
            _tag: 0,
        }
        return t0
    } else {
        var t1 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "parse failed",
            _tag: 1,
        }
        return t1
    }
}

func check(ok bool) _goml_Result__string__string {
    var t0 _goml_Result__string__string
    if ok {
        var t6 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "ignored",
            _tag: 0,
        }
        t0 = t6
    } else {
        var t7 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "parse failed",
            _tag: 1,
        }
        t0 = t7
    }
    switch t0._tag {
    case 0:
    case 1:
        var t4 string = t0._p0
        var t5 _goml_Result__string__string = _goml_Result__string__string{
            _p0: t4,
            _tag: 1,
        }
        return t5
    default:
        panic("non-exhaustive match")
    }
    var t2 _goml_Result__string__string = _goml_Result__string__string{
        _p0: "ok",
        _tag: 0,
    }
    return t2
}

func main0() struct{} {
    var t0 _goml_Result__string__string = check(true)
    var t1 string
    switch t0._tag {
    case 0:
        var t18 string = t0._p0
        var t19 string = "ok " + t18
        t1 = t19
    case 1:
        var t20 string = t0._p0
        var t21 string = "err " + t20
        t1 = t21
    default:
        panic("non-exhaustive match")
    }
    var t16 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t16)
    var t2 _goml_Result__string__string
    var ok bool = false
    var t10 _goml_Result__string__string = parse_text(ok)
    Shared_inline_cont2:
    for {
        Shared_inline_join0:
        for {
            switch t10._tag {
            case 0:
                break Shared_inline_join0
            case 1:
                var t14 string = t10._p0
                var t15 _goml_Result__string__string = _goml_Result__string__string{
                    _p0: t14,
                    _tag: 1,
                }
                t2 = t15
                break Shared_inline_cont2
            default:
                panic("non-exhaustive match")
            }
        }
        var t12 _goml_Result__string__string = _goml_Result__string__string{
            _p0: "ok",
            _tag: 0,
        }
        t2 = t12
        break Shared_inline_cont2
    }
    var t3 string
    switch t2._tag {
    case 0:
        var t6 string = t2._p0
        var t7 string = "ok " + t6
        t3 = t7
    case 1:
        var t8 string = t2._p0
        var t9 string = "err " + t8
        t3 = t9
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
