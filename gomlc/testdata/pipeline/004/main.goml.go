package main

import (
    _goml_os "os"
)

func _goml_runtime_core_bool_to_string(x bool) string {
    if x {
        return "true"
    } else {
        return "false"
    }
}

func _goml_runtime_core_string_print(s string) struct{} {
    _goml_os.Stdout.WriteString(s)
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

type _goml_Color uint8

const (
    _goml_Red _goml_Color = 0
    _goml_Green _goml_Color = 1
    _goml_Blue _goml_Color = 2
)

func main0() bool {
    var t0 _goml_Color = _goml_Blue
    var t1 _goml_Color = _goml_Blue
    switch t1 {
    case _goml_Red:
        switch t0 {
        case _goml_Red:
            return true
        default:
            return false
        }
    case _goml_Green:
        switch t0 {
        case _goml_Red:
            return true
        default:
            return false
        }
    case _goml_Blue:
        switch t0 {
        case _goml_Blue:
            var value bool = true
            var t2 string = _goml_ToString_bool_to_string(value)
            _goml_runtime_core_string_print(t2)
            return false
        default:
            return false
        }
    default:
        panic("non-exhaustive match")
    }
}

func _goml_ToString_bool_to_string(self bool) string {
    var t0 string = _goml_runtime_core_bool_to_string(self)
    return t0
}

func main() {
    main0()
}
