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

func main0() struct{} {
    var t0 string
    var n_3 int32 = -1
    switch n_3 {
    case -1:
        t0 = "minus one"
    case 0:
        t0 = "zero"
    case 1:
        t0 = "one"
    default:
        t0 = "other"
    }
    var t10 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t10)
    var t1 string
    var n_2 int32 = 0
    switch n_2 {
    case -1:
        t1 = "minus one"
    case 0:
        t1 = "zero"
    case 1:
        t1 = "one"
    default:
        t1 = "other"
    }
    var t8 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t8)
    var t2 string
    var n_1 int32 = 1
    switch n_1 {
    case -1:
        t2 = "minus one"
    case 0:
        t2 = "zero"
    case 1:
        t2 = "one"
    default:
        t2 = "other"
    }
    var t6 string = _goml_ToString_string_to_string(t2)
    _goml_runtime_core_string_println(t6)
    var t3 string
    var n int32 = 42
    switch n {
    case -1:
        t3 = "minus one"
    case 0:
        t3 = "zero"
    case 1:
        t3 = "one"
    default:
        t3 = "other"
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
