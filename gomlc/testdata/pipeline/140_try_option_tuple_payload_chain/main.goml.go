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

type _goml_Tuple2_string_string struct {
    _0 string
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

type _goml_Option__tuple_string_and_string struct {
    _p0 _goml_Tuple2_string_string
    _tag uint8
}

type _goml_Option__string struct {
    _p0 string
    _tag uint8
}

func cut_pair(ok bool) _goml_Option__tuple_string_and_string {
    if ok {
        var t0 _goml_Tuple2_string_string = _goml_Tuple2_string_string{
            _0: "left",
            _1: "right",
        }
        var t1 _goml_Option__tuple_string_and_string = _goml_Option__tuple_string_and_string{
            _p0: t0,
            _tag: 1,
        }
        return t1
    } else {
        return _goml_Option__tuple_string_and_string{
            _tag: 0,
        }
    }
}

func pair(ok bool) _goml_Option__tuple_string_and_string {
    if ok {
        var t0 _goml_Tuple2_string_string = _goml_Tuple2_string_string{
            _0: "left",
            _1: "right",
        }
        var t1 _goml_Option__tuple_string_and_string = _goml_Option__tuple_string_and_string{
            _p0: t0,
            _tag: 1,
        }
        return t1
    } else {
        return _goml_Option__tuple_string_and_string{
            _tag: 0,
        }
    }
}

func describe(ok bool) _goml_Option__string {
    var t0 _goml_Option__tuple_string_and_string
    var t8 _goml_Option__tuple_string_and_string = cut_pair(ok)
    t0 = t8
    var t1 _goml_Tuple2_string_string
    switch t0._tag {
    case 0:
        return _goml_Option__string{
            _tag: 0,
        }
    case 1:
        var t7 _goml_Tuple2_string_string = t0._p0
        t1 = t7
    default:
        panic("non-exhaustive match")
    }
    var t2 string = t1._0
    var t3 string = t1._1
    var t4 string = t2 + ":"
    var t5 string = t4 + t3
    var t6 _goml_Option__string = _goml_Option__string{
        _p0: t5,
        _tag: 1,
    }
    return t6
}

func main0() struct{} {
    var t0 _goml_Option__string = describe(true)
    var t1 string
    switch t0._tag {
    case 0:
        t1 = "none"
    case 1:
        var t18 string = t0._p0
        var t19 string = "some " + t18
        t1 = t19
    default:
        panic("non-exhaustive match")
    }
    var t16 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t16)
    var t2 _goml_Option__string
    var ok bool = false
    var t8 _goml_Option__tuple_string_and_string = pair(ok)
    var t9 _goml_Tuple2_string_string
    Shared_inline_cont2:
    for {
        Shared_inline_join0:
        for {
            switch t8._tag {
            case 0:
                t2 = _goml_Option__string{
                    _tag: 0,
                }
                break Shared_inline_cont2
            case 1:
                var t15 _goml_Tuple2_string_string = t8._p0
                t9 = t15
                break Shared_inline_join0
            default:
                panic("non-exhaustive match")
            }
        }
        var t10 string = t9._0
        var t11 string = t9._1
        var t12 string = t10 + ":"
        var t13 string = t12 + t11
        var t14 _goml_Option__string = _goml_Option__string{
            _p0: t13,
            _tag: 1,
        }
        t2 = t14
        break Shared_inline_cont2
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
