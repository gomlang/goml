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

type _goml_Result__tuple_string_and_string_end__string interface {
    isResult__tuple_string_and_string_end__string()
}

type _goml_Result__tuple_string_and_string_end__string_Ok struct {
    _0 _goml_Tuple2_string_string
}

func (_ _goml_Result__tuple_string_and_string_end__string_Ok) isResult__tuple_string_and_string_end__string() {}

type _goml_Result__tuple_string_and_string_end__string_Err struct {
    _0 string
}

func (_ _goml_Result__tuple_string_and_string_end__string_Err) isResult__tuple_string_and_string_end__string() {}

type _goml_Result__string__string struct {
    _p0 string
    _tag uint8
}

func split_host_port(ok bool) _goml_Result__tuple_string_and_string_end__string {
    if ok {
        var t0 _goml_Tuple2_string_string = _goml_Tuple2_string_string{
            _0: "localhost",
            _1: "8080",
        }
        var t1 _goml_Result__tuple_string_and_string_end__string = _goml_Result__tuple_string_and_string_end__string_Ok{
            _0: t0,
        }
        return t1
    } else {
        var t2 _goml_Result__tuple_string_and_string_end__string = _goml_Result__tuple_string_and_string_end__string_Err{
            _0: "missing port",
        }
        return t2
    }
}

func render(ok bool) _goml_Result__string__string {
    var t0 _goml_Result__tuple_string_and_string_end__string
    var t10 _goml_Result__tuple_string_and_string_end__string = split_host_port(ok)
    t0 = t10
    var t1 _goml_Tuple2_string_string
    switch t0.(type) {
    case _goml_Result__tuple_string_and_string_end__string_Ok:
        var t7 _goml_Tuple2_string_string = t0.(_goml_Result__tuple_string_and_string_end__string_Ok)._0
        t1 = t7
    case _goml_Result__tuple_string_and_string_end__string_Err:
        var t8 string = t0.(_goml_Result__tuple_string_and_string_end__string_Err)._0
        var t9 _goml_Result__string__string = _goml_Result__string__string{
            _p0: t8,
            _tag: 1,
        }
        return t9
    default:
        panic("non-exhaustive match")
    }
    var t2 string = t1._0
    var t3 string = t1._1
    var t4 string = t2 + "="
    var t5 string = t4 + t3
    var t6 _goml_Result__string__string = _goml_Result__string__string{
        _p0: t5,
        _tag: 0,
    }
    return t6
}

func main0() struct{} {
    var t0 _goml_Result__string__string = render(true)
    var t1 string
    switch t0._tag {
    case 0:
        var t12 string = t0._p0
        var t13 string = "ok " + t12
        t1 = t13
    case 1:
        var t14 string = t0._p0
        var t15 string = "err " + t14
        t1 = t15
    default:
        panic("non-exhaustive match")
    }
    var t10 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t10)
    var t2 _goml_Result__string__string = render(false)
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
