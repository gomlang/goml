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
    var x_3 float64 = 0
    switch x_3 {
    case 0:
        t0 = "zero"
    case 1:
        t0 = "one"
    case -1:
        t0 = "minus one"
    case 3.14:
        t0 = "pi"
    default:
        t0 = "other"
    }
    var t14 string = _goml_ToString_string_to_string(t0)
    _goml_runtime_core_string_println(t14)
    var t1 string
    var x_2 float64 = 1
    switch x_2 {
    case 0:
        t1 = "zero"
    case 1:
        t1 = "one"
    case -1:
        t1 = "minus one"
    case 3.14:
        t1 = "pi"
    default:
        t1 = "other"
    }
    var t12 string = _goml_ToString_string_to_string(t1)
    _goml_runtime_core_string_println(t12)
    var t2_operand float64 = 1
    var t2 float64 = -t2_operand
    var t3 string
    switch t2 {
    case 0:
        t3 = "zero"
    case 1:
        t3 = "one"
    case -1:
        t3 = "minus one"
    case 3.14:
        t3 = "pi"
    default:
        t3 = "other"
    }
    var t10 string = _goml_ToString_string_to_string(t3)
    _goml_runtime_core_string_println(t10)
    var t4 string
    var x_1 float64 = 3.14
    switch x_1 {
    case 0:
        t4 = "zero"
    case 1:
        t4 = "one"
    case -1:
        t4 = "minus one"
    case 3.14:
        t4 = "pi"
    default:
        t4 = "other"
    }
    var t8 string = _goml_ToString_string_to_string(t4)
    _goml_runtime_core_string_println(t8)
    var t5 string
    var x float64 = 42
    switch x {
    case 0:
        t5 = "zero"
    case 1:
        t5 = "one"
    case -1:
        t5 = "minus one"
    case 3.14:
        t5 = "pi"
    default:
        t5 = "other"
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
