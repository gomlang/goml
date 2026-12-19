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

func main0() struct{} {
    var t0 bool = true
    var t1 bool = false
    switch t0 {
    case true:
        var t6 string = _goml_ToString_bool_to_string(t1)
        _goml_runtime_core_string_print(t6)
    case false:
    default:
        panic("non-exhaustive match")
    }
    var t2 bool = true
    var t3 bool = true
    switch t2 {
    case true:
        var t4 string = _goml_ToString_bool_to_string(t3)
        _goml_runtime_core_string_print(t4)
        return struct{}{}
    case false:
        return struct{}{}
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
