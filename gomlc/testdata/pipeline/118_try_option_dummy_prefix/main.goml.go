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

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func cut_prefix(case_id int32) _goml_Option__string {
    var t0 bool = case_id == 0
    if t0 {
        var t1 _goml_Option__string = _goml_Option__string{
            _p0: "ml",
            _tag: 1,
        }
        return t1
    } else {
        return _goml_Option__string{
            _tag: 0,
        }
    }
}

func main0() struct{} {
    var t0 _goml_Option__string
    var case_id_1 int32 = 0
    var t17 _goml_Option__string = cut_prefix(case_id_1)
    var t18 string
    Shared_inline_cont0:
    for {
        Shared_inline_join0:
        for {
            switch t17._tag {
            case 0:
                t0 = _goml_Option__string{
                    _tag: 0,
                }
                break Shared_inline_cont0
            case 1:
                var t21 string = t17._p0
                t18 = t21
                break Shared_inline_join0
            default:
                panic("non-exhaustive match")
            }
        }
        var t19 string = t18 + "!"
        var t20 _goml_Option__string = _goml_Option__string{
            _p0: t19,
            _tag: 1,
        }
        t0 = t20
        break Shared_inline_cont0
    }
    var t1 string
    switch t0._tag {
    case 0:
        t1 = "none"
    case 1:
        var t15 string = t0._p0
        var t16 string = "some " + t15
        t1 = t16
    default:
        panic("non-exhaustive match")
    }
    var t13 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t13)
    var t2 _goml_Option__string
    var case_id int32 = 1
    var t8 _goml_Option__string = cut_prefix(case_id)
    var t9 string
    Shared_inline_cont3:
    for {
        Shared_inline_join1:
        for {
            switch t8._tag {
            case 0:
                t2 = _goml_Option__string{
                    _tag: 0,
                }
                break Shared_inline_cont3
            case 1:
                var t12 string = t8._p0
                t9 = t12
                break Shared_inline_join1
            default:
                panic("non-exhaustive match")
            }
        }
        var t10 string = t9 + "!"
        var t11 _goml_Option__string = _goml_Option__string{
            _p0: t10,
            _tag: 1,
        }
        t2 = t11
        break Shared_inline_cont3
    }
    var t3 string
    switch t2._tag {
    case 0:
        t3 = "none"
    case 1:
        var t6 string = t2._p0
        var t7 string = "some " + t6
        t3 = t7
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
